package zero_trust_device_default_profile_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"regexp"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_device_default_profile"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const protocolAccountID = "0da42c8d2132a9ddaf714f9e7c920711"

// Runs the real Terraform plan and apply protocol against a local API, so it
// needs neither Cloudflare credentials nor live resources.
type defaultProfileTestProvider struct{ baseURL string }

func (p *defaultProfileTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (p *defaultProfileTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}
func (p *defaultProfileTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}
func (p *defaultProfileTestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{zero_trust_device_default_profile.NewResource}
}
func (p *defaultProfileTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// defaultProfileAPI mimics teams-device-api's default profile endpoint. A
// PATCH rejects a split tunnel key that isn't a list, or two non-empty lists.
// A PATCH that sends one of include and exclude, even empty, clears the other;
// with both sent, a non-empty one clears the other (ValidateSplitTunnels and
// SetDefaultSplitTunnel). A response returns include while it has entries, and
// exclude otherwise, never both. The account starts with an exclude list, as
// every account does.
type defaultProfileAPI struct {
	server  *httptest.Server
	mu      sync.Mutex
	profile map[string]any
	include []any
	exclude []any
	bodies  []map[string]any
}

func fakeDefaultProfileAPI(t *testing.T) *defaultProfileAPI {
	api := &defaultProfileAPI{
		profile: map[string]any{
			"default": true, "enabled": true, "gateway_unique_id": protocolAccountID, "policy_id": "",
			"profile_type": "warp", "allow_mode_switch": false, "allow_updates": false, "allowed_to_leave": true,
			"auto_connect": float64(0), "captive_portal": float64(180), "disable_auto_fallback": false,
			"service_mode_v2": map[string]any{"mode": "warp"}, "support_url": "", "switch_locked": false,
			"exclude_office_ips": false, "fallback_domains": []any{map[string]any{"suffix": "intranet"}},
			"dns_search_suffixes": []any{}, "register_interface_ip_with_dns": true, "sccm_vpn_boundary_support": false,
			"enable_netbt": false, "uninstall_protection": false, "enable_device_credential_authentication": false,
			"tunnel_protocol": "wireguard",
		},
		exclude: []any{map[string]any{"address": "10.0.0.0/8"}},
	}
	policy := "/accounts/" + protocolAccountID + "/devices/policy"
	api.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != policy || (r.Method != http.MethodGet && r.Method != http.MethodPatch) {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodPatch {
			b, _ := io.ReadAll(r.Body)
			var body map[string]any
			if err := json.Unmarshal(b, &body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			api.bodies = append(api.bodies, body)
			include, includeSent := body["include"]
			exclude, excludeSent := body["exclude"]
			includeList, includeIsList := include.([]any)
			excludeList, excludeIsList := exclude.([]any)
			if (includeSent && !includeIsList) || (excludeSent && !excludeIsList) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":2049,"message":"cannot update split tunnels"}],"messages":[],"result":null}`))
				return
			}
			if len(includeList) > 0 && len(excludeList) > 0 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":2612,"message":"cannot set 'exclude' and 'include' simultaneously"}],"messages":[],"result":null}`))
				return
			}
			switch {
			case includeSent && excludeSent:
				if len(excludeList) > 0 {
					api.include = nil
				} else if len(includeList) > 0 {
					api.exclude = nil
				}
			case excludeSent:
				api.include = nil
			case includeSent:
				api.exclude = nil
			}
			for k, v := range body {
				switch k {
				case "include":
					api.include = includeList
				case "exclude":
					api.exclude = excludeList
				default:
					api.profile[k] = v
				}
			}
		}
		result := map[string]any{}
		for k, v := range api.profile {
			result[k] = v
		}
		if len(api.include) == 0 {
			result["exclude"] = append([]any{}, api.exclude...)
		} else {
			result["include"] = api.include
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
	}))
	return api
}

func (api *defaultProfileAPI) lastBody() map[string]any {
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.bodies) == 0 {
		return nil
	}
	return api.bodies[len(api.bodies)-1]
}

const splitTunnelEntries = `[
    { address = "192.168.0.0/16", description = "home" },
    { host = "example.com" },
  ]`

func defaultProfileSplitTunnelConfig(list string, captivePortal int) string {
	return defaultProfileSplitTunnelListConfig(list, splitTunnelEntries, captivePortal)
}

func defaultProfileSplitTunnelListConfig(list, entries string, captivePortal int) string {
	return fmt.Sprintf(`
resource "cloudflare_zero_trust_device_default_profile" "test" {
  account_id     = %q
  captive_portal = %d

  %s = %s
}
`, protocolAccountID, captivePortal, list, entries)
}

// Swapping exclude for include, and back, must plan the replaced list as
// null, send only the configured list, and leave nothing to change after the
// apply. A list the configuration leaves out must not show as "(known after
// apply)" (GH PR #7035).
func TestDefaultProfileSplitTunnelSwap(t *testing.T) {
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("Terraform CLI is required for the local protocol regression test")
	}
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "cloudflare")

	api := fakeDefaultProfileAPI(t)
	defer api.server.Close()

	const address = "cloudflare_zero_trust_device_default_profile.test"
	isNull := func(attr string) plancheck.PlanCheck {
		return plancheck.ExpectKnownValue(address, tfjsonpath.New(attr), knownvalue.Null())
	}
	stateNull := func(attr string) statecheck.StateCheck {
		return statecheck.ExpectKnownValue(address, tfjsonpath.New(attr), knownvalue.Null())
	}
	emptyPlan := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	// sent checks that the last PATCH carried the configured list, and no
	// key at all for the other one.
	sent := func(list, other string) func() {
		return func() {
			body := api.lastBody()
			if _, ok := body[list].([]any); !ok {
				t.Errorf("PATCH body has no %s list: %v", list, body)
			}
			if v, ok := body[other]; ok {
				t.Errorf("PATCH body sends %s = %v, want no %s key", other, v, other)
			}
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"cloudflare": providerserver.NewProtocol6WithError(&defaultProfileTestProvider{baseURL: api.server.URL}),
		},
		Steps: []resource.TestStep{
			// The account default has an exclude list; the configuration
			// replaces it with include.
			{
				Config:            defaultProfileSplitTunnelConfig("include", 180),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{isNull("exclude")}},
				ConfigStateChecks: []statecheck.StateCheck{stateNull("exclude")},
			},
			{PreConfig: sent("include", "exclude"), Config: defaultProfileSplitTunnelConfig("include", 180), ConfigPlanChecks: emptyPlan},
			// An unrelated change keeps the unset list null, not unknown.
			{
				Config: defaultProfileSplitTunnelConfig("include", 300),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
					isNull("exclude"),
				}},
			},
			{Config: defaultProfileSplitTunnelConfig("include", 300), ConfigPlanChecks: emptyPlan},
			// Switch include to exclude.
			{
				Config:            defaultProfileSplitTunnelConfig("exclude", 300),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{isNull("include")}},
				ConfigStateChecks: []statecheck.StateCheck{stateNull("include")},
			},
			{PreConfig: sent("exclude", "include"), Config: defaultProfileSplitTunnelConfig("exclude", 300), ConfigPlanChecks: emptyPlan},
			// And back.
			{
				Config:            defaultProfileSplitTunnelConfig("include", 300),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{isNull("exclude")}},
				ConfigStateChecks: []statecheck.StateCheck{stateNull("exclude")},
			},
			{PreConfig: sent("include", "exclude"), Config: defaultProfileSplitTunnelConfig("include", 300), ConfigPlanChecks: emptyPlan},
			// The API returns an empty include as an empty exclude, so the
			// configuration is rejected before any request.
			{
				Config:      defaultProfileSplitTunnelListConfig("include", "[]", 300),
				ExpectError: regexp.MustCompile(`Empty include list`),
			},
			// An empty exclude is a switch too: it clears include.
			{
				Config:           defaultProfileSplitTunnelListConfig("exclude", "[]", 300),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{isNull("include")}},
				ConfigStateChecks: []statecheck.StateCheck{
					stateNull("include"),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("exclude"), knownvalue.ListSizeExact(0)),
				},
			},
			{PreConfig: sent("exclude", "include"), Config: defaultProfileSplitTunnelListConfig("exclude", "[]", 300), ConfigPlanChecks: emptyPlan},
		},
	})
}
