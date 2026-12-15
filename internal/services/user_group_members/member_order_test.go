package user_group_members

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// apiMember is a member as the API returns it.
type apiMember struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

var (
	roxanne       = apiMember{ID: "member-roxanne", Email: "roxanne@example.com", Status: "accepted"}
	roxanneLandry = apiMember{ID: "member-roxanne-landry", Email: "roxanne.landry@example.com", Status: "accepted"}
	yuki          = apiMember{ID: "member-yuki", Email: "yuki@example.com", Status: "accepted"}
	zed           = apiMember{ID: "member-zed", Email: "zed@example.com", Status: "pending"}
)

// fakeMembersAPI answers create, replace and list with *members, which the
// test keeps sorted by email, as the API does.
func fakeMembersAPI(t *testing.T, members *[]apiMember) *UserGroupMembersResource {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/accounts/account-id/iam/user_groups/group-id/members" ||
			(req.Method != http.MethodGet && req.Method != http.MethodPost && req.Method != http.MethodPut) {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":     true,
			"errors":      []any{},
			"messages":    []any{},
			"result":      *members,
			"result_info": map[string]any{"page": 1, "per_page": 100, "count": len(*members), "total_count": len(*members)},
		})
	}))
	t.Cleanup(server.Close)
	return &UserGroupMembersResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}
}

func userGroupMembersModel(ids ...string) *UserGroupMembersModel {
	members := make([]*UserGroupMembersMembersModel, 0, len(ids))
	for _, id := range ids {
		members = append(members, &UserGroupMembersMembersModel{ID: types.StringValue(id)})
	}
	return &UserGroupMembersModel{
		ID:          types.StringValue("group-id"),
		UserGroupID: types.StringValue("group-id"),
		AccountID:   types.StringValue("account-id"),
		FuzzyEmail:  types.StringNull(),
		Direction:   types.StringValue("asc"),
		Page:        types.Float64Value(1),
		PerPage:     types.Float64Value(100),
		Members:     &members,
	}
}

func userGroupMembersState(t *testing.T, ctx context.Context, ids ...string) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	diags := state.Set(ctx, userGroupMembersModel(ids...))
	require.False(t, diags.HasError(), "%v", diags)
	return state
}

func refreshMembers(t *testing.T, ctx context.Context, r *UserGroupMembersResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	response := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	return response.State
}

// Refresh must not report the same members sorted by email as a change, and
// state keeps the configured order.
func TestUserGroupMembersRefreshKeepsConfiguredOrder(t *testing.T) {
	ctx := context.Background()
	members := []apiMember{roxanne, roxanneLandry, zed}
	r := fakeMembersAPI(t, &members)

	state := userGroupMembersState(t, ctx, "member-zed", "member-roxanne-landry", "member-roxanne")
	refreshed := refreshMembers(t, ctx, r, state)
	require.True(t, state.Raw.Equal(refreshed.Raw), "refresh changed state:\nbefore: %s\nafter:  %s", state.Raw, refreshed.Raw)
}

// Members added or removed outside Terraform still show after the reorder.
func TestUserGroupMembersRefreshShowsRealChanges(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		api  []apiMember
		want []string
	}{
		{
			name: "member removed",
			api:  []apiMember{roxanne, zed},
			want: []string{"member-zed", "member-roxanne"},
		},
		{
			name: "member added",
			api:  []apiMember{roxanne, roxanneLandry, yuki, zed},
			want: []string{"member-zed", "member-roxanne-landry", "member-roxanne", "member-yuki"},
		},
		{
			name: "all members removed",
			api:  []apiMember{},
			want: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members := tt.api
			r := fakeMembersAPI(t, &members)
			state := userGroupMembersState(t, ctx, "member-zed", "member-roxanne-landry", "member-roxanne")
			refreshed := refreshMembers(t, ctx, r, state)
			require.False(t, state.Raw.Equal(refreshed.Raw), "refresh hid a change made outside Terraform")
			want := userGroupMembersState(t, ctx, tt.want...)
			require.True(t, want.Raw.Equal(refreshed.Raw), "unexpected state:\nwant: %s\ngot:  %s", want.Raw, refreshed.Raw)
		})
	}
}

// Create and Update write the planned order to state when the API answers
// sorted by email, and the refresh after them plans nothing.
func TestUserGroupMembersApplyKeepsPlannedOrder(t *testing.T) {
	ctx := context.Background()
	members := []apiMember{roxanne, roxanneLandry, zed}
	r := fakeMembersAPI(t, &members)

	planned := userGroupMembersModel("member-zed", "member-roxanne-landry", "member-roxanne")
	planned.ID = types.StringUnknown()
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	diags := plan.Set(ctx, planned)
	require.False(t, diags.HasError(), "%v", diags)

	created := &resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, created)
	require.False(t, created.Diagnostics.HasError(), "%v", created.Diagnostics)
	want := userGroupMembersState(t, ctx, "member-zed", "member-roxanne-landry", "member-roxanne")
	require.True(t, want.Raw.Equal(created.State.Raw), "create changed the planned order:\nwant: %s\ngot:  %s", want.Raw, created.State.Raw)
	refreshed := refreshMembers(t, ctx, r, created.State)
	require.True(t, created.State.Raw.Equal(refreshed.Raw), "refresh after create changed state:\nbefore: %s\nafter:  %s", created.State.Raw, refreshed.Raw)

	members = []apiMember{roxanne, yuki, zed}
	updatePlan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	diags = updatePlan.Set(ctx, userGroupMembersModel("member-zed", "member-yuki", "member-roxanne"))
	require.False(t, diags.HasError(), "%v", diags)
	updated := &resource.UpdateResponse{State: created.State}
	r.Update(ctx, resource.UpdateRequest{Plan: updatePlan, State: created.State}, updated)
	require.False(t, updated.Diagnostics.HasError(), "%v", updated.Diagnostics)
	want = userGroupMembersState(t, ctx, "member-zed", "member-yuki", "member-roxanne")
	require.True(t, want.Raw.Equal(updated.State.Raw), "update changed the planned order:\nwant: %s\ngot:  %s", want.Raw, updated.State.Raw)
	refreshed = refreshMembers(t, ctx, r, updated.State)
	require.True(t, updated.State.Raw.Equal(refreshed.Raw), "refresh after update changed state:\nbefore: %s\nafter:  %s", updated.State.Raw, refreshed.Raw)
}
