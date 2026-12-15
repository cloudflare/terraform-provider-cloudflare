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
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/packages/pagination"
)

// ProviderConfigService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewProviderConfigService] method instead.
type ProviderConfigService struct {
	Options []option.RequestOption
}

// NewProviderConfigService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewProviderConfigService(opts ...option.RequestOption) (r *ProviderConfigService) {
	r = &ProviderConfigService{}
	r.Options = opts
	return
}

// Stores an upstream AI provider API key for an AI Gateway in the Secrets Store
// configured on the gateway, with an optional rate limit. Pass `secret` to store a
// new key, or omit it to use an existing Secrets Store secret. For aws-bedrock,
// pass `aws_role` instead to have AI Gateway assume an IAM role in your AWS
// account.
func (r *ProviderConfigService) New(ctx context.Context, gatewayID string, params ProviderConfigNewParams, opts ...option.RequestOption) (res *ProviderConfigNewResponse, err error) {
	var env ProviderConfigNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/provider_configs", params.AccountID, gatewayID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Lists the provider keys stored for an AI Gateway. Responses show a masked
// preview of each key, never the key itself.
func (r *ProviderConfigService) List(ctx context.Context, gatewayID string, params ProviderConfigListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[ProviderConfigListResponse], err error) {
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
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/provider_configs", params.AccountID, gatewayID)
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

// Lists the provider keys stored for an AI Gateway. Responses show a masked
// preview of each key, never the key itself.
func (r *ProviderConfigService) ListAutoPaging(ctx context.Context, gatewayID string, params ProviderConfigListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[ProviderConfigListResponse] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, gatewayID, params, opts...))
}

type ProviderConfigNewResponse struct {
	ID            string `json:"id" api:"required"`
	Alias         string `json:"alias" api:"required"`
	DefaultConfig bool   `json:"default_config" api:"required"`
	// Unique identifier of the AI Gateway within the account.
	GatewayID  string    `json:"gateway_id" api:"required"`
	ModifiedAt time.Time `json:"modified_at" api:"required" format:"date-time"`
	// The provider the key is for, such as `openai`. On a gateway whose
	// `secret_name_format` is `internal_id`, a custom provider's keys are stored under
	// its `id`, not `custom-<slug>`.
	ProviderSlug  string `json:"provider_slug" api:"required"`
	SecretID      string `json:"secret_id" api:"required"`
	SecretPreview string `json:"secret_preview" api:"required"`
	// The IAM role AI Gateway assumes for aws-bedrock requests, for a config that
	// holds a role instead of a key.
	AwsRole ProviderConfigNewResponseAwsRole `json:"aws_role"`
	// UTC date (YYYY-MM-DD) the gateway last selected this key to authenticate a
	// request to the provider, whether or not the request succeeded. Updated at most
	// once a day. Null if the gateway has not used the key since this field was
	// introduced.
	LastUsedAt      time.Time `json:"last_used_at" api:"nullable" format:"date"`
	RateLimit       float64   `json:"rate_limit"`
	RateLimitPeriod float64   `json:"rate_limit_period"`
	// The name of the Secrets Store secret the gateway reads this config's key from,
	// for example `my-gateway_openai_default` on a gateway whose `secret_name_format`
	// is `id`, or `cf-aig-59bbdef5-49fc-4cc1-a2bc-ea6c027dc7b9-openai-default` on
	// `internal_id`. A Google Vertex key also has two parts, named with `_part_1` and
	// `_part_2` added on `id`, or `-part-1` and `-part-2` on `internal_id`. Absent for
	// a config that holds no key.
	SecretName string                        `json:"secret_name"`
	JSON       providerConfigNewResponseJSON `json:"-"`
}

// providerConfigNewResponseJSON contains the JSON metadata for the struct
// [ProviderConfigNewResponse]
type providerConfigNewResponseJSON struct {
	ID              apijson.Field
	Alias           apijson.Field
	DefaultConfig   apijson.Field
	GatewayID       apijson.Field
	ModifiedAt      apijson.Field
	ProviderSlug    apijson.Field
	SecretID        apijson.Field
	SecretPreview   apijson.Field
	AwsRole         apijson.Field
	LastUsedAt      apijson.Field
	RateLimit       apijson.Field
	RateLimitPeriod apijson.Field
	SecretName      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *ProviderConfigNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r providerConfigNewResponseJSON) RawJSON() string {
	return r.raw
}

// The IAM role AI Gateway assumes for aws-bedrock requests, for a config that
// holds a role instead of a key.
type ProviderConfigNewResponseAwsRole struct {
	// Audience of the IAM OpenID Connect provider. The trust policy requires it as
	// `aud`.
	OIDCAudience string `json:"oidc_audience" api:"required"`
	// Issuer URL of the IAM OpenID Connect provider to create in your AWS account. The
	// role trusts this provider.
	OIDCIssuer string `json:"oidc_issuer" api:"required"`
	// AI Gateway's identity at the issuer. The trust policy requires it as `sub`.
	OIDCSubject string `json:"oidc_subject" api:"required"`
	// ARN of the IAM role in your AWS account that AI Gateway assumes for requests.
	// The role's trust policy must allow AI Gateway as the returned OIDC fields
	// describe.
	RoleArn string `json:"role_arn" api:"required"`
	// Session name that AI Gateway uses for this account. The trust policy requires it
	// as `sts:RoleSessionName`, so that only requests for this account can assume the
	// role.
	RoleSessionName string `json:"role_session_name" api:"required"`
	// AWS region whose STS endpoint AI Gateway calls to assume the role. STS must be
	// active for this region in your account. It does not set the Bedrock region.
	StsRegion string                               `json:"sts_region" api:"required"`
	JSON      providerConfigNewResponseAwsRoleJSON `json:"-"`
}

// providerConfigNewResponseAwsRoleJSON contains the JSON metadata for the struct
// [ProviderConfigNewResponseAwsRole]
type providerConfigNewResponseAwsRoleJSON struct {
	OIDCAudience    apijson.Field
	OIDCIssuer      apijson.Field
	OIDCSubject     apijson.Field
	RoleArn         apijson.Field
	RoleSessionName apijson.Field
	StsRegion       apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *ProviderConfigNewResponseAwsRole) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r providerConfigNewResponseAwsRoleJSON) RawJSON() string {
	return r.raw
}

type ProviderConfigListResponse struct {
	ID            string `json:"id" api:"required"`
	Alias         string `json:"alias" api:"required"`
	DefaultConfig bool   `json:"default_config" api:"required"`
	// Unique identifier of the AI Gateway within the account.
	GatewayID  string    `json:"gateway_id" api:"required"`
	ModifiedAt time.Time `json:"modified_at" api:"required" format:"date-time"`
	// The provider the key is for, such as `openai`. On a gateway whose
	// `secret_name_format` is `internal_id`, a custom provider's keys are stored under
	// its `id`, not `custom-<slug>`.
	ProviderSlug  string `json:"provider_slug" api:"required"`
	SecretID      string `json:"secret_id" api:"required"`
	SecretPreview string `json:"secret_preview" api:"required"`
	// The IAM role AI Gateway assumes for aws-bedrock requests, for a config that
	// holds a role instead of a key.
	AwsRole ProviderConfigListResponseAwsRole `json:"aws_role"`
	// UTC date (YYYY-MM-DD) the gateway last selected this key to authenticate a
	// request to the provider, whether or not the request succeeded. Updated at most
	// once a day. Null if the gateway has not used the key since this field was
	// introduced.
	LastUsedAt      time.Time `json:"last_used_at" api:"nullable" format:"date"`
	RateLimit       float64   `json:"rate_limit"`
	RateLimitPeriod float64   `json:"rate_limit_period"`
	// The name of the Secrets Store secret the gateway reads this config's key from,
	// for example `my-gateway_openai_default` on a gateway whose `secret_name_format`
	// is `id`, or `cf-aig-59bbdef5-49fc-4cc1-a2bc-ea6c027dc7b9-openai-default` on
	// `internal_id`. A Google Vertex key also has two parts, named with `_part_1` and
	// `_part_2` added on `id`, or `-part-1` and `-part-2` on `internal_id`. Absent for
	// a config that holds no key.
	SecretName string                         `json:"secret_name"`
	JSON       providerConfigListResponseJSON `json:"-"`
}

// providerConfigListResponseJSON contains the JSON metadata for the struct
// [ProviderConfigListResponse]
type providerConfigListResponseJSON struct {
	ID              apijson.Field
	Alias           apijson.Field
	DefaultConfig   apijson.Field
	GatewayID       apijson.Field
	ModifiedAt      apijson.Field
	ProviderSlug    apijson.Field
	SecretID        apijson.Field
	SecretPreview   apijson.Field
	AwsRole         apijson.Field
	LastUsedAt      apijson.Field
	RateLimit       apijson.Field
	RateLimitPeriod apijson.Field
	SecretName      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *ProviderConfigListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r providerConfigListResponseJSON) RawJSON() string {
	return r.raw
}

// The IAM role AI Gateway assumes for aws-bedrock requests, for a config that
// holds a role instead of a key.
type ProviderConfigListResponseAwsRole struct {
	// Audience of the IAM OpenID Connect provider. The trust policy requires it as
	// `aud`.
	OIDCAudience string `json:"oidc_audience" api:"required"`
	// Issuer URL of the IAM OpenID Connect provider to create in your AWS account. The
	// role trusts this provider.
	OIDCIssuer string `json:"oidc_issuer" api:"required"`
	// AI Gateway's identity at the issuer. The trust policy requires it as `sub`.
	OIDCSubject string `json:"oidc_subject" api:"required"`
	// ARN of the IAM role in your AWS account that AI Gateway assumes for requests.
	// The role's trust policy must allow AI Gateway as the returned OIDC fields
	// describe.
	RoleArn string `json:"role_arn" api:"required"`
	// Session name that AI Gateway uses for this account. The trust policy requires it
	// as `sts:RoleSessionName`, so that only requests for this account can assume the
	// role.
	RoleSessionName string `json:"role_session_name" api:"required"`
	// AWS region whose STS endpoint AI Gateway calls to assume the role. STS must be
	// active for this region in your account. It does not set the Bedrock region.
	StsRegion string                                `json:"sts_region" api:"required"`
	JSON      providerConfigListResponseAwsRoleJSON `json:"-"`
}

// providerConfigListResponseAwsRoleJSON contains the JSON metadata for the struct
// [ProviderConfigListResponseAwsRole]
type providerConfigListResponseAwsRoleJSON struct {
	OIDCAudience    apijson.Field
	OIDCIssuer      apijson.Field
	OIDCSubject     apijson.Field
	RoleArn         apijson.Field
	RoleSessionName apijson.Field
	StsRegion       apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *ProviderConfigListResponseAwsRole) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r providerConfigListResponseAwsRoleJSON) RawJSON() string {
	return r.raw
}

type ProviderConfigNewParams struct {
	AccountID param.Field[string]              `path:"account_id" api:"required"`
	Body      ProviderConfigNewParamsBodyUnion `json:"body"`
}

func (r ProviderConfigNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Body)
}

type ProviderConfigNewParamsBody struct {
	Alias           param.Field[string]      `json:"alias" api:"required"`
	DefaultConfig   param.Field[bool]        `json:"default_config" api:"required"`
	ProviderSlug    param.Field[string]      `json:"provider_slug" api:"required"`
	AwsRole         param.Field[interface{}] `json:"aws_role"`
	RateLimit       param.Field[float64]     `json:"rate_limit"`
	RateLimitPeriod param.Field[float64]     `json:"rate_limit_period"`
	// Provider API key to store in the Secrets Store configured on the gateway, under
	// the name the response's `secret_name` gives. Omit it to use a secret already
	// stored under that name.
	Secret   param.Field[string] `json:"secret"`
	SecretID param.Field[string] `json:"secret_id"`
}

func (r ProviderConfigNewParamsBody) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r ProviderConfigNewParamsBody) implementsProviderConfigNewParamsBodyUnion() {}

// Satisfied by [ai_gateway.ProviderConfigNewParamsBodyIAMRole],
// [ai_gateway.ProviderConfigNewParamsBodyStoredKey],
// [ProviderConfigNewParamsBody].
type ProviderConfigNewParamsBodyUnion interface {
	implementsProviderConfigNewParamsBodyUnion()
}

type ProviderConfigNewParamsBodyIAMRole struct {
	Alias param.Field[string] `json:"alias" api:"required"`
	// An IAM role in your AWS account for AI Gateway to assume, in place of a key.
	AwsRole         param.Field[ProviderConfigNewParamsBodyIAMRoleAwsRole]      `json:"aws_role" api:"required"`
	DefaultConfig   param.Field[bool]                                           `json:"default_config" api:"required"`
	ProviderSlug    param.Field[ProviderConfigNewParamsBodyIAMRoleProviderSlug] `json:"provider_slug" api:"required"`
	RateLimit       param.Field[float64]                                        `json:"rate_limit"`
	RateLimitPeriod param.Field[float64]                                        `json:"rate_limit_period"`
}

func (r ProviderConfigNewParamsBodyIAMRole) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r ProviderConfigNewParamsBodyIAMRole) implementsProviderConfigNewParamsBodyUnion() {}

// An IAM role in your AWS account for AI Gateway to assume, in place of a key.
type ProviderConfigNewParamsBodyIAMRoleAwsRole struct {
	// ARN of the IAM role in your AWS account that AI Gateway assumes for requests.
	// The role's trust policy must allow AI Gateway as the returned OIDC fields
	// describe.
	RoleArn param.Field[string] `json:"role_arn" api:"required"`
	// AWS region whose STS endpoint AI Gateway calls to assume the role. STS must be
	// active for this region in your account. It does not set the Bedrock region.
	StsRegion param.Field[string] `json:"sts_region" api:"required"`
}

func (r ProviderConfigNewParamsBodyIAMRoleAwsRole) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ProviderConfigNewParamsBodyIAMRoleProviderSlug string

const (
	ProviderConfigNewParamsBodyIAMRoleProviderSlugAwsBedrock ProviderConfigNewParamsBodyIAMRoleProviderSlug = "aws-bedrock"
)

func (r ProviderConfigNewParamsBodyIAMRoleProviderSlug) IsKnown() bool {
	switch r {
	case ProviderConfigNewParamsBodyIAMRoleProviderSlugAwsBedrock:
		return true
	}
	return false
}

type ProviderConfigNewParamsBodyStoredKey struct {
	Alias         param.Field[string] `json:"alias" api:"required"`
	DefaultConfig param.Field[bool]   `json:"default_config" api:"required"`
	// The provider the key is for, such as `openai`. On a gateway whose
	// `secret_name_format` is `internal_id`, a custom provider's keys are stored under
	// its `id`, not `custom-<slug>`.
	ProviderSlug    param.Field[string]  `json:"provider_slug" api:"required"`
	RateLimit       param.Field[float64] `json:"rate_limit"`
	RateLimitPeriod param.Field[float64] `json:"rate_limit_period"`
	// Provider API key to store in the Secrets Store configured on the gateway, under
	// the name the response's `secret_name` gives. Omit it to use a secret already
	// stored under that name.
	Secret   param.Field[string] `json:"secret"`
	SecretID param.Field[string] `json:"secret_id"`
}

func (r ProviderConfigNewParamsBodyStoredKey) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r ProviderConfigNewParamsBodyStoredKey) implementsProviderConfigNewParamsBodyUnion() {}

type ProviderConfigNewResponseEnvelope struct {
	Result  ProviderConfigNewResponse             `json:"result" api:"required"`
	Success bool                                  `json:"success" api:"required"`
	JSON    providerConfigNewResponseEnvelopeJSON `json:"-"`
}

// providerConfigNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [ProviderConfigNewResponseEnvelope]
type providerConfigNewResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ProviderConfigNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r providerConfigNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ProviderConfigListParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	Page      param.Field[int64]  `query:"page"`
	PerPage   param.Field[int64]  `query:"per_page"`
}

// URLQuery serializes [ProviderConfigListParams]'s query parameters as
// `url.Values`.
func (r ProviderConfigListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}
