package turnstile_widget_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	secretTestAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	secretTestSitekey   = "0x4AAF00AAAABn0R22HWm-YUc"
	secretTestSecret    = "0x4AAF00AAAABn0R22HWm098HVBjhdsYUc"
	secretTestRotated   = "0x4AAF00AAAABn0R22HWm0rotatedSecret"
	secretTestAddr      = "cloudflare_turnstile_widget.test"
)

// secretTurnstileAPI serves one widget the way challenges-admin does. Updates
// never change the secret: only rotate_secret does, and rotateSecret stands in
// for a rotation outside Terraform.
type secretTurnstileAPI struct {
	mu     sync.Mutex
	widget map[string]any
}

func (f *secretTurnstileAPI) seed(widget map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.widget = widget
}

func (f *secretTurnstileAPI) rotateSecret(secret string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.widget["secret"] = secret
}

func writeAPIError(w http.ResponseWriter, status, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":  false,
		"errors":   []any{map[string]any{"code": code, "message": message}},
		"messages": []any{},
		"result":   nil,
	})
}

func (f *secretTurnstileAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	const collection = "/accounts/" + secretTestAccountID + "/challenges/widgets"
	const item = collection + "/" + secretTestSitekey
	now := time.Now().UTC().Format(time.RFC3339Nano)

	switch {
	case r.Method == http.MethodPost && r.URL.Path == collection:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, 10400, "invalid JSON body: "+err.Error())
			return
		}
		f.widget = map[string]any{
			"sitekey":           secretTestSitekey,
			"secret":            secretTestSecret,
			"created_on":        now,
			"modified_on":       now,
			"mode":              body["mode"],
			"domains":           body["domains"],
			"name":              body["name"],
			"bot_fight_mode":    false,
			"region":            "world",
			"offlabel":          false,
			"ephemeral_id":      false,
			"clearance_level":   "no_clearance",
			"deployed_via":      "terraform",
			"last_modified_via": "terraform",
		}
		for _, k := range []string{"bot_fight_mode", "region", "offlabel", "ephemeral_id", "clearance_level"} {
			if v, ok := body[k]; ok && v != nil {
				f.widget[k] = v
			}
		}
		f.widget["domains"] = sortedDomains(f.widget["domains"])
	case r.Method == http.MethodPut && r.URL.Path == item && f.widget != nil:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeAPIError(w, http.StatusBadRequest, 10400, "invalid JSON body: "+err.Error())
			return
		}
		for _, k := range []string{"name", "mode", "domains", "bot_fight_mode", "offlabel", "ephemeral_id", "clearance_level"} {
			if v, ok := body[k]; ok && v != nil {
				f.widget[k] = v
			}
		}
		f.widget["modified_on"] = now
		f.widget["last_modified_via"] = "terraform"
		f.widget["domains"] = sortedDomains(f.widget["domains"])
	case r.Method == http.MethodGet && r.URL.Path == item && f.widget != nil:
	case r.Method == http.MethodDelete && r.URL.Path == item && f.widget != nil:
		defer func() { f.widget = nil }()
	default:
		writeAPIError(w, http.StatusNotFound, 10404, "not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":  true,
		"errors":   []any{},
		"messages": []any{},
		"result":   f.widget,
	})
}

// The API returns domains sorted.
func sortedDomains(v any) []string {
	var out []string
	switch raw := v.(type) {
	case []string:
		out = append(out, raw...)
	case []any:
		for _, d := range raw {
			if s, ok := d.(string); ok {
				out = append(out, s)
			}
		}
	}
	if out == nil {
		out = []string{}
	}
	sort.Strings(out)
	return out
}

func serveSecretTurnstile(t *testing.T) *secretTurnstileAPI {
	t.Helper()
	api := &secretTurnstileAPI{}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func turnstileSecretConfig(domains string) string {
	return `resource "cloudflare_turnstile_widget" "test" {
  account_id = "` + secretTestAccountID + `"
  name       = "secret plan test"
  mode       = "managed"
  region     = "world"
  domains    = [` + domains + `]
}`
}

// GitHub #7459: an in-place update must not plan secret as unknown, since
// the update can't change it. A create, with no secret in state yet, still
// plans it as unknown. A secret rotated outside Terraform reaches state
// through the refresh, and the next update plans the new secret.
func TestTurnstileWidget_SecretKnownAcrossInPlaceUpdate(t *testing.T) {
	api := serveSecretTurnstile(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: turnstileSecretConfig(`"example.com"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(secretTestAddr, plancheck.ResourceActionCreate),
						plancheck.ExpectUnknownValue(secretTestAddr, tfjsonpath.New("secret")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{secretInState(secretTestSecret)},
			},
			{
				Config: turnstileSecretConfig(`"example.com", "example.net"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(secretTestAddr, plancheck.ResourceActionUpdate),
						secretKnownInPlan(secretTestSecret),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{secretInState(secretTestSecret)},
			},
			{
				PreConfig: func() { api.rotateSecret(secretTestRotated) },
				Config:    turnstileSecretConfig(`"example.net", "example.org"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(secretTestAddr, plancheck.ResourceActionUpdate),
						secretKnownInPlan(secretTestRotated),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{secretInState(secretTestRotated)},
			},
		},
	})
}

// After an import, the secret Read stored stays known through the next update.
func TestTurnstileWidget_SecretKnownAfterImport(t *testing.T) {
	api := serveSecretTurnstile(t)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	api.seed(map[string]any{
		"sitekey":           secretTestSitekey,
		"secret":            secretTestSecret,
		"created_on":        now,
		"modified_on":       now,
		"mode":              "managed",
		"domains":           []string{"example.com"},
		"name":              "secret plan test",
		"bot_fight_mode":    false,
		"region":            "world",
		"offlabel":          false,
		"ephemeral_id":      false,
		"clearance_level":   "no_clearance",
		"deployed_via":      "dashboard",
		"last_modified_via": "dashboard",
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             turnstileSecretConfig(`"example.com"`),
				ResourceName:       secretTestAddr,
				ImportState:        true,
				ImportStateId:      secretTestAccountID + "/" + secretTestSitekey,
				ImportStatePersist: true,
			},
			{
				Config: turnstileSecretConfig(`"example.com", "example.net"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(secretTestAddr, plancheck.ResourceActionUpdate),
						secretKnownInPlan(secretTestSecret),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{secretInState(secretTestSecret)},
			},
		},
	})
}

func secretKnownInPlan(secret string) plancheck.PlanCheck {
	return plancheck.ExpectKnownValue(secretTestAddr, tfjsonpath.New("secret"), knownvalue.StringExact(secret))
}

func secretInState(secret string) statecheck.StateCheck {
	return statecheck.ExpectKnownValue(secretTestAddr, tfjsonpath.New("secret"), knownvalue.StringExact(secret))
}
