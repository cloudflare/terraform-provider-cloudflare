// This file is intentionally NOT code-generated.

package worker_version

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// placementKey is a placement reduced to what the API stores: a mode and at
// most one target.
type placementKey struct {
	mode   string
	kind   string
	target string
}

type placementField struct {
	kind  string
	value types.String
}

// canonicalPlacement reduces either placement form to a placementKey. The
// API reads targeted placement back in short form ({"region": ...},
// {"hostname": ...} or {"host": ...}) with no mode and no target list, so
// both forms must reduce to the same key. Field precedence follows the
// service's Placement.UnmarshalJSON. ok is false when the placement has
// unknown values or more than one target.
func canonicalPlacement(p *WorkerVersionPlacementModel) (placementKey, bool) {
	if p == nil {
		return placementKey{}, true
	}
	shortForm := []placementField{
		{kind: "region", value: p.Region},
		{kind: "hostname", value: p.Hostname},
		{kind: "host", value: p.Host},
	}
	for _, f := range append(shortForm, placementField{kind: "mode", value: p.Mode}) {
		if f.value.IsUnknown() {
			return placementKey{}, false
		}
	}
	for _, f := range shortForm {
		if !f.value.IsNull() {
			return placementKey{mode: "targeted", kind: f.kind, target: f.value.ValueString()}, true
		}
	}
	if p.Target != nil && len(*p.Target) > 0 {
		t := (*p.Target)[0]
		if len(*p.Target) > 1 || t == nil {
			return placementKey{}, false
		}
		for _, f := range []placementField{
			{kind: "host", value: t.Host},
			{kind: "hostname", value: t.Hostname},
			{kind: "region", value: t.Region},
		} {
			if f.value.IsUnknown() {
				return placementKey{}, false
			}
			if !f.value.IsNull() {
				return placementKey{mode: "targeted", kind: f.kind, target: f.value.ValueString()}, true
			}
		}
		return placementKey{}, false
	}
	return placementKey{mode: strings.ToLower(p.Mode.ValueString())}, true
}

func placementsEqual(a, b *WorkerVersionPlacementModel) bool {
	ka, okA := canonicalPlacement(a)
	kb, okB := canonicalPlacement(b)
	return okA && okB && ka == kb
}

// KeepEquivalentPlacement returns prior when it describes the same placement
// as refreshed, so a config in the long form (mode = "targeted" with a
// target list) doesn't drift to the short form the API returns.
func KeepEquivalentPlacement(prior, refreshed *WorkerVersionPlacementModel) *WorkerVersionPlacementModel {
	if placementsEqual(prior, refreshed) {
		return prior
	}
	return refreshed
}

// RequiresReplaceIfPlacementChanged requires replacement unless the planned
// placement describes the same placement as state, such as the long form in
// config against the short form an import reads from the API. Update then
// writes the planned form to state.
func RequiresReplaceIfPlacementChanged() planmodifier.Object {
	description := "Requires replacement unless the planned placement is equivalent to the one in state."
	return objectplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
			// An unknown value anywhere in placement, such as
			// target = module.x.targets, can't be decoded into the model or
			// compared. Replace, as RequiresReplace does.
			if !fullyKnown(ctx, req.PlanValue) || !fullyKnown(ctx, req.StateValue) {
				resp.RequiresReplace = true
				return
			}
			var state, plan *WorkerVersionPlacementModel
			var diags diag.Diagnostics
			diags.Append(req.State.GetAttribute(ctx, req.Path, &state)...)
			diags.Append(req.Plan.GetAttribute(ctx, req.Path, &plan)...)
			if diags.HasError() {
				resp.RequiresReplace = true
				return
			}
			resp.RequiresReplace = !placementsEqual(state, plan)
		},
		description,
		description,
	)
}

func fullyKnown(ctx context.Context, v types.Object) bool {
	tv, err := v.ToTerraformValue(ctx)
	return err == nil && tv.IsFullyKnown()
}
