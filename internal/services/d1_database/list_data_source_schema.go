// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package d1_database

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*D1DatabasesDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"AI Search Index Engine",
				"D1 Metadata Read",
				"D1 Read",
				"D1 Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Account identifier tag.",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "a database name to search for.",
				Optional:    true,
			},
			"fields": schema.ListAttribute{
				Description: "Comma-separated list of fields to include for each database. When omitted, every field except `recommendation_count` is returned.",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"uuid",
							"name",
							"created_at",
							"version",
							"jurisdiction",
							"num_tables",
							"file_size",
							"recommendation_count",
						),
					),
				},
				ElementType: types.StringType,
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
				CustomType:  customfield.NewNestedObjectListType[D1DatabasesResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "D1 database identifier (UUID).",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "Specifies the timestamp the resource was created as an ISO8601 string.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"file_size": schema.Float64Attribute{
							Description: "The D1 database's size, in bytes.",
							Computed:    true,
						},
						"jurisdiction": schema.StringAttribute{
							Description: "Specify the location to restrict the D1 database to run and store data. If this option is present, the location hint is ignored.\nAvailable values: \"eu\", \"fedramp\", \"us\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"eu",
									"fedramp",
									"us",
								),
							},
						},
						"name": schema.StringAttribute{
							Description: "D1 database name.",
							Computed:    true,
						},
						"num_tables": schema.Float64Attribute{
							Description:        "The number of tables in the D1 database. This count is no longer accurate and should not be relied upon.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"recommendation_count": schema.Int64Attribute{
							Description: "Number of current index recommendations for the database. To list them, use\n`GET /accounts/{account_id}/d1/insights/recommendations?database_id={database_id}`.\n\nOnly returned when requested with `fields`. Left out of every database when D1 Insights\nis turned off for the account, or when the count is unavailable, so a missing value\nmeans unknown, not `0`.",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							},
						},
						"uuid": schema.StringAttribute{
							Description: "D1 database identifier (UUID).",
							Computed:    true,
						},
						"version": schema.StringAttribute{
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func (d *D1DatabasesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *D1DatabasesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
