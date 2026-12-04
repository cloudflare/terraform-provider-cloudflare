// This file is intentionally NOT code-generated.

package notification_policy

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// snapshotMechanisms copies the mechanisms before a refresh decodes onto them.
func snapshotMechanisms(m *NotificationPolicyMechanismsModel) NotificationPolicyMechanismsModel {
	if m == nil {
		return NotificationPolicyMechanismsModel{}
	}
	return *m
}

// The alerts API leaves a mechanism with no integrations out of the policy, so
// a configured empty set reads back as null. Keep the empty set from the prior
// state when the API omits it.
func keepEmptyMechanisms(prior NotificationPolicyMechanismsModel, m *NotificationPolicyMechanismsModel) {
	if m == nil {
		return
	}
	keepEmptySet(&m.Email, prior.Email)
	keepEmptySet(&m.Pagerduty, prior.Pagerduty)
	keepEmptySet(&m.Webhooks, prior.Webhooks)
}

func keepEmptySet[T any](value *customfield.NestedObjectSet[T], prior customfield.NestedObjectSet[T]) {
	if value.IsNull() && !prior.IsNull() && !prior.IsUnknown() && len(prior.Elements()) == 0 {
		*value = prior
	}
}

// keepEmptyDescription keeps a configured description = "" through a refresh.
// The alerts API leaves an empty description out of the policy, so the refresh
// decodes it as null, and a config of "" would plan an update on every run.
// Only a null is replaced, so a description set outside Terraform still shows
// as drift.
func keepEmptyDescription(description *types.String, prior types.String) {
	if description.IsNull() && !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
		*description = prior
	}
}

// keepEmptyFilters keeps a configured filters = {} through a refresh. The
// alerts API leaves empty filters out of the policy, so the refresh decodes
// them as null. Since filters is Optional+Computed, a config of {} against a
// null state then marks the computed execution_interval unknown and plans an
// update on every run. Only an all-null prior object is kept, so filters
// removed outside Terraform still show as drift.
func keepEmptyFilters(filters *customfield.NestedObject[NotificationPolicyFiltersModel], prior customfield.NestedObject[NotificationPolicyFiltersModel]) {
	if !filters.IsNull() || prior.IsNull() || prior.IsUnknown() {
		return
	}
	for _, v := range prior.Attributes() {
		if !v.IsNull() {
			return
		}
	}
	*filters = prior
}
