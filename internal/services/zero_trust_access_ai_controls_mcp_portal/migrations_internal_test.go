package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"fmt"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func serverIDs(t *testing.T, m ZeroTrustAccessAIControlsMcpPortalModel) []string {
	t.Helper()
	servers, d := m.Servers.AsStructSliceT(context.Background())
	if d.HasError() {
		t.Fatalf("AsStructSliceT: %v", d)
	}
	ids := make([]string, len(servers))
	for i, s := range servers {
		ids[i] = s.ServerID.ValueString()
	}
	return ids
}

func assertStrings(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %v, want %v", label, got, want)
		}
	}
}

func TestUpgradeMcpPortalToV502(t *testing.T) {
	ctx := context.Background()

	priorServers := []ZeroTrustAccessAIControlsMcpPortalServersModel{
		{ServerID: types.StringValue("gamma"), DefaultDisabled: types.BoolValue(false), OnBehalf: types.BoolValue(false)},
		{ServerID: types.StringValue("alpha"), DefaultDisabled: types.BoolValue(true), OnBehalf: types.BoolValue(true)},
		{ServerID: types.StringValue("beta"), DefaultDisabled: types.BoolValue(false), OnBehalf: types.BoolValue(true)},
	}
	prior := ZeroTrustAccessAIControlsMcpPortalModel{
		ID:      types.StringValue("mcp-sandbox"),
		Name:    types.StringValue("MCP Gateway (Sandbox)"),
		Servers: customfield.NewObjectListMust(ctx, priorServers),
	}

	t.Run("sorts servers by server_id for set-era state", func(t *testing.T) {
		upgraded, diags := upgradeMcpPortalToV502(ctx, prior, true)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if upgraded.ID.ValueString() != "mcp-sandbox" || upgraded.Name.ValueString() != "MCP Gateway (Sandbox)" {
			t.Errorf("scalar fields not preserved: id=%q name=%q", upgraded.ID.ValueString(), upgraded.Name.ValueString())
		}
		assertStrings(t, "server_ids", serverIDs(t, upgraded), []string{"alpha", "beta", "gamma"})

		servers, _ := upgraded.Servers.AsStructSliceT(ctx)
		if a := servers[0]; !a.DefaultDisabled.ValueBool() || !a.OnBehalf.ValueBool() {
			t.Errorf("alpha scalars not carried with element: %+v", a)
		}
		if g := servers[2]; g.DefaultDisabled.ValueBool() || g.OnBehalf.ValueBool() {
			t.Errorf("gamma scalars not carried with element: %+v", g)
		}
	})

	t.Run("preserves order for list-era state", func(t *testing.T) {
		upgraded, diags := upgradeMcpPortalToV502(ctx, prior, false)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assertStrings(t, "server_ids", serverIDs(t, upgraded), []string{"gamma", "alpha", "beta"})
	})

	for _, tc := range []struct {
		name    string
		servers customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel]
		check   func(customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel]) bool
	}{
		{"null stays null", customfield.NullObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel](ctx),
			func(v customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel]) bool {
				return v.IsNull()
			}},
		{"unknown stays unknown", customfield.UnknownObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel](ctx),
			func(v customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel]) bool {
				return v.IsUnknown()
			}},
		{"empty stays empty", customfield.NewObjectListMust(ctx, []ZeroTrustAccessAIControlsMcpPortalServersModel{}),
			func(v customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel]) bool {
				return !v.IsNull() && !v.IsUnknown() && len(v.Elements()) == 0
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upgraded, diags := upgradeMcpPortalToV502(ctx, ZeroTrustAccessAIControlsMcpPortalModel{
				ID:      types.StringValue("p"),
				Servers: tc.servers,
			}, true)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if !tc.check(upgraded.Servers) {
				t.Errorf("servers not preserved: %v", upgraded.Servers)
			}
		})
	}

	t.Run("preserves unknown nested values while sorting", func(t *testing.T) {
		serverType := customfield.NewNestedObjectListType[ZeroTrustAccessAIControlsMcpPortalServersModel](ctx).ElementType().(types.ObjectType)
		promptsType := serverType.AttrTypes["updated_prompts"].(types.ListType)
		toolsType := serverType.AttrTypes["updated_tools"].(types.ListType)
		mk := func(id string) attr.Value {
			v, d := types.ObjectValue(serverType.AttrTypes, map[string]attr.Value{
				"server_id":        types.StringValue(id),
				"default_disabled": types.BoolValue(false),
				"on_behalf":        types.BoolValue(true),
				"updated_prompts":  types.ListNull(promptsType.ElemType),
				"updated_tools":    types.ListUnknown(toolsType.ElemType),
			})
			if d.HasError() {
				t.Fatalf("create server value: %v", d)
			}
			return v
		}
		servers, d := customfield.NewObjectListFromAttributes[ZeroTrustAccessAIControlsMcpPortalServersModel](
			ctx, []attr.Value{mk("beta"), mk("alpha")},
		)
		if d.HasError() {
			t.Fatalf("create servers list: %v", d)
		}

		upgraded, diags := upgradeMcpPortalToV502(ctx, ZeroTrustAccessAIControlsMcpPortalModel{Servers: servers}, true)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		first := upgraded.Servers.Elements()[0].(types.Object).Attributes()
		if first["server_id"].(types.String).ValueString() != "alpha" {
			t.Errorf("expected alpha first, got %v", first["server_id"])
		}
		if !first["updated_tools"].IsUnknown() || !first["updated_prompts"].IsNull() {
			t.Errorf("nested null/unknown not preserved: %v", first)
		}
	})
}

// runMcpPortalUpgrade drives the registered upgrader for priorVersion with raw
// state JSON, exactly as Terraform does on the first plan after a provider
// upgrade, and returns the decoded upgraded model.
func runMcpPortalUpgrade(t *testing.T, priorVersion int64, rawJSON string) ZeroTrustAccessAIControlsMcpPortalModel {
	t.Helper()
	ctx := context.Background()

	r := &ZeroTrustAccessAIControlsMcpPortalResource{}
	upgrader, ok := r.UpgradeState(ctx)[priorVersion]
	if !ok {
		t.Fatalf("no upgrader registered for prior version %d", priorVersion)
	}

	rawState := &tfprotov6.RawState{JSON: []byte(rawJSON)}
	rawValue, err := rawState.Unmarshal(upgrader.PriorSchema.Type().TerraformType(ctx))
	if err != nil {
		t.Fatalf("decode prior raw state: %v", err)
	}
	priorState := tfsdk.State{Raw: rawValue, Schema: *upgrader.PriorSchema}

	req := resource.UpgradeStateRequest{RawState: rawState, State: &priorState}
	resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	upgrader.StateUpgrader(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}

	var out ZeroTrustAccessAIControlsMcpPortalModel
	if diags := resp.State.Get(ctx, &out); diags.HasError() {
		t.Fatalf("decode upgraded state: %v", diags)
	}
	return out
}

const mcpPortalPriorStateJSON = `{
	"id":"mcp-sandbox",
	"account_id":"acct",
	"hostname":"mcp.example.com",
	"name":"MCP Gateway (Sandbox)",
	"description":null,
	"allow_code_mode":true,
	"code_mode":null,
	"secure_web_gateway":false,
	"servers":[
		{"server_id":"beta","default_disabled":false,"on_behalf":false,"updated_prompts":null,
		 "updated_tools":[{"name":"get_b","alias":"b alias","description":null,"enabled":true}]},
		{"server_id":"alpha","default_disabled":true,"on_behalf":true,"updated_prompts":null,"updated_tools":null}
	],
	"created_at":null,
	"created_by":null,
	"modified_at":null,
	"modified_by":null
}`

// TestUpgradeMcpPortal_FrameworkDecode exercises the real upgrade path for
// every prior version. Version 501 state was written as a Set and is sorted by
// server_id; list-era 0/500 state keeps its stored order. In all cases nested
// values travel with their server element.
func TestUpgradeMcpPortal_FrameworkDecode(t *testing.T) {
	for _, tc := range []struct {
		version int64
		wantIDs []string
	}{
		{0, []string{"beta", "alpha"}},
		{500, []string{"beta", "alpha"}},
		{501, []string{"alpha", "beta"}},
	} {
		t.Run(fmt.Sprintf("from %d", tc.version), func(t *testing.T) {
			out := runMcpPortalUpgrade(t, tc.version, mcpPortalPriorStateJSON)

			if out.ID.ValueString() != "mcp-sandbox" || out.Name.ValueString() != "MCP Gateway (Sandbox)" {
				t.Errorf("scalar fields not preserved: id=%q name=%q", out.ID.ValueString(), out.Name.ValueString())
			}
			assertStrings(t, "server_ids", serverIDs(t, out), tc.wantIDs)

			servers, _ := out.Servers.AsStructSliceT(context.Background())
			byID := map[string]ZeroTrustAccessAIControlsMcpPortalServersModel{}
			for _, s := range servers {
				byID[s.ServerID.ValueString()] = s
			}
			if a := byID["alpha"]; !a.DefaultDisabled.ValueBool() || !a.OnBehalf.ValueBool() || a.UpdatedTools != nil {
				t.Errorf("alpha not preserved: %+v", a)
			}
			b := byID["beta"]
			if b.DefaultDisabled.ValueBool() || b.OnBehalf.ValueBool() || b.UpdatedTools == nil || len(*b.UpdatedTools) != 1 {
				t.Fatalf("beta not preserved: %+v", b)
			}
			if tool := (*b.UpdatedTools)[0]; tool.Name.ValueString() != "get_b" || tool.Alias.ValueString() != "b alias" {
				t.Errorf("beta tool not preserved: %+v", tool)
			}
		})
	}
}

// TestUpgradeMcpPortal_FrameworkDecodeNullAndEmpty covers portals with no
// attached servers (the common case) through the real 501 upgrade path.
func TestUpgradeMcpPortal_FrameworkDecodeNullAndEmpty(t *testing.T) {
	base := `{"id":"p","account_id":"acct","hostname":"mcp.example.com","name":"n","description":null,
		"allow_code_mode":true,"code_mode":null,"secure_web_gateway":false,%s
		"created_at":null,"created_by":null,"modified_at":null,"modified_by":null}`

	t.Run("null servers", func(t *testing.T) {
		out := runMcpPortalUpgrade(t, 501, fmt.Sprintf(base, `"servers":null,`))
		if !out.Servers.IsNull() {
			t.Errorf("expected servers to remain null")
		}
	})
	t.Run("empty servers", func(t *testing.T) {
		out := runMcpPortalUpgrade(t, 501, fmt.Sprintf(base, `"servers":[],`))
		if out.Servers.IsNull() || out.Servers.IsUnknown() || len(out.Servers.Elements()) != 0 {
			t.Errorf("expected a known, empty servers list, got %v", out.Servers)
		}
	})
}
