package workers_script_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/workers_script"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRead_ContentResponse(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "JavaScript", status: http.StatusOK, body: readTestServiceWorkerJS},
		{name: "assets only", status: http.StatusNoContent},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case fmt.Sprintf("/accounts/%s/workers/services/%s", readTestAccountID, readTestScriptName):
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q,"default_environment":{"environment":"production","script":{"id":%q}}}}`, readTestScriptName, readTestScriptName)
				case fmt.Sprintf("/accounts/%s/workers/scripts/%s/settings", readTestAccountID, readTestScriptName):
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"success":true,"errors":[],"messages":[],"result":{"compatibility_date":"2024-01-01","placement":{}}}`)
				case fmt.Sprintf("/accounts/%s/workers/scripts/%s/content/v2", readTestAccountID, readTestScriptName):
					if tt.status == http.StatusOK {
						w.Header().Set("Content-Type", "application/javascript")
					}
					w.WriteHeader(tt.status)
					if tt.body != "" {
						fmt.Fprint(w, tt.body)
					}
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()

			ctx := context.Background()
			state := makeWorkersScriptState(t, ctx, map[string]tftypes.Value{
				"content": tftypes.NewValue(tftypes.String, "stale content"),
			})
			r := newWorkersScriptResource(t, server.URL)
			resp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read failed: %v", resp.Diagnostics)
			}

			var result workers_script.WorkersScriptModel
			if diags := resp.State.Get(ctx, &result); diags.HasError() {
				t.Fatalf("failed to get state: %v", diags)
			}
			if tt.status == http.StatusNoContent {
				if !result.Content.IsNull() {
					t.Fatalf("content = %q, want null", result.Content.ValueString())
				}
			} else if result.Content.IsNull() || result.Content.ValueString() != tt.body {
				t.Fatalf("content = %v, want %q", result.Content, tt.body)
			}
		})
	}
}
