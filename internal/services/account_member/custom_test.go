package account_member

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testAccountID         = "023e105f4ecef8ad9ca31a8372d0c353"
	testMemberID          = "4536bcfad5faccb111b47003c79917fa"
	testDomainReadOnlyID  = "98d2b0c4bd3b4a2c842fcd2a81273ee9"
	testMinimalAccessID   = "6795348d3cef44a0be48be200828858b"
	testMinimalAccessRole = "5c35d2bf3a545e6b7560b826c0d23c39"
)

// memberWithRepeatedRoleResponse mirrors GET /accounts/{account_id}/members/{member_id}
// for a member granted "Domain Administrator Read Only" on two zones through
// two policies (GitHub #7428). The API maps each policy's permission group to a
// role and lists the same role once per policy.
var memberWithRepeatedRoleResponse = fmt.Sprintf(`{
	"success": true,
	"errors": [],
	"messages": [],
	"result": {
		"id": %[1]q,
		"email": "user@example.com",
		"user": {
			"id": "7c5dae5552338874e5053f2534d2767a",
			"first_name": null,
			"last_name": null,
			"email": "user@example.com",
			"two_factor_authentication_enabled": true
		},
		"status": "accepted",
		"api_access_enabled": null,
		"policies": [
			{
				"id": "0141eea17dcc47c281937d5dfa910f8b",
				"access": "allow",
				"permission_groups": [{"id": %[2]q, "name": "Domain Administrator Read Only", "meta": {"category": "general", "scopes": "com.cloudflare.api.account.zone"}}],
				"resource_groups": [{"id": "9b014903c83b4d41b91186fd402926f0", "meta": {"adhoc": "true"}, "scope": {"key": "com.cloudflare.api.account.zone.2e5d41fdebea994b6bde6a2089c29cb0", "objects": [{"key": "*"}]}}]
			},
			{
				"id": "1d42bdcd72314a71bf5b9baee9dbac7f",
				"access": "allow",
				"permission_groups": [{"id": %[3]q, "name": "Minimal Account Access", "meta": {"category": "general", "scopes": "com.cloudflare.api.account"}}],
				"resource_groups": [{"id": "5ea6749d1f8e45eda149796af76021c0", "name": "com.cloudflare.api.account.%[5]s", "meta": {"editable": "false"}, "scope": {"key": "com.cloudflare.api.account.%[5]s", "objects": [{"key": "*"}]}}]
			},
			{
				"id": "672f2458c6984b02a57a48416cca3817",
				"access": "allow",
				"permission_groups": [{"id": %[2]q, "name": "Domain Administrator Read Only", "meta": {"category": "general", "scopes": "com.cloudflare.api.account.zone"}}],
				"resource_groups": [{"id": "1c85f7150d31468eb37a8bc20c176fdd", "meta": {"adhoc": "true"}, "scope": {"key": "com.cloudflare.api.account.zone.02ea4980ff7f8a3aedf1a2b2531e63e8", "objects": [{"key": "*"}]}}]
			}
		],
		"roles": [
			{"id": %[2]q, "name": "Domain Administrator Read Only", "description": "Grants read-only access to zones in an account.", "permissions": {"zone": {"edit": false, "read": true}}},
			{"id": %[4]q, "name": "Minimal Account Access", "description": "Can view account, and nothing else", "permissions": {"organization": {"edit": false, "read": true}}},
			{"id": %[2]q, "name": "Domain Administrator Read Only", "description": "Grants read-only access to zones in an account.", "permissions": {"zone": {"edit": false, "read": true}}}
		]
	}
}`, testMemberID, testDomainReadOnlyID, testMinimalAccessID, testMinimalAccessRole, testAccountID)

// The API returns one roles entry per policy that grants a role, so the same
// role id can appear more than once when it is scoped to several resources.
// From GitHub PR #7431 by @jay23606.
func TestUnmarshalComputedCustomDuplicateRoles(t *testing.T) {
	data := []byte(`{"result":{"id":"member-1","roles":[{"id":"role-1"},{"id":"role-1"}]}}`)

	result, err := unmarshalComputedCustom(data, &AccountMemberModel{})
	if err != nil {
		t.Fatalf("unexpected error parsing duplicate roles: %s", err)
	}

	if got := len(result.Roles.Elements()); got != 1 {
		t.Errorf("expected 1 unique role, got %d", got)
	}
}

// Import and the Read that follows both failed with "Duplicate Set Element" on
// roles when a role was granted through more than one policy (GitHub #7428).
func TestImportAndReadMemberWithRoleFromSeveralPolicies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/accounts/"+testAccountID+"/members/"+testMemberID {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, memberWithRepeatedRoleResponse)
	}))
	defer server.Close()

	r := &AccountMemberResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
	ctx := context.Background()

	importResp := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: testAccountID + "/" + testMemberID}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import failed: %v", importResp.Diagnostics)
	}
	assertMemberRoles(t, ctx, importResp.State)

	readResp := resource.ReadResponse{State: importResp.State}
	r.Read(ctx, resource.ReadRequest{State: importResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", readResp.Diagnostics)
	}
	assertMemberRoles(t, ctx, readResp.State)
}

func assertMemberRoles(t *testing.T, ctx context.Context, state tfsdk.State) {
	t.Helper()

	var got AccountMemberModel
	if diags := state.Get(ctx, &got); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}

	roles := make([]string, 0, len(got.Roles.Elements()))
	for _, role := range got.Roles.Elements() {
		s, ok := role.(types.String)
		if !ok {
			t.Fatalf("role is %T, want types.String", role)
		}
		roles = append(roles, s.ValueString())
	}
	sort.Strings(roles)
	want := []string{testMinimalAccessRole, testDomainReadOnlyID}
	sort.Strings(want)
	if fmt.Sprint(roles) != fmt.Sprint(want) {
		t.Errorf("roles = %v, want %v", roles, want)
	}

	if n := len(got.Policies.Elements()); n != 3 {
		t.Errorf("got %d policies, want 3", n)
	}
}
