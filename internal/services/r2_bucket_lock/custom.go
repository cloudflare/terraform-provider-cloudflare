// This file is intentionally NOT code-generated.

package r2_bucket_lock

import (
	"sort"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
)

// The R2 API returns a bucket's lock rules sorted by id, whatever order they
// were sent in. rules is an ordered list, so a configuration that lists them
// in any other order would plan a change on every run. Each rule is keyed by
// its id, so the order has no meaning. The functions below unmarshal the
// response, then put the rules back in the order of the prior state or plan
// already in env.

// unmarshalKeepingRuleOrder is apijson.Unmarshal followed by reorderRulesByID.
func unmarshalKeepingRuleOrder(data []byte, env *R2BucketLockResultEnvelope) error {
	prior := ruleIDs(env.Result.Rules)
	if err := apijson.Unmarshal(data, env); err != nil {
		return err
	}
	reorderRulesByID(env.Result.Rules, prior)
	return nil
}

// unmarshalComputedKeepingRuleOrder is apijson.UnmarshalComputed followed by
// reorderRulesByID.
func unmarshalComputedKeepingRuleOrder(data []byte, env *R2BucketLockResultEnvelope) error {
	prior := ruleIDs(env.Result.Rules)
	if err := apijson.UnmarshalComputed(data, env); err != nil {
		return err
	}
	reorderRulesByID(env.Result.Rules, prior)
	return nil
}

func ruleIDs(rules *[]*R2BucketLockRulesModel) []string {
	if rules == nil {
		return nil
	}
	ids := make([]string, 0, len(*rules))
	for _, rule := range *rules {
		if id, ok := ruleID(rule); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func ruleID(rule *R2BucketLockRulesModel) (string, bool) {
	if rule == nil || rule.ID.IsNull() || rule.ID.IsUnknown() {
		return "", false
	}
	return rule.ID.ValueString(), true
}

// reorderRulesByID sorts rules into the order of prior, matching by id. Rules
// whose id isn't in prior go after the rest, in the order the API returned
// them.
func reorderRulesByID(rules *[]*R2BucketLockRulesModel, prior []string) {
	if rules == nil || len(prior) == 0 {
		return
	}
	position := make(map[string]int, len(prior))
	for i, id := range prior {
		if _, ok := position[id]; !ok {
			position[id] = i
		}
	}
	rank := func(rule *R2BucketLockRulesModel) int {
		if id, ok := ruleID(rule); ok {
			if i, ok := position[id]; ok {
				return i
			}
		}
		return len(prior)
	}
	sort.SliceStable(*rules, func(i, j int) bool {
		return rank((*rules)[i]) < rank((*rules)[j])
	})
}
