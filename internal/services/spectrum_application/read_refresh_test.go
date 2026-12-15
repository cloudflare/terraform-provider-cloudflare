package spectrum_application

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Field names and omitempty rules follow pa-config-service models/app/app_config.go.
func spectrumReadResponse(app string) string {
	return `{"result":` + app + `,"success":true,"errors":[],"messages":[]}`
}

func spectrumPriorState(t *testing.T, ctx context.Context, m *SpectrumApplicationModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	if diags := state.Set(ctx, m); diags.HasError() {
		t.Fatalf("set prior state: %v", diags)
	}
	return state
}

func spectrumBaseModel(ctx context.Context) *SpectrumApplicationModel {
	return &SpectrumApplicationModel{
		ID:       types.StringValue("ea95132c15732412d22c1476fa83f27a"),
		ZoneID:   types.StringValue("test-zone"),
		Protocol: types.StringValue("tcp/80"),
		DNS: &SpectrumApplicationDNSModel{
			Name: types.StringValue("app.example.com"),
			Type: types.StringValue("ADDRESS"),
		},
		OriginDNS: &SpectrumApplicationOriginDNSModel{
			Name: types.StringValue("origin-a.example.com"),
			TTL:  types.Int64Null(),
			Type: types.StringNull(),
		},
		OriginPort:       customfield.RawNormalizedDynamicValueFrom(types.Int64Value(80)),
		OriginWorkerID:   types.StringNull(),
		VirtualNetworkID: types.StringNull(),
		ArgoSmartRouting: types.BoolValue(false),
		IPFirewall:       types.BoolValue(false),
		ProxyProtocol:    types.StringValue("off"),
		TLS:              types.StringValue("off"),
		TrafficType:      types.StringValue("http"),
		EdgeIPs: customfield.NewObjectMust(ctx, &SpectrumApplicationEdgeIPsModel{
			Connectivity: types.StringNull(),
			Type:         types.StringValue("static"),
			IPs:          customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("203.0.113.10")}),
		}),
		CreatedOn:  timetypes.NewRFC3339ValueMust("2026-01-02T02:20:00Z"),
		ModifiedOn: timetypes.NewRFC3339ValueMust("2026-01-02T02:20:00Z"),
	}
}

func readSpectrum(t *testing.T, ctx context.Context, prior tfsdk.State, app string) SpectrumApplicationModel {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/zones/test-zone/spectrum/apps/ea95132c15732412d22c1476fa83f27a" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(spectrumReadResponse(app)))
	}))
	defer server.Close()

	r := &SpectrumApplicationResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
	resp := resource.ReadResponse{State: prior}
	r.Read(ctx, resource.ReadRequest{State: prior}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", resp.Diagnostics)
	}
	var got SpectrumApplicationModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("decode refreshed state: %v", diags)
	}
	return got
}

// Changes made outside Terraform must reach state, including attributes that
// are not computed (GitHub #7375).
func TestReadRefreshesOutOfBandChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	got := readSpectrum(t, ctx, spectrumPriorState(t, ctx, spectrumBaseModel(ctx)), `{
		"id":"ea95132c15732412d22c1476fa83f27a",
		"created_on":"2026-01-02T02:20:00Z",
		"modified_on":"2026-01-03T02:20:00Z",
		"protocol":"tcp/8080",
		"dns":{"type":"ADDRESS","name":"other.example.com"},
		"origin_dns":{"name":"origin-b.example.com"},
		"origin_port":8080,
		"ip_firewall":false,
		"proxy_protocol":"off",
		"tls":"off",
		"traffic_type":"http",
		"edge_ips":{"type":"static","ips":["203.0.113.10"]},
		"argo_smart_routing":false
	}`)

	if got.OriginDNS == nil || got.OriginDNS.Name.ValueString() != "origin-b.example.com" {
		t.Errorf("origin_dns = %+v, want name origin-b.example.com", got.OriginDNS)
	}
	if got.Protocol.ValueString() != "tcp/8080" {
		t.Errorf("protocol = %v, want tcp/8080", got.Protocol)
	}
	if got.DNS == nil || got.DNS.Name.ValueString() != "other.example.com" {
		t.Errorf("dns = %+v, want name other.example.com", got.DNS)
	}
	port, diags := got.OriginPort.ToDynamicValue(ctx)
	if diags.HasError() || port.String() != "8080" {
		t.Errorf("origin_port = %v, want 8080", port)
	}
}

// Switching the origin from origin_dns to origin_direct outside Terraform must
// clear origin_dns and set origin_direct.
func TestReadRefreshesOriginKind(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	got := readSpectrum(t, ctx, spectrumPriorState(t, ctx, spectrumBaseModel(ctx)), `{
		"id":"ea95132c15732412d22c1476fa83f27a",
		"created_on":"2026-01-02T02:20:00Z",
		"modified_on":"2026-01-03T02:20:00Z",
		"protocol":"tcp/80",
		"dns":{"type":"ADDRESS","name":"app.example.com"},
		"origin_direct":["tcp://192.0.2.1:80"],
		"ip_firewall":false,
		"proxy_protocol":"off",
		"tls":"off",
		"traffic_type":"http",
		"edge_ips":{"type":"static","ips":["203.0.113.10"]},
		"argo_smart_routing":false
	}`)

	if got.OriginDNS != nil {
		t.Errorf("origin_dns = %+v, want null", got.OriginDNS)
	}
	if got.OriginDirect == nil || len(*got.OriginDirect) != 1 || (*got.OriginDirect)[0].ValueString() != "tcp://192.0.2.1:80" {
		t.Errorf("origin_direct = %v, want [tcp://192.0.2.1:80]", got.OriginDirect)
	}
	if !got.OriginPort.IsNull() {
		t.Errorf("origin_port = %v, want null", got.OriginPort)
	}
}

// The API lowercases protocol and dns.name and uppercases the DNS types. A
// value that differs only in case must keep the configured spelling, or every
// plan would show a diff.
func TestReadKeepsPriorSpelling(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	prior := spectrumBaseModel(ctx)
	prior.Protocol = types.StringValue("TCP/80")
	prior.DNS.Name = types.StringValue("App.Example.com")
	prior.DNS.Type = types.StringValue("address")
	prior.OriginDNS.Type = types.StringValue("")

	got := readSpectrum(t, ctx, spectrumPriorState(t, ctx, prior), `{
		"id":"ea95132c15732412d22c1476fa83f27a",
		"created_on":"2026-01-02T02:20:00Z",
		"modified_on":"2026-01-02T02:20:00Z",
		"protocol":"tcp/80",
		"dns":{"type":"ADDRESS","name":"app.example.com"},
		"origin_dns":{"name":"origin-a.example.com"},
		"origin_port":80,
		"ip_firewall":false,
		"proxy_protocol":"off",
		"tls":"off",
		"traffic_type":"http",
		"edge_ips":{"type":"static","ips":["203.0.113.10"]},
		"argo_smart_routing":false
	}`)

	if got.Protocol.ValueString() != "TCP/80" {
		t.Errorf("protocol = %v, want TCP/80", got.Protocol)
	}
	if got.DNS == nil || got.DNS.Name.ValueString() != "App.Example.com" || got.DNS.Type.ValueString() != "address" {
		t.Errorf("dns = %+v, want App.Example.com and address", got.DNS)
	}
	if got.OriginDNS == nil || got.OriginDNS.Type.IsNull() || got.OriginDNS.Type.ValueString() != "" {
		t.Errorf("origin_dns.type = %v, want empty string", got.OriginDNS)
	}
}

func TestReadRefreshesOriginDirectToOriginDNS(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	prior := spectrumBaseModel(ctx)
	prior.OriginDNS = nil
	prior.OriginPort = customfield.RawNormalizedDynamicValue(types.DynamicNull())
	prior.OriginDirect = &[]types.String{types.StringValue("tcp://192.0.2.1:80")}
	prior.VirtualNetworkID = types.StringValue("c2c0b0a5-6b2c-4b8e-9a63-2b4f4cbb5f3e")

	got := readSpectrum(t, ctx, spectrumPriorState(t, ctx, prior), `{
		"id":"ea95132c15732412d22c1476fa83f27a",
		"created_on":"2026-01-02T02:20:00Z",
		"modified_on":"2026-01-03T02:20:00Z",
		"protocol":"tcp/80",
		"dns":{"type":"ADDRESS","name":"app.example.com"},
		"origin_dns":{"name":"origin-b.example.com"},
		"origin_port":80,
		"ip_firewall":false,
		"proxy_protocol":"off",
		"tls":"off",
		"traffic_type":"http",
		"edge_ips":{"type":"static","ips":["203.0.113.10"]},
		"argo_smart_routing":false
	}`)

	if got.OriginDirect != nil {
		t.Errorf("origin_direct = %v, want null", *got.OriginDirect)
	}
	if !got.VirtualNetworkID.IsNull() {
		t.Errorf("virtual_network_id = %v, want null", got.VirtualNetworkID)
	}
	if got.OriginDNS == nil || got.OriginDNS.Name.ValueString() != "origin-b.example.com" {
		t.Errorf("origin_dns = %+v, want name origin-b.example.com", got.OriginDNS)
	}
}
