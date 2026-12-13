// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_identity_provider

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustAccessIdentityProviderResultEnvelope struct {
	Result ZeroTrustAccessIdentityProviderModel `json:"result"`
}

type ZeroTrustAccessIdentityProviderModel struct {
	ID                   types.String                                                                     `tfsdk:"id" json:"id,computed"`
	AccountID            types.String                                                                     `tfsdk:"account_id" path:"account_id,optional"`
	ZoneID               types.String                                                                     `tfsdk:"zone_id" path:"zone_id,optional"`
	Name                 types.String                                                                     `tfsdk:"name" json:"name,required"`
	Type                 types.String                                                                     `tfsdk:"type" json:"type,required"`
	Config               *ZeroTrustAccessIdentityProviderConfigModel                                      `tfsdk:"config" json:"config,required"`
	SAMLCertificateSetID types.String                                                                     `tfsdk:"saml_certificate_set_id" json:"saml_certificate_set_id,optional"`
	SCIMConfig           customfield.NestedObject[ZeroTrustAccessIdentityProviderSCIMConfigModel]         `tfsdk:"scim_config" json:"scim_config,computed_optional"`
	ReadOnly             types.Bool                                                                       `tfsdk:"read_only" json:"read_only,optional"`
	SAMLCertificateSet   customfield.NestedObject[ZeroTrustAccessIdentityProviderSAMLCertificateSetModel] `tfsdk:"saml_certificate_set" json:"saml_certificate_set,computed"`
}

func (m ZeroTrustAccessIdentityProviderModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ZeroTrustAccessIdentityProviderModel) MarshalJSONForUpdate(state ZeroTrustAccessIdentityProviderModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type ZeroTrustAccessIdentityProviderConfigModel struct {
	Claims                   *[]types.String                                                `tfsdk:"claims" json:"claims,optional"`
	ClientID                 types.String                                                   `tfsdk:"client_id" json:"client_id,optional"`
	ClientSecret             types.String                                                   `tfsdk:"client_secret" json:"client_secret,optional"`
	ConditionalAccessEnabled types.Bool                                                     `tfsdk:"conditional_access_enabled" json:"conditional_access_enabled,optional"`
	DirectoryID              types.String                                                   `tfsdk:"directory_id" json:"directory_id,optional"`
	EmailClaimName           types.String                                                   `tfsdk:"email_claim_name" json:"email_claim_name,optional"`
	Prompt                   types.String                                                   `tfsdk:"prompt" json:"prompt,optional"`
	SupportGroups            types.Bool                                                     `tfsdk:"support_groups" json:"support_groups,optional"`
	CentrifyAccount          types.String                                                   `tfsdk:"centrify_account" json:"centrify_account,optional"`
	CentrifyAppID            types.String                                                   `tfsdk:"centrify_app_id" json:"centrify_app_id,optional"`
	AppsDomain               types.String                                                   `tfsdk:"apps_domain" json:"apps_domain,optional"`
	UseLoginHint             types.Bool                                                     `tfsdk:"use_login_hint" json:"use_login_hint,optional"`
	AuthURL                  types.String                                                   `tfsdk:"auth_url" json:"auth_url,optional"`
	CERTsURL                 types.String                                                   `tfsdk:"certs_url" json:"certs_url,optional"`
	PKCEEnabled              types.Bool                                                     `tfsdk:"pkce_enabled" json:"pkce_enabled,optional"`
	Scopes                   *[]types.String                                                `tfsdk:"scopes" json:"scopes,optional"`
	TokenURL                 types.String                                                   `tfsdk:"token_url" json:"token_url,optional"`
	IssuerURL                types.String                                                   `tfsdk:"issuer_url" json:"issuer_url,optional"`
	AuthorizationServerID    types.String                                                   `tfsdk:"authorization_server_id" json:"authorization_server_id,optional"`
	OktaAccount              types.String                                                   `tfsdk:"okta_account" json:"okta_account,optional"`
	OneloginAccount          types.String                                                   `tfsdk:"onelogin_account" json:"onelogin_account,optional"`
	PingEnvID                types.String                                                   `tfsdk:"ping_env_id" json:"ping_env_id,optional"`
	Attributes               *[]types.String                                                `tfsdk:"attributes" json:"attributes,optional"`
	EmailAttributeName       types.String                                                   `tfsdk:"email_attribute_name" json:"email_attribute_name,optional"`
	EnableEncryption         types.Bool                                                     `tfsdk:"enable_encryption" json:"enable_encryption,computed_optional"`
	ForceAuthn               types.Bool                                                     `tfsdk:"force_authn" json:"force_authn,optional"`
	HeaderAttributes         *[]*ZeroTrustAccessIdentityProviderConfigHeaderAttributesModel `tfsdk:"header_attributes" json:"header_attributes,optional"`
	IdPPublicCERTs           *[]types.String                                                `tfsdk:"idp_public_certs" json:"idp_public_certs,optional"`
	SignRequest              types.Bool                                                     `tfsdk:"sign_request" json:"sign_request,optional"`
	MaxSSOURLLength          types.Int64                                                    `tfsdk:"max_sso_url_length" json:"max_sso_url_length,optional"`
	MetadataURL              types.String                                                   `tfsdk:"metadata_url" json:"metadata_url,optional"`
	SSOTargetURL             types.String                                                   `tfsdk:"sso_target_url" json:"sso_target_url,optional"`
	RedirectURL              types.String                                                   `tfsdk:"redirect_url" json:"redirect_url,computed"`
	RestrictToAccountMembers types.Bool                                                     `tfsdk:"restrict_to_account_members" json:"restrict_to_account_members,computed_optional"`
	LoginPageAutoPrompt      types.Bool                                                     `tfsdk:"login_page_auto_prompt" json:"login_page_auto_prompt,computed_optional"`
}

type ZeroTrustAccessIdentityProviderConfigHeaderAttributesModel struct {
	AttributeName types.String `tfsdk:"attribute_name" json:"attribute_name,optional"`
	HeaderName    types.String `tfsdk:"header_name" json:"header_name,optional"`
}

type ZeroTrustAccessIdentityProviderSCIMConfigModel struct {
	Enabled                types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	IdentityUpdateBehavior types.String `tfsdk:"identity_update_behavior" json:"identity_update_behavior,computed_optional"`
	SCIMBaseURL            types.String `tfsdk:"scim_base_url" json:"scim_base_url,computed"`
	SeatDeprovision        types.Bool   `tfsdk:"seat_deprovision" json:"seat_deprovision,computed_optional"`
	Secret                 types.String `tfsdk:"secret" json:"secret,computed"`
	UserDeprovision        types.Bool   `tfsdk:"user_deprovision" json:"user_deprovision,computed_optional"`
}

type ZeroTrustAccessIdentityProviderSAMLCertificateSetModel struct {
	CreatedAt           timetypes.RFC3339                                                                                  `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UID                 types.String                                                                                       `tfsdk:"uid" json:"uid,computed"`
	UpdatedAt           timetypes.RFC3339                                                                                  `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	CurrentCertificate  customfield.NestedObject[ZeroTrustAccessIdentityProviderSAMLCertificateSetCurrentCertificateModel] `tfsdk:"current_certificate" json:"current_certificate,computed"`
	PreviousCertificate jsontypes.Normalized                                                                               `tfsdk:"previous_certificate" json:"previous_certificate,computed"`
}

type ZeroTrustAccessIdentityProviderSAMLCertificateSetCurrentCertificateModel struct {
	IsCurrent         types.Bool        `tfsdk:"is_current" json:"is_current,computed"`
	NotAfter          timetypes.RFC3339 `tfsdk:"not_after" json:"not_after,computed" format:"date-time"`
	PublicCertificate types.String      `tfsdk:"public_certificate" json:"public_certificate,computed"`
	UID               types.String      `tfsdk:"uid" json:"uid,computed"`
}
