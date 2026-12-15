package zone_hold

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The zones service returns include_subdomains as a JSON boolean
// (internal/endpoint/get_zone_hold_by_zone_id_endpoint.go).
const zoneHoldGetResponse = `{"result":{"hold":true,"hold_after":null,"include_subdomains":true},"success":true,"errors":[],"messages":[]}`

func newZoneHoldTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/zones/test-zone/hold" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(zoneHoldGetResponse))
	}))
}

func newZoneHoldTestClient(url string) *cloudflare.Client {
	return cloudflare.NewClient(
		option.WithBaseURL(url),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)
}

func getIncludeSubdomains(t *testing.T, ctx context.Context, state tfsdk.State) *bool {
	t.Helper()
	var got *bool
	if diags := state.GetAttribute(ctx, path.Root("include_subdomains"), &got); diags.HasError() {
		t.Fatalf("get include_subdomains: %v", diags)
	}
	return got
}

func describeBool(b *bool) string {
	if b == nil {
		return "null"
	}
	return fmt.Sprint(*b)
}

func TestReadRefreshesIncludeSubdomains(t *testing.T) {
	t.Parallel()

	server := newZoneHoldTestServer(t)
	defer server.Close()

	r := &ZoneHoldResource{client: newZoneHoldTestClient(server.URL)}
	ctx := context.Background()
	prior := tfsdk.State{Schema: ResourceSchema(ctx)}
	if diags := prior.Set(ctx, &ZoneHoldModel{
		ID:                types.StringValue("test-zone"),
		ZoneID:            types.StringValue("test-zone"),
		HoldAfter:         types.StringNull(),
		IncludeSubdomains: types.BoolValue(false),
		Hold:              types.BoolValue(true),
	}); diags.HasError() {
		t.Fatalf("set prior state: %v", diags)
	}

	resp := resource.ReadResponse{State: prior}
	r.Read(ctx, resource.ReadRequest{State: prior}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", resp.Diagnostics)
	}
	if got := getIncludeSubdomains(t, ctx, resp.State); got == nil || !*got {
		t.Errorf("include_subdomains = %s, want true", describeBool(got))
	}
}

func TestImportStateSetsIncludeSubdomains(t *testing.T) {
	t.Parallel()

	server := newZoneHoldTestServer(t)
	defer server.Close()

	r := &ZoneHoldResource{client: newZoneHoldTestClient(server.URL)}
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: schema,
		Raw:    tftypes.NewValue(schema.Type().TerraformType(ctx), nil),
	}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "test-zone"}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("import failed: %v", resp.Diagnostics)
	}
	if got := getIncludeSubdomains(t, ctx, resp.State); got == nil || !*got {
		t.Errorf("include_subdomains = %s, want true", describeBool(got))
	}
}

func TestDataSourceReadIncludeSubdomains(t *testing.T) {
	t.Parallel()

	server := newZoneHoldTestServer(t)
	defer server.Close()

	d := &ZoneHoldDataSource{client: newZoneHoldTestClient(server.URL)}
	ctx := context.Background()
	schema := DataSourceSchema(ctx)
	config := tfsdk.State{Schema: schema}
	if diags := config.Set(ctx, &ZoneHoldDataSourceModel{
		ZoneID: types.StringValue("test-zone"),
	}); diags.HasError() {
		t.Fatalf("set config: %v", diags)
	}

	resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: config.Raw}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", resp.Diagnostics)
	}
	if got := getIncludeSubdomains(t, ctx, resp.State); got == nil || !*got {
		t.Errorf("include_subdomains = %s, want true", describeBool(got))
	}
}
