package zone_crawler_hints_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zone_crawler_hints"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const testZoneID = "023e105f4ecef8ad9ca31a8372d0c353"

// fakeAPI serves the two endpoints the package calls.
type fakeAPI struct {
	enabled bool
	// staleReads is how many reads after a write still return the old value.
	staleReads int
	// flags, when set, replaces the body of the read endpoint.
	flags string
	// writeStatus and writeError, when set, refuse writes.
	writeStatus int
	writeError  string

	pending *bool
	writes  []map[string]any
}

func (f *fakeAPI) client(t *testing.T) *cloudflare.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /zones/" + testZoneID + "/flags":
			if f.pending != nil {
				if f.staleReads == 0 {
					f.enabled, f.pending = *f.pending, nil
				} else {
					f.staleReads--
				}
			}
			if f.flags != "" {
				_, _ = w.Write([]byte(f.flags))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true, "errors": []any{}, "messages": []any{},
				"result": map[string]any{
					"cache":  map[string]any{"crawlhints_card": true, "crawlhints_enabled": f.enabled},
					"access": map[string]any{"access_ip_lists": false},
				},
			})
		case "POST /zones/" + testZoneID + "/flags/products/cache/changes":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
			}
			f.writes = append(f.writes, body)
			if f.writeStatus != 0 {
				w.WriteHeader(f.writeStatus)
				_, _ = w.Write([]byte(f.writeError))
				return
			}
			value, _ := body["value"].(bool)
			f.pending = &value
			_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":null}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}

func (f *fakeAPI) protocol(t *testing.T) *test_helpers.ResourceProtocol {
	t.Helper()
	return test_helpers.NewResourceProtocol(t, f.client(t), zone_crawler_hints.NewResource)
}

func config(h *test_helpers.ResourceProtocol, enabled bool) tftypes.Value {
	return h.Config(map[string]tftypes.Value{
		"zone_id": tftypes.NewValue(tftypes.String, testZoneID),
		"enabled": tftypes.NewValue(tftypes.Bool, enabled),
	})
}

func assertState(t *testing.T, state tftypes.Value, enabled bool) {
	t.Helper()
	want := map[string]tftypes.Value{
		"id":      tftypes.NewValue(tftypes.String, testZoneID),
		"zone_id": tftypes.NewValue(tftypes.String, testZoneID),
		"enabled": tftypes.NewValue(tftypes.Bool, enabled),
	}
	for name, v := range want {
		if got := test_helpers.Attr(t, state, name); !got.Equal(v) {
			t.Errorf("%s = %v, want %v", name, got, v)
		}
	}
}

func noDiagnostics(t *testing.T, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		t.Errorf("unexpected diagnostic: %s: %s", d.Summary, d.Detail)
	}
}

func TestZoneCrawlerHintsLifecycle(t *testing.T) {
	t.Cleanup(zone_crawler_hints.SetConfirmDelays(0, 0, 0))
	api := &fakeAPI{staleReads: 1}
	h := api.protocol(t)

	planned, _ := h.Plan(h.Null(), config(h, true))
	state, diags := h.Apply(h.Null(), planned, config(h, true))
	noDiagnostics(t, diags)
	assertState(t, state, true)
	assertState(t, h.Read(state), true)

	planned, replace := h.Plan(state, config(h, true))
	if !planned.Equal(state) || len(replace) > 0 {
		t.Errorf("an unchanged configuration plans a change: %v (replace %v)", planned, replace)
	}

	planned, replace = h.Plan(state, config(h, false))
	if len(replace) > 0 {
		t.Errorf("changing enabled replaces the resource: %v", replace)
	}
	state, diags = h.Apply(state, planned, config(h, false))
	noDiagnostics(t, diags)
	assertState(t, state, false)

	want := []map[string]any{
		{"feature": "crawlhints_enabled", "value": true},
		{"feature": "crawlhints_enabled", "value": false},
	}
	if !reflect.DeepEqual(api.writes, want) {
		t.Errorf("writes = %v, want %v", api.writes, want)
	}
}

func TestZoneCrawlerHintsReadDetectsDrift(t *testing.T) {
	api := &fakeAPI{enabled: true}
	h := api.protocol(t)
	state := h.Import(testZoneID)
	assertState(t, state, true)

	api.enabled = false
	assertState(t, h.Read(state), false)
}

func TestZoneCrawlerHintsDestroyKeepsTheSetting(t *testing.T) {
	api := &fakeAPI{enabled: true}
	h := api.protocol(t)

	_, diags := h.Apply(h.Import(testZoneID), h.Null(), h.Null())
	noDiagnostics(t, diags)
	if !api.enabled || len(api.writes) != 0 {
		t.Errorf("destroy changed the setting: enabled = %t, writes = %v", api.enabled, api.writes)
	}
}

func TestZoneCrawlerHintsWarnsWhenTheChangeDoesNotLand(t *testing.T) {
	t.Cleanup(zone_crawler_hints.SetConfirmDelays(0, 0))
	api := &fakeAPI{staleReads: 10}
	h := api.protocol(t)

	planned, _ := h.Plan(h.Null(), config(h, true))
	state, diags := h.Apply(h.Null(), planned, config(h, true))
	if len(diags) != 1 || diags[0].Severity != tfprotov6.DiagnosticSeverityWarning {
		t.Fatalf("diagnostics = %v, want one warning", diags)
	}
	assertState(t, state, true)
	assertState(t, h.Read(state), false)
}

func TestZoneCrawlerHintsWriteErrors(t *testing.T) {
	const hint = "may refuse API tokens"
	for name, tc := range map[string]struct {
		status   int
		body     string
		wantHint bool
	}{
		"authentication error": {http.StatusForbidden, `{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`, true},
		"token scheme refused": {http.StatusMethodNotAllowed, `{"success":false,"errors":[{"code":10405,"message":"Method not allowed for this authentication scheme"}]}`, true},
		"code without status":  {http.StatusBadRequest, `{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`, true},
		"unrelated error":      {http.StatusBadRequest, `{"success":false,"errors":[{"code":1001,"message":"Invalid request"}]}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{writeStatus: tc.status, writeError: tc.body}
			h := api.protocol(t)
			planned, _ := h.Plan(h.Null(), config(h, true))
			state, diags := h.Apply(h.Null(), planned, config(h, true))
			if len(diags) != 1 || diags[0].Severity != tfprotov6.DiagnosticSeverityError {
				t.Fatalf("diagnostics = %v, want one error", diags)
			}
			if got := strings.Contains(diags[0].Detail, hint); got != tc.wantHint {
				t.Errorf("mentions API tokens = %t, want %t: %s", got, tc.wantHint, diags[0].Detail)
			}
			if !state.IsNull() {
				t.Errorf("a refused create left state behind: %v", state)
			}
		})
	}
}

// A response without the flag must not read as "off".
func TestZoneCrawlerHintsMissingFlagIsAnError(t *testing.T) {
	api := &fakeAPI{flags: `{"success":true,"errors":[],"messages":[],"result":{"cache":{"crawlhints_card":true}}}`}
	_, resp := readDataSource(t, api)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error")
	}

	ctx := context.Background()
	r := zone_crawler_hints.NewResource().(resource.ResourceWithImportState)
	r.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: api.client(t)}, &resource.ConfigureResponse{})
	sch := zone_crawler_hints.ResourceSchema(ctx)
	imported := &resource.ImportStateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: testZoneID}, imported)
	if !imported.Diagnostics.HasError() {
		t.Error("import: expected an error")
	}
}

func TestZoneCrawlerHintsDataSource(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		data, resp := readDataSource(t, &fakeAPI{enabled: enabled})
		if resp.Diagnostics.HasError() {
			t.Fatalf("read: %v", resp.Diagnostics)
		}
		if data.Enabled.ValueBool() != enabled || data.Enabled.IsNull() || data.ID.ValueString() != testZoneID {
			t.Errorf("data source = %+v, want enabled = %t", data, enabled)
		}
	}
}

func readDataSource(t *testing.T, api *fakeAPI) (zone_crawler_hints.ZoneCrawlerHintsDataSourceModel, *datasource.ReadResponse) {
	t.Helper()
	ctx := context.Background()
	d := zone_crawler_hints.NewZoneCrawlerHintsDataSource().(datasource.DataSourceWithConfigure)
	d.Configure(ctx, datasource.ConfigureRequest{ProviderData: api.client(t)}, &datasource.ConfigureResponse{})

	sch := zone_crawler_hints.DataSourceSchema(ctx)
	typ := sch.Type().TerraformType(ctx)
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(typ, nil)}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sch, Raw: tftypes.NewValue(typ, map[string]tftypes.Value{
		"id":      tftypes.NewValue(tftypes.String, nil),
		"zone_id": tftypes.NewValue(tftypes.String, testZoneID),
		"enabled": tftypes.NewValue(tftypes.Bool, nil),
	})}}, resp)

	var data zone_crawler_hints.ZoneCrawlerHintsDataSourceModel
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Get(ctx, &data)...)
	}
	return data, resp
}
