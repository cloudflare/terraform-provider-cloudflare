// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_gateway_certificate

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*ZeroTrustGatewayCertificateDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zero Trust Read",
				"Zero Trust Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identify the certificate with a UUID.",
				Computed:    true,
			},
			"certificate_id": schema.StringAttribute{
				Description: "Identify the certificate with a UUID.",
				Optional:    true,
			},
			"account_id": schema.StringAttribute{
				Description: "Specify the Cloudflare account identifier.",
				Optional:    true,
			},
			"binding_status": schema.StringAttribute{
				Description: "Indicate the read-only deployment status of the certificate on Cloudflare's edge. Gateway TLS interception can use certificates in the 'available' (previously called 'active') state.\nAvailable values: \"pending_deployment\", \"available\", \"pending_deletion\", \"inactive\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"pending_deployment",
						"available",
						"pending_deletion",
						"inactive",
					),
				},
			},
			"certificate": schema.StringAttribute{
				Description: "Provide the CA certificate (read-only).",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"expires_on": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"fingerprint": schema.StringAttribute{
				Description: "Provide the SHA256 fingerprint of the certificate (read-only).",
				Computed:    true,
			},
			"in_use": schema.BoolAttribute{
				Description: "Indicate whether Gateway TLS interception uses this certificate (read-only). You cannot set this value directly. To configure interception, use the Gateway configuration setting named `certificate` (read-only).",
				Computed:    true,
			},
			"issuer_org": schema.StringAttribute{
				Description: "Indicate the organization that issued the certificate (read-only).",
				Computed:    true,
			},
			"issuer_raw": schema.StringAttribute{
				Description: "Provide the entire issuer field of the certificate (read-only).",
				Computed:    true,
			},
			"key_type": schema.StringAttribute{
				Description: "Indicate the read-only public key algorithm of the certificate authority. Omitted for certificates without recorded key metadata.\nAvailable values: \"rsa\", \"ecdsa\", \"mldsa\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"rsa",
						"ecdsa",
						"mldsa",
					),
				},
			},
			"region": schema.StringAttribute{
				Description: "Indicate the read-only Data Localization Suite region the certificate authority's key material is pinned to. This corresponds to one of the regions selected for the account via the account region setting (`GET`/`PUT /accounts/{account_id}/zerotrust/region`). Omitted for certificates that were created without a region.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "Indicate the read-only certificate type, BYO-PKI (custom) or Gateway-managed.\nAvailable values: \"custom\", \"gateway_managed\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("custom", "gateway_managed"),
				},
			},
			"updated_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"uploaded_on": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"filter": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"key_type": schema.StringAttribute{
						Description: "Return only certificates whose `key_type` matches this value. Certificates without a key type never match.\nAvailable values: \"rsa\", \"ecdsa\", \"mldsa\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"rsa",
								"ecdsa",
								"mldsa",
							),
						},
					},
					"key_type_ne": schema.StringAttribute{
						Description: "Return only certificates whose `key_type` does not match this value. Certificates without a key type are included.\nAvailable values: \"rsa\", \"ecdsa\", \"mldsa\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"rsa",
								"ecdsa",
								"mldsa",
							),
						},
					},
				},
			},
		},
	}
}

func (d *ZeroTrustGatewayCertificateDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *ZeroTrustGatewayCertificateDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("certificate_id"), path.MatchRoot("filter")),
	}
}
