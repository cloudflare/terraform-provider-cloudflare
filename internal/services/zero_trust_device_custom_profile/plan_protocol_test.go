package zero_trust_device_custom_profile_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_device_custom_profile"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	protocolAccountID = "0da42c8d2132a9ddaf714f9e7c920711"
	protocolPolicyID  = "f174e90a-fafe-4643-bbbc-4a0ed4fc8415"
)

// Runs the real Terraform plan and apply protocol against a local API, so it
// needs neither Cloudflare credentials nor live resources.
type customProfileTestProvider struct{ baseURL string }

func (p *customProfileTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (p *customProfileTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}
func (p *customProfileTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}
func (p *customProfileTestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{zero_trust_device_custom_profile.NewResource}
}
func (p *customProfileTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// customProfileAPI mimics teams-device-api: a write applies each body key to
// the stored profile, a non-empty exclude clears include, and the dashboard
// view returns exclude when include is empty. gateway_unique_id is the
// account ID, and no write changes it.
type customProfileAPI struct {
	server  *httptest.Server
	mu      sync.Mutex
	profile map[string]any
}

func fakeCustomProfileAPI(t *testing.T) *customProfileAPI {
	api := &customProfileAPI{}
	collection := "/accounts/" + protocolAccountID + "/devices/policy"
	item := collection + "/" + protocolPolicyID
	api.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == collection:
			api.profile = map[string]any{
				"policy_id": protocolPolicyID, "default": false, "enabled": true, "profile_type": "warp",
				"name": "", "description": "", "match": "", "precedence": float64(0),
				"allow_mode_switch": false, "allow_updates": false, "allowed_to_leave": true,
				"auto_connect": float64(0), "captive_portal": float64(180), "disable_auto_fallback": false,
				"service_mode_v2": map[string]any{"mode": "warp"}, "gateway_unique_id": protocolAccountID,
				"support_url": "", "switch_locked": false, "exclude_office_ips": false,
				"exclude":             []any{map[string]any{"address": "10.0.0.0/8"}},
				"fallback_domains":    []any{map[string]any{"suffix": "intranet"}},
				"dns_search_suffixes": []any{}, "register_interface_ip_with_dns": true,
				"sccm_vpn_boundary_support": false, "enable_netbt": false, "uninstall_protection": false,
				"enable_device_credential_authentication": false, "tunnel_protocol": "wireguard",
			}
			fallthrough
		case r.Method == http.MethodPatch && r.URL.Path == item:
			var body map[string]any
			b, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(b, &body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for k, v := range body {
				if k == "gateway_unique_id" {
					t.Errorf("request sets gateway_unique_id: %s", b)
				}
				api.profile[k] = v
			}
			api.respond(w)
		case r.Method == http.MethodGet && r.URL.Path == item:
			api.respond(w)
		case r.Method == http.MethodDelete && r.URL.Path == item:
			_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":[]}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return api
}

func (api *customProfileAPI) respond(w http.ResponseWriter) {
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": api.profile})
}

func customProfileProtocolConfig(captivePortal int) string {
	return fmt.Sprintf(`
resource "cloudflare_zero_trust_device_custom_profile" "test" {
  account_id            = %q
  name                  = "some name"
  match                 = "identity.email == \"test@example.com\""
  precedence            = 101
  allow_mode_switch     = false
  allow_updates         = false
  allowed_to_leave      = false
  auto_connect          = 0
  captive_portal        = %d
  disable_auto_fallback = true
  exclude_office_ips    = true
  switch_locked         = false

  exclude = [
    { address = "10.0.0.0/8", description = "RFC 1918" },
    { address = "192.168.0.0/16" },
    { host = "example.com", description = "Example" },
  ]
}
`, protocolAccountID, captivePortal)
}

// gateway_unique_id never changes, so no plan may show it as "(known after
// apply)". A DNS search suffix added outside Terraform made every plan an
// update that showed only that (GH-7456).
func TestCustomProfileGatewayUniqueIDStaysKnown(t *testing.T) {
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("Terraform CLI is required for the local protocol regression test")
	}
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "cloudflare")

	api := fakeCustomProfileAPI(t)
	defer api.server.Close()

	const address = "cloudflare_zero_trust_device_custom_profile.test"
	gatewayKnown := plancheck.ExpectKnownValue(address, tfjsonpath.New("gateway_unique_id"), knownvalue.StringExact(protocolAccountID))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"cloudflare": providerserver.NewProtocol6WithError(&customProfileTestProvider{baseURL: api.server.URL}),
		},
		Steps: []resource.TestStep{
			{Config: customProfileProtocolConfig(180)},
			{
				PreConfig: func() {
					api.mu.Lock()
					defer api.mu.Unlock()
					api.profile["dns_search_suffixes"] = []any{map[string]any{"suffix": "corp.example.com"}}
				},
				Config: customProfileProtocolConfig(180),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: customProfileProtocolConfig(300),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						gatewayKnown,
					},
				},
			},
			{Config: customProfileProtocolConfig(300), PlanOnly: true},
		},
	})
}
