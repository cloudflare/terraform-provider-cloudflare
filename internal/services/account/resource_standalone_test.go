package account

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The accounts API never returns standalone. A standalone account has no
// parent organization.
const accountResponse = `{"result":{"id":"acc-1","name":"Example","type":"standard","created_on":"2026-11-19T10:00:00Z","settings":{"abuse_contact_email":null,"enforce_twofactor":false},"managed_by":{"parent_org_id":null,"parent_org_name":null,"root_org_id":null,"should_display_parent_orgs":false},"legacy_flags":{"enterprise_zone_quota":{"available":0,"current":0,"maximum":0}}},"success":true,"errors":[],"messages":[]}`

type recordedRequest struct {
	method         string
	idempotencyKey []string
	body           map[string]any
}

type fakeAccountsAPI struct {
	mu       sync.Mutex
	requests []recordedRequest
}

func (f *fakeAccountsAPI) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		raw, _ := io.ReadAll(req.Body)
		var body map[string]any
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("request body is not JSON: %v", err)
			}
		}
		f.mu.Lock()
		f.requests = append(f.requests, recordedRequest{
			method:         req.Method,
			idempotencyKey: req.Header.Values("Idempotency-Key"),
			body:           body,
		})
		f.mu.Unlock()

		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/accounts":
			// The service rejects standalone creation without exactly one key.
			if body["standalone"] == true && len(req.Header.Values("Idempotency-Key")) != 1 {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"success":false,"errors":[{"code":1001,"message":"Exactly one valid Idempotency-Key header is required"}],"messages":[],"result":null}`))
				return
			}
		case req.Method == http.MethodPut && req.URL.Path == "/accounts/acc-1":
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(accountResponse))
	}
}

func newTestAccountResource(t *testing.T) (*AccountResource, *fakeAccountsAPI) {
	t.Helper()
	api := &fakeAccountsAPI{}
	server := httptest.NewServer(api.handler(t))
	t.Cleanup(server.Close)
	return &AccountResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}, api
}

func accountModel(ctx context.Context, id types.String, standalone types.Bool) *AccountModel {
	return &AccountModel{
		ID:          id,
		Standalone:  standalone,
		Unit:        customfield.UnknownObject[AccountUnitModel](ctx),
		Name:        types.StringValue("Example"),
		Type:        types.StringUnknown(),
		ManagedBy:   customfield.UnknownObject[AccountManagedByModel](ctx),
		Settings:    customfield.UnknownObject[AccountSettingsModel](ctx),
		LegacyFlags: customfield.UnknownObject[AccountLegacyFlagsModel](ctx),
	}
}

func getStandalone(t *testing.T, ctx context.Context, state tfsdk.State) types.Bool {
	t.Helper()
	var got types.Bool
	if diags := state.GetAttribute(ctx, path.Root("standalone"), &got); diags.HasError() {
		t.Fatalf("get standalone: %v", diags)
	}
	return got
}

func TestCreateStandaloneSendsUniqueIdempotencyKey(t *testing.T) {
	t.Parallel()

	r, api := newTestAccountResource(t)
	ctx := context.Background()
	s := ResourceSchema(ctx)

	for range 2 {
		plan := tfsdk.Plan{Schema: s}
		if diags := plan.Set(ctx, accountModel(ctx, types.StringUnknown(), types.BoolValue(true))); diags.HasError() {
			t.Fatalf("set plan: %v", diags)
		}
		resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("create failed: %v", resp.Diagnostics)
		}
		// The planned value must come back, or Terraform reports an
		// inconsistent result after apply.
		if got := getStandalone(t, ctx, resp.State); !got.Equal(types.BoolValue(true)) {
			t.Errorf("standalone = %s after create, want true", got)
		}
	}

	if len(api.requests) != 2 {
		t.Fatalf("got %d requests, want 2", len(api.requests))
	}
	seen := map[string]bool{}
	for i, req := range api.requests {
		if req.body["standalone"] != true {
			t.Errorf("request %d: body standalone = %v, want true", i, req.body["standalone"])
		}
		if len(req.idempotencyKey) != 1 || req.idempotencyKey[0] == "" {
			t.Fatalf("request %d: Idempotency-Key = %q, want exactly one non-empty value", i, req.idempotencyKey)
		}
		if seen[req.idempotencyKey[0]] {
			t.Errorf("request %d reused Idempotency-Key %q", i, req.idempotencyKey[0])
		}
		seen[req.idempotencyKey[0]] = true
	}
}

func TestReadKeepsStandaloneFromState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	for _, prior := range []types.Bool{types.BoolValue(true), types.BoolNull()} {
		result, err := unmarshalCustom(ctx, []byte(accountResponse), accountModel(ctx, types.StringValue("acc-1"), prior))
		if err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !result.Standalone.Equal(prior) {
			t.Errorf("standalone = %s after refresh, want %s", result.Standalone, prior)
		}
	}
}

func TestUpdateDoesNotSendStandalone(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		state types.Bool
	}{
		{"after import", types.BoolNull()},
		{"after standalone create", types.BoolValue(true)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r, api := newTestAccountResource(t)
			ctx := context.Background()
			s := ResourceSchema(ctx)

			prior := accountModel(ctx, types.StringValue("acc-1"), tc.state)
			prior.Name = types.StringValue("Old name")
			prior.Type = types.StringValue("standard")
			state := tfsdk.State{Schema: s}
			if diags := state.Set(ctx, prior); diags.HasError() {
				t.Fatalf("set state: %v", diags)
			}
			planned := accountModel(ctx, types.StringValue("acc-1"), types.BoolValue(true))
			planned.Type = types.StringValue("standard")
			plan := tfsdk.Plan{Schema: s}
			if diags := plan.Set(ctx, planned); diags.HasError() {
				t.Fatalf("set plan: %v", diags)
			}

			resp := resource.UpdateResponse{State: state}
			r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("update failed: %v", resp.Diagnostics)
			}
			if got := getStandalone(t, ctx, resp.State); !got.Equal(types.BoolValue(true)) {
				t.Errorf("standalone = %s after update, want true", got)
			}
			if len(api.requests) != 1 {
				t.Fatalf("got %d requests, want 1", len(api.requests))
			}
			if _, ok := api.requests[0].body["standalone"]; ok {
				t.Errorf("update body has standalone, which the update endpoint doesn't take: %v", api.requests[0].body)
			}
		})
	}
}

func TestStandaloneReplacementSkipsImportedState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	s := ResourceSchema(ctx)
	attr, ok := s.Attributes["standalone"].(schema.BoolAttribute)
	if !ok {
		t.Fatalf("standalone is %T, want schema.BoolAttribute", s.Attributes["standalone"])
	}

	cases := []struct {
		name        string
		state       types.Bool
		parentOrg   string
		config      types.Bool
		wantReplace bool
		wantError   bool
	}{
		{"imported standalone, configured true", types.BoolNull(), "", types.BoolValue(true), false, false},
		{"imported, not configured", types.BoolNull(), "", types.BoolNull(), false, false},
		{"created standalone, unchanged", types.BoolValue(true), "", types.BoolValue(true), false, false},
		{"configured value changed", types.BoolValue(false), "", types.BoolValue(true), true, false},
		{"account in an organization, configured true", types.BoolNull(), "org-1", types.BoolValue(true), true, false},
		{"imported, configured false", types.BoolNull(), "", types.BoolValue(false), false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prior := accountModel(ctx, types.StringValue("acc-1"), tc.state)
			prior.Type = types.StringValue("standard")
			prior.LegacyFlags = customfield.NullObject[AccountLegacyFlagsModel](ctx)
			prior.Settings = customfield.NullObject[AccountSettingsModel](ctx)
			prior.Unit = customfield.NullObject[AccountUnitModel](ctx)
			prior.ManagedBy = customfield.NewObjectMust(ctx, &AccountManagedByModel{
				ParentOrgID:             types.StringNull(),
				ParentOrgName:           types.StringNull(),
				RootOrgID:               types.StringNull(),
				ShouldDisplayParentOrgs: types.BoolValue(false),
			})
			if tc.parentOrg != "" {
				prior.Unit = customfield.NewObjectMust(ctx, &AccountUnitModel{ID: types.StringValue(tc.parentOrg)})
				prior.ManagedBy = customfield.NewObjectMust(ctx, &AccountManagedByModel{
					ParentOrgID:             types.StringValue(tc.parentOrg),
					ParentOrgName:           types.StringValue("Org"),
					RootOrgID:               types.StringValue(tc.parentOrg),
					ShouldDisplayParentOrgs: types.BoolValue(true),
				})
			}
			state := tfsdk.State{Schema: s}
			if diags := state.Set(ctx, prior); diags.HasError() {
				t.Fatalf("set state: %v", diags)
			}
			planValue := tc.config
			if planValue.IsNull() {
				planValue = tc.state
			}
			planned := *prior
			planned.Standalone = planValue
			plan := tfsdk.Plan{Schema: s}
			if diags := plan.Set(ctx, &planned); diags.HasError() {
				t.Fatalf("set plan: %v", diags)
			}

			req := planmodifier.BoolRequest{
				Path:        path.Root("standalone"),
				ConfigValue: tc.config,
				PlanValue:   planValue,
				StateValue:  tc.state,
				Config:      tfsdk.Config{Schema: s, Raw: plan.Raw},
				Plan:        plan,
				State:       state,
			}
			resp := &planmodifier.BoolResponse{PlanValue: planValue}
			for _, m := range attr.PlanModifiers {
				m.PlanModifyBool(ctx, req, resp)
				req.PlanValue = resp.PlanValue
			}
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("error = %v, want %v: %v", got, tc.wantError, resp.Diagnostics)
			}
			if resp.RequiresReplace != tc.wantReplace {
				t.Errorf("RequiresReplace = %v, want %v", resp.RequiresReplace, tc.wantReplace)
			}
		})
	}
}
