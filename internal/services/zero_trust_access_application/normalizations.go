package zero_trust_access_application

import (
	"context"
	"slices"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func normalizeEmptyAndNullString(data *basetypes.StringValue, stateData basetypes.StringValue) {
	if data.ValueString() != "" || stateData.ValueString() != "" {
		return
	}
	*data = stateData
}

func normalizeFalseAndNullBool(data *basetypes.BoolValue, stateData basetypes.BoolValue) {
	if data.ValueBool() || stateData.ValueBool() {
		return
	}
	*data = stateData
}

func normalizeTrueAndNullBool(data *basetypes.BoolValue, stateData basetypes.BoolValue) {
	if (!data.IsNull() && !data.ValueBool()) || (!stateData.IsNull() && !stateData.ValueBool()) {
		return
	}
	if stateData.IsUnknown() {
		return
	}
	*data = stateData
}

type ListField interface {
	Elements() []attr.Value
}

func normalizeEmptyAndNullList[T ListField](data *T, stateData T) {
	if len((*data).Elements()) != 0 || len(stateData.Elements()) != 0 {
		return
	}
	*data = stateData
}

func normalizeEmptyAndNullSlice[T any](data **[]T, stateData *[]T) {
	if (*data != nil && len(**data) != 0) || (stateData != nil && len(*stateData) != 0) {
		return
	}
	*data = stateData
}

type IsNull interface {
	IsNull() bool
}

func persistNullFromState[T IsNull](data *T, stateData T) {
	if stateData.IsNull() {
		*data = stateData
	}
}

func normalizeReadZeroTrustApplicationSamlAppData(data *ZeroTrustAccessApplicationSaaSAppModel, stateData ZeroTrustAccessApplicationSaaSAppModel) {
	normalizeEmptyAndNullString(&data.SPEntityID, stateData.SPEntityID)
	normalizeEmptyAndNullString(&data.ConsumerServiceURL, stateData.ConsumerServiceURL)
}

func normalizeReadZeroTrustApplicationOidcAppData(data *ZeroTrustAccessApplicationSaaSAppModel, stateData ZeroTrustAccessApplicationSaaSAppModel) {
	// Prevent diffs on the default access_token_lifetime
	if data.AccessTokenLifetime.ValueString() == "5m" && stateData.AccessTokenLifetime == types.StringNull() {
		data.AccessTokenLifetime = stateData.AccessTokenLifetime
	}

	// client_secret is only returned when the app is first created, assigning here from the state
	// to prevent a diff when the app is updated
	if !stateData.ClientSecret.IsUnknown() && !stateData.ClientSecret.IsNull() {
		data.ClientSecret = stateData.ClientSecret
	}

	normalizeFalseAndNullBool(&data.AllowPKCEWithoutClientSecret, stateData.AllowPKCEWithoutClientSecret)
}

func normalizeZeroTrustApplicationPolicyConnectionRulesAPIData(_ context.Context, data, stateData *ZeroTrustAccessApplicationPoliciesConnectionRulesModel) {
	if data.SSH != nil && stateData.SSH != nil {
		normalizeFalseAndNullBool(&data.SSH.AllowEmailAlias, stateData.SSH.AllowEmailAlias)
	}
	if data.RDP != nil && stateData.RDP != nil {
		normalizeEmptyAndNullSlice(&data.RDP.AllowedClipboardLocalToRemoteFormats, stateData.RDP.AllowedClipboardLocalToRemoteFormats)
		normalizeEmptyAndNullSlice(&data.RDP.AllowedClipboardRemoteToLocalFormats, stateData.RDP.AllowedClipboardRemoteToLocalFormats)
	}
}

func normalizeZeroTrustApplicationPolicyAPIData(ctx context.Context, data, stateData *ZeroTrustAccessApplicationPoliciesModel) {
	// Preserve null values from the Terraform state, even if the API response returns actual values.
	// This is important because the API may populate these fields when it expands the attached reusable policy
	// from its given ID.
	//
	// However, we intentionally avoid storing the full expanded policy inside the application resource's
	// nested block, as its source of truth is the reusable policy resource itself.
	// Only the policy ID should be persisted in state for reusable policies.
	// For legacy policies, the ID should be ignored as they are not a standalone resource, but rather
	// live as a nested object owned by the application.
	persistNullFromState(&data.ID, stateData.ID)
	persistNullFromState(&data.Decision, stateData.Decision)
	persistNullFromState(&data.Name, stateData.Name)
	persistNullFromState(&data.Include, stateData.Include)
	persistNullFromState(&data.Require, stateData.Require)
	persistNullFromState(&data.Exclude, stateData.Exclude)
	// A policy referenced by id is a reusable policy, which the API expands with
	// its own session_duration: keep that null. An inline policy takes the API's
	// value, since the API has no default for it, so a session set outside
	// Terraform shows as drift.
	if !stateData.ID.IsNull() {
		persistNullFromState(&data.SessionDuration, stateData.SessionDuration)
	}

	// connection_rules is a pointer, so we can't use persistNullFromState (which requires the IsNull interface).
	// If the user didn't configure connection_rules (nil in state), preserve nil even if the API
	// expands the reusable policy and returns connection_rules in the response.
	// Otherwise, for legacy/inline policies where the user explicitly configured connection_rules,
	// normalize the inner fields (e.g. null-vs-empty clipboard arrays).
	if stateData.ConnectionRules == nil {
		data.ConnectionRules = nil
	} else if data.ConnectionRules != nil {
		normalizeZeroTrustApplicationPolicyConnectionRulesAPIData(ctx, data.ConnectionRules, stateData.ConnectionRules)
	}

	// mfa_config is a pointer, same pattern as connection_rules.
	// If the user didn't configure mfa_config (nil in state), preserve nil even if the API
	// expands the reusable policy and returns mfa_config in the response.
	// Otherwise, for legacy/inline policies where the user explicitly configured mfa_config,
	// normalize inner fields to avoid null-vs-empty / null-vs-false diffs.
	if stateData.MFAConfig == nil {
		data.MFAConfig = nil
	} else if data.MFAConfig != nil {
		normalizeEmptyAndNullSlice(&data.MFAConfig.AllowedAuthenticators, stateData.MFAConfig.AllowedAuthenticators)
		normalizeFalseAndNullBool(&data.MFAConfig.MFADisabled, stateData.MFAConfig.MFADisabled)
	}
}

// The API returns every policy rule in full, in its own order. Decoding onto the prior
// state merges the response into the existing set elements by index, so when the
// order differs, selectors from one rule leak into another. Clear the prior rules
// so they decode fresh.
func clearPriorPolicyRules(ctx context.Context, data *ZeroTrustAccessApplicationModel) {
	if data.Policies == nil {
		return
	}
	for i := range *data.Policies {
		policy := &(*data.Policies)[i]
		policy.Include = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesIncludeModel](ctx)
		policy.Exclude = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesExcludeModel](ctx)
		policy.Require = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesRequireModel](ctx)
	}
}

// Normalizing function to ensure consistency between the state and the meaning of the API response.
// Alters the API response before applying it to the state by laxing equalities between null & zero-value
// for some attributes, and nullifies fields that terraform should not be saving in the state.
func normalizeReadZeroTrustApplicationAPIData(ctx context.Context, data, stateData *ZeroTrustAccessApplicationModel) diag.Diagnostics {
	diags := make(diag.Diagnostics, 0)

	// Empty `allowed_idps` is the same as a null value. The API might return an empty array, so we need to normalize it
	// here  to avoid a diff
	normalizeEmptyAndNullSlice(&data.AllowedIdPs, stateData.AllowedIdPs)
	// `policies` might not be in the configuration, so we need to normalize it here to avoid a diff
	normalizeEmptyAndNullSlice(&data.Policies, stateData.Policies)
	// `tags` might not be in the configuration, so we need to normalize it here to avoid a diff
	normalizeEmptyAndNullList(&data.Tags, stateData.Tags)
	// Preserve tags order from state to prevent drift due to API returning alphabetical order
	if !data.Tags.IsNull() && !stateData.Tags.IsNull() && len(data.Tags.Elements()) == len(stateData.Tags.Elements()) {
		// Check if same elements (ignore order)
		dataStrings := make(map[string]bool)
		for _, elem := range data.Tags.Elements() {
			if str, ok := elem.(types.String); ok && !str.IsNull() {
				dataStrings[str.ValueString()] = true
			}
		}

		stateStrings := make(map[string]bool)
		for _, elem := range stateData.Tags.Elements() {
			if str, ok := elem.(types.String); ok && !str.IsNull() {
				stateStrings[str.ValueString()] = true
			}
		}

		// If same elements, preserve state order
		if len(dataStrings) == len(stateStrings) {
			same := true
			for k := range dataStrings {
				if !stateStrings[k] {
					same = false
					break
				}
			}
			if same {
				data.Tags = stateData.Tags
			}
		}
	}

	// The API returns `landing_page_design` with every field null when no design is set. Treat that
	// as null so a configuration that omits the attribute does not plan a change on every run.
	data.LandingPageDesign = customfield.NullifyEmptyObject(ctx, data.LandingPageDesign)

	normalizeFalseAndNullBool(&data.ServiceAuth401Redirect, stateData.ServiceAuth401Redirect)
	normalizeFalseAndNullBool(&data.EnableBindingCookie, stateData.EnableBindingCookie)
	normalizeFalseAndNullBool(&data.OptionsPreflightBypass, stateData.OptionsPreflightBypass)
	normalizeFalseAndNullBool(&data.AutoRedirectToIdentity, stateData.AutoRedirectToIdentity)
	if slices.Contains(selfHostedSettingsAppTypes, data.Type.ValueString()) {
		normalizeTrueAndNullBool(&data.HTTPOnlyCookieAttribute, stateData.HTTPOnlyCookieAttribute)
		normalizeFalseAndNullBool(&data.SkipInterstitial, stateData.SkipInterstitial)
		normalizeFalseAndNullBool(&data.AllowIframe, stateData.AllowIframe)
		normalizeFalseAndNullBool(&data.PathCookieAttribute, stateData.PathCookieAttribute)

		if data.CORSHeaders != nil && stateData.CORSHeaders != nil {
			// This is the only bool CORSHeaders field needed for normalization because
			// the other fields are not allowed to be false. e.g. AllowAllOrigins = false
			// requires AllowedOrigins list to be present, and these fields are mutually exclusive.
			normalizeFalseAndNullBool(&data.CORSHeaders.AllowCredentials, stateData.CORSHeaders.AllowCredentials)
		}
	}

	// Normalize application-level mfa_config inner fields — when users configure mfa_config
	// without mfa_disabled, the API returns mfa_disabled: false which would otherwise drift
	// against null in state. Same for an empty allowed_authenticators list.
	if data.MFAConfig != nil && stateData.MFAConfig != nil {
		normalizeEmptyAndNullSlice(&data.MFAConfig.AllowedAuthenticators, stateData.MFAConfig.AllowedAuthenticators)
		normalizeFalseAndNullBool(&data.MFAConfig.MFADisabled, stateData.MFAConfig.MFADisabled)
	}

	if data.SaaSApp != nil && stateData.SaaSApp != nil {
		dataSaasApp := *data.SaaSApp
		stateDataSaasApp := *stateData.SaaSApp

		switch dataSaasApp.AuthType.ValueString() {
		case "saml":
			normalizeReadZeroTrustApplicationSamlAppData(&dataSaasApp, stateDataSaasApp)
		case "oidc":
			normalizeReadZeroTrustApplicationOidcAppData(&dataSaasApp, stateDataSaasApp)
		}

		data.SaaSApp = &dataSaasApp
	}

	if data.Policies != nil && stateData.Policies != nil {
		for i := range *data.Policies {
			if len(*stateData.Policies) <= i {
				break
			}
			normalizeZeroTrustApplicationPolicyAPIData(ctx, &(*data.Policies)[i], &(*stateData.Policies)[i])
		}
	}

	if data.OAuthConfiguration != nil && stateData.OAuthConfiguration != nil {
		normalizeTrueAndNullBool(&data.OAuthConfiguration.Enabled, stateData.OAuthConfiguration.Enabled)
		stateDCR := stateData.OAuthConfiguration.DynamicClientRegistration
		if stateDCR == nil {
			stateDCR = &ZeroTrustAccessApplicationOAuthConfigurationDynamicClientRegistrationModel{}
		}
		if data.OAuthConfiguration.DynamicClientRegistration != nil {
			normalizeTrueAndNullBool(&data.OAuthConfiguration.DynamicClientRegistration.Enabled, stateDCR.Enabled)
			normalizeTrueAndNullBool(&data.OAuthConfiguration.DynamicClientRegistration.AllowAnyOnLocalhost, stateDCR.AllowAnyOnLocalhost)
			normalizeTrueAndNullBool(&data.OAuthConfiguration.DynamicClientRegistration.AllowAnyOnLoopback, stateDCR.AllowAnyOnLoopback)
			normalizeEmptyAndNullSlice(&data.OAuthConfiguration.DynamicClientRegistration.AllowedURIs, stateDCR.AllowedURIs)
			// If the user didn't configure DCR and all fields normalized to null, nil the whole block
			if stateData.OAuthConfiguration.DynamicClientRegistration == nil {
				dcr := data.OAuthConfiguration.DynamicClientRegistration
				if dcr.Enabled.IsNull() && dcr.AllowAnyOnLocalhost.IsNull() && dcr.AllowAnyOnLoopback.IsNull() && dcr.AllowedURIs == nil {
					data.OAuthConfiguration.DynamicClientRegistration = nil
				}
			}
		}
	}

	if data.SCIMConfig != nil && stateData.SCIMConfig != nil {
		if data.SCIMConfig.Authentication != nil && stateData.SCIMConfig.Authentication != nil {
			data.SCIMConfig.Authentication.Password = stateData.SCIMConfig.Authentication.Password
			data.SCIMConfig.Authentication.Token = stateData.SCIMConfig.Authentication.Token
			data.SCIMConfig.Authentication.ClientSecret = stateData.SCIMConfig.Authentication.ClientSecret
		}
	}

	return diags
}

// Normalizes the API request before sending it to the API
func normalizeWriteZeroTrustApplicationAPIData(ctx context.Context, data *ZeroTrustAccessApplicationModel, cfg *tfsdk.Config) diag.Diagnostics {
	var (
		diags   = make(diag.Diagnostics, 0)
		cfgData *ZeroTrustAccessApplicationModel
	)
	diags.Append(cfg.Get(ctx, &cfgData)...)

	if data.SCIMConfig != nil && cfgData.SCIMConfig != nil {
		// load config sensitive write values directly from the config.
		if data.SCIMConfig.Authentication != nil && cfgData.SCIMConfig.Authentication != nil {
			data.SCIMConfig.Authentication.Password = cfgData.SCIMConfig.Authentication.Password
			data.SCIMConfig.Authentication.Token = cfgData.SCIMConfig.Authentication.Token
			data.SCIMConfig.Authentication.ClientSecret = cfgData.SCIMConfig.Authentication.ClientSecret
		}
	}

	// If the API receives a null 'policies' array, it wont update the policies on the application, for historical reasons.
	// To avoid a diff, we need to ensure that the array is not nil
	if data.Policies == nil {
		data.Policies = &[]ZeroTrustAccessApplicationPoliciesModel{}
	}

	return diags
}

func normalizeImportZeroTrustAccessApplicationAPIData(ctx context.Context, data *ZeroTrustAccessApplicationModel) diag.Diagnostics {
	diags := make(diag.Diagnostics, 0)
	if data.AllowedIdPs != nil && len(*data.AllowedIdPs) == 0 {
		data.AllowedIdPs = nil
	}
	if data.Policies != nil && len(*data.Policies) == 0 {
		data.Policies = nil
	}

	if data.Policies != nil {
		for i := range *data.Policies {
			policy := &(*data.Policies)[i]
			if !policy.ID.IsNull() && !policy.ID.IsUnknown() {
				policy.Decision = types.StringNull()
				policy.Name = types.StringNull()
				policy.Include = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesIncludeModel](ctx)
				policy.Require = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesRequireModel](ctx)
				policy.Exclude = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesExcludeModel](ctx)
				// connection_rules is a pointer (not a TF SDK type with IsNull), so nil is the equivalent of null.
				// On import, the API expands the reusable policy and may include connection_rules in the response.
				// We strip it here so the imported state only contains the policy ID, matching what a user would
				// write in their config when referencing a reusable policy.
				policy.ConnectionRules = nil
				// Same treatment for mfa_config: API expands it from the reusable policy on import;
				// we strip it so imported state matches the user's intended config (policy ID only).
				policy.MFAConfig = nil
				policy.SessionDuration = types.StringNull()
			} else {
				if !policy.Include.IsNull() && len(policy.Include.Elements()) == 0 {
					policy.Include = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesIncludeModel](ctx)
				}
				if !policy.Require.IsNull() && len(policy.Require.Elements()) == 0 {
					policy.Require = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesRequireModel](ctx)
				}
				if !policy.Exclude.IsNull() && len(policy.Exclude.Elements()) == 0 {
					policy.Exclude = customfield.NullObjectSet[ZeroTrustAccessApplicationPoliciesExcludeModel](ctx)
				}
			}
		}
	}

	if !data.Tags.IsNull() && !data.Tags.IsUnknown() {
		if len(data.Tags.Elements()) == 0 {
			data.Tags = customfield.NullSet[types.String](ctx)
		}
	}

	// The API always returns these, false when unset. Import false as null so a configuration
	// that omits them plans no change. Refresh treats false and null as the same.
	nullifyFalseBool(&data.EnableBindingCookie)
	nullifyFalseBool(&data.OptionsPreflightBypass)
	nullifyFalseBool(&data.AutoRedirectToIdentity)

	return diags
}

func nullifyFalseBool(data *basetypes.BoolValue) {
	if !data.IsNull() && !data.IsUnknown() && !data.ValueBool() {
		*data = types.BoolNull()
	}
}
