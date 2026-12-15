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
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*AIGatewayResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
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
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique identifier of the AI Gateway within the account.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"account_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"cache_invalidate_on_update": schema.BoolAttribute{
				Required: true,
			},
			"cache_ttl": schema.Int64Attribute{
				Required: true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"collect_logs": schema.BoolAttribute{
				Required: true,
			},
			"rate_limiting_interval": schema.Int64Attribute{
				Required: true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"rate_limiting_limit": schema.Int64Attribute{
				Required: true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"logpush_public_key": schema.StringAttribute{
				Optional: true,
			},
			"rate_limiting_technique": schema.StringAttribute{
				Description: `Available values: "fixed", "sliding".`,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("fixed", "sliding"),
				},
			},
			"retry_backoff": schema.StringAttribute{
				Description: "Backoff strategy for retry delays\nAvailable values: \"constant\", \"linear\", \"exponential\".",
				Optional:    true,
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
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(0, 60000),
				},
			},
			"retry_max_attempts": schema.Int64Attribute{
				Description: "Maximum number of retry attempts for failed requests (1-5)",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(1, 5),
				},
			},
			"dlp": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"action": schema.StringAttribute{
						Description: `Available values: "BLOCK", "FLAG".`,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("BLOCK", "FLAG"),
						},
					},
					"enabled": schema.BoolAttribute{
						Required: true,
					},
					"profiles": schema.ListAttribute{
						Optional:    true,
						ElementType: types.StringType,
					},
					"policies": schema.ListNestedAttribute{
						Optional: true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Required: true,
								},
								"action": schema.StringAttribute{
									Description: `Available values: "FLAG", "BLOCK".`,
									Required:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
									},
								},
								"check": schema.ListAttribute{
									Required: true,
									Validators: []validator.List{
										listvalidator.ValueStringsAre(
											stringvalidator.OneOfCaseInsensitive("REQUEST", "RESPONSE"),
										),
									},
									ElementType: types.StringType,
								},
								"enabled": schema.BoolAttribute{
									Required: true,
								},
								"profiles": schema.ListAttribute{
									Required:    true,
									ElementType: types.StringType,
								},
							},
						},
					},
				},
			},
			"guardrails": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"prompt": schema.SingleNestedAttribute{
						Required: true,
						Attributes: map[string]schema.Attribute{
							"p1": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s1": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s10": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s11": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s12": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s13": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s14": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s2": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s3": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s4": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s5": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s6": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s7": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s8": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s9": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
						},
					},
					"response": schema.SingleNestedAttribute{
						Required: true,
						Attributes: map[string]schema.Attribute{
							"p1": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s1": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s10": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s11": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s12": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s13": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s14": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s2": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s3": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s4": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s5": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s6": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s7": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s8": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
							"s9": schema.StringAttribute{
								Description: `Available values: "FLAG", "BLOCK".`,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("FLAG", "BLOCK"),
								},
							},
						},
					},
				},
			},
			"stripe": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"authorization": schema.StringAttribute{
						Required: true,
					},
					"usage_events": schema.ListNestedAttribute{
						Required: true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"payload": schema.StringAttribute{
									Required: true,
								},
							},
						},
					},
				},
			},
			"authentication": schema.BoolAttribute{
				Description:   "Require authentication for gateway access. New gateways must have authentication enabled. Once enabled, authentication cannot be disabled.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"byok_only": schema.BoolAttribute{
				Description:   "Requires customer-provided provider credentials and prevents fallback to Unified Billing.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"log_classification": schema.BoolAttribute{
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"log_management": schema.Int64Attribute{
				Computed: true,
				Optional: true,
				Validators: []validator.Int64{
					int64validator.Between(10000, 10000000),
				},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseNonNullStateForUnknown()},
			},
			"log_management_strategy": schema.StringAttribute{
				Description: `Available values: "STOP_INSERTING", "DELETE_OLDEST".`,
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("STOP_INSERTING", "DELETE_OLDEST"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"logpush": schema.BoolAttribute{
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"multiprovider_enabled": schema.BoolAttribute{
				Description:   "Lets requests to a model use every provider that serves it. When off, a model uses only the providers it launched with, so a provider added later receives none of its traffic. A request that names providers (the cf-aig-allowed-providers header or routing.allowedProviders) can still use any of them. Model aliases (custom/) are not restricted.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"store_id": schema.StringAttribute{
				Description:   "Secrets Store used by this gateway. Omit on update to keep the current store. Cannot be cleared while stored keys or secret references depend on it.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"workers_ai_billing_mode": schema.StringAttribute{
				Description: "Controls how Workers AI inference calls routed through this gateway are billed. 'postpaid' bills the account directly through Workers AI; 'unified' deducts credits via AI Gateway using neuron-based pricing and delegates billing to AI Gateway.\nAvailable values: \"postpaid\", \"unified\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("postpaid", "unified"),
				},
				Default: stringdefault.StaticString("postpaid"),
			},
			"zdr": schema.BoolAttribute{
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"otel": schema.ListNestedAttribute{
				Computed:   true,
				Optional:   true,
				CustomType: customfield.NewNestedObjectListType[AIGatewayOtelModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"headers": schema.MapAttribute{
							Required:    true,
							ElementType: types.StringType,
						},
						"url": schema.StringAttribute{
							Required: true,
						},
						"authorization": schema.StringAttribute{
							Description: "Names the Secrets Store secret that holds the collector's Authorization header value: `<id>_otel_<authorization>` on a gateway whose `secret_name_format` is `id`, `cf-aig-<internal_id>-otel-<authorization>` on `internal_id`.",
							Optional:    true,
						},
						"content_type": schema.StringAttribute{
							Description: `Available values: "json", "protobuf".`,
							Computed:    true,
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("json", "protobuf"),
							},
							Default: stringdefault.StaticString("json"),
						},
					},
				},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseNonNullStateForUnknown()},
			},
			"spend_limits": schema.SingleNestedAttribute{
				Computed:   true,
				Optional:   true,
				CustomType: customfield.NewNestedObjectType[AIGatewaySpendLimitsModel](ctx),
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Computed: true,
						Optional: true,
						Default:  booldefault.StaticBool(false),
					},
					"rules": schema.ListNestedAttribute{
						Computed:   true,
						Optional:   true,
						CustomType: customfield.NewNestedObjectListType[AIGatewaySpendLimitsRulesModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"limit": schema.Float64Attribute{
									Required: true,
									Validators: []validator.Float64{
										float64validator.AtLeast(0),
									},
								},
								"limit_type": schema.StringAttribute{
									Description: `Available values: "cost".`,
									Required:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("cost"),
									},
								},
								"window": schema.Int64Attribute{
									Required: true,
									Validators: []validator.Int64{
										int64validator.AtLeast(0),
									},
								},
								"id": schema.StringAttribute{
									Computed: true,
									Optional: true,
									Default:  stringdefault.StaticString("00000000"),
								},
								"enabled": schema.BoolAttribute{
									Computed: true,
									Optional: true,
									Default:  booldefault.StaticBool(true),
								},
								"metadata": schema.MapNestedAttribute{
									Optional: true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"mode": schema.StringAttribute{
												Description: `Available values: "partition", "filter".`,
												Required:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("partition", "filter"),
												},
											},
											"values": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
										},
									},
								},
								"model": schema.SingleNestedAttribute{
									Optional: true,
									Attributes: map[string]schema.Attribute{
										"mode": schema.StringAttribute{
											Description: `Available values: "filter".`,
											Required:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("filter"),
											},
										},
										"values": schema.ListAttribute{
											Required:    true,
											ElementType: types.StringType,
										},
									},
								},
								"ai_gateway_provider": schema.SingleNestedAttribute{
									Optional: true,
									Attributes: map[string]schema.Attribute{
										"mode": schema.StringAttribute{
											Description: `Available values: "filter".`,
											Required:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("filter"),
											},
										},
										"values": schema.ListAttribute{
											Required:    true,
											ElementType: types.StringType,
										},
									},
								},
								"technique": schema.StringAttribute{
									Description: `Available values: "fixed", "sliding".`,
									Computed:    true,
									Optional:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("fixed", "sliding"),
									},
									Default: stringdefault.StaticString("sliding"),
								},
							},
						},
						PlanModifiers: []planmodifier.List{listplanmodifier.UseNonNullStateForUnknown()},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseNonNullStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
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
			"internal_id": schema.StringAttribute{
				Description: "Identifier of the AI Gateway that never changes and is never reused, even after the gateway is deleted. Accepted in place of the gateway ID in any gateway path.",
				Computed:    true,
			},
			"is_default": schema.BoolAttribute{
				Computed: true,
			},
			"modified_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"secret_name_format": schema.StringAttribute{
				Description: "The naming scheme of the Secrets Store secrets this gateway reads. `id`: names start with the gateway's `id` and `_`, for example `my-gateway_openai_default`. `internal_id`: names start with `cf-aig-`, the gateway's internal ID and `-`, for example `cf-aig-59bbdef5-49fc-4cc1-a2bc-ea6c027dc7b9-openai-default`, and a custom provider's keys are named by its `id`. Set on create only. Without it, a new gateway gets the account's default. `internal_id` is not available to every account yet.\nAvailable values: \"id\", \"internal_id\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("id", "internal_id"),
				},
			},
			"secret_name_prefix": schema.StringAttribute{
				Description: "What every Secrets Store secret name this gateway reads starts with: `<id>_` on `secret_name_format` `id`, `cf-aig-<internal_id>-` on `internal_id`. The rest of a name also depends on `secret_name_format`.",
				Computed:    true,
			},
		},
	}
}

func (r *AIGatewayResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *AIGatewayResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
