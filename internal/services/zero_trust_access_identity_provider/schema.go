// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_identity_provider

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*ZeroTrustAccessIdentityProviderResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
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
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "UUID.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"account_id": schema.StringAttribute{
				Description:   "The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"zone_id": schema.StringAttribute{
				Description:   "The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description: "The name of the identity provider, shown to users on the login page.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description:   "The type of identity provider. To determine the value for a specific provider, refer to our [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).\nAvailable values: \"onetimepin\", \"azureAD\", \"saml\", \"centrify\", \"facebook\", \"github\", \"google-apps\", \"google\", \"linkedin\", \"oidc\", \"duo\", \"okta\", \"onelogin\", \"pingone\", \"yandex\", \"cloudflare\", \"passkeys\".",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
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
			"config": schema.SingleNestedAttribute{
				Description: "The configuration parameters for the identity provider. To view the required parameters for a specific provider, refer to our [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"claims": schema.ListAttribute{
						Description: "Custom claims",
						Optional:    true,
						ElementType: types.StringType,
					},
					"client_id": schema.StringAttribute{
						Description: "Your OAuth Client ID\n\nThe client ID from the Duo Generic OIDC Relying Party metadata.",
						Optional:    true,
					},
					"client_secret": schema.StringAttribute{
						Description: "Your OAuth Client Secret\n\nThe client secret from the Duo Generic OIDC Relying Party metadata.",
						Optional:    true,
						Sensitive:   true,
					},
					"conditional_access_enabled": schema.BoolAttribute{
						Description: "Should Cloudflare try to load authentication contexts from your account",
						Optional:    true,
						Validators: []validator.Bool{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "azureAD"),
						},
					},
					"directory_id": schema.StringAttribute{
						Description: "Your Azure directory uuid",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "azureAD"),
						},
					},
					"email_claim_name": schema.StringAttribute{
						Description: "The claim name for email in the id_token response.",
						Optional:    true,
					},
					"prompt": schema.StringAttribute{
						Description: "Indicates the type of user interaction that is required. prompt=login forces the user to enter their credentials on that request, negating single-sign on. prompt=none is the opposite. It ensures that the user isn't presented with any interactive prompt. If the request can't be completed silently by using single-sign on, the Microsoft identity platform returns an interaction_required error. prompt=select_account interrupts single sign-on providing account selection experience listing all the accounts either in session or any remembered account or an option to choose to use a different account altogether.\n\nConfigures the prompt behavior for Google authentication.\nAvailable values: \"login\", \"select_account\", \"none\", \"consent\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"login",
								"select_account",
								"none",
								"consent",
							),
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "azureAD"),
						},
					},
					"support_groups": schema.BoolAttribute{
						Description: "Should Cloudflare try to load groups from your account",
						Optional:    true,
						Validators: []validator.Bool{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "azureAD"),
						},
					},
					"centrify_account": schema.StringAttribute{
						Description: "Your centrify account url",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "centrify"),
						},
					},
					"centrify_app_id": schema.StringAttribute{
						Description: "Your centrify app id",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "centrify"),
						},
					},
					"apps_domain": schema.StringAttribute{
						Description: "Your companies TLD",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "google-apps"),
						},
					},
					"use_login_hint": schema.BoolAttribute{
						Description: "Whether to use a previously authenticated Access email as a Google login hint when exactly one email matches the Workspace domain.",
						Optional:    true,
					},
					"auth_url": schema.StringAttribute{
						Description: "The authorization_endpoint URL of your IdP",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "oidc"),
						},
					},
					"certs_url": schema.StringAttribute{
						Description: "The jwks_uri endpoint of your IdP to allow the IdP keys to sign the tokens",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "oidc"),
						},
					},
					"pkce_enabled": schema.BoolAttribute{
						Description: "Enable Proof Key for Code Exchange (PKCE)",
						Optional:    true,
					},
					"scopes": schema.ListAttribute{
						Description: "OAuth scopes",
						Optional:    true,
						ElementType: types.StringType,
						Validators: []validator.List{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "oidc"),
						},
					},
					"token_url": schema.StringAttribute{
						Description: "The token_endpoint URL of your IdP. Updates that change its origin (scheme, host, or port) require client_secret in the request. Path-only changes do not require client_secret.",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "oidc"),
						},
					},
					"issuer_url": schema.StringAttribute{
						Description: "The issuer URL from the Duo Generic OIDC Relying Party metadata.\n\nIdP Entity ID or Issuer URL",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml", "duo"),
						},
					},
					"authorization_server_id": schema.StringAttribute{
						Description: "Your okta authorization server id",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "okta"),
						},
					},
					"okta_account": schema.StringAttribute{
						Description: "Your okta account url",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "okta"),
						},
					},
					"onelogin_account": schema.StringAttribute{
						Description: "Your OneLogin account url",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "onelogin"),
						},
					},
					"ping_env_id": schema.StringAttribute{
						Description: "Your PingOne environment identifier",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "pingone"),
						},
					},
					"attributes": schema.ListAttribute{
						Description: "A list of SAML attribute names that will be added to your signed JWT token and can be used in SAML policy rules.",
						Optional:    true,
						ElementType: types.StringType,
						Validators: []validator.List{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml"),
						},
					},
					"email_attribute_name": schema.StringAttribute{
						Description: "The attribute name for email in the SAML response.",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml"),
						},
					},
					"enable_encryption": schema.BoolAttribute{
						Description:   "Enable SAML assertion encryption. When enabled, the Identity Provider will encrypt \nSAML assertions using the certificate from the assigned certificate set.\n\nTo enable encryption:\n1. Create a certificate set via POST to `/identity_providers/{id}/saml_certificate`\n2. Set this field to `true` and include `saml_certificate_set_id` in the PUT request\n3. Configure the public certificate in your external Identity Provider\n\nNote: Requires `saml_certificate_set_id` to be set when `true`.",
						Computed:      true,
						Optional:      true,
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
					"force_authn": schema.BoolAttribute{
						Description: "Asks the IdP to reauthenticate the user for each SAML authentication request.",
						Optional:    true,
					},
					"header_attributes": schema.ListNestedAttribute{
						Description: "Add a list of attribute names that will be returned in the response header from the Access callback.",
						Optional:    true,
						Validators: []validator.List{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml"),
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"attribute_name": schema.StringAttribute{
									Description: "attribute name from the IDP",
									Optional:    true,
								},
								"header_name": schema.StringAttribute{
									Description: "header that will be added on the request to the origin",
									Optional:    true,
								},
							},
						},
					},
					"idp_public_certs": schema.ListAttribute{
						Description: "X509 certificate to verify the signature in the SAML authentication response. Mutually exclusive with `metadata_url`.",
						Optional:    true,
						ElementType: types.StringType,
						Validators: []validator.List{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml"),
						},
					},
					"max_sso_url_length": schema.Int64Attribute{
						Description: "The maximum URL length the IdP accepts for the SSO redirect URL.\nWhen the constructed SSO URL would exceed this length, the RelayState\nis stored server-side and a short nonce is passed to the IdP instead.\nSet this if your IdP enforces a URL length limit.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.Between(512, 100000),
						},
					},
					"metadata_url": schema.StringAttribute{
						Description: "HTTPS URL of the IdP's SAML metadata document from which Access reads the signing certificates used to verify SAML authentication responses. Mutually exclusive with `idp_public_certs`.",
						Optional:    true,
					},
					"sign_request": schema.BoolAttribute{
						Description:   "Sign the SAML authentication request with Access credentials. To verify the signature, use the public key from the Access certs endpoints.",
						Optional:      true,
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
						Validators: []validator.Bool{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml"),
						},
					},
					"sso_target_url": schema.StringAttribute{
						Description: "URL to send the SAML authentication requests to",
						Optional:    true,
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml"),
						},
					},
					"redirect_url": schema.StringAttribute{
						Computed:      true,
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
						Validators: []validator.String{
							customvalidator.RequiresOtherStringAttributeToBeOneOf(path.MatchRoot("type"), "saml"),
						},
					},
					"restrict_to_account_members": schema.BoolAttribute{
						Description:   "When enabled, only users who are members of your Cloudflare account can authenticate through this identity provider. When disabled, any user with a Cloudflare account can authenticate, subject to your Access policies.",
						Computed:      true,
						Optional:      true,
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
					"login_page_auto_prompt": schema.BoolAttribute{
						Description: "When enabled, the Access login page automatically prompts the user to authenticate with a passkey.",
						Computed:    true,
						Optional:    true,
						Default:     booldefault.StaticBool(false),
					},
				},
			},
			"saml_certificate_set_id": schema.StringAttribute{
				Description: "The UID of the SAML encryption certificate set assigned to this Identity Provider.\nOnly present for SAML identity providers with encryption configured.\nCreate a certificate set via POST to `/identity_providers/{id}/saml_certificate`.",
				Optional:    true,
			},
			"scim_config": schema.SingleNestedAttribute{
				Description: "The configuration settings for enabling a System for Cross-Domain Identity Management (SCIM) with the identity provider.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessIdentityProviderSCIMConfigModel](ctx),
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Object{
					customvalidator.RequiresOtherStringAttributeToNotBeOneOf(path.MatchRoot("type"), "onetimepin"),
				},
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Description: "A flag to enable or disable SCIM for the identity provider.",
						Computed:    true,
						Optional:    true,
						Default:     booldefault.StaticBool(false),
					},
					"identity_update_behavior": schema.StringAttribute{
						Description: "Indicates how a SCIM event updates a user identity used for policy evaluation. Use \"automatic\" to automatically update a user's identity and augment it with fields from the SCIM user resource. Use \"reauth\" to force re-authentication on group membership updates, user identity update will only occur after successful re-authentication. With \"reauth\" identities will not contain fields from the SCIM user resource. With \"no_action\" identities will not be changed by SCIM updates in any way and users will not be prompted to reauthenticate.\nAvailable values: \"automatic\", \"reauth\", \"no_action\".",
						Computed:    true,
						Optional:    true,
						Default:     stringdefault.StaticString("no_action"),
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
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseNonNullStateForUnknown(),
						},
					},
					"seat_deprovision": schema.BoolAttribute{
						Description: "A flag to remove a user's seat in Zero Trust when they have been deprovisioned in the Identity Provider.  This cannot be enabled unless user_deprovision is also enabled.",
						Computed:    true,
						Optional:    true,
						Default:     booldefault.StaticBool(false),
					},
					"secret": schema.StringAttribute{
						Description: "A read-only token generated when the SCIM integration is enabled for the first time.  It is redacted on subsequent requests.  If you lose this you will need to refresh it at /access/identity_providers/:idpID/refresh_scim_secret.",
						Computed:    true,
						Sensitive:   true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseNonNullStateForUnknown(),
						},
					},
					"user_deprovision": schema.BoolAttribute{
						Description: "A flag to enable revoking a user's session in Access and Gateway when they have been deprovisioned in the Identity Provider.",
						Computed:    true,
						Optional:    true,
						Default:     booldefault.StaticBool(false),
					},
				},
			},
			"read_only": schema.BoolAttribute{
				Description: "Indicates that the identity provider is immutable and cannot be updated or deleted via the API.",
				Optional:    true,
			},
			"saml_certificate_set": schema.SingleNestedAttribute{
				Description:   "The SAML encryption certificate set details, including current and previous certificates.\nOnly present for SAML identity providers with a certificate set assigned.",
				Computed:      true,
				CustomType:    customfield.NewNestedObjectType[ZeroTrustAccessIdentityProviderSAMLCertificateSetModel](ctx),
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
				Attributes: map[string]schema.Attribute{
					"created_at": schema.StringAttribute{
						Description:   "Timestamp when the certificate set was created",
						Computed:      true,
						CustomType:    timetypes.RFC3339Type{},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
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
						CustomType:  customfield.NewNestedObjectType[ZeroTrustAccessIdentityProviderSAMLCertificateSetCurrentCertificateModel](ctx),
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
		},
	}
}

func (r *ZeroTrustAccessIdentityProviderResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ZeroTrustAccessIdentityProviderResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
