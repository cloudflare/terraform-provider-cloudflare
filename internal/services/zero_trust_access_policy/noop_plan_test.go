package zero_trust_access_policy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// The policy from GitHub #7478, as the Access API returns it.
const reporterPolicyResponse = `{
  "success": true, "errors": [], "messages": [],
  "result": {
    "id": "d3dca6b7-d647-407c-8b7c-0947cf336db7",
    "uid": "d3dca6b7-d647-407c-8b7c-0947cf336db7",
    "name": "zt-app-01-access-policy",
    "decision": "allow",
    "reusable": true,
    "app_count": 1,
    "created_at": "2026-11-20T05:22:49Z",
    "updated_at": "2026-11-22T05:22:49Z",
    "include": [{"oidc": {"claim_name": "https://my-idp.namespace/user_perms", "claim_value": "read write", "identity_provider_id": "cd7b4e88-8dc2-49b0-bc82-73aa086f25b6"}}],
    "require": [{"email": {"email": "user1@example.com"}}],
    "exclude": [{"geo": {"country_code": "HK"}}]
  }
}`

// readReporterPolicy refreshes the reporter's policy through Read, as the
// plan after an apply would.
func readReporterPolicy(t *testing.T, ctx context.Context) (*ZeroTrustAccessPolicyResource, tfsdk.State) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/accounts/account-id/access/policies/d3dca6b7-d647-407c-8b7c-0947cf336db7", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(reporterPolicyResponse))
	}))
	t.Cleanup(server.Close)

	r := &ZeroTrustAccessPolicyResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("token"), option.WithMaxRetries(0))}
	prior := ZeroTrustAccessPolicyModel{ID: types.StringValue("d3dca6b7-d647-407c-8b7c-0947cf336db7"), AccountID: types.StringValue("account-id")}
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	diags := state.Set(ctx, &prior)
	require.False(t, diags.HasError(), "%v", diags)

	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return r, resp.State
}

// modifyReporterPlan runs ModifyPlan on a plan built from state, with
// reusable and updated_at unknown as the framework plans them.
func modifyReporterPlan(t *testing.T, ctx context.Context, change func(*ZeroTrustAccessPolicyModel)) (state, planned ZeroTrustAccessPolicyModel) {
	t.Helper()
	r, priorState := readReporterPolicy(t, ctx)
	diags := priorState.Get(ctx, &state)
	require.False(t, diags.HasError(), "%v", diags)

	configModel := state
	configModel.ID = types.StringNull()
	configModel.CreatedAt = timetypes.NewRFC3339Null()
	configModel.Reusable = types.BoolNull()
	configModel.UpdatedAt = timetypes.NewRFC3339Null()
	change(&configModel)
	config := tfsdk.Config{Schema: ResourceSchema(ctx), Raw: mustPlan(t, ctx, configModel).Raw}

	planModel := state
	planModel.Reusable = types.BoolUnknown()
	planModel.UpdatedAt = timetypes.NewRFC3339Unknown()
	change(&planModel)
	plan := mustPlan(t, ctx, planModel)

	resp := resource.ModifyPlanResponse{Plan: plan}
	r.ModifyPlan(ctx, resource.ModifyPlanRequest{Config: config, Plan: plan, State: priorState}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	diags = resp.Plan.Get(ctx, &planned)
	require.False(t, diags.HasError(), "%v", diags)
	return state, planned
}

func mustPlan(t *testing.T, ctx context.Context, model ZeroTrustAccessPolicyModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	diags := plan.Set(ctx, &model)
	require.False(t, diags.HasError(), "%v", diags)
	return plan
}

// A plan that changes nothing but reusable and updated_at keeps both from
// state, so it's a no-op plan (GitHub #7478).
func TestAccessPolicyNoOpPlanKeepsReusableAndUpdatedAt(t *testing.T) {
	ctx := context.Background()
	state, planned := modifyReporterPlan(t, ctx, func(*ZeroTrustAccessPolicyModel) {})

	require.Equal(t, types.BoolValue(true), state.Reusable)
	require.Equal(t, "2026-11-22T05:22:49Z", state.UpdatedAt.ValueString())
	require.True(t, planned.Reusable.Equal(state.Reusable), "reusable = %s, want %s", planned.Reusable, state.Reusable)
	require.True(t, planned.UpdatedAt.Equal(state.UpdatedAt), "updated_at = %s, want %s", planned.UpdatedAt, state.UpdatedAt)
}

// A real change still plans updated_at as unknown, since the API sets a new
// one on update.
func TestAccessPolicyChangedPlanLeavesUpdatedAtUnknown(t *testing.T) {
	ctx := context.Background()
	_, planned := modifyReporterPlan(t, ctx, func(m *ZeroTrustAccessPolicyModel) {
		m.Name = types.StringValue("zt-app-02-access-policy")
	})

	require.True(t, planned.UpdatedAt.IsUnknown(), "updated_at = %s, want unknown", planned.UpdatedAt)
	require.True(t, planned.Reusable.IsUnknown(), "reusable = %s, want unknown", planned.Reusable)
}
