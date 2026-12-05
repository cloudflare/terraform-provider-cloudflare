// This file is intentionally NOT code-generated.

package zero_trust_gateway_policy

import (
	"context"
	"reflect"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// emptyRuleSettingsKey is the private state key that records an explicit
// rule_settings = {} in the last applied plan.
const emptyRuleSettingsKey = "rule_settings_empty"

// privateState is the part of the framework's resource private state used
// here. The framework's type lives in an internal package.
type privateState interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// recordEmptyRuleSettings stores whether the applied plan set rule_settings to
// an empty object, so Read can tell rule_settings = {} apart from a config
// without rule_settings. The API returns {} for both. State from earlier
// provider versions holds {} for both too, so the flag can't come from state.
func recordEmptyRuleSettings(ctx context.Context, private privateState, planned *ZeroTrustGatewayPolicyModel) diag.Diagnostics {
	var value []byte
	// Record any configured rule_settings, not only rule_settings = {}. The API
	// leaves out false and default fields, so a block that only sets those
	// (e.g. block_page_enabled = false) reads back with every field null.
	// Dropping it then plans the whole block as added on every run.
	if planned != nil && planned.RuleSettings != nil {
		value = []byte("true")
	}
	return private.SetKey(ctx, emptyRuleSettingsKey, value)
}

// normalizeReadResult makes a decoded GET response compare cleanly with the
// config.
//
// The API clears rule_settings when a PUT omits it, then renders it as {}
// rather than leaving it out. The decoder turns any present object into a
// non-null value, so an object with every attribute null carries no settings.
// It stays an empty object only when the last apply planned rule_settings =
// {}, and becomes null otherwise, so a config without rule_settings plans
// clean.
//
// schedule and expiration are left out of the response when unset, but the
// decoder fills them with nulls when the prior state had them. A configured
// schedule always comes back with time_zone, and expiration requires
// expires_at, so an all-null value for either means the API has none.
func normalizeReadResult(ctx context.Context, data *ZeroTrustGatewayPolicyModel, private privateState) diag.Diagnostics {
	var diags diag.Diagnostics
	if data == nil {
		return diags
	}
	if data.RuleSettings != nil && allAttributesNull(*data.RuleSettings) {
		value, getDiags := private.GetKey(ctx, emptyRuleSettingsKey)
		diags.Append(getDiags...)
		if string(value) != "true" {
			data.RuleSettings = nil
		}
	}
	if data.Schedule != nil && allAttributesNull(*data.Schedule) {
		data.Schedule = nil
	}
	if data.Expiration != nil && allAttributesNull(*data.Expiration) {
		data.Expiration = nil
	}
	normalizeRuleSettingsDurations(data)
	return diags
}

// allAttributesNull reports whether every field of a nested model struct is
// null: a nil pointer, or a null attr.Value. Any other field kind counts as
// set.
func allAttributesNull(model any) bool {
	v := reflect.ValueOf(model)
	if v.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.Kind() == reflect.Pointer {
			if !field.IsNil() {
				return false
			}
			continue
		}
		value, ok := field.Interface().(attr.Value)
		if !ok || !value.IsNull() {
			return false
		}
	}
	return true
}

// normalizeDuration converts duration strings to their verbose canonical form
// to match the API response format. For example: "24h" -> "24h0m0s"
// This ensures state matches the API response format.
func normalizeDuration(s string) string {
	if s == "" {
		return s
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return s // Return original if parsing fails
	}
	return d.String()
}

// normalizeRuleSettingsDurations normalizes duration fields in rule_settings
// to prevent drift from API returning verbose formats like "24h0m0s" vs config "24h"
func normalizeRuleSettingsDurations(data *ZeroTrustGatewayPolicyModel) {
	rs := data.RuleSettings
	if rs == nil || rs.CheckSession == nil {
		return
	}
	duration := rs.CheckSession.Duration
	if duration.IsNull() || duration.IsUnknown() {
		return
	}
	rs.CheckSession.Duration = types.StringValue(normalizeDuration(duration.ValueString()))
}
