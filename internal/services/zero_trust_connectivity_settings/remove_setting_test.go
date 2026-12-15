package zero_trust_connectivity_settings_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_connectivity_settings"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const settingsAccountID = "023e105f4ecef8ad9ca31a8372d0c353"

// The API's PATCH body takes Option<bool> fields: null leaves a setting
// unchanged, and a body that changes nothing fails with an empty changeset
// (500). GET always returns both settings.
func TestConnectivitySettingsRemovingASettingLeavesItUnmanaged(t *testing.T) {
	settings := map[string]any{"icmp_proxy_enabled": false, "offramp_warp_enabled": true}
	var patches []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/accounts/"+settingsAccountID+"/zerotrust/connectivity_settings" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
		case http.MethodPatch:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			patches = append(patches, body)
			changed := false
			for _, k := range []string{"icmp_proxy_enabled", "offramp_warp_enabled"} {
				if v, ok := body[k]; ok && v != nil {
					settings[k] = v
					changed = true
				}
			}
			if !changed {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":1000,"message":"Internal server error"}],"messages":[],"result":null}`))
				return
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": settings})
	}))
	defer server.Close()

	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	h := test_helpers.NewResourceProtocol(t, client, zero_trust_connectivity_settings.NewResource)
	prior := h.Import(settingsAccountID)

	// offramp_warp_enabled removed from the configuration.
	config := h.Config(map[string]tftypes.Value{
		"account_id":         tftypes.NewValue(tftypes.String, settingsAccountID),
		"icmp_proxy_enabled": tftypes.NewValue(tftypes.Bool, false),
	})
	planned, _ := h.Plan(prior, config)
	if !planned.Equal(prior) {
		t.Errorf("removing offramp_warp_enabled plans a change:\n got: %v\nwant: %v", planned, prior)
		if _, diags := h.Apply(prior, planned, config); len(diags) > 0 {
			t.Errorf("apply: %s: %s (PATCH bodies %v)", diags[0].Summary, diags[0].Detail, patches)
		}
		return
	}

	// A change to the other setting sends only that setting.
	config = h.Config(map[string]tftypes.Value{
		"account_id":         tftypes.NewValue(tftypes.String, settingsAccountID),
		"icmp_proxy_enabled": tftypes.NewValue(tftypes.Bool, true),
	})
	planned, _ = h.Plan(prior, config)
	state, diags := h.Apply(prior, planned, config)
	for _, d := range diags {
		t.Errorf("apply: %s: %s", d.Summary, d.Detail)
	}
	if t.Failed() {
		return
	}
	if len(patches) != 1 || len(patches[0]) != 1 || patches[0]["icmp_proxy_enabled"] != true {
		t.Errorf(`PATCH bodies = %v, want one {"icmp_proxy_enabled":true}`, patches)
	}
	if got := test_helpers.Attr(t, state, "offramp_warp_enabled"); !got.Equal(tftypes.NewValue(tftypes.Bool, true)) {
		t.Errorf("offramp_warp_enabled = %v, want true", got)
	}
}
