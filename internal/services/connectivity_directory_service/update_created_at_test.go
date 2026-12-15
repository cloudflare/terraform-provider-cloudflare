package connectivity_directory_service_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/connectivity_directory_service"
)

type createdAtTestProvider struct{ baseURL string }

func (p *createdAtTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}

func (p *createdAtTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *createdAtTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}

func (p *createdAtTestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{connectivity_directory_service.NewResource}
}

func (p *createdAtTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

const (
	createdAtServiceID = "0191dce4-9ab4-7fce-b660-8e5dec5172da"
	createdAtOldTunnel = "11111111-1111-4111-8111-111111111111"
	createdAtNewTunnel = "22222222-2222-4222-8222-222222222222"
)

func createdAtModel(tunnelID string, createdAt, updatedAt timetypes.RFC3339) *connectivity_directory_service.ConnectivityDirectoryServiceModel {
	id := types.StringValue(createdAtServiceID)
	if createdAt.IsNull() {
		id = types.StringNull()
	}
	return &connectivity_directory_service.ConnectivityDirectoryServiceModel{
		ID:        id,
		ServiceID: id,
		AccountID: types.StringValue("test-account"),
		Name:      types.StringValue("my-app-name"),
		Type:      types.StringValue("http"),
		Host: &connectivity_directory_service.ConnectivityDirectoryServiceHostModel{
			Hostname: types.StringValue("my-hostname.example.org"),
			ResolverNetwork: &connectivity_directory_service.ConnectivityDirectoryServiceHostResolverNetworkModel{
				TunnelID: types.StringValue(tunnelID),
			},
		},
		HTTPPort:  types.Int64Value(80),
		HTTPSPort: types.Int64Value(443),
		TLSSettings: &connectivity_directory_service.ConnectivityDirectoryServiceTLSSettingsModel{
			CERTVerificationMode: types.StringValue("verify_full"),
		},
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

func createdAtDynamicValue(t *testing.T, ctx context.Context, m *connectivity_directory_service.ConnectivityDirectoryServiceModel) (tfprotov6.DynamicValue, tftypes.Type) {
	t.Helper()
	schema := connectivity_directory_service.ResourceSchema(ctx)
	typ := schema.Type().TerraformType(ctx)
	state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(typ, nil)}
	if diags := state.Set(ctx, m); diags.HasError() {
		t.Fatalf("set value: %v", diags)
	}
	v, err := tfprotov6.NewDynamicValue(typ, state.Raw)
	if err != nil {
		t.Fatal(err)
	}
	return v, typ
}

func createdAtAttr(t *testing.T, v tftypes.Value) tftypes.Value {
	t.Helper()
	var attrs map[string]tftypes.Value
	if err := v.As(&attrs); err != nil {
		t.Fatal(err)
	}
	return attrs["created_at"]
}

func failOnErrors(t *testing.T, step string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", step, d.Summary, d.Detail)
		}
	}
}

// The service implements PUT as delete and recreate under the same ID, so
// created_at changes on every update (hephaestus service_api.rs
// update_service). The plan must not promise the old value, or Terraform
// fails with "Provider produced inconsistent result after apply" (GitHub
// #7442).
func TestUpdateCreatedAtMatchesApply(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/accounts/test-account/connectivity/directory/services/"+createdAtServiceID {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), createdAtNewTunnel) {
			t.Errorf("request body does not carry the new tunnel: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":{"service_id":"` + createdAtServiceID + `","type":"http","name":"my-app-name","http_port":80,"https_port":443,"host":{"hostname":"my-hostname.example.org","resolver_network":{"tunnel_id":"` + createdAtNewTunnel + `"}},"tls_settings":{"cert_verification_mode":"verify_full"},"created_at":"2026-10-26T20:13:38Z","updated_at":"2026-10-26T20:13:38Z"}}`))
	}))
	defer srv.Close()

	server, err := providerserver.NewProtocol6WithError(&createdAtTestProvider{baseURL: srv.URL})()
	if err != nil {
		t.Fatal(err)
	}
	emptyConfig, err := tfprotov6.NewDynamicValue(tftypes.Object{}, tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	configResp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &emptyConfig})
	if err != nil {
		t.Fatal(err)
	}
	failOnErrors(t, "ConfigureProvider", configResp.Diagnostics)

	oldTime := timetypes.NewRFC3339ValueMust("2026-10-23T17:58:20Z")
	prior, typ := createdAtDynamicValue(t, ctx, createdAtModel(createdAtOldTunnel, oldTime, oldTime))
	config, _ := createdAtDynamicValue(t, ctx, createdAtModel(createdAtNewTunnel, timetypes.NewRFC3339Null(), timetypes.NewRFC3339Null()))
	// Terraform core proposes the config with computed attributes taken from
	// prior state.
	proposed, _ := createdAtDynamicValue(t, ctx, createdAtModel(createdAtNewTunnel, oldTime, oldTime))

	planResp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "cloudflare_connectivity_directory_service",
		PriorState:       &prior,
		ProposedNewState: &proposed,
		Config:           &config,
	})
	if err != nil {
		t.Fatal(err)
	}
	failOnErrors(t, "PlanResourceChange", planResp.Diagnostics)

	applyResp, err := server.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "cloudflare_connectivity_directory_service",
		PriorState:   &prior,
		PlannedState: planResp.PlannedState,
		Config:       &config,
	})
	if err != nil {
		t.Fatal(err)
	}
	failOnErrors(t, "ApplyResourceChange", applyResp.Diagnostics)

	planned, err := planResp.PlannedState.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	applied, err := applyResp.NewState.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	plannedCreatedAt := createdAtAttr(t, planned)
	appliedCreatedAt := createdAtAttr(t, applied)

	// Terraform's own check: a known planned value must match the applied one.
	if plannedCreatedAt.IsKnown() && !plannedCreatedAt.Equal(appliedCreatedAt) {
		t.Errorf("created_at planned as %s but applied as %s", plannedCreatedAt, appliedCreatedAt)
	}
	var got string
	if err := appliedCreatedAt.As(&got); err != nil || got != "2026-10-26T20:13:38Z" {
		t.Errorf("applied created_at = %s, want 2026-10-26T20:13:38Z", appliedCreatedAt)
	}
}
