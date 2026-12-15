// This file is intentionally NOT code-generated.

package r2_bucket

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	// remainingKeysShown caps the object keys listed when objects are left
	// after the bucket was emptied.
	remainingKeysShown = 10

	// r2ErrorEventNotifications is the R2 error code for a bucket that can't be
	// emptied because it has event notification rules.
	r2ErrorEventNotifications = 10083
	// r2ErrorTooManyJobs is the R2 error code for a bucket that already has the
	// most prefix-delete jobs it can run at once.
	r2ErrorTooManyJobs = 10058
)

// Polling backoff for the prefix-delete job. Variables so tests can shorten them.
var (
	emptyJobPollInitial = time.Second
	emptyJobPollMax     = 15 * time.Second
)

// Statuses of an R2 bucket job.
const (
	jobStatusEnqueued  = "ENQUEUED"
	jobStatusRunning   = "RUNNING"
	jobStatusCompleted = "COMPLETED"
	jobStatusFailed    = "FAILED"
	jobStatusCancelled = "CANCELLED"
)

// onlyForceDestroyChanged reports whether the plan differs from the state in
// force_destroy alone. force_destroy is never sent to the API, so such an
// update has nothing to send.
func onlyForceDestroyChanged(plan, state *R2BucketModel) bool {
	if plan == nil || state == nil {
		return false
	}
	withStateValue := *plan
	withStateValue.ForceDestroy = state.ForceDestroy
	return withStateValue == *state
}

// emptyBucketForDestroy deletes every object in the bucket when force_destroy
// is true, so that the bucket delete that follows can succeed. It does nothing
// when force_destroy is false or null.
//
// The bucket is emptied with an R2 prefix-delete job with an empty prefix,
// which the API documents as the way to empty a bucket. No object key is put
// in a request path: the object endpoints don't decode every percent-encoded
// character in a key, so keys containing characters such as "#" or "%" can't
// be deleted one at a time through the Cloudflare API.
func emptyBucketForDestroy(ctx context.Context, client *cloudflare.Client, data *R2BucketModel) diag.Diagnostics {
	var diags diag.Diagnostics
	if data == nil || !data.ForceDestroy.ValueBool() {
		return diags
	}

	bucket := data.Name.ValueString()
	deleted, err := emptyBucket(ctx, client, data.AccountID.ValueString(), bucket, data.Jurisdiction.ValueString())
	if err == nil {
		tflog.Debug(ctx, "force_destroy emptied R2 bucket", map[string]any{"bucket": bucket, "objects_deleted": deleted})
		return diags
	}

	var apiErr *r2APIError
	var remaining *objectsRemainError
	switch {
	case errors.As(err, &apiErr) && apiErr.hasCode(r2ErrorEventNotifications):
		diags.AddError(
			"bucket has event notification rules",
			fmt.Sprintf("force_destroy can't empty R2 bucket %q while it has event notification rules. "+
				"Remove them (cloudflare_r2_bucket_event_notification), then destroy the bucket again. No objects were deleted.\n\n%s", bucket, err),
		)
	case errors.As(err, &apiErr) && apiErr.hasCode(r2ErrorTooManyJobs):
		diags.AddError(
			"bucket already has prefix-delete jobs running",
			fmt.Sprintf("force_destroy can't start a job to empty R2 bucket %q because the bucket already has the most prefix-delete jobs it can run. "+
				"Wait for them to finish, then destroy the bucket again.\n\n%s", bucket, err),
		)
	case errors.As(err, &remaining):
		diags.AddError(
			"objects remain in the bucket",
			fmt.Sprintf("force_destroy emptied R2 bucket %q, but objects remain: %s. "+
				"Objects protected by a bucket lock rule (cloudflare_r2_bucket_lock) can't be deleted until their retention period ends, "+
				"and objects written while the bucket was being emptied aren't deleted. Remove them, then destroy the bucket again. "+
				"At least %d objects were already deleted and can't be recovered.", bucket, remaining.shown(), deleted),
		)
	default:
		diags.AddError(
			"failed to empty R2 bucket for force_destroy",
			fmt.Sprintf("force_destroy could not empty R2 bucket %q, so the bucket was not deleted. "+
				"At least %d objects were already deleted and can't be recovered.\n\n%s", bucket, deleted, err),
		)
	}
	return diags
}

// r2APIError is an R2 API response with success false. The R2 API returns some
// failures, such as a missing object, with HTTP 200, which the SDK doesn't
// treat as an error, so every response this file reads is checked for it.
type r2APIError struct {
	op     string
	errors []r2ResponseMessage
}

func (e *r2APIError) Error() string {
	parts := make([]string, 0, len(e.errors))
	for _, m := range e.errors {
		parts = append(parts, fmt.Sprintf("%d: %s", m.Code, m.Message))
	}
	if len(parts) == 0 {
		parts = append(parts, "no error details")
	}
	return fmt.Sprintf("%s: the API returned success false (%s)", e.op, strings.Join(parts, "; "))
}

func (e *r2APIError) hasCode(code int64) bool {
	for _, m := range e.errors {
		if m.Code == code {
			return true
		}
	}
	return false
}

// objectsRemainError reports objects left in the bucket after the
// prefix-delete job completed.
type objectsRemainError struct {
	keys []string
	more bool
}

func (e *objectsRemainError) Error() string {
	return "objects remain after emptying the bucket: " + e.shown()
}

func (e *objectsRemainError) shown() string {
	quoted := make([]string, 0, len(e.keys)+1)
	for _, key := range e.keys {
		quoted = append(quoted, fmt.Sprintf("%q", key))
	}
	if e.more {
		quoted = append(quoted, "and more")
	}
	return strings.Join(quoted, ", ")
}

type r2ResponseMessage struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
}

type r2Envelope[T any] struct {
	Success bool                `json:"success"`
	Errors  []r2ResponseMessage `json:"errors"`
	Result  T                   `json:"result"`
}

func (e *r2Envelope[T]) check(op string) error {
	if e.Success {
		return nil
	}
	return &r2APIError{op: op, errors: e.Errors}
}

type r2PrefixDeleteJob struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	PrefixDelete struct {
		DeletedObjects int64 `json:"deletedObjects"`
	} `json:"prefixDelete"`
}

type r2ObjectKey struct {
	Key string `json:"key"`
}

// emptyBucket starts a prefix-delete job with an empty prefix, waits for it to
// finish, and then checks that the bucket has no objects left. It returns how
// many objects the job deleted.
func emptyBucket(ctx context.Context, client *cloudflare.Client, accountID, bucket, jurisdiction string) (int64, error) {
	opts := []option.RequestOption{
		option.WithHeader(consts.R2JurisdictionHTTPHeaderName, jurisdiction),
		option.WithMiddleware(logging.Middleware(ctx)),
	}

	var created r2Envelope[r2PrefixDeleteJob]
	_, err := client.R2.Buckets.Jobs.New(
		ctx,
		bucket,
		r2.BucketJobNewParams{
			AccountID: cloudflare.F(accountID),
			Body: r2.BucketJobNewParamsBodyR2CreatePrefixDeleteJobRequest{
				JobType: cloudflare.F(r2.BucketJobNewParamsBodyR2CreatePrefixDeleteJobRequestJobTypePrefixDelete),
				Prefix:  cloudflare.F(""),
			},
		},
		append(opts, option.WithResponseBodyInto(&created))...,
	)
	if err != nil {
		return 0, asR2APIError("failed to start a job to empty the bucket", err)
	}
	if err := created.check("failed to start a job to empty the bucket"); err != nil {
		return 0, err
	}

	job := created.Result
	if job.ID == "" {
		return 0, errors.New("failed to start a job to empty the bucket: the API returned no job ID")
	}
	tflog.Debug(ctx, "force_destroy started R2 prefix-delete job", map[string]any{"bucket": bucket, "job_id": job.ID, "status": job.Status})

	delay := emptyJobPollInitial
	for job.Status == jobStatusEnqueued || job.Status == jobStatusRunning {
		select {
		case <-ctx.Done():
			return job.PrefixDelete.DeletedObjects, fmt.Errorf("stopped waiting for job %s to empty the bucket: %w", job.ID, ctx.Err())
		case <-time.After(delay):
		}
		delay = min(delay*2, emptyJobPollMax)

		var polled r2Envelope[r2PrefixDeleteJob]
		_, err := client.R2.Buckets.Jobs.Get(
			ctx,
			bucket,
			job.ID,
			r2.BucketJobGetParams{AccountID: cloudflare.F(accountID)},
			append(opts, option.WithResponseBodyInto(&polled))...,
		)
		if err != nil {
			return job.PrefixDelete.DeletedObjects, asR2APIError(fmt.Sprintf("failed to get the status of job %s", job.ID), err)
		}
		if err := polled.check(fmt.Sprintf("failed to get the status of job %s", job.ID)); err != nil {
			return job.PrefixDelete.DeletedObjects, err
		}
		id := job.ID
		job = polled.Result
		if job.ID == "" {
			job.ID = id
		}
	}

	deleted := job.PrefixDelete.DeletedObjects
	switch job.Status {
	case jobStatusCompleted:
	case jobStatusFailed, jobStatusCancelled:
		return deleted, fmt.Errorf("job %s to empty the bucket ended with status %s", job.ID, job.Status)
	default:
		return deleted, fmt.Errorf("job %s to empty the bucket returned unexpected status %q", job.ID, job.Status)
	}

	// The job doesn't delete objects written after it started, and it isn't
	// documented to skip locked objects, so check before deleting the bucket.
	var listed r2Envelope[[]r2ObjectKey]
	_, err = client.R2.Buckets.Objects.List(
		ctx,
		bucket,
		r2.BucketObjectListParams{
			AccountID: cloudflare.F(accountID),
			PerPage:   cloudflare.F(int64(remainingKeysShown + 1)),
		},
		append(opts, option.WithResponseBodyInto(&listed))...,
	)
	if err != nil {
		return deleted, asR2APIError("failed to list the objects left in the bucket", err)
	}
	if err := listed.check("failed to list the objects left in the bucket"); err != nil {
		return deleted, err
	}
	if len(listed.Result) > 0 {
		remaining := &objectsRemainError{more: len(listed.Result) > remainingKeysShown}
		for _, object := range listed.Result[:min(len(listed.Result), remainingKeysShown)] {
			remaining.keys = append(remaining.keys, object.Key)
		}
		return deleted, remaining
	}
	return deleted, nil
}

// asR2APIError keeps the R2 error codes of an SDK error, so callers can match
// them whether the API failed with an HTTP error status or with HTTP 200.
func asR2APIError(op string, err error) error {
	var sdkErr *cloudflare.Error
	if !errors.As(err, &sdkErr) || len(sdkErr.Errors) == 0 {
		return fmt.Errorf("%s: %w", op, err)
	}
	apiErr := &r2APIError{op: op}
	for _, e := range sdkErr.Errors {
		apiErr.errors = append(apiErr.errors, r2ResponseMessage{Code: e.Code, Message: e.Message})
	}
	return fmt.Errorf("%w (HTTP %d)", apiErr, sdkErr.StatusCode)
}
