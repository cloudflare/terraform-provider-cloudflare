// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_ai_controls_mcp_server

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*ZeroTrustAccessAIControlsMcpServerResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"MCP Portals Read",
				"MCP Portals Write",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique identifier for the MCP server.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"account_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"auth_type": schema.StringAttribute{
				Description: "Authentication method used to connect to the upstream MCP server.\nAvailable values: \"oauth\", \"bearer\", \"unauthenticated\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"oauth",
						"bearer",
						"unauthenticated",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"hostname": schema.StringAttribute{
				Description:   "URL of the upstream MCP endpoint.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description: "Display name for the MCP server.",
				Required:    true,
			},
			"auth_credentials": schema.StringAttribute{
				Description: "Credential configuration for the upstream MCP server. For auth_type \"bearer\", either a raw token string (e.g. \"sk-abc123\"), which is wrapped server-side as `Authorization: Bearer <token>`, or a JSON-encoded object of the form `{\"headers\":{\"Header-Name\":\"value\",...}}` for custom or multiple static headers (e.g. Cloudflare Access service tokens: `{\"headers\":{\"cf-access-client-id\":\"...\",\"cf-access-client-secret\":\"...\"}}`). For auth_type \"oauth\" with a pre-registered client, send a JSON-encoded object containing `auth_mode:\"manual\"`, `config.authorization_endpoint`, `config.token_endpoint`, and `registration_info.client_id`. Also provide `registration_info.redirect_uris` unless `is_shared_oauth_callback_enabled` is true. Optional fields include `config.issuer`, `config.revocation_endpoint`, `registration_info.scope`, and `registration_info.token_endpoint_auth_method`. Send the client secret in the separate `client_secret` field. Omit `auth_credentials` on update to preserve the existing configuration.",
				Optional:    true,
				Sensitive:   true,
			},
			"client_secret": schema.StringAttribute{
				Description: "Provides 'client_secret' for a pre-registered OAuth client. This field is accepted on create or update only when 'auth_credentials.auth_mode' is 'manual'. It is required when creating an MCP server with manual OAuth credentials or changing an existing server to use manual OAuth credentials. Omit 'client_secret' on update to preserve the existing secret. Provide a new 'client_secret' to rotate the secret. The secret is never returned by read, create, or update requests.",
				Optional:    true,
				Sensitive:   true,
			},
			"description": schema.StringAttribute{
				Description: "Optional description of the MCP server.",
				Optional:    true,
			},
			"updated_prompts": schema.ListNestedAttribute{
				Description: "Server-wide prompt capability overrides.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "Name of the tool or prompt capability to override.",
							Required:    true,
						},
						"alias": schema.StringAttribute{
							Description: "Custom name exposed for the capability.",
							Optional:    true,
						},
						"description": schema.StringAttribute{
							Description: "Custom description exposed for the capability.",
							Optional:    true,
						},
						"enabled": schema.BoolAttribute{
							Description: "Whether the capability is available through the MCP server.",
							Optional:    true,
						},
					},
				},
			},
			"updated_tools": schema.ListNestedAttribute{
				Description: "Server-wide tool capability overrides.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "Name of the tool or prompt capability to override.",
							Required:    true,
						},
						"alias": schema.StringAttribute{
							Description: "Custom name exposed for the capability.",
							Optional:    true,
						},
						"description": schema.StringAttribute{
							Description: "Custom description exposed for the capability.",
							Optional:    true,
						},
						"enabled": schema.BoolAttribute{
							Description: "Whether the capability is available through the MCP server.",
							Optional:    true,
						},
					},
				},
			},
			"is_shared_oauth_callback_enabled": schema.BoolAttribute{
				Description:   "When true, per-user authorization uses the shared Cloudflare callback URL as the 'redirect_uri' instead of the portal callback URL. The default is false. Set 'is_shared_oauth_callback_enabled' to true to enable the shared Cloudflare callback URL for this MCP server.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"secure_web_gateway": schema.BoolAttribute{
				Description: "Route outbound traffic to this MCP server through Zero Trust Secure Web Gateway.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"authentication_status": schema.StringAttribute{
				Description: "Whether administrative authentication is required before capabilities can be synced. Manual OAuth is user-managed and has no administrative authentication flow.\nAvailable values: \"not_required\", \"required\", \"connected\", \"stale\", \"manual\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"not_required",
						"required",
						"connected",
						"stale",
						"manual",
					),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"created_by": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"error": schema.StringAttribute{
				Computed: true,
			},
			"last_successful_sync": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"last_synced": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"modified_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"modified_by": schema.StringAttribute{
				Computed: true,
			},
			"registered_at": schema.StringAttribute{
				Description: "Timestamp of the most recent successful admin OAuth registration.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"status": schema.StringAttribute{
				Description: "Current sync state of the server\nAvailable values: \"waiting\", \"ready\", \"stale\", \"error\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"waiting",
						"ready",
						"stale",
						"error",
					),
				},
			},
			"prompts": schema.ListAttribute{
				Computed:   true,
				CustomType: customfield.NewListType[customfield.Map[jsontypes.Normalized]](ctx),
				ElementType: types.MapType{
					ElemType: jsontypes.NormalizedType{},
				},
			},
			"tools": schema.ListAttribute{
				Computed:   true,
				CustomType: customfield.NewListType[customfield.Map[jsontypes.Normalized]](ctx),
				ElementType: types.MapType{
					ElemType: jsontypes.NormalizedType{},
				},
			},
			"auth_config_summary": schema.SingleNestedAttribute{
				Description: "Safe subset of auth_credentials surfaced to the dashboard. Includes auth_mode (dcr|manual), has_client_secret, client_secret_version, and the OAuth endpoints + client_id for manual servers. Never includes the secret value.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpServerAuthConfigSummaryModel](ctx),
				Attributes: map[string]schema.Attribute{
					"auth_mode": schema.StringAttribute{
						Description: `Available values: "dcr", "manual".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("dcr", "manual"),
						},
					},
					"client_secret_version": schema.Float64Attribute{
						Computed: true,
					},
					"config": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpServerAuthConfigSummaryConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"authorization_endpoint": schema.StringAttribute{
								Computed: true,
							},
							"issuer": schema.StringAttribute{
								Computed: true,
							},
							"resource": schema.StringAttribute{
								Computed: true,
							},
							"revocation_endpoint": schema.StringAttribute{
								Computed: true,
							},
							"token_endpoint": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"has_client_secret": schema.BoolAttribute{
						Computed: true,
					},
					"registration_info": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpServerAuthConfigSummaryRegistrationInfoModel](ctx),
						Attributes: map[string]schema.Attribute{
							"client_id": schema.StringAttribute{
								Computed: true,
							},
							"redirect_uris": schema.ListAttribute{
								Computed:    true,
								CustomType:  customfield.NewListType[types.String](ctx),
								ElementType: types.StringType,
							},
							"scope": schema.StringAttribute{
								Computed: true,
							},
							"token_endpoint_auth_method": schema.StringAttribute{
								Computed: true,
							},
						},
					},
				},
			},
			"error_details": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpServerErrorDetailsModel](ctx),
				Attributes: map[string]schema.Attribute{
					"cause": schema.StringAttribute{
						Description: "Underlying error message",
						Computed:    true,
					},
					"is_upstream": schema.BoolAttribute{
						Description: "True = MCP server returned an error. False = couldn't reach the server",
						Computed:    true,
					},
					"mcp_code": schema.Float64Attribute{
						Description: "MCP protocol error code",
						Computed:    true,
					},
					"retryable": schema.BoolAttribute{
						Description: "Whether the error is transient and worth retrying",
						Computed:    true,
					},
					"status_code": schema.Float64Attribute{
						Description: "HTTP status code from the server",
						Computed:    true,
					},
				},
			},
		},
	}
}

func (r *ZeroTrustAccessAIControlsMcpServerResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ZeroTrustAccessAIControlsMcpServerResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
