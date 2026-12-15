package worker_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/worker"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestWorkerDataSourceReadImmutableID(t *testing.T) {
	const accountID = "023e105f4ecef8ad9ca31a8372d0c353"
	const immutableID = "4dce9eecb9f34a03b1a1f25d30e0d47d"
	for _, tc := range []struct {
		name       string
		lookup     string
		workerName string
		filter     bool
	}{
		{name: "by name", lookup: "my-worker", workerName: "my-worker"},
		{name: "by ID", lookup: immutableID, workerName: "my-worker"},
		{name: "response name differs", lookup: "lookup-name", workerName: "returned-name"},
		{name: "by filter", lookup: immutableID, workerName: "my-worker", filter: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			var requests []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests = append(requests, r.Method+" "+r.URL.RequestURI())
				w.Header().Set("Content-Type", "application/json")
				switch {
				case tc.filter && r.Method == http.MethodGet && r.URL.Path == "/accounts/"+accountID+"/workers/workers":
					fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":[{"id":%q,"name":%q}],"result_info":{"page":1,"per_page":100,"total_count":1,"total_pages":1}}`, immutableID, tc.workerName)
				case r.Method == http.MethodGet && r.URL.Path == "/accounts/"+accountID+"/workers/workers/"+tc.lookup:
					// The returned identity is independent of the lookup name.
					fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q,"name":%q}}`, immutableID, tc.workerName)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(server.Close)

			d := worker.NewWorkerDataSource().(*worker.WorkerDataSource)
			configureResp := &datasource.ConfigureResponse{}
			d.Configure(ctx, datasource.ConfigureRequest{ProviderData: cloudflare.NewClient(
				option.WithBaseURL(server.URL),
				option.WithAPIToken("test-token"),
				option.WithMaxRetries(0),
			)}, configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure: %v", configureResp.Diagnostics)
			}

			schema := worker.DataSourceSchema(ctx)
			objectType := schema.Type().TerraformType(ctx).(tftypes.Object)
			attrs := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for name, typ := range objectType.AttributeTypes {
				attrs[name] = tftypes.NewValue(typ, nil)
			}
			attrs["account_id"] = tftypes.NewValue(tftypes.String, accountID)
			if tc.filter {
				filterType := objectType.AttributeTypes["filter"].(tftypes.Object)
				attrs["filter"] = tftypes.NewValue(filterType, map[string]tftypes.Value{
					"order":    tftypes.NewValue(tftypes.String, nil),
					"order_by": tftypes.NewValue(tftypes.String, nil),
				})
			} else {
				attrs["worker_id"] = tftypes.NewValue(tftypes.String, tc.lookup)
			}
			config := tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objectType, attrs)}
			resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
			d.Read(ctx, datasource.ReadRequest{Config: config}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read: %v", resp.Diagnostics)
			}

			for name, want := range map[string]string{
				"account_id":   accountID,
				"worker_id":    tc.lookup,
				"id":           tc.lookup,
				"immutable_id": immutableID,
				"name":         tc.workerName,
			} {
				var got types.String
				if diags := resp.State.GetAttribute(ctx, path.Root(name), &got); diags.HasError() {
					t.Errorf("get %s: %v", name, diags)
					continue
				}
				if !got.Equal(types.StringValue(want)) {
					t.Errorf("%s = %s, want %q", name, got, want)
				}
			}
			wantRequests := []string{"GET /accounts/" + accountID + "/workers/workers/" + tc.lookup}
			if tc.filter {
				wantRequests = append([]string{"GET /accounts/" + accountID + "/workers/workers"}, wantRequests...)
			}
			if !reflect.DeepEqual(requests, wantRequests) {
				t.Errorf("requests = %v, want %v", requests, wantRequests)
			}
		})
	}
}
