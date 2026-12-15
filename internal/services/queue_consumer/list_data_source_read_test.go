package queue_consumer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const consumersListResponse = `{"success":true,"errors":[],"messages":[],"result":[
{"consumer_id":"c1","created_on":"2026-07-01T12:00:00.000000Z","queue_name":"q","type":"worker","script":"worker-a","settings":{}},
{"consumer_id":"c2","created_on":"2026-07-01T12:00:00.000000Z","queue_name":"q","type":"http_pull","settings":{}},
{"consumer_id":"c3","created_on":"2026-07-01T12:00:00.000000Z","queue_name":"q","type":"worker","script":"worker-c","settings":{}}]}`

// readConsumers runs the list data source Read against a fake API that
// returns consumersListResponse.
func readConsumers(t *testing.T, maxItems any) []QueueConsumersResultDataSourceModel {
	t.Helper()
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(consumersListResponse))
	}))
	t.Cleanup(server.Close)
	d := &QueueConsumersDataSource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}

	s := ListDataSourceSchema(ctx)
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type = %T, want tftypes.Object", s.Type().TerraformType(ctx))
	}
	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	vals["account_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	vals["queue_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	vals["max_items"] = tftypes.NewValue(tftypes.Number, maxItems)

	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, nil)}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: s, Raw: tftypes.NewValue(objType, vals)}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read: %v", resp.Diagnostics)
	}
	var data *QueueConsumersDataSourceModel
	if diags := resp.State.Get(ctx, &data); diags.HasError() {
		t.Fatal(diags)
	}
	items, diags := data.Result.AsStructSliceT(ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return items
}

func TestQueueConsumersDataSourceReadScriptName(t *testing.T) {
	for _, tc := range []struct {
		name     string
		maxItems any
		want     []string // "" means null
	}{
		{"all items", nil, []string{"worker-a", "", "worker-c"}},
		{"max_items below item count", 2, []string{"worker-a", ""}},
		{"max_items of one", 1, []string{"worker-a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := readConsumers(t, tc.maxItems)
			if len(items) != len(tc.want) {
				t.Fatalf("got %d items, want %d", len(items), len(tc.want))
			}
			for i, want := range tc.want {
				got := items[i].ScriptName
				if want == "" {
					if !got.IsNull() {
						t.Errorf("items[%d].script_name = %v, want null", i, got)
					}
					continue
				}
				if got.ValueString() != want {
					t.Errorf("items[%d].script_name = %q, want %q", i, got.ValueString(), want)
				}
			}
		})
	}
}
