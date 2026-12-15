// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*AIGatewaysDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"AI Gateway Metadata Read",
				"AI Gateway Read",
				"AI Gateway Write",
				"AI Search Index Engine",
				"Auto Rag Write Run Engine",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Optional:    true,
			},
			"search": schema.StringAttribute{
				Description: "Search by id",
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
				CustomType:  customfield.NewNestedObjectListType[AIGatewaysResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Unique identifier of the AI Gateway within the account.",
							Computed:    true,
						},
						"cache_invalidate_on_update": schema.BoolAttribute{
							Computed: true,
						},
						"cache_ttl": schema.Int64Attribute{
							Computed: true,
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							},
						},
						"collect_logs": schema.BoolAttribute{
							Computed: true,
						},
						"created_at": schema.StringAttribute{
							Computed:   true,
							CustomType: timetypes.RFC3339Type{},
						},
						"internal_id": schema.StringAttribute{
							Description: "Identifier of the AI Gateway that never changes and is never reused, even after the gateway is deleted. Accepted in place of the gateway ID in any gateway path.",
							Computed:    true,
						},
						"modified_at": schema.StringAttribute{
							Computed:   true,
							CustomType: timetypes.RFC3339Type{},
						},
						"rate_limiting_interval": schema.Int64Attribute{
							Computed: true,
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							},
						},
						"rate_limiting_limit": schema.Int64Attribute{
							Computed: true,
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							},
						},
						"secret_name_format": schema.StringAttribute{
							Description: "The naming scheme of the Secrets Store secrets this gateway reads. `id`: names start with the gateway's `id` and `_`, for example `my-gateway_openai_default`. `internal_id`: names start with `cf-aig-`, the gateway's internal ID and `-`, for example `cf-aig-59bbdef5-49fc-4cc1-a2bc-ea6c027dc7b9-openai-default`, and a custom provider's keys are named by its `id`. Set on create only. Without it, a new gateway gets the account's default. `internal_id` is not available to every account yet.\nAvailable values: \"id\", \"internal_id\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("id", "internal_id"),
							},
						},
						"authentication": schema.BoolAttribute{
							Description: "Require authentication for gateway access. New gateways must have authentication enabled. Once enabled, authentication cannot be disabled.",
							Computed:    true,
						},
						"byok_only": schema.BoolAttribute{
							Description: "Requires customer-provided provider credentials and prevents fallback to Unified Billing.",
							Computed:    true,
						},
						"dlp": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[AIGatewaysDLPDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"action": schema.StringAttribute{
									Description: `Available values: "BLOCK", "FLAG".`,
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("BLOCK", "FLAG"),
									},
								},
								"enabled": schema.BoolAttribute{
									Computed: true,
								},
								"profiles": schema.ListAttribute{
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"policies": schema.ListNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectListType[AIGatewaysDLPPoliciesDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Computed: true,
											},
											"action": schema.StringAttribute{
												Description: `Available values: "FLAG", "BLOCK".`,
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
												},
											},
											"check": schema.ListAttribute{
												Computed: true,
												Validators: []validator.List{
													listvalidator.ValueStringsAre(
														stringvalidator.OneOfCaseInsensitive("REQUEST", "RESPONSE"),
													),
												},
												CustomType:  customfield.NewListType[types.String](ctx),
												ElementType: types.StringType,
											},
											"enabled": schema.BoolAttribute{
												Computed: true,
											},
											"profiles": schema.ListAttribute{
												Computed:    true,
												CustomType:  customfield.NewListType[types.String](ctx),
												ElementType: types.StringType,
											},
										},
									},
								},
							},
						},
						"fedramp_level": schema.StringAttribute{
							Description: "FedRAMP compliance level: fedramp-medium or fedramp-high.\nAvailable values: \"fedramp-medium\", \"fedramp-high\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("fedramp-medium", "fedramp-high"),
							},
						},
						"fedramp_mode": schema.StringAttribute{
							Description: "FedRAMP enforcement mode. \"prefer\" prioritizes compliant connectors but allows fallback. \"require\" strictly filters.\nAvailable values: \"prefer\", \"require\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("prefer", "require"),
							},
						},
						"guardrails": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[AIGatewaysGuardrailsDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"prompt": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[AIGatewaysGuardrailsPromptDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"p1": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s1": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s10": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s11": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s12": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s13": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s14": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s2": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s3": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s4": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s5": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s6": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s7": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s8": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s9": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
									},
								},
								"response": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[AIGatewaysGuardrailsResponseDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"p1": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s1": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s10": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s11": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s12": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s13": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s14": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s2": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s3": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s4": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s5": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s6": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s7": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s8": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
										"s9": schema.StringAttribute{
											Description: `Available values: "FLAG", "BLOCK".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
											},
										},
									},
								},
							},
						},
						"is_default": schema.BoolAttribute{
							Computed: true,
						},
						"log_classification": schema.BoolAttribute{
							Computed: true,
						},
						"log_management": schema.Int64Attribute{
							Computed: true,
							Validators: []validator.Int64{
								int64validator.Between(10000, 10000000),
							},
						},
						"log_management_strategy": schema.StringAttribute{
							Description: `Available values: "STOP_INSERTING", "DELETE_OLDEST".`,
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("STOP_INSERTING", "DELETE_OLDEST"),
							},
						},
						"logpush": schema.BoolAttribute{
							Computed: true,
						},
						"logpush_public_key": schema.StringAttribute{
							Computed: true,
						},
						"multiprovider_enabled": schema.BoolAttribute{
							Description: "Lets requests to a model use every provider that serves it. When off, a model uses only the providers it launched with, so a provider added later receives none of its traffic. A request that names providers (the cf-aig-allowed-providers header or routing.allowedProviders) can still use any of them. Model aliases (custom/) are not restricted.",
							Computed:    true,
						},
						"otel": schema.ListNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectListType[AIGatewaysOtelDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"headers": schema.MapAttribute{
										Computed:    true,
										CustomType:  customfield.NewMapType[types.String](ctx),
										ElementType: types.StringType,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
									"authorization": schema.StringAttribute{
										Description: "Names the Secrets Store secret that holds the collector's Authorization header value: `<id>_otel_<authorization>` on a gateway whose `secret_name_format` is `id`, `cf-aig-<internal_id>-otel-<authorization>` on `internal_id`.",
										Computed:    true,
									},
									"content_type": schema.StringAttribute{
										Description: `Available values: "json", "protobuf".`,
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive("json", "protobuf"),
										},
									},
								},
							},
						},
						"rate_limiting_technique": schema.StringAttribute{
							Description: `Available values: "fixed", "sliding".`,
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("fixed", "sliding"),
							},
						},
						"retry_backoff": schema.StringAttribute{
							Description: "Backoff strategy for retry delays\nAvailable values: \"constant\", \"linear\", \"exponential\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"constant",
									"linear",
									"exponential",
								),
							},
						},
						"retry_delay": schema.Int64Attribute{
							Description: "Delay between retry attempts in milliseconds (0-60000)",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.Between(0, 60000),
							},
						},
						"retry_max_attempts": schema.Int64Attribute{
							Description: "Maximum number of retry attempts for failed requests (1-5)",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.Between(1, 5),
							},
						},
						"secret_name_prefix": schema.StringAttribute{
							Description: "What every Secrets Store secret name this gateway reads starts with: `<id>_` on `secret_name_format` `id`, `cf-aig-<internal_id>-` on `internal_id`. The rest of a name also depends on `secret_name_format`.",
							Computed:    true,
						},
						"spend_limits": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[AIGatewaysSpendLimitsDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"enabled": schema.BoolAttribute{
									Computed: true,
								},
								"rules": schema.ListNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectListType[AIGatewaysSpendLimitsRulesDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"limit": schema.Float64Attribute{
												Computed: true,
												Validators: []validator.Float64{
													float64validator.AtLeast(0),
												},
											},
											"limit_type": schema.StringAttribute{
												Description: `Available values: "cost".`,
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("cost"),
												},
											},
											"window": schema.Int64Attribute{
												Computed: true,
												Validators: []validator.Int64{
													int64validator.AtLeast(0),
												},
											},
											"id": schema.StringAttribute{
												Computed: true,
											},
											"enabled": schema.BoolAttribute{
												Computed: true,
											},
											"metadata": schema.MapNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectMapType[AIGatewaysSpendLimitsRulesMetadataDataSourceModel](ctx),
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"mode": schema.StringAttribute{
															Description: `Available values: "partition", "filter".`,
															Computed:    true,
															Validators: []validator.String{
																stringvalidator.OneOfCaseInsensitive("partition", "filter"),
															},
														},
														"values": schema.ListAttribute{
															Computed:    true,
															CustomType:  customfield.NewListType[types.String](ctx),
															ElementType: types.StringType,
														},
													},
												},
											},
											"model": schema.SingleNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectType[AIGatewaysSpendLimitsRulesModelDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"mode": schema.StringAttribute{
														Description: `Available values: "filter".`,
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive("filter"),
														},
													},
													"values": schema.ListAttribute{
														Computed:    true,
														CustomType:  customfield.NewListType[types.String](ctx),
														ElementType: types.StringType,
													},
												},
											},
											"ai_gateway_provider": schema.SingleNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectType[AIGatewaysSpendLimitsRulesAIGatewayProviderDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"mode": schema.StringAttribute{
														Description: `Available values: "filter".`,
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive("filter"),
														},
													},
													"values": schema.ListAttribute{
														Computed:    true,
														CustomType:  customfield.NewListType[types.String](ctx),
														ElementType: types.StringType,
													},
												},
											},
											"technique": schema.StringAttribute{
												Description: `Available values: "fixed", "sliding".`,
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("fixed", "sliding"),
												},
											},
										},
									},
								},
							},
						},
						"store_id": schema.StringAttribute{
							Description: "Secrets Store used by this gateway. Omit on update to keep the current store. Cannot be cleared while stored keys or secret references depend on it.",
							Computed:    true,
						},
						"stripe": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[AIGatewaysStripeDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"authorization": schema.StringAttribute{
									Computed: true,
								},
								"usage_events": schema.ListNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectListType[AIGatewaysStripeUsageEventsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"payload": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
							},
						},
						"workers_ai_billing_mode": schema.StringAttribute{
							Description: "Controls how Workers AI inference calls routed through this gateway are billed. 'postpaid' bills the account directly through Workers AI; 'unified' deducts credits via AI Gateway using neuron-based pricing and delegates billing to AI Gateway.\nAvailable values: \"postpaid\", \"unified\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("postpaid", "unified"),
							},
						},
						"zdr": schema.BoolAttribute{
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func (d *AIGatewaysDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *AIGatewaysDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
