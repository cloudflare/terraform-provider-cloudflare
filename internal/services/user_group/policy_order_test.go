package user_group

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// configuredPolicies is the config order, which differs from the API's order
// for the policies and for both group lists.
const configuredPolicies = `[` +
	`{"access":"allow","permission_groups":[{"id":"d45c5f8f"},{"id":"756b9a2d"},{"id":"09183a2b"}],"resource_groups":[{"id":"rg-b"},{"id":"rg-a"}]},` +
	`{"access":"deny","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]}]`

// apiOrderPolicies is what the IAM API returns for configuredPolicies: the
// policies and groups in internal ID order, with the extra fields from the
// IAM spec.
const apiOrderPolicies = `[` +
	`{"id":"policy-2","access":"deny",` +
	`"permission_groups":[{"id":"9ac5632a","name":"DNS Read","meta":{"label":"dns_read","scopes":"com.cloudflare.api.account.zone"}}],` +
	`"resource_groups":[{"id":"rg-c","name":"Zone","scope":{"key":"com.cloudflare.api.account.account-id","objects":[{"key":"com.cloudflare.api.account.zone.zone-id"}]}}]},` +
	`{"id":"policy-1","access":"allow",` +
	`"permission_groups":[` +
	`{"id":"09183a2b","name":"Analytics Read","meta":{"label":"analytics_read","scopes":"com.cloudflare.api.account"}},` +
	`{"id":"756b9a2d","name":"Billing Read","meta":{"label":"billing_read","scopes":"com.cloudflare.api.account"}},` +
	`{"id":"d45c5f8f","name":"Zone Read","meta":{"label":"zone_read","scopes":"com.cloudflare.api.account.zone"}}],` +
	`"resource_groups":[` +
	`{"id":"rg-a","name":"Account","scope":{"key":"com.cloudflare.api.account.account-id","objects":[{"key":"*"}]}},` +
	`{"id":"rg-b","name":"Other","scope":{"key":"com.cloudflare.api.account.other-id","objects":[{"key":"*"}]}}]}]`

// fakeUserGroupAPI answers create and get with the policies in *policies.
func fakeUserGroupAPI(t *testing.T, policies *string) *UserGroupResource {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/accounts/account-id/iam/user_groups":
		case req.Method == http.MethodGet && req.URL.Path == "/accounts/account-id/iam/user_groups/group-id":
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
			"result": map[string]any{
				"id": "group-id", "name": "Group",
				"created_on": "2026-05-01T00:00:00Z", "modified_on": "2026-05-01T00:00:00Z",
				"policies": json.RawMessage(*policies),
			},
		})
	}))
	t.Cleanup(server.Close)
	return &UserGroupResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}
}

func userGroupModel(t *testing.T, policies string) *UserGroupModel {
	t.Helper()
	var model UserGroupModel
	require.NoError(t, apijson.Unmarshal([]byte(`{"id":"group-id","name":"Group","created_on":"2026-05-01T00:00:00Z","modified_on":"2026-05-01T00:00:00Z","policies":`+policies+`}`), &model))
	model.AccountID = types.StringValue("account-id")
	return &model
}

func userGroupState(t *testing.T, ctx context.Context, policies string) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	diags := state.Set(ctx, userGroupModel(t, policies))
	require.False(t, diags.HasError(), "%v", diags)
	return state
}

func refreshUserGroup(t *testing.T, ctx context.Context, r *UserGroupResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	response := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	return response.State
}

// Refresh must not report the same policies and groups in the API's order as
// a change, and state keeps the configured order.
func TestUserGroupRefreshKeepsConfiguredOrder(t *testing.T) {
	ctx := context.Background()
	api := apiOrderPolicies
	r := fakeUserGroupAPI(t, &api)

	state := userGroupState(t, ctx, configuredPolicies)
	refreshed := refreshUserGroup(t, ctx, r, state)
	require.True(t, state.Raw.Equal(refreshed.Raw), "refresh changed state:\nbefore: %s\nafter:  %s", state.Raw, refreshed.Raw)
}

// Changes made outside Terraform still show after the reorder.
func TestUserGroupRefreshShowsRealChanges(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		api  string
		want string
	}{
		{
			name: "permission group removed",
			api: `[{"access":"deny","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]},` +
				`{"access":"allow","permission_groups":[{"id":"09183a2b"},{"id":"d45c5f8f"}],"resource_groups":[{"id":"rg-a"},{"id":"rg-b"}]}]`,
			// The changed policy no longer matches, so it keeps the API's order.
			want: `[{"access":"deny","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]},` +
				`{"access":"allow","permission_groups":[{"id":"09183a2b"},{"id":"d45c5f8f"}],"resource_groups":[{"id":"rg-a"},{"id":"rg-b"}]}]`,
		},
		{
			name: "policy added",
			api: `[{"access":"allow","permission_groups":[{"id":"00000001"}],"resource_groups":[{"id":"rg-z"}]},` +
				`{"access":"deny","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]},` +
				`{"access":"allow","permission_groups":[{"id":"09183a2b"},{"id":"756b9a2d"},{"id":"d45c5f8f"}],"resource_groups":[{"id":"rg-a"},{"id":"rg-b"}]}]`,
			want: `[{"access":"allow","permission_groups":[{"id":"d45c5f8f"},{"id":"756b9a2d"},{"id":"09183a2b"}],"resource_groups":[{"id":"rg-b"},{"id":"rg-a"}]},` +
				`{"access":"deny","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]},` +
				`{"access":"allow","permission_groups":[{"id":"00000001"}],"resource_groups":[{"id":"rg-z"}]}]`,
		},
		{
			name: "policy removed",
			api:  `[{"access":"deny","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]}]`,
			want: `[{"access":"deny","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]}]`,
		},
		{
			name: "access changed",
			api: `[{"access":"allow","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]},` +
				`{"access":"allow","permission_groups":[{"id":"09183a2b"},{"id":"756b9a2d"},{"id":"d45c5f8f"}],"resource_groups":[{"id":"rg-a"},{"id":"rg-b"}]}]`,
			want: `[{"access":"allow","permission_groups":[{"id":"d45c5f8f"},{"id":"756b9a2d"},{"id":"09183a2b"}],"resource_groups":[{"id":"rg-b"},{"id":"rg-a"}]},` +
				`{"access":"allow","permission_groups":[{"id":"9ac5632a"}],"resource_groups":[{"id":"rg-c"}]}]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := tt.api
			r := fakeUserGroupAPI(t, &api)
			state := userGroupState(t, ctx, configuredPolicies)
			refreshed := refreshUserGroup(t, ctx, r, state)
			require.False(t, state.Raw.Equal(refreshed.Raw), "refresh hid a change made outside Terraform")
			want := userGroupState(t, ctx, tt.want)
			require.True(t, want.Raw.Equal(refreshed.Raw), "unexpected state:\nwant: %s\ngot:  %s", want.Raw, refreshed.Raw)
		})
	}
}

// Create writes the planned order to state when the API answers in its own
// order, and the refresh after it plans nothing.
func TestUserGroupCreateKeepsPlannedOrder(t *testing.T) {
	ctx := context.Background()
	api := apiOrderPolicies
	r := fakeUserGroupAPI(t, &api)

	planned := userGroupModel(t, configuredPolicies)
	planned.ID = types.StringUnknown()
	planned.CreatedOn = timetypes.NewRFC3339Unknown()
	planned.ModifiedOn = timetypes.NewRFC3339Unknown()
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	diags := plan.Set(ctx, planned)
	require.False(t, diags.HasError(), "%v", diags)

	created := &resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, created)
	require.False(t, created.Diagnostics.HasError(), "%v", created.Diagnostics)
	want := userGroupState(t, ctx, configuredPolicies)
	require.True(t, want.Raw.Equal(created.State.Raw), "create changed the planned order:\nwant: %s\ngot:  %s", want.Raw, created.State.Raw)

	refreshed := refreshUserGroup(t, ctx, r, created.State)
	require.True(t, created.State.Raw.Equal(refreshed.Raw), "refresh after create changed state:\nbefore: %s\nafter:  %s", created.State.Raw, refreshed.Raw)
}
