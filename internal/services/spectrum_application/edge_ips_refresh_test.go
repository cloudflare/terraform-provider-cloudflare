package spectrum_application

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func edgeIPs(ctx context.Context, typ string, ips ...string) customfield.NestedObject[SpectrumApplicationEdgeIPsModel] {
	vals := make([]attr.Value, len(ips))
	for i, ip := range ips {
		vals[i] = types.StringValue(ip)
	}
	return customfield.NewObjectMust(ctx, &SpectrumApplicationEdgeIPsModel{
		Connectivity: types.StringNull(),
		Type:         types.StringValue(typ),
		IPs:          customfield.NewListMust[types.String](ctx, vals),
	})
}

func ipsOf(t *testing.T, ctx context.Context, o customfield.NestedObject[SpectrumApplicationEdgeIPsModel]) []string {
	t.Helper()
	v, d := o.Value(ctx)
	if d.HasError() {
		t.Fatal(d)
	}
	var out []string
	for _, e := range v.IPs.Elements() {
		s, ok := e.(types.String)
		if !ok {
			t.Fatalf("ips element type = %T, want types.String", e)
		}
		out = append(out, s.ValueString())
	}
	return out
}

func TestKeepEdgeIPsOrder(t *testing.T) {
	ctx := context.Background()
	prior := edgeIPs(ctx, "static", "192.0.2.1", "192.0.2.2")

	// Same set in another order: keep the prior (configured) order.
	got := keepEdgeIPsOrder(prior, edgeIPs(ctx, "static", "192.0.2.2", "192.0.2.1"))
	if ips := ipsOf(t, ctx, got); ips[0] != "192.0.2.1" || ips[1] != "192.0.2.2" {
		t.Fatalf("reordered set: want prior order, got %v", ips)
	}

	// A different set is a real change and must show as drift.
	got = keepEdgeIPsOrder(prior, edgeIPs(ctx, "static", "192.0.2.2", "192.0.2.3"))
	if ips := ipsOf(t, ctx, got); ips[0] != "192.0.2.2" || ips[1] != "192.0.2.3" {
		t.Fatalf("changed set: want refreshed value, got %v", ips)
	}

	// A different length (here a duplicate on one side) is not the same set.
	got = keepEdgeIPsOrder(prior, edgeIPs(ctx, "static", "192.0.2.2"))
	if ips := ipsOf(t, ctx, got); len(ips) != 1 {
		t.Fatalf("shorter set: want refreshed value, got %v", ips)
	}

	// Null prior (import) or null refresh: return the refreshed value unchanged.
	null := customfield.NullObject[SpectrumApplicationEdgeIPsModel](ctx)
	if got := keepEdgeIPsOrder(null, prior); !got.Equal(prior) {
		t.Fatalf("null prior: want refreshed value, got %v", got)
	}
	if got := keepEdgeIPsOrder(prior, null); !got.IsNull() {
		t.Fatalf("null refresh: want null, got %v", got)
	}
}

// planWithEdgeIPsType builds a plan whose only non-null attribute is edge_ips
// with the given type.
func planWithEdgeIPsType(t *testing.T, ctx context.Context, edgeType string) tfsdk.Plan {
	t.Helper()
	s := ResourceSchema(ctx)
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type = %T, want tftypes.Object", s.Type().TerraformType(ctx))
	}
	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	edgeObj, ok := objType.AttributeTypes["edge_ips"].(tftypes.Object)
	if !ok {
		t.Fatalf("edge_ips type = %T, want tftypes.Object", objType.AttributeTypes["edge_ips"])
	}
	edgeVals := map[string]tftypes.Value{}
	for name, typ := range edgeObj.AttributeTypes {
		edgeVals[name] = tftypes.NewValue(typ, nil)
	}
	edgeVals["type"] = tftypes.NewValue(tftypes.String, edgeType)
	vals["edge_ips"] = tftypes.NewValue(edgeObj, edgeVals)
	return tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objType, vals)}
}

func TestNullConnectivityForStatic(t *testing.T) {
	ctx := context.Background()
	p := path.Root("edge_ips").AtName("connectivity")
	run := func(edgeType string, config types.String) types.String {
		req := planmodifier.StringRequest{
			Path:        p,
			Plan:        planWithEdgeIPsType(t, ctx, edgeType),
			ConfigValue: config,
			PlanValue:   types.StringValue("all"),
		}
		resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
		nullConnectivityForStatic{}.PlanModifyString(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		return resp.PlanValue
	}

	if got := run("static", types.StringNull()); !got.IsNull() {
		t.Fatalf("static, unconfigured: want null, got %v", got)
	}
	if got := run("dynamic", types.StringNull()); got.ValueString() != "all" {
		t.Fatalf("dynamic, unconfigured: want prior value kept, got %v", got)
	}
	if got := run("static", types.StringValue("ipv4")); got.ValueString() != "all" {
		t.Fatalf("static, configured: want plan untouched, got %v", got)
	}
}

func TestKeepEdgeIPsOrderEmptyIPsOmittedByAPI(t *testing.T) {
	ctx := context.Background()
	// The API omits ips for dynamic edge IPs.
	refreshed := customfield.NewObjectMust(ctx, &SpectrumApplicationEdgeIPsModel{
		Connectivity: types.StringValue("all"),
		Type:         types.StringValue("dynamic"),
		IPs:          customfield.NullList[types.String](ctx),
	})

	// Configured ips = []: keep the empty list, not null.
	got, d := keepEdgeIPsOrder(edgeIPs(ctx, "dynamic"), refreshed).Value(ctx)
	if d.HasError() {
		t.Fatal(d)
	}
	if got.IPs.IsNull() || len(got.IPs.Elements()) != 0 {
		t.Fatalf("empty prior ips: want [], got %v", got.IPs)
	}

	// Prior IPs that the API no longer returns are a real change.
	got, d = keepEdgeIPsOrder(edgeIPs(ctx, "static", "192.0.2.1"), refreshed).Value(ctx)
	if d.HasError() {
		t.Fatal(d)
	}
	if !got.IPs.IsNull() {
		t.Fatalf("non-empty prior ips: want refreshed null, got %v", got.IPs)
	}
}
