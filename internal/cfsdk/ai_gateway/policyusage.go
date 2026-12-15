// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apiquery"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/param"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/requestconfig"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
)

// PolicyUsageService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPolicyUsageService] method instead.
type PolicyUsageService struct {
	Options []option.RequestOption
}

// NewPolicyUsageService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPolicyUsageService(opts ...option.RequestOption) (r *PolicyUsageService) {
	r = &PolicyUsageService{}
	r.Options = opts
	return
}

// Returns the spend and request count a policy matched in a time range, broken
// down by each value of the policy's actor dimensions. Costs are in USD. Without
// `end`, the range ends now. Without `start`, it starts at the beginning of the
// last `period` that starts before `end` for a `named-interval` limit, `window`
// seconds before `end` for a `fixed` or `sliding` limit, or 7 days before `end`
// for any other policy, and never more than 90 days before `end`. The range can't
// exceed 90 days.
func (r *PolicyUsageService) Get(ctx context.Context, gatewayID string, id string, params PolicyUsageGetParams, opts ...option.RequestOption) (res *PolicyUsageGetResponse, err error) {
	var env PolicyUsageGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/policies/%s/usage", params.AccountID, gatewayID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// The policy's usage.
type PolicyUsageGetResponse struct {
	// The end of the range used.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// The start of the range used.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// The total spend in USD.
	TotalCost float64 `json:"total_cost" api:"required"`
	// The total requests matched.
	TotalRequests int64 `json:"total_requests" api:"required"`
	// Usage per value, keyed by each dimension in the policy's actor.
	UsageByDimension map[string][]PolicyUsageGetResponseUsageByDimension `json:"usage_by_dimension" api:"required"`
	JSON             policyUsageGetResponseJSON                          `json:"-"`
}

// policyUsageGetResponseJSON contains the JSON metadata for the struct
// [PolicyUsageGetResponse]
type policyUsageGetResponseJSON struct {
	End              apijson.Field
	Start            apijson.Field
	TotalCost        apijson.Field
	TotalRequests    apijson.Field
	UsageByDimension apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *PolicyUsageGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyUsageGetResponseJSON) RawJSON() string {
	return r.raw
}

type PolicyUsageGetResponseUsageByDimension struct {
	// The spend in USD for this value.
	Cost float64 `json:"cost" api:"required"`
	// The requests matched for this value.
	Requests int64 `json:"requests" api:"required"`
	// A value of the actor's dimension.
	Value string                                     `json:"value" api:"required"`
	JSON  policyUsageGetResponseUsageByDimensionJSON `json:"-"`
}

// policyUsageGetResponseUsageByDimensionJSON contains the JSON metadata for the
// struct [PolicyUsageGetResponseUsageByDimension]
type policyUsageGetResponseUsageByDimensionJSON struct {
	Cost        apijson.Field
	Requests    apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyUsageGetResponseUsageByDimension) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyUsageGetResponseUsageByDimensionJSON) RawJSON() string {
	return r.raw
}

type PolicyUsageGetParams struct {
	// The account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// The end of the range. Defaults to now.
	End param.Field[time.Time] `query:"end" format:"date-time"`
	// The start of the range. The operation describes the default.
	Start param.Field[time.Time] `query:"start" format:"date-time"`
}

// URLQuery serializes [PolicyUsageGetParams]'s query parameters as `url.Values`.
func (r PolicyUsageGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PolicyUsageGetResponseEnvelope struct {
	// The policy's usage.
	Result PolicyUsageGetResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success PolicyUsageGetResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    policyUsageGetResponseEnvelopeJSON    `json:"-"`
}

// policyUsageGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [PolicyUsageGetResponseEnvelope]
type policyUsageGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyUsageGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyUsageGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the request succeeded.
type PolicyUsageGetResponseEnvelopeSuccess bool

const (
	PolicyUsageGetResponseEnvelopeSuccessTrue PolicyUsageGetResponseEnvelopeSuccess = true
)

func (r PolicyUsageGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PolicyUsageGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
