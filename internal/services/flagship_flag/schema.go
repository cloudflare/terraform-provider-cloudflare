// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package flagship_flag

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*FlagshipFlagResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Flagship Read",
				"Flagship Write",
			},
		}.String(),
		Version: 501,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique identifier for the flag within an app. Used in all evaluation and SDK calls.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"key": schema.StringAttribute{
				Description:   "Unique identifier for the flag within an app. Used in all evaluation and SDK calls.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"account_id": schema.StringAttribute{
				Description:   "Cloudflare account ID that owns the Flagship app.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"app_id": schema.StringAttribute{
				Description:   "Flagship app ID returned when the app was created.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"default_variation": schema.StringAttribute{
				Description: "Variation served when no rule matches or the flag is disabled. Must be a key in `variations`.",
				Required:    true,
			},
			"enabled": schema.BoolAttribute{
				Description: "When false, the flag bypasses all rules and always serves `default_variation`.",
				Required:    true,
			},
			"rules": schema.ListNestedAttribute{
				Description: "Targeting rules evaluated in ascending `priority`; the first matching rule wins. An empty array means the flag always serves `default_variation`.",
				Required:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"conditions": schema.ListNestedAttribute{
							Description: "Conditions the context must satisfy for this rule to match. An empty array matches all contexts.",
							Required:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"attribute": schema.StringAttribute{
										Optional: true,
									},
									"operator": schema.StringAttribute{
										Description: `Available values: "equals", "not_equals", "greater_than", "less_than", "greater_than_or_equals", "less_than_or_equals", "contains", "starts_with", "ends_with", "in", "not_in", "has", "not_has".`,
										Optional:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive(
												"equals",
												"not_equals",
												"greater_than",
												"less_than",
												"greater_than_or_equals",
												"less_than_or_equals",
												"contains",
												"starts_with",
												"ends_with",
												"in",
												"not_in",
												"has",
												"not_has",
											),
										},
									},
									"value": schema.StringAttribute{
										Description: "Value to compare against the context attribute. Must be an array for `in` and `not_in`; numeric and ISO-8601 datetime strings are accepted by the ordering operators.",
										Optional:    true,
										CustomType:  jsontypes.NormalizedType{},
									},
									"clauses": schema.ListNestedAttribute{
										Optional: true,
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"attribute": schema.StringAttribute{
													Optional: true,
												},
												"operator": schema.StringAttribute{
													Description: `Available values: "equals", "not_equals", "greater_than", "less_than", "greater_than_or_equals", "less_than_or_equals", "contains", "starts_with", "ends_with", "in", "not_in", "has", "not_has".`,
													Optional:    true,
													Validators: []validator.String{
														stringvalidator.OneOfCaseInsensitive(
															"equals",
															"not_equals",
															"greater_than",
															"less_than",
															"greater_than_or_equals",
															"less_than_or_equals",
															"contains",
															"starts_with",
															"ends_with",
															"in",
															"not_in",
															"has",
															"not_has",
														),
													},
												},
												"value": schema.StringAttribute{
													Description: "Value to compare against the context attribute. Must be an array for `in` and `not_in`; numeric and ISO-8601 datetime strings are accepted by the ordering operators.",
													Optional:    true,
													CustomType:  jsontypes.NormalizedType{},
												},
												"clauses": schema.ListNestedAttribute{
													Optional: true,
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"attribute": schema.StringAttribute{
																Optional: true,
															},
															"operator": schema.StringAttribute{
																Description: `Available values: "equals", "not_equals", "greater_than", "less_than", "greater_than_or_equals", "less_than_or_equals", "contains", "starts_with", "ends_with", "in", "not_in", "has", "not_has".`,
																Optional:    true,
																Validators: []validator.String{
																	stringvalidator.OneOfCaseInsensitive(
																		"equals",
																		"not_equals",
																		"greater_than",
																		"less_than",
																		"greater_than_or_equals",
																		"less_than_or_equals",
																		"contains",
																		"starts_with",
																		"ends_with",
																		"in",
																		"not_in",
																		"has",
																		"not_has",
																	),
																},
															},
															"value": schema.StringAttribute{
																Description: "Value to compare against the context attribute. Must be an array for `in` and `not_in`; numeric and ISO-8601 datetime strings are accepted by the ordering operators.",
																Optional:    true,
																CustomType:  jsontypes.NormalizedType{},
															},
															"clauses": schema.ListNestedAttribute{
																Optional: true,
																NestedObject: schema.NestedAttributeObject{
																	Attributes: map[string]schema.Attribute{
																		"attribute": schema.StringAttribute{
																			Optional: true,
																		},
																		"operator": schema.StringAttribute{
																			Description: `Available values: "equals", "not_equals", "greater_than", "less_than", "greater_than_or_equals", "less_than_or_equals", "contains", "starts_with", "ends_with", "in", "not_in", "has", "not_has".`,
																			Optional:    true,
																			Validators: []validator.String{
																				stringvalidator.OneOfCaseInsensitive(
																					"equals",
																					"not_equals",
																					"greater_than",
																					"less_than",
																					"greater_than_or_equals",
																					"less_than_or_equals",
																					"contains",
																					"starts_with",
																					"ends_with",
																					"in",
																					"not_in",
																					"has",
																					"not_has",
																				),
																			},
																		},
																		"value": schema.StringAttribute{
																			Description: "Value to compare against the context attribute. Must be an array for `in` and `not_in`; numeric and ISO-8601 datetime strings are accepted by the ordering operators.",
																			Optional:    true,
																			CustomType:  jsontypes.NormalizedType{},
																		},
																		"clauses": schema.ListNestedAttribute{
																			Optional: true,
																			NestedObject: schema.NestedAttributeObject{
																				Attributes: map[string]schema.Attribute{
																					"attribute": schema.StringAttribute{
																						Optional: true,
																					},
																					"operator": schema.StringAttribute{
																						Description: `Available values: "equals", "not_equals", "greater_than", "less_than", "greater_than_or_equals", "less_than_or_equals", "contains", "starts_with", "ends_with", "in", "not_in", "has", "not_has".`,
																						Optional:    true,
																						Validators: []validator.String{
																							stringvalidator.OneOfCaseInsensitive(
																								"equals",
																								"not_equals",
																								"greater_than",
																								"less_than",
																								"greater_than_or_equals",
																								"less_than_or_equals",
																								"contains",
																								"starts_with",
																								"ends_with",
																								"in",
																								"not_in",
																								"has",
																								"not_has",
																							),
																						},
																					},
																					"value": schema.StringAttribute{
																						Description: "Value to compare against the context attribute. Must be an array for `in` and `not_in`; numeric and ISO-8601 datetime strings are accepted by the ordering operators.",
																						Optional:    true,
																						CustomType:  jsontypes.NormalizedType{},
																					},
																					"clauses": schema.ListNestedAttribute{
																						Optional: true,
																						NestedObject: schema.NestedAttributeObject{
																							Attributes: map[string]schema.Attribute{
																								"attribute": schema.StringAttribute{
																									Required: true,
																								},
																								"operator": schema.StringAttribute{
																									Description: `Available values: "equals", "not_equals", "greater_than", "less_than", "greater_than_or_equals", "less_than_or_equals", "contains", "starts_with", "ends_with", "in", "not_in", "has", "not_has".`,
																									Required:    true,
																									Validators: []validator.String{
																										stringvalidator.OneOfCaseInsensitive(
																											"equals",
																											"not_equals",
																											"greater_than",
																											"less_than",
																											"greater_than_or_equals",
																											"less_than_or_equals",
																											"contains",
																											"starts_with",
																											"ends_with",
																											"in",
																											"not_in",
																											"has",
																											"not_has",
																										),
																									},
																								},
																								"value": schema.StringAttribute{
																									Description: "Value to compare against the context attribute. Must be an array for `in` and `not_in`; numeric and ISO-8601 datetime strings are accepted by the ordering operators.",
																									Required:    true,
																									CustomType:  jsontypes.NormalizedType{},
																								},
																							},
																						},
																					},
																					"logical_operator": schema.StringAttribute{
																						Description: `Available values: "AND", "OR".`,
																						Optional:    true,
																						Validators: []validator.String{
																							stringvalidator.OneOfCaseInsensitive("AND", "OR"),
																						},
																					},
																				},
																			},
																		},
																		"logical_operator": schema.StringAttribute{
																			Description: `Available values: "AND", "OR".`,
																			Optional:    true,
																			Validators: []validator.String{
																				stringvalidator.OneOfCaseInsensitive("AND", "OR"),
																			},
																		},
																	},
																},
															},
															"logical_operator": schema.StringAttribute{
																Description: `Available values: "AND", "OR".`,
																Optional:    true,
																Validators: []validator.String{
																	stringvalidator.OneOfCaseInsensitive("AND", "OR"),
																},
															},
														},
													},
												},
												"logical_operator": schema.StringAttribute{
													Description: `Available values: "AND", "OR".`,
													Optional:    true,
													Validators: []validator.String{
														stringvalidator.OneOfCaseInsensitive("AND", "OR"),
													},
												},
											},
										},
									},
									"logical_operator": schema.StringAttribute{
										Description: `Available values: "AND", "OR".`,
										Optional:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive("AND", "OR"),
										},
									},
								},
							},
						},
						"priority": schema.Int64Attribute{
							Description: "Evaluation order; lower numbers are evaluated first. Must be unique across the flag's rules.",
							Required:    true,
							Validators: []validator.Int64{
								int64validator.AtLeast(1),
							},
						},
						"serve_variation": schema.StringAttribute{
							Description: "Variation served when this rule matches. Must be a key in `variations`.",
							Required:    true,
						},
						"rollout": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"percentage": schema.Float64Attribute{
									Description: "Percentage of matching traffic (0–100, up to 2 decimal places) served this variation. For multi-way splits, use cumulative upper bounds across rules (e.g. 30, 70, 100).",
									Required:    true,
									Validators: []validator.Float64{
										float64validator.Between(0, 100),
									},
								},
								"attribute": schema.StringAttribute{
									Description: "Context attribute used for sticky bucketing. Defaults to `targetingKey`. If absent at evaluation time, bucketing is random per request.",
									Optional:    true,
								},
							},
						},
					},
				},
			},
			"variations": schema.DynamicAttribute{
				Description:   "Map of variation name to value. All values share the same type (boolean, string, number, or JSON object/array), and each serialized value stays within 10KB.",
				Required:      true,
				CustomType:    customfield.NormalizedDynamicType{},
				PlanModifiers: []planmodifier.Dynamic{customfield.NormalizeDynamicPlanModifier()},
			},
			"description": schema.StringAttribute{
				Description: "Optional operator-facing description. It does not affect flag evaluation.",
				Optional:    true,
			},
			"metadata": schema.DynamicAttribute{
				Description:   "Key-value metadata associated with the flag. `null` or an empty object clears existing metadata; omission semantics depend on the endpoint (PUT clears it, PATCH preserves it).",
				Optional:      true,
				CustomType:    customfield.NormalizedDynamicType{},
				PlanModifiers: []planmodifier.Dynamic{customfield.NormalizeDynamicPlanModifier()},
			},
			"type": schema.StringAttribute{
				Description:        "Deprecated compatibility field. Omit it; the API ignores this value and infers the type from the flag's variations.\nAvailable values: \"boolean\", \"string\", \"number\", \"json\".",
				Computed:           true,
				Optional:           true,
				DeprecationMessage: "This attribute is deprecated.",
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"boolean",
						"string",
						"number",
						"json",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Computed: true,
			},
			"updated_by": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (r *FlagshipFlagResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *FlagshipFlagResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
