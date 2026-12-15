// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_bucket_sippy

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*R2BucketSippyResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Auto Rag Write Run Engine",
				"Workers R2 Storage Write",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description:   "Cloudflare account ID that owns the R2 resource.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"bucket_name": schema.StringAttribute{
				Description:   "Name of the bucket.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"destination": schema.SingleNestedAttribute{
				Description: "R2 bucket to copy objects to.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"access_key_id": schema.StringAttribute{
						Description: "ID of a Cloudflare API token.\nThis is the value labelled \"Access Key ID\" when creating an API.\ntoken from the [R2 dashboard](https://dash.cloudflare.com/?to=/:account/r2/api-tokens).\n\nSippy will use this token when writing objects to R2, so it is\nbest to scope this token to the bucket you're enabling Sippy for.",
						Optional:    true,
					},
					"cloud_provider": schema.StringAttribute{
						Description: `Available values: "r2".`,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("r2"),
						},
					},
					"secret_access_key": schema.StringAttribute{
						Description: "Value of a Cloudflare API token.\nThis is the value labelled \"Secret Access Key\" when creating an API.\ntoken from the [R2 dashboard](https://dash.cloudflare.com/?to=/:account/r2/api-tokens).\n\nSippy will use this token when writing objects to R2, so it is\nbest to scope this token to the bucket you're enabling Sippy for.",
						Optional:    true,
						Sensitive:   true,
					},
				},
			},
			"source": schema.SingleNestedAttribute{
				Description: "AWS S3 bucket to copy objects from.\n\nGCS bucket to copy objects from.\n\nGeneral S3-compatible provider to copy objects from.\n\nAzure Blob Storage container to copy objects from.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"access_key_id": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: aws` or `r2_bucket_sippy_provider: s3`: Access Key ID of an IAM credential (ideally scoped to a single S3 bucket).",
						Optional:    true,
					},
					"bucket": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: aws`: Name of the AWS S3 bucket. 3-255 characters of letters, digits, `.`, `_` and `-`, starting and ending with a letter or digit, with no adjacent periods.\n\nFor `r2_bucket_sippy_provider: gcs`: Name of the GCS bucket. Lowercase letters, digits, `.`, `_` and `-`, starting and ending with a letter or digit, with no adjacent periods; at least 3 and at most 63 characters, or 222 characters for dot-separated names with labels of at most 63 characters.",
						Optional:    true,
					},
					"cloud_provider": schema.StringAttribute{
						Description: `Available values: "aws", "gcs", "s3", "azure".`,
						Optional:    true,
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
						Description: "For `r2_bucket_sippy_provider: aws`: AWS region containing the source S3 bucket, in AWS region format (for example `us-east-1`).",
						Optional:    true,
					},
					"secret_access_key": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: aws` or `r2_bucket_sippy_provider: s3`: Secret Access Key of an IAM credential (ideally scoped to a single S3 bucket).",
						Optional:    true,
						Sensitive:   true,
					},
					"client_email": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: gcs`: Client email of an IAM credential (ideally scoped to a single GCS bucket).",
						Optional:    true,
					},
					"private_key": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: gcs`: Private Key of an IAM credential (ideally scoped to a single GCS bucket).",
						Optional:    true,
						Sensitive:   true,
					},
					"bucket_url": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: s3`: URL to the S3-compatible API of the bucket.\nMust be an `https://` URL. It must not contain credentials, a\nquery string or a fragment, and its hostname must not be an R2\nor Cloudflare-internal host, `localhost`, a\n`.local`/`.localdomain`/`.internal`/`.arpa` name, a\nsingle-label name, or a\nprivate, loopback, link-local or reserved IP address literal.\nA URL containing `cloudflarestorage.com` anywhere is also\nrejected. Hostnames are not resolved during validation.\nRedirects from the source are only followed to URLs that meet\nthe same rules.",
						Optional:    true,
					},
					"account_key": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: azure`: Access key for the Azure Storage account. Mutually exclusive with sasToken.",
						Optional:    true,
						Sensitive:   true,
					},
					"account_name": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: azure`: Name of the Azure Storage account. 3-24 lowercase letters and digits.",
						Optional:    true,
					},
					"container": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: azure`: Name of the Azure Blob Storage container. 3-63 lowercase letters, digits and single hyphens, starting and ending with a letter or digit, or one of `$root`, `$web`, `$logs`.",
						Optional:    true,
					},
					"sas_token": schema.StringAttribute{
						Description: "For `r2_bucket_sippy_provider: azure`: Shared Access Signature token for the Azure Storage account. Mutually exclusive with accountKey.",
						Optional:    true,
						Sensitive:   true,
					},
				},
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
				Default: stringdefault.StaticString("default"),
			},
			"enabled": schema.BoolAttribute{
				Description: "State of Sippy for this bucket.",
				Computed:    true,
			},
		},
	}
}

func (r *R2BucketSippyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *R2BucketSippyResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
