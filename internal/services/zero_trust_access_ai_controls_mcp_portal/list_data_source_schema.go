// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_ai_controls_mcp_portal

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*ZeroTrustAccessAIControlsMcpPortalsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"MCP Portals Read",
				"MCP Portals Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Optional: true,
			},
			"search": schema.StringAttribute{
				Description: "Search by id, name, hostname",
				Optional:    true,
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"result": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[ZeroTrustAccessAIControlsMcpPortalsResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Unique identifier for the MCP portal.",
							Computed:    true,
						},
						"hostname": schema.StringAttribute{
							Description: "Hostname where the MCP portal is available.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Display name for the MCP portal.",
							Computed:    true,
						},
						"servers": schema.ListNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectListType[ZeroTrustAccessAIControlsMcpPortalsServersDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique identifier for the MCP server.",
										Computed:    true,
									},
									"auth_type": schema.StringAttribute{
										Description: "Authentication method used to connect to the upstream MCP server.\nAvailable values: \"oauth\", \"bearer\", \"unauthenticated\".",
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive(
												"oauth",
												"bearer",
												"unauthenticated",
											),
										},
									},
									"hostname": schema.StringAttribute{
										Description: "URL of the upstream MCP endpoint.",
										Computed:    true,
									},
									"name": schema.StringAttribute{
										Description: "Display name for the MCP server.",
										Computed:    true,
									},
									"prompts": schema.ListAttribute{
										Computed:   true,
										CustomType: customfield.NewListType[customfield.Map[jsontypes.Normalized]](ctx),
										ElementType: types.MapType{
											ElemType: jsontypes.NormalizedType{},
										},
									},
									"server_id": schema.StringAttribute{
										Description: "Unique identifier for the MCP server.",
										Computed:    true,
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
										CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpPortalsServersAuthConfigSummaryDataSourceModel](ctx),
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
												CustomType: customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpPortalsServersAuthConfigSummaryConfigDataSourceModel](ctx),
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
												CustomType: customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpPortalsServersAuthConfigSummaryRegistrationInfoDataSourceModel](ctx),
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
										Computed:   true,
										CustomType: timetypes.RFC3339Type{},
									},
									"created_by": schema.StringAttribute{
										Computed: true,
									},
									"default_disabled": schema.BoolAttribute{
										Description: "Hide this server's tools and prompts by default. To expose specific capabilities, set enabled: true for them in updated_tools or updated_prompts.",
										Computed:    true,
									},
									"description": schema.StringAttribute{
										Description: "Optional description of the MCP server.",
										Computed:    true,
									},
									"error": schema.StringAttribute{
										Computed: true,
									},
									"error_details": schema.SingleNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectType[ZeroTrustAccessAIControlsMcpPortalsServersErrorDetailsDataSourceModel](ctx),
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
									"is_shared_oauth_callback_enabled": schema.BoolAttribute{
										Description: "When true, per-user authorization uses the shared Cloudflare callback URL as the 'redirect_uri' instead of the portal callback URL. The default is false. Set 'is_shared_oauth_callback_enabled' to true to enable the shared Cloudflare callback URL for this MCP server.",
										Computed:    true,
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
									"on_behalf": schema.BoolAttribute{
										Computed: true,
									},
									"registered_at": schema.StringAttribute{
										Description: "Timestamp of the most recent successful admin OAuth registration.",
										Computed:    true,
										CustomType:  timetypes.RFC3339Type{},
									},
									"secure_web_gateway": schema.BoolAttribute{
										Description: "Route outbound traffic to this MCP server through Zero Trust Secure Web Gateway.",
										Computed:    true,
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
									"updated_prompts": schema.ListNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectListType[ZeroTrustAccessAIControlsMcpPortalsServersUpdatedPromptsDataSourceModel](ctx),
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"name": schema.StringAttribute{
													Computed: true,
												},
												"enabled": schema.BoolAttribute{
													Description: "Effective availability of the capability: the portal-level value when set, otherwise the server-level value.",
													Computed:    true,
												},
												"portal_alias": schema.StringAttribute{
													Computed: true,
												},
												"portal_description": schema.StringAttribute{
													Computed: true,
												},
												"portal_enabled": schema.BoolAttribute{
													Description: "Availability set on this portal. Absent when the portal does not set it.",
													Computed:    true,
												},
												"server_alias": schema.StringAttribute{
													Computed: true,
												},
												"server_description": schema.StringAttribute{
													Computed: true,
												},
												"server_enabled": schema.BoolAttribute{
													Description: "Availability set on the MCP server. Absent when the server does not set it.",
													Computed:    true,
												},
											},
										},
									},
									"updated_tools": schema.ListNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectListType[ZeroTrustAccessAIControlsMcpPortalsServersUpdatedToolsDataSourceModel](ctx),
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"name": schema.StringAttribute{
													Computed: true,
												},
												"enabled": schema.BoolAttribute{
													Description: "Effective availability of the capability: the portal-level value when set, otherwise the server-level value.",
													Computed:    true,
												},
												"portal_alias": schema.StringAttribute{
													Computed: true,
												},
												"portal_description": schema.StringAttribute{
													Computed: true,
												},
												"portal_enabled": schema.BoolAttribute{
													Description: "Availability set on this portal. Absent when the portal does not set it.",
													Computed:    true,
												},
												"server_alias": schema.StringAttribute{
													Computed: true,
												},
												"server_description": schema.StringAttribute{
													Computed: true,
												},
												"server_enabled": schema.BoolAttribute{
													Description: "Availability set on the MCP server. Absent when the server does not set it.",
													Computed:    true,
												},
											},
										},
									},
								},
							},
						},
						"allow_code_mode": schema.BoolAttribute{
							Description:        "Deprecated: use `code_mode` for new integrations. `true` maps to any non-off Code Mode policy; `false` maps to `code_mode: off`. If both fields are sent, they must be consistent or the request returns a 400.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"code_mode": schema.StringAttribute{
							Description: "Code Mode policy for this portal. `off`: Code Mode is unavailable; query parameters are ignored. `opt_in`: Code Mode is off by default; clients turn it on with `?codemode=search_and_execute`. `default_on`: Code Mode is on by default; clients can opt out with `?codemode=off`. `enforced`: Code Mode is always on; query parameters are ignored. Defaults to `opt_in` when omitted on create. If both `code_mode` and `allow_code_mode` are sent, they must be consistent or the request returns a 400.\nAvailable values: \"off\", \"opt_in\", \"default_on\", \"enforced\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"off",
									"opt_in",
									"default_on",
									"enforced",
								),
							},
						},
						"created_at": schema.StringAttribute{
							Computed:   true,
							CustomType: timetypes.RFC3339Type{},
						},
						"created_by": schema.StringAttribute{
							Computed: true,
						},
						"description": schema.StringAttribute{
							Description: "Optional description of the MCP portal.",
							Computed:    true,
						},
						"modified_at": schema.StringAttribute{
							Computed:   true,
							CustomType: timetypes.RFC3339Type{},
						},
						"modified_by": schema.StringAttribute{
							Computed: true,
						},
						"secure_web_gateway": schema.BoolAttribute{
							Description: "Route outbound MCP traffic through Zero Trust Secure Web Gateway.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *ZeroTrustAccessAIControlsMcpPortalsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *ZeroTrustAccessAIControlsMcpPortalsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
