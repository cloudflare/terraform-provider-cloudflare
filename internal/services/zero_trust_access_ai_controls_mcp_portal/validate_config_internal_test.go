package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestValidateConfigWarnsOnNameOnlyOverrides(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	f := false

	tool := func(name string) *ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel {
		return overrideTool(name, nil, nil)
	}
	prompt := func(name string) *ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel {
		return overridePrompt(name, nil)
	}
	described := tool("described")
	described.Description = types.StringValue("portal description")
	server := func(id string, tools []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel, prompts []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel) ZeroTrustAccessAIControlsMcpPortalServersModel {
		s := ZeroTrustAccessAIControlsMcpPortalServersModel{
			ServerID:        types.StringValue(id),
			DefaultDisabled: types.BoolValue(false),
			OnBehalf:        types.BoolValue(false),
		}
		if tools != nil {
			s.UpdatedTools = &tools
		}
		if prompts != nil {
			s.UpdatedPrompts = &prompts
		}
		return s
	}
	servers := path.Root("servers")

	for _, tc := range []struct {
		name    string
		servers []ZeroTrustAccessAIControlsMcpPortalServersModel
		unknown []path.Path
		want    []path.Path
	}{
		{
			name: "name only, tools and prompts",
			servers: []ZeroTrustAccessAIControlsMcpPortalServersModel{
				server("srv-a", []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{
					overrideTool("pinned", &f, nil), tool("bare"),
				}, nil),
				server("srv-b",
					[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{tool("bare")},
					[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel{overridePrompt("draft", &f), prompt("bare")}),
			},
			want: []path.Path{
				servers.AtListIndex(0).AtName("updated_tools").AtListIndex(1),
				servers.AtListIndex(1).AtName("updated_tools").AtListIndex(0),
				servers.AtListIndex(1).AtName("updated_prompts").AtListIndex(1),
			},
		},
		{
			name: "enabled, alias or description set",
			servers: []ZeroTrustAccessAIControlsMcpPortalServersModel{
				server("srv", []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{
					overrideTool("pinned", &f, nil), overrideTool("aliased", nil, strPtr("alias")), described,
				}, []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel{overridePrompt("draft", &f)}),
			},
		},
		{
			name: "no overrides",
			servers: []ZeroTrustAccessAIControlsMcpPortalServersModel{
				server("srv", nil, nil),
				server("srv-empty", []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{}, nil),
			},
		},
		{
			name: "unknown values are skipped",
			servers: []ZeroTrustAccessAIControlsMcpPortalServersModel{
				server("srv-a", []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{tool("enabled-unknown"), tool("alias-unknown"), tool("name-unknown")}, nil),
				server("srv-b", []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{tool("bare")}, []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel{prompt("bare")}),
				server("srv-c", nil, nil),
			},
			unknown: []path.Path{
				servers.AtListIndex(0).AtName("updated_tools").AtListIndex(0).AtName("enabled"),
				servers.AtListIndex(0).AtName("updated_tools").AtListIndex(1).AtName("alias"),
				servers.AtListIndex(0).AtName("updated_tools").AtListIndex(2).AtName("name"),
				servers.AtListIndex(1).AtName("updated_tools"),
				servers.AtListIndex(1).AtName("updated_prompts").AtListIndex(0),
				servers.AtListIndex(2),
			},
			want: []path.Path{servers.AtListIndex(0).AtName("updated_tools").AtListIndex(2)},
		},
		{
			name:    "servers unknown",
			unknown: []path.Path{servers},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)}
			if tc.servers != nil {
				setAttribute(t, &plan, servers, customfield.NewObjectListMust(ctx, tc.servers))
			}
			for _, p := range tc.unknown {
				typ, d := schema.TypeAtPath(ctx, p)
				if d.HasError() {
					t.Fatal(d)
				}
				v, err := typ.ValueFromTerraform(ctx, tftypes.NewValue(typ.TerraformType(ctx), tftypes.UnknownValue))
				if err != nil {
					t.Fatal(err)
				}
				setAttribute(t, &plan, p, v)
			}

			resp := resource.ValidateConfigResponse{}
			r := &ZeroTrustAccessAIControlsMcpPortalResource{}
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schema, Raw: plan.Raw}}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected errors: %v", resp.Diagnostics.Errors())
			}
			warnings := resp.Diagnostics.Warnings()
			if len(warnings) != len(tc.want) {
				t.Fatalf("got %d warnings, want %d: %v", len(warnings), len(tc.want), warnings)
			}
			for i, w := range warnings {
				withPath, ok := w.(diag.DiagnosticWithPath)
				if !ok {
					t.Fatalf("warning %d has no path: %v", i, w)
				}
				if !withPath.Path().Equal(tc.want[i]) {
					t.Errorf("warning %d on %s, want %s", i, withPath.Path(), tc.want[i])
				}
				if w.Summary() != "Override has no effect" {
					t.Errorf("warning %d summary %q", i, w.Summary())
				}
			}
		})
	}
}

func setAttribute(t *testing.T, plan *tfsdk.Plan, p path.Path, v any) {
	t.Helper()
	if d := plan.SetAttribute(context.Background(), p, v); d.HasError() {
		t.Fatal(d)
	}
}
