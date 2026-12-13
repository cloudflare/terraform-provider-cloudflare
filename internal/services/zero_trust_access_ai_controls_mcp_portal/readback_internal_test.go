package zero_trust_access_ai_controls_mcp_portal

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

func TestPortalImportAndRefreshReadPortalOverrides(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	const account = "00000000000000000000000000000000"
	const alpha = `{"server_id":"alpha","updated_tools":[
  {"name":"route","portal_description":"Portal route","portal_enabled":false,"enabled":true},
  {"name":"station","server_description":"Inherited station","server_enabled":true,"enabled":true}
 ],"updated_prompts":[{"name":"directions","portal_alias":"travel"}]}`
	const beta = `{"server_id":"beta","updated_tools":[{"name":"route","portal_description":"Other route"}]}`
	const alphaWithoutOverrides = `{"server_id":"alpha","updated_tools":[
  {"name":"route","portal_description":null,"server_description":"Inherited route"}
 ]}`

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/client/v4/accounts/"+account+"/access/ai-controls/mcp/portals/example" {
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		members := alpha + "," + beta
		if requests.Add(1) > 1 {
			members = beta + "," + alphaWithoutOverrides
		}
		fmt.Fprintf(w, `{"success":true,"result":{"id":"example","name":"Example","hostname":"example.invalid","servers":[%s]}}`, members)
	}))
	defer server.Close()

	r := &ZeroTrustAccessAIControlsMcpPortalResource{client: cloudflare.NewClient(
		option.WithAPIToken("synthetic"), option.WithBaseURL(server.URL+"/client/v4/"),
		option.WithHTTPClient(server.Client()), option.WithMaxRetries(0),
	)}
	imported := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: account + "/example"}, &imported)
	if imported.Diagnostics.HasError() {
		t.Fatal(imported.Diagnostics)
	}

	byID := func(state tfsdk.State) map[string]ZeroTrustAccessAIControlsMcpPortalServersModel {
		t.Helper()
		var model ZeroTrustAccessAIControlsMcpPortalModel
		if diags := state.Get(ctx, &model); diags.HasError() {
			t.Fatal(diags)
		}
		members, diags := model.Servers.AsStructSliceT(ctx)
		if diags.HasError() {
			t.Fatal(diags)
		}
		if len(members) != 2 {
			t.Fatalf("got %d members, want 2", len(members))
		}
		result := make(map[string]ZeroTrustAccessAIControlsMcpPortalServersModel)
		for _, member := range members {
			result[member.ServerID.ValueString()] = member
		}
		return result
	}

	members := byID(imported.State)
	tools := members["alpha"].UpdatedTools
	if tools == nil || len(*tools) != 1 {
		t.Fatalf("expected one portal tool override, got %v", tools)
	}
	tool := (*tools)[0]
	if tool.Name.ValueString() != "route" || tool.Description.ValueString() != "Portal route" ||
		tool.Enabled.IsNull() || tool.Enabled.ValueBool() {
		t.Fatalf("unexpected portal tool override: %+v", tool)
	}
	prompts := members["alpha"].UpdatedPrompts
	if prompts == nil || len(*prompts) != 1 || (*prompts)[0].Alias.ValueString() != "travel" {
		t.Fatalf("expected the portal prompt alias, got %v", prompts)
	}

	refreshed := resource.ReadResponse{State: imported.State}
	r.Read(ctx, resource.ReadRequest{State: imported.State}, &refreshed)
	if refreshed.Diagnostics.HasError() {
		t.Fatal(refreshed.Diagnostics)
	}
	members = byID(refreshed.State)
	if members["alpha"].UpdatedTools != nil || members["alpha"].UpdatedPrompts != nil {
		t.Fatal("removed portal overrides remained in state after refresh")
	}
	tools = members["beta"].UpdatedTools
	if tools == nil || len(*tools) != 1 || (*tools)[0].Description.ValueString() != "Other route" {
		t.Fatal("refresh attached the remaining override to the wrong server")
	}
}
