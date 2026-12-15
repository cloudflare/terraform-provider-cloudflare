// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package account_subscription

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*AccountSubscriptionDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Billing Read",
				"Billing Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.",
				Computed:    true,
			},
			"zone_id": schema.StringAttribute{
				Description: "The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.",
				Optional:    true,
			},
			"account_id": schema.StringAttribute{
				Description: "The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.",
				Optional:    true,
			},
			"page": schema.Int64Attribute{
				Description: "Page number of paginated results.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"per_page": schema.Int64Attribute{
				Description: "Number of items per page.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(1, 50),
				},
			},
			"subscriptions": schema.ListNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectListType[AccountSubscriptionSubscriptionsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Subscription identifier tag.",
							Computed:    true,
						},
						"currency": schema.StringAttribute{
							Description: "The monetary unit in which pricing information is displayed.",
							Computed:    true,
						},
						"current_period_end": schema.StringAttribute{
							Description: "The end of the current period and also when the next billing is due.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"current_period_start": schema.StringAttribute{
							Description: "When the current billing period started. May match initial_period_start if this is the first period.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"frequency": schema.StringAttribute{
							Description: "How often the subscription is renewed automatically.\nAvailable values: \"weekly\", \"monthly\", \"quarterly\", \"yearly\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"weekly",
									"monthly",
									"quarterly",
									"yearly",
								),
							},
						},
						"price": schema.Float64Attribute{
							Description: "The price of the subscription that will be billed, in US dollars.",
							Computed:    true,
						},
						"rate_plan": schema.SingleNestedAttribute{
							Description: "The rate plan applied to the subscription.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[AccountSubscriptionSubscriptionsRatePlanDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "The ID of the rate plan.\nAvailable values: \"free\", \"lite\", \"pro\", \"pro_plus\", \"business\", \"enterprise\", \"partners_free\", \"partners_pro\", \"partners_business\", \"partners_ent\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"free", "lite", "pro", "pro_plus", "business", "enterprise",
											"partners_free", "partners_pro", "partners_business", "partners_ent",
										),
									},
								},
								"currency": schema.StringAttribute{
									Description: "The currency applied to the rate plan subscription.",
									Computed:    true,
								},
								"externally_managed": schema.BoolAttribute{
									Description: "Whether this rate plan is managed externally from Cloudflare.",
									Computed:    true,
								},
								"is_contract": schema.BoolAttribute{
									Description: "Whether a rate plan is enterprise-based (or newly adopted term contract).",
									Computed:    true,
								},
								"public_name": schema.StringAttribute{
									Description: "The full name of the rate plan.",
									Computed:    true,
								},
								"scope": schema.StringAttribute{
									Description: "The scope that this rate plan applies to.",
									Computed:    true,
								},
								"sets": schema.ListAttribute{
									Description: "The list of sets this rate plan applies to. Returns array of strings.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
							},
						},
						"state": schema.StringAttribute{
							Description: "The state that the subscription is in.\nAvailable values: \"Trial\", \"Provisioned\", \"Paid\", \"AwaitingPayment\", \"Cancelled\", \"Failed\", \"Expired\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"Trial",
									"Provisioned",
									"Paid",
									"AwaitingPayment",
									"Cancelled",
									"Failed",
									"Expired",
								),
							},
						},
					},
				},
			},
		},
	}
}

func (d *AccountSubscriptionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *AccountSubscriptionDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.Conflicting(path.MatchRoot("account_id"), path.MatchRoot("zone_id")),
	}
}
