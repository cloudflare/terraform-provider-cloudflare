package spectrum_application_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/spectrum_application"
)

type notFoundProvider struct{ baseURL string }

func (p *notFoundProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}

func (p *notFoundProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *notFoundProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}

func (p *notFoundProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{spectrum_application.NewResource}
}

func (p *notFoundProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// DEVX-2627: an application deleted outside Terraform must leave state after
// a refresh, not come back as an object with every attribute null.
func TestSpectrumApplicationReadNotFoundRemovesResource(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10006,"message":"Not found"}],"messages":[],"result":null}`))
	}))
	defer srv.Close()

	server, err := providerserver.NewProtocol6WithError(&notFoundProvider{baseURL: srv.URL})()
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
	for _, d := range configResp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider: %s: %s", d.Summary, d.Detail)
		}
	}

	schema := spectrum_application.ResourceSchema(ctx)
	stateType := schema.Type().TerraformType(ctx)
	state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(stateType, nil)}
	for attr, value := range map[string]string{
		"id":       "023e105f4ecef8ad9ca31a8372d0c353",
		"zone_id":  "023e105f4ecef8ad9ca31a8372d0c353",
		"protocol": "tcp/22",
	} {
		if diags := state.SetAttribute(ctx, path.Root(attr), value); diags.HasError() {
			t.Fatalf("SetAttribute(%s): %v", attr, diags)
		}
	}
	currentState, err := tfprotov6.NewDynamicValue(stateType, state.Raw)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName:     "cloudflare_spectrum_application",
		CurrentState: &currentState,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("ReadResource: %s: %s", d.Summary, d.Detail)
		}
	}

	newState, err := resp.NewState.Unmarshal(stateType)
	if err != nil {
		t.Fatal(err)
	}
	if !newState.IsNull() {
		t.Fatalf("expected the resource to be removed from state, got %s", newState)
	}
}
