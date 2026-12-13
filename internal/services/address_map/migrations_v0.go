// This file is intentionally NOT code-generated.

package address_map

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// upgradeStateFromV0 upgrades schema version 0 state, which three providers wrote
// in different shapes:
//   - v4 (SDKv2): ips as [{"ip": ...}], memberships with can_delete, no
//     created_at or modified_at, and "" for an unset description or default_sni.
//   - v5 up to 5.10: the current attributes, but memberships also carried
//     can_delete and created_at.
//   - v5 from 5.11 until the version bump: the current shape.
//
// It's registered with no PriorSchema, because no single schema decodes all
// three. It rewrites the raw JSON instead: ips objects are flattened to strings,
// attributes the current schema doesn't have are dropped, and v4's empty strings
// become null.
func upgradeStateFromV0(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	if req.RawState == nil || req.RawState.JSON == nil {
		resp.Diagnostics.AddError("Unable to upgrade cloudflare_address_map state", "The prior state has no JSON representation.")
		return
	}

	upgraded, err := upgradeRawStateFromV0(req.RawState.JSON)
	if err != nil {
		resp.Diagnostics.AddError("Unable to upgrade cloudflare_address_map state", err.Error())
		return
	}

	raw := tfprotov6.RawState{JSON: upgraded}
	value, err := raw.UnmarshalWithOpts(resp.State.Schema.Type().TerraformType(ctx), tfprotov6.UnmarshalOpts{
		ValueFromJSONOpts: tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true},
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to upgrade cloudflare_address_map state", err.Error())
		return
	}
	resp.State.Raw = value
}

func upgradeRawStateFromV0(stateJSON []byte) ([]byte, error) {
	var state map[string]json.RawMessage
	if err := json.Unmarshal(stateJSON, &state); err != nil {
		return nil, err
	}

	if rawIPs, ok := state["ips"]; ok {
		ips, err := flattenV0IPs(rawIPs)
		if err != nil {
			return nil, err
		}
		state["ips"] = ips
	}

	// Only v4 state lacks created_at: every v5 version writes it, null or not.
	if _, isV5 := state["created_at"]; !isV5 {
		for _, attr := range []string{"description", "default_sni"} {
			if string(state[attr]) == `""` {
				state[attr] = json.RawMessage("null")
			}
		}
	}

	return json.Marshal(state)
}

// flattenV0IPs turns v4's [{"ip": "192.0.2.1"}] into ["192.0.2.1"], and leaves v5's
// list of strings, or null, as it is.
func flattenV0IPs(raw json.RawMessage) (json.RawMessage, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil || items == nil {
		return raw, nil
	}
	ips := make([]string, 0, len(items))
	for _, item := range items {
		var ip string
		if err := json.Unmarshal(item, &ip); err == nil {
			ips = append(ips, ip)
			continue
		}
		var obj struct {
			IP string `json:"ip"`
		}
		if err := json.Unmarshal(item, &obj); err != nil {
			return nil, err
		}
		ips = append(ips, obj.IP)
	}
	return json.Marshal(ips)
}
