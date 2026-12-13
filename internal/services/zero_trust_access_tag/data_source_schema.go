// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_tag

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

var _ datasource.DataSourceWithConfigValidators = (*ZeroTrustAccessTagDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Access: Apps and Policies Read",
				"Access: Apps and Policies Write",
				"Access: Tags Read",
				"Access: Tags Write",
				"Zero Trust Read",
				"Zero Trust Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The name of the tag",
				Computed:    true,
			},
			"tag_name": schema.StringAttribute{
				Description: "The name of the tag",
				Required:    true,
			},
			"account_id": schema.StringAttribute{
				Description: "Identifier.",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the tag",
				Computed:    true,
			},
		},
	}
}

func (d *ZeroTrustAccessTagDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *ZeroTrustAccessTagDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
