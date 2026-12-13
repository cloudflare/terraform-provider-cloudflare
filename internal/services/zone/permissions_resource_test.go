package zone_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zone"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestZoneResource_PermissionsResponseOrdering(t *testing.T) {
	ctx := context.Background()
	list := func(values ...string) customfield.List[types.String] {
		elements := make([]types.String, len(values))
		for i, value := range values {
			elements[i] = types.StringValue(value)
		}
		result, diags := customfield.NewList[types.String](ctx, elements)
		if diags.HasError() {
			t.Fatal(diags)
		}
		return result
	}
	for _, operation := range []string{"create", "update", "update-unknown", "read", "import"} {
		t.Run(operation, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method == http.MethodPost || req.Method == http.MethodPatch {
					var body map[string]any
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						t.Errorf("decode request: %v", err)
					}
					if _, exists := body["permissions"]; exists {
						t.Error("computed permissions must not be sent to the API")
					}
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{
					"success": true, "errors": []any{}, "messages": []any{},
					"result": map[string]any{"id": "zone-123", "name": "example.com", "permissions": []string{"b", "c", "a"}},
				})
			}))
			defer server.Close()
			r := newZoneResource(t, server.URL)
			prior := makeZoneState(t, ctx, types.StringValue("zone-123"))
			want := list("c", "a", "b")
			if diags := prior.SetAttribute(ctx, path.Root("permissions"), want); diags.HasError() {
				t.Fatal(diags)
			}
			var gotState tfsdk.State
			switch operation {
			case "create":
				// A new resource has unknown computed permissions, not an existing order.
				if diags := prior.SetAttribute(ctx, path.Root("permissions"), customfield.UnknownList[types.String](ctx)); diags.HasError() {
					t.Fatal(diags)
				}
				resp := &resource.CreateResponse{State: tfsdk.State{Schema: zone.ResourceSchema(ctx)}}
				r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: prior.Schema, Raw: prior.Raw}}, resp)
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				gotState, want = resp.State, list("a", "b", "c")
			case "update", "update-unknown":
				planned := prior
				if operation == "update-unknown" {
					if diags := planned.SetAttribute(ctx, path.Root("permissions"), customfield.UnknownList[types.String](ctx)); diags.HasError() {
						t.Fatal(diags)
					}
				}
				resp := &resource.UpdateResponse{State: prior}
				r.Update(ctx, resource.UpdateRequest{State: prior, Plan: tfsdk.Plan{Schema: planned.Schema, Raw: planned.Raw}}, resp)
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				gotState = resp.State
			case "read":
				resp := &resource.ReadResponse{State: prior}
				r.Read(ctx, resource.ReadRequest{State: prior}, resp)
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				gotState = resp.State
			case "import":
				resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: zone.ResourceSchema(ctx)}}
				r.ImportState(ctx, resource.ImportStateRequest{ID: "zone-123"}, resp)
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				gotState, want = resp.State, list("a", "b", "c")
			}
			var got customfield.List[types.String]
			if diags := gotState.GetAttribute(ctx, path.Root("permissions"), &got); diags.HasError() {
				t.Fatal(diags)
			}
			if !got.Equal(want) {
				t.Fatalf("permissions = %s, want %s", got, want)
			}
		})
	}
}
