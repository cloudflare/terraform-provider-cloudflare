// This file is intentionally NOT code-generated.

package workers_script

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/workers_script/migration/v500"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// upgradeFromV0WithOutboundParams wraps v500.UpgradeFromV0 for state at
// version 0. V5 state from before the run_worker_first change can hold
// outbound params as strings, which the union prior schema, built from the
// current schema, can't decode. So the upgrader takes the raw state, converts
// the params, decodes it against the union schema the way the framework
// would, and hands it to v500.UpgradeFromV0. V4 state has no bindings
// attribute, so the conversion leaves it unchanged.
func upgradeFromV0WithOutboundParams(unionSchema *schema.Schema) func(context.Context, resource.UpgradeStateRequest, *resource.UpgradeStateResponse) {
	return func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
		if req.RawState == nil || req.RawState.JSON == nil {
			resp.Diagnostics.AddError("Unable to upgrade workers_script state", "The prior state has no JSON data.")
			return
		}

		converted, _, err := convertOutboundParamsJSON(req.RawState.JSON)
		if err != nil {
			resp.Diagnostics.AddError("Unable to upgrade workers_script state", err.Error())
			return
		}

		raw, err := tftypes.ValueFromJSONWithOpts(converted, unionSchema.Type().TerraformType(ctx), tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
		if err != nil {
			resp.Diagnostics.AddError("Unable to upgrade workers_script state", err.Error())
			return
		}

		v500.UpgradeFromV0(ctx, resource.UpgradeStateRequest{
			RawState: req.RawState,
			State:    &tfsdk.State{Schema: *unionSchema, Raw: raw},
		}, resp)
	}
}

// upgradeOutboundParams upgrades v5 state stored at version 1, 2 or 500 to the
// current version. Up to version 500, bindings[].outbound.params was a list
// of strings. The API takes a list of {name} objects, so each string becomes
// {name = "<string>"}.
//
// The upgrader works on the raw state JSON and changes nothing else, so every
// other attribute keeps its stored value. It is decoded against the current
// schema the way the framework decodes state that needs no upgrade: attributes
// the schema no longer has are dropped, and new ones, such as
// outbound.worker.entrypoint, are null.
func upgradeOutboundParams(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	if req.RawState == nil || req.RawState.JSON == nil {
		resp.Diagnostics.AddError("Unable to upgrade workers_script state", "The prior state has no JSON data.")
		return
	}

	upgraded, converted, err := convertOutboundParamsJSON(req.RawState.JSON)
	if err != nil {
		resp.Diagnostics.AddError("Unable to upgrade workers_script state", err.Error())
		return
	}

	targetSchema := ResourceSchema(ctx)
	value, err := tftypes.ValueFromJSONWithOpts(upgraded, targetSchema.Type().TerraformType(ctx), tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
	if err != nil {
		resp.Diagnostics.AddError("Unable to upgrade workers_script state", err.Error())
		return
	}

	tflog.Info(ctx, "Upgraded workers_script state", map[string]any{"outbound_params_converted": converted})
	resp.State.Schema = targetSchema
	resp.State.Raw = value
}

// convertOutboundParamsJSON rewrites each string in bindings[].outbound.params
// as a {"name": "<string>"} object and returns how many it converted. Objects
// and nulls are left as they are, so converting twice changes nothing.
func convertOutboundParamsJSON(raw []byte) ([]byte, int, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var state map[string]any
	if err := decoder.Decode(&state); err != nil {
		return nil, 0, fmt.Errorf("decoding prior state: %w", err)
	}

	converted := 0
	bindings, _ := state["bindings"].([]any)
	for _, binding := range bindings {
		b, _ := binding.(map[string]any)
		outbound, _ := b["outbound"].(map[string]any)
		params, _ := outbound["params"].([]any)
		for i, param := range params {
			if name, ok := param.(string); ok {
				params[i] = map[string]any{"name": name}
				converted++
			}
		}
	}
	if converted == 0 {
		return raw, 0, nil
	}

	upgraded, err := json.Marshal(state)
	if err != nil {
		return nil, 0, fmt.Errorf("encoding upgraded state: %w", err)
	}
	return upgraded, converted, nil
}
