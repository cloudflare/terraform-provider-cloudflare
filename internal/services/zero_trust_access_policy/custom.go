// This file is intentionally NOT code-generated.

package zero_trust_access_policy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

// keepComputedOnNoOpPlan keeps reusable and updated_at from state when the
// plan changes nothing else. The framework plans both as unknown whenever the
// proposed state differs from the prior state, even when the plan modifiers
// and ModifyPlan then bring every other attribute back to its state value.
// That plan would be an update that only waits for these two values (GH-7478).
func keepComputedOnNoOpPlan(ctx context.Context, plan *ZeroTrustAccessPolicyModel, state tfsdk.State) diag.Diagnostics {
	if plan == nil || state.Raw.IsNull() || (!plan.Reusable.IsUnknown() && !plan.UpdatedAt.IsUnknown()) {
		return nil
	}
	var prior ZeroTrustAccessPolicyModel
	diags := state.Get(ctx, &prior)
	if diags.HasError() {
		return diags
	}
	candidate := *plan
	candidate.Reusable = prior.Reusable
	candidate.UpdatedAt = prior.UpdatedAt
	planned := tfsdk.Plan{Schema: state.Schema}
	diags.Append(planned.Set(ctx, &candidate)...)
	if !diags.HasError() && planned.Raw.Equal(state.Raw) {
		*plan = candidate
	}
	return diags
}
