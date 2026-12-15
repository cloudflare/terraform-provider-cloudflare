// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_bucket_sippy

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*R2BucketSippyDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Cloudflare account ID that owns the R2 resource.",
				Required:    true,
			},
			"bucket_name": schema.StringAttribute{
				Description: "Name of the bucket.",
				Required:    true,
			},
			"jurisdiction": schema.StringAttribute{
				Description: `Available values: "default", "eu", "us", "fedramp", "fedramp-high".`,
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"default",
						"eu",
						"us",
						"fedramp",
						"fedramp-high",
					),
				},
			},
			"enabled": schema.BoolAttribute{
				Description: "State of Sippy for this bucket.",
				Computed:    true,
			},
			"destination": schema.SingleNestedAttribute{
				Description: "Details about the configured destination bucket.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[R2BucketSippyDestinationDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"access_key_id": schema.StringAttribute{
						Description: "ID of the Cloudflare API token used when writing objects to this\nbucket.",
						Computed:    true,
					},
					"account": schema.StringAttribute{
						Computed: true,
					},
					"bucket": schema.StringAttribute{
						Description: "Name of the bucket on the provider.",
						Computed:    true,
					},
					"r2_bucket_sippy_provider": schema.StringAttribute{
						Description: `Available values: "r2".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("r2"),
						},
					},
				},
			},
			"source": schema.SingleNestedAttribute{
				Description: "Details about the configured source bucket.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[R2BucketSippySourceDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"bucket": schema.StringAttribute{
						Description: "Name of the bucket on the provider (AWS, GCS only).",
						Computed:    true,
					},
					"bucket_url": schema.StringAttribute{
						Description: "S3-compatible URL (Generic S3-compatible providers only).",
						Computed:    true,
					},
					"container": schema.StringAttribute{
						Description: "Name of the Azure Blob Storage container (Azure only).",
						Computed:    true,
					},
					"r2_bucket_sippy_provider": schema.StringAttribute{
						Description: `Available values: "aws", "gcs", "s3", "azure".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"aws",
								"gcs",
								"s3",
								"azure",
							),
						},
					},
					"region": schema.StringAttribute{
						Description: "Region where the bucket resides (AWS only).",
						Computed:    true,
					},
				},
			},
		},
	}
}

func (d *R2BucketSippyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *R2BucketSippyDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
