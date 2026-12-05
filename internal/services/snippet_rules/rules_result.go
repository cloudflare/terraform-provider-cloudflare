// This file is intentionally NOT code-generated.

package snippet_rules

import "github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"

// rulesResultEnvelope is the shape every snippet rules endpoint answers with:
// the rules are the result itself, a list (`{"result":[{"snippet_name":...}]}`),
// not an object that holds them. SnippetRulesResultEnvelope expects an object,
// so it never fills Rules, and Rules is also `no_refresh`.
type rulesResultEnvelope struct {
	Result *[]*SnippetRulesRulesModel `json:"result"`
}

// unmarshalRulesResult reads the rules of a GET response, for Read and import.
// Without it, Read kept whatever the state held and import left the rules
// empty, so a rule changed outside Terraform never showed in a plan.
func unmarshalRulesResult(raw []byte) (*[]*SnippetRulesRulesModel, error) {
	var env rulesResultEnvelope
	if err := apijson.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	return rulesOrEmpty(env.Result), nil
}

// unmarshalComputedRulesResult fills the computed attributes of the planned
// rules, such as `id` and `last_updated`, from a PUT response, for Create and
// Update. Required attributes stay as planned. Without it, apply stored every
// rule with a null `id` and `last_updated`.
//
// Response rules are matched to planned rules by position, since the plan has
// no `id` to match on. That relies on the PUT answering the rules in the order
// they were sent. If it ever didn't, the next Read would correct the state.
func unmarshalComputedRulesResult(raw []byte, planned *[]*SnippetRulesRulesModel) (*[]*SnippetRulesRulesModel, error) {
	env := rulesResultEnvelope{Result: planned}
	if err := apijson.UnmarshalComputed(raw, &env); err != nil {
		return nil, err
	}
	return rulesOrEmpty(env.Result), nil
}

// rulesOrEmpty turns a missing or null result into an empty list. The API
// answers `"result": null` when the zone has no rules, and `rules` is required,
// so the state must hold `[]` to match a configured `rules = []`.
func rulesOrEmpty(rules *[]*SnippetRulesRulesModel) *[]*SnippetRulesRulesModel {
	if rules == nil || *rules == nil {
		empty := []*SnippetRulesRulesModel{}
		return &empty
	}
	return rules
}
