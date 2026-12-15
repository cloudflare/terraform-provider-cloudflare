// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apiquery"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/param"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/requestconfig"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/packages/pagination"
	"github.com/tidwall/gjson"
)

// PolicyService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPolicyService] method instead.
type PolicyService struct {
	Options []option.RequestOption
	Usage   *PolicyUsageService
}

// NewPolicyService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewPolicyService(opts ...option.RequestOption) (r *PolicyService) {
	r = &PolicyService{}
	r.Options = opts
	r.Usage = NewPolicyUsageService(opts...)
	return
}

// Creates a policy on a gateway. It applies to requests within 15 minutes. A
// gateway can have up to 100 policies.
func (r *PolicyService) New(ctx context.Context, gatewayID string, params PolicyNewParams, opts ...option.RequestOption) (res *PolicyNewResponse, err error) {
	var env PolicyNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/policies", params.AccountID, gatewayID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Lists the policies on a gateway, oldest first.
func (r *PolicyService) List(ctx context.Context, gatewayID string, params PolicyListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[PolicyListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/policies", params.AccountID, gatewayID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Lists the policies on a gateway, oldest first.
func (r *PolicyService) ListAutoPaging(ctx context.Context, gatewayID string, params PolicyListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[PolicyListResponse] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, gatewayID, params, opts...))
}

// Deletes a policy from a gateway. It also discards the policy's draft, if any.
func (r *PolicyService) Delete(ctx context.Context, gatewayID string, id string, body PolicyDeleteParams, opts ...option.RequestOption) (res *PolicyDeleteResponse, err error) {
	var env PolicyDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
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
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/policies/%s", body.AccountID, gatewayID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Changes the fields you send. Each one replaces the stored field whole, and
// fields you leave out keep their values. The change applies to requests within 15
// minutes. It also discards the policy's draft, if any.
func (r *PolicyService) Edit(ctx context.Context, gatewayID string, id string, params PolicyEditParams, opts ...option.RequestOption) (res *PolicyEditResponse, err error) {
	var env PolicyEditResponseEnvelope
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
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/policies/%s", params.AccountID, gatewayID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves a policy on a gateway.
func (r *PolicyService) Get(ctx context.Context, gatewayID string, id string, query PolicyGetParams, opts ...option.RequestOption) (res *PolicyGetResponse, err error) {
	var env PolicyGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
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
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/policies/%s", query.AccountID, gatewayID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// The policy.
type PolicyNewResponse struct {
	// The policy ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// What the policy does to matching requests.
	Action PolicyNewResponseAction `json:"action" api:"required"`
	// Who the policy applies to: a template whose `{…}` parts are CEL, such as
	// `{cf.user.email}`. Each value gets its own spend limit.
	Actor string `json:"actor" api:"required"`
	// A CEL expression over `cf` and `metadata`; the policy applies when it is true.
	Condition string `json:"condition" api:"required"`
	// When the policy was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the policy applies to requests.
	Enabled bool `json:"enabled" api:"required"`
	// When the policy was last changed.
	ModifiedAt time.Time `json:"modified_at" api:"required" format:"date-time"`
	// A label for the policy.
	Name string `json:"name" api:"required"`
	// The requests the policy applies to. Omit both fields to match every request.
	Resource PolicyNewResponseResource `json:"resource" api:"required"`
	JSON     policyNewResponseJSON     `json:"-"`
}

// policyNewResponseJSON contains the JSON metadata for the struct
// [PolicyNewResponse]
type policyNewResponseJSON struct {
	ID          apijson.Field
	Action      apijson.Field
	Actor       apijson.Field
	Condition   apijson.Field
	CreatedAt   apijson.Field
	Enabled     apijson.Field
	ModifiedAt  apijson.Field
	Name        apijson.Field
	Resource    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyNewResponseJSON) RawJSON() string {
	return r.raw
}

// What the policy does to matching requests.
type PolicyNewResponseAction struct {
	// Allow matching requests with no limit.
	Type PolicyNewResponseActionType `json:"type" api:"required"`
	// This field can have the runtime type of [[]PolicyNewResponseActionObjectAlert].
	Alerts interface{} `json:"alerts"`
	// The spend limit in USD.
	Amount float64 `json:"amount"`
	// When true, block requests that do not match `resource` instead.
	Except bool `json:"except"`
	// A UTC calendar period. Required for `named-interval`, and only for it.
	Period PolicyNewResponseActionPeriod `json:"period"`
	// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
	// every `window` seconds, and `named-interval` resets at the start of each
	// `period`.
	Technique PolicyNewResponseActionTechnique `json:"technique"`
	// The window length in seconds. Required for `fixed` and `sliding`, and only for
	// them.
	Window int64                       `json:"window"`
	JSON   policyNewResponseActionJSON `json:"-"`
	union  PolicyNewResponseActionUnion
}

// policyNewResponseActionJSON contains the JSON metadata for the struct
// [PolicyNewResponseAction]
type policyNewResponseActionJSON struct {
	Type        apijson.Field
	Alerts      apijson.Field
	Amount      apijson.Field
	Except      apijson.Field
	Period      apijson.Field
	Technique   apijson.Field
	Window      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r policyNewResponseActionJSON) RawJSON() string {
	return r.raw
}

func (r *PolicyNewResponseAction) UnmarshalJSON(data []byte) (err error) {
	*r = PolicyNewResponseAction{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [PolicyNewResponseActionUnion] interface which you can cast to
// the specific types for more type safety.
//
// Possible runtime types of the union are [PolicyNewResponseActionType],
// [PolicyNewResponseActionObject], [PolicyNewResponseActionObject].
func (r PolicyNewResponseAction) AsUnion() PolicyNewResponseActionUnion {
	return r.union
}

// What the policy does to matching requests.
//
// Union satisfied by [PolicyNewResponseActionType],
// [PolicyNewResponseActionObject] or [PolicyNewResponseActionObject].
type PolicyNewResponseActionUnion interface {
	implementsPolicyNewResponseAction()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PolicyNewResponseActionUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyNewResponseActionType{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyNewResponseActionObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyNewResponseActionObject{}),
		},
	)
}

type PolicyNewResponseActionType struct {
	// Allow matching requests with no limit.
	Type PolicyNewResponseActionTypeType `json:"type" api:"required"`
	JSON policyNewResponseActionTypeJSON `json:"-"`
}

// policyNewResponseActionTypeJSON contains the JSON metadata for the struct
// [PolicyNewResponseActionType]
type policyNewResponseActionTypeJSON struct {
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyNewResponseActionType) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyNewResponseActionTypeJSON) RawJSON() string {
	return r.raw
}

func (r PolicyNewResponseActionType) implementsPolicyNewResponseAction() {}

// Allow matching requests with no limit.
type PolicyNewResponseActionTypeType string

const (
	PolicyNewResponseActionTypeTypeNoLimit PolicyNewResponseActionTypeType = "no-limit"
)

func (r PolicyNewResponseActionTypeType) IsKnown() bool {
	switch r {
	case PolicyNewResponseActionTypeTypeNoLimit:
		return true
	}
	return false
}

type PolicyNewResponseActionObject struct {
	// Block matching requests.
	Type PolicyNewResponseActionObjectType `json:"type" api:"required"`
	// When true, block requests that do not match `resource` instead.
	Except bool                              `json:"except"`
	JSON   policyNewResponseActionObjectJSON `json:"-"`
}

// policyNewResponseActionObjectJSON contains the JSON metadata for the struct
// [PolicyNewResponseActionObject]
type policyNewResponseActionObjectJSON struct {
	Type        apijson.Field
	Except      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyNewResponseActionObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyNewResponseActionObjectJSON) RawJSON() string {
	return r.raw
}

func (r PolicyNewResponseActionObject) implementsPolicyNewResponseAction() {}

// Block matching requests.
type PolicyNewResponseActionObjectType string

const (
	PolicyNewResponseActionObjectTypeBlock PolicyNewResponseActionObjectType = "block"
)

func (r PolicyNewResponseActionObjectType) IsKnown() bool {
	switch r {
	case PolicyNewResponseActionObjectTypeBlock:
		return true
	}
	return false
}

// A UTC calendar period. Required for `named-interval`, and only for it.
type PolicyNewResponseActionPeriod string

const (
	PolicyNewResponseActionPeriodMonthly PolicyNewResponseActionPeriod = "monthly"
	PolicyNewResponseActionPeriodWeekly  PolicyNewResponseActionPeriod = "weekly"
	PolicyNewResponseActionPeriodDaily   PolicyNewResponseActionPeriod = "daily"
	PolicyNewResponseActionPeriodHourly  PolicyNewResponseActionPeriod = "hourly"
)

func (r PolicyNewResponseActionPeriod) IsKnown() bool {
	switch r {
	case PolicyNewResponseActionPeriodMonthly, PolicyNewResponseActionPeriodWeekly, PolicyNewResponseActionPeriodDaily, PolicyNewResponseActionPeriodHourly:
		return true
	}
	return false
}

// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
// every `window` seconds, and `named-interval` resets at the start of each
// `period`.
type PolicyNewResponseActionTechnique string

const (
	PolicyNewResponseActionTechniqueFixed         PolicyNewResponseActionTechnique = "fixed"
	PolicyNewResponseActionTechniqueSliding       PolicyNewResponseActionTechnique = "sliding"
	PolicyNewResponseActionTechniqueNamedInterval PolicyNewResponseActionTechnique = "named-interval"
)

func (r PolicyNewResponseActionTechnique) IsKnown() bool {
	switch r {
	case PolicyNewResponseActionTechniqueFixed, PolicyNewResponseActionTechniqueSliding, PolicyNewResponseActionTechniqueNamedInterval:
		return true
	}
	return false
}

// The requests the policy applies to. Omit both fields to match every request.
type PolicyNewResponseResource struct {
	// The models to match. Omit to match every model.
	Models []string `json:"models"`
	// The providers to match. Omit to match every provider. With `models`, list
	// exactly one.
	Providers []string                      `json:"providers"`
	JSON      policyNewResponseResourceJSON `json:"-"`
}

// policyNewResponseResourceJSON contains the JSON metadata for the struct
// [PolicyNewResponseResource]
type policyNewResponseResourceJSON struct {
	Models      apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyNewResponseResource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyNewResponseResourceJSON) RawJSON() string {
	return r.raw
}

type PolicyListResponse struct {
	// The policy ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// What the policy does to matching requests.
	Action PolicyListResponseAction `json:"action" api:"required"`
	// Who the policy applies to: a template whose `{…}` parts are CEL, such as
	// `{cf.user.email}`. Each value gets its own spend limit.
	Actor string `json:"actor" api:"required"`
	// A CEL expression over `cf` and `metadata`; the policy applies when it is true.
	Condition string `json:"condition" api:"required"`
	// When the policy was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the policy applies to requests.
	Enabled bool `json:"enabled" api:"required"`
	// When the policy was last changed.
	ModifiedAt time.Time `json:"modified_at" api:"required" format:"date-time"`
	// A label for the policy.
	Name string `json:"name" api:"required"`
	// The requests the policy applies to. Omit both fields to match every request.
	Resource PolicyListResponseResource `json:"resource" api:"required"`
	JSON     policyListResponseJSON     `json:"-"`
}

// policyListResponseJSON contains the JSON metadata for the struct
// [PolicyListResponse]
type policyListResponseJSON struct {
	ID          apijson.Field
	Action      apijson.Field
	Actor       apijson.Field
	Condition   apijson.Field
	CreatedAt   apijson.Field
	Enabled     apijson.Field
	ModifiedAt  apijson.Field
	Name        apijson.Field
	Resource    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyListResponseJSON) RawJSON() string {
	return r.raw
}

// What the policy does to matching requests.
type PolicyListResponseAction struct {
	// Allow matching requests with no limit.
	Type PolicyListResponseActionType `json:"type" api:"required"`
	// This field can have the runtime type of [[]PolicyListResponseActionObjectAlert].
	Alerts interface{} `json:"alerts"`
	// The spend limit in USD.
	Amount float64 `json:"amount"`
	// When true, block requests that do not match `resource` instead.
	Except bool `json:"except"`
	// A UTC calendar period. Required for `named-interval`, and only for it.
	Period PolicyListResponseActionPeriod `json:"period"`
	// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
	// every `window` seconds, and `named-interval` resets at the start of each
	// `period`.
	Technique PolicyListResponseActionTechnique `json:"technique"`
	// The window length in seconds. Required for `fixed` and `sliding`, and only for
	// them.
	Window int64                        `json:"window"`
	JSON   policyListResponseActionJSON `json:"-"`
	union  PolicyListResponseActionUnion
}

// policyListResponseActionJSON contains the JSON metadata for the struct
// [PolicyListResponseAction]
type policyListResponseActionJSON struct {
	Type        apijson.Field
	Alerts      apijson.Field
	Amount      apijson.Field
	Except      apijson.Field
	Period      apijson.Field
	Technique   apijson.Field
	Window      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r policyListResponseActionJSON) RawJSON() string {
	return r.raw
}

func (r *PolicyListResponseAction) UnmarshalJSON(data []byte) (err error) {
	*r = PolicyListResponseAction{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [PolicyListResponseActionUnion] interface which you can cast
// to the specific types for more type safety.
//
// Possible runtime types of the union are [PolicyListResponseActionType],
// [PolicyListResponseActionObject], [PolicyListResponseActionObject].
func (r PolicyListResponseAction) AsUnion() PolicyListResponseActionUnion {
	return r.union
}

// What the policy does to matching requests.
//
// Union satisfied by [PolicyListResponseActionType],
// [PolicyListResponseActionObject] or [PolicyListResponseActionObject].
type PolicyListResponseActionUnion interface {
	implementsPolicyListResponseAction()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PolicyListResponseActionUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyListResponseActionType{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyListResponseActionObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyListResponseActionObject{}),
		},
	)
}

type PolicyListResponseActionType struct {
	// Allow matching requests with no limit.
	Type PolicyListResponseActionTypeType `json:"type" api:"required"`
	JSON policyListResponseActionTypeJSON `json:"-"`
}

// policyListResponseActionTypeJSON contains the JSON metadata for the struct
// [PolicyListResponseActionType]
type policyListResponseActionTypeJSON struct {
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyListResponseActionType) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyListResponseActionTypeJSON) RawJSON() string {
	return r.raw
}

func (r PolicyListResponseActionType) implementsPolicyListResponseAction() {}

// Allow matching requests with no limit.
type PolicyListResponseActionTypeType string

const (
	PolicyListResponseActionTypeTypeNoLimit PolicyListResponseActionTypeType = "no-limit"
)

func (r PolicyListResponseActionTypeType) IsKnown() bool {
	switch r {
	case PolicyListResponseActionTypeTypeNoLimit:
		return true
	}
	return false
}

type PolicyListResponseActionObject struct {
	// Block matching requests.
	Type PolicyListResponseActionObjectType `json:"type" api:"required"`
	// When true, block requests that do not match `resource` instead.
	Except bool                               `json:"except"`
	JSON   policyListResponseActionObjectJSON `json:"-"`
}

// policyListResponseActionObjectJSON contains the JSON metadata for the struct
// [PolicyListResponseActionObject]
type policyListResponseActionObjectJSON struct {
	Type        apijson.Field
	Except      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyListResponseActionObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyListResponseActionObjectJSON) RawJSON() string {
	return r.raw
}

func (r PolicyListResponseActionObject) implementsPolicyListResponseAction() {}

// Block matching requests.
type PolicyListResponseActionObjectType string

const (
	PolicyListResponseActionObjectTypeBlock PolicyListResponseActionObjectType = "block"
)

func (r PolicyListResponseActionObjectType) IsKnown() bool {
	switch r {
	case PolicyListResponseActionObjectTypeBlock:
		return true
	}
	return false
}

// A UTC calendar period. Required for `named-interval`, and only for it.
type PolicyListResponseActionPeriod string

const (
	PolicyListResponseActionPeriodMonthly PolicyListResponseActionPeriod = "monthly"
	PolicyListResponseActionPeriodWeekly  PolicyListResponseActionPeriod = "weekly"
	PolicyListResponseActionPeriodDaily   PolicyListResponseActionPeriod = "daily"
	PolicyListResponseActionPeriodHourly  PolicyListResponseActionPeriod = "hourly"
)

func (r PolicyListResponseActionPeriod) IsKnown() bool {
	switch r {
	case PolicyListResponseActionPeriodMonthly, PolicyListResponseActionPeriodWeekly, PolicyListResponseActionPeriodDaily, PolicyListResponseActionPeriodHourly:
		return true
	}
	return false
}

// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
// every `window` seconds, and `named-interval` resets at the start of each
// `period`.
type PolicyListResponseActionTechnique string

const (
	PolicyListResponseActionTechniqueFixed         PolicyListResponseActionTechnique = "fixed"
	PolicyListResponseActionTechniqueSliding       PolicyListResponseActionTechnique = "sliding"
	PolicyListResponseActionTechniqueNamedInterval PolicyListResponseActionTechnique = "named-interval"
)

func (r PolicyListResponseActionTechnique) IsKnown() bool {
	switch r {
	case PolicyListResponseActionTechniqueFixed, PolicyListResponseActionTechniqueSliding, PolicyListResponseActionTechniqueNamedInterval:
		return true
	}
	return false
}

// The requests the policy applies to. Omit both fields to match every request.
type PolicyListResponseResource struct {
	// The models to match. Omit to match every model.
	Models []string `json:"models"`
	// The providers to match. Omit to match every provider. With `models`, list
	// exactly one.
	Providers []string                       `json:"providers"`
	JSON      policyListResponseResourceJSON `json:"-"`
}

// policyListResponseResourceJSON contains the JSON metadata for the struct
// [PolicyListResponseResource]
type policyListResponseResourceJSON struct {
	Models      apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyListResponseResource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyListResponseResourceJSON) RawJSON() string {
	return r.raw
}

// The deleted policy.
type PolicyDeleteResponse struct {
	// The ID of the deleted policy.
	ID   string                   `json:"id" api:"required"`
	JSON policyDeleteResponseJSON `json:"-"`
}

// policyDeleteResponseJSON contains the JSON metadata for the struct
// [PolicyDeleteResponse]
type policyDeleteResponseJSON struct {
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyDeleteResponseJSON) RawJSON() string {
	return r.raw
}

// The policy.
type PolicyEditResponse struct {
	// The policy ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// What the policy does to matching requests.
	Action PolicyEditResponseAction `json:"action" api:"required"`
	// Who the policy applies to: a template whose `{…}` parts are CEL, such as
	// `{cf.user.email}`. Each value gets its own spend limit.
	Actor string `json:"actor" api:"required"`
	// A CEL expression over `cf` and `metadata`; the policy applies when it is true.
	Condition string `json:"condition" api:"required"`
	// When the policy was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the policy applies to requests.
	Enabled bool `json:"enabled" api:"required"`
	// When the policy was last changed.
	ModifiedAt time.Time `json:"modified_at" api:"required" format:"date-time"`
	// A label for the policy.
	Name string `json:"name" api:"required"`
	// The requests the policy applies to. Omit both fields to match every request.
	Resource PolicyEditResponseResource `json:"resource" api:"required"`
	JSON     policyEditResponseJSON     `json:"-"`
}

// policyEditResponseJSON contains the JSON metadata for the struct
// [PolicyEditResponse]
type policyEditResponseJSON struct {
	ID          apijson.Field
	Action      apijson.Field
	Actor       apijson.Field
	Condition   apijson.Field
	CreatedAt   apijson.Field
	Enabled     apijson.Field
	ModifiedAt  apijson.Field
	Name        apijson.Field
	Resource    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEditResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEditResponseJSON) RawJSON() string {
	return r.raw
}

// What the policy does to matching requests.
type PolicyEditResponseAction struct {
	// Allow matching requests with no limit.
	Type PolicyEditResponseActionType `json:"type" api:"required"`
	// This field can have the runtime type of [[]PolicyEditResponseActionObjectAlert].
	Alerts interface{} `json:"alerts"`
	// The spend limit in USD.
	Amount float64 `json:"amount"`
	// When true, block requests that do not match `resource` instead.
	Except bool `json:"except"`
	// A UTC calendar period. Required for `named-interval`, and only for it.
	Period PolicyEditResponseActionPeriod `json:"period"`
	// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
	// every `window` seconds, and `named-interval` resets at the start of each
	// `period`.
	Technique PolicyEditResponseActionTechnique `json:"technique"`
	// The window length in seconds. Required for `fixed` and `sliding`, and only for
	// them.
	Window int64                        `json:"window"`
	JSON   policyEditResponseActionJSON `json:"-"`
	union  PolicyEditResponseActionUnion
}

// policyEditResponseActionJSON contains the JSON metadata for the struct
// [PolicyEditResponseAction]
type policyEditResponseActionJSON struct {
	Type        apijson.Field
	Alerts      apijson.Field
	Amount      apijson.Field
	Except      apijson.Field
	Period      apijson.Field
	Technique   apijson.Field
	Window      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r policyEditResponseActionJSON) RawJSON() string {
	return r.raw
}

func (r *PolicyEditResponseAction) UnmarshalJSON(data []byte) (err error) {
	*r = PolicyEditResponseAction{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [PolicyEditResponseActionUnion] interface which you can cast
// to the specific types for more type safety.
//
// Possible runtime types of the union are [PolicyEditResponseActionType],
// [PolicyEditResponseActionObject], [PolicyEditResponseActionObject].
func (r PolicyEditResponseAction) AsUnion() PolicyEditResponseActionUnion {
	return r.union
}

// What the policy does to matching requests.
//
// Union satisfied by [PolicyEditResponseActionType],
// [PolicyEditResponseActionObject] or [PolicyEditResponseActionObject].
type PolicyEditResponseActionUnion interface {
	implementsPolicyEditResponseAction()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PolicyEditResponseActionUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyEditResponseActionType{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyEditResponseActionObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyEditResponseActionObject{}),
		},
	)
}

type PolicyEditResponseActionType struct {
	// Allow matching requests with no limit.
	Type PolicyEditResponseActionTypeType `json:"type" api:"required"`
	JSON policyEditResponseActionTypeJSON `json:"-"`
}

// policyEditResponseActionTypeJSON contains the JSON metadata for the struct
// [PolicyEditResponseActionType]
type policyEditResponseActionTypeJSON struct {
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEditResponseActionType) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEditResponseActionTypeJSON) RawJSON() string {
	return r.raw
}

func (r PolicyEditResponseActionType) implementsPolicyEditResponseAction() {}

// Allow matching requests with no limit.
type PolicyEditResponseActionTypeType string

const (
	PolicyEditResponseActionTypeTypeNoLimit PolicyEditResponseActionTypeType = "no-limit"
)

func (r PolicyEditResponseActionTypeType) IsKnown() bool {
	switch r {
	case PolicyEditResponseActionTypeTypeNoLimit:
		return true
	}
	return false
}

type PolicyEditResponseActionObject struct {
	// Block matching requests.
	Type PolicyEditResponseActionObjectType `json:"type" api:"required"`
	// When true, block requests that do not match `resource` instead.
	Except bool                               `json:"except"`
	JSON   policyEditResponseActionObjectJSON `json:"-"`
}

// policyEditResponseActionObjectJSON contains the JSON metadata for the struct
// [PolicyEditResponseActionObject]
type policyEditResponseActionObjectJSON struct {
	Type        apijson.Field
	Except      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEditResponseActionObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEditResponseActionObjectJSON) RawJSON() string {
	return r.raw
}

func (r PolicyEditResponseActionObject) implementsPolicyEditResponseAction() {}

// Block matching requests.
type PolicyEditResponseActionObjectType string

const (
	PolicyEditResponseActionObjectTypeBlock PolicyEditResponseActionObjectType = "block"
)

func (r PolicyEditResponseActionObjectType) IsKnown() bool {
	switch r {
	case PolicyEditResponseActionObjectTypeBlock:
		return true
	}
	return false
}

// A UTC calendar period. Required for `named-interval`, and only for it.
type PolicyEditResponseActionPeriod string

const (
	PolicyEditResponseActionPeriodMonthly PolicyEditResponseActionPeriod = "monthly"
	PolicyEditResponseActionPeriodWeekly  PolicyEditResponseActionPeriod = "weekly"
	PolicyEditResponseActionPeriodDaily   PolicyEditResponseActionPeriod = "daily"
	PolicyEditResponseActionPeriodHourly  PolicyEditResponseActionPeriod = "hourly"
)

func (r PolicyEditResponseActionPeriod) IsKnown() bool {
	switch r {
	case PolicyEditResponseActionPeriodMonthly, PolicyEditResponseActionPeriodWeekly, PolicyEditResponseActionPeriodDaily, PolicyEditResponseActionPeriodHourly:
		return true
	}
	return false
}

// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
// every `window` seconds, and `named-interval` resets at the start of each
// `period`.
type PolicyEditResponseActionTechnique string

const (
	PolicyEditResponseActionTechniqueFixed         PolicyEditResponseActionTechnique = "fixed"
	PolicyEditResponseActionTechniqueSliding       PolicyEditResponseActionTechnique = "sliding"
	PolicyEditResponseActionTechniqueNamedInterval PolicyEditResponseActionTechnique = "named-interval"
)

func (r PolicyEditResponseActionTechnique) IsKnown() bool {
	switch r {
	case PolicyEditResponseActionTechniqueFixed, PolicyEditResponseActionTechniqueSliding, PolicyEditResponseActionTechniqueNamedInterval:
		return true
	}
	return false
}

// The requests the policy applies to. Omit both fields to match every request.
type PolicyEditResponseResource struct {
	// The models to match. Omit to match every model.
	Models []string `json:"models"`
	// The providers to match. Omit to match every provider. With `models`, list
	// exactly one.
	Providers []string                       `json:"providers"`
	JSON      policyEditResponseResourceJSON `json:"-"`
}

// policyEditResponseResourceJSON contains the JSON metadata for the struct
// [PolicyEditResponseResource]
type policyEditResponseResourceJSON struct {
	Models      apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEditResponseResource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEditResponseResourceJSON) RawJSON() string {
	return r.raw
}

// The policy.
type PolicyGetResponse struct {
	// The policy ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// What the policy does to matching requests.
	Action PolicyGetResponseAction `json:"action" api:"required"`
	// Who the policy applies to: a template whose `{…}` parts are CEL, such as
	// `{cf.user.email}`. Each value gets its own spend limit.
	Actor string `json:"actor" api:"required"`
	// A CEL expression over `cf` and `metadata`; the policy applies when it is true.
	Condition string `json:"condition" api:"required"`
	// When the policy was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the policy applies to requests.
	Enabled bool `json:"enabled" api:"required"`
	// When the policy was last changed.
	ModifiedAt time.Time `json:"modified_at" api:"required" format:"date-time"`
	// A label for the policy.
	Name string `json:"name" api:"required"`
	// The requests the policy applies to. Omit both fields to match every request.
	Resource PolicyGetResponseResource `json:"resource" api:"required"`
	JSON     policyGetResponseJSON     `json:"-"`
}

// policyGetResponseJSON contains the JSON metadata for the struct
// [PolicyGetResponse]
type policyGetResponseJSON struct {
	ID          apijson.Field
	Action      apijson.Field
	Actor       apijson.Field
	Condition   apijson.Field
	CreatedAt   apijson.Field
	Enabled     apijson.Field
	ModifiedAt  apijson.Field
	Name        apijson.Field
	Resource    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyGetResponseJSON) RawJSON() string {
	return r.raw
}

// What the policy does to matching requests.
type PolicyGetResponseAction struct {
	// Allow matching requests with no limit.
	Type PolicyGetResponseActionType `json:"type" api:"required"`
	// This field can have the runtime type of [[]PolicyGetResponseActionObjectAlert].
	Alerts interface{} `json:"alerts"`
	// The spend limit in USD.
	Amount float64 `json:"amount"`
	// When true, block requests that do not match `resource` instead.
	Except bool `json:"except"`
	// A UTC calendar period. Required for `named-interval`, and only for it.
	Period PolicyGetResponseActionPeriod `json:"period"`
	// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
	// every `window` seconds, and `named-interval` resets at the start of each
	// `period`.
	Technique PolicyGetResponseActionTechnique `json:"technique"`
	// The window length in seconds. Required for `fixed` and `sliding`, and only for
	// them.
	Window int64                       `json:"window"`
	JSON   policyGetResponseActionJSON `json:"-"`
	union  PolicyGetResponseActionUnion
}

// policyGetResponseActionJSON contains the JSON metadata for the struct
// [PolicyGetResponseAction]
type policyGetResponseActionJSON struct {
	Type        apijson.Field
	Alerts      apijson.Field
	Amount      apijson.Field
	Except      apijson.Field
	Period      apijson.Field
	Technique   apijson.Field
	Window      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r policyGetResponseActionJSON) RawJSON() string {
	return r.raw
}

func (r *PolicyGetResponseAction) UnmarshalJSON(data []byte) (err error) {
	*r = PolicyGetResponseAction{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [PolicyGetResponseActionUnion] interface which you can cast to
// the specific types for more type safety.
//
// Possible runtime types of the union are [PolicyGetResponseActionType],
// [PolicyGetResponseActionObject], [PolicyGetResponseActionObject].
func (r PolicyGetResponseAction) AsUnion() PolicyGetResponseActionUnion {
	return r.union
}

// What the policy does to matching requests.
//
// Union satisfied by [PolicyGetResponseActionType],
// [PolicyGetResponseActionObject] or [PolicyGetResponseActionObject].
type PolicyGetResponseActionUnion interface {
	implementsPolicyGetResponseAction()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PolicyGetResponseActionUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyGetResponseActionType{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyGetResponseActionObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PolicyGetResponseActionObject{}),
		},
	)
}

type PolicyGetResponseActionType struct {
	// Allow matching requests with no limit.
	Type PolicyGetResponseActionTypeType `json:"type" api:"required"`
	JSON policyGetResponseActionTypeJSON `json:"-"`
}

// policyGetResponseActionTypeJSON contains the JSON metadata for the struct
// [PolicyGetResponseActionType]
type policyGetResponseActionTypeJSON struct {
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyGetResponseActionType) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyGetResponseActionTypeJSON) RawJSON() string {
	return r.raw
}

func (r PolicyGetResponseActionType) implementsPolicyGetResponseAction() {}

// Allow matching requests with no limit.
type PolicyGetResponseActionTypeType string

const (
	PolicyGetResponseActionTypeTypeNoLimit PolicyGetResponseActionTypeType = "no-limit"
)

func (r PolicyGetResponseActionTypeType) IsKnown() bool {
	switch r {
	case PolicyGetResponseActionTypeTypeNoLimit:
		return true
	}
	return false
}

type PolicyGetResponseActionObject struct {
	// Block matching requests.
	Type PolicyGetResponseActionObjectType `json:"type" api:"required"`
	// When true, block requests that do not match `resource` instead.
	Except bool                              `json:"except"`
	JSON   policyGetResponseActionObjectJSON `json:"-"`
}

// policyGetResponseActionObjectJSON contains the JSON metadata for the struct
// [PolicyGetResponseActionObject]
type policyGetResponseActionObjectJSON struct {
	Type        apijson.Field
	Except      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyGetResponseActionObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyGetResponseActionObjectJSON) RawJSON() string {
	return r.raw
}

func (r PolicyGetResponseActionObject) implementsPolicyGetResponseAction() {}

// Block matching requests.
type PolicyGetResponseActionObjectType string

const (
	PolicyGetResponseActionObjectTypeBlock PolicyGetResponseActionObjectType = "block"
)

func (r PolicyGetResponseActionObjectType) IsKnown() bool {
	switch r {
	case PolicyGetResponseActionObjectTypeBlock:
		return true
	}
	return false
}

// A UTC calendar period. Required for `named-interval`, and only for it.
type PolicyGetResponseActionPeriod string

const (
	PolicyGetResponseActionPeriodMonthly PolicyGetResponseActionPeriod = "monthly"
	PolicyGetResponseActionPeriodWeekly  PolicyGetResponseActionPeriod = "weekly"
	PolicyGetResponseActionPeriodDaily   PolicyGetResponseActionPeriod = "daily"
	PolicyGetResponseActionPeriodHourly  PolicyGetResponseActionPeriod = "hourly"
)

func (r PolicyGetResponseActionPeriod) IsKnown() bool {
	switch r {
	case PolicyGetResponseActionPeriodMonthly, PolicyGetResponseActionPeriodWeekly, PolicyGetResponseActionPeriodDaily, PolicyGetResponseActionPeriodHourly:
		return true
	}
	return false
}

// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
// every `window` seconds, and `named-interval` resets at the start of each
// `period`.
type PolicyGetResponseActionTechnique string

const (
	PolicyGetResponseActionTechniqueFixed         PolicyGetResponseActionTechnique = "fixed"
	PolicyGetResponseActionTechniqueSliding       PolicyGetResponseActionTechnique = "sliding"
	PolicyGetResponseActionTechniqueNamedInterval PolicyGetResponseActionTechnique = "named-interval"
)

func (r PolicyGetResponseActionTechnique) IsKnown() bool {
	switch r {
	case PolicyGetResponseActionTechniqueFixed, PolicyGetResponseActionTechniqueSliding, PolicyGetResponseActionTechniqueNamedInterval:
		return true
	}
	return false
}

// The requests the policy applies to. Omit both fields to match every request.
type PolicyGetResponseResource struct {
	// The models to match. Omit to match every model.
	Models []string `json:"models"`
	// The providers to match. Omit to match every provider. With `models`, list
	// exactly one.
	Providers []string                      `json:"providers"`
	JSON      policyGetResponseResourceJSON `json:"-"`
}

// policyGetResponseResourceJSON contains the JSON metadata for the struct
// [PolicyGetResponseResource]
type policyGetResponseResourceJSON struct {
	Models      apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyGetResponseResource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyGetResponseResourceJSON) RawJSON() string {
	return r.raw
}

type PolicyNewParams struct {
	// The account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// What the policy does to matching requests.
	Action param.Field[PolicyNewParamsActionUnion] `json:"action" api:"required"`
	// Who the policy applies to: a template whose `{…}` parts are CEL, such as
	// `{cf.user.email}`. Each value gets its own spend limit.
	Actor param.Field[string] `json:"actor" api:"required"`
	// A CEL expression over `cf` and `metadata`; the policy applies when it is true.
	Condition param.Field[string] `json:"condition" api:"required"`
	// A label for the policy.
	Name param.Field[string] `json:"name" api:"required"`
	// The requests the policy applies to. Omit both fields to match every request.
	Resource param.Field[PolicyNewParamsResource] `json:"resource" api:"required"`
	// Whether the policy applies to requests. Defaults to true.
	Enabled param.Field[bool] `json:"enabled"`
}

func (r PolicyNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// What the policy does to matching requests.
type PolicyNewParamsAction struct {
	// Allow matching requests with no limit.
	Type   param.Field[PolicyNewParamsActionType] `json:"type" api:"required"`
	Alerts param.Field[interface{}]               `json:"alerts"`
	// The spend limit in USD.
	Amount param.Field[float64] `json:"amount"`
	// When true, block requests that do not match `resource` instead.
	Except param.Field[bool] `json:"except"`
	// A UTC calendar period. Required for `named-interval`, and only for it.
	Period param.Field[PolicyNewParamsActionPeriod] `json:"period"`
	// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
	// every `window` seconds, and `named-interval` resets at the start of each
	// `period`.
	Technique param.Field[PolicyNewParamsActionTechnique] `json:"technique"`
	// The window length in seconds. Required for `fixed` and `sliding`, and only for
	// them.
	Window param.Field[int64] `json:"window"`
}

func (r PolicyNewParamsAction) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PolicyNewParamsAction) implementsPolicyNewParamsActionUnion() {}

// What the policy does to matching requests.
//
// Satisfied by [ai_gateway.PolicyNewParamsActionType],
// [ai_gateway.PolicyNewParamsActionObject],
// [ai_gateway.PolicyNewParamsActionObject], [PolicyNewParamsAction].
type PolicyNewParamsActionUnion interface {
	implementsPolicyNewParamsActionUnion()
}

type PolicyNewParamsActionType struct {
	// Allow matching requests with no limit.
	Type param.Field[PolicyNewParamsActionTypeType] `json:"type" api:"required"`
}

func (r PolicyNewParamsActionType) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PolicyNewParamsActionType) implementsPolicyNewParamsActionUnion() {}

// Allow matching requests with no limit.
type PolicyNewParamsActionTypeType string

const (
	PolicyNewParamsActionTypeTypeNoLimit PolicyNewParamsActionTypeType = "no-limit"
)

func (r PolicyNewParamsActionTypeType) IsKnown() bool {
	switch r {
	case PolicyNewParamsActionTypeTypeNoLimit:
		return true
	}
	return false
}

type PolicyNewParamsActionObject struct {
	// Block matching requests.
	Type param.Field[PolicyNewParamsActionObjectType] `json:"type" api:"required"`
	// When true, block requests that do not match `resource` instead.
	Except param.Field[bool] `json:"except"`
}

func (r PolicyNewParamsActionObject) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PolicyNewParamsActionObject) implementsPolicyNewParamsActionUnion() {}

// Block matching requests.
type PolicyNewParamsActionObjectType string

const (
	PolicyNewParamsActionObjectTypeBlock PolicyNewParamsActionObjectType = "block"
)

func (r PolicyNewParamsActionObjectType) IsKnown() bool {
	switch r {
	case PolicyNewParamsActionObjectTypeBlock:
		return true
	}
	return false
}

// A UTC calendar period. Required for `named-interval`, and only for it.
type PolicyNewParamsActionPeriod string

const (
	PolicyNewParamsActionPeriodMonthly PolicyNewParamsActionPeriod = "monthly"
	PolicyNewParamsActionPeriodWeekly  PolicyNewParamsActionPeriod = "weekly"
	PolicyNewParamsActionPeriodDaily   PolicyNewParamsActionPeriod = "daily"
	PolicyNewParamsActionPeriodHourly  PolicyNewParamsActionPeriod = "hourly"
)

func (r PolicyNewParamsActionPeriod) IsKnown() bool {
	switch r {
	case PolicyNewParamsActionPeriodMonthly, PolicyNewParamsActionPeriodWeekly, PolicyNewParamsActionPeriodDaily, PolicyNewParamsActionPeriodHourly:
		return true
	}
	return false
}

// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
// every `window` seconds, and `named-interval` resets at the start of each
// `period`.
type PolicyNewParamsActionTechnique string

const (
	PolicyNewParamsActionTechniqueFixed         PolicyNewParamsActionTechnique = "fixed"
	PolicyNewParamsActionTechniqueSliding       PolicyNewParamsActionTechnique = "sliding"
	PolicyNewParamsActionTechniqueNamedInterval PolicyNewParamsActionTechnique = "named-interval"
)

func (r PolicyNewParamsActionTechnique) IsKnown() bool {
	switch r {
	case PolicyNewParamsActionTechniqueFixed, PolicyNewParamsActionTechniqueSliding, PolicyNewParamsActionTechniqueNamedInterval:
		return true
	}
	return false
}

// The requests the policy applies to. Omit both fields to match every request.
type PolicyNewParamsResource struct {
	// The models to match. Omit to match every model.
	Models param.Field[[]string] `json:"models"`
	// The providers to match. Omit to match every provider. With `models`, list
	// exactly one.
	Providers param.Field[[]string] `json:"providers"`
}

func (r PolicyNewParamsResource) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PolicyNewResponseEnvelope struct {
	// The policy.
	Result PolicyNewResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success PolicyNewResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    policyNewResponseEnvelopeJSON    `json:"-"`
}

// policyNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [PolicyNewResponseEnvelope]
type policyNewResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the request succeeded.
type PolicyNewResponseEnvelopeSuccess bool

const (
	PolicyNewResponseEnvelopeSuccessTrue PolicyNewResponseEnvelopeSuccess = true
)

func (r PolicyNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PolicyNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type PolicyListParams struct {
	// The account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// The page to return, from 1.
	Page param.Field[int64] `query:"page"`
	// How many policies to return per page.
	PerPage param.Field[int64] `query:"per_page"`
}

// URLQuery serializes [PolicyListParams]'s query parameters as `url.Values`.
func (r PolicyListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PolicyDeleteParams struct {
	// The account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type PolicyDeleteResponseEnvelope struct {
	// The deleted policy.
	Result PolicyDeleteResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success PolicyDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    policyDeleteResponseEnvelopeJSON    `json:"-"`
}

// policyDeleteResponseEnvelopeJSON contains the JSON metadata for the struct
// [PolicyDeleteResponseEnvelope]
type policyDeleteResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the request succeeded.
type PolicyDeleteResponseEnvelopeSuccess bool

const (
	PolicyDeleteResponseEnvelopeSuccessTrue PolicyDeleteResponseEnvelopeSuccess = true
)

func (r PolicyDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PolicyDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type PolicyEditParams struct {
	// The account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// What the policy does to matching requests.
	Action param.Field[PolicyEditParamsActionUnion] `json:"action"`
	// Who the policy applies to: a template whose `{…}` parts are CEL, such as
	// `{cf.user.email}`. Each value gets its own spend limit.
	Actor param.Field[string] `json:"actor"`
	// A CEL expression over `cf` and `metadata`; the policy applies when it is true.
	Condition param.Field[string] `json:"condition"`
	// Whether the policy applies to requests.
	Enabled param.Field[bool] `json:"enabled"`
	// A label for the policy.
	Name param.Field[string] `json:"name"`
	// The requests the policy applies to. Omit both fields to match every request.
	Resource param.Field[PolicyEditParamsResource] `json:"resource"`
}

func (r PolicyEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// What the policy does to matching requests.
type PolicyEditParamsAction struct {
	// Allow matching requests with no limit.
	Type   param.Field[PolicyEditParamsActionType] `json:"type" api:"required"`
	Alerts param.Field[interface{}]                `json:"alerts"`
	// The spend limit in USD.
	Amount param.Field[float64] `json:"amount"`
	// When true, block requests that do not match `resource` instead.
	Except param.Field[bool] `json:"except"`
	// A UTC calendar period. Required for `named-interval`, and only for it.
	Period param.Field[PolicyEditParamsActionPeriod] `json:"period"`
	// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
	// every `window` seconds, and `named-interval` resets at the start of each
	// `period`.
	Technique param.Field[PolicyEditParamsActionTechnique] `json:"technique"`
	// The window length in seconds. Required for `fixed` and `sliding`, and only for
	// them.
	Window param.Field[int64] `json:"window"`
}

func (r PolicyEditParamsAction) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PolicyEditParamsAction) implementsPolicyEditParamsActionUnion() {}

// What the policy does to matching requests.
//
// Satisfied by [ai_gateway.PolicyEditParamsActionType],
// [ai_gateway.PolicyEditParamsActionObject],
// [ai_gateway.PolicyEditParamsActionObject], [PolicyEditParamsAction].
type PolicyEditParamsActionUnion interface {
	implementsPolicyEditParamsActionUnion()
}

type PolicyEditParamsActionType struct {
	// Allow matching requests with no limit.
	Type param.Field[PolicyEditParamsActionTypeType] `json:"type" api:"required"`
}

func (r PolicyEditParamsActionType) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PolicyEditParamsActionType) implementsPolicyEditParamsActionUnion() {}

// Allow matching requests with no limit.
type PolicyEditParamsActionTypeType string

const (
	PolicyEditParamsActionTypeTypeNoLimit PolicyEditParamsActionTypeType = "no-limit"
)

func (r PolicyEditParamsActionTypeType) IsKnown() bool {
	switch r {
	case PolicyEditParamsActionTypeTypeNoLimit:
		return true
	}
	return false
}

type PolicyEditParamsActionObject struct {
	// Block matching requests.
	Type param.Field[PolicyEditParamsActionObjectType] `json:"type" api:"required"`
	// When true, block requests that do not match `resource` instead.
	Except param.Field[bool] `json:"except"`
}

func (r PolicyEditParamsActionObject) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r PolicyEditParamsActionObject) implementsPolicyEditParamsActionUnion() {}

// Block matching requests.
type PolicyEditParamsActionObjectType string

const (
	PolicyEditParamsActionObjectTypeBlock PolicyEditParamsActionObjectType = "block"
)

func (r PolicyEditParamsActionObjectType) IsKnown() bool {
	switch r {
	case PolicyEditParamsActionObjectTypeBlock:
		return true
	}
	return false
}

// A UTC calendar period. Required for `named-interval`, and only for it.
type PolicyEditParamsActionPeriod string

const (
	PolicyEditParamsActionPeriodMonthly PolicyEditParamsActionPeriod = "monthly"
	PolicyEditParamsActionPeriodWeekly  PolicyEditParamsActionPeriod = "weekly"
	PolicyEditParamsActionPeriodDaily   PolicyEditParamsActionPeriod = "daily"
	PolicyEditParamsActionPeriodHourly  PolicyEditParamsActionPeriod = "hourly"
)

func (r PolicyEditParamsActionPeriod) IsKnown() bool {
	switch r {
	case PolicyEditParamsActionPeriodMonthly, PolicyEditParamsActionPeriodWeekly, PolicyEditParamsActionPeriodDaily, PolicyEditParamsActionPeriodHourly:
		return true
	}
	return false
}

// How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets
// every `window` seconds, and `named-interval` resets at the start of each
// `period`.
type PolicyEditParamsActionTechnique string

const (
	PolicyEditParamsActionTechniqueFixed         PolicyEditParamsActionTechnique = "fixed"
	PolicyEditParamsActionTechniqueSliding       PolicyEditParamsActionTechnique = "sliding"
	PolicyEditParamsActionTechniqueNamedInterval PolicyEditParamsActionTechnique = "named-interval"
)

func (r PolicyEditParamsActionTechnique) IsKnown() bool {
	switch r {
	case PolicyEditParamsActionTechniqueFixed, PolicyEditParamsActionTechniqueSliding, PolicyEditParamsActionTechniqueNamedInterval:
		return true
	}
	return false
}

// The requests the policy applies to. Omit both fields to match every request.
type PolicyEditParamsResource struct {
	// The models to match. Omit to match every model.
	Models param.Field[[]string] `json:"models"`
	// The providers to match. Omit to match every provider. With `models`, list
	// exactly one.
	Providers param.Field[[]string] `json:"providers"`
}

func (r PolicyEditParamsResource) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PolicyEditResponseEnvelope struct {
	// The policy.
	Result PolicyEditResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success PolicyEditResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    policyEditResponseEnvelopeJSON    `json:"-"`
}

// policyEditResponseEnvelopeJSON contains the JSON metadata for the struct
// [PolicyEditResponseEnvelope]
type policyEditResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the request succeeded.
type PolicyEditResponseEnvelopeSuccess bool

const (
	PolicyEditResponseEnvelopeSuccessTrue PolicyEditResponseEnvelopeSuccess = true
)

func (r PolicyEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PolicyEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type PolicyGetParams struct {
	// The account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type PolicyGetResponseEnvelope struct {
	// The policy.
	Result PolicyGetResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success PolicyGetResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    policyGetResponseEnvelopeJSON    `json:"-"`
}

// policyGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [PolicyGetResponseEnvelope]
type policyGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the request succeeded.
type PolicyGetResponseEnvelopeSuccess bool

const (
	PolicyGetResponseEnvelopeSuccessTrue PolicyGetResponseEnvelopeSuccess = true
)

func (r PolicyGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PolicyGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
