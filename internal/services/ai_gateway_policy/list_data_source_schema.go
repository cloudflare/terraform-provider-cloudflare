// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway_policy

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*AIGatewayPoliciesDataSource)(nil)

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
				Description: "The account ID.",
				Required:    true,
			},
			"gateway_id": schema.StringAttribute{
				Description: "The gateway ID.",
				Required:    true,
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
				CustomType:  customfield.NewNestedObjectListType[AIGatewayPoliciesResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The policy ID.",
							Computed:    true,
						},
						"action": schema.SingleNestedAttribute{
							Description: "What the policy does to matching requests.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[AIGatewayPoliciesActionDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: "For `type: no-limit`: Allow matching requests with no limit.\n\nFor `type: block`: Block matching requests.\n\nFor `type: limit`: Limit spend over a time window or a calendar period.\nAvailable values: \"no-limit\", \"block\", \"limit\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"no-limit",
											"block",
											"limit",
										),
									},
								},
								"except": schema.BoolAttribute{
									Description: "For `type: block`: When true, block requests that do not match `resource` instead.",
									Computed:    true,
								},
								"amount": schema.Float64Attribute{
									Description: "For `type: limit`: The spend limit in USD.",
									Computed:    true,
									Validators: []validator.Float64{
										float64validator.AtLeast(0),
									},
								},
								"technique": schema.StringAttribute{
									Description: "For `type: limit`: How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets every `window` seconds, and `named-interval` resets at the start of each `period`.\nAvailable values: \"fixed\", \"sliding\", \"named-interval\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"fixed",
											"sliding",
											"named-interval",
										),
									},
								},
								"alerts": schema.ListNestedAttribute{
									Description: "For `type: limit`: Up to 5 alerts. Only for `named-interval`.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[AIGatewayPoliciesActionAlertsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"percentage": schema.Int64Attribute{
												Description: "The share of the limit, in whole percent, at which to alert.",
												Computed:    true,
												Validators: []validator.Int64{
													int64validator.Between(1, 100),
												},
											},
										},
									},
								},
								"period": schema.StringAttribute{
									Description: "For `type: limit`: A UTC calendar period. Required for `named-interval`, and only for it.\nAvailable values: \"monthly\", \"weekly\", \"daily\", \"hourly\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"monthly",
											"weekly",
											"daily",
											"hourly",
										),
									},
								},
								"window": schema.Int64Attribute{
									Description: "For `type: limit`: The window length in seconds. Required for `fixed` and `sliding`, and only for them.",
									Computed:    true,
									Validators: []validator.Int64{
										int64validator.AtLeast(0),
									},
								},
							},
						},
						"actor": schema.StringAttribute{
							Description: "Who the policy applies to: a template whose `{…}` parts are CEL, such as `{cf.user.email}`. Each value gets its own spend limit.",
							Computed:    true,
						},
						"condition": schema.StringAttribute{
							Description: "A CEL expression over `cf` and `metadata`; the policy applies when it is true.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "When the policy was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"enabled": schema.BoolAttribute{
							Description: "Whether the policy applies to requests.",
							Computed:    true,
						},
						"modified_at": schema.StringAttribute{
							Description: "When the policy was last changed.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"name": schema.StringAttribute{
							Description: "A label for the policy.",
							Computed:    true,
						},
						"resource": schema.SingleNestedAttribute{
							Description: "The requests the policy applies to. Omit both fields to match every request.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[AIGatewayPoliciesResourceDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"models": schema.ListAttribute{
									Description: "The models to match. Omit to match every model.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"providers": schema.ListAttribute{
									Description: "The providers to match. Omit to match every provider. With `models`, list exactly one.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *AIGatewayPoliciesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *AIGatewayPoliciesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
