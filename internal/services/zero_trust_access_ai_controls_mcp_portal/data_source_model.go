// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_ai_controls_mcp_portal

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustAccessAIControlsMcpPortalResultDataSourceEnvelope struct {
	Result ZeroTrustAccessAIControlsMcpPortalDataSourceModel `json:"result,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalDataSourceModel struct {
	ID               types.String                                                                           `tfsdk:"id" path:"id,computed_optional"`
	AccountID        types.String                                                                           `tfsdk:"account_id" path:"account_id,optional"`
	AllowCodeMode    types.Bool                                                                             `tfsdk:"allow_code_mode" json:"allow_code_mode,computed"`
	CodeMode         types.String                                                                           `tfsdk:"code_mode" json:"code_mode,computed"`
	CreatedAt        timetypes.RFC3339                                                                      `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedBy        types.String                                                                           `tfsdk:"created_by" json:"created_by,computed"`
	Description      types.String                                                                           `tfsdk:"description" json:"description,computed"`
	Hostname         types.String                                                                           `tfsdk:"hostname" json:"hostname,computed"`
	ModifiedAt       timetypes.RFC3339                                                                      `tfsdk:"modified_at" json:"modified_at,computed" format:"date-time"`
	ModifiedBy       types.String                                                                           `tfsdk:"modified_by" json:"modified_by,computed"`
	Name             types.String                                                                           `tfsdk:"name" json:"name,computed"`
	SecureWebGateway types.Bool                                                                             `tfsdk:"secure_web_gateway" json:"secure_web_gateway,computed"`
	Servers          customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersDataSourceModel] `tfsdk:"servers" json:"servers,computed"`
	Filter           *ZeroTrustAccessAIControlsMcpPortalFindOneByDataSourceModel                            `tfsdk:"filter"`
}

func (m *ZeroTrustAccessAIControlsMcpPortalDataSourceModel) toReadParams(_ context.Context) (params zero_trust.AccessAIControlMcpPortalReadParams, diags diag.Diagnostics) {
	params = zero_trust.AccessAIControlMcpPortalReadParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

func (m *ZeroTrustAccessAIControlsMcpPortalDataSourceModel) toListParams(_ context.Context) (params zero_trust.AccessAIControlMcpPortalListParams, diags diag.Diagnostics) {
	params = zero_trust.AccessAIControlMcpPortalListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Filter.Search.IsNull() {
		params.Search = cloudflare.F(m.Filter.Search.ValueString())
	}

	return
}

type ZeroTrustAccessAIControlsMcpPortalServersDataSourceModel struct {
	ID                           types.String                                                                                         `tfsdk:"id" json:"id,computed"`
	AuthType                     types.String                                                                                         `tfsdk:"auth_type" json:"auth_type,computed"`
	Hostname                     types.String                                                                                         `tfsdk:"hostname" json:"hostname,computed"`
	Name                         types.String                                                                                         `tfsdk:"name" json:"name,computed"`
	Prompts                      customfield.List[customfield.Map[jsontypes.Normalized]]                                              `tfsdk:"prompts" json:"prompts,computed"`
	ServerID                     types.String                                                                                         `tfsdk:"server_id" json:"server_id,computed"`
	Tools                        customfield.List[customfield.Map[jsontypes.Normalized]]                                              `tfsdk:"tools" json:"tools,computed"`
	AuthConfigSummary            customfield.NestedObject[ZeroTrustAccessAIControlsMcpPortalServersAuthConfigSummaryDataSourceModel]  `tfsdk:"auth_config_summary" json:"auth_config_summary,computed"`
	AuthenticationStatus         types.String                                                                                         `tfsdk:"authentication_status" json:"authentication_status,computed"`
	CreatedAt                    timetypes.RFC3339                                                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedBy                    types.String                                                                                         `tfsdk:"created_by" json:"created_by,computed"`
	DefaultDisabled              types.Bool                                                                                           `tfsdk:"default_disabled" json:"default_disabled,computed"`
	Description                  types.String                                                                                         `tfsdk:"description" json:"description,computed"`
	Error                        types.String                                                                                         `tfsdk:"error" json:"error,computed"`
	ErrorDetails                 customfield.NestedObject[ZeroTrustAccessAIControlsMcpPortalServersErrorDetailsDataSourceModel]       `tfsdk:"error_details" json:"error_details,computed"`
	IsSharedOAuthCallbackEnabled types.Bool                                                                                           `tfsdk:"is_shared_oauth_callback_enabled" json:"is_shared_oauth_callback_enabled,computed"`
	LastSuccessfulSync           timetypes.RFC3339                                                                                    `tfsdk:"last_successful_sync" json:"last_successful_sync,computed" format:"date-time"`
	LastSynced                   timetypes.RFC3339                                                                                    `tfsdk:"last_synced" json:"last_synced,computed" format:"date-time"`
	ModifiedAt                   timetypes.RFC3339                                                                                    `tfsdk:"modified_at" json:"modified_at,computed" format:"date-time"`
	ModifiedBy                   types.String                                                                                         `tfsdk:"modified_by" json:"modified_by,computed"`
	OnBehalf                     types.Bool                                                                                           `tfsdk:"on_behalf" json:"on_behalf,computed"`
	RegisteredAt                 timetypes.RFC3339                                                                                    `tfsdk:"registered_at" json:"registered_at,computed" format:"date-time"`
	SecureWebGateway             types.Bool                                                                                           `tfsdk:"secure_web_gateway" json:"secure_web_gateway,computed"`
	Status                       types.String                                                                                         `tfsdk:"status" json:"status,computed"`
	UpdatedPrompts               customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsDataSourceModel] `tfsdk:"updated_prompts" json:"updated_prompts,computed"`
	UpdatedTools                 customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsDataSourceModel]   `tfsdk:"updated_tools" json:"updated_tools,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalServersAuthConfigSummaryDataSourceModel struct {
	AuthMode            types.String                                                                                                        `tfsdk:"auth_mode" json:"auth_mode,computed"`
	ClientSecretVersion types.Float64                                                                                                       `tfsdk:"client_secret_version" json:"client_secret_version,computed"`
	Config              customfield.NestedObject[ZeroTrustAccessAIControlsMcpPortalServersAuthConfigSummaryConfigDataSourceModel]           `tfsdk:"config" json:"config,computed"`
	HasClientSecret     types.Bool                                                                                                          `tfsdk:"has_client_secret" json:"has_client_secret,computed"`
	RegistrationInfo    customfield.NestedObject[ZeroTrustAccessAIControlsMcpPortalServersAuthConfigSummaryRegistrationInfoDataSourceModel] `tfsdk:"registration_info" json:"registration_info,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalServersAuthConfigSummaryConfigDataSourceModel struct {
	AuthorizationEndpoint types.String `tfsdk:"authorization_endpoint" json:"authorization_endpoint,computed"`
	Issuer                types.String `tfsdk:"issuer" json:"issuer,computed"`
	Resource              types.String `tfsdk:"resource" json:"resource,computed"`
	RevocationEndpoint    types.String `tfsdk:"revocation_endpoint" json:"revocation_endpoint,computed"`
	TokenEndpoint         types.String `tfsdk:"token_endpoint" json:"token_endpoint,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalServersAuthConfigSummaryRegistrationInfoDataSourceModel struct {
	ClientID                types.String                   `tfsdk:"client_id" json:"client_id,computed"`
	RedirectURIs            customfield.List[types.String] `tfsdk:"redirect_uris" json:"redirect_uris,computed"`
	Scope                   types.String                   `tfsdk:"scope" json:"scope,computed"`
	TokenEndpointAuthMethod types.String                   `tfsdk:"token_endpoint_auth_method" json:"token_endpoint_auth_method,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalServersErrorDetailsDataSourceModel struct {
	Cause      types.String  `tfsdk:"cause" json:"cause,computed"`
	IsUpstream types.Bool    `tfsdk:"is_upstream" json:"is_upstream,computed"`
	McpCode    types.Float64 `tfsdk:"mcp_code" json:"mcp_code,computed"`
	Retryable  types.Bool    `tfsdk:"retryable" json:"retryable,computed"`
	StatusCode types.Float64 `tfsdk:"status_code" json:"status_code,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsDataSourceModel struct {
	Name              types.String `tfsdk:"name" json:"name,computed"`
	Enabled           types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PortalAlias       types.String `tfsdk:"portal_alias" json:"portal_alias,computed"`
	PortalDescription types.String `tfsdk:"portal_description" json:"portal_description,computed"`
	PortalEnabled     types.Bool   `tfsdk:"portal_enabled" json:"portal_enabled,computed"`
	ServerAlias       types.String `tfsdk:"server_alias" json:"server_alias,computed"`
	ServerDescription types.String `tfsdk:"server_description" json:"server_description,computed"`
	ServerEnabled     types.Bool   `tfsdk:"server_enabled" json:"server_enabled,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsDataSourceModel struct {
	Name              types.String `tfsdk:"name" json:"name,computed"`
	Enabled           types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PortalAlias       types.String `tfsdk:"portal_alias" json:"portal_alias,computed"`
	PortalDescription types.String `tfsdk:"portal_description" json:"portal_description,computed"`
	PortalEnabled     types.Bool   `tfsdk:"portal_enabled" json:"portal_enabled,computed"`
	ServerAlias       types.String `tfsdk:"server_alias" json:"server_alias,computed"`
	ServerDescription types.String `tfsdk:"server_description" json:"server_description,computed"`
	ServerEnabled     types.Bool   `tfsdk:"server_enabled" json:"server_enabled,computed"`
}

type ZeroTrustAccessAIControlsMcpPortalFindOneByDataSourceModel struct {
	Search types.String `tfsdk:"search" query:"search,optional"`
}
