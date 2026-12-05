package zero_trust_device_posture_rule

import "strings"

// keepFieldsOmittedOnRead keeps prior state for what GET leaves out of a
// rule. The API stores a rule as it was sent, but GET rebuilds it from the
// rule type (device-posture src/rules.ts): gateway, warp and tanium rules are
// stored in Access and come back with only id, type and name, and an
// os_version input keeps only version, operator, os_version_extra,
// os_distro_name and os_distro_revision. GET also returns `match: []` for a
// rule with no match conditions.
func keepFieldsOmittedOnRead(data, prior *ZeroTrustDevicePostureRuleModel) {
	if data.Description.IsNull() && !prior.Description.IsNull() {
		data.Description = prior.Description
	}

	if isAccessRuleType(data.Type.ValueString()) {
		if data.Schedule.IsNull() && !prior.Schedule.IsNull() {
			data.Schedule = prior.Schedule
		}
		if data.Expiration.IsNull() && !prior.Expiration.IsNull() {
			data.Expiration = prior.Expiration
		}
		if data.Match == nil || len(*data.Match) == 0 {
			data.Match = prior.Match
		}
		// Access stores no input for these types, so whatever GET decodes
		// into input (an empty object) is never the rule's.
		data.Input = prior.Input
	}

	if prior.Match == nil {
		nullEmptyMatch(data)
	}

	if data.Input != nil && prior.Input != nil {
		if data.Input.OperatingSystem.IsNull() && !prior.Input.OperatingSystem.IsNull() {
			data.Input.OperatingSystem = prior.Input.OperatingSystem
		}
		if data.Input.VersionOperator.IsNull() && !prior.Input.VersionOperator.IsNull() {
			data.Input.VersionOperator = prior.Input.VersionOperator
		}
	}
}

// isAccessRuleType reports whether the worker stores rules of this type in
// Access, where GET drops everything but id, type and name. device-posture's
// ruleTypes (src/helpers.ts) leaves these three out, and Access
// (cloudflare/ea/edgeauth model/device_posture_integration.go) defines them as
// integration types. tanium here is the Access integration, not tanium_s2s.
func isAccessRuleType(ruleType string) bool {
	switch strings.ToLower(ruleType) {
	case "gateway", "warp", "tanium":
		return true
	}
	return false
}

func nullEmptyMatch(data *ZeroTrustDevicePostureRuleModel) {
	if data.Match != nil && len(*data.Match) == 0 {
		data.Match = nil
	}
}
