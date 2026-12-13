// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_identity_provider

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*ZeroTrustAccessIdentityProvidersDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Access: Identity Providers Read",
				"Access: Identity Providers Write",
				"Access: Organizations, Identity Providers, and Groups Read",
				"Access: Organizations, Identity Providers, and Groups Write",
				"Individual Access Identity Provider Admin",
				"Individual Access Identity Provider Read",
				"Zero Trust Read",
				"Zero Trust Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.",
				Optional:    true,
			},
			"zone_id": schema.StringAttribute{
				Description: "The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.",
				Optional:    true,
			},
			"scim_enabled": schema.StringAttribute{
				Description: "Indicates to Access to only retrieve identity providers that have the System for Cross-Domain Identity Management (SCIM) enabled.",
				Optional:    true,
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
				CustomType:  customfield.NewNestedObjectListType[ZeroTrustAccessIdentityProvidersResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"config": schema.SingleNestedAttribute{
							Description: "The configuration parameters for the identity provider. To view the required parameters for a specific provider, refer to our [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessIdentityProvidersConfigDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"claims": schema.ListAttribute{
									Description: "Custom claims",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"client_id": schema.StringAttribute{
									Description: "Your OAuth Client ID\n\nThe client ID from the Duo Generic OIDC Relying Party metadata.",
									Computed:    true,
								},
								"client_secret": schema.StringAttribute{
									Description: "Your OAuth Client Secret\n\nThe client secret from the Duo Generic OIDC Relying Party metadata.",
									Computed:    true,
									Sensitive:   true,
								},
								"conditional_access_enabled": schema.BoolAttribute{
									Description: "Should Cloudflare try to load authentication contexts from your account",
									Computed:    true,
								},
								"directory_id": schema.StringAttribute{
									Description: "Your Azure directory uuid",
									Computed:    true,
								},
								"email_claim_name": schema.StringAttribute{
									Description: "The claim name for email in the id_token response.",
									Computed:    true,
								},
								"prompt": schema.StringAttribute{
									Description: "Indicates the type of user interaction that is required. prompt=login forces the user to enter their credentials on that request, negating single-sign on. prompt=none is the opposite. It ensures that the user isn't presented with any interactive prompt. If the request can't be completed silently by using single-sign on, the Microsoft identity platform returns an interaction_required error. prompt=select_account interrupts single sign-on providing account selection experience listing all the accounts either in session or any remembered account or an option to choose to use a different account altogether.\n\nConfigures the prompt behavior for Google authentication.\nAvailable values: \"login\", \"select_account\", \"none\", \"consent\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"login",
											"select_account",
											"none",
											"consent",
										),
									},
								},
								"support_groups": schema.BoolAttribute{
									Description: "Should Cloudflare try to load groups from your account",
									Computed:    true,
								},
								"centrify_account": schema.StringAttribute{
									Description: "Your centrify account url",
									Computed:    true,
								},
								"centrify_app_id": schema.StringAttribute{
									Description: "Your centrify app id",
									Computed:    true,
								},
								"apps_domain": schema.StringAttribute{
									Description: "Your companies TLD",
									Computed:    true,
								},
								"use_login_hint": schema.BoolAttribute{
									Description: "Whether to use a previously authenticated Access email as a Google login hint when exactly one email matches the Workspace domain.",
									Computed:    true,
								},
								"auth_url": schema.StringAttribute{
									Description: "The authorization_endpoint URL of your IdP",
									Computed:    true,
								},
								"certs_url": schema.StringAttribute{
									Description: "The jwks_uri endpoint of your IdP to allow the IdP keys to sign the tokens",
									Computed:    true,
								},
								"pkce_enabled": schema.BoolAttribute{
									Description: "Enable Proof Key for Code Exchange (PKCE)",
									Computed:    true,
								},
								"scopes": schema.ListAttribute{
									Description: "OAuth scopes",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"token_url": schema.StringAttribute{
									Description: "The token_endpoint URL of your IdP. Updates that change its origin (scheme, host, or port) require client_secret in the request. Path-only changes do not require client_secret.",
									Computed:    true,
								},
								"issuer_url": schema.StringAttribute{
									Description: "The issuer URL from the Duo Generic OIDC Relying Party metadata.\n\nIdP Entity ID or Issuer URL",
									Computed:    true,
								},
								"authorization_server_id": schema.StringAttribute{
									Description: "Your okta authorization server id",
									Computed:    true,
								},
								"okta_account": schema.StringAttribute{
									Description: "Your okta account url",
									Computed:    true,
								},
								"onelogin_account": schema.StringAttribute{
									Description: "Your OneLogin account url",
									Computed:    true,
								},
								"ping_env_id": schema.StringAttribute{
									Description: "Your PingOne environment identifier",
									Computed:    true,
								},
								"attributes": schema.ListAttribute{
									Description: "A list of SAML attribute names that will be added to your signed JWT token and can be used in SAML policy rules.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"email_attribute_name": schema.StringAttribute{
									Description: "The attribute name for email in the SAML response.",
									Computed:    true,
								},
								"enable_encryption": schema.BoolAttribute{
									Description: "Enable SAML assertion encryption. When enabled, the Identity Provider will encrypt \nSAML assertions using the certificate from the assigned certificate set.\n\nTo enable encryption:\n1. Create a certificate set via POST to `/identity_providers/{id}/saml_certificate`\n2. Set this field to `true` and include `saml_certificate_set_id` in the PUT request\n3. Configure the public certificate in your external Identity Provider\n\nNote: Requires `saml_certificate_set_id` to be set when `true`.",
									Computed:    true,
								},
								"force_authn": schema.BoolAttribute{
									Description: "Asks the IdP to reauthenticate the user for each SAML authentication request.",
									Computed:    true,
								},
								"header_attributes": schema.ListNestedAttribute{
									Description: "Add a list of attribute names that will be returned in the response header from the Access callback.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[ZeroTrustAccessIdentityProvidersConfigHeaderAttributesDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"attribute_name": schema.StringAttribute{
												Description: "attribute name from the IDP",
												Computed:    true,
											},
											"header_name": schema.StringAttribute{
												Description: "header that will be added on the request to the origin",
												Computed:    true,
											},
										},
									},
								},
								"idp_public_certs": schema.ListAttribute{
									Description: "X509 certificate to verify the signature in the SAML authentication response. Mutually exclusive with `metadata_url`.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"max_sso_url_length": schema.Int64Attribute{
									Description: "The maximum URL length the IdP accepts for the SSO redirect URL.\nWhen the constructed SSO URL would exceed this length, the RelayState\nis stored server-side and a short nonce is passed to the IdP instead.\nSet this if your IdP enforces a URL length limit.",
									Computed:    true,
									Validators: []validator.Int64{
										int64validator.Between(512, 100000),
									},
								},
								"metadata_url": schema.StringAttribute{
									Description: "HTTPS URL of the IdP's SAML metadata document from which Access reads the signing certificates used to verify SAML authentication responses. Mutually exclusive with `idp_public_certs`.",
									Computed:    true,
								},
								"sign_request": schema.BoolAttribute{
									Description: "Sign the SAML authentication request with Access credentials. To verify the signature, use the public key from the Access certs endpoints.",
									Computed:    true,
								},
								"sso_target_url": schema.StringAttribute{
									Description: "URL to send the SAML authentication requests to",
									Computed:    true,
								},
								"redirect_url": schema.StringAttribute{
									Computed: true,
								},
								"restrict_to_account_members": schema.BoolAttribute{
									Description: "When enabled, only users who are members of your Cloudflare account can authenticate through this identity provider. When disabled, any user with a Cloudflare account can authenticate, subject to your Access policies.",
									Computed:    true,
								},
								"login_page_auto_prompt": schema.BoolAttribute{
									Description: "When enabled, the Access login page automatically prompts the user to authenticate with a passkey.",
									Computed:    true,
								},
							},
						},
						"name": schema.StringAttribute{
							Description: "The name of the identity provider, shown to users on the login page.",
							Computed:    true,
						},
						"type": schema.StringAttribute{
							Description: "The type of identity provider. To determine the value for a specific provider, refer to our [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).\nAvailable values: \"onetimepin\", \"azureAD\", \"saml\", \"centrify\", \"facebook\", \"github\", \"google-apps\", \"google\", \"linkedin\", \"oidc\", \"duo\", \"okta\", \"onelogin\", \"pingone\", \"yandex\", \"cloudflare\", \"passkeys\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"onetimepin",
									"azureAD",
									"saml",
									"centrify",
									"facebook",
									"github",
									"google-apps",
									"google",
									"linkedin",
									"oidc",
									"duo",
									"okta",
									"onelogin",
									"pingone",
									"yandex",
									"cloudflare",
									"passkeys",
								),
							},
						},
						"id": schema.StringAttribute{
							Description: "UUID.",
							Computed:    true,
						},
						"read_only": schema.BoolAttribute{
							Description: "Indicates that the identity provider is immutable and cannot be updated or deleted via the API.",
							Computed:    true,
						},
						"saml_certificate_set": schema.SingleNestedAttribute{
							Description: "The SAML encryption certificate set details, including current and previous certificates.\nOnly present for SAML identity providers with a certificate set assigned.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessIdentityProvidersSAMLCertificateSetDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"created_at": schema.StringAttribute{
									Description: "Timestamp when the certificate set was created",
									Computed:    true,
									CustomType:  timetypes.RFC3339Type{},
								},
								"uid": schema.StringAttribute{
									Description: "Unique identifier for the certificate set",
									Computed:    true,
								},
								"updated_at": schema.StringAttribute{
									Description: "Timestamp when the certificate set was last updated (e.g., during rotation)",
									Computed:    true,
									CustomType:  timetypes.RFC3339Type{},
								},
								"current_certificate": schema.SingleNestedAttribute{
									Description: "The currently active certificate used for encrypting SAML assertions",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessIdentityProvidersSAMLCertificateSetCurrentCertificateDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"is_current": schema.BoolAttribute{
											Description: "Indicates whether this is the currently active certificate",
											Computed:    true,
										},
										"not_after": schema.StringAttribute{
											Description: "Certificate expiration date. Certificates are automatically rotated 30 days before expiration.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"public_certificate": schema.StringAttribute{
											Description: "PEM-encoded X.509 certificate containing the public key.\nConfigure this certificate in your external SAML Identity Provider to enable encryption.",
											Computed:    true,
										},
										"uid": schema.StringAttribute{
											Description: "Unique identifier for the certificate",
											Computed:    true,
										},
									},
								},
								"previous_certificate": schema.StringAttribute{
									Description: "The previous certificate, maintained during rotation to ensure continuity. Null if no rotation has occurred. Mirrors the structure of `saml_certificate`.",
									Computed:    true,
									CustomType:  jsontypes.NormalizedType{},
								},
							},
						},
						"saml_certificate_set_id": schema.StringAttribute{
							Description: "The UID of the SAML encryption certificate set assigned to this Identity Provider.\nOnly present for SAML identity providers with encryption configured.\nCreate a certificate set via POST to `/identity_providers/{id}/saml_certificate`.",
							Computed:    true,
						},
						"scim_config": schema.SingleNestedAttribute{
							Description: "The configuration settings for enabling a System for Cross-Domain Identity Management (SCIM) with the identity provider.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessIdentityProvidersSCIMConfigDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"enabled": schema.BoolAttribute{
									Description: "A flag to enable or disable SCIM for the identity provider.",
									Computed:    true,
								},
								"identity_update_behavior": schema.StringAttribute{
									Description: "Indicates how a SCIM event updates a user identity used for policy evaluation. Use \"automatic\" to automatically update a user's identity and augment it with fields from the SCIM user resource. Use \"reauth\" to force re-authentication on group membership updates, user identity update will only occur after successful re-authentication. With \"reauth\" identities will not contain fields from the SCIM user resource. With \"no_action\" identities will not be changed by SCIM updates in any way and users will not be prompted to reauthenticate.\nAvailable values: \"automatic\", \"reauth\", \"no_action\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"automatic",
											"reauth",
											"no_action",
										),
									},
								},
								"scim_base_url": schema.StringAttribute{
									Description: "The base URL of Cloudflare's SCIM V2.0 API endpoint.",
									Computed:    true,
								},
								"seat_deprovision": schema.BoolAttribute{
									Description: "A flag to remove a user's seat in Zero Trust when they have been deprovisioned in the Identity Provider.  This cannot be enabled unless user_deprovision is also enabled.",
									Computed:    true,
								},
								"secret": schema.StringAttribute{
									Description: "A read-only token generated when the SCIM integration is enabled for the first time.  It is redacted on subsequent requests.  If you lose this you will need to refresh it at /access/identity_providers/:idpID/refresh_scim_secret.",
									Computed:    true,
									Sensitive:   true,
								},
								"user_deprovision": schema.BoolAttribute{
									Description: "A flag to enable revoking a user's session in Access and Gateway when they have been deprovisioned in the Identity Provider.",
									Computed:    true,
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *ZeroTrustAccessIdentityProvidersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *ZeroTrustAccessIdentityProvidersDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("account_id"), path.MatchRoot("zone_id")),
	}
}
