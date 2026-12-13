// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_risk_behavior

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*ZeroTrustRiskBehaviorDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zero Trust Read",
				"Zero Trust Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Required: true,
			},
			"behaviors": schema.MapNestedAttribute{
				Description: "Risk behaviors, keyed by behavior ID.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectMapType[ZeroTrustRiskBehaviorBehaviorsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"description": schema.StringAttribute{
							Description: "Explains what the behavior detects.",
							Computed:    true,
						},
						"enabled": schema.BoolAttribute{
							Description: "Whether the behavior counts toward the risk score.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Display name of the behavior.",
							Computed:    true,
						},
						"points": schema.Int64Attribute{
							Description: "Risk score points of a behavior.",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.Between(1, 100),
							},
						},
						"risk_level": schema.StringAttribute{
							Description: "Risk level of a behavior or an event.\nAvailable values: \"info\", \"low\", \"medium\", \"high\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"info",
									"low",
									"medium",
									"high",
								),
							},
						},
					},
				},
			},
		},
	}
}

func (d *ZeroTrustRiskBehaviorDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *ZeroTrustRiskBehaviorDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
