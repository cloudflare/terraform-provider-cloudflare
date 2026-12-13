package zero_trust_access_policy

import (
	"context"
	"reflect"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type IsNull interface {
	IsNull() bool
}

func normalizeEmptyAndNullSlice[T any](data **[]T, stateData *[]T) {
	if (*data != nil && len(**data) != 0) || (stateData != nil && len(*stateData) != 0) {
		return
	}
	*data = stateData
}

type SetValueInterface interface {
	IsNull() bool
	Elements() []attr.Value
}

func normalizeEmptyAndNullNestedObjectSet[T SetValueInterface](data *T, stateData T) {
	if (*data).IsNull() && stateData.IsNull() {
		return
	}
	if (!(*data).IsNull() && len((*data).Elements()) != 0) || (!stateData.IsNull() && len(stateData.Elements()) != 0) {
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

// Normalizing function to ensure consistency between the state/plan and the meaning of the API response.
// Alters the API response before applying it to the state by laxing equalities between null & zero-value
// for some attributes, and nullifies fields that terraform should not be saving in the state.
func normalizeReadZeroTrustAccessPolicyAPIData(ctx context.Context, data, sourceData *ZeroTrustAccessPolicyModel) diag.Diagnostics {
	diags := make(diag.Diagnostics, 0)
	diags.Append(pruneEmptyConditionSelectors(ctx, data)...)

	// For rule fields, if they were null/unknown in the source (plan/state) and the API returned empty sets,
	// convert them back to null to prevent "inconsistent result after apply" errors.
	// Unknown is treated like null here because during Create, computed+optional fields that the user
	// didn't set come in as Unknown from the plan.
	if (sourceData.Include.IsNull() || sourceData.Include.IsUnknown()) && !data.Include.IsNull() && len(data.Include.Elements()) == 0 {
		data.Include = customfield.NullObjectSet[ZeroTrustAccessPolicyIncludeModel](ctx)
	}
	if (sourceData.Require.IsNull() || sourceData.Require.IsUnknown()) && !data.Require.IsNull() && len(data.Require.Elements()) == 0 {
		data.Require = customfield.NullObjectSet[ZeroTrustAccessPolicyRequireModel](ctx)
	}
	if (sourceData.Exclude.IsNull() || sourceData.Exclude.IsUnknown()) && !data.Exclude.IsNull() && len(data.Exclude.Elements()) == 0 {
		data.Exclude = customfield.NullObjectSet[ZeroTrustAccessPolicyExcludeModel](ctx)
	}

	// For non-empty rule fields, use standard normalization (only when source is known)
	if (!sourceData.Include.IsNull() && !sourceData.Include.IsUnknown()) || (!data.Include.IsNull() && len(data.Include.Elements()) > 0) {
		normalizeEmptyAndNullNestedObjectSet(&data.Include, sourceData.Include)
	}
	if (!sourceData.Require.IsNull() && !sourceData.Require.IsUnknown()) || (!data.Require.IsNull() && len(data.Require.Elements()) > 0) {
		normalizeEmptyAndNullNestedObjectSet(&data.Require, sourceData.Require)
	}
	if (!sourceData.Exclude.IsNull() && !sourceData.Exclude.IsUnknown()) || (!data.Exclude.IsNull() && len(data.Exclude.Elements()) > 0) {
		normalizeEmptyAndNullNestedObjectSet(&data.Exclude, sourceData.Exclude)
	}

	// Normalize session_duration — when the user explicitly sets session_duration = ""
	// (meaning "same as application session timeout"), the API's Get response may omit
	// the field (returning null) or return the default "24h" instead. Preserve the user's
	// empty-string intention to prevent perpetual diffs.
	if !sourceData.SessionDuration.IsNull() && !sourceData.SessionDuration.IsUnknown() &&
		sourceData.SessionDuration.ValueString() == "" &&
		(data.SessionDuration.IsNull() || data.SessionDuration.ValueString() != "") {
		data.SessionDuration = sourceData.SessionDuration
	}

	// The API omits an empty purpose_justification_prompt, so a config that sets
	// it to "" would read back null and plan an update on every run. Keep the ""
	// only when the API returned nothing: a prompt set outside Terraform still
	// shows as drift.
	if !sourceData.PurposeJustificationPrompt.IsNull() && !sourceData.PurposeJustificationPrompt.IsUnknown() &&
		sourceData.PurposeJustificationPrompt.ValueString() == "" && data.PurposeJustificationPrompt.IsNull() {
		data.PurposeJustificationPrompt = sourceData.PurposeJustificationPrompt
	}

	// For other fields, use the original normalization logic
	normalizeEmptyAndNullSlice(&data.ApprovalGroups, sourceData.ApprovalGroups)
	normalizeFalseAndNullBool(&data.PurposeJustificationRequired, sourceData.PurposeJustificationRequired)
	normalizeFalseAndNullBool(&data.ApprovalRequired, sourceData.ApprovalRequired)
	normalizeFalseAndNullBool(&data.IsolationRequired, sourceData.IsolationRequired)

	// Normalize clipboard arrays inside connection_rules.rdp — the API omits empty arrays
	// due to omitempty, so [] in state vs null from API should not cause drift.
	if data.ConnectionRules != nil && sourceData.ConnectionRules != nil {
		if data.ConnectionRules.RDP != nil && sourceData.ConnectionRules.RDP != nil {
			normalizeEmptyAndNullSlice(&data.ConnectionRules.RDP.AllowedClipboardLocalToRemoteFormats, sourceData.ConnectionRules.RDP.AllowedClipboardLocalToRemoteFormats)
			normalizeEmptyAndNullSlice(&data.ConnectionRules.RDP.AllowedClipboardRemoteToLocalFormats, sourceData.ConnectionRules.RDP.AllowedClipboardRemoteToLocalFormats)
		}
	}

	// Normalize mfa_config inner fields — when users configure mfa_config without mfa_disabled,
	// the API returns mfa_disabled: false which would otherwise drift against null in state.
	// Same for an empty allowed_authenticators list.
	if data.MfaConfig != nil && sourceData.MfaConfig != nil {
		normalizeEmptyAndNullSlice(&data.MfaConfig.AllowedAuthenticators, sourceData.MfaConfig.AllowedAuthenticators)
		normalizeFalseAndNullBool(&data.MfaConfig.MfaDisabled, sourceData.MfaConfig.MfaDisabled)
	}

	return diags
}

// The API returns every rule in full, in its own order. Decoding onto the prior
// state merges the response into the existing set elements by index, so when the
// order differs, selectors from one rule leak into another. Clear the prior rules
// so they decode fresh.
func clearPriorRules(ctx context.Context, data *ZeroTrustAccessPolicyModel) {
	data.Include = customfield.NullObjectSet[ZeroTrustAccessPolicyIncludeModel](ctx)
	data.Exclude = customfield.NullObjectSet[ZeroTrustAccessPolicyExcludeModel](ctx)
	data.Require = customfield.NullObjectSet[ZeroTrustAccessPolicyRequireModel](ctx)
}

func pruneEmptyConditionSelectors(ctx context.Context, data *ZeroTrustAccessPolicyModel) diag.Diagnostics {
	diags := make(diag.Diagnostics, 0)
	diags.Append(pruneEmptyIncludeSelectors(ctx, &data.Include)...)
	diags.Append(pruneEmptyExcludeSelectors(ctx, &data.Exclude)...)
	diags.Append(pruneEmptyRequireSelectors(ctx, &data.Require)...)
	return diags
}

func pruneEmptyIncludeSelectors(ctx context.Context, set *customfield.NestedObjectSet[ZeroTrustAccessPolicyIncludeModel]) diag.Diagnostics {
	diags := make(diag.Diagnostics, 0)
	if set.IsNull() || set.IsUnknown() {
		return diags
	}

	conditions, d := set.AsStructSliceT(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	filtered := make([]ZeroTrustAccessPolicyIncludeModel, 0, len(conditions))
	for _, c := range conditions {
		if c.Email != nil && isNullUnknownOrEmptyString(c.Email.Email) {
			c.Email = nil
		}
		if c.EmailDomain != nil && isNullUnknownOrEmptyString(c.EmailDomain.Domain) {
			c.EmailDomain = nil
		}
		if c.IP != nil && isNullUnknownOrEmptyString(c.IP.IP) {
			c.IP = nil
		}
		if c.Geo != nil && isNullUnknownOrEmptyString(c.Geo.CountryCode) {
			c.Geo = nil
		}
		if c.DevicePosture != nil && isNullUnknownOrEmptyString(c.DevicePosture.IntegrationUID) {
			c.DevicePosture = nil
		}
		if c.OIDC != nil &&
			isNullUnknownOrEmptyString(c.OIDC.ClaimName) &&
			isNullUnknownOrEmptyString(c.OIDC.ClaimValue) &&
			isNullUnknownOrEmptyString(c.OIDC.IdentityProviderID) {
			c.OIDC = nil
		}

		if reflect.DeepEqual(c, ZeroTrustAccessPolicyIncludeModel{}) {
			continue
		}
		filtered = append(filtered, c)
	}

	next, d := customfield.NewObjectSet(ctx, filtered)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}
	*set = next
	return diags
}

func pruneEmptyExcludeSelectors(ctx context.Context, set *customfield.NestedObjectSet[ZeroTrustAccessPolicyExcludeModel]) diag.Diagnostics {
	diags := make(diag.Diagnostics, 0)
	if set.IsNull() || set.IsUnknown() {
		return diags
	}

	conditions, d := set.AsStructSliceT(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	filtered := make([]ZeroTrustAccessPolicyExcludeModel, 0, len(conditions))
	for _, c := range conditions {
		if c.Email != nil && isNullUnknownOrEmptyString(c.Email.Email) {
			c.Email = nil
		}
		if c.EmailDomain != nil && isNullUnknownOrEmptyString(c.EmailDomain.Domain) {
			c.EmailDomain = nil
		}
		if c.IP != nil && isNullUnknownOrEmptyString(c.IP.IP) {
			c.IP = nil
		}
		if c.Geo != nil && isNullUnknownOrEmptyString(c.Geo.CountryCode) {
			c.Geo = nil
		}
		if c.DevicePosture != nil && isNullUnknownOrEmptyString(c.DevicePosture.IntegrationUID) {
			c.DevicePosture = nil
		}
		if c.OIDC != nil &&
			isNullUnknownOrEmptyString(c.OIDC.ClaimName) &&
			isNullUnknownOrEmptyString(c.OIDC.ClaimValue) &&
			isNullUnknownOrEmptyString(c.OIDC.IdentityProviderID) {
			c.OIDC = nil
		}

		if reflect.DeepEqual(c, ZeroTrustAccessPolicyExcludeModel{}) {
			continue
		}
		filtered = append(filtered, c)
	}

	next, d := customfield.NewObjectSet(ctx, filtered)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}
	*set = next
	return diags
}

func pruneEmptyRequireSelectors(ctx context.Context, set *customfield.NestedObjectSet[ZeroTrustAccessPolicyRequireModel]) diag.Diagnostics {
	diags := make(diag.Diagnostics, 0)
	if set.IsNull() || set.IsUnknown() {
		return diags
	}

	conditions, d := set.AsStructSliceT(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	filtered := make([]ZeroTrustAccessPolicyRequireModel, 0, len(conditions))
	for _, c := range conditions {
		if c.Email != nil && isNullUnknownOrEmptyString(c.Email.Email) {
			c.Email = nil
		}
		if c.EmailDomain != nil && isNullUnknownOrEmptyString(c.EmailDomain.Domain) {
			c.EmailDomain = nil
		}
		if c.IP != nil && isNullUnknownOrEmptyString(c.IP.IP) {
			c.IP = nil
		}
		if c.Geo != nil && isNullUnknownOrEmptyString(c.Geo.CountryCode) {
			c.Geo = nil
		}
		if c.DevicePosture != nil && isNullUnknownOrEmptyString(c.DevicePosture.IntegrationUID) {
			c.DevicePosture = nil
		}
		if c.OIDC != nil &&
			isNullUnknownOrEmptyString(c.OIDC.ClaimName) &&
			isNullUnknownOrEmptyString(c.OIDC.ClaimValue) &&
			isNullUnknownOrEmptyString(c.OIDC.IdentityProviderID) {
			c.OIDC = nil
		}

		if reflect.DeepEqual(c, ZeroTrustAccessPolicyRequireModel{}) {
			continue
		}
		filtered = append(filtered, c)
	}

	next, d := customfield.NewObjectSet(ctx, filtered)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}
	*set = next
	return diags
}

func isNullUnknownOrEmptyString(v basetypes.StringValue) bool {
	if v.IsNull() || v.IsUnknown() {
		return true
	}
	return strings.TrimSpace(v.ValueString()) == ""
}

// normalizeImportZeroTrustAccessPolicyAPIData makes imported state match what
// a create from the same config holds. Import has no config, so it takes the
// config that leaves each optional field out, except where that would lose
// what the API returned.
//
// Read treats false and an empty approval_groups the same as unset, so a
// create that leaves them out stores null, and they become null here too.
// include, exclude and require stay as returned: a config may set them to []
// and a create then holds [], and planUnconfiguredRules keeps an empty set
// from state for a config that leaves them out. session_duration is left as
// returned: the API omits it when unset, so a value, such as the "24h" older
// provider versions sent by default, is one the policy holds.
func normalizeImportZeroTrustAccessPolicyAPIData(_ context.Context, data *ZeroTrustAccessPolicyModel) diag.Diagnostics {
	nullIfFalse(&data.ApprovalRequired)
	nullIfFalse(&data.IsolationRequired)
	nullIfFalse(&data.PurposeJustificationRequired)
	if data.ApprovalGroups != nil && len(*data.ApprovalGroups) == 0 {
		data.ApprovalGroups = nil
	}
	if data.MfaConfig != nil {
		nullIfFalse(&data.MfaConfig.MfaDisabled)
		if data.MfaConfig.AllowedAuthenticators != nil && len(*data.MfaConfig.AllowedAuthenticators) == 0 {
			data.MfaConfig.AllowedAuthenticators = nil
		}
	}
	return nil
}

func nullIfFalse(value *basetypes.BoolValue) {
	if !value.IsNull() && !value.IsUnknown() && !value.ValueBool() {
		*value = basetypes.NewBoolNull()
	}
}

// planUnconfiguredRules plans include, exclude and require when the config
// leaves them out. A rule set the policy holds is planned null, which clears
// it. An empty set in state, such as one an import read back from the API's
// [], stays empty, since the API returns [] for a policy without those rules
// either way.
func planUnconfiguredRules(ctx context.Context, plan, config, state *ZeroTrustAccessPolicyModel) {
	if config.Include.IsNull() {
		plan.Include = customfield.NullObjectSet[ZeroTrustAccessPolicyIncludeModel](ctx)
		if state != nil && isEmptySet(state.Include) {
			plan.Include = state.Include
		}
	}
	if config.Exclude.IsNull() {
		plan.Exclude = customfield.NullObjectSet[ZeroTrustAccessPolicyExcludeModel](ctx)
		if state != nil && isEmptySet(state.Exclude) {
			plan.Exclude = state.Exclude
		}
	}
	if config.Require.IsNull() {
		plan.Require = customfield.NullObjectSet[ZeroTrustAccessPolicyRequireModel](ctx)
		if state != nil && isEmptySet(state.Require) {
			plan.Require = state.Require
		}
	}
}

func isEmptySet(set SetValueInterface) bool {
	return !set.IsNull() && len(set.Elements()) == 0
}
