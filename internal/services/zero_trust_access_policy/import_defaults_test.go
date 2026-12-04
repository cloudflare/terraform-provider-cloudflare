package zero_trust_access_policy_test

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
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
	fakePolicyAccount = "699d98642c564d2e855e9661899b7252"
	fakePolicyID      = "d3dca6b7-d647-407c-8b7c-0947cf336db7"
	fakePolicyAddr    = "cloudflare_zero_trust_access_policy.test"
)

// fakeAccessPolicyAPI mimics the Access policies service (edgeauth
// model/policy.go) for one reusable policy. A PUT replaces the policy.
// include, exclude and require always come back, as [] when empty. Like
// coalesceBool, coalesceSessionDuration and omitempty, false booleans, an
// empty session_duration, an empty purpose_justification_prompt and an empty
// approval_groups are left out.
// mfa_config comes back with mfa_disabled always set, false when unset. extra
// is merged into every response, for fields the service may return that a
// request didn't set.
type fakeAccessPolicyAPI struct {
	mu     sync.Mutex
	policy map[string]any
	extra  map[string]any
}

func (f *fakeAccessPolicyAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	collection := "/accounts/" + fakePolicyAccount + "/access/policies"
	switch {
	case r.Method == http.MethodPost && r.URL.Path == collection:
		f.store(decodePolicyBody(r))
	case r.Method == http.MethodPut && r.URL.Path == collection+"/"+fakePolicyID:
		f.store(decodePolicyBody(r))
	case r.Method == http.MethodGet && r.URL.Path == collection+"/"+fakePolicyID:
	case r.Method == http.MethodDelete && r.URL.Path == collection+"/"+fakePolicyID:
		f.policy = nil
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q}}`, fakePolicyID)
		return
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, `{"success":false,"errors":[{"code":404,"message":"unexpected %s %s"}],"messages":[],"result":null}`, r.Method, r.URL.Path)
		return
	}
	if f.policy == nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"errors":[{"code":12130,"message":"access.api.error.not_found"}],"messages":[],"result":null}`)
		return
	}
	result := make(map[string]any, len(f.extra)+len(f.policy))
	maps.Copy(result, f.extra)
	maps.Copy(result, f.policy)
	out, _ := json.Marshal(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
	_, _ = w.Write(out)
}

func (f *fakeAccessPolicyAPI) store(body map[string]any) {
	policy := map[string]any{
		"id":         fakePolicyID,
		"name":       body["name"],
		"decision":   body["decision"],
		"reusable":   true,
		"created_at": "2026-11-01T10:00:00Z",
		"updated_at": "2026-11-01T10:00:00Z",
	}
	for _, rules := range []string{"include", "exclude", "require"} {
		value, ok := body[rules].([]any)
		if !ok {
			value = []any{}
		}
		policy[rules] = value
	}
	for _, flag := range []string{"approval_required", "isolation_required", "purpose_justification_required"} {
		if body[flag] == true {
			policy[flag] = true
		}
	}
	if duration, ok := body["session_duration"].(string); ok && duration != "" {
		policy["session_duration"] = duration
	}
	if prompt, ok := body["purpose_justification_prompt"].(string); ok && prompt != "" {
		policy["purpose_justification_prompt"] = prompt
	}
	if groups, ok := body["approval_groups"].([]any); ok && len(groups) > 0 {
		policy["approval_groups"] = groups
	}
	if mfa, ok := body["mfa_config"].(map[string]any); ok {
		policy["mfa_config"] = map[string]any{
			"allowed_authenticators": mfa["allowed_authenticators"],
			"session_duration":       mfa["session_duration"],
			"mfa_disabled":           mfa["mfa_disabled"] == true,
		}
	}
	f.policy = policy
}

func decodePolicyBody(r *http.Request) map[string]any {
	raw, _ := io.ReadAll(r.Body)
	body := map[string]any{}
	_ = json.Unmarshal(raw, &body)
	return body
}

func serveFakeAccessPolicy(t *testing.T) *fakeAccessPolicyAPI {
	t.Helper()
	api := &fakeAccessPolicyAPI{}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func accessPolicyConfig(extra string) string {
	return fmt.Sprintf(`resource "cloudflare_zero_trust_access_policy" "test" {
  account_id = %q
  name       = "everyone"
  decision   = "allow"
  include    = [{ everyone = {} }]
%s
}`, fakePolicyAccount, extra)
}

const emptyExcludeAndRequire = `  exclude    = []
  require    = []`

func importPolicyStep(config string) resource.TestStep {
	return resource.TestStep{
		Config:             config,
		ResourceName:       fakePolicyAddr,
		ImportState:        true,
		ImportStateId:      fakePolicyAccount + "/" + fakePolicyID,
		ImportStatePersist: true,
	}
}

func expectEmptyPolicyPlan(config string) resource.TestStep {
	return resource.TestStep{
		Config: config,
		ConfigPlanChecks: resource.ConfigPlanChecks{
			PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
		},
	}
}

func storeEveryonePolicy(api *fakeAccessPolicyAPI, fields map[string]any) {
	body := map[string]any{
		"name":     "everyone",
		"decision": "allow",
		"include":  []any{map[string]any{"everyone": map[string]any{}}},
	}
	maps.Copy(body, fields)
	api.store(body)
}

func expectPolicyUpdate(config string, check resource.TestCheckFunc) resource.TestStep {
	return resource.TestStep{
		Config: config,
		ConfigPlanChecks: resource.ConfigPlanChecks{
			PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(fakePolicyAddr, plancheck.ResourceActionUpdate)},
		},
		Check: check,
	}
}

// checkStoredPolicy checks a field of the policy the fake holds. want nil
// means the field is left out.
func checkStoredPolicy(api *fakeAccessPolicyAPI, field string, want any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		api.mu.Lock()
		defer api.mu.Unlock()
		got, ok := api.policy[field]
		if want == nil && ok {
			return fmt.Errorf("stored %s = %v, want it left out", field, got)
		}
		if want != nil && fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("stored %s = %v, want %v", field, got, want)
		}
		return nil
	}
}

// The service returns exclude and require as [] when the policy has none. A
// config that sets them to [], or leaves them out, imports and plans clean.
func TestAccessPolicyImportEmptyRuleSetsPlansClean(t *testing.T) {
	for name, config := range map[string]string{
		"configured as []": accessPolicyConfig(emptyExcludeAndRequire),
		"left out":         accessPolicyConfig(""),
	} {
		t.Run(name, func(t *testing.T) {
			api := serveFakeAccessPolicy(t)
			storeEveryonePolicy(api, nil)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					importPolicyStep(config),
					expectEmptyPolicyPlan(config),
				},
			})
		})
	}
}

// If the service returns false or an empty approval_groups for fields a
// config leaves out, Read keeps them null after a create, so an import does
// too. The service omits them today, but is meant to start returning explicit
// false for some accounts.
func TestAccessPolicyImportFalseAndEmptyFieldsPlansClean(t *testing.T) {
	api := serveFakeAccessPolicy(t)
	storeEveryonePolicy(api, nil)
	api.extra = map[string]any{
		"approval_required":              false,
		"isolation_required":             false,
		"purpose_justification_required": false,
		"approval_groups":                []any{},
	}
	config := accessPolicyConfig("")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importPolicyStep(config),
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(fakePolicyAddr, "approval_required"),
					resource.TestCheckNoResourceAttr(fakePolicyAddr, "isolation_required"),
					resource.TestCheckNoResourceAttr(fakePolicyAddr, "purpose_justification_required"),
					resource.TestCheckNoResourceAttr(fakePolicyAddr, "approval_groups.#"),
				),
			},
		},
	})
}

// Created from the same configs, the policies plan clean, and adding and
// removing an exclude rule converges.
func TestAccessPolicyEmptyRuleSetsRoundTrip(t *testing.T) {
	serveFakeAccessPolicy(t)
	empty := accessPolicyConfig(emptyExcludeAndRequire)
	omitted := accessPolicyConfig("")
	withExclude := accessPolicyConfig(`  exclude    = [{ email = { email = "blocked@example.com" } }]`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: empty},
			expectEmptyPolicyPlan(empty),
			{Config: omitted},
			expectEmptyPolicyPlan(omitted),
			{
				Config: withExclude,
				Check:  resource.TestCheckResourceAttr(fakePolicyAddr, "exclude.#", "1"),
			},
			expectEmptyPolicyPlan(withExclude),
			{
				Config: omitted,
				Check:  resource.TestCheckNoResourceAttr(fakePolicyAddr, "exclude.#"),
			},
			expectEmptyPolicyPlan(omitted),
		},
	})
}

// A config that sets approval_required = false after an import that read
// false plans one update, then converges.
func TestAccessPolicyImportExplicitFalseConverges(t *testing.T) {
	api := serveFakeAccessPolicy(t)
	storeEveryonePolicy(api, nil)
	api.extra = map[string]any{"approval_required": false}
	config := accessPolicyConfig(`  approval_required = false`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importPolicyStep(config),
			expectPolicyUpdate(config, resource.TestCheckResourceAttr(fakePolicyAddr, "approval_required", "false")),
			expectEmptyPolicyPlan(config),
		},
	})
}

// The service renders mfa_disabled = false when a request leaves it out, as a
// create's Read does, so a config without it imports clean.
func TestAccessPolicyImportMfaConfigPlansClean(t *testing.T) {
	api := serveFakeAccessPolicy(t)
	storeEveryonePolicy(api, map[string]any{"mfa_config": map[string]any{
		"allowed_authenticators": []any{"totp"},
		"session_duration":       "12h",
	}})
	config := accessPolicyConfig(`  mfa_config = {
    allowed_authenticators = ["totp"]
    session_duration       = "12h"
  }`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importPolicyStep(config),
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckNoResourceAttr(fakePolicyAddr, "mfa_config.mfa_disabled"),
			},
		},
	})
}

// A session_duration the policy holds, such as the "24h" older provider
// versions sent by default, imports as is: a config that sets it plans clean,
// and one that leaves it out plans the update that clears it.
func TestAccessPolicyImportSessionDuration(t *testing.T) {
	withDuration := accessPolicyConfig(`  session_duration = "24h"`)
	omitted := accessPolicyConfig("")
	t.Run("configured", func(t *testing.T) {
		api := serveFakeAccessPolicy(t)
		storeEveryonePolicy(api, map[string]any{"session_duration": "24h"})
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				importPolicyStep(withDuration),
				expectEmptyPolicyPlan(withDuration),
			},
		})
	})
	t.Run("left out", func(t *testing.T) {
		api := serveFakeAccessPolicy(t)
		storeEveryonePolicy(api, map[string]any{"session_duration": "24h"})
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				importPolicyStep(omitted),
				expectPolicyUpdate(omitted, checkStoredPolicy(api, "session_duration", nil)),
				expectEmptyPolicyPlan(omitted),
			},
		})
	})
}

// An empty rule set kept from an import still shows a rule added outside
// Terraform, and the update clears it.
func TestAccessPolicyImportedEmptyRuleSetShowsDrift(t *testing.T) {
	api := serveFakeAccessPolicy(t)
	storeEveryonePolicy(api, nil)
	config := accessPolicyConfig("")
	blocked := []any{map[string]any{"email": map[string]any{"email": "blocked@example.com"}}}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			importPolicyStep(config),
			{
				PreConfig: func() { storeEveryonePolicy(api, map[string]any{"exclude": blocked}) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(fakePolicyAddr, plancheck.ResourceActionUpdate)},
				},
				Check: checkStoredPolicy(api, "exclude", []any{}),
			},
			expectEmptyPolicyPlan(config),
		},
	})
}
