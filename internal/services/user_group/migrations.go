// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package user_group

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var _ resource.ResourceWithUpgradeState = (*UserGroupResource)(nil)

func (r *UserGroupResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0:   {StateUpgrader: upgradeResourceGroups}, // v5.19.1 used the default schema version.
		500: {StateUpgrader: upgradeResourceGroups},
	}
}

// Versions 0 and 500 stored resource_groups as a list of ID references.
// Preserve list order and other attributes when converting it to a JSON string.
func upgradeResourceGroups(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	upgraded, err := upgradeResourceGroupsJSON(req.RawState.JSON)
	if err != nil {
		resp.Diagnostics.AddError("Unable to upgrade user group state", err.Error())
		return
	}
	raw := tfprotov6.RawState{JSON: upgraded}
	value, err := raw.Unmarshal(ResourceSchema(ctx).Type().TerraformType(ctx))
	if err != nil {
		resp.Diagnostics.AddError("Unable to decode upgraded user group state", err.Error())
		return
	}
	resp.State.Raw = value
}

func upgradeResourceGroupsJSON(data []byte) ([]byte, error) {
	var state map[string]json.RawMessage
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	if _, ok := state["policies"]; !ok {
		return data, nil
	}
	var policies []map[string]json.RawMessage
	if err := json.Unmarshal(state["policies"], &policies); err != nil {
		return nil, err
	}
	for i, policy := range policies {
		groups, ok := policy["resource_groups"]
		if !ok || string(groups) == "null" {
			continue
		}
		var refs []groupRef
		if err := json.Unmarshal(groups, &refs); err != nil {
			return nil, fmt.Errorf("policies[%d].resource_groups: %w", i, err)
		}
		encoded, err := json.Marshal(policyJSON(refs))
		if err != nil {
			return nil, err
		}
		policy["resource_groups"] = encoded
	}
	encoded, err := json.Marshal(policies)
	if err != nil {
		return nil, err
	}
	state["policies"] = encoded
	return json.Marshal(state)
}
