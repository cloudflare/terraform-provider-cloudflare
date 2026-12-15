// This file is intentionally NOT code-generated.

package zero_trust_tunnel_cloudflared_config_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_tunnel_cloudflared_config"
)

const (
	sniTestAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	sniTestTunnelID  = "f70ff985-a4ef-4643-bbbc-4a0ed4fc8415"
	sniTestResource  = "cloudflare_zero_trust_tunnel_cloudflared_config.test"
)

// tunnelConfigAPI mimics /accounts/{account_id}/cfd_tunnel/{tunnel_id}/configurations.
// PUT stores the request's config and returns it, GET returns the stored
// config, and both add "originRequest": {} and "warp-routing": {} when the
// config has none, as the API does.
type tunnelConfigAPI struct {
	t      *testing.T
	mu     sync.Mutex
	config map[string]any
	puts   []map[string]any
}

func newTunnelConfigAPI(t *testing.T, config map[string]any) *tunnelConfigAPI {
	t.Helper()
	api := &tunnelConfigAPI{t: t, config: config}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *tunnelConfigAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if r.URL.Path != "/accounts/"+sniTestAccountID+"/cfd_tunnel/"+sniTestTunnelID+"/configurations" {
		a.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		http.Error(w, "unexpected request", http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodPut:
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			a.t.Errorf("PUT body is not JSON: %s", raw)
		}
		a.puts = append(a.puts, body)
		config, _ := body["config"].(map[string]any)
		a.config = config
		a.writeConfig(w)
	case http.MethodGet:
		a.writeConfig(w)
	case http.MethodDelete:
		a.config = nil
		a.writeConfig(w)
	default:
		a.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		http.Error(w, "unexpected request", http.StatusMethodNotAllowed)
	}
}

func (a *tunnelConfigAPI) writeConfig(w http.ResponseWriter) {
	config := map[string]any{}
	for k, v := range a.config {
		config[k] = v
	}
	if _, ok := config["originRequest"]; !ok {
		config["originRequest"] = map[string]any{}
	}
	if _, ok := config["warp-routing"]; !ok {
		config["warp-routing"] = map[string]any{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":  true,
		"errors":   []any{},
		"messages": []any{},
		"result": map[string]any{
			"tunnel_id":  sniTestTunnelID,
			"version":    len(a.puts),
			"config":     config,
			"source":     "cloudflare",
			"created_at": "2026-01-01T00:00:00Z",
		},
	})
}

// lastPutMatchSNItoHost returns matchSNItoHost from the last PUT, for
// config.originRequest and for config.ingress[0].originRequest.
func (a *tunnelConfigAPI) lastPutMatchSNItoHost(t *testing.T) (top, ingress any) {
	t.Helper()
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.puts) == 0 {
		t.Fatal("no PUT was made")
	}
	config, _ := a.puts[len(a.puts)-1]["config"].(map[string]any)
	if or, ok := config["originRequest"].(map[string]any); ok {
		top = or["matchSNItoHost"]
	}
	if rules, ok := config["ingress"].([]any); ok && len(rules) > 0 {
		rule, _ := rules[0].(map[string]any)
		if or, ok := rule["originRequest"].(map[string]any); ok {
			ingress = or["matchSNItoHost"]
		}
	}
	return top, ingress
}

func (a *tunnelConfigAPI) putCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.puts)
}

func sniTestConfig(attribute string) string {
	return fmt.Sprintf(`
resource "cloudflare_zero_trust_tunnel_cloudflared_config" "test" {
  account_id = %[1]q
  tunnel_id  = %[2]q
  config = {
    origin_request = {
      %[3]s = true
    }
    ingress = [
      {
        hostname = "app.example.com"
        service  = "https://localhost:8443"
        origin_request = {
          %[3]s = true
        }
      },
      {
        service = "http_status:404"
      }
    ]
  }
}
`, sniTestAccountID, sniTestTunnelID, attribute)
}

var (
	sniTopPath     = tfjsonpath.New("config").AtMapKey("origin_request")
	sniIngressPath = tfjsonpath.New("config").AtMapKey("ingress").AtSliceIndex(0).AtMapKey("origin_request")
)

func expectMatchSNIToHost(preferred, deprecated knownvalue.Check) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue(sniTestResource, sniTopPath.AtMapKey("match_sni_to_host"), preferred),
		statecheck.ExpectKnownValue(sniTestResource, sniTopPath.AtMapKey("match_sn_ito_host"), deprecated),
		statecheck.ExpectKnownValue(sniTestResource, sniIngressPath.AtMapKey("match_sni_to_host"), preferred),
		statecheck.ExpectKnownValue(sniTestResource, sniIngressPath.AtMapKey("match_sn_ito_host"), deprecated),
	}
}

// checkLastPut checks that the step made PUT number wantPuts, and that it sent
// matchSNItoHost = true in both origin_request blocks.
func checkLastPut(t *testing.T, api *tunnelConfigAPI, wantPuts int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if n := api.putCount(); n != wantPuts {
			return fmt.Errorf("made %d PUTs, want %d", n, wantPuts)
		}
		top, ingress := api.lastPutMatchSNItoHost(t)
		if top != true || ingress != true {
			return fmt.Errorf("last PUT sent matchSNItoHost %v at config.originRequest and %v at ingress[0].originRequest, want true for both", top, ingress)
		}
		return nil
	}
}

// TestTunnelConfigMatchSNIToHostPreferredName: match_sni_to_host is sent as
// matchSNItoHost, stays under match_sni_to_host in state, and plans clean.
func TestTunnelConfigMatchSNIToHostPreferredName(t *testing.T) {
	api := newTunnelConfigAPI(t, nil)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            sniTestConfig("match_sni_to_host"),
				Check:             checkLastPut(t, api, 1),
				ConfigStateChecks: expectMatchSNIToHost(knownvalue.Bool(true), knownvalue.Null()),
			},
			{
				Config: sniTestConfig("match_sni_to_host"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestTunnelConfigMatchSNIToHostDeprecatedName: an existing config with
// match_sn_ito_host still sends matchSNItoHost, keeps the deprecated name in
// state, and plans clean.
func TestTunnelConfigMatchSNIToHostDeprecatedName(t *testing.T) {
	api := newTunnelConfigAPI(t, nil)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            sniTestConfig("match_sn_ito_host"),
				Check:             checkLastPut(t, api, 1),
				ConfigStateChecks: expectMatchSNIToHost(knownvalue.Null(), knownvalue.Bool(true)),
			},
			{
				Config: sniTestConfig("match_sn_ito_host"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestTunnelConfigMatchSNIToHostRenameInConfig: switching a config from
// match_sn_ito_host to match_sni_to_host keeps sending true and moves the
// value to the new name in state.
func TestTunnelConfigMatchSNIToHostRenameInConfig(t *testing.T) {
	api := newTunnelConfigAPI(t, nil)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: sniTestConfig("match_sn_ito_host"),
			},
			{
				Config:            sniTestConfig("match_sni_to_host"),
				Check:             checkLastPut(t, api, 2),
				ConfigStateChecks: expectMatchSNIToHost(knownvalue.Bool(true), knownvalue.Null()),
			},
			{
				Config: sniTestConfig("match_sni_to_host"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestTunnelConfigMatchSNIToHostImport: importing a tunnel whose config has
// matchSNItoHost fills match_sni_to_host, and a config that uses the new name
// plans clean after import and after a refresh.
func TestTunnelConfigMatchSNIToHostImport(t *testing.T) {
	originRequest := func() map[string]any { return map[string]any{"matchSNItoHost": true} }
	api := newTunnelConfigAPI(t, map[string]any{
		"originRequest": originRequest(),
		"ingress": []any{
			map[string]any{"hostname": "app.example.com", "service": "https://localhost:8443", "originRequest": originRequest()},
			map[string]any{"service": "http_status:404"},
		},
	})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             sniTestConfig("match_sni_to_host"),
				ResourceName:       sniTestResource,
				ImportState:        true,
				ImportStateId:      sniTestAccountID + "/" + sniTestTunnelID,
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("imported %d resources, want 1", len(states))
					}
					attrs := states[0].Attributes
					for _, prefix := range []string{"config.origin_request.", "config.ingress.0.origin_request."} {
						if got := attrs[prefix+"match_sni_to_host"]; got != "true" {
							return fmt.Errorf("%smatch_sni_to_host = %q, want true", prefix, got)
						}
						if got, ok := attrs[prefix+"match_sn_ito_host"]; ok && got != "" {
							return fmt.Errorf("%smatch_sn_ito_host = %q, want null", prefix, got)
						}
					}
					return nil
				},
			},
			{
				Config: sniTestConfig("match_sni_to_host"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(sniTestResource, "config.origin_request.match_sni_to_host", "true"),
					resource.TestCheckNoResourceAttr(sniTestResource, "config.origin_request.match_sn_ito_host"),
					resource.TestCheckResourceAttr(sniTestResource, "config.ingress.0.origin_request.match_sni_to_host", "true"),
					resource.TestCheckNoResourceAttr(sniTestResource, "config.ingress.0.origin_request.match_sn_ito_host"),
				),
			},
		},
	})
	if n := api.putCount(); n != 0 {
		t.Errorf("made %d PUTs, want none", n)
	}
}

// TestTunnelConfigMatchSNIToHostDataSource: the data source fills both names
// from matchSNItoHost, and leaves both null where origin_request is absent.
func TestTunnelConfigMatchSNIToHostDataSource(t *testing.T) {
	newTunnelConfigAPI(t, map[string]any{
		"originRequest": map[string]any{"matchSNItoHost": true},
		"ingress": []any{
			map[string]any{"hostname": "app.example.com", "service": "https://localhost:8443", "originRequest": map[string]any{"matchSNItoHost": true}},
			map[string]any{"service": "http_status:404"},
		},
	})
	const name = "data.cloudflare_zero_trust_tunnel_cloudflared_config.test"
	var checks []statecheck.StateCheck
	for _, p := range []tfjsonpath.Path{sniTopPath, sniIngressPath} {
		for _, attribute := range []string{"match_sni_to_host", "match_sn_ito_host"} {
			checks = append(checks, statecheck.ExpectKnownValue(name, p.AtMapKey(attribute), knownvalue.Bool(true)))
		}
	}
	checks = append(checks, statecheck.ExpectKnownValue(name, tfjsonpath.New("config").AtMapKey("ingress").AtSliceIndex(1).AtMapKey("origin_request"), knownvalue.Null()))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "cloudflare_zero_trust_tunnel_cloudflared_config" "test" {
  account_id = %[1]q
  tunnel_id  = %[2]q
}
`, sniTestAccountID, sniTestTunnelID),
				ConfigStateChecks: checks,
			},
		},
	})
}

// TestTunnelConfigMatchSNIToHostBothNamesConflict: setting both names is a
// validation error.
func TestTunnelConfigMatchSNIToHostBothNamesConflict(t *testing.T) {
	newTunnelConfigAPI(t, nil)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "cloudflare_zero_trust_tunnel_cloudflared_config" "test" {
  account_id = %[1]q
  tunnel_id  = %[2]q
  config = {
    ingress = [
      {
        service = "https://localhost:8443"
        origin_request = {
          match_sni_to_host = true
          match_sn_ito_host = true
        }
      }
    ]
  }
}
`, sniTestAccountID, sniTestTunnelID),
				ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
			},
		},
	})
}

// TestTunnelConfigMatchSNIToHostDeprecationWarning: the deprecated name
// validates with a warning that names the new one, at both places it can be
// set, and the new name validates with no diagnostics.
func TestTunnelConfigMatchSNIToHostDeprecationWarning(t *testing.T) {
	for _, attribute := range []string{"match_sn_ito_host", "match_sni_to_host"} {
		t.Run(attribute, func(t *testing.T) {
			diags := validateTunnelConfig(t, attribute)
			if attribute == "match_sni_to_host" {
				for _, d := range diags {
					t.Errorf("unexpected %v at %v: %s: %s", d.Severity, d.Attribute, d.Summary, d.Detail)
				}
				return
			}
			want := map[string]bool{
				tftypes.NewAttributePath().WithAttributeName("config").WithAttributeName("origin_request").WithAttributeName(attribute).String():                                                   false,
				tftypes.NewAttributePath().WithAttributeName("config").WithAttributeName("ingress").WithElementKeyInt(0).WithAttributeName("origin_request").WithAttributeName(attribute).String(): false,
			}
			for _, d := range diags {
				if d.Severity != tfprotov6.DiagnosticSeverityWarning || !strings.Contains(d.Detail, "Use `match_sni_to_host` instead.") {
					t.Errorf("unexpected %v at %v: %s: %s", d.Severity, d.Attribute, d.Summary, d.Detail)
					continue
				}
				want[d.Attribute.String()] = true
			}
			for p, found := range want {
				if !found {
					t.Errorf("no deprecation warning at %s", p)
				}
			}
		})
	}
}

func validateTunnelConfig(t *testing.T, attribute string) []*tfprotov6.Diagnostic {
	t.Helper()
	ctx := context.Background()
	server, err := acctest.TestAccProtoV6ProviderFactories["cloudflare"]()
	if err != nil {
		t.Fatal(err)
	}

	objType, ok := zero_trust_tunnel_cloudflared_config.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}
	configType := objectType(t, objType.AttributeTypes["config"], "config")
	topType := objectType(t, configType.AttributeTypes["origin_request"], "config.origin_request")
	ingressListType, ok := configType.AttributeTypes["ingress"].(tftypes.List)
	if !ok {
		t.Fatalf("config.ingress has type %v, want a list", configType.AttributeTypes["ingress"])
	}
	ingressType := objectType(t, ingressListType.ElementType, "config.ingress[]")
	ingressOriginType := objectType(t, ingressType.AttributeTypes["origin_request"], "config.ingress[].origin_request")

	set := map[string]tftypes.Value{attribute: tftypes.NewValue(tftypes.Bool, true)}
	ingress := objectWith(ingressType, map[string]tftypes.Value{
		"service":        tftypes.NewValue(tftypes.String, "https://localhost:8443"),
		"origin_request": objectWith(ingressOriginType, set),
	})
	config := objectWith(objType, map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, sniTestAccountID),
		"tunnel_id":  tftypes.NewValue(tftypes.String, sniTestTunnelID),
		"config": objectWith(configType, map[string]tftypes.Value{
			"origin_request": objectWith(topType, set),
			"ingress":        tftypes.NewValue(ingressListType, []tftypes.Value{ingress}),
		}),
	})
	dv, err := tfprotov6.NewDynamicValue(objType, config)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
		TypeName: "cloudflare_zero_trust_tunnel_cloudflared_config",
		Config:   &dv,
	})
	if err != nil {
		t.Fatal(err)
	}
	return resp.Diagnostics
}

func objectType(t *testing.T, typ tftypes.Type, name string) tftypes.Object {
	t.Helper()
	obj, ok := typ.(tftypes.Object)
	if !ok {
		t.Fatalf("%s has type %v, want an object", name, typ)
	}
	return obj
}

// objectWith builds an object of typ with the given attributes and every
// other attribute null.
func objectWith(typ tftypes.Object, vals map[string]tftypes.Value) tftypes.Value {
	all := map[string]tftypes.Value{}
	for name, attrType := range typ.AttributeTypes {
		if v, ok := vals[name]; ok {
			all[name] = v
		} else {
			all[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tftypes.NewValue(typ, all)
}
