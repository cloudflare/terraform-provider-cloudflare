// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pipeline_sink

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
)

var _ datasource.DataSourceWithConfigValidators = (*PipelineSinkDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Pipelines Read",
				"Pipelines Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Specifies the publid ID of the sink.",
				Computed:    true,
			},
			"sink_id": schema.StringAttribute{
				Description: "Specifies the publid ID of the sink.",
				Optional:    true,
			},
			"account_id": schema.StringAttribute{
				Description: "Specifies the public ID of the account.",
				Optional:    true,
			},
			"created_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"latest": schema.Int64Attribute{
				Description: "Indicates the latest version of this sink.",
				Computed:    true,
			},
			"modified_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"name": schema.StringAttribute{
				Description: "Defines the name of the Sink.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "Specifies the type of sink.\nAvailable values: \"r2\", \"r2_data_catalog\", \"basin_catalog\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"r2",
						"r2_data_catalog",
						"basin_catalog",
					),
				},
			},
			"version": schema.Int64Attribute{
				Description: "Indicates the version of this sink.",
				Computed:    true,
			},
			"config": schema.SingleNestedAttribute{
				Description: "Defines the configuration of the R2 Sink.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[PipelineSinkConfigDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"account_id": schema.StringAttribute{
						Description: "Cloudflare Account ID for the bucket\n\nCloudflare Account ID",
						Computed:    true,
					},
					"bucket": schema.StringAttribute{
						Description: "R2 Bucket to write to\n\nThe R2 Bucket that hosts this catalog",
						Computed:    true,
					},
					"file_naming": schema.SingleNestedAttribute{
						Description: "Controls filename prefix/suffix and strategy.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[PipelineSinkConfigFileNamingDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"prefix": schema.StringAttribute{
								Description: "The prefix to use in file name. i.e prefix-<uuid>.parquet",
								Computed:    true,
							},
							"strategy": schema.StringAttribute{
								Description: "Filename generation strategy.\nAvailable values: \"serial\", \"uuid\", \"uuid_v7\", \"ulid\".",
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive(
										"serial",
										"uuid",
										"uuid_v7",
										"ulid",
									),
								},
							},
							"suffix": schema.StringAttribute{
								Description: "This will overwrite the default file suffix. i.e .parquet, use with caution",
								Computed:    true,
							},
						},
					},
					"jurisdiction": schema.StringAttribute{
						Description: "Jurisdiction this bucket is hosted in",
						Computed:    true,
					},
					"partitioning": schema.SingleNestedAttribute{
						Description: "Data-layout partitioning for sinks.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[PipelineSinkConfigPartitioningDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"time_pattern": schema.StringAttribute{
								Description: "The pattern of the date string",
								Computed:    true,
							},
						},
					},
					"path": schema.StringAttribute{
						Description: "Subpath within the bucket to write to",
						Computed:    true,
					},
					"rolling_policy": schema.SingleNestedAttribute{
						Description: "Rolling policy for file sinks (when & why to close a file and open a new one).",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[PipelineSinkConfigRollingPolicyDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"file_size_bytes": schema.Int64Attribute{
								Description: "Files will be rolled after reaching this number of bytes",
								Computed:    true,
								Validators: []validator.Int64{
									int64validator.AtLeast(0),
								},
							},
							"inactivity_seconds": schema.Int64Attribute{
								Description: "Number of seconds of inactivity to wait before rolling over to a new file",
								Computed:    true,
								Validators: []validator.Int64{
									int64validator.AtLeast(1),
								},
							},
							"interval_seconds": schema.Int64Attribute{
								Description: "Number of seconds to wait before rolling over to a new file",
								Computed:    true,
								Validators: []validator.Int64{
									int64validator.AtLeast(1),
								},
							},
						},
					},
					"table_name": schema.StringAttribute{
						Description: "Table name",
						Computed:    true,
					},
					"namespace": schema.StringAttribute{
						Description: "Table namespace",
						Computed:    true,
					},
				},
			},
			"format": schema.SingleNestedAttribute{
				Description: "Defines the output data format of a sink.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[PipelineSinkFormatDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Description: `Available values: "json", "parquet".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("json", "parquet"),
						},
					},
					"compression": schema.StringAttribute{
						Description: "For `type: json`: Specifies the compression applied to JSON sink output.\nAvailable values: \"uncompressed\", \"gzip\", \"snappy\", \"zstd\", \"lz4\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"uncompressed",
								"gzip",
								"snappy",
								"zstd",
								"lz4",
							),
						},
					},
					"decimal_encoding": schema.StringAttribute{
						Description: `Available values: "number", "string", "bytes".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"number",
								"string",
								"bytes",
							),
						},
					},
					"timestamp_format": schema.StringAttribute{
						Description: `Available values: "rfc3339", "unix_millis".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("rfc3339", "unix_millis"),
						},
					},
					"unstructured": schema.BoolAttribute{
						Computed: true,
					},
					"row_group_bytes": schema.Int64Attribute{
						Computed: true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
				},
			},
			"schema": schema.SingleNestedAttribute{
				Description: "Defines the schema of the events in the data stream.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[PipelineSinkSchemaDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"fields": schema.ListNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectListType[PipelineSinkSchemaFieldsDataSourceModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: `Available values: "int32", "int64", "float32", "float64", "bool", "string", "binary", "timestamp", "json".`,
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"int32",
											"int64",
											"float32",
											"float64",
											"bool",
											"string",
											"binary",
											"timestamp",
											"json",
										),
									},
								},
								"metadata_key": schema.StringAttribute{
									Computed: true,
								},
								"name": schema.StringAttribute{
									Computed: true,
								},
								"required": schema.BoolAttribute{
									Computed: true,
								},
								"sql_name": schema.StringAttribute{
									Computed: true,
								},
								"unit": schema.StringAttribute{
									Description: `Available values: "second", "millisecond", "microsecond", "nanosecond".`,
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"second",
											"millisecond",
											"microsecond",
											"nanosecond",
										),
									},
								},
							},
						},
					},
					"inferred": schema.BoolAttribute{
						Computed: true,
					},
				},
			},
			"used_by": schema.ListNestedAttribute{
				Description: "Lists the pipelines that use this sink. Omitted when no pipeline uses it.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[PipelineSinkUsedByDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Indicates the unique identifier of the pipeline.",
							Computed:    true,
						},
						"href": schema.StringAttribute{
							Description: "Indicates the API URL of the pipeline.",
							Computed:    true,
						},
						"type": schema.StringAttribute{
							Description: "Indicates the type of resource using this sink.\nAvailable values: \"pipeline\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("pipeline"),
							},
						},
					},
				},
			},
			"filter": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"direction": schema.StringAttribute{
						Description: "Sort direction.\nAvailable values: \"asc\", \"desc\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("asc", "desc"),
						},
					},
					"name": schema.StringAttribute{
						Description: "Filters sinks by name (case-insensitive substring).",
						Optional:    true,
					},
					"order_by": schema.StringAttribute{
						Description: "Sorts sinks by this field. Defaults to `created_at`.\nAvailable values: \"name\", \"created_at\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("name", "created_at"),
						},
					},
					"pipeline_id": schema.StringAttribute{
						Optional: true,
					},
				},
			},
		},
	}
}

func (d *PipelineSinkDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *PipelineSinkDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("sink_id"), path.MatchRoot("filter")),
	}
}
