package zero_trust_access_application

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// GET /accounts/{account_id}/access/apps/{app_id} for an mcp app created in the
// dashboard, which sets cors_headers and leaves the binding cookie off. The API
// always returns enable_binding_cookie, options_preflight_bypass and
// auto_redirect_to_identity, and never returns app_launcher_visible for mcp.
const mcpAppResponse = `{
	"id": "app-id",
	"uid": "app-id",
	"type": "mcp",
	"name": "Example MCP Server",
	"aud": "aud-tag",
	"created_at": "2026-05-18T13:00:00Z",
	"updated_at": "2026-05-18T13:00:00Z",
	"destinations": [{"type": "via_mcp_server_portal", "mcp_server_id": "example-mcp-server"}],
	"allowed_idps": [],
	"tags": [],
	"auto_redirect_to_identity": false,
	"cors_headers": {"allow_all_headers": true, "allow_all_methods": true, "allow_all_origins": true},
	"policies": [],
	"session_duration": "24h",
	"enable_binding_cookie": false,
	"http_only_cookie_attribute": false,
	"options_preflight_bypass": false
}`

// GET and PUT /accounts/{account_id}/access/apps/{app_id} for the dash_sso app.
// The API defaults app_launcher_visible to true and returns it.
const dashSSOAppResponse = `{
	"id": "app-id",
	"uid": "app-id",
	"type": "dash_sso",
	"name": "SSO App",
	"aud": "aud-tag",
	"created_at": "2026-05-12T04:00:00Z",
	"updated_at": "2026-05-12T04:00:00Z",
	"domain": "team.cloudflareaccess.com/cdn-cgi/access/sso/saml/aud-tag",
	"policies": [],
	"allowed_idps": [],
	"auto_redirect_to_identity": false,
	"app_launcher_visible": true,
	"session_duration": "24h",
	"tags": [],
	"saas_app": {
		"auth_type": "saml",
		"setup_complete": true,
		"created_at": "2026-05-12T04:00:00Z",
		"updated_at": "2026-05-12T04:00:00Z",
		"sso_endpoint": "https://team.cloudflareaccess.com/cdn-cgi/access/sso/saml/aud-tag",
		"consumer_service_url": "https://dash.cloudflare.com/api/v4/saml/acs",
		"sp_entity_id": "dash.cloudflare.com",
		"idp_entity_id": "https://team.cloudflareaccess.com/cdn-cgi/access/saml-metadata/aud-tag",
		"name_id_format": "id"
	}
}`

func appResponseServer(t *testing.T, result string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if (req.Method != http.MethodGet && req.Method != http.MethodPut) || req.URL.Path != "/accounts/account-id/access/apps/app-id" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": json.RawMessage(result)})
	}))
}

func appModelState(t *testing.T, ctx context.Context, model *ZeroTrustAccessApplicationModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	diags := state.Set(ctx, model)
	require.False(t, diags.HasError(), "%v", diags)
	return state
}

func importApp(t *testing.T, ctx context.Context, r *ZeroTrustAccessApplicationResource) tfsdk.State {
	t.Helper()
	imported := &resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "accounts/account-id/app-id"}, imported)
	require.False(t, imported.Diagnostics.HasError(), "%v", imported.Diagnostics)
	refreshed := &resource.ReadResponse{State: imported.State}
	r.Read(ctx, resource.ReadRequest{State: imported.State}, refreshed)
	require.False(t, refreshed.Diagnostics.HasError(), "%v", refreshed.Diagnostics)
	return refreshed.State
}

func validateAppAttribute(t *testing.T, ctx context.Context, body, name string) diag.Diagnostics {
	t.Helper()
	var model ZeroTrustAccessApplicationModel
	require.NoError(t, apijson.Unmarshal([]byte(body), &model))
	model.AccountID = types.StringValue("account-id")
	state := appModelState(t, ctx, &model)
	config := tfsdk.Config{Schema: state.Schema, Raw: state.Raw}
	p := path.Root(name)
	var diags diag.Diagnostics
	switch a := ResourceSchema(ctx).Attributes[name].(type) {
	case schema.BoolAttribute:
		var value types.Bool
		require.False(t, config.GetAttribute(ctx, p, &value).HasError())
		for _, v := range a.Validators {
			resp := &validator.BoolResponse{}
			v.ValidateBool(ctx, validator.BoolRequest{Config: config, ConfigValue: value, Path: p, PathExpression: p.Expression()}, resp)
			diags.Append(resp.Diagnostics...)
		}
	case schema.SingleNestedAttribute:
		var value types.Object
		require.False(t, config.GetAttribute(ctx, p, &value).HasError())
		for _, v := range a.Validators {
			resp := &validator.ObjectResponse{}
			v.ValidateObject(ctx, validator.ObjectRequest{Config: config, ConfigValue: value, Path: p, PathExpression: p.Expression()}, resp)
			diags.Append(resp.Diagnostics...)
		}
	default:
		t.Fatalf("unsupported attribute %s", name)
	}
	return diags
}

// The API reads and writes these attributes for each app type as below, so
// configuration that sets them must pass validation for exactly those types.
func TestAppTypeGatedAttributesMatchAPI(t *testing.T) {
	t.Parallel()
	selfHostedSettings := `,"enable_binding_cookie":false,"options_preflight_bypass":false,"http_only_cookie_attribute":false,"cors_headers":{"allow_all_headers":true,"allow_all_methods":true,"allow_all_origins":true}}`
	tests := []struct {
		appType string
		body    string
		attrs   []string
		allowed bool
	}{
		{"mcp", selfHostedSettings, []string{"enable_binding_cookie", "options_preflight_bypass", "http_only_cookie_attribute", "cors_headers"}, true},
		{"self_hosted", selfHostedSettings, []string{"enable_binding_cookie", "options_preflight_bypass", "http_only_cookie_attribute", "cors_headers"}, true},
		{"mcp_portal", selfHostedSettings, []string{"enable_binding_cookie", "options_preflight_bypass", "http_only_cookie_attribute", "cors_headers"}, true},
		{"saas", selfHostedSettings, []string{"enable_binding_cookie", "options_preflight_bypass", "http_only_cookie_attribute", "cors_headers"}, false},
		{"dash_sso", `,"app_launcher_visible":false}`, []string{"app_launcher_visible"}, true},
		{"saas", `,"app_launcher_visible":false}`, []string{"app_launcher_visible"}, true},
		{"mcp", `,"app_launcher_visible":true}`, []string{"app_launcher_visible"}, false},
		{"mcp_portal", `,"app_launcher_visible":true}`, []string{"app_launcher_visible"}, false},
	}
	for _, tt := range tests {
		for _, name := range tt.attrs {
			t.Run(tt.appType+"/"+name, func(t *testing.T) {
				ctx := context.Background()
				diags := validateAppAttribute(t, ctx, `{"type":"`+tt.appType+`"`+tt.body, name)
				require.Equal(t, !tt.allowed, diags.HasError(), "%s with type %s: %v", name, tt.appType, diags)
			})
		}
	}
}

// Importing an mcp app must not store the API's false defaults, which a
// configuration that omits them would plan to remove on every run.
func TestMCPImportLeavesFalseDefaultsNull(t *testing.T) {
	ctx := context.Background()
	server := appResponseServer(t, mcpAppResponse)
	defer server.Close()
	r := &ZeroTrustAccessApplicationResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}

	state := importApp(t, ctx, r)

	for _, name := range []string{"enable_binding_cookie", "options_preflight_bypass", "auto_redirect_to_identity"} {
		var value types.Bool
		require.False(t, state.GetAttribute(ctx, path.Root(name), &value).HasError())
		require.True(t, value.IsNull(), "%s: expected null, got %s", name, value)
	}
	var httpOnly types.Bool
	require.False(t, state.GetAttribute(ctx, path.Root("http_only_cookie_attribute"), &httpOnly).HasError())
	require.Equal(t, types.BoolValue(false), httpOnly)
	var cors types.Object
	require.False(t, state.GetAttribute(ctx, path.Root("cors_headers"), &cors).HasError())
	require.False(t, cors.IsNull(), "cors_headers should be imported")
}

func TestImportKeepsTrueBooleans(t *testing.T) {
	ctx := context.Background()
	var response map[string]any
	require.NoError(t, json.Unmarshal([]byte(mcpAppResponse), &response))
	response["enable_binding_cookie"] = true
	response["auto_redirect_to_identity"] = true
	delete(response, "cors_headers")
	response["options_preflight_bypass"] = true
	body, err := json.Marshal(response)
	require.NoError(t, err)
	server := appResponseServer(t, string(body))
	defer server.Close()
	r := &ZeroTrustAccessApplicationResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}

	state := importApp(t, ctx, r)

	for _, name := range []string{"enable_binding_cookie", "options_preflight_bypass", "auto_redirect_to_identity"} {
		var value types.Bool
		require.False(t, state.GetAttribute(ctx, path.Root(name), &value).HasError())
		require.Equal(t, types.BoolValue(true), value, name)
	}
}

// dash_sso apps can only be imported. An apply after import must plan
// app_launcher_visible as the API's value, or Terraform reports
// "app_launcher_visible: was null, but now cty.True".
func TestDashSSOAppLauncherVisiblePlannedAsApplied(t *testing.T) {
	ctx := context.Background()
	server := appResponseServer(t, dashSSOAppResponse)
	defer server.Close()
	r := &ZeroTrustAccessApplicationResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}

	state := importApp(t, ctx, r)

	var model ZeroTrustAccessApplicationModel
	require.False(t, state.Get(ctx, &model).HasError())
	model.Name = types.StringValue("Cloudflare")
	model.AppLauncherVisible = types.BoolNull()
	config := appModelState(t, ctx, &model)
	// Terraform marks unset computed attributes unknown when the resource changes.
	model.AppLauncherVisible = types.BoolUnknown()
	plan := appModelState(t, ctx, &model)

	planned := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: plan.Schema, Raw: plan.Raw}}
	modifyPlan(ctx, resource.ModifyPlanRequest{
		Plan:   tfsdk.Plan{Schema: plan.Schema, Raw: plan.Raw},
		State:  state,
		Config: tfsdk.Config{Schema: config.Schema, Raw: config.Raw},
	}, planned)
	require.False(t, planned.Diagnostics.HasError(), "%v", planned.Diagnostics)

	applied := &resource.UpdateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.Update(ctx, resource.UpdateRequest{
		Plan:   planned.Plan,
		State:  state,
		Config: tfsdk.Config{Schema: config.Schema, Raw: config.Raw},
	}, applied)
	require.False(t, applied.Diagnostics.HasError(), "%v", applied.Diagnostics)

	var plannedValue, appliedValue types.Bool
	require.False(t, planned.Plan.GetAttribute(ctx, path.Root("app_launcher_visible"), &plannedValue).HasError())
	require.False(t, applied.State.GetAttribute(ctx, path.Root("app_launcher_visible"), &appliedValue).HasError())
	require.Equal(t, types.BoolValue(true), appliedValue)
	require.True(t, plannedValue.Equal(appliedValue), "app_launcher_visible: was %s, but now %s", plannedValue, appliedValue)
}
