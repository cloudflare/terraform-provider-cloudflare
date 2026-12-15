package notification_policy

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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

const (
	testAccountID = "account-id"
	testPolicyID  = "0da2b59e-f118-439d-8097-bdfb215203c9"
)

// The alerts service checks alert_type against its own registry, which gains
// types faster than the spec enum. The provider must not reject a type the API
// accepts.
func TestNotificationPolicyAlertTypeAcceptsTypesMissingFromEnum(t *testing.T) {
	ctx := context.Background()
	attr, ok := ResourceSchema(ctx).Attributes["alert_type"].(schema.StringAttribute)
	require.True(t, ok)
	for _, alertType := range []string{"workers_observability_alert", "billing_budget_alert", "universal_ssl_event_type"} {
		t.Run(alertType, func(t *testing.T) {
			for _, v := range attr.Validators {
				req := validator.StringRequest{Path: path.Root("alert_type"), ConfigValue: types.StringValue(alertType)}
				resp := &validator.StringResponse{}
				v.ValidateString(ctx, req, resp)
				require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			}
		})
	}
}

// billing_budget_alert requires the total_spend_dollars filter (range 1-1 in
// the alerts registry), so the provider must send it.
func TestNotificationPolicyCreateSendsTotalSpendDollars(t *testing.T) {
	ctx := context.Background()
	config := `{
		"name": "Budget 5 USD",
		"alert_type": "billing_budget_alert",
		"enabled": true,
		"filters": {"total_spend_dollars": ["5"]},
		"mechanisms": {"email": [{"id": "alerts@example.com"}]}
	}`
	var model NotificationPolicyModel
	require.NoError(t, apijson.Unmarshal([]byte(config), &model))
	model.AccountID = types.StringValue(testAccountID)
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	require.False(t, plan.Set(ctx, &model).HasError())

	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost || req.URL.Path != "/accounts/"+testAccountID+"/alerting/v3/policies" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		body, _ := io.ReadAll(req.Body)
		require.NoError(t, json.Unmarshal(body, &sent))
		writeAlertsResponse(w, http.StatusCreated, map[string]any{"id": testPolicyID})
	}))
	defer server.Close()

	r := &NotificationPolicyResource{client: testClient(server)}
	response := &resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.Equal(t, map[string]any{"total_spend_dollars": []any{"5"}}, sent["filters"])
}

// The alerts service leaves a mechanism out of the policy when it has no
// integrations, so a configured empty set must survive a refresh.
func TestNotificationPolicyReadKeepsEmptyMechanisms(t *testing.T) {
	tests := []struct {
		name  string
		state string
		api   string
		want  string
	}{
		{
			name:  "all mechanisms empty",
			state: `{"email":[],"pagerduty":[],"webhooks":[]}`,
			api:   `{}`,
			want:  `{"email":[],"pagerduty":[],"webhooks":[]}`,
		},
		{
			name:  "email set, pagerduty and webhooks empty",
			state: `{"email":[{"id":"alerts@example.com"}],"pagerduty":[],"webhooks":[]}`,
			api:   `{"email":[{"id":"alerts@example.com"}]}`,
			want:  `{"email":[{"id":"alerts@example.com"}],"pagerduty":[],"webhooks":[]}`,
		},
		{
			name:  "unset mechanisms stay null",
			state: `{"email":[{"id":"alerts@example.com"}]}`,
			api:   `{"email":[{"id":"alerts@example.com"}]}`,
			want:  `{"email":[{"id":"alerts@example.com"}]}`,
		},
		{
			name:  "integration removed outside terraform",
			state: `{"email":[{"id":"alerts@example.com"}],"pagerduty":[{"id":"e8133a15-00a4-4d69-aec1-32f70c51f6e5"}]}`,
			api:   `{"email":[{"id":"alerts@example.com"}]}`,
			want:  `{"email":[{"id":"alerts@example.com"}]}`,
		},
		{
			name:  "integration added outside terraform",
			state: `{"email":[{"id":"alerts@example.com"}],"pagerduty":[]}`,
			api:   `{"email":[{"id":"alerts@example.com"}],"pagerduty":[{"id":"e8133a15-00a4-4d69-aec1-32f70c51f6e5","name":"On call"}]}`,
			want:  `{"email":[{"id":"alerts@example.com"}],"pagerduty":[{"id":"e8133a15-00a4-4d69-aec1-32f70c51f6e5"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			state := readPolicy(t, ctx, policyState(t, ctx, tt.state), tt.api)
			require.Equal(t, policyMechanisms(t, ctx, policyState(t, ctx, tt.want)), policyMechanisms(t, ctx, state))
		})
	}
}

// The alerts service leaves an empty description out of the policy (PolicyV3's
// omitempty), so a configured description = "" must survive a refresh. A
// description changed outside Terraform still shows as drift (GitHub #7502).
func TestNotificationPolicyReadKeepsEmptyDescription(t *testing.T) {
	const mechanisms = `{"email":[{"id":"alerts@example.com"}]}`
	tests := []struct {
		name  string
		state types.String
		api   string
		want  types.String
	}{
		{name: "empty description", state: types.StringValue(""), api: "", want: types.StringValue("")},
		{name: "unset description stays null", state: types.StringNull(), api: "", want: types.StringNull()},
		{name: "description set outside terraform", state: types.StringValue(""), api: "Set outside", want: types.StringValue("Set outside")},
		{name: "description removed outside terraform", state: types.StringValue("Ops"), api: "", want: types.StringNull()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			state := policyState(t, ctx, mechanisms)
			diags := state.SetAttribute(ctx, path.Root("description"), tt.state)
			require.False(t, diags.HasError(), "%v", diags)

			state = readPolicyWith(t, ctx, state, mechanisms, tt.api)
			var got types.String
			diags = state.GetAttribute(ctx, path.Root("description"), &got)
			require.False(t, diags.HasError(), "%v", diags)
			require.Equal(t, tt.want, got)
		})
	}
}

func policyState(t *testing.T, ctx context.Context, mechanisms string) tfsdk.State {
	t.Helper()
	var model NotificationPolicyModel
	body := `{"id":"` + testPolicyID + `","name":"Policy","alert_type":"universal_ssl_event_type","enabled":true,"mechanisms":` + mechanisms + `}`
	require.NoError(t, apijson.Unmarshal([]byte(body), &model))
	model.AccountID = types.StringValue(testAccountID)
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	diags := state.Set(ctx, &model)
	require.False(t, diags.HasError(), "%v", diags)
	return state
}

func policyMechanisms(t *testing.T, ctx context.Context, state tfsdk.State) NotificationPolicyMechanismsModel {
	t.Helper()
	var model NotificationPolicyModel
	diags := state.Get(ctx, &model)
	require.False(t, diags.HasError(), "%v", diags)
	require.NotNil(t, model.Mechanisms)
	return *model.Mechanisms
}

// readPolicy refreshes state against a mock of GET /alerting/v3/policies/{id},
// shaped like the alerts service's PolicyV3 (services/ans/internal/api/response/policy/policy.go).
func readPolicy(t *testing.T, ctx context.Context, state tfsdk.State, mechanisms string) tfsdk.State {
	t.Helper()
	return readPolicyWith(t, ctx, state, mechanisms, "")
}

// readPolicyWith is readPolicy with a stored description. Like PolicyV3's
// omitempty, an empty description is left out of the response.
func readPolicyWith(t *testing.T, ctx context.Context, state tfsdk.State, mechanisms, description string) tfsdk.State {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/accounts/"+testAccountID+"/alerting/v3/policies/"+testPolicyID {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		policy := map[string]any{
			"id":                      testPolicyID,
			"name":                    "Policy",
			"enabled":                 true,
			"alert_type":              "universal_ssl_event_type",
			"alert_type_display_name": "Universal SSL Event",
			"mechanisms":              json.RawMessage(mechanisms),
			"created":                 "2023-05-25T18:38:30Z",
			"modified":                "2026-08-26T17:48:29Z",
		}
		if description != "" {
			policy["description"] = description
		}
		writeAlertsResponse(w, http.StatusOK, policy)
	}))
	defer server.Close()
	r := &NotificationPolicyResource{client: testClient(server)}
	response := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	return response.State
}

func testClient(server *httptest.Server) *cloudflare.Client {
	return cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))
}

func writeAlertsResponse(w http.ResponseWriter, status int, result any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": true, "errors": []any{}, "messages": []any{}, "result": result,
	})
}

func TestNotificationPolicyReadKeepsEmptyFilters(t *testing.T) {
	ctx := context.Background()
	const mechanisms = `{"email":[{"id":"alerts@example.com"}]}`
	empty := customfield.NewObjectMust(ctx, &NotificationPolicyFiltersModel{ExecutionInterval: customfield.NullList[types.String](ctx)})
	zones := []types.String{types.StringValue("example.com")}
	set := customfield.NewObjectMust(ctx, &NotificationPolicyFiltersModel{Zones: &zones, ExecutionInterval: customfield.NullList[types.String](ctx)})
	tests := []struct {
		name     string
		prior    customfield.NestedObject[NotificationPolicyFiltersModel]
		wantNull bool
	}{
		{name: "empty filters kept", prior: empty, wantNull: false},
		{name: "unset filters stay null", prior: customfield.NullObject[NotificationPolicyFiltersModel](ctx), wantNull: true},
		{name: "filters removed outside terraform", prior: set, wantNull: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := policyState(t, ctx, mechanisms)
			diags := state.SetAttribute(ctx, path.Root("filters"), tt.prior)
			require.False(t, diags.HasError(), "%v", diags)
			state = readPolicy(t, ctx, state, mechanisms)
			var got customfield.NestedObject[NotificationPolicyFiltersModel]
			diags = state.GetAttribute(ctx, path.Root("filters"), &got)
			require.False(t, diags.HasError(), "%v", diags)
			require.Equal(t, tt.wantNull, got.IsNull())
			if !tt.wantNull {
				require.True(t, got.Equal(tt.prior))
			}
		})
	}
}
