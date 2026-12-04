// This file is intentionally NOT code-generated.

package security_txt

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type enabledTestProvider struct{}

func (enabledTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}

func (enabledTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (enabledTestProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (enabledTestProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewResource}
}

func (enabledTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

func TestSecurityTXTEnabledRequired(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		enabled any
	}{
		{name: "omitted"},
		{name: "true", enabled: true},
		{name: "false", enabled: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			typ := ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
			attrs := make(map[string]tftypes.Value, len(typ.AttributeTypes))
			for name, attrType := range typ.AttributeTypes {
				attrs[name] = tftypes.NewValue(attrType, nil)
			}
			attrs["zone_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
			attrs["expires"] = tftypes.NewValue(tftypes.String, "2027-12-31T00:00:00Z")
			attrs["contact"] = tftypes.NewValue(typ.AttributeTypes["contact"], []tftypes.Value{
				tftypes.NewValue(tftypes.String, "mailto:security@example.com"),
			})
			attrs["enabled"] = tftypes.NewValue(tftypes.Bool, tc.enabled)
			config, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, attrs))
			if err != nil {
				t.Fatal(err)
			}

			server := providerserver.NewProtocol6(enabledTestProvider{})()
			resp, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "cloudflare_security_txt",
				Config:   &config,
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.enabled == nil {
				if len(resp.Diagnostics) != 1 {
					t.Fatalf("omitting enabled must fail validation, got diagnostics: %v", resp.Diagnostics)
				}
				diag := resp.Diagnostics[0]
				if diag.Severity != tfprotov6.DiagnosticSeverityError || !tftypes.NewAttributePath().WithAttributeName("enabled").Equal(diag.Attribute) {
					t.Fatalf("expected an error for enabled, got: %+v", diag)
				}
				return
			}
			if len(resp.Diagnostics) != 0 {
				t.Fatalf("explicit enabled = %t must be valid, got diagnostics: %v", tc.enabled, resp.Diagnostics)
			}
		})
	}
}

func TestSecurityTXTEnabledRequest(t *testing.T) {
	t.Parallel()

	for _, enabled := range []bool{true, false} {
		t.Run(strconv.FormatBool(enabled), func(t *testing.T) {
			t.Parallel()
			model := SecurityTXTModel{Enabled: types.BoolValue(enabled)}
			create, err := model.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			update, err := model.MarshalJSONForUpdate(model)
			if err != nil {
				t.Fatal(err)
			}
			for name, body := range map[string][]byte{"create": create, "unchanged update": update} {
				t.Run(name, func(t *testing.T) {
					var payload map[string]any
					if err := json.Unmarshal(body, &payload); err != nil {
						t.Fatal(err)
					}
					if payload["enabled"] != enabled {
						t.Fatalf("request enabled = %v, want explicit %t", payload["enabled"], enabled)
					}
				})
			}
		})
	}
}
