package r2_bucket_event_notification

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// normalizeRules maps the "" the API returns for an unset prefix, suffix or
// description back to null, unless the prior value at that index was "".
func normalizeRules(rules, prior *[]*R2BucketEventNotificationRulesModel) {
	if rules == nil {
		return
	}
	for i, rule := range *rules {
		if rule == nil {
			continue
		}
		priorRule := &R2BucketEventNotificationRulesModel{}
		if prior != nil && i < len(*prior) && (*prior)[i] != nil {
			priorRule = (*prior)[i]
		}
		rule.Prefix = emptyToNull(rule.Prefix, priorRule.Prefix)
		rule.Suffix = emptyToNull(rule.Suffix, priorRule.Suffix)
		rule.Description = emptyToNull(rule.Description, priorRule.Description)
	}
}

func emptyToNull(value, prior types.String) types.String {
	if value.IsNull() || value.IsUnknown() || value.ValueString() != "" {
		return value
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
		return value
	}
	return types.StringNull()
}

// normalizeReadResult fixes up a GET result against the prior state, so a
// refresh of an unchanged notification produces an empty plan.
func (r *R2BucketEventNotificationResource) normalizeReadResult(ctx context.Context, state tfsdk.State, data *R2BucketEventNotificationModel) diag.Diagnostics {
	var prior *R2BucketEventNotificationModel
	diags := state.Get(ctx, &prior)
	if diags.HasError() {
		return diags
	}
	normalizeRules(data.Rules, prior.Rules)
	diags.Append(r.readQueueName(ctx, data, prior.QueueName)...)
	return diags
}

// readQueueName fills queue_name from the bucket's configuration list when the
// single-queue GET did not return it. That GET returns only the queue ID.
// The name is informational, so a failed call or a missing queue keeps the
// prior value (null when there is none or it is unknown, as after Create)
// instead of failing the operation.
func (r *R2BucketEventNotificationResource) readQueueName(ctx context.Context, data *R2BucketEventNotificationModel, prior types.String) diag.Diagnostics {
	var diags diag.Diagnostics
	if data.QueueName.ValueString() != "" {
		return diags
	}
	data.QueueName = prior
	if data.QueueName.IsUnknown() {
		data.QueueName = types.StringNull()
	}
	res, err := r.client.R2.Buckets.EventNotifications.List(
		ctx,
		data.BucketName.ValueString(),
		r2.BucketEventNotificationListParams{
			AccountID: cloudflare.F(data.AccountID.ValueString()),
		},
		option.WithHeader(consts.R2JurisdictionHTTPHeaderName, data.Jurisdiction.ValueString()),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		diags.AddWarning("failed to read queue name", fmt.Sprintf("Listing the bucket's event notification configuration failed, so queue_name was not refreshed: %s", err))
		return diags
	}
	for _, queue := range res.Queues {
		if queue.QueueName != "" && normalizeQueueID(queue.QueueID) == normalizeQueueID(data.QueueID.ValueString()) {
			data.QueueName = types.StringValue(queue.QueueName)
			break
		}
	}
	return diags
}

func normalizeQueueID(id string) string {
	return strings.ToLower(strings.ReplaceAll(id, "-", ""))
}

// String comaprison function that treats empty strings as equal to null
func stringEqualNullOrEmpty(s1, s2 types.String) bool {
	if s1.Equal(s2) {
		return true
	}

	if s1.IsNull() && s2.Equal(basetypes.NewStringValue("")) {
		return true
	}
	if s2.IsNull() && s1.Equal(basetypes.NewStringValue("")) {
		return true
	}

	return false
}

// actionsEqual does an order-independent comparison of 2 actions arrays
func actionsEqual(a1, a2 *[]types.String) bool {
	if a1 == a2 {
		return true
	}
	if a1 == nil || a2 == nil {
		return false
	}

	// Check lengths
	if len(*a1) != len(*a2) {
		return false
	}

	counts1 := make(map[string]int)
	for _, action := range *a1 {
		counts1[action.ValueString()]++
	}

	counts2 := make(map[string]int)
	for _, action := range *a2 {
		counts2[action.ValueString()]++
	}

	if len(counts1) != len(counts2) {
		return false
	}

	for action, count := range counts1 {
		if counts2[action] != count {
			return false
		}
	}

	return true
}

// RulesEqual compares two Rules arrays for equality
func RulesEqual(planRules, stateRules *[]*R2BucketEventNotificationRulesModel) bool {
	if planRules == stateRules {
		return true
	}
	if planRules == nil || stateRules == nil {
		return false
	}

	if len(*planRules) != len(*stateRules) {
		return false
	}

	// Compare each rule element by element
	for i := range *planRules {
		rule1 := (*planRules)[i]
		rule2 := (*stateRules)[i]

		if !rule1.Equal(*rule2) {
			return false
		}
	}

	return true
}
