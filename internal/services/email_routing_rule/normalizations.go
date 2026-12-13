// This file is intentionally NOT code-generated.

package email_routing_rule

import "github.com/hashicorp/terraform-plugin-framework/types"

// normalizeReadName keeps an unset name null on refresh. The Email Routing API
// always returns "name", as "" for a rule without one, so a config that omits
// name would otherwise plan an update on every run.
func normalizeReadName(data, state *EmailRoutingRuleModel) {
	if data.Name.ValueString() == "" && state.Name.IsNull() {
		data.Name = types.StringNull()
	}
}
