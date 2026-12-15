package email_routing_catch_all

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

const catchAllTag = "050065e3c0de4d5a9c1b2e3f4a5b6c7d"

// catchAllAPI mimics email-fwdr-api. The catch-all keeps its tag on PUT,
// model.Rule.MarshalJSON adds "id" (the tag), "name" has no omitempty so an
// unnamed rule comes back as "", the matchers are forced to "all", and the
// priority is the catch-all priority.
func catchAllAPI(t *testing.T) *httptest.Server {
	t.Helper()
	stored := map[string]any{
		"id": catchAllTag, "tag": catchAllTag, "name": "",
		"matchers": []any{map[string]any{"type": "all"}},
		"actions":  []any{map[string]any{"type": "drop"}},
		"enabled":  false, "priority": 2147483647, "source": "api",
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/zones/zone-id/email/routing/rules/catch_all" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		switch req.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(req.Body)
			var in map[string]any
			require.NoError(t, json.Unmarshal(body, &in))
			stored["name"], stored["enabled"], stored["source"] = "", true, "api"
			for _, k := range []string{"name", "actions", "enabled", "source"} {
				if v, ok := in[k]; ok && v != nil {
					stored[k] = v
				}
			}
		case http.MethodGet:
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true, "errors": []any{}, "messages": []any{}, "result": stored,
		})
	}))
}

func catchAllResource(server *httptest.Server) *EmailRoutingCatchAllResource {
	return &EmailRoutingCatchAllResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}
}

func catchAllPlan(t *testing.T, ctx context.Context, name types.String, actions []*EmailRoutingCatchAllActionsModel, enabled bool) tfsdk.Plan {
	t.Helper()
	matchers := []*EmailRoutingCatchAllMatchersModel{{Type: types.StringValue("all")}}
	model := EmailRoutingCatchAllModel{
		ID:             types.StringUnknown(),
		ZoneID:         types.StringValue("zone-id"),
		Actions:        &actions,
		Matchers:       &matchers,
		Name:           name,
		OwnerWorkerTag: types.StringNull(),
		Enabled:        types.BoolValue(enabled),
		Source:         types.StringValue("api"),
		Tag:            types.StringUnknown(),
	}
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	diags := plan.Set(ctx, &model)
	require.False(t, diags.HasError(), "%v", diags)
	return plan
}

// A refresh with no change on the API side must return the state Create wrote.
// The API returns "name": "" for an unnamed catch-all, which used to land in
// state over the null from config and plan an update on every run.
func TestEmailRoutingCatchAllRefreshMatchesCreate(t *testing.T) {
	forward := []*EmailRoutingCatchAllActionsModel{{Type: types.StringValue("forward"), Value: &[]types.String{types.StringValue("you@example.com")}}}
	drop := []*EmailRoutingCatchAllActionsModel{{Type: types.StringValue("drop")}}
	tests := map[string]struct {
		name    types.String
		actions []*EmailRoutingCatchAllActionsModel
		enabled bool
	}{
		"unnamed forward":      {name: types.StringNull(), actions: forward, enabled: true},
		"unnamed drop":         {name: types.StringNull(), actions: drop, enabled: false},
		"named":                {name: types.StringValue("catch all"), actions: forward, enabled: true},
		"empty name in config": {name: types.StringValue(""), actions: forward, enabled: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			server := catchAllAPI(t)
			defer server.Close()
			r := catchAllResource(server)

			plan := catchAllPlan(t, ctx, tt.name, tt.actions, tt.enabled)
			created := &resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, created)
			require.False(t, created.Diagnostics.HasError(), "%v", created.Diagnostics)

			read := &resource.ReadResponse{State: created.State}
			r.Read(ctx, resource.ReadRequest{State: created.State}, read)
			require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)

			diffs, err := created.State.Raw.Diff(read.State.Raw)
			require.NoError(t, err)
			require.Empty(t, diffs, "refresh changed state")
		})
	}
}

// An imported unnamed catch-all must match a config that omits name.
func TestEmailRoutingCatchAllImportUnnamed(t *testing.T) {
	ctx := context.Background()
	server := catchAllAPI(t)
	defer server.Close()
	r := catchAllResource(server)

	s := ResourceSchema(ctx)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "zone-id"}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

	var name types.String
	resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root("name"), &name)...)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	require.True(t, name.IsNull(), "name = %s", name)
}

// The API keeps the catch-all's tag on update, so a real update must not show
// it as known after apply.
func TestEmailRoutingCatchAllTagUsesStateForUnknown(t *testing.T) {
	ctx := context.Background()
	attr, ok := ResourceSchema(ctx).Attributes["tag"].(schema.StringAttribute)
	require.True(t, ok, "tag is %T, want schema.StringAttribute", ResourceSchema(ctx).Attributes["tag"])
	req := planmodifier.StringRequest{
		StateValue:  types.StringValue(catchAllTag),
		PlanValue:   types.StringUnknown(),
		ConfigValue: types.StringNull(),
	}
	resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
	for _, m := range attr.PlanModifiers {
		m.PlanModifyString(ctx, req, resp)
	}
	require.Equal(t, types.StringValue(catchAllTag), resp.PlanValue)
}
