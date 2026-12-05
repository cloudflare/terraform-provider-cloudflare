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
	bindingsAPIAccountID  = "0123456789abcdef0123456789abcdef"
	bindingsAPIScriptName = "bindings-refresh-test"
	bindingsAPIModule     = `export default { fetch() { return new Response("ok"); } };`
)

// bindingsAPI mimics the Workers endpoints the resource uses. An upload
// stores the metadata's bindings. GET /settings returns them the way the API
// does: sorted by name, without secret_text text, and with a service
// binding's environment filled in.
type bindingsAPI struct {
	mu       sync.Mutex
	exists   bool
	bindings []map[string]any
}

func newBindingsAPI(t *testing.T) *bindingsAPI {
	t.Helper()
	api := &bindingsAPI{}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

// edit changes the stored bindings, as a change made outside Terraform would.
func (a *bindingsAPI) edit(fn func(bindings []map[string]any) []map[string]any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.bindings = fn(a.bindings)
}

func (a *bindingsAPI) settingsBindings() []map[string]any {
	out := make([]map[string]any, 0, len(a.bindings))
	for _, b := range a.bindings {
		c := make(map[string]any, len(b))
		for k, v := range b {
			c[k] = v
		}
		if c["type"] == "secret_text" {
			delete(c, "text")
		}
		if c["type"] == "service" && c["environment"] == nil {
			c["environment"] = "production"
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]["name"]) < fmt.Sprint(out[j]["name"]) })
	return out
}

func bindingsWriteEnvelope(w http.ResponseWriter, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

func (a *bindingsAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	script := "/accounts/" + bindingsAPIAccountID + "/workers/scripts/" + bindingsAPIScriptName
	switch {
	case r.URL.Path == script && r.Method == http.MethodPut:
		_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		var metadata struct {
			Bindings []map[string]any `json:"bindings"`
		}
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
		a.bindings = metadata.Bindings
		a.exists = true
		bindingsWriteEnvelope(w, map[string]any{
			"id":                 bindingsAPIScriptName,
			"etag":               "etag",
			"handlers":           []any{"fetch"},
			"created_on":         "2026-11-06T12:00:00Z",
			"modified_on":        "2026-11-06T12:00:00Z",
			"usage_model":        "standard",
			"compatibility_date": "2024-01-01",
			"logpush":            false,
			"has_assets":         false,
			"has_modules":        true,
			"startup_time_ms":    3,
			"placement":          map[string]any{},
		})
	case r.URL.Path == script && r.Method == http.MethodDelete:
		a.exists = false
		bindingsWriteEnvelope(w, nil)
	case !a.exists:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":10007,"message":"This Worker does not exist on your account."}],"messages":[]}`)
	case r.URL.Path == "/accounts/"+bindingsAPIAccountID+"/workers/services/"+bindingsAPIScriptName:
		bindingsWriteEnvelope(w, map[string]any{
			"id": bindingsAPIScriptName,
			"default_environment": map[string]any{
				"environment": "production",
				"script":      map[string]any{"id": bindingsAPIScriptName, "etag": "etag", "handlers": []any{"fetch"}},
			},
		})
	case r.URL.Path == script+"/settings":
		bindingsWriteEnvelope(w, map[string]any{
			"compatibility_date":  "2024-01-01",
			"compatibility_flags": []any{},
			"bindings":            a.settingsBindings(),
			"usage_model":         "standard",
			"tags":                []any{},
			"tail_consumers":      []any{},
			"logpush":             false,
			"placement":           map[string]any{},
		})
	case r.URL.Path == script+"/content/v2":
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		pw, _ := mw.CreatePart(map[string][]string{
			"Content-Disposition": {`form-data; name="index.js"; filename="index.js"`},
			"Content-Type":        {"application/javascript+module"},
		})
		pw.Write([]byte(bindingsAPIModule))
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

func bindingsAPIConfig() string {
	return fmt.Sprintf(`
resource "cloudflare_workers_script" "test" {
  account_id         = %q
  script_name        = %q
  content            = %q
  main_module        = "index.js"
  compatibility_date = "2024-01-01"

  bindings = [
    { type = "plain_text", name = "ZED", text = "z" },
    { type = "secret_text", name = "SECRET", text = "hunter2" },
    { type = "service", name = "SVC", service = "other" },
    { type = "plain_text", name = "ALPHA", text = "a" },
  ]
}
`, bindingsAPIAccountID, bindingsAPIScriptName, bindingsAPIModule)
}

func expectBindingNames(names ...string) []statecheck.StateCheck {
	values := make([]knownvalue.Check, 0, len(names))
	for _, name := range names {
		values = append(values, knownvalue.ObjectPartial(map[string]knownvalue.Check{"name": knownvalue.StringExact(name)}))
	}
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("cloudflare_workers_script.test", tfjsonpath.New("bindings"), knownvalue.ListExact(values)),
	}
}

// TestWorkersScriptBindingsRefresh checks that a plan after apply is empty
// although the API sorts bindings, hides secret text and fills in a service
// environment, and that bindings removed or changed outside Terraform show in
// the next plan.
func TestWorkersScriptBindingsRefresh(t *testing.T) {
	api := newBindingsAPI(t)
	name := "cloudflare_workers_script.test"
	config := bindingsAPIConfig()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            config,
				ConfigStateChecks: expectBindingNames("ZED", "SECRET", "SVC", "ALPHA"),
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: append(
					expectBindingNames("ZED", "SECRET", "SVC", "ALPHA"),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(1).AtMapKey("text"), knownvalue.StringExact("hunter2")),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(2).AtMapKey("environment"), knownvalue.Null()),
				),
			},
			{
				// A binding removed outside Terraform shows in the plan.
				PreConfig: func() {
					api.edit(func(bindings []map[string]any) []map[string]any {
						kept := []map[string]any{}
						for _, b := range bindings {
							if b["name"] != "ALPHA" {
								kept = append(kept, b)
							}
						}
						return kept
					})
				},
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: expectBindingNames("ZED", "SECRET", "SVC", "ALPHA"),
			},
			{
				// A value changed outside Terraform shows in the plan.
				PreConfig: func() {
					api.edit(func(bindings []map[string]any) []map[string]any {
						for _, b := range bindings {
							if b["name"] == "ZED" {
								b["text"] = "changed"
							}
						}
						return bindings
					})
				},
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
