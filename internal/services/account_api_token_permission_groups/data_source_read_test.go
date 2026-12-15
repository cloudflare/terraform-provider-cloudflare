package account_api_token_permission_groups

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The API returns the permission groups as the result array itself, not as
// result.permission_groups.
func TestDataSourceReadDecodesResultArray(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/accounts/test-account/tokens/permission_groups" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if got := req.URL.Query().Get("name"); got != "Account Settings Write" {
			t.Errorf("name query = %q, want %q", got, "Account Settings Write")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"result":[{"id":"1af1fa2adc104452b74a9a3364202f20","name":"Account Settings Write","description":"Grants write access to Account resources, account membership, and account level features","scopes":["com.cloudflare.api.account"],"category":"account_and_billing"}],"success":true,"errors":[],"messages":[]}`))
	}))
	defer server.Close()

	d := &AccountAPITokenPermissionGroupsDataSource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
	ctx := context.Background()
	schema := DataSourceSchema(ctx)

	config := tfsdk.State{Schema: schema}
	if diags := config.Set(ctx, &AccountAPITokenPermissionGroupsDataSourceModel{
		AccountID:        types.StringValue("test-account"),
		Name:             types.StringValue("Account Settings Write"),
		Scope:            types.StringNull(),
		PermissionGroups: customfield.NullObjectList[AccountAPITokenPermissionGroupsPermissionGroupsDataSourceModel](ctx),
	}); diags.HasError() {
		t.Fatalf("set config: %v", diags)
	}

	resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: config.Raw}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", resp.Diagnostics)
	}

	var got AccountAPITokenPermissionGroupsDataSourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if got.PermissionGroups.IsNull() {
		t.Fatal("permission_groups is null")
	}
	groups, diags := got.PermissionGroups.AsStructSliceT(ctx)
	if diags.HasError() {
		t.Fatalf("decode permission_groups: %v", diags)
	}
	if len(groups) != 1 {
		t.Fatalf("got %d permission groups, want 1", len(groups))
	}
	g := groups[0]
	if g.ID.ValueString() != "1af1fa2adc104452b74a9a3364202f20" {
		t.Errorf("id = %v", g.ID)
	}
	if g.Name.ValueString() != "Account Settings Write" {
		t.Errorf("name = %v", g.Name)
	}
	if g.Category.ValueString() != "account_and_billing" {
		t.Errorf("category = %v", g.Category)
	}
	scopes, diags := g.Scopes.Value(ctx)
	if diags.HasError() || len(scopes) != 1 || scopes[0].ValueString() != "com.cloudflare.api.account" {
		t.Errorf("scopes = %v (%v)", g.Scopes, diags)
	}
	if got.AccountID.ValueString() != "test-account" || got.Name.ValueString() != "Account Settings Write" {
		t.Errorf("inputs not kept: account_id = %v, name = %v", got.AccountID, got.Name)
	}
}
