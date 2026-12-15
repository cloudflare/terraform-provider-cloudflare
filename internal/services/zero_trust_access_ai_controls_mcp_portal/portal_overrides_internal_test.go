package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestPortalResponseMetadataByIdentity is the reporter's fixture from GitHub
// #7408 (@poggersdave), with a "changed" phase added. GET returns portal-level
// overrides as portal_alias / portal_description and inherited server values as
// server_alias / server_description. Each entry's enabled is pinned on the
// portal (portal_enabled), so it stays a portal override when its alias and
// description are removed. Import must hydrate alias and description
// from the portal_* keys, refresh must follow reordered responses by server_id
// and name, pick up changed, removed and empty values, and never copy server_*.
func TestPortalResponseMetadataByIdentity(t *testing.T) {
	ctx := context.Background()
	phase := "import"
	reads := 0
	var mu sync.Mutex
	response := func() map[string]any {
		var servers []any
		ids := []string{"a", "b"}
		if phase != "import" {
			ids = []string{"b", "a"}
		}
		for _, id := range ids {
			tools, prompts := []any{}, []any{}
			names := []string{"one", "two"}
			if phase != "import" {
				names = []string{"two", "one"}
			}
			for _, name := range names {
				item := func(kind string) map[string]any {
					v := map[string]any{"name": name, "enabled": name == "one", "server_enabled": true, "portal_enabled": name == "one", "server_alias": "inherited", "server_description": "inherited description"}
					switch phase {
					case "empty":
						v["portal_alias"] = ""
						v["portal_description"] = ""
					case "removed":
						if name == "two" {
							v["portal_alias"] = nil
							v["portal_description"] = nil
						}
					case "changed":
						v["portal_alias"] = id + "-" + kind + "-" + name + "-v2"
						v["portal_description"] = "description-" + id + "-" + kind + "-" + name + "-v2"
					default:
						v["portal_alias"] = id + "-" + kind + "-" + name
						v["portal_description"] = "description-" + id + "-" + kind + "-" + name
					}
					return v
				}
				tools = append(tools, item("tool"))
				prompts = append(prompts, item("prompt"))
			}
			servers = append(servers, map[string]any{"server_id": id, "default_disabled": true, "on_behalf": false, "updated_tools": tools, "updated_prompts": prompts})
		}
		return map[string]any{"success": true, "result": map[string]any{"id": "synthetic", "hostname": "synthetic.example.invalid", "name": "Synthetic", "description": "Synthetic fixture", "servers": servers}}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if req.Method != "GET" || req.URL.Path != "/client/v4/accounts/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/access/ai-controls/mcp/portals/synthetic" {
			t.Error("non-fixture request")
			w.WriteHeader(405)
			return
		}
		reads++
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response())
	}))
	defer server.Close()
	r := &ZeroTrustAccessAIControlsMcpPortalResource{client: cloudflare.NewClient(option.WithAPIToken("synthetic-token"), option.WithBaseURL(server.URL+"/client/v4/"), option.WithHTTPClient(server.Client()), option.WithMaxRetries(0))}
	imported := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/synthetic"}, &imported)
	if imported.Diagnostics.HasError() {
		t.Fatal(imported.Diagnostics)
	}
	state := imported.State
	phases := []string{"import", "reordered", "changed", "removed", "empty"}
	for _, current := range phases {
		mu.Lock()
		phase = current
		mu.Unlock()
		if current != "import" {
			read := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &read)
			if read.Diagnostics.HasError() {
				t.Fatal(read.Diagnostics)
			}
			state = read.State
		}
		var model ZeroTrustAccessAIControlsMcpPortalModel
		if d := state.Get(ctx, &model); d.HasError() {
			t.Fatal(d)
		}
		ss, d := model.Servers.AsStructSliceT(ctx)
		if d.HasError() {
			t.Fatal(d)
		}
		if len(ss) != 2 {
			t.Fatal("server catalogue changed")
		}
		for _, s := range ss {
			id := s.ServerID.ValueString()
			if !s.DefaultDisabled.ValueBool() || s.OnBehalf.ValueBool() {
				t.Fatal("mapping flags changed")
			}
			if s.UpdatedTools == nil || s.UpdatedPrompts == nil || len(*s.UpdatedTools) != 2 || len(*s.UpdatedPrompts) != 2 {
				t.Fatal("capability catalogue changed")
			}
			check := func(kind, name string, alias, desc types.String, enabled types.Bool) {
				t.Helper()
				if enabled.ValueBool() != (name == "one") {
					t.Fatal("enabled flag changed identity")
				}
				switch current {
				case "empty":
					if alias.IsNull() || desc.IsNull() || alias.ValueString() != "" || desc.ValueString() != "" {
						t.Fatal("explicit empty metadata collapsed")
					}
				case "removed":
					if !alias.IsNull() || !desc.IsNull() {
						t.Fatalf("%s/%s/%s retained removed or inherited metadata", id, kind, name)
					}
				default:
					suffix := ""
					if current == "changed" {
						suffix = "-v2"
					}
					if alias.ValueString() != id+"-"+kind+"-"+name+suffix || desc.ValueString() != "description-"+id+"-"+kind+"-"+name+suffix {
						t.Fatalf("%s: %s/%s/%s metadata has wrong identity: %q / %q", current, id, kind, name, alias.ValueString(), desc.ValueString())
					}
				}
			}
			for _, v := range *s.UpdatedTools {
				check("tool", v.Name.ValueString(), v.Alias, v.Description, v.Enabled)
			}
			for _, v := range *s.UpdatedPrompts {
				check("prompt", v.Name.ValueString(), v.Alias, v.Description, v.Enabled)
			}
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if reads != len(phases) {
		t.Fatalf("reads=%d", reads)
	}
}
