package workers_script_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	obsDefaultsAccountID  = "0123456789abcdef0123456789abcdef"
	obsDefaultsScriptName = "observability-defaults-test"
	obsDefaultsModule     = `export default { fetch() { return new Response("ok"); } };`
)

// obsDefaultsAPI mimics the edgeworker-config-service endpoints the resource
// uses. A script upload replaces the stored observability settings with the
// metadata's observability object (upload.go uploadEnableBaselime and
// baselime.Settings.ToConfig), and the upload response echoes the request.
// GET /settings returns the stored settings made explicit
// (baselime.UnmarshalCamelCaseJSON and makeExplicit): head_sampling_rate,
// logs and traces are always present, filled with defaults when unset.
type obsDefaultsAPI struct {
	mu            sync.Mutex
	exists        bool
	observability map[string]any
	uploads       []map[string]any
}

func newObsDefaultsAPI(t *testing.T) *obsDefaultsAPI {
	t.Helper()
	api := &obsDefaultsAPI{}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *obsDefaultsAPI) lastUploadObservability() (map[string]any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.uploads) == 0 {
		return nil, fmt.Errorf("no script upload was sent")
	}
	obs, ok := a.uploads[len(a.uploads)-1]["observability"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("last upload metadata has no observability: %v", a.uploads[len(a.uploads)-1])
	}
	return obs, nil
}

// setStored changes the stored settings outside Terraform, as the dashboard
// or the settings endpoint would.
func (a *obsDefaultsAPI) setStored(key string, value any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.observability[key] = value
}

func obsValueOr(m map[string]any, key string, def any) any {
	if v, ok := m[key]; ok && v != nil {
		return v
	}
	return def
}

// obsExplicit follows baselime.Settings.makeExplicit. Destinations and
// propagation_policy are omitted when unset (omitempty on TraceSettings).
func obsExplicit(s map[string]any) map[string]any {
	rate := obsValueOr(s, "head_sampling_rate", 1.0)
	logs := map[string]any{"enabled": s["enabled"], "head_sampling_rate": rate, "persist": true, "invocation_logs": true}
	if l, ok := s["logs"].(map[string]any); ok {
		logs = map[string]any{
			"enabled":            obsValueOr(l, "enabled", s["enabled"]),
			"head_sampling_rate": obsValueOr(l, "head_sampling_rate", rate),
			"persist":            obsValueOr(l, "persist", true),
			"invocation_logs":    obsValueOr(l, "invocation_logs", true),
		}
		if d, ok := l["destinations"]; ok && d != nil {
			logs["destinations"] = d
		}
	}
	traces := map[string]any{"enabled": false, "head_sampling_rate": rate, "persist": true}
	if tr, ok := s["traces"].(map[string]any); ok {
		traces = map[string]any{
			"enabled":            obsValueOr(tr, "enabled", false),
			"head_sampling_rate": obsValueOr(tr, "head_sampling_rate", rate),
			"persist":            obsValueOr(tr, "persist", true),
		}
		if d, ok := tr["destinations"]; ok && d != nil {
			traces["destinations"] = d
		}
		if p, ok := tr["propagation_policy"]; ok && p != nil {
			traces["propagation_policy"] = p
		}
	}
	return map[string]any{
		"enabled":             s["enabled"],
		"head_sampling_rate":  rate,
		"redact_query_string": obsValueOr(s, "redact_query_string", false),
		"logs":                logs,
		"traces":              traces,
	}
}

func obsWriteEnvelope(w http.ResponseWriter, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

func (a *obsDefaultsAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	script := "/accounts/" + obsDefaultsAccountID + "/workers/scripts/" + obsDefaultsScriptName
	switch {
	case r.URL.Path == script && r.Method == http.MethodPut:
		_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		var metadata map[string]any
		for {
			p, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if p.FormName() == "metadata" {
				if err := json.NewDecoder(p).Decode(&metadata); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
			}
		}
		a.uploads = append(a.uploads, metadata)
		a.exists = true
		a.observability, _ = metadata["observability"].(map[string]any)
		result := map[string]any{
			"id":                 obsDefaultsScriptName,
			"tag":                "4a7f6c1e2b3d4e5f6a7b8c9d0e1f2a3b",
			"etag":               fmt.Sprintf("etag-%d", len(a.uploads)),
			"handlers":           []any{"fetch"},
			"named_handlers":     []any{},
			"created_on":         "2026-11-06T12:00:00Z",
			"modified_on":        fmt.Sprintf("2026-11-06T12:%02d:00Z", len(a.uploads)),
			"usage_model":        "standard",
			"compatibility_date": metadata["compatibility_date"],
			"logpush":            false,
			"has_assets":         false,
			"has_modules":        true,
			"startup_time_ms":    3,
			"last_deployed_from": "api",
			"placement":          map[string]any{},
		}
		if a.observability != nil {
			result["observability"] = a.observability
		}
		obsWriteEnvelope(w, result)
	case r.URL.Path == script && r.Method == http.MethodDelete:
		a.exists = false
		obsWriteEnvelope(w, nil)
	case !a.exists:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":10007,"message":"This Worker does not exist on your account."}],"messages":[]}`)
	case r.URL.Path == "/accounts/"+obsDefaultsAccountID+"/workers/services/"+obsDefaultsScriptName:
		obsWriteEnvelope(w, map[string]any{
			"id": obsDefaultsScriptName,
			"default_environment": map[string]any{
				"environment": "production",
				"script":      map[string]any{"id": obsDefaultsScriptName, "etag": fmt.Sprintf("etag-%d", len(a.uploads)), "handlers": []any{"fetch"}},
			},
		})
	case r.URL.Path == script+"/settings":
		result := map[string]any{
			"compatibility_date":  "2024-01-01",
			"compatibility_flags": []any{},
			"bindings":            []any{},
			"usage_model":         "standard",
			"tags":                []any{},
			"tail_consumers":      []any{},
			"logpush":             false,
			"placement":           map[string]any{},
		}
		if a.observability != nil {
			result["observability"] = obsExplicit(a.observability)
		}
		obsWriteEnvelope(w, result)
	case r.URL.Path == script+"/content/v2":
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		pw, _ := mw.CreatePart(map[string][]string{
			"Content-Disposition": {`form-data; name="index.js"; filename="index.js"`},
			"Content-Type":        {"application/javascript+module"},
		})
		pw.Write([]byte(obsDefaultsModule))
		mw.Close()
		w.Header().Set("CF-Entrypoint", "index.js")
		w.Header().Set("Content-Type", mw.FormDataContentType())
		w.Write(body.Bytes())
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":7003,"message":"No route for the URI"}],"messages":[]}`)
	}
}

func obsDefaultsConfig(observability string) string {
	return fmt.Sprintf(`
resource "cloudflare_workers_script" "test" {
  account_id         = %q
  script_name        = %q
  content            = %q
  main_module        = "index.js"
  compatibility_date = "2024-01-01"

  observability = {
%s
  }
}
`, obsDefaultsAccountID, obsDefaultsScriptName, obsDefaultsModule, observability)
}

func requireObsUpload(api *obsDefaultsAPI, check func(obs map[string]any) error) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		obs, err := api.lastUploadObservability()
		if err != nil {
			return err
		}
		return check(obs)
	}
}

func uploadOmits(keys ...string) func(map[string]any) error {
	return func(obs map[string]any) error {
		for _, k := range keys {
			if v, ok := obs[k]; ok && v != nil {
				return fmt.Errorf("upload metadata observability.%s = %v, want it omitted", k, v)
			}
		}
		return nil
	}
}

// GET /settings always returns observability.logs, observability.traces and
// observability.head_sampling_rate, filled with defaults when the upload left
// them out. A config that leaves them out must plan clean after apply, and a
// change made outside Terraform must still show as drift.
func TestWorkersScriptObservabilityUnsetDefaults(t *testing.T) {
	api := newObsDefaultsAPI(t)
	name := "cloudflare_workers_script.test"

	minimal := obsDefaultsConfig(`    enabled = true`)
	withLogs := obsDefaultsConfig(`    enabled = true
    logs = {
      enabled         = true
      invocation_logs = true
    }`)
	withTraces := obsDefaultsConfig(`    enabled = true
    logs = {
      enabled         = true
      invocation_logs = true
    }
    traces = {
      enabled            = true
      head_sampling_rate = 0.5
    }`)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// The post-apply plan must be empty.
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					requireObsUpload(api, uploadOmits("head_sampling_rate", "logs", "traces")),
					resource.TestCheckNoResourceAttr(name, "observability.head_sampling_rate"),
					resource.TestCheckNoResourceAttr(name, "observability.logs"),
					resource.TestCheckNoResourceAttr(name, "observability.traces"),
				),
			},
			{
				Config: minimal,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// observability with logs but without traces.
				Config: withLogs,
				Check: resource.ComposeAggregateTestCheckFunc(
					requireObsUpload(api, uploadOmits("traces")),
					resource.TestCheckResourceAttr(name, "observability.logs.enabled", "true"),
					resource.TestCheckNoResourceAttr(name, "observability.traces"),
				),
			},
			{
				Config: withTraces,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					requireObsUpload(api, func(obs map[string]any) error {
						tr, ok := obs["traces"].(map[string]any)
						if !ok || tr["enabled"] != true || tr["head_sampling_rate"] != 0.5 {
							return fmt.Errorf("upload metadata observability.traces = %v, want enabled with head_sampling_rate 0.5", obs["traces"])
						}
						return nil
					}),
					resource.TestCheckResourceAttr(name, "observability.traces.enabled", "true"),
					resource.TestCheckResourceAttr(name, "observability.traces.head_sampling_rate", "0.5"),
				),
			},
			{
				// Removing traces uploads without them, which resets them.
				Config: withLogs,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					requireObsUpload(api, uploadOmits("traces")),
					resource.TestCheckNoResourceAttr(name, "observability.traces"),
				),
			},
			{
				// Traces enabled outside Terraform show as drift.
				PreConfig:          func() { api.setStored("traces", map[string]any{"enabled": true}) },
				Config:             withLogs,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// Back in sync after an apply.
				Config: withLogs,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: requireObsUpload(api, uploadOmits("traces")),
			},
			{
				// A root head_sampling_rate changed outside Terraform shows as
				// drift, even though the default traces follow it.
				PreConfig:          func() { api.setStored("head_sampling_rate", 0.5) },
				Config:             withLogs,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
