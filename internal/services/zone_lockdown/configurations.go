// This file is not generated. It is maintained by hand.

package zone_lockdown

import (
	"context"
	"fmt"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// The Zone Lockdown API keeps configurations in the order sent, but drops any
// configuration whose value it has already seen, keeping the first. A value
// listed twice, easy to do with concat, read back once, and the list planned
// an update on every run (GitHub #7014).
//
// unmarshalConfigurationsCustom decodes the Read response and, when the API
// returned exactly the prior configurations with the repeated values dropped,
// keeps the prior list. Any other difference is a real change and comes
// through. ValidateConfig warns about the repeat, since it has no effect.
//
// Create and Update don't need this: they decode with UnmarshalComputed, which
// leaves the planned configurations alone.

var _ resource.ResourceWithValidateConfig = (*ZoneLockdownResource)(nil)

// unmarshalConfigurationsCustom unmarshals a Read response into env, then
// restores the configurations already in env.Result (the prior state) if the
// API only dropped their repeated values.
func unmarshalConfigurationsCustom(data []byte, env *ZoneLockdownResultEnvelope) error {
	prior := snapshotConfigurations(env.Result.Configurations)
	if err := apijson.Unmarshal(data, env); err != nil {
		return err
	}
	if prior != nil && sameConfigurations(env.Result.Configurations, firstOfEachValue(prior)) {
		restored := make([]*ZoneLockdownConfigurationsModel, 0, len(prior))
		for _, c := range prior {
			restored = append(restored, &ZoneLockdownConfigurationsModel{Target: c.Target, Value: c.Value})
		}
		env.Result.Configurations = &restored
	}
	return nil
}

// snapshotConfigurations copies the configurations out of the model before the
// response is decoded over it.
func snapshotConfigurations(configurations *[]*ZoneLockdownConfigurationsModel) []ZoneLockdownConfigurationsModel {
	if configurations == nil {
		return nil
	}
	snap := make([]ZoneLockdownConfigurationsModel, 0, len(*configurations))
	for _, c := range *configurations {
		if c == nil {
			snap = append(snap, ZoneLockdownConfigurationsModel{Target: types.StringNull(), Value: types.StringNull()})
			continue
		}
		snap = append(snap, *c)
	}
	return snap
}

// firstOfEachValue drops every configuration whose value an earlier one
// already has, as the API does.
func firstOfEachValue(configurations []ZoneLockdownConfigurationsModel) []ZoneLockdownConfigurationsModel {
	seen := make(map[string]bool, len(configurations))
	kept := make([]ZoneLockdownConfigurationsModel, 0, len(configurations))
	for _, c := range configurations {
		v := c.Value.ValueString()
		if seen[v] {
			continue
		}
		seen[v] = true
		kept = append(kept, c)
	}
	return kept
}

func sameConfigurations(got *[]*ZoneLockdownConfigurationsModel, want []ZoneLockdownConfigurationsModel) bool {
	if got == nil || len(*got) != len(want) {
		return false
	}
	for i, c := range *got {
		if c == nil || !c.Target.Equal(want[i].Target) || !c.Value.Equal(want[i].Value) {
			return false
		}
	}
	return true
}

// ValidateConfig warns when configurations lists a value more than once. The
// API keeps only the first, and Read keeps the configured list so the repeat
// doesn't show as drift, so without the warning nothing says it has no effect.
func (r *ZoneLockdownResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var configurations types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("configurations"), &configurations)...)
	if resp.Diagnostics.HasError() || configurations.IsNull() || configurations.IsUnknown() {
		return
	}

	seen := make(map[string]bool, len(configurations.Elements()))
	for i, element := range configurations.Elements() {
		object, ok := element.(basetypes.ObjectValue)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		value, ok := object.Attributes()["value"].(basetypes.StringValue)
		if !ok || value.IsNull() || value.IsUnknown() {
			continue
		}
		if !seen[value.ValueString()] {
			seen[value.ValueString()] = true
			continue
		}
		resp.Diagnostics.AddAttributeWarning(
			path.Root("configurations").AtListIndex(i),
			"Repeated configuration value",
			fmt.Sprintf("The value %q is listed more than once in configurations. The Zone Lockdown API keeps only the first configuration with a given value. Terraform keeps the configured list in state so it does not show as drift, but the repeat has no effect. Remove it from the configuration.", value.ValueString()),
		)
	}
}
