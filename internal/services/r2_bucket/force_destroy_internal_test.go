package r2_bucket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testAccountID = "0123456789abcdef0123456789abcdef"
	testBucket    = "bucket"
	testJobID     = "7f24658b-31d7-4b91-9a12-cb5a2c99b294"
	bucketPath    = "/accounts/" + testAccountID + "/r2/buckets/" + testBucket
	jobsPath      = bucketPath + "/jobs"
	jobPath       = jobsPath + "/" + testJobID
	objectsPath   = bucketPath + "/objects"
)

func init() {
	emptyJobPollInitial = time.Millisecond
	emptyJobPollMax = 2 * time.Millisecond
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *cloudflare.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken(strings.Repeat("x", 40)),
		option.WithMaxRetries(0),
	)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeResult(w http.ResponseWriter, result any) {
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

// writeFailure writes an R2 failure. The R2 API sends some failures, such as
// a missing object, with HTTP 200.
func writeFailure(w http.ResponseWriter, status int, code int, message string) {
	writeJSON(w, status, map[string]any{
		"success":  false,
		"errors":   []any{map[string]any{"code": code, "message": message}},
		"messages": []any{},
		"result":   nil,
	})
}

func job(status string, deleted int) map[string]any {
	return map[string]any{
		"id":           testJobID,
		"jobType":      "prefixDelete",
		"status":       status,
		"startTime":    "2026-01-01T00:00:00Z",
		"prefixDelete": map[string]any{"prefix": "", "deletedObjects": deleted, "isBucketClear": true},
	}
}

func objectList(keys ...string) []map[string]any {
	result := make([]map[string]any, 0, len(keys))
	for _, key := range keys {
		result = append(result, map[string]any{"key": key})
	}
	return result
}

// fakeJobAPI serves the job and object list endpoints. Create returns the
// first status, and each poll returns the next one.
type fakeJobAPI struct {
	t        *testing.T
	mu       sync.Mutex
	statuses []string
	remain   []string

	createBodies  []string
	polls         int
	lists         int
	jurisdictions []string
	paths         []string
}

func (a *fakeJobAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.jurisdictions = append(a.jurisdictions, r.Header.Get("cf-r2-jurisdiction"))
	a.paths = append(a.paths, r.Method+" "+r.URL.EscapedPath())

	next := func() string {
		status := a.statuses[0]
		if len(a.statuses) > 1 {
			a.statuses = a.statuses[1:]
		}
		return status
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == jobsPath:
		body, _ := io.ReadAll(r.Body)
		a.createBodies = append(a.createBodies, string(body))
		writeResult(w, job(next(), 0))
	case r.Method == http.MethodGet && r.URL.Path == jobPath:
		a.polls++
		writeResult(w, job(next(), 5*a.polls))
	case r.Method == http.MethodGet && r.URL.Path == objectsPath:
		a.lists++
		writeResult(w, objectList(a.remain...))
	default:
		a.t.Errorf("unexpected request %s %s", r.Method, r.URL.EscapedPath())
		http.Error(w, "unexpected request", http.StatusNotFound)
	}
}

func TestOnlyForceDestroyChanged(t *testing.T) {
	t.Parallel()
	state := &R2BucketModel{
		ID:           types.StringValue("b"),
		Name:         types.StringValue("b"),
		AccountID:    types.StringValue(testAccountID),
		Location:     types.StringValue("ENAM"),
		StorageClass: types.StringValue("Standard"),
		CreationDate: types.StringValue("2026-01-01T00:00:00Z"),
		Jurisdiction: types.StringValue("eu"),
		ForceDestroy: types.BoolNull(),
	}
	forceOnly := *state
	forceOnly.ForceDestroy = types.BoolValue(true)
	storageClass := forceOnly
	storageClass.StorageClass = types.StringValue("InfrequentAccess")
	unknownDate := forceOnly
	unknownDate.CreationDate = types.StringUnknown()

	cases := []struct {
		name string
		plan *R2BucketModel
		want bool
	}{
		{"force_destroy only", &forceOnly, true},
		{"storage_class too", &storageClass, false},
		{"unknown computed value", &unknownDate, false},
		{"nothing", state, true},
		{"nil plan", nil, false},
	}
	for _, c := range cases {
		if got := onlyForceDestroyChanged(c.plan, state); got != c.want {
			t.Errorf("%s: onlyForceDestroyChanged() = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestEmptyBucketWaitsForJob checks that the bucket is emptied with one
// prefix-delete job for the whole bucket, polled until it completes, and that
// the bucket is checked for leftover objects afterwards.
func TestEmptyBucketWaitsForJob(t *testing.T) {
	t.Parallel()
	api := &fakeJobAPI{t: t, statuses: []string{jobStatusEnqueued, jobStatusRunning, jobStatusCompleted}}
	client := newTestClient(t, api.serveHTTP)

	deleted, err := emptyBucket(context.Background(), client, testAccountID, testBucket, "eu")
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 10 {
		t.Errorf("deleted = %d, want 10 from the last poll", deleted)
	}
	if len(api.createBodies) != 1 {
		t.Fatalf("created %d jobs, want 1", len(api.createBodies))
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(api.createBodies[0]), &body); err != nil {
		t.Fatal(err)
	}
	if body["jobType"] != "prefixDelete" || body["prefix"] != "" || len(body) != 2 {
		t.Errorf("create body = %s, want a prefixDelete job with an empty prefix", api.createBodies[0])
	}
	if api.polls != 2 || api.lists != 1 {
		t.Errorf("polls = %d, lists = %d, want 2 and 1", api.polls, api.lists)
	}
	want := []string{"POST " + jobsPath, "GET " + jobPath, "GET " + jobPath, "GET " + objectsPath}
	if fmt.Sprint(api.paths) != fmt.Sprint(want) {
		t.Errorf("requests = %q, want %q", api.paths, want)
	}
	for i, j := range api.jurisdictions {
		if j != "eu" {
			t.Errorf("request %d sent jurisdiction %q, want eu", i, j)
		}
	}
}

// TestEmptyBucketJobCompletedAtOnce checks that a job that is already complete
// when it's created isn't polled.
func TestEmptyBucketJobCompletedAtOnce(t *testing.T) {
	t.Parallel()
	api := &fakeJobAPI{t: t, statuses: []string{jobStatusCompleted}}
	client := newTestClient(t, api.serveHTTP)

	if _, err := emptyBucket(context.Background(), client, testAccountID, testBucket, "default"); err != nil {
		t.Fatal(err)
	}
	if api.polls != 0 || api.lists != 1 {
		t.Errorf("polls = %d, lists = %d, want 0 and 1", api.polls, api.lists)
	}
}

// TestEmptyBucketJobFailed checks that a failed or cancelled job is an error
// and the bucket isn't listed.
func TestEmptyBucketJobFailed(t *testing.T) {
	t.Parallel()
	for _, status := range []string{jobStatusFailed, jobStatusCancelled, "SOMETHING_NEW"} {
		api := &fakeJobAPI{t: t, statuses: []string{jobStatusRunning, status}}
		client := newTestClient(t, api.serveHTTP)

		_, err := emptyBucket(context.Background(), client, testAccountID, testBucket, "default")
		if err == nil || !strings.Contains(err.Error(), status) {
			t.Errorf("%s: err = %v, want an error naming the status", status, err)
		}
		if api.lists != 0 {
			t.Errorf("%s: listed the bucket after the job ended", status)
		}
	}
}

// TestEmptyBucketReportsRemainingObjects checks that objects left after the
// job completes are an error that names them, so the bucket isn't deleted.
func TestEmptyBucketReportsRemainingObjects(t *testing.T) {
	t.Parallel()
	keys := make([]string, 0, remainingKeysShown+1)
	for i := range remainingKeysShown + 1 {
		keys = append(keys, fmt.Sprintf("locked/%02d", i))
	}
	api := &fakeJobAPI{t: t, statuses: []string{jobStatusCompleted}, remain: keys}
	client := newTestClient(t, api.serveHTTP)

	data := &R2BucketModel{AccountID: types.StringValue(testAccountID), Name: types.StringValue(testBucket), Jurisdiction: types.StringValue("default"), ForceDestroy: types.BoolValue(true)}
	diags := emptyBucketForDestroy(context.Background(), client, data)
	if !diags.HasError() {
		t.Fatal("want an error")
	}
	summary, detail := diags[0].Summary(), diags[0].Detail()
	if summary != "objects remain in the bucket" || !strings.Contains(detail, `"locked/00"`) || !strings.Contains(detail, `"locked/09"`) ||
		strings.Contains(detail, `"locked/10"`) || !strings.Contains(detail, "and more") || !strings.Contains(detail, "cloudflare_r2_bucket_lock") {
		t.Errorf("diagnostic = %q: %q", summary, detail)
	}
}

// TestEmptyBucketChecksSuccess checks that a response with success false is
// an error even when its HTTP status is 200, which the SDK doesn't treat as
// an error.
func TestEmptyBucketChecksSuccess(t *testing.T) {
	t.Parallel()
	for _, failing := range []string{"create", "poll", "list"} {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && failing == "create",
				r.URL.Path == jobPath && failing == "poll",
				r.URL.Path == objectsPath && failing == "list":
				writeFailure(w, http.StatusOK, 10001, "something went wrong")
			case r.Method == http.MethodPost:
				writeResult(w, job(jobStatusRunning, 0))
			case r.URL.Path == jobPath:
				writeResult(w, job(jobStatusCompleted, 1))
			default:
				writeResult(w, objectList())
			}
		})
		_, err := emptyBucket(context.Background(), client, testAccountID, testBucket, "default")
		var apiErr *r2APIError
		if !errors.As(err, &apiErr) || !apiErr.hasCode(10001) {
			t.Errorf("%s failing: err = %v, want an r2APIError with code 10001", failing, err)
		}
	}
}

// TestEmptyBucketForDestroyReportsJobConflicts checks the errors for a bucket
// with event notification rules and for a bucket at its job limit.
func TestEmptyBucketForDestroyReportsJobConflicts(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status  int
		code    int
		summary string
	}{
		{http.StatusConflict, r2ErrorEventNotifications, "bucket has event notification rules"},
		{http.StatusTooManyRequests, r2ErrorTooManyJobs, "bucket already has prefix-delete jobs running"},
	}
	for _, c := range cases {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeFailure(w, c.status, c.code, "conflict")
		})
		data := &R2BucketModel{AccountID: types.StringValue(testAccountID), Name: types.StringValue(testBucket), Jurisdiction: types.StringValue("default"), ForceDestroy: types.BoolValue(true)}
		diags := emptyBucketForDestroy(context.Background(), client, data)
		if !diags.HasError() || diags[0].Summary() != c.summary {
			t.Errorf("code %d: diagnostics = %v, want %q", c.code, diags, c.summary)
		}
	}
}

// TestEmptyBucketStopsOnCancel checks that waiting for the job stops when the
// context is cancelled.
func TestEmptyBucketStopsOnCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == jobPath {
			cancel()
		}
		writeResult(w, job(jobStatusRunning, 0))
	})

	_, err := emptyBucket(ctx, client, testAccountID, testBucket, "default")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestEmptyBucketForDestroySkipsWhenOff(t *testing.T) {
	t.Parallel()
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
	})
	for _, value := range []types.Bool{types.BoolNull(), types.BoolValue(false)} {
		data := &R2BucketModel{AccountID: types.StringValue(testAccountID), Name: types.StringValue(testBucket), ForceDestroy: value}
		if diags := emptyBucketForDestroy(context.Background(), client, data); diags.HasError() {
			t.Errorf("force_destroy=%v: %v", value, diags)
		}
	}
}
