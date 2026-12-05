// This file is intentionally NOT code-generated.

package zero_trust_device_default_profile

import (
	"context"
	"encoding/json"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithValidateConfig = (*ZeroTrustDeviceDefaultProfileResource)(nil)

// The API keeps one split tunnel list. A write that sends only one of include
// and exclude clears the other, even when the list sent is empty. A response
// returns include while it has entries, and exclude otherwise, never both, so
// an empty include comes back as an empty exclude.

// ValidateConfig rejects an empty include. The API stores it as an empty
// exclude, so the configuration could never match state. An empty exclude
// says the same thing and round-trips.
func (r *ZeroTrustDeviceDefaultProfileResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var include customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileIncludeModel]
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("include"), &include)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if isConfiguredSplitTunnel(include) && len(include.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("include"),
			"Empty include list",
			"The API stores an empty include list as an empty exclude list, so this configuration would never match the "+
				"profile. To send all traffic through the tunnel, set exclude = [] instead.",
		)
	}
}

// modifyPlanSplitTunnels plans the split tunnel list the configuration leaves
// out as null when the other list is configured.
//
// Without this, UseStateForUnknown carries the old list into the plan when a
// configuration swaps exclude for include. The plan then shows both lists,
// and the apply writes the stale one back to state, where it stays until the
// next refresh. On create, the unconfigured list would show as "(known after
// apply)".
func modifyPlanSplitTunnels(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var configInclude customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileIncludeModel]
	var configExclude customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileExcludeModel]
	var planInclude customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileIncludeModel]
	var planExclude customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileExcludeModel]
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("include"), &configInclude)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("exclude"), &configExclude)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("include"), &planInclude)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("exclude"), &planExclude)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An empty include fails ValidateConfig, so only a non-empty one counts.
	if isConfiguredSplitTunnel(configInclude) && len(configInclude.Elements()) > 0 && configExclude.IsNull() && !planExclude.IsNull() {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("exclude"), customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx))...)
	}
	if isConfiguredSplitTunnel(configExclude) && configInclude.IsNull() && !planInclude.IsNull() {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("include"), customfield.NullObjectList[ZeroTrustDeviceDefaultProfileIncludeModel](ctx))...)
	}
}

// marshalUpdateBody builds the PATCH body for Update. It wraps
// MarshalJSONForUpdate with two split tunnel fixes:
//
//   - The list that modifyPlanSplitTunnels planned as null stays out of the
//     body. The API rejects a null include or exclude, and sending the other
//     list clears it anyway.
//   - An empty exclude is sent when state doesn't already hold one.
//     MarshalForPatch treats an empty list and null as equal, so switching
//     from include to exclude = [] would otherwise send nothing.
func marshalUpdateBody(ctx context.Context, plan *ZeroTrustDeviceDefaultProfileModel, state *ZeroTrustDeviceDefaultProfileModel) ([]byte, error) {
	diffState := *state
	if plan.Include.IsNull() && isConfiguredSplitTunnel(plan.Exclude) {
		diffState.Include = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileIncludeModel](ctx)
	}
	if plan.Exclude.IsNull() && isConfiguredSplitTunnel(plan.Include) && len(plan.Include.Elements()) > 0 {
		diffState.Exclude = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)
	}
	body, err := plan.MarshalJSONForUpdate(diffState)
	if err != nil {
		return nil, err
	}

	emptyExclude := isConfiguredSplitTunnel(plan.Exclude) && len(plan.Exclude.Elements()) == 0
	stateHasEmptyExclude := isConfiguredSplitTunnel(state.Exclude) && len(state.Exclude.Elements()) == 0 && state.Include.IsNull()
	if !emptyExclude || stateHasEmptyExclude {
		return body, nil
	}
	fields := make(map[string]json.RawMessage)
	if len(body) > 0 {
		if err := json.Unmarshal(body, &fields); err != nil {
			return nil, err
		}
	}
	fields["exclude"] = json.RawMessage("[]")
	return json.Marshal(fields)
}

func isConfiguredSplitTunnel[T any](list customfield.NestedObjectList[T]) bool {
	return !list.IsNull() && !list.IsUnknown()
}
