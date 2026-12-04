// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pages_domain

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*PagesDomainDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Pages Metadata Read",
				"Pages Read",
				"Pages Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Fully qualified domain name for the Pages project, such as `example.com`.",
				Computed:    true,
			},
			"domain_name": schema.StringAttribute{
				Description: "Fully qualified domain name for the Pages project, such as `example.com`.",
				Required:    true,
			},
			"account_id": schema.StringAttribute{
				Description: "Identifier.",
				Required:    true,
			},
			"project_name": schema.StringAttribute{
				Description: "Name of the Pages project. Must begin with a lowercase letter or digit and contain only lowercase letters, digits, and hyphens.",
				Required:    true,
			},
			"certificate_authority": schema.StringAttribute{
				Description: `Available values: "google", "lets_encrypt".`,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("google", "lets_encrypt"),
				},
			},
			"created_on": schema.StringAttribute{
				Computed: true,
			},
			"domain_id": schema.StringAttribute{
				Computed: true,
			},
			"name": schema.StringAttribute{
				Description: "Fully qualified domain name for the Pages project, such as `example.com`.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: `Available values: "initializing", "pending", "active", "deactivated", "blocked", "error".`,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"initializing",
						"pending",
						"active",
						"deactivated",
						"blocked",
						"error",
					),
				},
			},
			"zone_tag": schema.StringAttribute{
				Computed: true,
			},
			"validation_data": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[PagesDomainValidationDataDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"method": schema.StringAttribute{
						Description: `Available values: "http", "txt".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("http", "txt"),
						},
					},
					"status": schema.StringAttribute{
						Description: `Available values: "initializing", "pending", "active", "deactivated", "error".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"initializing",
								"pending",
								"active",
								"deactivated",
								"error",
							),
						},
					},
					"error_message": schema.StringAttribute{
						Computed: true,
					},
					"txt_name": schema.StringAttribute{
						Computed: true,
					},
					"txt_value": schema.StringAttribute{
						Computed: true,
					},
				},
			},
			"verification_data": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[PagesDomainVerificationDataDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"status": schema.StringAttribute{
						Description: `Available values: "pending", "active", "deactivated", "blocked", "error".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"pending",
								"active",
								"deactivated",
								"blocked",
								"error",
							),
						},
					},
					"error_message": schema.StringAttribute{
						Computed: true,
					},
				},
			},
		},
	}
}

func (d *PagesDomainDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *PagesDomainDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
