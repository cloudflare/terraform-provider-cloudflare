package r2_bucket_lock

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func rulesWithIDs(ids ...string) *[]*R2BucketLockRulesModel {
	rules := make([]*R2BucketLockRulesModel, 0, len(ids))
	for _, id := range ids {
		rules = append(rules, &R2BucketLockRulesModel{ID: types.StringValue(id)})
	}
	return &rules
}

func TestReorderRulesByID(t *testing.T) {
	tests := []struct {
		name  string
		api   []string
		prior []string
		want  []string
	}{
		{name: "matches prior order", api: []string{"a", "b", "c"}, prior: []string{"c", "a", "b"}, want: []string{"c", "a", "b"}},
		{name: "unknown ids go last in API order", api: []string{"a", "b", "x", "y"}, prior: []string{"b", "a"}, want: []string{"b", "a", "x", "y"}},
		{name: "ids missing from the API are skipped", api: []string{"a", "c"}, prior: []string{"c", "b", "a"}, want: []string{"c", "a"}},
		{name: "no prior order keeps API order", api: []string{"a", "b"}, prior: nil, want: []string{"a", "b"}},
		{name: "duplicate prior ids use the first", api: []string{"a", "b"}, prior: []string{"b", "a", "b"}, want: []string{"b", "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rules := rulesWithIDs(tt.api...)
			reorderRulesByID(rules, tt.prior)
			got := ruleIDs(rules)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("order = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnmarshalKeepingRuleOrder(t *testing.T) {
	env := R2BucketLockResultEnvelope{R2BucketLockModel{Rules: rulesWithIDs("lock-snapshots", "lock-data")}}
	response := `{"result":{"rules":[` +
		`{"id":"lock-data","enabled":true,"prefix":"data/","condition":{"type":"Indefinite"}},` +
		`{"id":"lock-snapshots","enabled":false,"prefix":"snapshots/","condition":{"type":"Age","maxAgeSeconds":60}}]}}`
	if err := unmarshalKeepingRuleOrder([]byte(response), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got, want := ruleIDs(env.Result.Rules), []string{"lock-snapshots", "lock-data"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	first := (*env.Result.Rules)[0]
	if first.Enabled.ValueBool() || first.Prefix.ValueString() != "snapshots/" || first.Condition.MaxAgeSeconds.ValueInt64() != 60 {
		t.Errorf("rule fields moved with the wrong id: %+v %+v", first, first.Condition)
	}
}

func TestUnmarshalComputedKeepingRuleOrder(t *testing.T) {
	planned := rulesWithIDs("lock-snapshots", "lock-data")
	(*planned)[0].Prefix = types.StringValue("snapshots/")
	(*planned)[1].Prefix = types.StringValue("data/")

	// The PUT response has no rules today, so the planned rules stay as they are.
	env := R2BucketLockResultEnvelope{R2BucketLockModel{Rules: planned}}
	if err := unmarshalComputedKeepingRuleOrder([]byte(`{"result":{}}`), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got, want := ruleIDs(env.Result.Rules), []string{"lock-snapshots", "lock-data"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("empty response: order = %v, want %v", got, want)
	}

	// If it ever returns rules, sorted by id, they keep the planned order.
	env = R2BucketLockResultEnvelope{R2BucketLockModel{Rules: rulesWithIDs("lock-snapshots", "lock-data")}}
	response := `{"result":{"rules":[` +
		`{"id":"lock-data","enabled":true,"prefix":"data/","condition":{"type":"Indefinite"}},` +
		`{"id":"lock-snapshots","enabled":true,"prefix":"snapshots/","condition":{"type":"Indefinite"}}]}}`
	if err := unmarshalComputedKeepingRuleOrder([]byte(response), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got, want := ruleIDs(env.Result.Rules), []string{"lock-snapshots", "lock-data"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sorted response: order = %v, want %v", got, want)
	}
}
