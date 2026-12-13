// This file is intentionally NOT code-generated.

package bot_management

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// unknownAITrainingOnProtectionChange marks ai_training unknown in the plan
// when ai_bots_protection changes and the configuration leaves ai_training
// unset.
//
// The API derives the ai_training it reports from ai_bots_protection: a zone
// whose stored ai_training is "disabled" reports "disallow" while
// ai_bots_protection is "block" or "only_on_ad_pages", and "disabled"
// otherwise. ai_training is Optional+Computed and keeps its prior state value
// in the plan, so without this, turning blocking on or off fails with an
// inconsistent result on ai_training. ai_user and aisearch are reported as
// stored, so they keep their prior value.
func unknownAITrainingOnProtectionChange(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var configured, planned, prior types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("ai_training"), &configured)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("ai_bots_protection"), &planned)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("ai_bots_protection"), &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !configured.IsNull() || planned.Equal(prior) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("ai_training"), types.StringUnknown())...)
}

// omitUnconfiguredAICrawlerPolicies drops ai_training, ai_user and aisearch
// from a write unless the configuration sets them.
//
// The three attributes are Optional+Computed and keep their prior state value
// in the plan, so without this every update re-sends the values from the last
// response. The API treats any ai_training in a write as a switch to the
// per-category AI crawler policies and resets ai_bots_protection to
// "disabled", even when the same request sends ai_bots_protection = "block".
// Sending only what the user configured leaves those settings unchanged on the
// zone, and the response still refreshes them into state.
func omitUnconfiguredAICrawlerPolicies(ctx context.Context, config tfsdk.Config, api *BotManagementAPIModel) diag.Diagnostics {
	var diags diag.Diagnostics
	fields := []struct {
		attribute string
		target    **string
	}{
		{"ai_training", &api.AITraining},
		{"ai_user", &api.AIUser},
		{"aisearch", &api.AISearch},
	}
	for _, field := range fields {
		var configured types.String
		diags.Append(config.GetAttribute(ctx, path.Root(field.attribute), &configured)...)
		if diags.HasError() {
			return diags
		}
		if configured.IsNull() || configured.IsUnknown() {
			*field.target = nil
		}
	}
	return diags
}
