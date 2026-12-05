package zero_trust_gateway_policy_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const fakeGatewayRuleID = "f174e90a-fafe-4643-bbbc-4a0ed4fc8415"

// fakeGatewayRulesAPI mimics access-resolver-account-service for one rule.
// PUT replaces the whole rule, so an omitted rule_settings, schedule or
// expiration clears it, and bumps version and updated_at. Responses always carry rule_settings, as {} when the
// rule has none, and leave schedule and expiration out when unset. Settings
// values that are false or empty are left out, like the service's omitempty
// fields.
type fakeGatewayRulesAPI struct {
	mu      sync.Mutex
	rule    map[string]any
	lastPut map[string]any
}

func (f *fakeGatewayRulesAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")

	switch {
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/gateway/rules"):
		f.rule = f.store(decodeBody(r), nil)
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/gateway/rules/"+fakeGatewayRuleID):
		body := decodeBody(r)
		f.lastPut = body
		f.rule = f.store(body, f.rule)
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/gateway/rules/"+fakeGatewayRuleID):
	case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/gateway/rules/"+fakeGatewayRuleID):
		f.rule = nil
		fmt.Fprint(w, `{"success":true,"errors":[],"messages":[],"result":{}}`)
		return
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, `{"success":false,"errors":[{"code":404,"message":"unexpected %s %s"}],"messages":[],"result":null}`, r.Method, r.URL.Path)
		return
	}

	if f.rule == nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"errors":[{"code":2056,"message":"rule not found"}],"messages":[],"result":null}`)
		return
	}
	out, _ := json.Marshal(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": f.rule})
	_, _ = w.Write(out)
}

func (f *fakeGatewayRulesAPI) store(body, old map[string]any) map[string]any {
	version := 1.0
	precedence := any(1000.0)
	if old != nil {
		if v, ok := old["version"].(float64); ok {
			version = v + 1
		}
		precedence = old["precedence"]
	}
	if p, ok := body["precedence"]; ok {
		precedence = p
	}
	rule := map[string]any{
		"id":             fakeGatewayRuleID,
		"name":           body["name"],
		"description":    stringOr(body["description"]),
		"precedence":     precedence,
		"enabled":        body["enabled"] == true,
		"action":         body["action"],
		"filters":        body["filters"],
		"traffic":        stringOr(body["traffic"]),
		"identity":       stringOr(body["identity"]),
		"device_posture": stringOr(body["device_posture"]),
		"version":        version,
		"created_at":     "2026-11-05T10:00:00Z",
		"updated_at":     fmt.Sprintf("2026-11-05T10:%02d:00Z", int(version)-1),
		"deleted_at":     nil,
		"source_account": "699d98642c564d2e855e9661899b7252",
		"sharable":       true,
		"rule_settings":  withoutEmptyValues(body["rule_settings"]),
	}
	// Every biso_admin_controls field is omitempty in the service, and a null
	// decodes as unset.
	if settings, ok := rule["rule_settings"].(map[string]any); ok {
		if controls, ok := settings["biso_admin_controls"]; ok {
			settings["biso_admin_controls"] = withoutEmptyValues(controls)
		}
	}
	// The service computes warning_status on every render, for example when a
	// rule uses the host selector while the account has it turned off.
	if strings.Contains(stringOr(body["traffic"]), "http.request.host") {
		rule["warning_status"] = "host selector is disabled for this account"
	}
	if schedule, ok := body["schedule"].(map[string]any); ok {
		rendered := withoutEmptyValues(schedule)
		rendered["time_zone"] = stringOr(schedule["time_zone"])
		rule["schedule"] = rendered
	}
	if expiration, ok := body["expiration"].(map[string]any); ok {
		rendered := withoutEmptyValues(expiration)
		rendered["expired"] = false
		rule["expiration"] = rendered
	}
	return rule
}

func decodeBody(r *http.Request) map[string]any {
	raw, _ := io.ReadAll(r.Body)
	body := map[string]any{}
	_ = json.Unmarshal(raw, &body)
	return body
}

func stringOr(v any) string {
	s, _ := v.(string)
	return s
}

func withoutEmptyValues(v any) map[string]any {
	out := map[string]any{}
	in, _ := v.(map[string]any)
	for key, value := range in {
		if value == nil || value == false || value == "" {
			continue
		}
		out[key] = value
	}
	return out
}

func serveFakeGatewayRules(t *testing.T) *fakeGatewayRulesAPI {
	t.Helper()
	api := &fakeGatewayRulesAPI{}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func gatewayPolicyConfig(extra string) string {
	return gatewayPolicyConfigWithoutDescription(`
  description = "Block example.com"` + extra)
}

func gatewayPolicyConfigWithoutDescription(extra string) string {
	return fmt.Sprintf(`resource "cloudflare_zero_trust_gateway_policy" "test" {
  account_id  = "699d98642c564d2e855e9661899b7252"
  name        = "block example"
  action      = "block"
  enabled     = true
  filters     = ["dns"]
  traffic     = "any(dns.domains[*] == \"example.com\")"
%s
}`, extra)
}

const gatewayPolicyAllOptional = `
  rule_settings = {
    block_page_enabled = true
    block_reason       = "Blocked by policy"
  }
  schedule = {
    mon       = "08:00-12:30,13:30-17:00"
    time_zone = "America/Chicago"
  }
  expiration = {
    expires_at = "2030-01-01T00:00:00Z"
    duration   = 10
  }
`

const gatewayPolicyAddr = "cloudflare_zero_trust_gateway_policy.test"

func TestZeroTrustGatewayPolicy_OmittedRuleSettingsPlansClean(t *testing.T) {
	serveFakeGatewayRules(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: gatewayPolicyConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "rule_settings"),
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "schedule"),
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "expiration"),
				),
			},
			{
				Config: gatewayPolicyConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestZeroTrustGatewayPolicy_RemovingOptionalObjectsClearsThem(t *testing.T) {
	api := serveFakeGatewayRules(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: gatewayPolicyConfig(gatewayPolicyAllOptional),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "rule_settings.block_reason", "Blocked by policy"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "schedule.mon", "08:00-12:30,13:30-17:00"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "expiration.expires_at", "2030-01-01T00:00:00Z"),
				),
			},
			{
				Config: gatewayPolicyConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(gatewayPolicyAddr, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("rule_settings"), knownvalue.Null()),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("schedule"), knownvalue.Null()),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("expiration"), knownvalue.Null()),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(*terraform.State) error {
						api.mu.Lock()
						defer api.mu.Unlock()
						// The service decodes null the same as an omitted field.
						for _, key := range []string{"rule_settings", "schedule", "expiration"} {
							if value := api.lastPut[key]; value != nil {
								return fmt.Errorf("PUT body still sets %s: %v", key, value)
							}
						}
						return nil
					},
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "rule_settings"),
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "schedule"),
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "expiration"),
				),
			},
			{
				Config: gatewayPolicyConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestZeroTrustGatewayPolicy_ConfiguredOptionalObjectsRoundTrip(t *testing.T) {
	serveFakeGatewayRules(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: gatewayPolicyConfig(gatewayPolicyAllOptional),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "rule_settings.block_page_enabled", "true"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "rule_settings.block_reason", "Blocked by policy"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "schedule.time_zone", "America/Chicago"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "expiration.duration", "10"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "expiration.expired", "false"),
				),
			},
			{
				Config: gatewayPolicyConfig(gatewayPolicyAllOptional),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestZeroTrustGatewayPolicy_EmptyObjectsPlanClean(t *testing.T) {
	serveFakeGatewayRules(t)
	config := gatewayPolicyConfig(`
  rule_settings = {}
  schedule      = {}
`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(gatewayPolicyAddr, "rule_settings.%"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "schedule.time_zone", ""),
				),
			},
		},
	})
}

func TestZeroTrustGatewayPolicy_UnsetStringDefaultsPlanClean(t *testing.T) {
	serveFakeGatewayRules(t)
	config := gatewayPolicyConfigWithoutDescription(`
  schedule = {
    mon = "08:00-12:30,13:30-17:00"
  }
`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "description", ""),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "schedule.time_zone", ""),
				),
			},
		},
	})
}

// earlierProvider stands in for provider versions before the
// rule_settings = {} flag. It sets no private state, and its Read returns the
// state it's given. Those versions kept rule_settings as {} in state on
// refresh, whether or not the config set it.
type earlierProvider struct {
	tfprotov6.ProviderServer
}

func (s earlierProvider) PlanResourceChange(ctx context.Context, req *tfprotov6.PlanResourceChangeRequest) (*tfprotov6.PlanResourceChangeResponse, error) {
	resp, err := s.ProviderServer.PlanResourceChange(ctx, req)
	if resp != nil {
		resp.PlannedPrivate = nil
	}
	return resp, err
}

func (s earlierProvider) ApplyResourceChange(ctx context.Context, req *tfprotov6.ApplyResourceChangeRequest) (*tfprotov6.ApplyResourceChangeResponse, error) {
	resp, err := s.ProviderServer.ApplyResourceChange(ctx, req)
	if resp != nil {
		resp.Private = nil
	}
	return resp, err
}

func (s earlierProvider) ReadResource(_ context.Context, req *tfprotov6.ReadResourceRequest) (*tfprotov6.ReadResourceResponse, error) {
	return &tfprotov6.ReadResourceResponse{NewState: req.CurrentState}, nil
}

var earlierProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"cloudflare": func() (tfprotov6.ProviderServer, error) {
		server, err := acctest.TestAccProtoV6ProviderFactories["cloudflare"]()
		return earlierProvider{server}, err
	},
}

// Upgrade from a provider version that stored rule_settings as {} for a
// config without rule_settings.
func TestZeroTrustGatewayPolicy_UpgradeWithEmptyRuleSettingsInStatePlansClean(t *testing.T) {
	serveFakeGatewayRules(t)
	resource.UnitTest(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: earlierProviderFactories,
				Config:                   gatewayPolicyConfig("\n  rule_settings = {}\n"),
			},
			{
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Config:                   gatewayPolicyConfig(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "rule_settings"),
			},
		},
	})
}

// An explicit rule_settings = {} written by an earlier provider version has no
// flag yet: one update records it, then plans are clean.
func TestZeroTrustGatewayPolicy_UpgradeWithExplicitEmptyRuleSettingsUpdatesOnce(t *testing.T) {
	api := serveFakeGatewayRules(t)
	config := gatewayPolicyConfig("\n  rule_settings = {}\n")
	resource.UnitTest(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: earlierProviderFactories,
				Config:                   config,
			},
			{
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(gatewayPolicyAddr, plancheck.ResourceActionUpdate),
					},
				},
				Check: func(*terraform.State) error {
					api.mu.Lock()
					defer api.mu.Unlock()
					if settings, ok := api.lastPut["rule_settings"].(map[string]any); !ok || len(settings) != 0 {
						return fmt.Errorf("PUT rule_settings = %v, want {}", api.lastPut["rule_settings"])
					}
					return nil
				},
			},
			{
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// The service leaves ignore_cname_category_matches out of a GET when it's
// false (omitempty), and a PUT that omits it or sends null stores false. So an
// omitted value stays null in state, and setting it to true round-trips.
func TestZeroTrustGatewayPolicy_IgnoreCNAMECategoryMatchesPlansClean(t *testing.T) {
	api := serveFakeGatewayRules(t)
	omitted := gatewayPolicyConfig(`
  rule_settings = {
    block_reason = "Blocked by policy"
  }
`)
	enabled := gatewayPolicyConfig(`
  rule_settings = {
    block_reason                  = "Blocked by policy"
    ignore_cname_category_matches = true
  }
`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: omitted,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "rule_settings.block_reason", "Blocked by policy"),
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "rule_settings.ignore_cname_category_matches"),
				),
			},
			{
				Config: omitted,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: enabled,
				Check:  resource.TestCheckResourceAttr(gatewayPolicyAddr, "rule_settings.ignore_cname_category_matches", "true"),
			},
			{
				Config: enabled,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: omitted,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "rule_settings.ignore_cname_category_matches"),
					func(*terraform.State) error {
						api.mu.Lock()
						defer api.mu.Unlock()
						settings, _ := api.lastPut["rule_settings"].(map[string]any)
						if v := settings["ignore_cname_category_matches"]; v != nil {
							return fmt.Errorf("PUT ignore_cname_category_matches = %v, want it absent or null", v)
						}
						stored, ok := api.rule["rule_settings"].(map[string]any)
						if !ok {
							return fmt.Errorf("stored rule_settings = %T, want map[string]any", api.rule["rule_settings"])
						}
						if _, ok := stored["ignore_cname_category_matches"]; ok {
							return fmt.Errorf("stored rule_settings = %v, want no ignore_cname_category_matches", api.rule["rule_settings"])
						}
						return nil
					},
				),
			},
			{
				Config: omitted,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// bisoControls returns the biso_admin_controls the fake stored for the rule.
func (f *fakeGatewayRulesAPI) bisoControls() (map[string]any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	settings, ok := f.rule["rule_settings"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("stored rule_settings = %T, want map[string]any", f.rule["rule_settings"])
	}
	controls, ok := settings["biso_admin_controls"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("stored biso_admin_controls = %T, want map[string]any", settings["biso_admin_controls"])
	}
	return controls, nil
}

func checkStoredBISOVersion(api *fakeGatewayRulesAPI, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		controls, err := api.bisoControls()
		if err != nil {
			return err
		}
		got, sent := controls["version"]
		switch {
		case want == "" && sent:
			return fmt.Errorf("stored biso_admin_controls.version = %v, want it left out", got)
		case want != "" && got != want:
			return fmt.Errorf("stored biso_admin_controls.version = %v, want %q", got, want)
		}
		return nil
	}
}

// The service stores biso_admin_controls.version as sent and leaves it out of
// responses when unset; the edge reads a missing version as v1. So a rule
// whose controls have no version, here one created outside Terraform, imports
// and plans clean against a config that leaves version out.
func TestZeroTrustGatewayPolicy_ImportedBISOControlsWithoutVersionPlanClean(t *testing.T) {
	for _, tc := range []struct {
		name     string
		action   string
		stored   map[string]any
		settings string
	}{
		{
			name:     "off rule with empty controls",
			action:   "off",
			stored:   map[string]any{},
			settings: "biso_admin_controls = {}",
		},
		{
			name:     "isolate rule with v1 controls",
			action:   "isolate",
			stored:   map[string]any{"dp": true},
			settings: "biso_admin_controls = { dp = true }",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := serveFakeGatewayRules(t)
			api.rule = api.store(map[string]any{
				"name":          "block example",
				"description":   "Block example.com",
				"action":        tc.action,
				"enabled":       true,
				"filters":       []any{"http"},
				"traffic":       `any(http.request.domains[*] == "example.com")`,
				"rule_settings": map[string]any{"biso_admin_controls": tc.stored},
			}, nil)
			config := fmt.Sprintf(`resource "cloudflare_zero_trust_gateway_policy" "test" {
  account_id    = "699d98642c564d2e855e9661899b7252"
  name          = "block example"
  description   = "Block example.com"
  action        = %q
  enabled       = true
  filters       = ["http"]
  traffic       = "any(http.request.domains[*] == \"example.com\")"
  rule_settings = { %s }
}`, tc.action, tc.settings)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:             config,
						ResourceName:       gatewayPolicyAddr,
						ImportState:        true,
						ImportStateId:      "699d98642c564d2e855e9661899b7252/" + fakeGatewayRuleID,
						ImportStatePersist: true,
					},
					{
						Config: config,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
						},
						Check: resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "rule_settings.biso_admin_controls.version"),
					},
				},
			})
		})
	}
}

// An omitted version is not sent, a configured one round-trips, and removing
// it from config clears it.
func TestZeroTrustGatewayPolicy_BISOControlsVersionRoundTrip(t *testing.T) {
	api := serveFakeGatewayRules(t)
	withVersion := func(version string) string {
		return gatewayPolicyConfig(fmt.Sprintf(`
  rule_settings = {
    biso_admin_controls = {
      printing = "disabled"%s
    }
  }
`, version))
	}
	omitted := withVersion("")
	v2 := withVersion("\n      version  = \"v2\"")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: omitted,
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredBISOVersion(api, ""),
					resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "rule_settings.biso_admin_controls.version"),
				),
			},
			{
				Config: omitted,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: v2,
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredBISOVersion(api, "v2"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "rule_settings.biso_admin_controls.version", "v2"),
				),
			},
			{
				Config: v2,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: omitted,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(gatewayPolicyAddr, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("rule_settings").AtMapKey("biso_admin_controls").AtMapKey("version"), knownvalue.Null()),
					},
				},
				Check: checkStoredBISOVersion(api, ""),
			},
			{
				Config: omitted,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// Earlier provider versions sent version = "v1" whenever config left it out,
// so their rules have it stored. The first plan after upgrading clears it in
// one update, which the edge reads the same way, and then plans are clean.
func TestZeroTrustGatewayPolicy_StoredDefaultBISOVersionUpdatesOnce(t *testing.T) {
	api := serveFakeGatewayRules(t)
	api.rule = api.store(map[string]any{
		"name":          "block example",
		"description":   "Block example.com",
		"action":        "block",
		"enabled":       true,
		"filters":       []any{"dns"},
		"traffic":       `any(dns.domains[*] == "example.com")`,
		"rule_settings": map[string]any{"biso_admin_controls": map[string]any{"version": "v1"}},
	}, nil)
	config := gatewayPolicyConfig("\n  rule_settings = { biso_admin_controls = {} }\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       gatewayPolicyAddr,
				ImportState:        true,
				ImportStateId:      "699d98642c564d2e855e9661899b7252/" + fakeGatewayRuleID,
				ImportStatePersist: true,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(gatewayPolicyAddr, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkStoredBISOVersion(api, ""),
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
