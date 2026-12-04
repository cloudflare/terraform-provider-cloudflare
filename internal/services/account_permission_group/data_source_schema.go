// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package account_permission_group

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

var _ datasource.DataSourceWithConfigValidators = (*AccountPermissionGroupDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"AI Search Index Engine",
				"Account Abuse Protection PII Read",
				"Account Firewall Access Rules Read",
				"Account Firewall Access Rules Write",
				"Account Security Center Insights Read",
				"Account Security Center Insights Write",
				"Account Security Insights Partner Integrations Read",
				"Account Security Insights Partner Integrations Write",
				"Account Settings Read",
				"Account Settings Write",
				"Auto Rag Write Run Engine",
				"Billing Read",
				"Billing Write",
				"DDoS Botnet Feed Read",
				"DDoS Botnet Feed Write",
				"DDoS Protection Read",
				"DDoS Protection Write",
				"DNS Firewall Read",
				"DNS Firewall Write",
				"DNS View Read",
				"DNS View Write",
				"Load Balancers Account Read",
				"Load Balancers Account Write",
				"Load Balancing: Monitors and Pools Read",
				"Load Balancing: Monitors and Pools Write",
				"Observability Read",
				"Observability Write",
				"SCIM Provisioning",
				"Trust and Safety Read",
				"Trust and Safety Write",
				"Workers Admin",
				"Workers Content Read-Only",
				"Workers Editor",
				"Workers KV Storage Read",
				"Workers KV Storage Write",
				"Workers Metadata Read-Only",
				"Workers R2 Storage Metadata Read",
				"Workers R2 Storage Read",
				"Workers R2 Storage Write",
				"Workers Scripts Read",
				"Workers Scripts Write",
				"Workers Tail Read",
				"Zero Trust: PII Read",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Account identifier tag.",
				Required:    true,
			},
			"permission_group_id": schema.StringAttribute{
				Description: "Permission Group identifier tag.",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description: "Identifier of the permission group.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Name of the permission group.",
				Computed:    true,
			},
			"meta": schema.SingleNestedAttribute{
				Description: "Attributes associated to the permission group.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[AccountPermissionGroupMetaDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"category": schema.StringAttribute{
						Description: "A category used to group permission groups.",
						Computed:    true,
					},
					"deprecated": schema.StringAttribute{
						Description: "Indicates whether the permission group is deprecated.",
						Computed:    true,
					},
					"description": schema.StringAttribute{
						Description: "Additional information about the permission group.",
						Computed:    true,
					},
					"editable": schema.StringAttribute{
						Description: "Indicates whether the permission group can be edited.",
						Computed:    true,
					},
					"eol_at": schema.StringAttribute{
						Description: "The planned end-of-life date and time, when provided.",
						Computed:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"label": schema.StringAttribute{
						Description: "A label identifying the permission group.",
						Computed:    true,
					},
					"scopes": schema.StringAttribute{
						Description: "The scope associated with the permission group.",
						Computed:    true,
					},
					"visibility": schema.StringAttribute{
						Description: "Indicates the permission group's availability or visibility.",
						Computed:    true,
					},
				},
			},
		},
	}
}

func (d *AccountPermissionGroupDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *AccountPermissionGroupDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
