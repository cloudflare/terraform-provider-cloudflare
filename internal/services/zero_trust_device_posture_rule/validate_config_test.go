package zero_trust_device_posture_rule_test

import (
	"context"
	"slices"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_device_posture_rule"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Access stores only name and type for gateway, warp and tanium rules, so
// setting description, schedule, expiration or match on them has no effect.
// ValidateConfig must warn about each one set, and about nothing else.
func TestDevicePostureRuleValidateConfigWarnsOnIgnoredAttributes(t *testing.T) {
	ctx := context.Background()
	r := zero_trust_device_posture_rule.NewResource()
	validator, ok := r.(resource.ResourceWithValidateConfig)
	if !ok {
		t.Fatal("resource does not implement ValidateConfig")
	}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}

	match := types.ListValueMust(
		types.ObjectType{AttrTypes: map[string]attr.Type{"platform": types.StringType}},
		[]attr.Value{types.ObjectValueMust(map[string]attr.Type{"platform": types.StringType}, map[string]attr.Value{"platform": types.StringValue("windows")})},
	)

	tanium := inputWithConnectionID(t, ctx, schemaResp.Schema)

	cases := []struct {
		name  string
		attrs map[string]attr.Value
		want  []string
	}{
		{
			name:  "gateway with description and schedule",
			attrs: map[string]attr.Value{"type": types.StringValue("gateway"), "description": types.StringValue("Require the Gateway."), "schedule": types.StringValue("5m")},
			want:  []string{"description", "schedule"},
		},
		{
			name:  "gateway with an empty description",
			attrs: map[string]attr.Value{"type": types.StringValue("gateway"), "description": types.StringValue("")},
			want:  []string{"description"},
		},
		{
			name:  "warp with match",
			attrs: map[string]attr.Value{"type": types.StringValue("warp"), "match": match},
			want:  []string{"match"},
		},
		{
			name:  "tanium with expiration, type in another case",
			attrs: map[string]attr.Value{"type": types.StringValue("Tanium"), "expiration": types.StringValue("24h")},
			want:  []string{"expiration"},
		},
		{
			name:  "tanium with input",
			attrs: map[string]attr.Value{"type": types.StringValue("tanium"), "input": tanium},
			want:  []string{"input"},
		},
		{
			name:  "tanium_s2s keeps input",
			attrs: map[string]attr.Value{"type": types.StringValue("tanium_s2s"), "input": tanium},
		},
		{
			name:  "gateway with only name",
			attrs: map[string]attr.Value{"type": types.StringValue("gateway")},
		},
		{
			name:  "other types keep these attributes",
			attrs: map[string]attr.Value{"type": types.StringValue("os_version"), "description": types.StringValue("macOS"), "schedule": types.StringValue("1h"), "expiration": types.StringValue("24h"), "match": match},
		},
		{
			name:  "unknown type",
			attrs: map[string]attr.Value{"type": types.StringUnknown(), "description": types.StringValue("Require the Gateway.")},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
			attrs := map[string]attr.Value{"account_id": types.StringValue(omittedFieldsAccountID), "name": types.StringValue("rule")}
			for k, v := range tc.attrs {
				attrs[k] = v
			}
			for k, v := range attrs {
				if diags := plan.SetAttribute(ctx, path.Root(k), v); diags.HasError() {
					t.Fatalf("set %s: %v", k, diags)
				}
			}

			var resp resource.ValidateConfigResponse
			validator.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: plan.Schema, Raw: plan.Raw}}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("errors = %v, want warnings only", resp.Diagnostics.Errors())
			}
			got := warnedAttributes(resp.Diagnostics)
			if !slices.Equal(got, tc.want) {
				t.Errorf("warned about %v, want %v", got, tc.want)
			}
		})
	}
}

func warnedAttributes(diags diag.Diagnostics) []string {
	var names []string
	for _, d := range diags.Warnings() {
		withPath, ok := d.(diag.DiagnosticWithPath)
		if !ok {
			names = append(names, "<no path>")
			continue
		}
		names = append(names, withPath.Path().String())
	}
	slices.Sort(names)
	return names
}

// inputWithConnectionID builds an input object that sets only connection_id,
// through the schema so every other input attribute is null.
func inputWithConnectionID(t *testing.T, ctx context.Context, s schema.Schema) attr.Value {
	t.Helper()
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := plan.SetAttribute(ctx, path.Root("input").AtName("connection_id"), types.StringValue("12345678-1234-1234-1234-123456789abc")); diags.HasError() {
		t.Fatalf("set input.connection_id: %v", diags)
	}
	var input attr.Value
	if diags := plan.GetAttribute(ctx, path.Root("input"), &input); diags.HasError() {
		t.Fatalf("get input: %v", diags)
	}
	return input
}
