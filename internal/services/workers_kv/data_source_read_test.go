package workers_kv

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// GET .../values/{key_name} returns the stored bytes as application/octet-stream,
// not JSON. The data source must return them as they are.
func TestDataSourceReadRawValue(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		value string
	}{
		{name: "not_json", value: "+151287"},
		{name: "plain_text", value: "Some Value"},
		{name: "json_object", value: `{"enabled": true, "count": 2}`},
		{name: "empty", value: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodGet || req.URL.EscapedPath() != "/accounts/test-account/storage/kv/namespaces/test-namespace/values/Paul%20Dejean" {
					t.Errorf("unexpected request: %s %s", req.Method, req.URL.EscapedPath())
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/octet-stream")
				w.Write([]byte(tc.value))
			}))
			defer server.Close()

			d := &WorkersKVDataSource{client: cloudflare.NewClient(
				option.WithBaseURL(server.URL),
				option.WithAPIToken("test-token"),
				option.WithMaxRetries(0),
			)}
			ctx := context.Background()
			schema := DataSourceSchema(ctx)

			config := tfsdk.State{Schema: schema}
			if diags := config.Set(ctx, &WorkersKVDataSourceModel{
				ID:          types.StringNull(),
				KeyName:     types.StringValue("Paul Dejean"),
				AccountID:   types.StringValue("test-account"),
				NamespaceID: types.StringValue("test-namespace"),
			}); diags.HasError() {
				t.Fatalf("set config: %v", diags)
			}

			resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
			d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: config.Raw}}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read failed: %v", resp.Diagnostics)
			}

			var got WorkersKVDataSourceModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatalf("decode state: %v", diags)
			}
			if got.Value.IsNull() || got.Value.ValueString() != tc.value {
				t.Errorf("value = %v, want %q", got.Value, tc.value)
			}
			if got.ID.ValueString() != "Paul Dejean" {
				t.Errorf("id = %v, want %q", got.ID, "Paul Dejean")
			}
		})
	}
}
