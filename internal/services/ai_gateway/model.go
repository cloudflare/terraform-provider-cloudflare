// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AIGatewayResultEnvelope struct {
	Result AIGatewayModel `json:"result"`
}

type AIGatewayModel struct {
	ID                      types.String                                        `tfsdk:"id" json:"id,required"`
	AccountID               types.String                                        `tfsdk:"account_id" path:"account_id,required"`
	CacheInvalidateOnUpdate types.Bool                                          `tfsdk:"cache_invalidate_on_update" json:"cache_invalidate_on_update,required"`
	CacheTTL                types.Int64                                         `tfsdk:"cache_ttl" json:"cache_ttl,required"`
	CollectLogs             types.Bool                                          `tfsdk:"collect_logs" json:"collect_logs,required"`
	RateLimitingInterval    types.Int64                                         `tfsdk:"rate_limiting_interval" json:"rate_limiting_interval,required"`
	RateLimitingLimit       types.Int64                                         `tfsdk:"rate_limiting_limit" json:"rate_limiting_limit,required"`
	LogpushPublicKey        types.String                                        `tfsdk:"logpush_public_key" json:"logpush_public_key,optional"`
	RateLimitingTechnique   types.String                                        `tfsdk:"rate_limiting_technique" json:"rate_limiting_technique,optional"`
	RetryBackoff            types.String                                        `tfsdk:"retry_backoff" json:"retry_backoff,optional"`
	RetryDelay              types.Int64                                         `tfsdk:"retry_delay" json:"retry_delay,optional"`
	RetryMaxAttempts        types.Int64                                         `tfsdk:"retry_max_attempts" json:"retry_max_attempts,optional"`
	DLP                     *AIGatewayDLPModel                                  `tfsdk:"dlp" json:"dlp,optional"`
	Guardrails              *AIGatewayGuardrailsModel                           `tfsdk:"guardrails" json:"guardrails,optional"`
	Stripe                  *AIGatewayStripeModel                               `tfsdk:"stripe" json:"stripe,optional"`
	Authentication          types.Bool                                          `tfsdk:"authentication" json:"authentication,computed_optional"`
	ByokOnly                types.Bool                                          `tfsdk:"byok_only" json:"byok_only,computed_optional"`
	LogClassification       types.Bool                                          `tfsdk:"log_classification" json:"log_classification,computed_optional"`
	LogManagement           types.Int64                                         `tfsdk:"log_management" json:"log_management,computed_optional"`
	LogManagementStrategy   types.String                                        `tfsdk:"log_management_strategy" json:"log_management_strategy,computed_optional"`
	Logpush                 types.Bool                                          `tfsdk:"logpush" json:"logpush,computed_optional"`
	MultiproviderEnabled    types.Bool                                          `tfsdk:"multiprovider_enabled" json:"multiprovider_enabled,computed_optional"`
	StoreID                 types.String                                        `tfsdk:"store_id" json:"store_id,computed_optional"`
	WorkersAIBillingMode    types.String                                        `tfsdk:"workers_ai_billing_mode" json:"workers_ai_billing_mode,computed_optional"`
	Zdr                     types.Bool                                          `tfsdk:"zdr" json:"zdr,computed_optional"`
	Otel                    customfield.NestedObjectList[AIGatewayOtelModel]    `tfsdk:"otel" json:"otel,computed_optional"`
	SpendLimits             customfield.NestedObject[AIGatewaySpendLimitsModel] `tfsdk:"spend_limits" json:"spend_limits,computed_optional"`
	CreatedAt               timetypes.RFC3339                                   `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	FedrampLevel            types.String                                        `tfsdk:"fedramp_level" json:"fedramp_level,computed"`
	FedrampMode             types.String                                        `tfsdk:"fedramp_mode" json:"fedramp_mode,computed"`
	InternalID              types.String                                        `tfsdk:"internal_id" json:"internal_id,computed"`
	IsDefault               types.Bool                                          `tfsdk:"is_default" json:"is_default,computed"`
	ModifiedAt              timetypes.RFC3339                                   `tfsdk:"modified_at" json:"modified_at,computed" format:"date-time"`
	SecretNameFormat        types.String                                        `tfsdk:"secret_name_format" json:"secret_name_format,computed"`
	SecretNamePrefix        types.String                                        `tfsdk:"secret_name_prefix" json:"secret_name_prefix,computed"`
}

func (m AIGatewayModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m AIGatewayModel) MarshalJSONForUpdate(state AIGatewayModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type AIGatewayDLPModel struct {
	Action   types.String                  `tfsdk:"action" json:"action,optional"`
	Enabled  types.Bool                    `tfsdk:"enabled" json:"enabled,required"`
	Profiles *[]types.String               `tfsdk:"profiles" json:"profiles,optional"`
	Policies *[]*AIGatewayDLPPoliciesModel `tfsdk:"policies" json:"policies,optional"`
}

type AIGatewayDLPPoliciesModel struct {
	ID       types.String    `tfsdk:"id" json:"id,required"`
	Action   types.String    `tfsdk:"action" json:"action,required"`
	Check    *[]types.String `tfsdk:"check" json:"check,required"`
	Enabled  types.Bool      `tfsdk:"enabled" json:"enabled,required"`
	Profiles *[]types.String `tfsdk:"profiles" json:"profiles,required"`
}

type AIGatewayGuardrailsModel struct {
	Prompt   *AIGatewayGuardrailsPromptModel   `tfsdk:"prompt" json:"prompt,required"`
	Response *AIGatewayGuardrailsResponseModel `tfsdk:"response" json:"response,required"`
}

type AIGatewayGuardrailsPromptModel struct {
	P1  types.String `tfsdk:"p1" json:"P1,optional"`
	S1  types.String `tfsdk:"s1" json:"S1,optional"`
	S10 types.String `tfsdk:"s10" json:"S10,optional"`
	S11 types.String `tfsdk:"s11" json:"S11,optional"`
	S12 types.String `tfsdk:"s12" json:"S12,optional"`
	S13 types.String `tfsdk:"s13" json:"S13,optional"`
	S14 types.String `tfsdk:"s14" json:"S14,optional"`
	S2  types.String `tfsdk:"s2" json:"S2,optional"`
	S3  types.String `tfsdk:"s3" json:"S3,optional"`
	S4  types.String `tfsdk:"s4" json:"S4,optional"`
	S5  types.String `tfsdk:"s5" json:"S5,optional"`
	S6  types.String `tfsdk:"s6" json:"S6,optional"`
	S7  types.String `tfsdk:"s7" json:"S7,optional"`
	S8  types.String `tfsdk:"s8" json:"S8,optional"`
	S9  types.String `tfsdk:"s9" json:"S9,optional"`
}

type AIGatewayGuardrailsResponseModel struct {
	P1  types.String `tfsdk:"p1" json:"P1,optional"`
	S1  types.String `tfsdk:"s1" json:"S1,optional"`
	S10 types.String `tfsdk:"s10" json:"S10,optional"`
	S11 types.String `tfsdk:"s11" json:"S11,optional"`
	S12 types.String `tfsdk:"s12" json:"S12,optional"`
	S13 types.String `tfsdk:"s13" json:"S13,optional"`
	S14 types.String `tfsdk:"s14" json:"S14,optional"`
	S2  types.String `tfsdk:"s2" json:"S2,optional"`
	S3  types.String `tfsdk:"s3" json:"S3,optional"`
	S4  types.String `tfsdk:"s4" json:"S4,optional"`
	S5  types.String `tfsdk:"s5" json:"S5,optional"`
	S6  types.String `tfsdk:"s6" json:"S6,optional"`
	S7  types.String `tfsdk:"s7" json:"S7,optional"`
	S8  types.String `tfsdk:"s8" json:"S8,optional"`
	S9  types.String `tfsdk:"s9" json:"S9,optional"`
}

type AIGatewayStripeModel struct {
	Authorization types.String                        `tfsdk:"authorization" json:"authorization,required"`
	UsageEvents   *[]*AIGatewayStripeUsageEventsModel `tfsdk:"usage_events" json:"usage_events,required"`
}

type AIGatewayStripeUsageEventsModel struct {
	Payload types.String `tfsdk:"payload" json:"payload,required"`
}

type AIGatewayOtelModel struct {
	Headers       *map[string]types.String `tfsdk:"headers" json:"headers,required"`
	URL           types.String             `tfsdk:"url" json:"url,required"`
	Authorization types.String             `tfsdk:"authorization" json:"authorization,optional"`
	ContentType   types.String             `tfsdk:"content_type" json:"content_type,computed_optional"`
}

type AIGatewaySpendLimitsModel struct {
	Enabled types.Bool                                                   `tfsdk:"enabled" json:"enabled,computed_optional"`
	Rules   customfield.NestedObjectList[AIGatewaySpendLimitsRulesModel] `tfsdk:"rules" json:"rules,computed_optional"`
}

type AIGatewaySpendLimitsRulesModel struct {
	Limit             types.Float64                                      `tfsdk:"limit" json:"limit,required"`
	LimitType         types.String                                       `tfsdk:"limit_type" json:"limitType,required"`
	Window            types.Int64                                        `tfsdk:"window" json:"window,required"`
	ID                types.String                                       `tfsdk:"id" json:"id,computed_optional"`
	Enabled           types.Bool                                         `tfsdk:"enabled" json:"enabled,computed_optional"`
	Metadata          *map[string]AIGatewaySpendLimitsRulesMetadataModel `tfsdk:"metadata" json:"metadata,optional"`
	Model             *AIGatewaySpendLimitsRulesModelModel               `tfsdk:"model" json:"model,optional"`
	AIGatewayProvider *AIGatewaySpendLimitsRulesAIGatewayProviderModel   `tfsdk:"ai_gateway_provider" json:"provider,optional"`
	Technique         types.String                                       `tfsdk:"technique" json:"technique,computed_optional"`
}

type AIGatewaySpendLimitsRulesMetadataModel struct {
	Mode   types.String    `tfsdk:"mode" json:"mode,required"`
	Values *[]types.String `tfsdk:"values" json:"values,optional"`
}

type AIGatewaySpendLimitsRulesModelModel struct {
	Mode   types.String    `tfsdk:"mode" json:"mode,required"`
	Values *[]types.String `tfsdk:"values" json:"values,required"`
}

type AIGatewaySpendLimitsRulesAIGatewayProviderModel struct {
	Mode   types.String    `tfsdk:"mode" json:"mode,required"`
	Values *[]types.String `tfsdk:"values" json:"values,required"`
}
