// This file is intentionally NOT code-generated.

package zero_trust_tunnel_cloudflared_config_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_tunnel_cloudflared_config"
)

// A plan for a config block that omits `config`, built the way the framework
// builds it: computed attributes left null in config become unknown.
func TestZeroTrustTunnelCloudflaredConfigPlanGetWithoutConfig(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := zero_trust_tunnel_cloudflared_config.ResourceSchema(ctx)
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}

	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		if s.Attributes[name].IsComputed() {
			vals[name] = tftypes.NewValue(typ, tftypes.UnknownValue)
		} else {
			vals[name] = tftypes.NewValue(typ, nil)
		}
	}
	vals["account_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	vals["tunnel_id"] = tftypes.NewValue(tftypes.String, "f70ff985-a4ef-4643-bbbc-4a0ed4fc8415")

	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objType, vals)}
	var data *zero_trust_tunnel_cloudflared_config.ZeroTrustTunnelCloudflaredConfigModel
	if diags := plan.Get(ctx, &data); diags.HasError() {
		t.Fatalf("Plan.Get failed: %v", diags)
	}
	if data.Config != nil {
		t.Errorf("config = %+v, want nil", data.Config)
	}
}
