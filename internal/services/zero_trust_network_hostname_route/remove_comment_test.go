package zero_trust_network_hostname_route_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_network_hostname_route"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	routeAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	routeID        = "ed35569b41ce4d1facfe683550f54086"
	routeTunnelID  = "f70ff985-a4ef-4643-bbbc-4a0ed4fc8415"
)

// fakeHostnameRouteAPI mirrors tunnelstore's PATCH handler: every field of
// PatchHostnameRouteBody is an Option, so null means "leave unchanged", and a
// body that changes nothing fails with an empty changeset (500).
func fakeHostnameRouteAPI(t *testing.T, comment any, patches *[]map[string]any) *httptest.Server {
	route := map[string]any{
		"id":         routeID,
		"hostname":   "app.internal.example",
		"tunnel_id":  routeTunnelID,
		"tun_type":   "cfd_tunnel",
		"comment":    comment,
		"created_at": "2026-10-20T10:00:00Z",
		"deleted_at": nil,
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := "/accounts/" + routeAccountID + "/zerotrust/routes/hostname/" + routeID
		if r.URL.Path != path {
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
			*patches = append(*patches, body)
			changed := false
			for _, k := range []string{"hostname", "tunnel_id", "comment"} {
				if v, ok := body[k]; ok && v != nil {
					route[k] = v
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
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": route})
	}))
}

func TestHostnameRouteRemovingCommentClearsIt(t *testing.T) {
	var patches []map[string]any
	server := fakeHostnameRouteAPI(t, "example", &patches)
	defer server.Close()

	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	h := test_helpers.NewResourceProtocol(t, client, zero_trust_network_hostname_route.NewResource)
	prior := h.Import(routeAccountID + "/" + routeID)

	config := h.Config(map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, routeAccountID),
		"hostname":   tftypes.NewValue(tftypes.String, "app.internal.example"),
		"tunnel_id":  tftypes.NewValue(tftypes.String, routeTunnelID),
	})
	planned, _ := h.Plan(prior, config)
	if want := tftypes.NewValue(tftypes.String, ""); !test_helpers.Attr(t, planned, "comment").Equal(want) {
		t.Errorf("planned comment = %v, want %v", test_helpers.Attr(t, planned, "comment"), want)
	}

	state, diags := h.Apply(prior, planned, config)
	for _, d := range diags {
		t.Errorf("apply: %s: %s", d.Summary, d.Detail)
	}
	if t.Failed() {
		return
	}
	if len(patches) != 1 || len(patches[0]) != 1 || patches[0]["comment"] != "" {
		t.Errorf(`PATCH bodies = %v, want one {"comment":""}`, patches)
	}

	again, _ := h.Plan(state, config)
	if !again.Equal(state) {
		t.Errorf("plan after apply is not empty:\n got: %v\nwant: %v", again, state)
	}
}

// A route created without a comment reads back as null. Leaving comment out
// of the configuration plans the default, which the API accepts.
func TestHostnameRouteNullCommentPlansDefault(t *testing.T) {
	var patches []map[string]any
	server := fakeHostnameRouteAPI(t, nil, &patches)
	defer server.Close()

	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	h := test_helpers.NewResourceProtocol(t, client, zero_trust_network_hostname_route.NewResource)
	prior := h.Import(routeAccountID + "/" + routeID)

	config := h.Config(map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, routeAccountID),
		"hostname":   tftypes.NewValue(tftypes.String, "app.internal.example"),
		"tunnel_id":  tftypes.NewValue(tftypes.String, routeTunnelID),
	})
	planned, _ := h.Plan(prior, config)
	if planned.Equal(prior) {
		return
	}
	state, diags := h.Apply(prior, planned, config)
	for _, d := range diags {
		t.Errorf("apply: %s: %s", d.Summary, d.Detail)
	}
	if t.Failed() {
		return
	}
	if again, _ := h.Plan(state, config); !again.Equal(state) {
		t.Errorf("plan after apply is not empty:\n got: %v\nwant: %v", again, state)
	}
}
