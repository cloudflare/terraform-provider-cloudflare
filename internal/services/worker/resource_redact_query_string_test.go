package worker_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

const (
	redactTestAccountID = "0123456789abcdef0123456789abcdef"
	redactTestWorkerID  = "f0e1d2c3b4a5968778695a4b3c2d1e0f"
)

// fakeObservabilityAPI mimics /accounts/{account_id}/workers/workers in
// edgeworker-config-service: a create or full update decodes observability
// the way WorkerObservabilityFromBaselime does (omitted fields take their
// defaults, so an omitted redact_query_string resets to false), and every
// response carries the full observability object, redact_query_string
// included.
type fakeObservabilityAPI struct {
	mu     sync.Mutex
	worker map[string]any
	writes []map[string]any
}

func newFakeObservabilityAPI(t *testing.T) *fakeObservabilityAPI {
	t.Helper()
	api := &fakeObservabilityAPI{}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *fakeObservabilityAPI) lastObservabilityWrite() (map[string]any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.writes) == 0 {
		return nil, fmt.Errorf("no create or update was sent")
	}
	obs, ok := a.writes[len(a.writes)-1]["observability"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("last write has no observability object: %v", a.writes[len(a.writes)-1])
	}
	return obs, nil
}

func (a *fakeObservabilityAPI) setStoredRedactQueryString(t *testing.T, v bool) {
	t.Helper()
	a.mu.Lock()
	defer a.mu.Unlock()
	obs, ok := a.worker["observability"].(map[string]any)
	if !ok {
		t.Fatalf("stored observability is %T, want map[string]any", a.worker["observability"])
	}
	obs["redact_query_string"] = v
}

func boolOr(m map[string]any, key string, def bool) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return def
}

func floatOr(m map[string]any, key string, def float64) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return def
}

// observabilityFromRequest follows WorkerObservabilityFromBaselime.
func observabilityFromRequest(req map[string]any) map[string]any {
	in, _ := req["observability"].(map[string]any)
	if in == nil {
		in = map[string]any{}
	}
	enabled := boolOr(in, "enabled", false)
	rate := floatOr(in, "head_sampling_rate", 1)
	logs := map[string]any{"enabled": false, "head_sampling_rate": 1.0, "invocation_logs": true, "persist": true, "destinations": []any{}}
	if l, ok := in["logs"].(map[string]any); ok {
		logs = map[string]any{
			"enabled":            boolOr(l, "enabled", enabled),
			"head_sampling_rate": floatOr(l, "head_sampling_rate", rate),
			"invocation_logs":    boolOr(l, "invocation_logs", true),
			"persist":            boolOr(l, "persist", true),
		}
		if d, ok := l["destinations"]; ok && d != nil {
			logs["destinations"] = d
		}
	}
	traces := map[string]any{"enabled": false, "head_sampling_rate": 1.0, "persist": true, "destinations": []any{}}
	if tr, ok := in["traces"].(map[string]any); ok {
		traces = map[string]any{
			"enabled":            boolOr(tr, "enabled", enabled),
			"head_sampling_rate": floatOr(tr, "head_sampling_rate", rate),
			"persist":            boolOr(tr, "persist", true),
		}
		if d, ok := tr["destinations"]; ok && d != nil {
			traces["destinations"] = d
		}
		if p, ok := tr["propagation_policy"].(string); ok {
			traces["propagation_policy"] = p
		}
	}
	out := map[string]any{
		"enabled":             enabled,
		"head_sampling_rate":  rate,
		"redact_query_string": boolOr(in, "redact_query_string", false),
		"logs":                logs,
		"traces":              traces,
	}
	if is, ok := in["issues"].(map[string]any); ok {
		out["issues"] = map[string]any{"enabled": boolOr(is, "enabled", false)}
	}
	return out
}

func (a *fakeObservabilityAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")

	collection := "/accounts/" + redactTestAccountID + "/workers/workers"
	item := collection + "/" + redactTestWorkerID
	switch {
	case r.URL.Path == collection && r.Method == http.MethodPost,
		r.URL.Path == item && r.Method == http.MethodPut:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":10021,"message":"malformed JSON in request body"}],"messages":[]}`)
			return
		}
		a.writes = append(a.writes, body)
		tags, _ := body["tags"].([]any)
		if tags == nil {
			tags = []any{}
		}
		subdomain := map[string]any{"enabled": false, "previews_enabled": false}
		if s, ok := body["subdomain"].(map[string]any); ok {
			subdomain["enabled"] = boolOr(s, "enabled", false)
			subdomain["previews_enabled"] = boolOr(s, "previews_enabled", false)
		}
		a.worker = map[string]any{
			"id":             redactTestWorkerID,
			"name":           body["name"],
			"tags":           tags,
			"subdomain":      subdomain,
			"observability":  observabilityFromRequest(body),
			"logpush":        boolOr(body, "logpush", false),
			"tail_consumers": []any{},
			"created_on":     "2026-11-06T12:00:00Z",
			"updated_on":     fmt.Sprintf("2026-11-06T12:%02d:00Z", len(a.writes)),
			"deployed_on":    nil,
			"references": map[string]any{
				"workers": []any{}, "domains": []any{}, "dispatch_namespace_outbounds": []any{},
				"durable_objects": []any{}, "queues": []any{},
			},
		}
	case r.URL.Path == item && r.Method == http.MethodGet:
		if a.worker == nil {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":10007,"message":"Worker not found"}],"messages":[]}`)
			return
		}
	case r.URL.Path == item && r.Method == http.MethodDelete:
		a.worker = nil
		fmt.Fprint(w, `{"success":true,"result":null,"errors":[],"messages":[]}`)
		return
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":7003,"message":"No route for the URI"}],"messages":[]}`)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": a.worker})
}

func redactWorkerConfig(observability string) string {
	return fmt.Sprintf(`
resource "cloudflare_worker" "test" {
  account_id = %q
  name       = "redact-test"
%s
}
`, redactTestAccountID, observability)
}

func redactObservability(redact bool) string {
	return fmt.Sprintf(`
  observability = {
    enabled             = true
    redact_query_string = %t
    logs = {
      enabled         = true
      invocation_logs = true
    }
  }
`, redact)
}

func requireRedactSent(api *fakeObservabilityAPI, want bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		obs, err := api.lastObservabilityWrite()
		if err != nil {
			return err
		}
		got, ok := obs["redact_query_string"]
		if !ok {
			return fmt.Errorf("observability.redact_query_string was not sent: %v", obs)
		}
		if got != want {
			return fmt.Errorf("observability.redact_query_string sent as %v, want %v", got, want)
		}
		return nil
	}
}

// GitHub #7432: observability.redact_query_string must be accepted, sent on
// create and update, read back, and stable on the next plan.
func TestWorkerObservabilityRedactQueryString(t *testing.T) {
	api := newFakeObservabilityAPI(t)
	name := "cloudflare_worker.test"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// No observability block: the planned default must match the
				// API's redact_query_string=false, or apply fails with an
				// inconsistent result.
				Config: redactWorkerConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					requireRedactSent(api, false),
					resource.TestCheckResourceAttr(name, "observability.redact_query_string", "false"),
				),
			},
			{
				Config: redactWorkerConfig(redactObservability(true)),
				Check: resource.ComposeAggregateTestCheckFunc(
					requireRedactSent(api, true),
					resource.TestCheckResourceAttr(name, "observability.redact_query_string", "true"),
				),
			},
			{
				Config: redactWorkerConfig(redactObservability(true)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Only redact_query_string changes, so the update must not be
				// suppressed as a no-op.
				Config: redactWorkerConfig(redactObservability(false)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					requireRedactSent(api, false),
					resource.TestCheckResourceAttr(name, "observability.redact_query_string", "false"),
				),
			},
			{
				// A change made outside Terraform is read back as drift.
				PreConfig:          func() { api.setStoredRedactQueryString(t, true) },
				Config:             redactWorkerConfig(redactObservability(false)),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// State written before redact_query_string was restored must upgrade and
// refresh, picking the value up from the API.
func TestWorkerObservabilityRedactQueryStringStateUpgrade(t *testing.T) {
	api := newFakeObservabilityAPI(t)
	api.worker = map[string]any{
		"id":             redactTestWorkerID,
		"name":           "redact-test",
		"tags":           []any{},
		"subdomain":      map[string]any{"enabled": false, "previews_enabled": false},
		"observability":  observabilityFromRequest(map[string]any{"observability": map[string]any{"enabled": true, "redact_query_string": true}}),
		"logpush":        false,
		"tail_consumers": []any{},
		"created_on":     "2026-11-06T12:00:00Z",
		"updated_on":     "2026-11-06T12:00:00Z",
		"deployed_on":    nil,
		"references": map[string]any{
			"workers": []any{}, "domains": []any{}, "dispatch_namespace_outbounds": []any{},
			"durable_objects": []any{}, "queues": []any{},
		},
	}

	ctx := context.Background()
	server, err := acctest.TestAccProtoV6ProviderFactories["cloudflare"]()
	require.NoError(t, err)
	schemaResp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	require.NoError(t, err)
	providerType, ok := schemaResp.Provider.ValueType().(tftypes.Object)
	require.True(t, ok, "provider schema type is %T, want tftypes.Object", schemaResp.Provider.ValueType())
	nulls := make(map[string]tftypes.Value, len(providerType.AttributeTypes))
	for name, attrType := range providerType.AttributeTypes {
		nulls[name] = tftypes.NewValue(attrType, nil)
	}
	config, err := tfprotov6.NewDynamicValue(providerType, tftypes.NewValue(providerType, nulls))
	require.NoError(t, err)
	configureResp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{TerraformVersion: "1.9.0", Config: &config})
	require.NoError(t, err)
	require.Empty(t, configureResp.Diagnostics)

	logs := map[string]any{"destinations": []any{}, "enabled": true, "head_sampling_rate": 1, "invocation_logs": true, "persist": true}
	traces := map[string]any{"destinations": []any{}, "enabled": false, "head_sampling_rate": 1, "persist": true, "propagation_policy": nil}
	priorState, err := json.Marshal(map[string]any{
		"id":            redactTestWorkerID,
		"account_id":    redactTestAccountID,
		"name":          "redact-test",
		"logpush":       false,
		"tags":          []any{},
		"observability": map[string]any{"enabled": true, "head_sampling_rate": 1, "issues": nil, "logs": logs, "traces": traces},
		"subdomain":     map[string]any{"enabled": false, "previews_enabled": false, "preview_url_suffix": nil, "url": nil},
		"created_on":    "2026-11-06T12:00:00Z",
		"updated_on":    "2026-11-06T12:00:00Z",
	})
	require.NoError(t, err)

	upgradeResp, err := server.UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
		TypeName: "cloudflare_worker",
		Version:  500,
		RawState: &tfprotov6.RawState{JSON: priorState},
	})
	require.NoError(t, err)
	require.Empty(t, upgradeResp.Diagnostics)

	readResp, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName:     "cloudflare_worker",
		CurrentState: upgradeResp.UpgradedState,
	})
	require.NoError(t, err)
	require.Empty(t, readResp.Diagnostics)

	stateType := schemaResp.ResourceSchemas["cloudflare_worker"].ValueType()
	refreshed, err := readResp.NewState.Unmarshal(stateType)
	require.NoError(t, err)
	var attrs, obs map[string]tftypes.Value
	require.NoError(t, refreshed.As(&attrs))
	require.NoError(t, attrs["observability"].As(&obs))
	require.True(t, obs["redact_query_string"].Equal(tftypes.NewValue(tftypes.Bool, true)), "redact_query_string = %v", obs["redact_query_string"])
}
