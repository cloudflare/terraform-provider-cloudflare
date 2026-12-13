package notification_policy_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	customAnalyticsAccountID = "0123456789abcdef0123456789abcdef"
	customAnalyticsPolicyID  = "0da2b59e-f118-439d-8097-bdfb215203c9"
	customAnalyticsResource  = "cloudflare_notification_policy.test"
)

// customAnalyticsFilterKeys are the editable_fields of custom_analytics in the
// alerts registry (services/ans/etc/registry/custom_analytics.yaml). The
// service rejects any other filter key for this alert type.
var customAnalyticsFilterKeys = map[string]bool{
	"selectors":                                   true,
	"alert_trigger_preferences":                   true,
	"alert_trigger_preferences_value":             true,
	"alert_trigger_preferences_operator":          true,
	"alert_trigger_preferences_short_window":      true,
	"alert_trigger_preferences_long_window":       true,
	"alert_trigger_preferences_minimum_threshold": true,
	"source":             true,
	"execution_interval": true,
}

// fakeCustomAnalyticsAPI mimics the alerts service for custom_analytics
// policies. POST and PUT answer with the policy ID only, and GET returns the
// stored policy in the PolicyV3 shape, as ANS does
// (services/ans/internal/api/public/policy/controller.go). Filters are checked
// the way validateFilters and buildCustomAnalyticsHTTPRequest check them, and
// an sql_api policy without execution_interval gets the 1m default.
type fakeCustomAnalyticsAPI struct {
	mu     sync.Mutex
	policy map[string]any
	writes []map[string][]string
}

func newFakeCustomAnalyticsAPI(t *testing.T) *fakeCustomAnalyticsAPI {
	t.Helper()
	api := &fakeCustomAnalyticsAPI{}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *fakeCustomAnalyticsAPI) lastWrite() map[string][]string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.writes) == 0 {
		return nil
	}
	return a.writes[len(a.writes)-1]
}

func (a *fakeCustomAnalyticsAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")

	collection := "/accounts/" + customAnalyticsAccountID + "/alerting/v3/policies"
	item := collection + "/" + customAnalyticsPolicyID
	switch {
	case r.Method == http.MethodPost && r.URL.Path == collection,
		r.Method == http.MethodPut && r.URL.Path == item && a.policy != nil:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeCustomAnalyticsError(w, http.StatusBadRequest, 15001, "invalid body")
			return
		}
		filters, err := customAnalyticsFilters(body["filters"])
		if err != nil {
			writeCustomAnalyticsError(w, http.StatusBadRequest, 17501, err.Error())
			return
		}
		a.writes = append(a.writes, cloneFilters(filters))
		if filters["source"][0] == "sql_api" && filters["execution_interval"] == nil {
			filters["execution_interval"] = []string{"1m"}
		}
		body["id"] = customAnalyticsPolicyID
		body["filters"] = filters
		a.policy = body
		status := http.StatusOK
		if r.Method == http.MethodPost {
			status = http.StatusCreated
		}
		writeCustomAnalyticsResult(w, status, map[string]any{"id": customAnalyticsPolicyID})
	case r.Method == http.MethodGet && r.URL.Path == item && a.policy != nil:
		policy := map[string]any{
			"id":                      customAnalyticsPolicyID,
			"name":                    a.policy["name"],
			"enabled":                 true,
			"alert_type":              "custom_analytics",
			"alert_type_display_name": "Custom Alert",
			"mechanisms":              a.policy["mechanisms"],
			"created":                 "2026-11-12T18:00:00Z",
			"modified":                "2026-11-12T18:00:00Z",
			"filters":                 a.policy["filters"],
		}
		writeCustomAnalyticsResult(w, http.StatusOK, policy)
	case r.Method == http.MethodDelete && r.URL.Path == item:
		a.policy = nil
		writeCustomAnalyticsResult(w, http.StatusOK, map[string]any{"id": customAnalyticsPolicyID})
	default:
		writeCustomAnalyticsError(w, http.StatusNotFound, 7003, "No route for the URI")
	}
}

func customAnalyticsFilters(raw any) (map[string][]string, error) {
	object, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unable to parse conditions: filters must be an object")
	}
	filters := make(map[string][]string, len(object))
	for key, value := range object {
		if !customAnalyticsFilterKeys[key] {
			return nil, fmt.Errorf("Invalid object selections: %s", key)
		}
		// The service decodes filters into map[string][]string and drops null keys.
		if value == nil {
			continue
		}
		values, ok := value.([]any)
		if !ok {
			return nil, fmt.Errorf("unable to parse conditions: invalid field: %q", key)
		}
		for _, v := range values {
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("unable to parse conditions: invalid field: %q", key)
			}
			filters[key] = append(filters[key], s)
		}
	}
	for _, key := range []string{"selectors", "alert_trigger_preferences", "alert_trigger_preferences_value", "alert_trigger_preferences_operator", "alert_trigger_preferences_short_window", "source"} {
		if len(filters[key]) == 0 {
			return nil, fmt.Errorf("unable to parse conditions: invalid field: %q", key)
		}
	}
	if filters["source"][0] != "sql_api" && filters["execution_interval"] != nil {
		return nil, fmt.Errorf("unable to parse conditions: invalid field: %q", "execution_interval")
	}
	return filters, nil
}

func cloneFilters(filters map[string][]string) map[string][]string {
	out := make(map[string][]string, len(filters))
	for k, v := range filters {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func writeCustomAnalyticsResult(w http.ResponseWriter, status int, result any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

func writeCustomAnalyticsError(w http.ResponseWriter, status, code int, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false, "messages": []any{}, "result": nil,
		"errors": []any{map[string]any{"code": code, "message": message}},
	})
}

func customAnalyticsConfig(filters string) string {
	return fmt.Sprintf(`
resource "cloudflare_notification_policy" "test" {
  account_id = %q
  name       = "Dead-letter arrivals"
  alert_type = "custom_analytics"
  enabled    = true

  filters = {
%s
  }

  mechanisms = {
    email = [{ id = "alerts@example.com" }]
  }
}
`, customAnalyticsAccountID, filters)
}

// The threshold monitor from GitHub issue #7463.
const customAnalyticsThresholdFilters = `
    source                                 = ["sql_api"]
    selectors                              = ["SELECT count() AS value FROM events.queuesMessages WHERE actionType = 'WriteMessage'"]
    alert_trigger_preferences              = ["threshold"]
    alert_trigger_preferences_operator     = [">"]
    alert_trigger_preferences_value        = ["0"]
    alert_trigger_preferences_short_window = ["15m"]
    execution_interval                     = ["5m"]
`

// The anomaly monitor from GitHub issue #7463, without execution_interval,
// which the API then sets to 1m.
const customAnalyticsZscoreFilters = `
    source                                      = ["sql_api"]
    selectors                                   = ["SELECT count() AS value FROM events.workersInvocations"]
    alert_trigger_preferences                   = ["zscore_spike"]
    alert_trigger_preferences_operator          = ["<"]
    alert_trigger_preferences_value             = ["3"]
    alert_trigger_preferences_short_window      = ["5m"]
    alert_trigger_preferences_long_window       = ["4h"]
    alert_trigger_preferences_minimum_threshold = ["10"]
`

// A Workers Analytics Engine source rejects execution_interval, so the
// provider must not carry over the 1m the API set for the sql_api source.
const customAnalyticsWAEFilters = `
    source                                 = ["workers_analytics_engine"]
    selectors                              = ["SELECT count() AS value FROM my_dataset"]
    alert_trigger_preferences              = ["threshold"]
    alert_trigger_preferences_operator     = [">="]
    alert_trigger_preferences_value        = ["100"]
    alert_trigger_preferences_short_window = ["10m"]
`

func requireCustomAnalyticsWrite(api *fakeCustomAnalyticsAPI, want map[string][]string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		got := api.lastWrite()
		if len(got) != len(want) {
			return fmt.Errorf("sent filters %v, want %v", got, want)
		}
		for key, values := range want {
			if strings.Join(got[key], "\x00") != strings.Join(values, "\x00") {
				return fmt.Errorf("sent filters.%s = %v, want %v (all sent: %v)", key, got[key], values, got)
			}
		}
		return nil
	}
}

// A custom_analytics policy must be able to set every filter the alerts
// service requires for it, and those filters must survive a refresh, an
// import and an update without a diff.
func TestNotificationPolicyCustomAnalyticsFilters(t *testing.T) {
	api := newFakeCustomAnalyticsAPI(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: customAnalyticsConfig(customAnalyticsThresholdFilters),
				Check: resource.ComposeAggregateTestCheckFunc(
					requireCustomAnalyticsWrite(api, map[string][]string{
						"source":                                 {"sql_api"},
						"selectors":                              {"SELECT count() AS value FROM events.queuesMessages WHERE actionType = 'WriteMessage'"},
						"alert_trigger_preferences":              {"threshold"},
						"alert_trigger_preferences_operator":     {">"},
						"alert_trigger_preferences_value":        {"0"},
						"alert_trigger_preferences_short_window": {"15m"},
						"execution_interval":                     {"5m"},
					}),
					resource.TestCheckResourceAttr(customAnalyticsResource, "filters.source.0", "sql_api"),
					resource.TestCheckResourceAttr(customAnalyticsResource, "filters.alert_trigger_preferences_operator.0", ">"),
					resource.TestCheckResourceAttr(customAnalyticsResource, "filters.alert_trigger_preferences_short_window.0", "15m"),
					resource.TestCheckResourceAttr(customAnalyticsResource, "filters.execution_interval.0", "5m"),
				),
			},
			{
				ResourceName:      customAnalyticsResource,
				ImportState:       true,
				ImportStateId:     customAnalyticsAccountID + "/" + customAnalyticsPolicyID,
				ImportStateVerify: true,
				// Create answers with the ID only, so these are first read on refresh.
				ImportStateVerifyIgnore: []string{"created", "modified"},
			},
			{
				Config: customAnalyticsConfig(customAnalyticsZscoreFilters),
				Check: requireCustomAnalyticsWrite(api, map[string][]string{
					"source":                                      {"sql_api"},
					"selectors":                                   {"SELECT count() AS value FROM events.workersInvocations"},
					"alert_trigger_preferences":                   {"zscore_spike"},
					"alert_trigger_preferences_operator":          {"<"},
					"alert_trigger_preferences_value":             {"3"},
					"alert_trigger_preferences_short_window":      {"5m"},
					"alert_trigger_preferences_long_window":       {"4h"},
					"alert_trigger_preferences_minimum_threshold": {"10"},
				}),
			},
			{
				Config: customAnalyticsConfig(customAnalyticsZscoreFilters),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(customAnalyticsResource, "filters.alert_trigger_preferences_long_window.0", "4h"),
					resource.TestCheckResourceAttr(customAnalyticsResource, "filters.alert_trigger_preferences_minimum_threshold.0", "10"),
					resource.TestCheckResourceAttr(customAnalyticsResource, "filters.execution_interval.0", "1m"),
				),
			},
			{
				Config: customAnalyticsConfig(customAnalyticsWAEFilters),
				Check: resource.ComposeAggregateTestCheckFunc(
					requireCustomAnalyticsWrite(api, map[string][]string{
						"source":                                 {"workers_analytics_engine"},
						"selectors":                              {"SELECT count() AS value FROM my_dataset"},
						"alert_trigger_preferences":              {"threshold"},
						"alert_trigger_preferences_operator":     {">="},
						"alert_trigger_preferences_value":        {"100"},
						"alert_trigger_preferences_short_window": {"10m"},
					}),
					resource.TestCheckNoResourceAttr(customAnalyticsResource, "filters.execution_interval.0"),
				),
			},
		},
	})
}
