package zero_trust_device_default_profile

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	testAccountID = "0da42c8d2132a9ddaf714f9e7c920711"

	// A default profile GET response that uses exclude. The API returns only
	// the split tunnel list in use.
	excludeProfileResponse = `{
  "success": true, "errors": [], "messages": [],
  "result": {
    "default": true, "enabled": true, "gateway_unique_id": "0da42c8d2132a9ddaf714f9e7c920711",
    "policy_id": "", "profile_type": "warp", "allow_mode_switch": false, "allow_updates": false,
    "allowed_to_leave": true, "auto_connect": 0, "captive_portal": 180, "disable_auto_fallback": false,
    "service_mode_v2": {"mode": "warp"}, "support_url": "", "switch_locked": false,
    "exclude_office_ips": false, "fallback_domains": [{"suffix": "intranet"}], "dns_search_suffixes": [],
    "register_interface_ip_with_dns": true, "sccm_vpn_boundary_support": false, "enable_netbt": false,
    "uninstall_protection": false, "enable_device_credential_authentication": false,
    "tunnel_protocol": "wireguard",
    "exclude": [{"address": "10.0.0.0/8", "description": "RFC 1918"}]
  }
}`
)

func excludeProfileState(t *testing.T) ZeroTrustDeviceDefaultProfileModel {
	t.Helper()
	env := ZeroTrustDeviceDefaultProfileResultEnvelope{}
	if err := apijson.Unmarshal([]byte(excludeProfileResponse), &env); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	m := env.Result
	m.AccountID = types.StringValue(testAccountID)
	m.ID = m.AccountID
	if m.Exclude.IsNull() || !m.Include.IsNull() {
		t.Fatalf("state should have exclude only: include=%s exclude=%s", m.Include, m.Exclude)
	}
	return m
}

func includeList(t *testing.T) customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileIncludeModel] {
	t.Helper()
	return customfield.NewObjectListMust(context.Background(), []ZeroTrustDeviceDefaultProfileIncludeModel{
		{Address: types.StringValue("192.168.0.0/16"), Description: types.StringValue("home"), Host: types.StringNull()},
	})
}

func setPlan(t *testing.T, m ZeroTrustDeviceDefaultProfileModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: ResourceSchema(context.Background())}
	if diags := plan.Set(context.Background(), &m); diags.HasError() {
		t.Fatalf("set plan: %v", diags)
	}
	return plan
}

func setState(t *testing.T, m ZeroTrustDeviceDefaultProfileModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: ResourceSchema(context.Background())}
	if diags := state.Set(context.Background(), &m); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	return state
}

func plannedExclude(t *testing.T, plan tfsdk.Plan) customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileExcludeModel] {
	t.Helper()
	var got customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileExcludeModel]
	if diags := plan.GetAttribute(context.Background(), path.Root("exclude"), &got); diags.HasError() {
		t.Fatalf("get exclude: %v", diags)
	}
	return got
}

// Swapping exclude for include: UseStateForUnknown has copied the old exclude
// into the plan. ModifyPlan must plan it as null, since writing include
// clears it.
func TestModifyPlanNullsReplacedSplitTunnelList(t *testing.T) {
	ctx := context.Background()
	stateModel := excludeProfileState(t)

	planModel := stateModel
	planModel.Include = includeList(t)
	configModel := planModel
	configModel.Exclude = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)

	plan := setPlan(t, planModel)
	resp := &resource.ModifyPlanResponse{Plan: plan}
	(&ZeroTrustDeviceDefaultProfileResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: plan.Schema, Raw: setPlan(t, configModel).Raw},
		Plan:   plan,
		State:  setState(t, stateModel),
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan: %v", resp.Diagnostics)
	}
	if got := plannedExclude(t, resp.Plan); !got.IsNull() {
		t.Fatalf("exclude = %s, want null", got)
	}
}

// On create, the list the configuration leaves out is planned as null rather
// than "(known after apply)".
func TestModifyPlanNullsUnconfiguredSplitTunnelListOnCreate(t *testing.T) {
	ctx := context.Background()
	planModel := excludeProfileState(t)
	planModel.Include = includeList(t)
	planModel.Exclude = customfield.UnknownObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)
	configModel := planModel
	configModel.Exclude = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)

	plan := setPlan(t, planModel)
	resp := &resource.ModifyPlanResponse{Plan: plan}
	(&ZeroTrustDeviceDefaultProfileResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: plan.Schema, Raw: setPlan(t, configModel).Raw},
		Plan:   plan,
		State:  tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(plan.Schema.Type().TerraformType(ctx), nil)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan: %v", resp.Diagnostics)
	}
	if got := plannedExclude(t, resp.Plan); !got.IsNull() {
		t.Fatalf("exclude = %s, want null", got)
	}
}

// With neither list configured, the plan keeps what UseStateForUnknown chose,
// so the account's existing list stays as it is.
func TestModifyPlanKeepsSplitTunnelListsWhenNeitherIsConfigured(t *testing.T) {
	ctx := context.Background()
	stateModel := excludeProfileState(t)
	configModel := stateModel
	configModel.Exclude = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)

	plan := setPlan(t, stateModel)
	resp := &resource.ModifyPlanResponse{Plan: plan}
	(&ZeroTrustDeviceDefaultProfileResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: plan.Schema, Raw: setPlan(t, configModel).Raw},
		Plan:   plan,
		State:  setState(t, stateModel),
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan: %v", resp.Diagnostics)
	}
	if got := plannedExclude(t, resp.Plan); !got.Equal(stateModel.Exclude) {
		t.Fatalf("exclude = %s, want the state value %s", got, stateModel.Exclude)
	}
}

// updateBody runs Update against an httptest server that answers like the
// API, and returns the PATCH body and the resulting state.
func updateBody(t *testing.T, stateModel, planModel ZeroTrustDeviceDefaultProfileModel) (map[string]any, ZeroTrustDeviceDefaultProfileModel) {
	t.Helper()
	ctx := context.Background()
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/accounts/"+testAccountID+"/devices/policy" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		var resp map[string]any
		_ = json.Unmarshal([]byte(excludeProfileResponse), &resp)
		result, _ := resp["result"].(map[string]any)
		if include, ok := body["include"].([]any); ok && len(include) > 0 {
			delete(result, "exclude")
			result["include"] = include
		} else if exclude, ok := body["exclude"].([]any); ok {
			result["exclude"] = exclude
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	r := &ZeroTrustDeviceDefaultProfileResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0),
	)}
	plan := setPlan(t, planModel)
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: plan.Schema}}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: setState(t, stateModel)}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update: %v", resp.Diagnostics)
	}
	var got ZeroTrustDeviceDefaultProfileModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	return body, got
}

// The PATCH for a swap carries the new list and no key for the replaced one.
// The API rejects a null list with error 2049.
func TestUpdateSendsOnlyTheConfiguredSplitTunnelList(t *testing.T) {
	ctx := context.Background()
	stateModel := excludeProfileState(t)
	planModel := stateModel
	planModel.Include = includeList(t)
	planModel.Exclude = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)

	body, got := updateBody(t, stateModel, planModel)
	if _, ok := body["include"].([]any); !ok {
		t.Errorf("body has no include list: %v", body)
	}
	if v, ok := body["exclude"]; ok {
		t.Errorf("body sends exclude = %v, want no exclude key", v)
	}
	if !got.Exclude.IsNull() || !got.Include.Equal(planModel.Include) {
		t.Errorf("state include=%s exclude=%s, want the planned include and a null exclude", got.Include, got.Exclude)
	}
}

// Switching from include to exclude = [] must send the empty exclude, which
// is what clears include. MarshalForPatch alone sends nothing, since it treats
// an empty list and null as equal.
func TestUpdateSendsEmptyExcludeWhenSwitchingFromInclude(t *testing.T) {
	ctx := context.Background()
	stateModel := excludeProfileState(t)
	stateModel.Exclude = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)
	stateModel.Include = includeList(t)
	planModel := stateModel
	planModel.Include = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileIncludeModel](ctx)
	planModel.Exclude = customfield.NewObjectListMust(ctx, []ZeroTrustDeviceDefaultProfileExcludeModel{})

	body, got := updateBody(t, stateModel, planModel)
	if exclude, ok := body["exclude"].([]any); !ok || len(exclude) != 0 {
		t.Errorf("body exclude = %v, want []", body["exclude"])
	}
	if v, ok := body["include"]; ok {
		t.Errorf("body sends include = %v, want no include key", v)
	}
	if !got.Include.IsNull() || got.Exclude.IsNull() || len(got.Exclude.Elements()) != 0 {
		t.Errorf("state include=%s exclude=%s, want a null include and an empty exclude", got.Include, got.Exclude)
	}
}

// An empty exclude switches the profile to exclude mode with no entries. It
// clears include on the API side, so the plan must null include too.
func TestModifyPlanNullsIncludeForEmptyExclude(t *testing.T) {
	ctx := context.Background()
	stateModel := excludeProfileState(t)
	stateModel.Exclude = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)
	stateModel.Include = includeList(t)

	planModel := stateModel
	planModel.Exclude = customfield.NewObjectListMust(ctx, []ZeroTrustDeviceDefaultProfileExcludeModel{})
	configModel := planModel
	configModel.Include = customfield.NullObjectList[ZeroTrustDeviceDefaultProfileIncludeModel](ctx)

	plan := setPlan(t, planModel)
	resp := &resource.ModifyPlanResponse{Plan: plan}
	(&ZeroTrustDeviceDefaultProfileResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: plan.Schema, Raw: setPlan(t, configModel).Raw},
		Plan:   plan,
		State:  setState(t, stateModel),
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan: %v", resp.Diagnostics)
	}
	var got customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileIncludeModel]
	if diags := resp.Plan.GetAttribute(ctx, path.Root("include"), &got); diags.HasError() {
		t.Fatalf("get include: %v", diags)
	}
	if !got.IsNull() {
		t.Fatalf("include = %s, want null", got)
	}
}

// The API stores an empty include as an empty exclude, so an empty include
// can never match state and is rejected. An empty exclude is fine.
func TestValidateConfigRejectsEmptyInclude(t *testing.T) {
	ctx := context.Background()
	base := excludeProfileState(t)
	empty := customfield.NewObjectListMust(ctx, []ZeroTrustDeviceDefaultProfileIncludeModel{})
	nullExclude := customfield.NullObjectList[ZeroTrustDeviceDefaultProfileExcludeModel](ctx)
	nullInclude := customfield.NullObjectList[ZeroTrustDeviceDefaultProfileIncludeModel](ctx)

	for name, tc := range map[string]struct {
		include customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileIncludeModel]
		exclude customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileExcludeModel]
		wantErr bool
	}{
		"empty include":     {include: empty, exclude: nullExclude, wantErr: true},
		"non-empty include": {include: includeList(t), exclude: nullExclude},
		"empty exclude":     {include: nullInclude, exclude: customfield.NewObjectListMust(ctx, []ZeroTrustDeviceDefaultProfileExcludeModel{})},
		"neither":           {include: nullInclude, exclude: nullExclude},
		"unknown include":   {include: customfield.UnknownObjectList[ZeroTrustDeviceDefaultProfileIncludeModel](ctx), exclude: nullExclude},
	} {
		t.Run(name, func(t *testing.T) {
			m := base
			m.Include = tc.include
			m.Exclude = tc.exclude
			resp := &resource.ValidateConfigResponse{}
			(&ZeroTrustDeviceDefaultProfileResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{
				Config: tfsdk.Config{Schema: ResourceSchema(ctx), Raw: setPlan(t, m).Raw},
			}, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantErr {
				t.Fatalf("error = %v, want %v: %v", got, tc.wantErr, resp.Diagnostics)
			}
		})
	}
}
