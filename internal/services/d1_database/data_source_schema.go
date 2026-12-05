// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package d1_database

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*D1DatabaseDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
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
			"id": schema.StringAttribute{
				Description: "D1 database identifier (UUID).",
				Computed:    true,
			},
			"database_id": schema.StringAttribute{
				Description: "D1 database identifier (UUID).",
				Optional:    true,
			},
			"account_id": schema.StringAttribute{
				Description: "Account identifier tag.",
				Optional:    true,
			},
			"fields": schema.ListAttribute{
				Description: "Comma-separated list of fields to include in the response. When omitted,\nall fields are returned.",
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
							"running_in_region",
							"read_replication",
						),
					),
				},
				ElementType: types.StringType,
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
			"uuid": schema.StringAttribute{
				Description: "D1 database identifier (UUID).",
				Computed:    true,
			},
			"version": schema.StringAttribute{
				Computed: true,
			},
			"read_replication": schema.SingleNestedAttribute{
				Description: "Configuration for D1 read replication.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[D1DatabaseReadReplicationDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"mode": schema.StringAttribute{
						Description: "The read replication mode for the database. Mode 'auto' denotes that D1 creates replicas and automatically places them around the world. Mode 'disabled' denotes that no database replicas are used.\nAvailable values: \"auto\", \"disabled\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("auto", "disabled"),
						},
					},
				},
			},
			"filter": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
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
					"name": schema.StringAttribute{
						Description: "a database name to search for.",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (d *D1DatabaseDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *D1DatabaseDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("database_id"), path.MatchRoot("filter")),
	}
}
