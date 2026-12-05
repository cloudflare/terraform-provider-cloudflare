package r2_bucket_lock_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	ruleOrderAccountID = "0123456789abcdef0123456789abcdef"
	ruleOrderBucket    = "rule-order-test"
)

// ruleOrderAPI mimics the R2 bucket lock endpoints. PUT replaces the rules
// and returns an empty result. GET returns the rules sorted by id, the way
// the R2 API does.
type ruleOrderAPI struct {
	mu    sync.Mutex
	rules []map[string]any
}

func newRuleOrderAPI(t *testing.T) *ruleOrderAPI {
	t.Helper()
	api := &ruleOrderAPI{}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *ruleOrderAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if r.URL.Path != "/accounts/"+ruleOrderAccountID+"/r2/buckets/"+ruleOrderBucket+"/lock" {
		http.Error(w, "unexpected path "+r.URL.Path, http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodPut:
		var body struct {
			Rules []map[string]any `json:"rules"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.rules = body.Rules
		writeRuleOrderEnvelope(w, map[string]any{})
	case http.MethodGet:
		rules := append([]map[string]any{}, a.rules...)
		sort.SliceStable(rules, func(i, j int) bool {
			return fmt.Sprint(rules[i]["id"]) < fmt.Sprint(rules[j]["id"])
		})
		writeRuleOrderEnvelope(w, map[string]any{"rules": rules})
	default:
		http.Error(w, "unexpected method "+r.Method, http.StatusMethodNotAllowed)
	}
}

func (a *ruleOrderAPI) removeRule(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	kept := []map[string]any{}
	for _, rule := range a.rules {
		if rule["id"] != id {
			kept = append(kept, rule)
		}
	}
	a.rules = kept
}

func writeRuleOrderEnvelope(w http.ResponseWriter, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

func ruleOrderConfig(ids ...string) string {
	var rules []string
	for _, id := range ids {
		rules = append(rules, fmt.Sprintf(`{
    id        = %q
    enabled   = true
    prefix    = "%s/"
    condition = { type = "Age", max_age_seconds = 31536000 }
  }`, id, id))
	}
	return fmt.Sprintf(`
resource "cloudflare_r2_bucket_lock" "test" {
  account_id  = %q
  bucket_name = %q
  rules = [%s]
}
`, ruleOrderAccountID, ruleOrderBucket, strings.Join(rules, ", "))
}

func expectRuleIDs(ids ...string) []statecheck.StateCheck {
	values := make([]knownvalue.Check, 0, len(ids))
	for _, id := range ids {
		values = append(values, knownvalue.ObjectPartial(map[string]knownvalue.Check{"id": knownvalue.StringExact(id)}))
	}
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("cloudflare_r2_bucket_lock.test", tfjsonpath.New("rules"), knownvalue.ListExact(values)),
	}
}

// TestR2BucketLockRuleOrder checks that rules keep the configuration's order
// when the API returns them sorted by id, and that real changes still plan.
func TestR2BucketLockRuleOrder(t *testing.T) {
	api := newRuleOrderAPI(t)
	name := "cloudflare_r2_bucket_lock.test"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            ruleOrderConfig("lock-snapshots", "lock-data"),
				ConfigStateChecks: expectRuleIDs("lock-snapshots", "lock-data"),
			},
			{
				Config: ruleOrderConfig("lock-snapshots", "lock-data"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: expectRuleIDs("lock-snapshots", "lock-data"),
			},
			{
				// Adding a rule plans an update and keeps the new order.
				Config: ruleOrderConfig("lock-snapshots", "lock-data", "archive"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: expectRuleIDs("lock-snapshots", "lock-data", "archive"),
			},
			{
				Config: ruleOrderConfig("lock-snapshots", "lock-data", "archive"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A rule removed outside Terraform shows in the plan.
				PreConfig:          func() { api.removeRule("lock-data") },
				Config:             ruleOrderConfig("lock-snapshots", "lock-data", "archive"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: ruleOrderConfig("lock-snapshots", "lock-data", "archive"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: expectRuleIDs("lock-snapshots", "lock-data", "archive"),
			},
			{
				// Removing a rule from the configuration plans an update.
				Config: ruleOrderConfig("lock-snapshots", "archive"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: expectRuleIDs("lock-snapshots", "archive"),
			},
			{
				Config: ruleOrderConfig("lock-snapshots", "archive"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
