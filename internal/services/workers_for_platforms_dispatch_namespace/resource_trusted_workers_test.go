package workers_for_platforms_dispatch_namespace_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/workers_for_platforms_dispatch_namespace"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testAccountID     = "023e105f4ecef8ad9ca31a8372d0c353"
	testNamespaceName = "websites"
	testNamespacePath = "/accounts/" + testAccountID + "/workers/dispatch/namespaces/" + testNamespaceName
)

type namespaceModel = workers_for_platforms_dispatch_namespace.WorkersForPlatformsDispatchNamespaceModel

// writeNamespaceResponse mirrors edgeworker-config-service's
// NewDispatchNamespaceResponse: trusted_workers is only present when true.
func writeNamespaceResponse(t *testing.T, w http.ResponseWriter, trusted bool) {
	t.Helper()
	result := map[string]any{
		"namespace_id":   "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
		"namespace_name": testNamespaceName,
		"script_count":   0,
		"created_on":     "2026-11-01T10:00:00Z",
		"created_by":     testAccountID,
		"modified_on":    "2026-11-02T10:00:00Z",
		"modified_by":    testAccountID,
	}
	if trusted {
		result["trusted_workers"] = true
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"success":  true,
		"errors":   []any{},
		"messages": []any{},
		"result":   result,
	}); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func decodeBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}
	body := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode request body %q: %v", raw, err)
		}
	}
	return body
}

func newNamespaceResource(t *testing.T, baseURL string) *workers_for_platforms_dispatch_namespace.WorkersForPlatformsDispatchNamespaceResource {
	t.Helper()
	r, ok := workers_for_platforms_dispatch_namespace.NewResource().(*workers_for_platforms_dispatch_namespace.WorkersForPlatformsDispatchNamespaceResource)
	if !ok {
		t.Fatalf("NewResource returned %T, want *WorkersForPlatformsDispatchNamespaceResource", workers_for_platforms_dispatch_namespace.NewResource())
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", resp.Diagnostics)
	}
	return r
}

func plannedNamespace(trusted types.Bool) namespaceModel {
	return namespaceModel{
		ID:             types.StringUnknown(),
		NamespaceName:  types.StringUnknown(),
		AccountID:      types.StringValue(testAccountID),
		Name:           types.StringValue(testNamespaceName),
		CreatedBy:      types.StringUnknown(),
		CreatedOn:      timetypes.NewRFC3339Unknown(),
		ModifiedBy:     types.StringUnknown(),
		ModifiedOn:     timetypes.NewRFC3339Unknown(),
		NamespaceID:    types.StringUnknown(),
		ScriptCount:    types.Int64Unknown(),
		TrustedWorkers: trusted,
	}
}

func storedNamespace(trusted types.Bool) namespaceModel {
	return namespaceModel{
		ID:             types.StringValue(testNamespaceName),
		NamespaceName:  types.StringValue(testNamespaceName),
		AccountID:      types.StringValue(testAccountID),
		Name:           types.StringValue(testNamespaceName),
		CreatedBy:      types.StringValue(testAccountID),
		CreatedOn:      timetypes.NewRFC3339ValueMust("2026-11-01T10:00:00Z"),
		ModifiedBy:     types.StringValue(testAccountID),
		ModifiedOn:     timetypes.NewRFC3339ValueMust("2026-11-02T10:00:00Z"),
		NamespaceID:    types.StringValue("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
		ScriptCount:    types.Int64Value(0),
		TrustedWorkers: trusted,
	}
}

func namespacePlan(t *testing.T, m namespaceModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: workers_for_platforms_dispatch_namespace.ResourceSchema(context.Background())}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("set plan: %v", diags)
	}
	return plan
}

func namespaceState(t *testing.T, m namespaceModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: workers_for_platforms_dispatch_namespace.ResourceSchema(context.Background())}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	return state
}

func trustedWorkersInState(t *testing.T, state tfsdk.State) types.Bool {
	t.Helper()
	var got namespaceModel
	if diags := state.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	return got.TrustedWorkers
}

func TestDispatchNamespaceTrustedWorkersIsConfigurable(t *testing.T) {
	attr, ok := workers_for_platforms_dispatch_namespace.ResourceSchema(context.Background()).Attributes["trusted_workers"].(schema.BoolAttribute)
	if !ok {
		t.Fatal("trusted_workers is not a bool attribute")
	}
	if !attr.Optional || !attr.Computed {
		t.Errorf("trusted_workers is Optional=%v Computed=%v, want both", attr.Optional, attr.Computed)
	}
}

func TestDispatchNamespaceCreateSendsTrustedWorkers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		planned types.Bool
		wantReq any
		want    bool
	}{
		{name: "true", planned: types.BoolValue(true), wantReq: true, want: true},
		{name: "false", planned: types.BoolValue(false), wantReq: false, want: false},
		{name: "unset", planned: types.BoolUnknown(), wantReq: nil, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/accounts/"+testAccountID+"/workers/dispatch/namespaces" {
					t.Errorf("got %s %s, want POST to the namespaces collection", r.Method, r.URL.Path)
				}
				body := decodeBody(t, r)
				if got := body["trusted_workers"]; got != tc.wantReq {
					t.Errorf("request trusted_workers = %#v, want %#v", got, tc.wantReq)
				}
				trusted, _ := body["trusted_workers"].(bool)
				writeNamespaceResponse(t, w, trusted)
			}))
			defer ts.Close()

			plan := namespacePlan(t, plannedNamespace(tc.planned))
			resp := &resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
			newNamespaceResource(t, ts.URL).Create(context.Background(), resource.CreateRequest{Plan: plan}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}
			if got := trustedWorkersInState(t, resp.State); !got.Equal(types.BoolValue(tc.want)) {
				t.Errorf("trusted_workers in state = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDispatchNamespaceUpdatePatchesTrustedWorkers(t *testing.T) {
	for _, tc := range []struct {
		name string
		from bool
		to   bool
	}{
		{name: "enable", from: false, to: true},
		{name: "disable", from: true, to: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != http.MethodPatch || r.URL.Path != testNamespacePath {
					t.Errorf("got %s %s, want PATCH %s", r.Method, r.URL.Path, testNamespacePath)
				}
				body := decodeBody(t, r)
				if got := body["trusted_workers"]; got != tc.to {
					t.Errorf("request trusted_workers = %#v, want %v", got, tc.to)
				}
				writeNamespaceResponse(t, w, tc.to)
			}))
			defer ts.Close()

			state := namespaceState(t, storedNamespace(types.BoolValue(tc.from)))
			planned := storedNamespace(types.BoolValue(tc.to))
			planned.ModifiedOn = timetypes.NewRFC3339Unknown()
			plan := namespacePlan(t, planned)
			resp := &resource.UpdateResponse{State: state}
			newNamespaceResource(t, ts.URL).Update(context.Background(), resource.UpdateRequest{Plan: plan, State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
			}
			if calls != 1 {
				t.Fatalf("Update made %d API calls, want 1", calls)
			}
			if got := trustedWorkersInState(t, resp.State); !got.Equal(types.BoolValue(tc.to)) {
				t.Errorf("trusted_workers in state = %v, want %v", got, tc.to)
			}
		})
	}
}

func TestDispatchNamespaceReadRefreshesTrustedWorkers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stored bool
		remote bool
	}{
		{name: "false stays false", stored: false, remote: false},
		{name: "true stays true", stored: true, remote: true},
		{name: "disabled outside terraform", stored: true, remote: false},
		{name: "enabled outside terraform", stored: false, remote: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != testNamespacePath {
					t.Errorf("got %s %s, want GET %s", r.Method, r.URL.Path, testNamespacePath)
				}
				writeNamespaceResponse(t, w, tc.remote)
			}))
			defer ts.Close()

			state := namespaceState(t, storedNamespace(types.BoolValue(tc.stored)))
			resp := &resource.ReadResponse{State: state}
			newNamespaceResource(t, ts.URL).Read(context.Background(), resource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
			}
			if got := trustedWorkersInState(t, resp.State); !got.Equal(types.BoolValue(tc.remote)) {
				t.Errorf("trusted_workers in state = %v, want %v", got, tc.remote)
			}
		})
	}
}

func TestDispatchNamespaceImportReadsUntrustedAsFalse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeNamespaceResponse(t, w, false)
	}))
	defer ts.Close()

	resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: workers_for_platforms_dispatch_namespace.ResourceSchema(context.Background())}}
	resp.State.Raw = namespaceState(t, namespaceModel{}).Raw
	newNamespaceResource(t, ts.URL).ImportState(context.Background(), resource.ImportStateRequest{ID: testAccountID + "/" + testNamespaceName}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState returned diagnostics: %v", resp.Diagnostics)
	}
	if got := trustedWorkersInState(t, resp.State); !got.Equal(types.BoolValue(false)) {
		t.Errorf("trusted_workers in state = %v, want false", got)
	}
}
