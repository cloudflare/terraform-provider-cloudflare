package zero_trust_tunnel_warp_connector_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_tunnel_warp_connector"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	connectorAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	connectorID        = "f70ff985-a4ef-4643-bbbc-4a0ed4fc8415"
)

// metadataHA is how the fake GET and PATCH report the HA mode in metadata.
type metadataHA int

const (
	// metadataHAReported answers with {"ha": <mode>}, as tunnelstore's GET
	// does.
	metadataHAReported metadataHA = iota
	// metadataHAOmitted answers with an empty metadata object, to check that
	// a response without the key leaves ha alone.
	metadataHAOmitted
)

// fakeConnector is the connector the fake API serves. Tests change ha and
// metadata between calls to simulate a change made outside Terraform, such as
// a new ha_mode in the mesh configuration.
type fakeConnector struct {
	ha       bool
	metadata metadataHA
	// patches records each PATCH request body.
	patches []map[string]any
}

// fakeWARPConnectorAPI mirrors tunnelstore: POST takes ha as a create-time
// seed and answers with an empty metadata map, GET reports metadata.ha from
// the mesh configuration (or omits it, as conn.metadata says), and PATCH
// takes only name and tunnel_secret: a PATCH that sends ha fails the test.
func fakeWARPConnectorAPI(t *testing.T, conn *fakeConnector) *httptest.Server {
	tunnel := map[string]any{
		"id":                connectorID,
		"account_tag":       connectorAccountID,
		"name":              "example",
		"created_at":        "2026-10-20T10:00:00Z",
		"deleted_at":        nil,
		"connections":       []any{},
		"conns_active_at":   nil,
		"conns_inactive_at": nil,
		"tun_type":          "warp_connector",
		"status":            "inactive",
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		collection := "/accounts/" + connectorAccountID + "/warp_connector"
		result := map[string]any{}
		for k, v := range tunnel {
			result[k] = v
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == collection:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			conn.ha, _ = body["ha"].(bool)
			tunnel["name"] = body["name"]
			result["name"] = body["name"]
			result["metadata"] = map[string]any{}
		case r.Method == http.MethodPatch && r.URL.Path == collection+"/"+connectorID:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			conn.patches = append(conn.patches, body)
			if _, ok := body["ha"]; ok {
				t.Errorf("PATCH sends ha, which the API cannot change: %v", body)
			}
			if name, ok := body["name"]; ok {
				tunnel["name"] = name
				result["name"] = name
			}
			fallthrough
		case r.Method == http.MethodGet && r.URL.Path == collection+"/"+connectorID:
			switch conn.metadata {
			case metadataHAReported:
				result["metadata"] = map[string]any{"ha": conn.ha}
			case metadataHAOmitted:
				result["metadata"] = map[string]any{}
			default:
				t.Errorf("unknown metadata mode %d", conn.metadata)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":1002,"message":"Tunnel not found"}],"messages":[],"result":null}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
	}))
}

func newConnectorProtocol(t *testing.T, conn *fakeConnector) *test_helpers.ResourceProtocol {
	t.Helper()
	server := fakeWARPConnectorAPI(t, conn)
	t.Cleanup(server.Close)
	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	return test_helpers.NewResourceProtocol(t, client, zero_trust_tunnel_warp_connector.NewResource)
}

// connectorConfig is a configuration with ha set, or left out when ha is null.
func connectorConfig(h *test_helpers.ResourceProtocol, ha tftypes.Value) tftypes.Value {
	return h.Config(map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, connectorAccountID),
		"name":       tftypes.NewValue(tftypes.String, "example"),
		"ha":         ha,
	})
}

// createConnector plans and applies a create, and returns the new state.
func createConnector(t *testing.T, h *test_helpers.ResourceProtocol, config tftypes.Value) tftypes.Value {
	t.Helper()
	planned, _ := h.Plan(h.Null(), config)
	state, diags := h.Apply(h.Null(), planned, config)
	for _, d := range diags {
		t.Errorf("apply: %s: %s", d.Summary, d.Detail)
	}
	if t.Failed() {
		t.FailNow()
	}
	return state
}

var (
	haTrue  = tftypes.NewValue(tftypes.Bool, true)
	haFalse = tftypes.NewValue(tftypes.Bool, false)
	haUnset = tftypes.NewValue(tftypes.Bool, nil)
)

// Removing ha from the configuration of an HA connector must not plan
// ha = false: the API cannot change ha after creation, and the PATCH that the
// plan leads to fails with "Tunnel not found".
func TestWARPConnectorRemovingHAPlansNoChange(t *testing.T) {
	h := newConnectorProtocol(t, &fakeConnector{ha: true})
	prior := h.Import(connectorAccountID + "/" + connectorID)
	if got := test_helpers.Attr(t, prior, "ha"); !got.Equal(haTrue) {
		t.Fatalf("imported ha = %v, want true", got)
	}

	planned, replace := h.Plan(prior, connectorConfig(h, haUnset))
	if !planned.Equal(prior) || len(replace) > 0 {
		t.Errorf("removing ha plans a change (replace %v):\n got: %v\nwant: %v", replace, planned, prior)
	}
}

// A connector created without ha is not HA, as the API defaults ha to false.
func TestWARPConnectorCreateWithoutHA(t *testing.T) {
	h := newConnectorProtocol(t, &fakeConnector{})
	config := connectorConfig(h, haUnset)
	state := createConnector(t, h, config)
	if got := test_helpers.Attr(t, state, "ha"); !got.Equal(haFalse) {
		t.Errorf("ha = %v, want false", got)
	}
	if again, replace := h.Plan(state, config); !again.Equal(state) || len(replace) > 0 {
		t.Errorf("plan after create is not empty (replace %v):\n got: %v\nwant: %v", replace, again, state)
	}
}

// A refresh takes ha from metadata.ha when it differs from the state. The HA
// mode can change outside Terraform, and a stale ha in state otherwise sticks:
// GitHub #7419 recorded ha = false for a connector that GET reported as HA,
// and writing ha = true back then planned a replacement.
func TestWARPConnectorRefreshTakesChangedHAFromMetadata(t *testing.T) {
	cases := []struct {
		name      string
		createHA  tftypes.Value
		remoteHA  bool
		config    tftypes.Value
		replaceHA bool
	}{
		{
			name:     "stale false, configured true",
			createHA: haUnset,
			remoteHA: true,
			config:   haTrue,
		},
		{
			name:     "stale false, unconfigured",
			createHA: haUnset,
			remoteHA: true,
			config:   haUnset,
		},
		{
			// ha is RequiresReplaceIfConfigured, so a configured ha that the
			// API no longer reports replaces the connector.
			name:      "stale true, configured true",
			createHA:  haTrue,
			remoteHA:  false,
			config:    haTrue,
			replaceHA: true,
		},
		{
			name:      "stale false, configured false",
			createHA:  haFalse,
			remoteHA:  true,
			config:    haFalse,
			replaceHA: true,
		},
		{
			name:     "stale true, unconfigured",
			createHA: haTrue,
			remoteHA: false,
			config:   haUnset,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &fakeConnector{}
			h := newConnectorProtocol(t, conn)
			state := createConnector(t, h, connectorConfig(h, tc.createHA))

			conn.ha = tc.remoteHA
			refreshed := h.Read(state)
			want := tftypes.NewValue(tftypes.Bool, tc.remoteHA)
			if got := test_helpers.Attr(t, refreshed, "ha"); !got.Equal(want) {
				t.Fatalf("refreshed ha = %v, want %v from metadata.ha", got, want)
			}

			planned, replace := h.Plan(refreshed, connectorConfig(h, tc.config))
			if tc.replaceHA {
				if !onlyReplacesOn(replace, "ha") {
					t.Errorf("plan replaces on %v, want only ha", replace)
				}
				if got := test_helpers.Attr(t, planned, "ha"); !got.Equal(tc.config) {
					t.Errorf("planned ha = %v, want %v from config", got, tc.config)
				}
				return
			}
			if !planned.Equal(refreshed) || len(replace) > 0 {
				t.Errorf("plan after refresh is not empty (replace %v):\n got: %v\nwant: %v", replace, planned, refreshed)
			}
		})
	}
}

// A refresh whose metadata has no ha key keeps ha from state: an absent key
// says nothing about the connector, as the Create response shows.
func TestWARPConnectorRefreshWithoutMetadataHAKeepsState(t *testing.T) {
	for name, ha := range map[string]tftypes.Value{"ha=true": haTrue, "ha=false": haFalse} {
		t.Run(name, func(t *testing.T) {
			conn := &fakeConnector{}
			h := newConnectorProtocol(t, conn)
			config := connectorConfig(h, ha)
			state := createConnector(t, h, config)

			conn.ha = !conn.ha
			conn.metadata = metadataHAOmitted
			refreshed := h.Read(state)
			if got := test_helpers.Attr(t, refreshed, "ha"); !got.Equal(ha) {
				t.Fatalf("refreshed ha = %v, want %v from state", got, ha)
			}
			if planned, replace := h.Plan(refreshed, config); !planned.Equal(refreshed) || len(replace) > 0 {
				t.Errorf("plan after refresh is not empty (replace %v):\n got: %v\nwant: %v", replace, planned, refreshed)
			}
		})
	}
}

// A refresh whose metadata.ha matches the state changes nothing.
func TestWARPConnectorRefreshMatchingHAPlansNoChange(t *testing.T) {
	for name, ha := range map[string]tftypes.Value{"ha=true": haTrue, "ha=false": haFalse} {
		t.Run(name, func(t *testing.T) {
			h := newConnectorProtocol(t, &fakeConnector{})
			config := connectorConfig(h, ha)
			state := createConnector(t, h, config)

			refreshed := h.Read(state)
			if got := test_helpers.Attr(t, refreshed, "ha"); !got.Equal(ha) {
				t.Fatalf("refreshed ha = %v, want %v", got, ha)
			}
			if planned, replace := h.Plan(refreshed, config); !planned.Equal(refreshed) || len(replace) > 0 {
				t.Errorf("plan after refresh is not empty (replace %v):\n got: %v\nwant: %v", replace, planned, refreshed)
			}
		})
	}
}

// A rename after a refresh that changed ha updates in place, leaves ha out of
// the PATCH, and keeps the refreshed ha.
func TestWARPConnectorUpdateKeepsRefreshedHA(t *testing.T) {
	conn := &fakeConnector{}
	h := newConnectorProtocol(t, conn)
	state := createConnector(t, h, connectorConfig(h, haUnset))

	conn.ha = true
	refreshed := h.Read(state)
	renamed := h.Config(map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, connectorAccountID),
		"name":       tftypes.NewValue(tftypes.String, "renamed"),
	})
	planned, replace := h.Plan(refreshed, renamed)
	if len(replace) > 0 {
		t.Fatalf("rename plans a replacement on %v", replace)
	}
	updated, diags := h.Apply(refreshed, planned, renamed)
	for _, d := range diags {
		t.Errorf("apply: %s: %s", d.Summary, d.Detail)
	}
	if t.Failed() {
		return
	}
	if len(conn.patches) != 1 {
		t.Fatalf("got %d PATCH requests, want 1", len(conn.patches))
	}
	if got := test_helpers.Attr(t, updated, "ha"); !got.Equal(haTrue) {
		t.Errorf("ha after update = %v, want true", got)
	}
	final := h.Read(updated)
	if again, replace := h.Plan(final, renamed); !again.Equal(final) || len(replace) > 0 {
		t.Errorf("plan after update is not empty (replace %v):\n got: %v\nwant: %v", replace, again, final)
	}
}

// onlyReplacesOn reports whether paths is exactly the one top-level attribute.
func onlyReplacesOn(paths []*tftypes.AttributePath, attr string) bool {
	return len(paths) == 1 && paths[0].Equal(tftypes.NewAttributePath().WithAttributeName(attr))
}
