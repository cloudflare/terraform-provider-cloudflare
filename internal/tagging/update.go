package tagging

import "github.com/hashicorp/terraform-plugin-go/tftypes"

// ResolvePlanUnknownsFromState fills unknown values in planRaw from stateRaw
// at the same attribute path when the prior value is fully known and usable as
// the planned type. Any remaining unknowns fall back to a typed null so the
// resulting value can be written to state without unknown values.
func ResolvePlanUnknownsFromState(planRaw, stateRaw tftypes.Value) (tftypes.Value, error) {
	hasPriorState := stateRaw.Type() != nil && stateRaw.IsKnown() && !stateRaw.IsNull()
	return tftypes.Transform(planRaw, func(attributePath *tftypes.AttributePath, planned tftypes.Value) (tftypes.Value, error) {
		if planned.IsKnown() {
			return planned, nil
		}
		if hasPriorState {
			prior, _, err := tftypes.WalkAttributePath(stateRaw, attributePath)
			if err == nil {
				if previous, ok := prior.(tftypes.Value); ok && previous.IsFullyKnown() && previous.Type().UsableAs(planned.Type()) {
					return previous, nil
				}
			}
		}
		return tftypes.NewValue(planned.Type(), nil), nil
	})
}

// ResolveTagOnlyUpdate reports whether planRaw and stateRaw differ only in
// ignoredAttrs (typically "tags" and "tags_etag") after filling unknown plan
// values from stateRaw.
//
// When every other top-level attribute matches, it returns the resolved plan
// value and true so Update can skip the native API call while keeping computed
// attributes populated from prior state. When any other attribute differs, or
// when planRaw or stateRaw cannot be compared as objects, it returns
// (planRaw, false) so Update falls back to the native API call.
func ResolveTagOnlyUpdate(planRaw, stateRaw tftypes.Value, ignoredAttrs ...string) (tftypes.Value, bool) {
	if planRaw.Type() == nil || stateRaw.Type() == nil {
		return planRaw, false
	}
	if !planRaw.IsKnown() || planRaw.IsNull() || !stateRaw.IsKnown() || stateRaw.IsNull() {
		return planRaw, false
	}

	var planAttrs map[string]tftypes.Value
	if err := planRaw.As(&planAttrs); err != nil {
		return planRaw, false
	}

	var stateAttrs map[string]tftypes.Value
	if err := stateRaw.As(&stateAttrs); err != nil {
		return planRaw, false
	}

	resolvedRaw, err := ResolvePlanUnknownsFromState(planRaw, stateRaw)
	if err != nil {
		return planRaw, false
	}

	var resolvedAttrs map[string]tftypes.Value
	if err := resolvedRaw.As(&resolvedAttrs); err != nil {
		return planRaw, false
	}

	if len(resolvedAttrs) != len(stateAttrs) {
		return planRaw, false
	}

	ignored := make(map[string]struct{}, len(ignoredAttrs))
	for _, name := range ignoredAttrs {
		ignored[name] = struct{}{}
	}

	for name, plannedVal := range resolvedAttrs {
		if _, skip := ignored[name]; skip {
			continue
		}
		priorVal, ok := stateAttrs[name]
		if !ok {
			return planRaw, false
		}
		if !plannedVal.Equal(priorVal) {
			return planRaw, false
		}
	}

	return resolvedRaw, true
}
