package email_routing_rule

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

const ruleTag = "f90b80a4c0de4d5a9c1b2e3f4a5b6c7d"

// ruleAPI mimics email-fwdr-api. model.Rule.MarshalJSON adds "id" (the tag),
// "name" has no omitempty so an unnamed rule comes back as "", and an action
// with no values omits "value".
func ruleAPI(t *testing.T, stored map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/zones/zone-id/email/routing/rules",
			req.Method == http.MethodPut && req.URL.Path == "/zones/zone-id/email/routing/rules/"+ruleTag:
			body, _ := io.ReadAll(req.Body)
			var in map[string]any
			require.NoError(t, json.Unmarshal(body, &in))
			for k := range stored {
				delete(stored, k)
			}
			stored["id"], stored["tag"], stored["name"] = ruleTag, ruleTag, ""
			stored["enabled"], stored["priority"], stored["source"] = true, 0, "api"
			for _, k := range []string{"name", "matchers", "actions", "enabled", "priority", "source"} {
				if v, ok := in[k]; ok && v != nil {
					stored[k] = v
				}
			}
		case req.Method == http.MethodGet && req.URL.Path == "/zones/zone-id/email/routing/rules/"+ruleTag:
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

func ruleResource(server *httptest.Server) *EmailRoutingRuleResource {
	return &EmailRoutingRuleResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}
}

func workerAction() []*EmailRoutingRuleActionsModel {
	return []*EmailRoutingRuleActionsModel{{Type: types.StringValue("worker"), Value: &[]types.String{types.StringValue("my-worker")}}}
}

func literalMatcher() []*EmailRoutingRuleMatchersModel {
	return []*EmailRoutingRuleMatchersModel{{Type: types.StringValue("literal"), Field: types.StringValue("to"), Value: types.StringValue("vault@example.com")}}
}

func rulePlan(t *testing.T, ctx context.Context, name types.String, actions []*EmailRoutingRuleActionsModel) tfsdk.Plan {
	t.Helper()
	matchers := literalMatcher()
	model := EmailRoutingRuleModel{
		ID:             types.StringUnknown(),
		ZoneID:         types.StringValue("zone-id"),
		Actions:        &actions,
		Matchers:       &matchers,
		Name:           name,
		OwnerWorkerTag: types.StringNull(),
		Enabled:        types.BoolValue(true),
		Priority:       types.Float64Value(0),
		Source:         types.StringValue("api"),
		Tag:            types.StringUnknown(),
	}
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	diags := plan.Set(ctx, &model)
	require.False(t, diags.HasError(), "%v", diags)
	return plan
}

// A refresh with no change on the API side must return the state Create wrote.
// The API returns "name": "" for an unnamed rule, which used to land in state
// over the null from config and plan an update on every run.
func TestEmailRoutingRuleRefreshMatchesCreate(t *testing.T) {
	tests := map[string]struct {
		name    types.String
		actions []*EmailRoutingRuleActionsModel
	}{
		"unnamed worker rule":  {name: types.StringNull(), actions: workerAction()},
		"unnamed drop rule":    {name: types.StringNull(), actions: []*EmailRoutingRuleActionsModel{{Type: types.StringValue("drop")}}},
		"named rule":           {name: types.StringValue("vault"), actions: workerAction()},
		"empty name in config": {name: types.StringValue(""), actions: workerAction()},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			server := ruleAPI(t, map[string]any{})
			defer server.Close()
			r := ruleResource(server)

			plan := rulePlan(t, ctx, tt.name, tt.actions)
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

// An imported unnamed rule must match a config that omits name.
func TestEmailRoutingRuleImportUnnamedRule(t *testing.T) {
	ctx := context.Background()
	server := ruleAPI(t, map[string]any{
		"id": ruleTag, "tag": ruleTag, "name": "",
		"matchers": []any{map[string]any{"type": "literal", "field": "to", "value": "vault@example.com"}},
		"actions":  []any{map[string]any{"type": "worker", "value": []any{"my-worker"}}},
		"enabled":  true, "priority": 0, "source": "api",
	})
	defer server.Close()
	r := ruleResource(server)

	s := ResourceSchema(ctx)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "zone-id/" + ruleTag}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

	var name types.String
	resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root("name"), &name)...)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	require.True(t, name.IsNull(), "name = %s", name)
}

// The API keeps a rule's tag on update, so a real update must not show it as
// known after apply.
func TestEmailRoutingRuleTagUsesStateForUnknown(t *testing.T) {
	ctx := context.Background()
	attr, ok := ResourceSchema(ctx).Attributes["tag"].(schema.StringAttribute)
	require.True(t, ok, "tag is %T, want schema.StringAttribute", ResourceSchema(ctx).Attributes["tag"])
	req := planmodifier.StringRequest{
		StateValue:  types.StringValue(ruleTag),
		PlanValue:   types.StringUnknown(),
		ConfigValue: types.StringNull(),
	}
	resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
	for _, m := range attr.PlanModifiers {
		m.PlanModifyString(ctx, req, resp)
	}
	require.Equal(t, types.StringValue(ruleTag), resp.PlanValue)
}
