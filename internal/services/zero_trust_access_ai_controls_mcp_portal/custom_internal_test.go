package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type testTool struct {
	Name  string  `json:"name"`
	Alias *string `json:"alias,omitempty"`
}

type testServer struct {
	ServerID     string     `json:"server_id"`
	UpdatedTools []testTool `json:"updated_tools"`
}

func responseJSON(t *testing.T, servers []testServer) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"success": true,
		"result": map[string]any{
			"id":       "portal",
			"hostname": "portal.example.com",
			"name":     "Portal",
			"servers":  servers,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func decodeServers(t *testing.T, data []byte) []testServer {
	t.Helper()
	var env struct {
		Result struct {
			Servers []testServer `json:"servers"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatal(err)
	}
	return env.Result.Servers
}

func idsOf(servers []testServer) []string {
	out := make([]string, len(servers))
	for i, s := range servers {
		out[i] = s.ServerID
	}
	return out
}

func toolNames(tools []testTool) []string {
	out := make([]string, len(tools))
	for i, tl := range tools {
		out[i] = tl.Name
	}
	return out
}

func portalModel(t *testing.T, servers ...ZeroTrustAccessAIControlsMcpPortalServersModel) *ZeroTrustAccessAIControlsMcpPortalModel {
	t.Helper()
	return &ZeroTrustAccessAIControlsMcpPortalModel{
		ID:      types.StringValue("portal"),
		Servers: customfield.NewObjectListMust(context.Background(), servers),
	}
}

func serverModel(id string, tools ...string) ZeroTrustAccessAIControlsMcpPortalServersModel {
	s := ZeroTrustAccessAIControlsMcpPortalServersModel{
		ServerID:        types.StringValue(id),
		DefaultDisabled: types.BoolValue(false),
		OnBehalf:        types.BoolValue(true),
	}
	if len(tools) > 0 {
		ts := make([]*ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel, len(tools))
		for i, n := range tools {
			ts[i] = &ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel{
				Name:        types.StringValue(n),
				Alias:       types.StringNull(),
				Description: types.StringNull(),
				Enabled:     types.BoolValue(true),
			}
		}
		s.UpdatedTools = &ts
	}
	return s
}

func TestReorderServersJSON_MatchesPriorOrder(t *testing.T) {
	t.Parallel()

	prior := snapshotServerOrder(portalModel(t, serverModel("charlie"), serverModel("alpha"), serverModel("bravo")))
	api := responseJSON(t, []testServer{{ServerID: "alpha"}, {ServerID: "bravo"}, {ServerID: "charlie"}})

	out, err := reorderServersJSON(api, prior)
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, "servers", idsOf(decodeServers(t, out)), []string{"charlie", "alpha", "bravo"})
}

func TestReorderServersJSON_UnmatchedServersSortedAfterMatched(t *testing.T) {
	t.Parallel()

	prior := snapshotServerOrder(portalModel(t, serverModel("mike"), serverModel("alpha")))
	api := responseJSON(t, []testServer{{ServerID: "zulu"}, {ServerID: "alpha"}, {ServerID: "delta"}, {ServerID: "mike"}})

	out, err := reorderServersJSON(api, prior)
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, "servers", idsOf(decodeServers(t, out)), []string{"mike", "alpha", "delta", "zulu"})
}

func TestReorderServersJSON_NoPriorSortsByServerID(t *testing.T) {
	t.Parallel()

	api := responseJSON(t, []testServer{
		{ServerID: "charlie", UpdatedTools: []testTool{{Name: "z"}, {Name: "a"}}},
		{ServerID: "alpha"},
	})
	for name, snap := range map[string]*serverOrderSnapshot{
		"nil snapshot":    nil,
		"null servers":    snapshotServerOrder(&ZeroTrustAccessAIControlsMcpPortalModel{Servers: customfield.NullObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel](context.Background())}),
		"unknown servers": snapshotServerOrder(&ZeroTrustAccessAIControlsMcpPortalModel{Servers: customfield.UnknownObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel](context.Background())}),
	} {
		t.Run(name, func(t *testing.T) {
			out, err := reorderServersJSON(api, snap)
			if err != nil {
				t.Fatal(err)
			}
			servers := decodeServers(t, out)
			assertStrings(t, "servers", idsOf(servers), []string{"alpha", "charlie"})
			// Tools keep the API order when there is no prior order.
			assertStrings(t, "charlie tools", toolNames(servers[1].UpdatedTools), []string{"z", "a"})
		})
	}
}

func TestReorderServersJSON_ToolsMatchPriorOrder(t *testing.T) {
	t.Parallel()

	prior := snapshotServerOrder(portalModel(t,
		serverModel("alpha", "get_c", "get_a", "get_b"),
		serverModel("bravo", "get_y", "get_x"),
	))
	api := responseJSON(t, []testServer{
		{ServerID: "bravo", UpdatedTools: []testTool{{Name: "get_x"}, {Name: "get_new"}, {Name: "get_y"}}},
		{ServerID: "alpha", UpdatedTools: []testTool{{Name: "get_a"}, {Name: "get_b"}, {Name: "get_c"}}},
	})

	out, err := reorderServersJSON(api, prior)
	if err != nil {
		t.Fatal(err)
	}
	servers := decodeServers(t, out)
	assertStrings(t, "servers", idsOf(servers), []string{"alpha", "bravo"})
	assertStrings(t, "alpha tools", toolNames(servers[0].UpdatedTools), []string{"get_c", "get_a", "get_b"})
	// Unmatched tools keep their API position relative to each other, after matched ones.
	assertStrings(t, "bravo tools", toolNames(servers[1].UpdatedTools), []string{"get_y", "get_x", "get_new"})
}

func TestReorderServersJSON_PassThrough(t *testing.T) {
	t.Parallel()

	prior := snapshotServerOrder(portalModel(t, serverModel("alpha")))
	for name, body := range map[string]string{
		"no servers key": `{"result":{"id":"portal"}}`,
		"null servers":   `{"result":{"id":"portal","servers":null}}`,
		"null result":    `{"result":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			out, err := reorderServersJSON([]byte(body), prior)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != body {
				t.Errorf("body changed: got %s, want %s", out, body)
			}
		})
	}
}

func TestReorderServersJSON_PreservesOtherFields(t *testing.T) {
	t.Parallel()

	body := `{"success":true,"errors":[],"result":{"id":"portal","name":"Portal","allow_code_mode":false,` +
		`"servers":[{"server_id":"b","on_behalf":false,"default_disabled":true,"updated_tools":null},` +
		`{"server_id":"a","on_behalf":true,"default_disabled":false}]}}`
	out, err := reorderServersJSON([]byte(body), nil)
	if err != nil {
		t.Fatal(err)
	}

	var got, want map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(body), &want); err != nil {
		t.Fatal(err)
	}
	ws := want["result"].(map[string]any)["servers"].([]any)
	want["result"].(map[string]any)["servers"] = []any{ws[1], ws[0]}

	gb, _ := json.Marshal(got)
	wb, _ := json.Marshal(want)
	if string(gb) != string(wb) {
		t.Errorf("got  %s\nwant %s", gb, wb)
	}
}

func TestOrderByPrior_Duplicates(t *testing.T) {
	t.Parallel()

	got := orderByPrior([]string{"a", "b", "a"}, []string{"a", "a", "b"}, true)
	want := []int{0, 2, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("orderByPrior = %v, want %v", got, want)
		}
	}
}

// TestReadKeepsNoRefreshFieldsOnTheRightServer exercises the full decode path
// used by Read: tool alias is no_refresh (the API does not return it), so it is
// carried over from prior state positionally. If the API returns servers in a
// different order and the response is not reordered first, the alias lands on
// the wrong server or tool. This is the same failure mode as GitHub #7294.
func TestReadKeepsNoRefreshFieldsOnTheRightServer(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bravo := serverModel("bravo", "get_y", "get_x")
	(*bravo.UpdatedTools)[1].Alias = types.StringValue("x alias")
	alpha := serverModel("alpha", "get_a")
	state := portalModel(t, bravo, alpha)

	api := responseJSON(t, []testServer{
		{ServerID: "alpha", UpdatedTools: []testTool{{Name: "get_a"}}},
		{ServerID: "bravo", UpdatedTools: []testTool{{Name: "get_x"}, {Name: "get_y"}}},
	})

	reordered, err := reorderServersJSON(api, snapshotServerOrder(state))
	if err != nil {
		t.Fatal(err)
	}
	env := ZeroTrustAccessAIControlsMcpPortalResultEnvelope{*state}
	if err := apijson.Unmarshal(reordered, &env); err != nil {
		t.Fatal(err)
	}

	servers, d := env.Result.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		t.Fatalf("AsStructSliceT: %v", d)
	}
	ids := make([]string, len(servers))
	for i, s := range servers {
		ids[i] = s.ServerID.ValueString()
	}
	assertStrings(t, "servers", ids, []string{"bravo", "alpha"})

	tools := *servers[0].UpdatedTools
	if tools[0].Name.ValueString() != "get_y" || !tools[0].Alias.IsNull() {
		t.Errorf("bravo tool 0 = %s alias=%s, want get_y with null alias", tools[0].Name, tools[0].Alias)
	}
	if tools[1].Name.ValueString() != "get_x" || tools[1].Alias.ValueString() != "x alias" {
		t.Errorf("bravo tool 1 = %s alias=%s, want get_x with alias %q", tools[1].Name, tools[1].Alias, "x alias")
	}
	if a := (*servers[1].UpdatedTools)[0]; a.Name.ValueString() != "get_a" || !a.Alias.IsNull() {
		t.Errorf("alpha tool = %s alias=%s, want get_a with null alias", a.Name, a.Alias)
	}
}

// decodeLikeRead runs the same steps as Read: reorder the response to prior
// order, align prior state to the response by key, then decode over prior.
func decodeLikeRead(t *testing.T, state *ZeroTrustAccessAIControlsMcpPortalModel, api []byte) []ZeroTrustAccessAIControlsMcpPortalServersModel {
	t.Helper()
	ctx := context.Background()

	reordered, err := reorderServersJSON(api, snapshotServerOrder(state))
	if err != nil {
		t.Fatal(err)
	}
	env := ZeroTrustAccessAIControlsMcpPortalResultEnvelope{*state}
	if err := alignPriorServers(ctx, reordered, &env.Result); err != nil {
		t.Fatal(err)
	}
	if err := apijson.Unmarshal(reordered, &env); err != nil {
		t.Fatal(err)
	}
	servers, d := env.Result.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		t.Fatalf("AsStructSliceT: %v", d)
	}
	return servers
}

type toolAlias struct{ server, tool, alias string }

// aliasesOf lists every tool with its alias ("" when null).
func aliasesOf(servers []ZeroTrustAccessAIControlsMcpPortalServersModel) []toolAlias {
	var out []toolAlias
	for _, s := range servers {
		if s.UpdatedTools == nil {
			continue
		}
		for _, tl := range *s.UpdatedTools {
			out = append(out, toolAlias{s.ServerID.ValueString(), tl.Name.ValueString(), tl.Alias.ValueString()})
		}
	}
	return out
}

func assertAliases(t *testing.T, got []toolAlias, want ...toolAlias) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("tools = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("tool %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// A server removed outside Terraform must not pass its no_refresh tool alias
// to the server that now sits at its index.
func TestAlignPriorServers_ServerRemovedOutOfBand(t *testing.T) {
	t.Parallel()

	bravo := serverModel("bravo", "get_y")
	(*bravo.UpdatedTools)[0].Alias = types.StringValue("bravo alias")
	alpha := serverModel("alpha", "get_a")
	state := portalModel(t, bravo, alpha)

	api := responseJSON(t, []testServer{{ServerID: "alpha", UpdatedTools: []testTool{{Name: "get_a"}}}})

	assertAliases(t, aliasesOf(decodeLikeRead(t, state, api)), toolAlias{"alpha", "get_a", ""})
}

// A tool removed outside Terraform must not pass its alias to the next tool.
func TestAlignPriorServers_ToolRemovedOutOfBand(t *testing.T) {
	t.Parallel()

	bravo := serverModel("bravo", "get_x", "get_y")
	(*bravo.UpdatedTools)[0].Alias = types.StringValue("x alias")
	(*bravo.UpdatedTools)[1].Alias = types.StringValue("y alias")
	state := portalModel(t, bravo)

	api := responseJSON(t, []testServer{{ServerID: "bravo", UpdatedTools: []testTool{{Name: "get_y"}}}})

	assertAliases(t, aliasesOf(decodeLikeRead(t, state, api)), toolAlias{"bravo", "get_y", "y alias"})
}

// A middle server replaced outside Terraform: the new server gets nothing
// from prior state, and the servers around it keep their own aliases.
func TestAlignPriorServers_MiddleServerReplaced(t *testing.T) {
	t.Parallel()

	a := serverModel("a", "get_a")
	(*a.UpdatedTools)[0].Alias = types.StringValue("a alias")
	b := serverModel("b", "get_b")
	(*b.UpdatedTools)[0].Alias = types.StringValue("b alias")
	c := serverModel("c", "get_c")
	(*c.UpdatedTools)[0].Alias = types.StringValue("c alias")
	state := portalModel(t, a, b, c)

	api := responseJSON(t, []testServer{
		{ServerID: "c", UpdatedTools: []testTool{{Name: "get_c"}}},
		{ServerID: "a", UpdatedTools: []testTool{{Name: "get_a"}}},
		{ServerID: "d", UpdatedTools: []testTool{{Name: "get_d"}}},
	})

	servers := decodeLikeRead(t, state, api)
	ids := make([]string, len(servers))
	for i, s := range servers {
		ids[i] = s.ServerID.ValueString()
	}
	assertStrings(t, "servers", ids, []string{"a", "c", "d"})
	assertAliases(t, aliasesOf(servers),
		toolAlias{"a", "get_a", "a alias"},
		toolAlias{"c", "get_c", "c alias"},
		toolAlias{"d", "get_d", ""},
	)
}

// A tool added outside Terraform gets no alias; existing tools keep theirs.
func TestAlignPriorServers_ToolAddedOutOfBand(t *testing.T) {
	t.Parallel()

	bravo := serverModel("bravo", "get_x")
	(*bravo.UpdatedTools)[0].Alias = types.StringValue("x alias")
	state := portalModel(t, bravo)

	api := responseJSON(t, []testServer{{ServerID: "bravo", UpdatedTools: []testTool{{Name: "get_new"}, {Name: "get_x"}}}})

	assertAliases(t, aliasesOf(decodeLikeRead(t, state, api)),
		toolAlias{"bravo", "get_x", "x alias"},
		toolAlias{"bravo", "get_new", ""},
	)
}

// Prompts are aligned by name the same way as tools.
func TestAlignPriorServers_Prompts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	s := serverModel("bravo")
	prompts := []*ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel{
		{Name: types.StringValue("p1"), Alias: types.StringValue("p1 alias"), Description: types.StringNull(), Enabled: types.BoolValue(true)},
		{Name: types.StringValue("p2"), Alias: types.StringValue("p2 alias"), Description: types.StringNull(), Enabled: types.BoolValue(true)},
	}
	s.UpdatedPrompts = &prompts
	state := portalModel(t, s)

	api := []byte(`{"success":true,"result":{"id":"portal","hostname":"portal.example.com","name":"Portal",` +
		`"servers":[{"server_id":"bravo","updated_prompts":[{"name":"p2","enabled":true}]}]}}`)

	reordered, err := reorderServersJSON(api, snapshotServerOrder(state))
	if err != nil {
		t.Fatal(err)
	}
	env := ZeroTrustAccessAIControlsMcpPortalResultEnvelope{*state}
	if err := alignPriorServers(ctx, reordered, &env.Result); err != nil {
		t.Fatal(err)
	}
	if err := apijson.Unmarshal(reordered, &env); err != nil {
		t.Fatal(err)
	}
	servers, d := env.Result.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		t.Fatalf("AsStructSliceT: %v", d)
	}
	got := *servers[0].UpdatedPrompts
	if len(got) != 1 || got[0].Name.ValueString() != "p2" || got[0].Alias.ValueString() != "p2 alias" {
		t.Fatalf("prompts = %+v, want only p2 with alias %q", got, "p2 alias")
	}
}

// Null or empty prior servers, or a response without servers, are left alone.
func TestAlignPriorServers_NoOp(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	empty := &ZeroTrustAccessAIControlsMcpPortalModel{
		ID:      types.StringValue("portal"),
		Servers: customfield.NullObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel](ctx),
	}
	if err := alignPriorServers(ctx, responseJSON(t, []testServer{{ServerID: "a"}}), empty); err != nil {
		t.Fatal(err)
	}
	if !empty.Servers.IsNull() {
		t.Error("null prior servers were modified")
	}

	state := portalModel(t, serverModel("a", "get_a"))
	before := state.Servers
	noServers := []byte(`{"success":true,"result":{"id":"portal"}}`)
	if err := alignPriorServers(ctx, noServers, state); err != nil {
		t.Fatal(err)
	}
	if !state.Servers.Equal(before) {
		t.Error("prior servers changed for a response without servers")
	}

	if err := alignPriorServers(ctx, nil, nil); err != nil {
		t.Fatal(err)
	}
}
