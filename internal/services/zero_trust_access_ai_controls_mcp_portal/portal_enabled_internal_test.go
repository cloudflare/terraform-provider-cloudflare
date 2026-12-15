package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// These tests cover GitHub #7407. Portal reads merge each server's own tool
// and prompt overrides with the portal's into one list. agw-config-api reports
// which level set each value: server_enabled / portal_enabled next to
// server_alias / portal_alias and server_description / portal_description
// (combineUpdatedInstructions in src/foundation/capabilitiesManager.ts). The
// fixtures below follow that function: server entries first, in server order,
// a portal entry merged into the server entry with the same name, and the key
// omitted when neither level has overrides.

const testAccountID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// portalAPI serves every portal request with the current result body.
type portalAPI struct {
	servers []any
}

func newPortalAPI(t *testing.T) (*portalAPI, *ZeroTrustAccessAIControlsMcpPortalResource) {
	t.Helper()
	api := &portalAPI{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result": map[string]any{
				"id":                 "portal",
				"hostname":           "portal.example.invalid",
				"name":               "Portal",
				"allow_code_mode":    true,
				"code_mode":          "opt_in",
				"secure_web_gateway": false,
				"created_at":         "2026-11-10T00:00:00Z",
				"created_by":         "synthetic",
				"modified_at":        "2026-11-10T00:00:00Z",
				"modified_by":        "synthetic",
				"servers":            api.servers,
			},
		})
	}))
	t.Cleanup(srv.Close)
	r := &ZeroTrustAccessAIControlsMcpPortalResource{client: cloudflare.NewClient(
		option.WithAPIToken("synthetic-token"),
		option.WithBaseURL(srv.URL+"/client/v4/"),
		option.WithHTTPClient(srv.Client()),
		option.WithMaxRetries(0),
	)}
	return api, r
}

func overrideTool(name string, enabled *bool, alias *string) *ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel {
	return &ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{
		Name:        types.StringValue(name),
		Alias:       types.StringPointerValue(alias),
		Description: types.StringNull(),
		Enabled:     types.BoolPointerValue(enabled),
	}
}

func overridePrompt(name string, enabled *bool) *ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel {
	return &ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel{
		Name:        types.StringValue(name),
		Alias:       types.StringNull(),
		Description: types.StringNull(),
		Enabled:     types.BoolPointerValue(enabled),
	}
}

func strPtr(s string) *string { return &s }

func portalWithServer(t *testing.T, tools *[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel, prompts *[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel) ZeroTrustAccessAIControlsMcpPortalModel {
	t.Helper()
	return ZeroTrustAccessAIControlsMcpPortalModel{
		ID:               types.StringValue("portal"),
		AccountID:        types.StringValue(testAccountID),
		Hostname:         types.StringValue("portal.example.invalid"),
		Name:             types.StringValue("Portal"),
		AllowCodeMode:    types.BoolValue(true),
		CodeMode:         types.StringValue("opt_in"),
		SecureWebGateway: types.BoolValue(false),
		Servers: customfield.NewObjectListMust(context.Background(), []ZeroTrustAccessAIControlsMcpPortalServersModel{{
			ServerID:        types.StringValue("srv"),
			DefaultDisabled: types.BoolValue(false),
			OnBehalf:        types.BoolValue(false),
			UpdatedTools:    tools,
			UpdatedPrompts:  prompts,
		}}),
	}
}

func stateOf(t *testing.T, m ZeroTrustAccessAIControlsMcpPortalModel) tfsdk.State {
	t.Helper()
	s := tfsdk.State{Schema: ResourceSchema(context.Background())}
	if d := s.Set(context.Background(), &m); d.HasError() {
		t.Fatal(d)
	}
	return s
}

func planOf(t *testing.T, m ZeroTrustAccessAIControlsMcpPortalModel) tfsdk.Plan {
	t.Helper()
	p := tfsdk.Plan{Schema: ResourceSchema(context.Background())}
	if d := p.Set(context.Background(), &m); d.HasError() {
		t.Fatal(d)
	}
	return p
}

// overridesIn renders the single server's tool and prompt overrides as
// "name enabled=... alias=..." lines, or nil for a null list.
func overridesIn(t *testing.T, s tfsdk.State) (tools, prompts []string) {
	t.Helper()
	ctx := context.Background()
	var m ZeroTrustAccessAIControlsMcpPortalModel
	if d := s.Get(ctx, &m); d.HasError() {
		t.Fatal(d)
	}
	servers, d := m.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		t.Fatal(d)
	}
	if len(servers) != 1 {
		t.Fatalf("got %d servers, want 1", len(servers))
	}
	render := func(name types.String, enabled types.Bool, alias types.String) string {
		return fmt.Sprintf("%s enabled=%s alias=%s", name.ValueString(), enabled, alias)
	}
	if ts := servers[0].UpdatedTools; ts != nil {
		tools = []string{}
		for _, v := range *ts {
			tools = append(tools, render(v.Name, v.Enabled, v.Alias))
		}
	}
	if ps := servers[0].UpdatedPrompts; ps != nil {
		prompts = []string{}
		for _, v := range *ps {
			prompts = append(prompts, render(v.Name, v.Enabled, v.Alias))
		}
	}
	return tools, prompts
}

func assertOverrides(t *testing.T, label string, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got  %#v\n want %#v", label, got, want)
	}
}

func refresh(t *testing.T, r *ZeroTrustAccessAIControlsMcpPortalResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State
}

// mixedServer is a server with its own overrides (lookup, search, the
// summarize prompt) and portal overrides: pinned (enabled false over the
// server's true), aliased (alias only, so enabled is inherited) and extra (a
// tool the server does not override).
func mixedServer(pinnedEnabled bool) map[string]any {
	return map[string]any{
		"server_id": "srv", "default_disabled": false, "on_behalf": false,
		"updated_tools": []any{
			map[string]any{"name": "lookup", "enabled": true, "server_enabled": true, "server_description": "server-owned"},
			map[string]any{"name": "pinned", "enabled": pinnedEnabled, "server_enabled": true, "portal_enabled": pinnedEnabled},
			map[string]any{"name": "aliased", "enabled": false, "server_enabled": false, "portal_alias": "portal-alias"},
			map[string]any{"name": "search", "server_alias": "server-alias"},
			map[string]any{"name": "extra", "enabled": true, "portal_enabled": true},
		},
		"updated_prompts": []any{
			map[string]any{"name": "summarize", "enabled": false, "server_enabled": false},
		},
	}
}

func TestReadKeepsOnlyPortalOverrides(t *testing.T) {
	api, r := newPortalAPI(t)
	f, tr := false, true
	tools := []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{
		overrideTool("pinned", &f, nil),
		overrideTool("aliased", nil, strPtr("portal-alias")),
		overrideTool("extra", &tr, nil),
	}
	state := stateOf(t, portalWithServer(t, &tools, nil))

	api.servers = []any{mixedServer(false)}
	state = refresh(t, r, state)
	gotTools, gotPrompts := overridesIn(t, state)
	assertOverrides(t, "refresh tools", gotTools, []string{
		`pinned enabled=false alias=<null>`,
		`aliased enabled=<null> alias="portal-alias"`,
		`extra enabled=true alias=<null>`,
	})
	assertOverrides(t, "refresh prompts", gotPrompts, nil)

	// A change made on the portal outside Terraform still shows up.
	api.servers = []any{mixedServer(true)}
	state = refresh(t, r, state)
	gotTools, _ = overridesIn(t, state)
	assertOverrides(t, "refresh after portal change", gotTools, []string{
		`pinned enabled=true alias=<null>`,
		`aliased enabled=<null> alias="portal-alias"`,
		`extra enabled=true alias=<null>`,
	})
}

func TestImportKeepsOnlyPortalOverrides(t *testing.T) {
	api, r := newPortalAPI(t)
	api.servers = []any{mixedServer(false)}
	resp := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(context.Background())}}
	r.ImportState(context.Background(), resource.ImportStateRequest{ID: testAccountID + "/portal"}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	gotTools, gotPrompts := overridesIn(t, resp.State)
	assertOverrides(t, "import tools", gotTools, []string{
		`pinned enabled=false alias=<null>`,
		`aliased enabled=<null> alias="portal-alias"`,
		`extra enabled=true alias=<null>`,
	})
	assertOverrides(t, "import prompts", gotPrompts, nil)
}

// With no portal overrides left, the list follows prior state: [] stays [],
// null stays null. The API cannot tell the two apart, and omits the key when
// neither level has overrides.
func TestReadEmptyPortalOverridesFollowPriorState(t *testing.T) {
	serverOnly := map[string]any{
		"server_id": "srv", "default_disabled": false, "on_behalf": false,
		"updated_tools":   []any{map[string]any{"name": "lookup", "enabled": true, "server_enabled": true}},
		"updated_prompts": []any{map[string]any{"name": "summarize", "enabled": false, "server_enabled": false}},
	}
	noOverrides := map[string]any{"server_id": "srv", "default_disabled": false, "on_behalf": false}

	empty := func() *[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel {
		return &[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{}
	}
	emptyPrompts := func() *[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel {
		return &[]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel{}
	}

	for _, tc := range []struct {
		name     string
		response map[string]any
		prior    ZeroTrustAccessAIControlsMcpPortalModel
		want     []string
	}{
		{"server overrides, empty config", serverOnly, portalWithServer(t, empty(), emptyPrompts()), []string{}},
		{"server overrides, unset config", serverOnly, portalWithServer(t, nil, nil), nil},
		{"no overrides, empty config", noOverrides, portalWithServer(t, empty(), emptyPrompts()), []string{}},
		{"no overrides, unset config", noOverrides, portalWithServer(t, nil, nil), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api, r := newPortalAPI(t)
			api.servers = []any{tc.response}
			gotTools, gotPrompts := overridesIn(t, refresh(t, r, stateOf(t, tc.prior)))
			assertOverrides(t, "tools", gotTools, tc.want)
			assertOverrides(t, "prompts", gotPrompts, tc.want)
		})
	}
}

// After a write the API returns the server's overrides next to the planned
// ones. The state must still match the plan, including a planned entry that
// sets only name and so carries no portal_* key.
func TestWriteResultMatchesPlanWithServerOverrides(t *testing.T) {
	f := false
	planned := func() ZeroTrustAccessAIControlsMcpPortalModel {
		tools := []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{
			overrideTool("pinned", &f, nil),
			overrideTool("bare", nil, nil),
		}
		prompts := []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel{overridePrompt("draft", &f)}
		return portalWithServer(t, &tools, &prompts)
	}
	response := map[string]any{
		"server_id": "srv", "default_disabled": false, "on_behalf": false,
		"updated_tools": []any{
			map[string]any{"name": "lookup", "enabled": true, "server_enabled": true},
			map[string]any{"name": "pinned", "enabled": false, "server_enabled": true, "portal_enabled": false},
			map[string]any{"name": "bare"},
		},
		"updated_prompts": []any{
			map[string]any{"name": "summarize", "enabled": false, "server_enabled": false},
			map[string]any{"name": "draft", "enabled": false, "portal_enabled": false},
		},
	}
	wantTools := []string{`pinned enabled=false alias=<null>`, `bare enabled=<null> alias=<null>`}
	wantPrompts := []string{`draft enabled=false alias=<null>`}
	ctx := context.Background()

	t.Run("create", func(t *testing.T) {
		api, r := newPortalAPI(t)
		api.servers = []any{response}
		resp := resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
		r.Create(ctx, resource.CreateRequest{Plan: planOf(t, planned())}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		gotTools, gotPrompts := overridesIn(t, resp.State)
		assertOverrides(t, "tools", gotTools, wantTools)
		assertOverrides(t, "prompts", gotPrompts, wantPrompts)
	})

	t.Run("update", func(t *testing.T) {
		api, r := newPortalAPI(t)
		api.servers = []any{response}
		resp := resource.UpdateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
		prior := portalWithServer(t, nil, nil)
		r.Update(ctx, resource.UpdateRequest{Plan: planOf(t, planned()), State: stateOf(t, prior)}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		gotTools, gotPrompts := overridesIn(t, resp.State)
		assertOverrides(t, "tools", gotTools, wantTools)
		assertOverrides(t, "prompts", gotPrompts, wantPrompts)
	})
}

// serversIn renders every server's overrides as "server list: name
// enabled=... alias=..." lines, in state order.
func serversIn(t *testing.T, s tfsdk.State) []string {
	t.Helper()
	ctx := context.Background()
	var m ZeroTrustAccessAIControlsMcpPortalModel
	if d := s.Get(ctx, &m); d.HasError() {
		t.Fatal(d)
	}
	servers, d := m.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		t.Fatal(d)
	}
	out := []string{}
	for _, srv := range servers {
		id := srv.ServerID.ValueString()
		out = append(out, id)
		if ts := srv.UpdatedTools; ts != nil {
			for _, v := range *ts {
				out = append(out, fmt.Sprintf("%s tool: %s enabled=%s alias=%s", id, v.Name.ValueString(), v.Enabled, v.Alias))
			}
		}
		if ps := srv.UpdatedPrompts; ps != nil {
			for _, v := range *ps {
				out = append(out, fmt.Sprintf("%s prompt: %s enabled=%s alias=%s", id, v.Name.ValueString(), v.Enabled, v.Alias))
			}
		}
	}
	return out
}

func portalWithServers(t *testing.T, servers ...ZeroTrustAccessAIControlsMcpPortalServersModel) ZeroTrustAccessAIControlsMcpPortalModel {
	t.Helper()
	m := portalWithServer(t, nil, nil)
	m.Servers = customfield.NewObjectListMust(context.Background(), servers)
	return m
}

func serverWithTools(id string, tools ...*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel) ZeroTrustAccessAIControlsMcpPortalServersModel {
	return ZeroTrustAccessAIControlsMcpPortalServersModel{
		ServerID:        types.StringValue(id),
		DefaultDisabled: types.BoolValue(false),
		OnBehalf:        types.BoolValue(false),
		UpdatedTools:    &tools,
	}
}

// A null entry in servers names no server. It is dropped instead of
// panicking on the nil map.
func TestReadSkipsNullServers(t *testing.T) {
	api, r := newPortalAPI(t)
	f := false
	tools := []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{overrideTool("pinned", &f, nil)}
	api.servers = []any{nil, mixedServer(false), nil}
	state := refresh(t, r, stateOf(t, portalWithServer(t, &tools, nil)))
	gotTools, _ := overridesIn(t, state)
	assertOverrides(t, "tools", gotTools, []string{
		`pinned enabled=false alias=<null>`,
		`aliased enabled=<null> alias="portal-alias"`,
		`extra enabled=true alias=<null>`,
	})
}

// agw-config-api before 2026.11.2 sends enabled without server_enabled or
// portal_enabled. Such an entry is kept with its enabled, as before #7407:
// the API does not say which level set it.
func TestReadLegacyAPIKeepsEnabled(t *testing.T) {
	api, r := newPortalAPI(t)
	f := false
	tools := []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{
		overrideTool("pinned", &f, nil),
		overrideTool("aliased", nil, strPtr("portal-alias")),
	}
	api.servers = []any{map[string]any{
		"server_id": "srv", "default_disabled": false, "on_behalf": false,
		"updated_tools": []any{
			map[string]any{"name": "lookup", "enabled": true, "server_description": "server-owned"},
			map[string]any{"name": "pinned", "enabled": false},
			map[string]any{"name": "aliased", "portal_alias": "portal-alias"},
			map[string]any{"name": "search", "server_alias": "server-alias"},
		},
	}}
	gotTools, _ := overridesIn(t, refresh(t, r, stateOf(t, portalWithServer(t, &tools, nil))))
	assertOverrides(t, "tools", gotTools, []string{
		`pinned enabled=false alias=<null>`,
		`aliased enabled=<null> alias="portal-alias"`,
		`lookup enabled=true alias=<null>`,
	})
}

// A response that does not match the API's shape is an error, not a panic
// and not a silently dropped list.
func TestReadMalformedOverridesIsError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		server any
	}{
		{"tool is a number", map[string]any{"server_id": "srv", "updated_tools": []any{1}}},
		{"prompts is an object", map[string]any{"server_id": "srv", "updated_prompts": map[string]any{"name": "x"}}},
		{"server is a string", "srv"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api, r := newPortalAPI(t)
			api.servers = []any{tc.server}
			state := stateOf(t, portalWithServer(t, nil, nil))
			resp := resource.ReadResponse{State: state}
			r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("Read returned no error; state servers: %v", serversIn(t, resp.State))
			}
		})
	}
}

// Servers removed or added outside Terraform show up on refresh. A removed
// server's overrides do not move onto a neighbour, and an added server
// brings only its portal overrides.
func TestReadServersChangedOutsideTerraform(t *testing.T) {
	f, tr := false, true
	prior := func() ZeroTrustAccessAIControlsMcpPortalModel {
		return portalWithServers(t,
			serverWithTools("srv-a", overrideTool("a-tool", &f, strPtr("a-alias"))),
			serverWithTools("srv-b", overrideTool("b-tool", &tr, nil)),
		)
	}
	serverA := map[string]any{
		"server_id": "srv-a", "default_disabled": false, "on_behalf": false,
		"updated_tools": []any{map[string]any{"name": "a-tool", "enabled": false, "portal_enabled": false, "portal_alias": "a-alias"}},
	}
	serverB := map[string]any{
		"server_id": "srv-b", "default_disabled": false, "on_behalf": false,
		"updated_tools": []any{map[string]any{"name": "b-tool", "enabled": true, "portal_enabled": true}},
	}
	serverC := map[string]any{
		"server_id": "srv-c", "default_disabled": false, "on_behalf": false,
		"updated_tools": []any{
			map[string]any{"name": "c-server", "enabled": true, "server_enabled": true, "server_alias": "server-alias"},
			map[string]any{"name": "c-portal", "enabled": false, "server_enabled": true, "portal_enabled": false, "portal_alias": "c-alias"},
		},
		"updated_prompts": []any{map[string]any{"name": "c-prompt", "portal_description": "portal-description"}},
	}

	t.Run("removed", func(t *testing.T) {
		api, r := newPortalAPI(t)
		api.servers = []any{serverB}
		got := serversIn(t, refresh(t, r, stateOf(t, prior())))
		assertOverrides(t, "servers", got, []string{
			"srv-b",
			`srv-b tool: b-tool enabled=true alias=<null>`,
		})
	})

	t.Run("added", func(t *testing.T) {
		api, r := newPortalAPI(t)
		api.servers = []any{serverC, serverB, serverA}
		got := serversIn(t, refresh(t, r, stateOf(t, prior())))
		assertOverrides(t, "servers", got, []string{
			"srv-a",
			`srv-a tool: a-tool enabled=false alias="a-alias"`,
			"srv-b",
			`srv-b tool: b-tool enabled=true alias=<null>`,
			"srv-c",
			`srv-c tool: c-portal enabled=false alias="c-alias"`,
			`srv-c prompt: c-prompt enabled=<null> alias=<null>`,
		})
	})
}
