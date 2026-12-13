package zero_trust_access_application_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	fakeAppLauncherAccount = "699d98642c564d2e855e9661899b7252"
	fakeAppLauncherID      = "4f8e6b2a-3c1d-4e5f-9a7b-8c6d5e4f3a2b"
	appLauncherAddr        = "cloudflare_zero_trust_access_application.launcher"
)

// landingPageDesignFields are the landing_page_design fields the service
// stores. Each is a string column that is empty when unset.
var landingPageDesignFields = []string{"title", "message", "image_url", "button_color", "button_text_color"}

// fakeAppLauncherAPI mimics the Access applications service for one
// app_launcher application. A PUT replaces the application. The service
// stores each landing_page_design field as sent, and always renders
// landing_page_design as an object that leaves out empty fields, so an
// application without a design reads back as {}.
type fakeAppLauncherAPI struct {
	mu     sync.Mutex
	design map[string]string
	exists bool
	puts   []map[string]any
}

func (f *fakeAppLauncherAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	collection := "/accounts/" + fakeAppLauncherAccount + "/access/apps"
	switch {
	case r.Method == http.MethodPost && r.URL.Path == collection,
		r.Method == http.MethodPut && r.URL.Path == collection+"/"+fakeAppLauncherID:
		body, err := decodeAppBody(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"success":false,"errors":[{"code":400,"message":%q}],"messages":[],"result":null}`, err.Error())
			return
		}
		if r.Method == http.MethodPut {
			f.puts = append(f.puts, body)
		}
		f.store(body)
	case r.Method == http.MethodGet && r.URL.Path == collection+"/"+fakeAppLauncherID:
	case r.Method == http.MethodDelete && r.URL.Path == collection+"/"+fakeAppLauncherID:
		f.exists = false
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q}}`, fakeAppLauncherID)
		return
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, `{"success":false,"errors":[{"code":404,"message":"unexpected %s %s"}],"messages":[],"result":null}`, r.Method, r.URL.Path)
		return
	}
	if !f.exists {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"errors":[{"code":12130,"message":"access.api.error.not_found"}],"messages":[],"result":null}`)
		return
	}
	out, _ := json.Marshal(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": f.render()})
	_, _ = w.Write(out)
}

func (f *fakeAppLauncherAPI) store(body map[string]any) {
	f.exists = true
	f.design = make(map[string]string, len(landingPageDesignFields))
	sent, _ := body["landing_page_design"].(map[string]any)
	for _, field := range landingPageDesignFields {
		if value, ok := sent[field].(string); ok {
			f.design[field] = value
		}
	}
}

func (f *fakeAppLauncherAPI) render() map[string]any {
	design := make(map[string]any, len(f.design))
	for field, value := range f.design {
		if value != "" {
			design[field] = value
		}
	}
	return map[string]any{
		"id":                           fakeAppLauncherID,
		"uid":                          fakeAppLauncherID,
		"type":                         "app_launcher",
		"name":                         "App Launcher",
		"aud":                          "1d3c4b5a6f7e8d9c0b1a2f3e4d5c6b7a8f9e0d1c2b3a4f5e6d7c8b9a0f1e2d3c",
		"domain":                       "example.cloudflareaccess.com",
		"session_duration":             "24h",
		"auto_redirect_to_identity":    false,
		"allowed_idps":                 []any{},
		"policies":                     []any{},
		"landing_page_design":          design,
		"skip_app_launcher_login_page": false,
		"created_at":                   "2026-11-01T10:00:00Z",
		"updated_at":                   "2026-11-01T10:00:00Z",
	}
}

func decodeAppBody(r *http.Request) (map[string]any, error) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	return body, nil
}

func serveFakeAppLauncher(t *testing.T) *fakeAppLauncherAPI {
	t.Helper()
	api := &fakeAppLauncherAPI{}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func appLauncherConfig(design string) string {
	return fmt.Sprintf(`resource "cloudflare_zero_trust_access_application" "launcher" {
  account_id = %q
  type       = "app_launcher"
%s
}`, fakeAppLauncherAccount, design)
}

func checkStoredTitle(api *fakeAppLauncherAPI, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		api.mu.Lock()
		defer api.mu.Unlock()
		if got := api.design["title"]; got != want {
			return fmt.Errorf("stored landing_page_design.title = %q, want %q", got, want)
		}
		return nil
	}
}

// checkLastPutSentNoTitle checks that the last PUT left title out of
// landing_page_design, rather than sending it empty or null.
func checkLastPutSentNoTitle(api *fakeAppLauncherAPI) resource.TestCheckFunc {
	return func(*terraform.State) error {
		api.mu.Lock()
		defer api.mu.Unlock()
		if len(api.puts) == 0 {
			return fmt.Errorf("no PUT was sent")
		}
		design, ok := api.puts[len(api.puts)-1]["landing_page_design"].(map[string]any)
		if !ok {
			return nil
		}
		if title, sent := design["title"]; sent {
			return fmt.Errorf("PUT landing_page_design.title = %v, want it left out", title)
		}
		return nil
	}
}

func importAppLauncherStep(config string) resource.TestStep {
	return resource.TestStep{
		Config:             config,
		ResourceName:       appLauncherAddr,
		ImportState:        true,
		ImportStateId:      "accounts/" + fakeAppLauncherAccount + "/" + fakeAppLauncherID,
		ImportStatePersist: true,
	}
}

func expectEmptyPlan(config string) resource.TestStep {
	return resource.TestStep{
		Config: config,
		ConfigPlanChecks: resource.ConfigPlanChecks{
			PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
		},
	}
}

var landingPageTitle = tfjsonpath.New("landing_page_design").AtMapKey("title")

// An app_launcher without a design reads back as landing_page_design = {}.
// Importing it with that config plans one update that sends no title, then
// plans clean. The design is kept as {} in state.
func TestAppLauncherImportedEmptyLandingPageDesignPlansNoTitle(t *testing.T) {
	api := serveFakeAppLauncher(t)
	api.store(map[string]any{})
	config := appLauncherConfig("  landing_page_design = {}")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importAppLauncherStep(config),
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(appLauncherAddr, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(appLauncherAddr, landingPageTitle, knownvalue.Null()),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredTitle(api, ""),
					checkLastPutSentNoTitle(api),
					resource.TestCheckResourceAttr(appLauncherAddr, "landing_page_design.%", "5"),
					resource.TestCheckNoResourceAttr(appLauncherAddr, "landing_page_design.title"),
				),
			},
			expectEmptyPlan(config),
			expectEmptyPlan(config),
		},
	})
}

// Adding landing_page_design = {} to an existing app_launcher, and removing it
// again, never writes a title.
func TestAppLauncherAddingAndRemovingEmptyLandingPageDesign(t *testing.T) {
	api := serveFakeAppLauncher(t)
	omitted := appLauncherConfig("")
	empty := appLauncherConfig("  landing_page_design = {}")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: omitted,
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredTitle(api, ""),
					resource.TestCheckNoResourceAttr(appLauncherAddr, "landing_page_design.%"),
				),
			},
			expectEmptyPlan(omitted),
			{
				Config: empty,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(appLauncherAddr, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(appLauncherAddr, landingPageTitle, knownvalue.Null()),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredTitle(api, ""),
					checkLastPutSentNoTitle(api),
				),
			},
			expectEmptyPlan(empty),
			{
				Config: omitted,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(appLauncherAddr, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(appLauncherAddr, tfjsonpath.New("landing_page_design"), knownvalue.Null()),
					},
				},
				Check: resource.TestCheckNoResourceAttr(appLauncherAddr, "landing_page_design.%"),
			},
			expectEmptyPlan(omitted),
		},
	})
}

// A config that omits landing_page_design imports clean.
func TestAppLauncherImportedWithoutLandingPageDesignPlansClean(t *testing.T) {
	api := serveFakeAppLauncher(t)
	api.store(map[string]any{})
	config := appLauncherConfig("")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importAppLauncherStep(config),
			expectEmptyPlan(config),
		},
	})
}

// Creating an app_launcher with a design still sends the default title when
// the config leaves title out, and a stored "Welcome!" plans clean against {}.
func TestAppLauncherCreateSendsDefaultTitle(t *testing.T) {
	for _, design := range []string{
		"  landing_page_design = {}",
		"  landing_page_design = { message = \"Hello\" }",
	} {
		t.Run(design, func(t *testing.T) {
			api := serveFakeAppLauncher(t)
			config := appLauncherConfig(design)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: config,
						Check: resource.ComposeAggregateTestCheckFunc(
							checkStoredTitle(api, "Welcome!"),
							resource.TestCheckResourceAttr(appLauncherAddr, "landing_page_design.title", "Welcome!"),
						),
					},
					expectEmptyPlan(config),
				},
			})
		})
	}
}

// Adding a design field to an existing app_launcher without one still sends
// the default title.
func TestAppLauncherAddingDesignFieldSendsDefaultTitle(t *testing.T) {
	api := serveFakeAppLauncher(t)
	api.store(map[string]any{})
	config := appLauncherConfig("  landing_page_design = { message = \"Hello\" }")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importAppLauncherStep(config),
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(appLauncherAddr, landingPageTitle, knownvalue.StringExact("Welcome!")),
					},
				},
				Check: checkStoredTitle(api, "Welcome!"),
			},
			expectEmptyPlan(config),
		},
	})
}

// A title set outside Terraform is replaced by the default when the config is
// landing_page_design = {}, as for any computed attribute with a default.
func TestAppLauncherEmptyLandingPageDesignRestoresDefaultOverStoredTitle(t *testing.T) {
	api := serveFakeAppLauncher(t)
	api.store(map[string]any{"landing_page_design": map[string]any{"title": "Hello team"}})
	config := appLauncherConfig("  landing_page_design = {}")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importAppLauncherStep(config),
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(appLauncherAddr, landingPageTitle, knownvalue.StringExact("Welcome!")),
					},
				},
				Check: checkStoredTitle(api, "Welcome!"),
			},
			expectEmptyPlan(config),
		},
	})
}

// A design field known only after apply is not an empty design, so the
// default title still applies.
func TestAppLauncherUnknownDesignFieldKeepsDefaultTitle(t *testing.T) {
	api := serveFakeAppLauncher(t)
	omitted := appLauncherConfig("")
	unknownMessage := `resource "terraform_data" "message" {
  input = "Hello"
}

` + appLauncherConfig("  landing_page_design = { message = terraform_data.message.output }")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: omitted},
			{
				Config: unknownMessage,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectUnknownValue(appLauncherAddr, tfjsonpath.New("landing_page_design").AtMapKey("message")),
						plancheck.ExpectKnownValue(appLauncherAddr, landingPageTitle, knownvalue.StringExact("Welcome!")),
					},
				},
				Check: checkStoredTitle(api, "Welcome!"),
			},
			expectEmptyPlan(unknownMessage),
		},
	})
}
