package user_group

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const inlineGroups = `[ {"scope":{"key":"account","objects":[{"key":"z"},{"key":"a"}]}}, {"id":"named"} ]`

const reorderedResponse = `{"result":{"id":"group","name":"example","policies":[
  {"access":"allow","permission_groups":[{"id":"a"},{"id":"b"}],"resource_groups":[{"id":"legacy","name":"extra"}]},
  {"access":"allow","permission_groups":[{"id":"a"},{"id":"b"}],"resource_groups":[
    {"id":"named","name":"extra","scope":{"key":"not part of this reference"}},
    {"name":"computed name","created_on":"timestamp","scope":{"key":"account","id":"computed","objects":[{"key":"a","attributes":{}},{"key":"z"}]}}]}]}}`

func TestUserGroupPoliciesRoundTrip(t *testing.T) {
	pgs := []*UserGroupPoliciesPermissionGroupsModel{{ID: types.StringValue("b")}, {ID: types.StringValue("a")}}
	inline := &UserGroupPoliciesModel{Access: types.StringValue("allow"), PermissionGroups: &pgs, ResourceGroups: types.StringValue(inlineGroups)}
	legacy := &UserGroupPoliciesModel{Access: types.StringValue("allow"), PermissionGroups: &pgs, ResourceGroups: types.StringValue(`[{"id":"legacy"}]`)}
	policies := []*UserGroupPoliciesModel{inline, legacy}
	plan := UserGroupModel{Name: types.StringValue("example"), Policies: &policies}
	created, err := plan.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"name":"example","policies":[{"access":"allow","permission_groups":[{"id":"b"},{"id":"a"}],"resource_groups":[{"scope":{"key":"account","objects":[{"key":"z"},{"key":"a"}]}},{"id":"named"}]},{"access":"allow","permission_groups":[{"id":"b"},{"id":"a"}],"resource_groups":[{"id":"legacy"}]}]}`
	if string(created) != want {
		t.Fatalf("unexpected create payload: %s", created)
	}
	updated, err := plan.MarshalJSONForUpdate(plan)
	if err != nil || string(updated) != want {
		t.Fatalf("unexpected update payload: %s (%v)", updated, err)
	}
	env := UserGroupResultEnvelope{Result: plan}
	if err := unmarshalWithPolicies([]byte(reorderedResponse), &env); err != nil {
		t.Fatal(err)
	}
	if env.Result.ID.ValueString() != "group" || len(*env.Result.Policies) != 2 || (*env.Result.Policies)[0] != inline || (*env.Result.Policies)[1] != legacy {
		t.Fatalf("refresh did not preserve exact prior policy representations: %+v", env.Result)
	}
	if inline.ResourceGroups.ValueString() != inlineGroups || (*inline.PermissionGroups)[0].ID.ValueString() != "b" {
		t.Fatal("refresh mutated the prior policy")
	}
}

func TestUserGroupPoliciesImportAndDrift(t *testing.T) {
	var env UserGroupResultEnvelope
	if err := unmarshalWithPolicies([]byte(reorderedResponse), &env); err != nil {
		t.Fatal(err)
	}
	groups := make(map[string]bool)
	for _, p := range *env.Result.Policies {
		groups[p.ResourceGroups.ValueString()] = true
	}
	if !groups[`[{"id":"named"},{"scope":{"key":"account","objects":[{"key":"a"},{"key":"z"}]}}]`] || !groups[`[{"id":"legacy"}]`] {
		t.Fatalf("import did not produce writable canonical JSON: %+v", groups)
	}
	drifted := []byte(`{"result":{"policies":[{"access":"allow","permission_groups":[{"id":"a"},{"id":"b"}],"resource_groups":[{"scope":{"key":"account","objects":[{"key":"different"}]}},{"id":"named"}]}]}}`)
	if err := unmarshalWithPolicies(drifted, &env); err != nil {
		t.Fatal(err)
	}
	if len(*env.Result.Policies) != 1 || (*env.Result.Policies)[0].ResourceGroups.ValueString() != `[{"id":"named"},{"scope":{"key":"account","objects":[{"key":"different"}]}}]` {
		t.Fatal("refresh hid a changed scope or retained a removed policy")
	}
}

func TestUserGroupResourceGroupsJSONValidation(t *testing.T) {
	for _, invalid := range []string{`{}`, `null`, `[]`, `[null]`, `[{}]`, `[{"id":"named","scope":{}}]`, `[{"scope":{"key":"account","objects":[]}}]`, `[{"scope":{"key":"account","objects":[{}]}}]`, `[{"id":"named","created_on":"computed"}]`, `[{"id":"named"}] false`} {
		if _, err := parseResourceGroups(invalid); err == nil {
			t.Errorf("accepted invalid JSON: %s", invalid)
		}
	}
}

func TestUserGroupResourceGroupsRejectsName(t *testing.T) {
	for _, input := range []string{
		`[{"id":"named","name":"not writable"}]`,
		`[{"name":"not writable","scope":{"key":"account","objects":[{"key":"*"}]}}]`,
	} {
		if _, err := parseResourceGroups(input); err == nil {
			t.Errorf("accepted a resource group name in %s", input)
		}
	}
}

func TestUserGroupUpgradesLegacyState(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	if schema.Version != 501 {
		t.Fatalf("expected version 501, got %d", schema.Version)
	}
	raw := &tfprotov6.RawState{JSON: []byte(`{"id":"group","account_id":"account","name":"existing","policies":[{"access":"allow","permission_groups":[{"id":"pg"}],"resource_groups":[{"id":"existing-rg"},{"id":"another-rg"}]}]}`)}
	upgraders := (&UserGroupResource{}).UpgradeState(ctx)
	for _, version := range []int64{0, 500} {
		upgrader, ok := upgraders[version]
		if !ok {
			t.Fatalf("missing upgrader for schema version %d", version)
		}
		resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: schema}}
		upgrader.StateUpgrader(ctx, resource.UpgradeStateRequest{RawState: raw}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("schema version %d: %v", version, resp.Diagnostics)
		}
		var model UserGroupModel
		if diags := resp.State.Get(ctx, &model); diags.HasError() {
			t.Fatalf("schema version %d: %v", version, diags)
		}
		p := (*model.Policies)[0]
		if model.ID.ValueString() != "group" || p.ResourceGroups.ValueString() != `[{"id":"existing-rg"},{"id":"another-rg"}]` {
			t.Fatalf("schema version %d: existing resource identity or reference order was not preserved", version)
		}
	}
}

func TestUserGroupInlineLifecycle(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodPost || req.Method == http.MethodPut {
			var body struct {
				Policies []userGroupPolicy `json:"policies"`
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil || len(body.Policies) != 1 || len(body.Policies[0].ResourceGroups) != 1 || body.Policies[0].ResourceGroups[0].Scope == nil {
				t.Errorf("expected an inline resource group array in %s body: %+v (%v)", req.Method, body, err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true,"result":{"id":"group","name":"example","policies":[{"access":"allow","permission_groups":[{"id":"pg"}],"resource_groups":[{"created_on":"2026-01-01T00:00:00Z","scope":{"key":"account","objects":[{"key":"*"}]}}]}]}}`)
	}))
	defer server.Close()
	r := UserGroupResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test"))}
	const input = `[ { "scope": { "key": "account", "objects": [{ "key": "*" }] } } ]`
	pgs := []*UserGroupPoliciesPermissionGroupsModel{{ID: types.StringValue("pg")}}
	policies := []*UserGroupPoliciesModel{{Access: types.StringValue("allow"), PermissionGroups: &pgs, ResourceGroups: types.StringValue(input)}}
	planModel := UserGroupModel{AccountID: types.StringValue("account"), Name: types.StringValue("example"), Policies: &policies}
	plan := tfsdk.Plan{Schema: schema}
	if diags := plan.Set(ctx, &planModel); diags.HasError() {
		t.Fatal(diags)
	}
	created := resource.CreateResponse{State: tfsdk.State{Schema: schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &created)
	if created.Diagnostics.HasError() {
		t.Fatal(created.Diagnostics)
	}
	planModel.ID = types.StringValue("group")
	if diags := plan.Set(ctx, &planModel); diags.HasError() {
		t.Fatal(diags)
	}
	updated := resource.UpdateResponse{State: tfsdk.State{Schema: schema}}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: created.State}, &updated)
	if updated.Diagnostics.HasError() {
		t.Fatal(updated.Diagnostics)
	}
	read := resource.ReadResponse{State: tfsdk.State{Schema: schema}}
	r.Read(ctx, resource.ReadRequest{State: updated.State}, &read)
	if read.Diagnostics.HasError() {
		t.Fatal(read.Diagnostics)
	}
	for _, state := range []tfsdk.State{created.State, updated.State, read.State} {
		var got UserGroupModel
		if diags := state.Get(ctx, &got); diags.HasError() {
			t.Fatal(diags)
		}
		if got.ID.ValueString() != "group" || got.Policies == nil || len(*got.Policies) != 1 || (*got.Policies)[0].ResourceGroups.ValueString() != input {
			t.Fatalf("unexpected state: %+v", got)
		}
	}
}
