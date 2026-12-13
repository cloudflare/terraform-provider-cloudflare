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
	redactTestAccountID  = "0123456789abcdef0123456789abcdef"
	redactTestScriptName = "redact-test"
	redactTestModule     = `export default { fetch() { return new Response("ok"); } };`
)

// fakeScriptsAPI mimics the edgeworker-config-service endpoints the resource
// uses. A script upload replaces the stored observability settings with the
// metadata's observability object, so an omitted redact_query_string resets
// to false. GET /settings returns the stored settings made explicit
// (baselime.Settings.makeExplicit): redact_query_string is always present.
type fakeScriptsAPI struct {
	mu            sync.Mutex
	exists        bool
	observability map[string]any
	uploads       []map[string]any
}

func newFakeScriptsAPI(t *testing.T) *fakeScriptsAPI {
	t.Helper()
	api := &fakeScriptsAPI{}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *fakeScriptsAPI) lastUploadObservability() (map[string]any, error) {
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

func (a *fakeScriptsAPI) setStoredRedactQueryString(v bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.observability["redact_query_string"] = v
}

func valueOr(m map[string]any, key string, def any) any {
	if v, ok := m[key]; ok && v != nil {
		return v
	}
	return def
}

// explicitObservability follows baselime.Settings.makeExplicit.
func explicitObservability(s map[string]any) map[string]any {
	rate := valueOr(s, "head_sampling_rate", 1.0)
	logs := map[string]any{"enabled": s["enabled"], "head_sampling_rate": rate, "persist": true, "invocation_logs": true}
	if l, ok := s["logs"].(map[string]any); ok {
		logs = map[string]any{
			"enabled":            valueOr(l, "enabled", s["enabled"]),
			"head_sampling_rate": valueOr(l, "head_sampling_rate", rate),
			"persist":            valueOr(l, "persist", true),
			"invocation_logs":    valueOr(l, "invocation_logs", true),
		}
		if d, ok := l["destinations"]; ok && d != nil {
			logs["destinations"] = d
		}
	}
	traces := map[string]any{"enabled": false, "head_sampling_rate": rate, "persist": true}
	if tr, ok := s["traces"].(map[string]any); ok {
		traces = map[string]any{
			"enabled":            valueOr(tr, "enabled", false),
			"head_sampling_rate": valueOr(tr, "head_sampling_rate", rate),
			"persist":            valueOr(tr, "persist", true),
		}
		if d, ok := tr["destinations"]; ok && d != nil {
			traces["destinations"] = d
		}
	}
	return map[string]any{
		"enabled":             s["enabled"],
		"head_sampling_rate":  rate,
		"redact_query_string": valueOr(s, "redact_query_string", false),
		"logs":                logs,
		"traces":              traces,
	}
}

func writeEnvelope(w http.ResponseWriter, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

func (a *fakeScriptsAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	script := "/accounts/" + redactTestAccountID + "/workers/scripts/" + redactTestScriptName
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
			"id":                 redactTestScriptName,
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
		writeEnvelope(w, result)
	case r.URL.Path == script && r.Method == http.MethodDelete:
		a.exists = false
		writeEnvelope(w, nil)
	case !a.exists:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":10007,"message":"This Worker does not exist on your account."}],"messages":[]}`)
	case r.URL.Path == "/accounts/"+redactTestAccountID+"/workers/services/"+redactTestScriptName:
		writeEnvelope(w, map[string]any{
			"id": redactTestScriptName,
			"default_environment": map[string]any{
				"environment": "production",
				"script":      map[string]any{"id": redactTestScriptName, "etag": fmt.Sprintf("etag-%d", len(a.uploads)), "handlers": []any{"fetch"}},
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
			result["observability"] = explicitObservability(a.observability)
		}
		writeEnvelope(w, result)
	case r.URL.Path == script+"/content/v2":
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		pw, _ := mw.CreatePart(map[string][]string{
			"Content-Disposition": {`form-data; name="index.js"; filename="index.js"`},
			"Content-Type":        {"application/javascript+module"},
		})
		pw.Write([]byte(redactTestModule))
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

func redactScriptConfig(redact string) string {
	return fmt.Sprintf(`
resource "cloudflare_workers_script" "test" {
  account_id         = %q
  script_name        = %q
  content            = %q
  main_module        = "index.js"
  compatibility_date = "2024-01-01"

  observability = {
    enabled            = true
    head_sampling_rate = 1
%s
    logs = {
      enabled            = true
      invocation_logs    = true
      head_sampling_rate = 1
    }
    traces = {
      enabled            = false
      head_sampling_rate = 1
    }
  }
}
`, redactTestAccountID, redactTestScriptName, redactTestModule, redact)
}

func requireRedactUploaded(api *fakeScriptsAPI, want bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		obs, err := api.lastUploadObservability()
		if err != nil {
			return err
		}
		got, ok := obs["redact_query_string"]
		if !ok {
			return fmt.Errorf("metadata observability.redact_query_string was not sent: %v", obs)
		}
		if got != want {
			return fmt.Errorf("metadata observability.redact_query_string sent as %v, want %v", got, want)
		}
		return nil
	}
}

// GitHub #7432: every upload replaces the Worker's observability settings, so
// observability.redact_query_string must be part of the upload metadata, read
// back from the settings, and stable on the next plan.
func TestWorkersScriptObservabilityRedactQueryString(t *testing.T) {
	api := newFakeScriptsAPI(t)
	name := "cloudflare_workers_script.test"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: redactScriptConfig("    redact_query_string = true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					requireRedactUploaded(api, true),
					resource.TestCheckResourceAttr(name, "observability.redact_query_string", "true"),
				),
			},
			{
				Config: redactScriptConfig("    redact_query_string = true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Omitting the attribute plans the API default, which an
				// upload would apply anyway.
				Config: redactScriptConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					requireRedactUploaded(api, false),
					resource.TestCheckResourceAttr(name, "observability.redact_query_string", "false"),
				),
			},
			{
				// A change made outside Terraform is read back as drift.
				PreConfig:          func() { api.setStoredRedactQueryString(true) },
				Config:             redactScriptConfig(""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
