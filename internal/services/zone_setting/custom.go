package zone_setting

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Zone settings take a merge patch of value, except these. Their edit
// handlers reset keys left out of value instead of keeping them, so they need
// the whole planned value.
//
//   - aegis (cache-rule-api): a value without enabled is treated as
//     enabled=true, and the setting is enabled. Remove once cache-rule-api
//     keeps keys left out of value.
//
// automatic_platform_optimization used to be here: speed-worker-config reset
// enabled, cf, wordpress and wp_plugin when they were left out. Its PATCH
// keeps stored keys since speed-worker-config !896 (deployed 2026-11-10).
var fullValueSettings = map[string]struct{}{
	"aegis": {},
}

func marshalJSONForUpdate(plan ZoneSettingModel, state ZoneSettingModel) ([]byte, error) {
	if _, ok := fullValueSettings[plan.SettingID.ValueString()]; ok {
		return apijson.MarshalForUpdate(plan, state)
	}
	return apijson.MarshalForPatch(plan, state)
}

// modifyPlanCustom runs at the end of the generated ModifyPlan.
func (r *ZoneSettingResource) modifyPlanCustom(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var plan, state ZoneSettingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if keepDisabledAegis(plan, state) {
		// Plan the prior state as a whole: the framework has already marked
		// the computed attributes unknown because value differed.
		resp.Diagnostics.Append(resp.Plan.Set(ctx, &state)...)
	}
}

// keepDisabledAegis reports whether a planned update to aegis has nothing to
// send. The API deletes the pool rule when aegis is turned off, so GET returns
// {"enabled": false} with no pool_id. A config that keeps pool_id while
// enabled = false would otherwise plan an update on every run.
func keepDisabledAegis(plan, state ZoneSettingModel) bool {
	if plan.SettingID.ValueString() != "aegis" || !plan.ZoneID.Equal(state.ZoneID) {
		return false
	}
	// The top-level enabled is unknown when unconfigured; a configured value
	// that differs from state is a real change.
	if !plan.Enabled.IsUnknown() && !plan.Enabled.Equal(state.Enabled) {
		return false
	}
	return aegisDisabled(plan.Value) && aegisDisabled(state.Value)
}

func aegisDisabled(v customfield.NormalizedDynamicValue) bool {
	if v.IsNull() || v.IsUnknown() || v.IsUnderlyingValueNull() || v.IsUnderlyingValueUnknown() {
		return false
	}
	obj, ok := v.UnderlyingValue().(types.Object)
	if !ok {
		return false
	}
	enabled, ok := obj.Attributes()["enabled"].(types.Bool)
	return ok && !enabled.IsNull() && !enabled.IsUnknown() && !enabled.ValueBool()
}
