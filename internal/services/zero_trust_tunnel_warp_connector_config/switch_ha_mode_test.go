package zero_trust_tunnel_warp_connector_config_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_tunnel_warp_connector_config"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	meshAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	meshTunnelID  = "f70ff985-a4ef-4643-bbbc-4a0ed4fc8415"
)

// fakeMeshConfigurationAPI mirrors tunnelstore's PUT validation: the config
// of each ha_mode is a serde struct with deny_unknown_fields, so a key of
// another mode is refused even when its value is null, and none and disabled
// take only a null or empty config. Responses flatten the active row:
// {"ha_mode":"local","config":{"vips":[...]}}, with no config for none and
// disabled.
func fakeMeshConfigurationAPI(t *testing.T, active map[string]any, puts *[]map[string]any) *httptest.Server {
	version := 1
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/accounts/"+meshAccountID+"/warp_connector/"+meshTunnelID+"/configurations" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
		case http.MethodPut:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			*puts = append(*puts, body)
			mode, _ := body["ha_mode"].(string)
			config, _ := body["config"].(map[string]any)
			if msg := validateMeshConfig(mode, body["config"], config); msg != "" {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"success":false,"errors":[{"code":1056,"message":"Bad Configuration: %s"}],"messages":[],"result":null}`, msg)
				return
			}
			version++
			delete(active, "config")
			active["ha_mode"] = mode
			if mode == "aws" || mode == "local" {
				active["config"] = config
			}
			active["configuration_version"] = version
			active["updated_at"] = "2026-11-06T10:00:00Z"
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": active})
	}))
}

func validateMeshConfig(mode string, raw any, config map[string]any) string {
	allowed := map[string][]string{"aws": {"fnr_id"}, "local": {"vips", "vips_previous"}}
	switch mode {
	case "none", "disabled":
		if raw != nil && len(config) > 0 {
			return "ha_mode=" + mode + " does not accept a configuration payload"
		}
		return ""
	case "aws", "local":
		for k := range config {
			ok := false
			for _, a := range allowed[mode] {
				ok = ok || k == a
			}
			if !ok {
				return fmt.Sprintf("invalid %s configuration: unknown field `%s`", mode, k)
			}
		}
		if mode == "aws" && config["fnr_id"] == nil {
			return "invalid aws configuration: missing field `fnr_id`"
		}
		if mode == "local" && config["vips"] == nil {
			return "invalid local configuration: missing field `vips`"
		}
		return ""
	}
	return "unknown ha_mode " + mode
}

func TestWARPConnectorConfigSwitchHAMode(t *testing.T) {
	for _, tt := range []struct {
		name   string
		from   map[string]any
		mode   string
		config func(t *testing.T, typ tftypes.Type) tftypes.Value
		// want is the PUT body, when only one form is right.
		want map[string]any
	}{
		{
			name: "local to aws",
			from: map[string]any{"ha_mode": "local", "config": map[string]any{"vips": []any{map[string]any{"address": "10.0.0.10"}}}},
			mode: "aws",
			config: func(t *testing.T, typ tftypes.Type) tftypes.Value {
				return meshConfigValue(t, typ, tftypes.NewValue(tftypes.String, "eni-0123456789abcdef0"), nil)
			},
			want: map[string]any{"ha_mode": "aws", "config": map[string]any{"fnr_id": "eni-0123456789abcdef0"}},
		},
		{
			name: "aws to local",
			from: map[string]any{"ha_mode": "aws", "config": map[string]any{"fnr_id": "eni-0123456789abcdef0"}},
			mode: "local",
			config: func(t *testing.T, typ tftypes.Type) tftypes.Value {
				return meshConfigValue(t, typ, tftypes.NewValue(tftypes.String, nil), []string{"10.0.0.10"})
			},
			want: map[string]any{"ha_mode": "local", "config": map[string]any{"vips": []any{map[string]any{"address": "10.0.0.10"}}}},
		},
		{
			name:   "aws to disabled",
			from:   map[string]any{"ha_mode": "aws", "config": map[string]any{"fnr_id": "eni-0123456789abcdef0"}},
			mode:   "disabled",
			config: func(_ *testing.T, typ tftypes.Type) tftypes.Value { return tftypes.NewValue(typ, nil) },
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			active := map[string]any{
				"tunnel_id":             meshTunnelID,
				"configuration_version": 1,
				"created_at":            "2026-10-20T10:00:00Z",
				"updated_at":            nil,
			}
			for k, v := range tt.from {
				active[k] = v
			}
			var puts []map[string]any
			server := fakeMeshConfigurationAPI(t, active, &puts)
			defer server.Close()

			client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
			h := test_helpers.NewResourceProtocol(t, client, zero_trust_tunnel_warp_connector_config.NewResource)
			prior := h.Import(meshAccountID + "/" + meshTunnelID)

			config := h.Config(map[string]tftypes.Value{
				"account_id": tftypes.NewValue(tftypes.String, meshAccountID),
				"tunnel_id":  tftypes.NewValue(tftypes.String, meshTunnelID),
				"ha_mode":    tftypes.NewValue(tftypes.String, tt.mode),
				"config":     tt.config(t, test_helpers.Attr(t, prior, "config").Type()),
			})
			planned, _ := h.Plan(prior, config)
			state, diags := h.Apply(prior, planned, config)
			for _, d := range diags {
				t.Errorf("apply: %s: %s (PUT bodies %v)", d.Summary, d.Detail, puts)
			}
			if t.Failed() {
				return
			}
			if tt.want != nil {
				got, _ := json.Marshal(puts[len(puts)-1])
				want, _ := json.Marshal(tt.want)
				if string(got) != string(want) {
					t.Errorf("PUT body = %s, want %s", got, want)
				}
			}
			if again, _ := h.Plan(state, config); !again.Equal(state) {
				t.Errorf("plan after apply is not empty:\n got: %v\nwant: %v", again, state)
			}
		})
	}
}

func meshConfigValue(t *testing.T, typ tftypes.Type, fnrID tftypes.Value, vips []string) tftypes.Value {
	t.Helper()
	obj, ok := typ.(tftypes.Object)
	if !ok {
		t.Fatalf("config type is %T, want tftypes.Object", typ)
	}
	listType, ok := obj.AttributeTypes["vips"].(tftypes.List)
	if !ok {
		t.Fatalf("config.vips type is %T, want tftypes.List", obj.AttributeTypes["vips"])
	}
	vipValue := tftypes.NewValue(listType, nil)
	if vips != nil {
		var elems []tftypes.Value
		for _, v := range vips {
			elems = append(elems, tftypes.NewValue(listType.ElementType, map[string]tftypes.Value{
				"address": tftypes.NewValue(tftypes.String, v),
			}))
		}
		vipValue = tftypes.NewValue(listType, elems)
	}
	return tftypes.NewValue(typ, map[string]tftypes.Value{
		"fnr_id":        fnrID,
		"vips":          vipValue,
		"vips_previous": tftypes.NewValue(obj.AttributeTypes["vips_previous"], nil),
	})
}
