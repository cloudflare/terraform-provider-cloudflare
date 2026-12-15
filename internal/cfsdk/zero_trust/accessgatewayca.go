// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/param"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/requestconfig"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
)

// AccessGatewayCAService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccessGatewayCAService] method instead.
type AccessGatewayCAService struct {
	Options []option.RequestOption
}

// NewAccessGatewayCAService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAccessGatewayCAService(opts ...option.RequestOption) (r *AccessGatewayCAService) {
	r = &AccessGatewayCAService{}
	r.Options = opts
	return
}

// Adds a new SSH Certificate Authority (CA). An account has at most one. Returns
// 409 with error code 12114 if the account already has one.
func (r *AccessGatewayCAService) New(ctx context.Context, body AccessGatewayCANewParams, opts ...option.RequestOption) (res *AccessGatewayCANewResponse, err error) {
	var env AccessGatewayCANewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/access/gateway_ca", body.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Gets the account's SSH Certificate Authority (CA). An account has at most one.
// Returns 404 with error code 12112 if the account has none.
func (r *AccessGatewayCAService) List(ctx context.Context, query AccessGatewayCAListParams, opts ...option.RequestOption) (res *AccessGatewayCAListResponse, err error) {
	var env AccessGatewayCAListResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/access/gateway_ca", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type AccessGatewayCANewResponse struct {
	// The key ID of this certificate.
	ID string `json:"id"`
	// The public key of this certificate.
	PublicKey string                         `json:"public_key"`
	JSON      accessGatewayCANewResponseJSON `json:"-"`
}

// accessGatewayCANewResponseJSON contains the JSON metadata for the struct
// [AccessGatewayCANewResponse]
type accessGatewayCANewResponseJSON struct {
	ID          apijson.Field
	PublicKey   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCANewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCANewResponseJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCAListResponse struct {
	// The key ID of this certificate.
	ID string `json:"id"`
	// The public key of this certificate.
	PublicKey string                          `json:"public_key"`
	JSON      accessGatewayCAListResponseJSON `json:"-"`
}

// accessGatewayCAListResponseJSON contains the JSON metadata for the struct
// [AccessGatewayCAListResponse]
type accessGatewayCAListResponseJSON struct {
	ID          apijson.Field
	PublicKey   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCAListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCAListResponseJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCANewParams struct {
	// Identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type AccessGatewayCANewResponseEnvelope struct {
	Errors   []AccessGatewayCANewResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []AccessGatewayCANewResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success AccessGatewayCANewResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  AccessGatewayCANewResponse                `json:"result"`
	JSON    accessGatewayCANewResponseEnvelopeJSON    `json:"-"`
}

// accessGatewayCANewResponseEnvelopeJSON contains the JSON metadata for the struct
// [AccessGatewayCANewResponseEnvelope]
type accessGatewayCANewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCANewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCANewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCANewResponseEnvelopeErrors struct {
	Code             int64                                          `json:"code" api:"required"`
	Message          string                                         `json:"message" api:"required"`
	DocumentationURL string                                         `json:"documentation_url"`
	Source           AccessGatewayCANewResponseEnvelopeErrorsSource `json:"source"`
	JSON             accessGatewayCANewResponseEnvelopeErrorsJSON   `json:"-"`
}

// accessGatewayCANewResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [AccessGatewayCANewResponseEnvelopeErrors]
type accessGatewayCANewResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccessGatewayCANewResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCANewResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCANewResponseEnvelopeErrorsSource struct {
	Pointer string                                             `json:"pointer"`
	JSON    accessGatewayCANewResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// accessGatewayCANewResponseEnvelopeErrorsSourceJSON contains the JSON metadata
// for the struct [AccessGatewayCANewResponseEnvelopeErrorsSource]
type accessGatewayCANewResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCANewResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCANewResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCANewResponseEnvelopeMessages struct {
	Code             int64                                            `json:"code" api:"required"`
	Message          string                                           `json:"message" api:"required"`
	DocumentationURL string                                           `json:"documentation_url"`
	Source           AccessGatewayCANewResponseEnvelopeMessagesSource `json:"source"`
	JSON             accessGatewayCANewResponseEnvelopeMessagesJSON   `json:"-"`
}

// accessGatewayCANewResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [AccessGatewayCANewResponseEnvelopeMessages]
type accessGatewayCANewResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccessGatewayCANewResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCANewResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCANewResponseEnvelopeMessagesSource struct {
	Pointer string                                               `json:"pointer"`
	JSON    accessGatewayCANewResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// accessGatewayCANewResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [AccessGatewayCANewResponseEnvelopeMessagesSource]
type accessGatewayCANewResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCANewResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCANewResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type AccessGatewayCANewResponseEnvelopeSuccess bool

const (
	AccessGatewayCANewResponseEnvelopeSuccessTrue AccessGatewayCANewResponseEnvelopeSuccess = true
)

func (r AccessGatewayCANewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case AccessGatewayCANewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type AccessGatewayCAListParams struct {
	// Identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type AccessGatewayCAListResponseEnvelope struct {
	Errors   []AccessGatewayCAListResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []AccessGatewayCAListResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success AccessGatewayCAListResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  AccessGatewayCAListResponse                `json:"result"`
	JSON    accessGatewayCAListResponseEnvelopeJSON    `json:"-"`
}

// accessGatewayCAListResponseEnvelopeJSON contains the JSON metadata for the
// struct [AccessGatewayCAListResponseEnvelope]
type accessGatewayCAListResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCAListResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCAListResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCAListResponseEnvelopeErrors struct {
	Code             int64                                           `json:"code" api:"required"`
	Message          string                                          `json:"message" api:"required"`
	DocumentationURL string                                          `json:"documentation_url"`
	Source           AccessGatewayCAListResponseEnvelopeErrorsSource `json:"source"`
	JSON             accessGatewayCAListResponseEnvelopeErrorsJSON   `json:"-"`
}

// accessGatewayCAListResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [AccessGatewayCAListResponseEnvelopeErrors]
type accessGatewayCAListResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccessGatewayCAListResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCAListResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCAListResponseEnvelopeErrorsSource struct {
	Pointer string                                              `json:"pointer"`
	JSON    accessGatewayCAListResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// accessGatewayCAListResponseEnvelopeErrorsSourceJSON contains the JSON metadata
// for the struct [AccessGatewayCAListResponseEnvelopeErrorsSource]
type accessGatewayCAListResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCAListResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCAListResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCAListResponseEnvelopeMessages struct {
	Code             int64                                             `json:"code" api:"required"`
	Message          string                                            `json:"message" api:"required"`
	DocumentationURL string                                            `json:"documentation_url"`
	Source           AccessGatewayCAListResponseEnvelopeMessagesSource `json:"source"`
	JSON             accessGatewayCAListResponseEnvelopeMessagesJSON   `json:"-"`
}

// accessGatewayCAListResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [AccessGatewayCAListResponseEnvelopeMessages]
type accessGatewayCAListResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccessGatewayCAListResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCAListResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type AccessGatewayCAListResponseEnvelopeMessagesSource struct {
	Pointer string                                                `json:"pointer"`
	JSON    accessGatewayCAListResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// accessGatewayCAListResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [AccessGatewayCAListResponseEnvelopeMessagesSource]
type accessGatewayCAListResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccessGatewayCAListResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accessGatewayCAListResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type AccessGatewayCAListResponseEnvelopeSuccess bool

const (
	AccessGatewayCAListResponseEnvelopeSuccessTrue AccessGatewayCAListResponseEnvelopeSuccess = true
)

func (r AccessGatewayCAListResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case AccessGatewayCAListResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
