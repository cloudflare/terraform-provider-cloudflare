// This file is intentionally NOT code-generated.

package spectrum_application_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/spectrum_application"
)

const appGetResponse = `{"result":{"id":"ea95132c15732412d22c1476fa83f27a","created_on":"2026-07-01T12:00:00Z","modified_on":"2026-07-01T12:00:00Z","protocol":"tcp/22","traffic_type":"direct","tls":"off","ip_firewall":false,"proxy_protocol":"off","argo_smart_routing":false,"dns":{"name":"ssh.example.com","type":"CNAME"},"origin_direct":["tcp://192.0.2.1:22"],"virtual_network_id":"f70ff985-a4ef-4643-bbbc-4a0ed4fc8415"}}`

// Mirrors SpectrumApplicationDataSource.Read for a lookup by app_id:
// Config.Get, decode the API response, State.Set.
func TestSpectrumApplicationDataSourceReadRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := spectrum_application.DataSourceSchema(ctx)
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}

	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	vals["zone_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	vals["app_id"] = tftypes.NewValue(tftypes.String, "ea95132c15732412d22c1476fa83f27a")

	config := tfsdk.Config{Schema: s, Raw: tftypes.NewValue(objType, vals)}
	var data *spectrum_application.SpectrumApplicationDataSourceModel
	if diags := config.Get(ctx, &data); diags.HasError() {
		t.Fatalf("Config.Get failed: %v", diags)
	}

	env := spectrum_application.SpectrumApplicationResultDataSourceEnvelope{Result: *data}
	if err := apijson.UnmarshalComputed([]byte(appGetResponse), &env); err != nil {
		t.Fatal(err)
	}
	data = &env.Result

	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, nil)}
	if diags := state.Set(ctx, &data); diags.HasError() {
		t.Fatalf("State.Set failed: %v", diags)
	}

	var vnet types.String
	if diags := state.GetAttribute(ctx, path.Root("virtual_network_id"), &vnet); diags.HasError() {
		t.Fatalf("State.GetAttribute failed: %v", diags)
	}
	if vnet.ValueString() != "f70ff985-a4ef-4643-bbbc-4a0ed4fc8415" {
		t.Errorf("virtual_network_id = %q", vnet.ValueString())
	}
}
