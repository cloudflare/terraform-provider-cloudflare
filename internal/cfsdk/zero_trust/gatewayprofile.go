// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust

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
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/packages/pagination"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/shared"
)

// GatewayProfileService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewGatewayProfileService] method instead.
type GatewayProfileService struct {
	Options []option.RequestOption
}

// NewGatewayProfileService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewGatewayProfileService(opts ...option.RequestOption) (r *GatewayProfileService) {
	r = &GatewayProfileService{}
	r.Options = opts
	return
}

// Create a reusable policy expression. The API derives its section and compatible
// filters from the expression. Reference the returned profile ID in a rule with
// `expand("<profile_id>")` in the matching `traffic`, `identity`, or
// `device_posture` field. Profile names must be unique within the account,
// ignoring case.
func (r *GatewayProfileService) New(ctx context.Context, params GatewayProfileNewParams, opts ...option.RequestOption) (res *GatewayProfileNewResponse, err error) {
	var env GatewayProfileNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/gateway/profiles", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Replace a profile's name, description, and expression. Supply both name and
// expression; omitting description clears it. Names must remain unique within the
// account, ignoring case.
//
// Expression changes apply to all rules referencing the profile. The API rejects
// changes that make any referencing rule invalid, and rejects changes to the
// derived section while rules reference the profile.
func (r *GatewayProfileService) Update(ctx context.Context, profileID string, params GatewayProfileUpdateParams, opts ...option.RequestOption) (res *GatewayProfileUpdateResponse, err error) {
	var env GatewayProfileUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if profileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/gateway/profiles/%s", params.AccountID, profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// List the Zero Trust Gateway profiles the caller can read in an account. Returns
// all matching profiles in a single response.
func (r *GatewayProfileService) List(ctx context.Context, params GatewayProfileListParams, opts ...option.RequestOption) (res *pagination.SinglePage[GatewayProfileListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/gateway/profiles", params.AccountID)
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

// List the Zero Trust Gateway profiles the caller can read in an account. Returns
// all matching profiles in a single response.
func (r *GatewayProfileService) ListAutoPaging(ctx context.Context, params GatewayProfileListParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[GatewayProfileListResponse] {
	return pagination.NewSinglePageAutoPager(r.List(ctx, params, opts...))
}

// Delete a profile. Remove all rule references first; deleting a profile that is
// still referenced returns `409`.
func (r *GatewayProfileService) Delete(ctx context.Context, profileID string, body GatewayProfileDeleteParams, opts ...option.RequestOption) (res *GatewayProfileDeleteResponse, err error) {
	var env GatewayProfileDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if profileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/gateway/profiles/%s", body.AccountID, profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Get a single Zero Trust Gateway profile.
func (r *GatewayProfileService) Get(ctx context.Context, profileID string, query GatewayProfileGetParams, opts ...option.RequestOption) (res *GatewayProfileGetResponse, err error) {
	var env GatewayProfileGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if profileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/gateway/profiles/%s", query.AccountID, profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// List the rules that reference a profile and that the caller can read. The total
// count includes all referencing rules, including rules the caller cannot read, so
// it may exceed the returned array's length.
func (r *GatewayProfileService) References(ctx context.Context, profileID string, query GatewayProfileReferencesParams, opts ...option.RequestOption) (res *GatewayProfileReferencesResponse, err error) {
	var env GatewayProfileReferencesResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if profileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/gateway/profiles/%s/references", query.AccountID, profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type GatewayProfileNewResponse struct {
	// The server-generated identifier of the profile.
	ID string `json:"id" api:"required"`
	// The filters the profile is compatible with, derived from the expression.
	CompatibleFilters []GatewayProfileNewResponseCompatibleFilter `json:"compatible_filters" api:"required"`
	// The date and time the profile was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A description of the profile. Defaults to an empty string when omitted on create
	// or update.
	Description string `json:"description" api:"required"`
	// A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters consume
	// more than one byte; the API enforces this byte limit. All selectors must belong
	// to a single section (traffic, identity, or device posture), and the expression
	// must be compatible with at least one Gateway filter. Profiles cannot reference
	// other profiles using expand().
	Expression string `json:"expression" api:"required"`
	// Profile name, unique within the account ignoring case. Must be between 1 and 200
	// UTF-8 bytes. Multibyte characters consume more than one byte; the API enforces
	// this byte limit.
	Name string `json:"name" api:"required"`
	// The section the profile's expression selects, derived from the expression.
	Section GatewayProfileNewResponseSection `json:"section" api:"required"`
	// The date and time the profile was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// A count of all rules that reference the profile, including rules the caller
	// cannot read. Omitted when no rules reference the profile, and on create.
	ReferencingCount GatewayProfileNewResponseReferencingCount `json:"referencing_count"`
	JSON             gatewayProfileNewResponseJSON             `json:"-"`
}

// gatewayProfileNewResponseJSON contains the JSON metadata for the struct
// [GatewayProfileNewResponse]
type gatewayProfileNewResponseJSON struct {
	ID                apijson.Field
	CompatibleFilters apijson.Field
	CreatedAt         apijson.Field
	Description       apijson.Field
	Expression        apijson.Field
	Name              apijson.Field
	Section           apijson.Field
	UpdatedAt         apijson.Field
	ReferencingCount  apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *GatewayProfileNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileNewResponseJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileNewResponseCompatibleFilter string

const (
	GatewayProfileNewResponseCompatibleFilterHTTP        GatewayProfileNewResponseCompatibleFilter = "http"
	GatewayProfileNewResponseCompatibleFilterDNS         GatewayProfileNewResponseCompatibleFilter = "dns"
	GatewayProfileNewResponseCompatibleFilterDNSResolver GatewayProfileNewResponseCompatibleFilter = "dns_resolver"
	GatewayProfileNewResponseCompatibleFilterL4          GatewayProfileNewResponseCompatibleFilter = "l4"
	GatewayProfileNewResponseCompatibleFilterEgress      GatewayProfileNewResponseCompatibleFilter = "egress"
)

func (r GatewayProfileNewResponseCompatibleFilter) IsKnown() bool {
	switch r {
	case GatewayProfileNewResponseCompatibleFilterHTTP, GatewayProfileNewResponseCompatibleFilterDNS, GatewayProfileNewResponseCompatibleFilterDNSResolver, GatewayProfileNewResponseCompatibleFilterL4, GatewayProfileNewResponseCompatibleFilterEgress:
		return true
	}
	return false
}

// The section the profile's expression selects, derived from the expression.
type GatewayProfileNewResponseSection string

const (
	GatewayProfileNewResponseSectionTraffic       GatewayProfileNewResponseSection = "traffic"
	GatewayProfileNewResponseSectionIdentity      GatewayProfileNewResponseSection = "identity"
	GatewayProfileNewResponseSectionDevicePosture GatewayProfileNewResponseSection = "device_posture"
)

func (r GatewayProfileNewResponseSection) IsKnown() bool {
	switch r {
	case GatewayProfileNewResponseSectionTraffic, GatewayProfileNewResponseSectionIdentity, GatewayProfileNewResponseSectionDevicePosture:
		return true
	}
	return false
}

// A count of all rules that reference the profile, including rules the caller
// cannot read. Omitted when no rules reference the profile, and on create.
type GatewayProfileNewResponseReferencingCount struct {
	// The number of Secure Web Gateway rules that reference the profile.
	Rules int64                                         `json:"rules" api:"required"`
	JSON  gatewayProfileNewResponseReferencingCountJSON `json:"-"`
}

// gatewayProfileNewResponseReferencingCountJSON contains the JSON metadata for the
// struct [GatewayProfileNewResponseReferencingCount]
type gatewayProfileNewResponseReferencingCountJSON struct {
	Rules       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileNewResponseReferencingCount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileNewResponseReferencingCountJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileUpdateResponse struct {
	// The server-generated identifier of the profile.
	ID string `json:"id" api:"required"`
	// The filters the profile is compatible with, derived from the expression.
	CompatibleFilters []GatewayProfileUpdateResponseCompatibleFilter `json:"compatible_filters" api:"required"`
	// The date and time the profile was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A description of the profile. Defaults to an empty string when omitted on create
	// or update.
	Description string `json:"description" api:"required"`
	// A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters consume
	// more than one byte; the API enforces this byte limit. All selectors must belong
	// to a single section (traffic, identity, or device posture), and the expression
	// must be compatible with at least one Gateway filter. Profiles cannot reference
	// other profiles using expand().
	Expression string `json:"expression" api:"required"`
	// Profile name, unique within the account ignoring case. Must be between 1 and 200
	// UTF-8 bytes. Multibyte characters consume more than one byte; the API enforces
	// this byte limit.
	Name string `json:"name" api:"required"`
	// The section the profile's expression selects, derived from the expression.
	Section GatewayProfileUpdateResponseSection `json:"section" api:"required"`
	// The date and time the profile was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// A count of all rules that reference the profile, including rules the caller
	// cannot read. Omitted when no rules reference the profile, and on create.
	ReferencingCount GatewayProfileUpdateResponseReferencingCount `json:"referencing_count"`
	JSON             gatewayProfileUpdateResponseJSON             `json:"-"`
}

// gatewayProfileUpdateResponseJSON contains the JSON metadata for the struct
// [GatewayProfileUpdateResponse]
type gatewayProfileUpdateResponseJSON struct {
	ID                apijson.Field
	CompatibleFilters apijson.Field
	CreatedAt         apijson.Field
	Description       apijson.Field
	Expression        apijson.Field
	Name              apijson.Field
	Section           apijson.Field
	UpdatedAt         apijson.Field
	ReferencingCount  apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *GatewayProfileUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileUpdateResponseJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileUpdateResponseCompatibleFilter string

const (
	GatewayProfileUpdateResponseCompatibleFilterHTTP        GatewayProfileUpdateResponseCompatibleFilter = "http"
	GatewayProfileUpdateResponseCompatibleFilterDNS         GatewayProfileUpdateResponseCompatibleFilter = "dns"
	GatewayProfileUpdateResponseCompatibleFilterDNSResolver GatewayProfileUpdateResponseCompatibleFilter = "dns_resolver"
	GatewayProfileUpdateResponseCompatibleFilterL4          GatewayProfileUpdateResponseCompatibleFilter = "l4"
	GatewayProfileUpdateResponseCompatibleFilterEgress      GatewayProfileUpdateResponseCompatibleFilter = "egress"
)

func (r GatewayProfileUpdateResponseCompatibleFilter) IsKnown() bool {
	switch r {
	case GatewayProfileUpdateResponseCompatibleFilterHTTP, GatewayProfileUpdateResponseCompatibleFilterDNS, GatewayProfileUpdateResponseCompatibleFilterDNSResolver, GatewayProfileUpdateResponseCompatibleFilterL4, GatewayProfileUpdateResponseCompatibleFilterEgress:
		return true
	}
	return false
}

// The section the profile's expression selects, derived from the expression.
type GatewayProfileUpdateResponseSection string

const (
	GatewayProfileUpdateResponseSectionTraffic       GatewayProfileUpdateResponseSection = "traffic"
	GatewayProfileUpdateResponseSectionIdentity      GatewayProfileUpdateResponseSection = "identity"
	GatewayProfileUpdateResponseSectionDevicePosture GatewayProfileUpdateResponseSection = "device_posture"
)

func (r GatewayProfileUpdateResponseSection) IsKnown() bool {
	switch r {
	case GatewayProfileUpdateResponseSectionTraffic, GatewayProfileUpdateResponseSectionIdentity, GatewayProfileUpdateResponseSectionDevicePosture:
		return true
	}
	return false
}

// A count of all rules that reference the profile, including rules the caller
// cannot read. Omitted when no rules reference the profile, and on create.
type GatewayProfileUpdateResponseReferencingCount struct {
	// The number of Secure Web Gateway rules that reference the profile.
	Rules int64                                            `json:"rules" api:"required"`
	JSON  gatewayProfileUpdateResponseReferencingCountJSON `json:"-"`
}

// gatewayProfileUpdateResponseReferencingCountJSON contains the JSON metadata for
// the struct [GatewayProfileUpdateResponseReferencingCount]
type gatewayProfileUpdateResponseReferencingCountJSON struct {
	Rules       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileUpdateResponseReferencingCount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileUpdateResponseReferencingCountJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileListResponse struct {
	// The server-generated identifier of the profile.
	ID string `json:"id" api:"required"`
	// The filters the profile is compatible with, derived from the expression.
	CompatibleFilters []GatewayProfileListResponseCompatibleFilter `json:"compatible_filters" api:"required"`
	// The date and time the profile was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A description of the profile. Defaults to an empty string when omitted on create
	// or update.
	Description string `json:"description" api:"required"`
	// A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters consume
	// more than one byte; the API enforces this byte limit. All selectors must belong
	// to a single section (traffic, identity, or device posture), and the expression
	// must be compatible with at least one Gateway filter. Profiles cannot reference
	// other profiles using expand().
	Expression string `json:"expression" api:"required"`
	// Profile name, unique within the account ignoring case. Must be between 1 and 200
	// UTF-8 bytes. Multibyte characters consume more than one byte; the API enforces
	// this byte limit.
	Name string `json:"name" api:"required"`
	// The section the profile's expression selects, derived from the expression.
	Section GatewayProfileListResponseSection `json:"section" api:"required"`
	// The date and time the profile was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// A count of all rules that reference the profile, including rules the caller
	// cannot read. Omitted when no rules reference the profile, and on create.
	ReferencingCount GatewayProfileListResponseReferencingCount `json:"referencing_count"`
	JSON             gatewayProfileListResponseJSON             `json:"-"`
}

// gatewayProfileListResponseJSON contains the JSON metadata for the struct
// [GatewayProfileListResponse]
type gatewayProfileListResponseJSON struct {
	ID                apijson.Field
	CompatibleFilters apijson.Field
	CreatedAt         apijson.Field
	Description       apijson.Field
	Expression        apijson.Field
	Name              apijson.Field
	Section           apijson.Field
	UpdatedAt         apijson.Field
	ReferencingCount  apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *GatewayProfileListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileListResponseJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileListResponseCompatibleFilter string

const (
	GatewayProfileListResponseCompatibleFilterHTTP        GatewayProfileListResponseCompatibleFilter = "http"
	GatewayProfileListResponseCompatibleFilterDNS         GatewayProfileListResponseCompatibleFilter = "dns"
	GatewayProfileListResponseCompatibleFilterDNSResolver GatewayProfileListResponseCompatibleFilter = "dns_resolver"
	GatewayProfileListResponseCompatibleFilterL4          GatewayProfileListResponseCompatibleFilter = "l4"
	GatewayProfileListResponseCompatibleFilterEgress      GatewayProfileListResponseCompatibleFilter = "egress"
)

func (r GatewayProfileListResponseCompatibleFilter) IsKnown() bool {
	switch r {
	case GatewayProfileListResponseCompatibleFilterHTTP, GatewayProfileListResponseCompatibleFilterDNS, GatewayProfileListResponseCompatibleFilterDNSResolver, GatewayProfileListResponseCompatibleFilterL4, GatewayProfileListResponseCompatibleFilterEgress:
		return true
	}
	return false
}

// The section the profile's expression selects, derived from the expression.
type GatewayProfileListResponseSection string

const (
	GatewayProfileListResponseSectionTraffic       GatewayProfileListResponseSection = "traffic"
	GatewayProfileListResponseSectionIdentity      GatewayProfileListResponseSection = "identity"
	GatewayProfileListResponseSectionDevicePosture GatewayProfileListResponseSection = "device_posture"
)

func (r GatewayProfileListResponseSection) IsKnown() bool {
	switch r {
	case GatewayProfileListResponseSectionTraffic, GatewayProfileListResponseSectionIdentity, GatewayProfileListResponseSectionDevicePosture:
		return true
	}
	return false
}

// A count of all rules that reference the profile, including rules the caller
// cannot read. Omitted when no rules reference the profile, and on create.
type GatewayProfileListResponseReferencingCount struct {
	// The number of Secure Web Gateway rules that reference the profile.
	Rules int64                                          `json:"rules" api:"required"`
	JSON  gatewayProfileListResponseReferencingCountJSON `json:"-"`
}

// gatewayProfileListResponseReferencingCountJSON contains the JSON metadata for
// the struct [GatewayProfileListResponseReferencingCount]
type gatewayProfileListResponseReferencingCountJSON struct {
	Rules       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileListResponseReferencingCount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileListResponseReferencingCountJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileDeleteResponse = interface{}

type GatewayProfileGetResponse struct {
	// The server-generated identifier of the profile.
	ID string `json:"id" api:"required"`
	// The filters the profile is compatible with, derived from the expression.
	CompatibleFilters []GatewayProfileGetResponseCompatibleFilter `json:"compatible_filters" api:"required"`
	// The date and time the profile was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A description of the profile. Defaults to an empty string when omitted on create
	// or update.
	Description string `json:"description" api:"required"`
	// A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters consume
	// more than one byte; the API enforces this byte limit. All selectors must belong
	// to a single section (traffic, identity, or device posture), and the expression
	// must be compatible with at least one Gateway filter. Profiles cannot reference
	// other profiles using expand().
	Expression string `json:"expression" api:"required"`
	// Profile name, unique within the account ignoring case. Must be between 1 and 200
	// UTF-8 bytes. Multibyte characters consume more than one byte; the API enforces
	// this byte limit.
	Name string `json:"name" api:"required"`
	// The section the profile's expression selects, derived from the expression.
	Section GatewayProfileGetResponseSection `json:"section" api:"required"`
	// The date and time the profile was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// A count of all rules that reference the profile, including rules the caller
	// cannot read. Omitted when no rules reference the profile, and on create.
	ReferencingCount GatewayProfileGetResponseReferencingCount `json:"referencing_count"`
	JSON             gatewayProfileGetResponseJSON             `json:"-"`
}

// gatewayProfileGetResponseJSON contains the JSON metadata for the struct
// [GatewayProfileGetResponse]
type gatewayProfileGetResponseJSON struct {
	ID                apijson.Field
	CompatibleFilters apijson.Field
	CreatedAt         apijson.Field
	Description       apijson.Field
	Expression        apijson.Field
	Name              apijson.Field
	Section           apijson.Field
	UpdatedAt         apijson.Field
	ReferencingCount  apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *GatewayProfileGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileGetResponseJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileGetResponseCompatibleFilter string

const (
	GatewayProfileGetResponseCompatibleFilterHTTP        GatewayProfileGetResponseCompatibleFilter = "http"
	GatewayProfileGetResponseCompatibleFilterDNS         GatewayProfileGetResponseCompatibleFilter = "dns"
	GatewayProfileGetResponseCompatibleFilterDNSResolver GatewayProfileGetResponseCompatibleFilter = "dns_resolver"
	GatewayProfileGetResponseCompatibleFilterL4          GatewayProfileGetResponseCompatibleFilter = "l4"
	GatewayProfileGetResponseCompatibleFilterEgress      GatewayProfileGetResponseCompatibleFilter = "egress"
)

func (r GatewayProfileGetResponseCompatibleFilter) IsKnown() bool {
	switch r {
	case GatewayProfileGetResponseCompatibleFilterHTTP, GatewayProfileGetResponseCompatibleFilterDNS, GatewayProfileGetResponseCompatibleFilterDNSResolver, GatewayProfileGetResponseCompatibleFilterL4, GatewayProfileGetResponseCompatibleFilterEgress:
		return true
	}
	return false
}

// The section the profile's expression selects, derived from the expression.
type GatewayProfileGetResponseSection string

const (
	GatewayProfileGetResponseSectionTraffic       GatewayProfileGetResponseSection = "traffic"
	GatewayProfileGetResponseSectionIdentity      GatewayProfileGetResponseSection = "identity"
	GatewayProfileGetResponseSectionDevicePosture GatewayProfileGetResponseSection = "device_posture"
)

func (r GatewayProfileGetResponseSection) IsKnown() bool {
	switch r {
	case GatewayProfileGetResponseSectionTraffic, GatewayProfileGetResponseSectionIdentity, GatewayProfileGetResponseSectionDevicePosture:
		return true
	}
	return false
}

// A count of all rules that reference the profile, including rules the caller
// cannot read. Omitted when no rules reference the profile, and on create.
type GatewayProfileGetResponseReferencingCount struct {
	// The number of Secure Web Gateway rules that reference the profile.
	Rules int64                                         `json:"rules" api:"required"`
	JSON  gatewayProfileGetResponseReferencingCountJSON `json:"-"`
}

// gatewayProfileGetResponseReferencingCountJSON contains the JSON metadata for the
// struct [GatewayProfileGetResponseReferencingCount]
type gatewayProfileGetResponseReferencingCountJSON struct {
	Rules       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileGetResponseReferencingCount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileGetResponseReferencingCountJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileReferencesResponse struct {
	// The rules that reference the profile and that the caller can read. Rules the
	// caller cannot read are omitted.
	ReferencingRules []GatewayProfileReferencesResponseReferencingRule `json:"referencing_rules" api:"required"`
	// The total number of rules that reference the profile, including rules the caller
	// cannot read.
	TotalReferencingCount int64                                `json:"total_referencing_count" api:"required"`
	JSON                  gatewayProfileReferencesResponseJSON `json:"-"`
}

// gatewayProfileReferencesResponseJSON contains the JSON metadata for the struct
// [GatewayProfileReferencesResponse]
type gatewayProfileReferencesResponseJSON struct {
	ReferencingRules      apijson.Field
	TotalReferencingCount apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *GatewayProfileReferencesResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileReferencesResponseJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileReferencesResponseReferencingRule struct {
	// Identify the resource with a UUID.
	ID string `json:"id" api:"required"`
	// The name of the referencing rule.
	Name string                                              `json:"name" api:"required"`
	JSON gatewayProfileReferencesResponseReferencingRuleJSON `json:"-"`
}

// gatewayProfileReferencesResponseReferencingRuleJSON contains the JSON metadata
// for the struct [GatewayProfileReferencesResponseReferencingRule]
type gatewayProfileReferencesResponseReferencingRuleJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileReferencesResponseReferencingRule) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileReferencesResponseReferencingRuleJSON) RawJSON() string {
	return r.raw
}

type GatewayProfileNewParams struct {
	// Specify the Cloudflare account identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters consume
	// more than one byte; the API enforces this byte limit. All selectors must belong
	// to a single section (traffic, identity, or device posture), and the expression
	// must be compatible with at least one Gateway filter. Profiles cannot reference
	// other profiles using expand().
	Expression param.Field[string] `json:"expression" api:"required"`
	// Profile name, unique within the account ignoring case. Must be between 1 and 200
	// UTF-8 bytes. Multibyte characters consume more than one byte; the API enforces
	// this byte limit.
	Name param.Field[string] `json:"name" api:"required"`
	// A description of the profile. Defaults to an empty string when omitted on create
	// or update.
	Description param.Field[string] `json:"description"`
}

func (r GatewayProfileNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type GatewayProfileNewResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	// Indicate whether the API call was successful.
	Success GatewayProfileNewResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  GatewayProfileNewResponse                `json:"result"`
	JSON    gatewayProfileNewResponseEnvelopeJSON    `json:"-"`
}

// gatewayProfileNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [GatewayProfileNewResponseEnvelope]
type gatewayProfileNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicate whether the API call was successful.
type GatewayProfileNewResponseEnvelopeSuccess bool

const (
	GatewayProfileNewResponseEnvelopeSuccessTrue GatewayProfileNewResponseEnvelopeSuccess = true
)

func (r GatewayProfileNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case GatewayProfileNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type GatewayProfileUpdateParams struct {
	// Specify the Cloudflare account identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters consume
	// more than one byte; the API enforces this byte limit. All selectors must belong
	// to a single section (traffic, identity, or device posture), and the expression
	// must be compatible with at least one Gateway filter. Profiles cannot reference
	// other profiles using expand().
	Expression param.Field[string] `json:"expression" api:"required"`
	// Profile name, unique within the account ignoring case. Must be between 1 and 200
	// UTF-8 bytes. Multibyte characters consume more than one byte; the API enforces
	// this byte limit.
	Name param.Field[string] `json:"name" api:"required"`
	// A description of the profile. Defaults to an empty string when omitted on create
	// or update.
	Description param.Field[string] `json:"description"`
}

func (r GatewayProfileUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type GatewayProfileUpdateResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	// Indicate whether the API call was successful.
	Success GatewayProfileUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  GatewayProfileUpdateResponse                `json:"result"`
	JSON    gatewayProfileUpdateResponseEnvelopeJSON    `json:"-"`
}

// gatewayProfileUpdateResponseEnvelopeJSON contains the JSON metadata for the
// struct [GatewayProfileUpdateResponseEnvelope]
type gatewayProfileUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicate whether the API call was successful.
type GatewayProfileUpdateResponseEnvelopeSuccess bool

const (
	GatewayProfileUpdateResponseEnvelopeSuccessTrue GatewayProfileUpdateResponseEnvelopeSuccess = true
)

func (r GatewayProfileUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case GatewayProfileUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type GatewayProfileListParams struct {
	// Specify the Cloudflare account identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Sort direction. Applies to the field named in `order_by`; when `order_by` is
	// omitted it applies to the default `name` ordering. When `direction` is omitted
	// the default is field-specific: `created_at` and `updated_at` default to
	// descending (newest first); `name` defaults to ascending.
	//
	// - `asc` — ascending.
	// - `desc` — descending.
	Direction param.Field[GatewayProfileListParamsDirection] `query:"direction"`
	// Filter the returned profiles by one or more `field:value` pairs. Repeat the
	// parameter to apply multiple filters; they are combined with logical AND (a
	// profile must satisfy every filter to be returned).
	//
	// Supported fields and their matching behaviour:
	//
	// - `name` — case-insensitive substring match on the profile name.
	// - `id` — substring match on the profile ID (UUID), with or without dashes.
	// - `section` — exact match on the profile section. The value must be one of
	//   `traffic`, `identity`, or `device_posture`; any other value returns `400`.
	// - `expression` — case-insensitive substring match on the profile expression.
	//
	// Each entry must match one of the per-field patterns below: the field must be one
	// of `name`, `id`, `section`, or `expression`; all accept a free-form value
	// (`section` values are validated server-side against the known sections).
	//
	// Limits: each filter value may be at most **1024 bytes**, and at most **32**
	// filter clauses may be supplied per request. Exceeding either limit returns
	// `400`.
	Filter param.Field[[]string] `query:"filter"`
	// Field to sort the returned profiles by. When omitted, results are ordered by
	// `name` in ascending order. Supported values:
	//
	// - `name` — sort alphabetically by profile name.
	// - `created_at` — sort by creation time; defaults to descending unless
	//   `direction` is set.
	// - `updated_at` — sort by last-modified time; defaults to descending unless
	//   `direction` is set.
	OrderBy param.Field[GatewayProfileListParamsOrderBy] `query:"order_by"`
	// Case-insensitive substring match on the profile name or description. When
	// combined with `filter`, both must match (logical AND).
	//
	// The search value may be at most **1024 bytes**; exceeding this limit returns
	// `400`.
	Search param.Field[string] `query:"search"`
}

// URLQuery serializes [GatewayProfileListParams]'s query parameters as
// `url.Values`.
func (r GatewayProfileListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Sort direction. Applies to the field named in `order_by`; when `order_by` is
// omitted it applies to the default `name` ordering. When `direction` is omitted
// the default is field-specific: `created_at` and `updated_at` default to
// descending (newest first); `name` defaults to ascending.
//
// - `asc` — ascending.
// - `desc` — descending.
type GatewayProfileListParamsDirection string

const (
	GatewayProfileListParamsDirectionAsc  GatewayProfileListParamsDirection = "asc"
	GatewayProfileListParamsDirectionDesc GatewayProfileListParamsDirection = "desc"
)

func (r GatewayProfileListParamsDirection) IsKnown() bool {
	switch r {
	case GatewayProfileListParamsDirectionAsc, GatewayProfileListParamsDirectionDesc:
		return true
	}
	return false
}

// Field to sort the returned profiles by. When omitted, results are ordered by
// `name` in ascending order. Supported values:
//
//   - `name` — sort alphabetically by profile name.
//   - `created_at` — sort by creation time; defaults to descending unless
//     `direction` is set.
//   - `updated_at` — sort by last-modified time; defaults to descending unless
//     `direction` is set.
type GatewayProfileListParamsOrderBy string

const (
	GatewayProfileListParamsOrderByName      GatewayProfileListParamsOrderBy = "name"
	GatewayProfileListParamsOrderByCreatedAt GatewayProfileListParamsOrderBy = "created_at"
	GatewayProfileListParamsOrderByUpdatedAt GatewayProfileListParamsOrderBy = "updated_at"
)

func (r GatewayProfileListParamsOrderBy) IsKnown() bool {
	switch r {
	case GatewayProfileListParamsOrderByName, GatewayProfileListParamsOrderByCreatedAt, GatewayProfileListParamsOrderByUpdatedAt:
		return true
	}
	return false
}

type GatewayProfileDeleteParams struct {
	// Specify the Cloudflare account identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type GatewayProfileDeleteResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	// Indicate whether the API call was successful.
	Success GatewayProfileDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  GatewayProfileDeleteResponse                `json:"result"`
	JSON    gatewayProfileDeleteResponseEnvelopeJSON    `json:"-"`
}

// gatewayProfileDeleteResponseEnvelopeJSON contains the JSON metadata for the
// struct [GatewayProfileDeleteResponseEnvelope]
type gatewayProfileDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicate whether the API call was successful.
type GatewayProfileDeleteResponseEnvelopeSuccess bool

const (
	GatewayProfileDeleteResponseEnvelopeSuccessTrue GatewayProfileDeleteResponseEnvelopeSuccess = true
)

func (r GatewayProfileDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case GatewayProfileDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type GatewayProfileGetParams struct {
	// Specify the Cloudflare account identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type GatewayProfileGetResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	// Indicate whether the API call was successful.
	Success GatewayProfileGetResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  GatewayProfileGetResponse                `json:"result"`
	JSON    gatewayProfileGetResponseEnvelopeJSON    `json:"-"`
}

// gatewayProfileGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [GatewayProfileGetResponseEnvelope]
type gatewayProfileGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicate whether the API call was successful.
type GatewayProfileGetResponseEnvelopeSuccess bool

const (
	GatewayProfileGetResponseEnvelopeSuccessTrue GatewayProfileGetResponseEnvelopeSuccess = true
)

func (r GatewayProfileGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case GatewayProfileGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type GatewayProfileReferencesParams struct {
	// Specify the Cloudflare account identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type GatewayProfileReferencesResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	// Indicate whether the API call was successful.
	Success GatewayProfileReferencesResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  GatewayProfileReferencesResponse                `json:"result"`
	JSON    gatewayProfileReferencesResponseEnvelopeJSON    `json:"-"`
}

// gatewayProfileReferencesResponseEnvelopeJSON contains the JSON metadata for the
// struct [GatewayProfileReferencesResponseEnvelope]
type gatewayProfileReferencesResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *GatewayProfileReferencesResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r gatewayProfileReferencesResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicate whether the API call was successful.
type GatewayProfileReferencesResponseEnvelopeSuccess bool

const (
	GatewayProfileReferencesResponseEnvelopeSuccessTrue GatewayProfileReferencesResponseEnvelopeSuccess = true
)

func (r GatewayProfileReferencesResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case GatewayProfileReferencesResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
