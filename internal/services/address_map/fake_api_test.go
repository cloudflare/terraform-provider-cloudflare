package address_map

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	testAccountID = "acct"
	testMapID     = "map-1"
	testMapPath   = "/accounts/" + testAccountID + "/addressing/address_maps/" + testMapID
	zoneA         = "aaaa0000000000000000000000000000"
	zoneB         = "bbbb0000000000000000000000000000"
	zoneC         = "cccc0000000000000000000000000000"
)

type fakeMembership struct {
	Kind       string
	Identifier string
}

// fakeAddressMapAPI serves one address map the way addr-api does
// (cmd/addr-api/controllers/address_maps.go). GET returns apiFullAddressMap:
// ips as {ip, created_at} objects in canonical form, and memberships with
// can_delete and created_at. Both lists come back sorted, as the
// json_agg(DISTINCT ...) view returns them.
type fakeAddressMapAPI struct {
	t            *testing.T
	mu           sync.Mutex
	description  string
	enabled      bool
	canModifyIPs bool
	ips          []netip.Addr
	memberships  []fakeMembership
	requests     []string
	patchBodies  []string
	forbidden    string
}

func newFakeAddressMapAPI(t *testing.T, ips []string, memberships ...fakeMembership) *fakeAddressMapAPI {
	api := &fakeAddressMapAPI{t: t, description: "example BYOIP map", enabled: true, canModifyIPs: true, memberships: memberships}
	for _, ip := range ips {
		api.ips = append(api.ips, netip.MustParseAddr(ip))
	}
	return api
}

func (api *fakeAddressMapAPI) serve() (*httptest.Server, *cloudflare.Client) {
	server := httptest.NewServer(http.HandlerFunc(api.handle))
	api.t.Cleanup(server.Close)
	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("t"), option.WithMaxRetries(0))
	return server, client
}

func (api *fakeAddressMapAPI) handle(w http.ResponseWriter, req *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.requests = append(api.requests, req.Method+" "+req.URL.Path)
	if req.Method+" "+req.URL.Path == api.forbidden {
		api.renderError(w, http.StatusForbidden, 10000, "Authentication error")
		return
	}

	sub, item, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(req.URL.Path, testMapPath), "/"), "/")
	if !strings.HasPrefix(req.URL.Path, testMapPath) || (sub != "" && item == "") {
		api.unexpected(w, req)
		return
	}
	switch {
	case sub == "" && req.Method == http.MethodGet:
		api.render(w, http.StatusOK, api.fullMap())
	case sub == "" && req.Method == http.MethodPatch:
		api.patch(w, req)
	case sub == "" && req.Method == http.MethodDelete:
		// DeleteAddressMap: an enabled map can't be deleted.
		if api.enabled {
			api.renderError(w, http.StatusBadRequest, 1003, "cannot_delete_enabled_address_map")
			return
		}
		api.render(w, http.StatusOK, nil)
	case sub == "ips" && req.Method == http.MethodPut:
		api.addIP(w, item)
	case sub == "ips" && req.Method == http.MethodDelete:
		api.removeIP(w, item)
	case (sub == "zones" || sub == "accounts") && req.Method == http.MethodPut:
		api.addMembership(w, strings.TrimSuffix(sub, "s"), item)
	case (sub == "zones" || sub == "accounts") && req.Method == http.MethodDelete:
		api.removeMembership(w, strings.TrimSuffix(sub, "s"), item)
	default:
		api.unexpected(w, req)
	}
}

func (api *fakeAddressMapAPI) unexpected(w http.ResponseWriter, req *http.Request) {
	api.t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
	api.renderError(w, http.StatusNotFound, 1000, "not_found")
}

// PatchAddressMap decodes apiAddressMapPatchRequest with RejectUnknownMembers.
func (api *fakeAddressMapAPI) patch(w http.ResponseWriter, req *http.Request) {
	raw, _ := io.ReadAll(req.Body)
	api.patchBodies = append(api.patchBodies, string(raw))
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		api.renderError(w, http.StatusBadRequest, 1001, "invalid_json_body")
		return
	}
	for key, value := range body {
		switch key {
		case "description":
			_ = json.Unmarshal(value, &api.description)
		case "enabled":
			_ = json.Unmarshal(value, &api.enabled)
		case "default_sni":
		default:
			api.renderError(w, http.StatusBadRequest, 1001, "invalid_json_body")
			return
		}
	}
	m := api.fullMap()
	delete(m, "ips")
	delete(m, "memberships")
	api.render(w, http.StatusOK, m)
}

// AddIP: blocked when can_modify_ips is false, and 400 for an IP already on the map.
func (api *fakeAddressMapAPI) addIP(w http.ResponseWriter, raw string) {
	ip, err := netip.ParseAddr(raw)
	if err != nil {
		api.renderError(w, http.StatusBadRequest, 1001, "invalid_ip_address")
		return
	}
	if !api.canModifyIPs {
		api.renderError(w, http.StatusBadRequest, 1003, "cannot_modify_address_map_ips")
		return
	}
	if slices.Contains(api.ips, ip) {
		api.renderError(w, http.StatusBadRequest, 1003, "address_map_ip_exists")
		return
	}
	api.ips = append(api.ips, ip)
	api.render(w, http.StatusCreated, nil)
}

// RemoveIP: 404 for an IP not on the map, and the last IP can't go while
// memberships remain.
func (api *fakeAddressMapAPI) removeIP(w http.ResponseWriter, raw string) {
	ip, err := netip.ParseAddr(raw)
	if err != nil {
		api.renderError(w, http.StatusBadRequest, 1001, "invalid_ip_address")
		return
	}
	if !api.canModifyIPs {
		api.renderError(w, http.StatusBadRequest, 1003, "cannot_modify_address_map_ips")
		return
	}
	i := slices.Index(api.ips, ip)
	if i < 0 {
		api.renderError(w, http.StatusNotFound, 1000, "not_found")
		return
	}
	if len(api.ips) == 1 && len(api.memberships) > 0 {
		api.renderError(w, http.StatusBadRequest, 1001, "address_map_has_memberships")
		return
	}
	api.ips = slices.Delete(api.ips, i, i+1)
	api.render(w, http.StatusOK, nil)
}

// AddZoneMembership and AddAccountMembership: an upsert, refused on a map with no IPs.
func (api *fakeAddressMapAPI) addMembership(w http.ResponseWriter, kind, identifier string) {
	if len(api.ips) == 0 {
		api.renderError(w, http.StatusBadRequest, 1001, "address_map_has_no_ips")
		return
	}
	m := fakeMembership{kind, identifier}
	if !slices.Contains(api.memberships, m) {
		api.memberships = append(api.memberships, m)
	}
	api.render(w, http.StatusCreated, nil)
}

// RemoveZoneMembership and RemoveAccountMembership: 404 when absent.
func (api *fakeAddressMapAPI) removeMembership(w http.ResponseWriter, kind, identifier string) {
	i := slices.Index(api.memberships, fakeMembership{kind, identifier})
	if i < 0 {
		api.renderError(w, http.StatusNotFound, 1000, "not_found")
		return
	}
	api.memberships = slices.Delete(api.memberships, i, i+1)
	api.render(w, http.StatusOK, nil)
}

func (api *fakeAddressMapAPI) fullMap() map[string]any {
	ips := append([]netip.Addr(nil), api.ips...)
	sort.Slice(ips, func(i, j int) bool { return ips[i].Less(ips[j]) })
	ipObjects := make([]map[string]any, len(ips))
	for i, ip := range ips {
		ipObjects[i] = map[string]any{"created_at": "2025-01-01T00:00:00Z", "ip": ip.String()}
	}

	members := append([]fakeMembership(nil), api.memberships...)
	sort.Slice(members, func(i, j int) bool { return members[i].Identifier < members[j].Identifier })
	memberObjects := make([]map[string]any, len(members))
	for i, m := range members {
		memberObjects[i] = map[string]any{"created_at": "2025-01-01T00:00:00Z", "kind": m.Kind, "identifier": m.Identifier, "can_delete": true}
	}

	return map[string]any{
		"id":                 testMapID,
		"description":        api.description,
		"can_delete":         true,
		"can_modify_ips":     api.canModifyIPs,
		"default_sni":        nil,
		"edge_ip_validation": "none",
		"created_at":         "2025-01-01T00:00:00Z",
		"modified_at":        "2025-06-01T00:00:00Z",
		"enabled":            api.enabled,
		"ips":                ipObjects,
		"memberships":        memberObjects,
	}
}

func (api *fakeAddressMapAPI) render(w http.ResponseWriter, status int, result any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"result": result, "success": true, "errors": []any{}, "messages": []any{}})
}

func (api *fakeAddressMapAPI) renderError(w http.ResponseWriter, status, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"result": nil, "success": false, "messages": []any{},
		"errors": []any{map[string]any{"code": code, "message": message}},
	})
}

type testProvider struct{}

func (testProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (testProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}
func (testProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}
func (testProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewResource}
}
func (testProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }

func protoServer(t *testing.T) tfprotov6.ProviderServer {
	t.Helper()
	server, err := providerserver.NewProtocol6WithError(testProvider{})()
	if err != nil {
		t.Fatal(err)
	}
	return server
}
