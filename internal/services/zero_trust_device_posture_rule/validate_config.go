package zero_trust_device_posture_rule

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithValidateConfig = (*ZeroTrustDevicePostureRuleResource)(nil)

// ignoredAccessRuleAttributes are the configurable attributes the API ignores
// for gateway, warp and tanium rules. Access (cloudflare/ea/edgeauth) stores
// these rules with no description, schedule, expiration, input or match.
var ignoredAccessRuleAttributes = []string{"description", "expiration", "input", "match", "schedule"}

// ValidateConfig warns when a gateway, warp or tanium rule sets an attribute
// the API ignores for that type. Read keeps the configured value so it doesn't
// show as drift, so without the warning nothing says the setting has no effect.
func (r *ZeroTrustDevicePostureRuleResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var ruleType types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("type"), &ruleType)...)
	if resp.Diagnostics.HasError() || ruleType.IsNull() || ruleType.IsUnknown() {
		return
	}
	if !isAccessRuleType(ruleType.ValueString()) {
		return
	}

	for _, name := range ignoredAccessRuleAttributes {
		var value attr.Value
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(name), &value)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if value == nil || value.IsNull() {
			continue
		}
		resp.Diagnostics.AddAttributeWarning(
			path.Root(name),
			"Attribute has no effect for this rule type",
			fmt.Sprintf("The API ignores %[2]q for device posture rules of type %[1]q. Terraform keeps the configured value in state so it does not show as drift, but it has no effect. Remove it from the configuration.", ruleType.ValueString(), name),
		)
	}
}
