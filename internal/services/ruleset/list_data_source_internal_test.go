package ruleset

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
)

const rulesetJSON = `{"id":"efb7b8c949ac4650a09736fc376e9aee","kind":"managed","name":"Cloudflare Managed Ruleset","phase":"http_request_firewall_managed","description":"d","last_updated":"2026-05-19T17:11:34Z","version":"359"}`
const otherRulesetJSON = `{"id":"4814384a9e5d4991b9815dcfc25d2f1f","kind":"managed","name":"Cloudflare OWASP Core Ruleset","phase":"http_request_firewall_managed","description":"d","last_updated":"2026-03-26T10:19:36Z","version":"88"}`

// BUGS-2078: a page that lists the same ruleset twice used to panic.
func TestRulesetsDataSourceDuplicateResults(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	acc := []attr.Value{}
	for _, page := range []string{
		`{"result":[` + rulesetJSON + `,` + rulesetJSON + `,` + otherRulesetJSON + `]}`,
		`{"result":[` + otherRulesetJSON + `]}`,
	} {
		env := RulesetsResultListDataSourceEnvelope{}
		if err := apijson.UnmarshalComputed([]byte(page), &env); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		acc = appendUniqueRulesets(acc, env.Result.Elements())
	}

	if len(acc) != 2 {
		t.Fatalf("expected 2 unique rulesets, got %d", len(acc))
	}
	set, diags := customfield.NewObjectSetFromAttributes[RulesetsRulesetDataSourceModel](ctx, acc)
	if diags.HasError() {
		t.Fatalf("creating set: %v", diags)
	}
	if n := len(set.Elements()); n != 2 {
		t.Fatalf("expected 2 set elements, got %d", n)
	}
}

// A page of only repeats must not stop paging, but a run of them must.
func TestRulesetsDataSourceStalledPages(t *testing.T) {
	t.Parallel()

	stalled := 0
	for i, page := range []struct{ before, after int }{
		{0, 2}, // new rulesets
		{2, 2}, // only repeats
		{2, 3}, // a later page with a new one resets the count
		{3, 3},
		{3, 3},
	} {
		stalled = nextStalledPages(stalled, page.before, page.after)
		if stalled >= maxStalledPages {
			t.Fatalf("stopped after page %d; only %d pages in a row added nothing", i, stalled)
		}
	}
	if stalled = nextStalledPages(stalled, 3, 3); stalled != maxStalledPages {
		t.Fatalf("expected to stop after %d stalled pages, got count %d", maxStalledPages, stalled)
	}
}
