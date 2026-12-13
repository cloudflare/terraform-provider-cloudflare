// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package flagship_flag

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var _ resource.ResourceWithUpgradeState = (*FlagshipFlagResource)(nil)

// UpgradeState upgrades state written by earlier schema versions.
//
//   - 500: v5.29.x and earlier stored `variations` as map(string). It is now a
//     dynamic value, and Terraform stores dynamic values with their type, so the
//     old plain JSON object no longer decodes ("invalid key ... in
//     dynamically-typed value"). Wrap it as a map(string) dynamic value; the
//     next refresh replaces it with the API's typed value.
func (r *FlagshipFlagResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		500: {StateUpgrader: upgradeFromV500},
	}
}

func upgradeFromV500(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	if req.RawState == nil || req.RawState.JSON == nil {
		resp.Diagnostics.AddError("Unable to upgrade cloudflare_flagship_flag state", "Prior state is missing or not JSON.")
		return
	}

	upgraded, err := upgradeV500StateJSON(req.RawState.JSON)
	if err != nil {
		resp.Diagnostics.AddError("Unable to upgrade cloudflare_flagship_flag state", err.Error())
		return
	}

	schema := ResourceSchema(ctx)
	value, err := (&tfprotov6.RawState{JSON: upgraded}).Unmarshal(schema.Type().TerraformType(ctx))
	if err != nil {
		resp.Diagnostics.AddError("Unable to upgrade cloudflare_flagship_flag state", err.Error())
		return
	}
	resp.State.Raw = value
}

// upgradeV500StateJSON rewrites `variations` from a map(string) JSON object
// into Terraform's JSON encoding of a dynamic value: {"value": ..., "type": ...}.
func upgradeV500StateJSON(raw []byte) ([]byte, error) {
	var state map[string]json.RawMessage
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, err
	}

	if v, ok := state["variations"]; ok && string(v) != "null" {
		var variations map[string]*string
		if err := json.Unmarshal(v, &variations); err != nil {
			return nil, err
		}
		wrapped, err := json.Marshal(map[string]any{
			"value": variations,
			"type":  []any{"map", "string"},
		})
		if err != nil {
			return nil, err
		}
		state["variations"] = wrapped
	}

	return json.Marshal(state)
}
