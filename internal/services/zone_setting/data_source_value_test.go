package zone_setting_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zone_setting"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const testZoneSettingZoneID = "023e105f4ecef8ad9ca31a8372d0c353"

// readZoneSettingDataSource runs the data source's Read against a server that
// returns body for GET /zones/{zone_id}/settings/{setting_id}, and returns the
// raw `value` attribute written to state.
func readZoneSettingDataSource(t *testing.T, settingID, body string) tftypes.Value {
	t.Helper()
	ctx := context.Background()

	wantPath := fmt.Sprintf("/zones/%s/settings/%s", testZoneSettingZoneID, settingID)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != wantPath {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)

	d, ok := zone_setting.NewZoneSettingDataSource().(*zone_setting.ZoneSettingDataSource)
	if !ok {
		t.Fatalf("NewZoneSettingDataSource returned %T, want *ZoneSettingDataSource", zone_setting.NewZoneSettingDataSource())
	}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(ctx, datasource.ConfigureRequest{
		ProviderData: cloudflare.NewClient(
			option.WithBaseURL(server.URL),
			option.WithAPIToken("test-token"),
			option.WithMaxRetries(0),
		),
	}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", configureResp.Diagnostics)
	}

	schema := zone_setting.DataSourceSchema(ctx)
	config := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)}
	if diags := config.SetAttribute(ctx, path.Root("zone_id"), types.StringValue(testZoneSettingZoneID)); diags.HasError() {
		t.Fatalf("set zone_id: %v", diags)
	}
	if diags := config.SetAttribute(ctx, path.Root("setting_id"), types.StringValue(settingID)); diags.HasError() {
		t.Fatalf("set setting_id: %v", diags)
	}

	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: config.Raw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read data source: %v", resp.Diagnostics)
	}

	raw, _, err := tftypes.WalkAttributePath(resp.State.Raw, tftypes.NewAttributePath().WithAttributeName("value"))
	if err != nil {
		t.Fatalf("walk to value: %v", err)
	}
	value, ok := raw.(tftypes.Value)
	if !ok {
		t.Fatalf("value is %T, want tftypes.Value", raw)
	}
	return value
}

func settingResponse(settingID, value string) string {
	return fmt.Sprintf(`{
		"success": true,
		"errors": [],
		"messages": [],
		"result": {
			"id": %q,
			"value": %s,
			"editable": true,
			"modified_on": "2026-11-02T15:04:05.123456Z"
		}
	}`, settingID, value)
}

// The data source must read every value shape the settings API returns, not
// only strings (GitHub #7457).
func TestZoneSettingDataSourceReadsNonStringValues(t *testing.T) {
	cases := []struct {
		settingID string
		json      string
		want      tftypes.Value
	}{
		{
			settingID: "ciphers",
			json:      `["ECDHE-RSA-AES128-GCM-SHA256","AES128-SHA"]`,
			want: tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, "ECDHE-RSA-AES128-GCM-SHA256"),
				tftypes.NewValue(tftypes.String, "AES128-SHA"),
			}),
		},
		{
			settingID: "browser_cache_ttl",
			json:      `14400`,
			want:      tftypes.NewValue(tftypes.Number, 14400),
		},
		{
			settingID: "security_header",
			json:      `{"strict_transport_security":{"enabled":true,"max_age":86400,"include_subdomains":true,"preload":false,"nosniff":true}}`,
			want: func() tftypes.Value {
				hstsType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
					"enabled":            tftypes.Bool,
					"max_age":            tftypes.Number,
					"include_subdomains": tftypes.Bool,
					"preload":            tftypes.Bool,
					"nosniff":            tftypes.Bool,
				}}
				return tftypes.NewValue(
					tftypes.Object{AttributeTypes: map[string]tftypes.Type{"strict_transport_security": hstsType}},
					map[string]tftypes.Value{
						"strict_transport_security": tftypes.NewValue(hstsType, map[string]tftypes.Value{
							"enabled":            tftypes.NewValue(tftypes.Bool, true),
							"max_age":            tftypes.NewValue(tftypes.Number, 86400),
							"include_subdomains": tftypes.NewValue(tftypes.Bool, true),
							"preload":            tftypes.NewValue(tftypes.Bool, false),
							"nosniff":            tftypes.NewValue(tftypes.Bool, true),
						}),
					},
				)
			}(),
		},
		{
			settingID: "ssl",
			json:      `"full"`,
			want:      tftypes.NewValue(tftypes.String, "full"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.settingID, func(t *testing.T) {
			got := readZoneSettingDataSource(t, tc.settingID, settingResponse(tc.settingID, tc.json))
			if !got.Equal(tc.want) {
				t.Errorf("value = %s, want %s", got, tc.want)
			}
		})
	}
}
