// This file is intentionally NOT code-generated.

package snippet_rules

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The PUT endpoint answers like GET: the result is the list of rules as stored,
// each with the id and last_updated the API assigned.
const appliedRules = `{"success":true,"errors":[],"messages":[],"result":[` +
	`{"id":"rule-1","snippet_name":"redirect_old","expression":"http.request.uri.path eq \"/old\"","description":"Old path","enabled":true,"last_updated":"2026-01-02T00:00:00Z"},` +
	`{"id":"rule-2","snippet_name":"add_header","expression":"http.host eq \"example.com\"","description":"","enabled":false,"last_updated":"2026-01-03T00:00:00Z"}` +
	`]}`

func applyServer(t *testing.T) *SnippetRulesResource {
	t.Helper()
	return applyServerAnswering(t, appliedRules)
}

func applyServerAnswering(t *testing.T, answer string) *SnippetRulesResource {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodPut && req.URL.Path == "/zones/test-zone/snippets/snippet_rules" {
			body, _ := io.ReadAll(req.Body)
			if !strings.Contains(string(body), `"rules":[`) {
				t.Errorf("PUT body = %s, want the rules", body)
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, answer)
			return
		}
		t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)
	return &SnippetRulesResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
}

// plannedRules is the plan for the two rules in appliedRules: the configured
// values are known, id and last_updated are not.
func plannedRules(t *testing.T) tfsdk.Plan {
	t.Helper()
	ctx := context.Background()
	rules := []*SnippetRulesRulesModel{
		{
			ID:          types.StringUnknown(),
			SnippetName: types.StringValue("redirect_old"),
			Expression:  types.StringValue(`http.request.uri.path eq "/old"`),
			Description: types.StringValue("Old path"),
			Enabled:     types.BoolValue(true),
			LastUpdated: timetypes.NewRFC3339Unknown(),
		},
		{
			ID:          types.StringUnknown(),
			SnippetName: types.StringValue("add_header"),
			Expression:  types.StringValue(`http.host eq "example.com"`),
			Description: types.StringValue(""),
			Enabled:     types.BoolValue(false),
			LastUpdated: timetypes.NewRFC3339Unknown(),
		},
	}
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	if diags := plan.Set(ctx, &SnippetRulesModel{ID: types.StringUnknown(), ZoneID: types.StringValue("test-zone"), Rules: &rules}); diags.HasError() {
		t.Fatalf("seed plan: %v", diags)
	}
	return plan
}

func assertAppliedRuleIDs(t *testing.T, state tfsdk.State) {
	t.Helper()
	var got SnippetRulesModel
	if diags := state.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if !got.ZoneID.Equal(types.StringValue("test-zone")) || !got.ID.Equal(types.StringValue("test-zone")) {
		t.Errorf("zone_id = %v, id = %v, want test-zone", got.ZoneID, got.ID)
	}
	if got.Rules == nil || len(*got.Rules) != 2 {
		t.Fatalf("rules = %v, want the two applied rules", got.Rules)
	}
	want := []struct{ id, lastUpdated, expression string }{
		{"rule-1", "2026-01-02T00:00:00Z", `http.request.uri.path eq "/old"`},
		{"rule-2", "2026-01-03T00:00:00Z", `http.host eq "example.com"`},
	}
	for i, w := range want {
		rule := (*got.Rules)[i]
		if !rule.ID.Equal(types.StringValue(w.id)) {
			t.Errorf("rule %d id = %v, want %q from the PUT response", i, rule.ID, w.id)
		}
		if !rule.LastUpdated.Equal(timetypes.NewRFC3339ValueMust(w.lastUpdated)) {
			t.Errorf("rule %d last_updated = %v, want %q from the PUT response", i, rule.LastUpdated, w.lastUpdated)
		}
		if !rule.Expression.Equal(types.StringValue(w.expression)) {
			t.Errorf("rule %d expression = %v, want the planned %q", i, rule.Expression, w.expression)
		}
	}
}

// Create must store each rule's id and last_updated from the PUT response, not
// null until the next refresh.
func TestCreateStoresRuleIDsFromTheResponse(t *testing.T) {
	t.Parallel()

	r := applyServer(t)
	ctx := context.Background()
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.Create(ctx, resource.CreateRequest{Plan: plannedRules(t)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create failed: %v", createResp.Diagnostics)
	}
	assertAppliedRuleIDs(t, createResp.State)
}

// Update plans each rule's id and last_updated as unknown too, so it must store
// them from the PUT response.
func TestUpdateStoresRuleIDsFromTheResponse(t *testing.T) {
	t.Parallel()

	r := applyServer(t)
	ctx := context.Background()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	before := []*SnippetRulesRulesModel{{
		ID:          types.StringValue("rule-0"),
		SnippetName: types.StringValue("redirect_old"),
		Expression:  types.StringValue(`http.request.uri.path eq "/before"`),
		Description: types.StringValue("Old path"),
		Enabled:     types.BoolValue(true),
		LastUpdated: timetypes.NewRFC3339ValueMust("2026-01-01T00:00:00Z"),
	}}
	if diags := state.Set(ctx, &SnippetRulesModel{ID: types.StringValue("test-zone"), ZoneID: types.StringValue("test-zone"), Rules: &before}); diags.HasError() {
		t.Fatalf("seed state: %v", diags)
	}

	updateResp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: plannedRules(t), State: state}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("update failed: %v", updateResp.Diagnostics)
	}
	assertAppliedRuleIDs(t, updateResp.State)
}

// With no rules, the API answers `"result": null`. The state must keep the
// planned `rules = []`, or Terraform reports an inconsistent result after apply.
func TestApplyEmptyRulesKeepsAnEmptyList(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	empty := []*SnippetRulesRulesModel{}
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	if diags := plan.Set(ctx, &SnippetRulesModel{ID: types.StringUnknown(), ZoneID: types.StringValue("test-zone"), Rules: &empty}); diags.HasError() {
		t.Fatalf("seed plan: %v", diags)
	}
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	if diags := state.Set(ctx, &SnippetRulesModel{ID: types.StringValue("test-zone"), ZoneID: types.StringValue("test-zone"), Rules: &empty}); diags.HasError() {
		t.Fatalf("seed state: %v", diags)
	}
	assertEmptyRules := func(t *testing.T, state tfsdk.State) {
		t.Helper()
		var got SnippetRulesModel
		if diags := state.Get(ctx, &got); diags.HasError() {
			t.Fatalf("decode state: %v", diags)
		}
		if got.Rules == nil || len(*got.Rules) != 0 {
			t.Fatalf("rules = %v, want the planned empty list", got.Rules)
		}
	}
	const noRules = `{"success":true,"errors":[],"messages":[],"result":null}`

	t.Run("create", func(t *testing.T) {
		r := applyServerAnswering(t, noRules)
		resp := resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("create failed: %v", resp.Diagnostics)
		}
		assertEmptyRules(t, resp.State)
	})
	t.Run("update", func(t *testing.T) {
		r := applyServerAnswering(t, noRules)
		resp := resource.UpdateResponse{State: state}
		r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("update failed: %v", resp.Diagnostics)
		}
		assertEmptyRules(t, resp.State)
	})
}
