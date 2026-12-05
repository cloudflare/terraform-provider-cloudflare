package zero_trust_device_posture_rule_test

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
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const omittedFieldsAccountID = "0123456789abcdef0123456789abcdef"

// postureAPI mimics GET, POST, PUT and DELETE /accounts/{id}/devices/posture
// as the device-posture worker serves them.
//
// Create and update store the request as sent. For gateway and warp rules the
// worker forwards it to Access and answers with the rule rebuilt by its Rule
// class, which keeps only id, type and name (src/rules.ts, the default branch
// of the Rule constructor). For other types it forwards to teams-device-api
// and returns that response as is: the stored rule with description "" when
// none was sent, match omitted when empty, and enabled.
//
// GET rebuilds every rule through the Rule class: gateway and warp keep only
// id, type and name, schedule defaults to 5m, match defaults to [], and the
// input keeps only the fields of the type's input class (OsVersionRule,
// AccessListRule).
type postureAPI struct {
	mu     sync.Mutex
	nextID int
	rules  map[string]map[string]any
	writes []map[string]any
}

func newPostureAPI(t *testing.T) *postureAPI {
	t.Helper()
	api := &postureAPI{rules: map[string]map[string]any{}}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func isAccessPostureType(ruleType any) bool {
	return ruleType == "gateway" || ruleType == "warp" || ruleType == "tanium"
}

func copyKeys(from map[string]any, keys ...string) map[string]any {
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := from[k]; ok && v != nil {
			out[k] = v
		}
	}
	return out
}

func (a *postureAPI) store(id string, body map[string]any) {
	rule := map[string]any{"id": id}
	for k, v := range body {
		rule[k] = v
	}
	if !isAccessPostureType(rule["type"]) && rule["description"] == nil {
		rule["description"] = ""
	}
	a.rules[id] = rule
}

func (a *postureAPI) writeResponse(rule map[string]any) map[string]any {
	if isAccessPostureType(rule["type"]) {
		return copyKeys(rule, "id", "type", "name")
	}
	out := map[string]any{
		"id": rule["id"], "type": rule["type"], "name": rule["name"],
		"description": rule["description"], "schedule": rule["schedule"],
		"expiration": rule["expiration"], "input": rule["input"], "enabled": true,
	}
	if m, ok := rule["match"].([]any); ok && len(m) > 0 {
		out["match"] = m
	}
	return out
}

func (a *postureAPI) getResponse(rule map[string]any) map[string]any {
	if isAccessPostureType(rule["type"]) {
		return copyKeys(rule, "id", "type", "name")
	}
	out := copyKeys(rule, "id", "type", "description", "name", "schedule")
	if out["schedule"] == nil {
		out["schedule"] = "5m"
	}
	input, _ := rule["input"].(map[string]any)
	switch rule["type"] {
	case "os_version":
		out["input"] = copyKeys(input, "version", "os_version_extra", "operator", "os_distro_name", "os_distro_revision")
	case "serial_number":
		out["input"] = copyKeys(input, "id")
	default:
		out["input"] = input
	}
	out["match"] = []any{}
	if m, ok := rule["match"].([]any); ok {
		out["match"] = m
	}
	out["expiration"] = rule["expiration"]
	out["enabled"] = true
	return out
}

// setStored changes a stored rule outside Terraform.
func (a *postureAPI) setStored(name, key string, value any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, rule := range a.rules {
		if rule["name"] == name {
			rule[key] = value
		}
	}
}

func (a *postureAPI) setStoredInput(t *testing.T, name, key string, value any) {
	t.Helper()
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, rule := range a.rules {
		if rule["name"] == name {
			input, ok := rule["input"].(map[string]any)
			if !ok {
				t.Fatalf("stored input for %s is %T, want map[string]any", name, rule["input"])
			}
			input[key] = value
		}
	}
}

func (a *postureAPI) lastWrite(name string) (map[string]any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := len(a.writes) - 1; i >= 0; i-- {
		if a.writes[i]["name"] == name {
			return a.writes[i], nil
		}
	}
	return nil, fmt.Errorf("no create or update was sent for %q", name)
}

func writePostureEnvelope(w http.ResponseWriter, status int, result any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": status == http.StatusOK, "errors": []any{}, "messages": []any{}, "result": result,
	})
}

func (a *postureAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	base := "/accounts/" + omittedFieldsAccountID + "/devices/posture"
	id := strings.TrimPrefix(r.URL.Path, base+"/")
	switch {
	case r.URL.Path == base && r.Method == http.MethodPost:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.writes = append(a.writes, body)
		a.nextID++
		id = fmt.Sprintf("00000000-0000-4000-8000-%012d", a.nextID)
		a.store(id, body)
		writePostureEnvelope(w, http.StatusOK, a.writeResponse(a.rules[id]))
	case strings.HasPrefix(r.URL.Path, base+"/") && a.rules[id] == nil:
		writePostureEnvelope(w, http.StatusNotFound, nil)
	case r.Method == http.MethodPut:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.writes = append(a.writes, body)
		a.store(id, body)
		writePostureEnvelope(w, http.StatusOK, a.writeResponse(a.rules[id]))
	case r.Method == http.MethodGet:
		writePostureEnvelope(w, http.StatusOK, a.getResponse(a.rules[id]))
	case r.Method == http.MethodDelete:
		delete(a.rules, id)
		writePostureEnvelope(w, http.StatusOK, nil)
	default:
		http.Error(w, "unexpected request "+r.Method+" "+r.URL.Path, http.StatusBadRequest)
	}
}

func omittedFieldsConfig(gatewayDescription, osVersion string) string {
	return fmt.Sprintf(`
resource "cloudflare_zero_trust_device_posture_rule" "os_version" {
  account_id  = %[1]q
  name        = "posture-macos-min"
  description = "macOS devices must be on a recent version."
  type        = "os_version"
  input = {
    operating_system = "mac"
    version          = %[3]q
    version_operator = ">="
  }
  match = [{ platform = "mac" }]
}

resource "cloudflare_zero_trust_device_posture_rule" "serial_number" {
  account_id  = %[1]q
  name        = "posture-serial-allowlist"
  description = "Device serial number must be on the corporate allowlist."
  type        = "serial_number"
  schedule    = "1h"
  expiration  = "24h"
  input = {
    id = "1cd33889-2c3d-4b5e-8f60-123456789abc"
  }
}

resource "cloudflare_zero_trust_device_posture_rule" "gateway" {
  account_id  = %[1]q
  name        = "Gateway"
  description = %[2]q
  type        = "gateway"
  schedule    = "5m"
}

resource "cloudflare_zero_trust_device_posture_rule" "gateway_expiring" {
  account_id = %[1]q
  name       = "Gateway expiring"
  type       = "gateway"
  schedule   = "10m"
  expiration = "24h"
  match      = [{ platform = "windows" }]
}

resource "cloudflare_zero_trust_device_posture_rule" "gateway_empty_description" {
  account_id  = %[1]q
  name        = "Gateway empty description"
  description = ""
  type        = "gateway"
}

resource "cloudflare_zero_trust_device_posture_rule" "warp" {
  account_id = %[1]q
  name       = "Warp"
  type       = "warp"
}

resource "cloudflare_zero_trust_device_posture_rule" "tanium" {
  account_id = %[1]q
  name       = "Tanium"
  type       = "tanium"
  schedule   = "1h"
  input = {
    connection_id = "12345678-1234-1234-1234-123456789abc"
  }
}
`, omittedFieldsAccountID, gatewayDescription, osVersion)
}

func requirePostureWrite(api *postureAPI, name string, check func(body map[string]any) error) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		body, err := api.lastWrite(name)
		if err != nil {
			return err
		}
		return check(body)
	}
}

// GET leaves out a gateway or warp rule's description, schedule, expiration
// and match (#7461), an os_version rule's input.operating_system and
// input.versionOperator, and answers `match: []` for a rule with no match.
// Each must plan clean after apply and import, and a change made outside
// Terraform must still show as drift.
func TestDevicePostureRuleRefreshKeepsFieldsTheAPIOmits(t *testing.T) {
	api := newPostureAPI(t)
	osVersion := "cloudflare_zero_trust_device_posture_rule.os_version"
	serialNumber := "cloudflare_zero_trust_device_posture_rule.serial_number"
	gateway := "cloudflare_zero_trust_device_posture_rule.gateway"
	gatewayExpiring := "cloudflare_zero_trust_device_posture_rule.gateway_expiring"

	initial := omittedFieldsConfig("Require the Gateway.", "14.8.5")
	updated := omittedFieldsConfig("Require the Gateway, v2.", "15.0.0")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// The post-apply refresh plan must be empty.
				Config: initial,
				Check: resource.ComposeAggregateTestCheckFunc(
					requirePostureWrite(api, "posture-macos-min", func(body map[string]any) error {
						input, _ := body["input"].(map[string]any)
						if input["operating_system"] != "mac" || input["versionOperator"] != ">=" {
							return fmt.Errorf("create input = %v, want operating_system and versionOperator sent", input)
						}
						return nil
					}),
					resource.TestCheckResourceAttr(osVersion, "input.operating_system", "mac"),
					resource.TestCheckResourceAttr(osVersion, "input.version_operator", ">="),
					resource.TestCheckNoResourceAttr(serialNumber, "match"),
					resource.TestCheckResourceAttr(gateway, "description", "Require the Gateway."),
					resource.TestCheckResourceAttr(gateway, "schedule", "5m"),
					resource.TestCheckResourceAttr(gatewayExpiring, "schedule", "10m"),
					resource.TestCheckResourceAttr(gatewayExpiring, "expiration", "24h"),
					resource.TestCheckResourceAttr(gatewayExpiring, "match.0.platform", "windows"),
					resource.TestCheckResourceAttr("cloudflare_zero_trust_device_posture_rule.gateway_empty_description", "description", ""),
					resource.TestCheckNoResourceAttr("cloudflare_zero_trust_device_posture_rule.warp", "description"),
					resource.TestCheckResourceAttr("cloudflare_zero_trust_device_posture_rule.tanium", "schedule", "1h"),
					resource.TestCheckResourceAttr("cloudflare_zero_trust_device_posture_rule.tanium", "input.connection_id", "12345678-1234-1234-1234-123456789abc"),
				),
			},
			{
				Config: updated,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(osVersion, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(gateway, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(serialNumber, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					requirePostureWrite(api, "Gateway", func(body map[string]any) error {
						if body["description"] != "Require the Gateway, v2." {
							return fmt.Errorf("update description = %v, want the new description sent", body["description"])
						}
						return nil
					}),
					resource.TestCheckResourceAttr(gateway, "description", "Require the Gateway, v2."),
					resource.TestCheckResourceAttr(osVersion, "input.version", "15.0.0"),
				),
			},
			{
				// Changes made outside Terraform to fields the API does return.
				PreConfig: func() {
					api.setStoredInput(t, "posture-macos-min", "version", "13.0.0")
					api.setStored("posture-serial-allowlist", "match", []any{map[string]any{"platform": "mac"}})
				},
				Config: updated,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(osVersion, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(serialNumber, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(gateway, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(osVersion, "input.version", "15.0.0"),
					resource.TestCheckNoResourceAttr(serialNumber, "match"),
				),
			},
			{
				// GET returns expiration for other rule types, so clearing it
				// outside Terraform is drift.
				PreConfig: func() {
					api.setStored("posture-serial-allowlist", "expiration", nil)
				},
				Config: updated,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(serialNumber, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(gateway, plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction(gatewayExpiring, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(serialNumber, "schedule", "1h"),
					resource.TestCheckResourceAttr(serialNumber, "expiration", "24h"),
				),
			},
			{
				// The plan after an import block must be a no-op.
				Config:              updated,
				ResourceName:        serialNumber,
				ImportState:         true,
				ImportStateKind:     resource.ImportBlockWithID,
				ImportStateIdPrefix: omittedFieldsAccountID + "/",
			},
		},
	})
}
