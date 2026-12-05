package utils

import (
	"context"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// UseStateIfNothingConfigurableChanged sets the plan to the prior state when
// every configurable top-level attribute and block is planned equal to state.
// The framework marks computed attributes unknown whenever the proposed plan
// differs from state, even if a plan modifier later restores the configurable
// values. For resources without an Update this leaves a no-op update in the plan.
//
// writeOnly names attributes the API never returns, such as a private key,
// which import leaves null in state. A configured value for one that is null
// in state is kept in the plan and does not count as a change. Update stores
// it with StoreWriteOnlyFromPlan.
func UseStateIfNothingConfigurableChanged(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, writeOnly ...string) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var names []string
	for name, a := range req.Plan.Schema.GetAttributes() {
		if a.IsRequired() || a.IsOptional() {
			names = append(names, name)
		}
	}
	for name := range req.Plan.Schema.GetBlocks() {
		names = append(names, name)
	}

	adopted := map[string]attr.Value{}
	for _, name := range names {
		var planned, prior attr.Value
		resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root(name), &planned)...)
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(name), &prior)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if planned.Equal(prior) {
			continue
		}
		if slices.Contains(writeOnly, name) && prior.IsNull() {
			adopted[name] = planned
			continue
		}
		return
	}

	resp.Plan.Raw = req.State.Raw.Copy()
	for name, v := range adopted {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(name), v)...)
	}
}

// StoreWriteOnlyFromPlan copies the named write-only attributes from the plan
// into the new state when the prior state has them null, without an API call.
// The framework starts the new state from the prior state.
func StoreWriteOnlyFromPlan(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse, writeOnly ...string) {
	for _, name := range writeOnly {
		var planned, prior attr.Value
		resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(name), &planned)...)
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(name), &prior)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if prior.IsNull() {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), planned)...)
		}
	}
}

// RequiresReplaceUnlessStateNull returns a plan modifier that requires
// replacement when the value changes, unless state has it null. Use it for
// write-only attributes, which import leaves null.
func RequiresReplaceUnlessStateNull() planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull()
		},
		"If the value of this attribute changes, Terraform will destroy and recreate the resource.",
		"If the value of this attribute changes, Terraform will destroy and recreate the resource.",
	)
}

// PrivateStateReader reads a resource's private state. The framework's
// private state type is internal, so it is passed through this interface.
type PrivateStateReader interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

// HasPrivateStateKey reports whether private holds a value at key. A nil
// private state holds none.
func HasPrivateStateKey(ctx context.Context, private PrivateStateReader, key string) bool {
	if private == nil {
		return false
	}
	value, _ := private.GetKey(ctx, key)
	return value != nil
}

// RequiresReplaceUnlessImportedNull returns a plan modifier that requires
// replacement when the value changes, unless state has it null and the
// resource's private state holds importedKey. Use it for an optional
// write-only attribute whose ImportState sets importedKey: import leaves the
// attribute null, and a configured value is then stored without an API call.
// A null value on a resource created without one still replaces it, so the
// API receives the new value.
func RequiresReplaceUnlessImportedNull(importedKey string) planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull() || !HasPrivateStateKey(ctx, req.Private, importedKey)
		},
		"If the value of this attribute changes, Terraform will destroy and recreate the resource.",
		"If the value of this attribute changes, Terraform will destroy and recreate the resource.",
	)
}
