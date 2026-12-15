package zero_trust_device_subnet_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_device_subnet"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	subnetAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	subnetID        = "b70ff985-a4ef-4643-bbbc-4a0ed4fc8415"
)

// The API refuses to change the network of a WARP subnet (error 1090), so a
// new network must replace the subnet rather than update it in place.
func TestDeviceSubnetNetworkChangeRequiresReplace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := "/accounts/" + subnetAccountID + "/zerotrust/subnets/warp/" + subnetID
		if r.Method != http.MethodGet || r.URL.Path != path {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// UserFacingSubnet in tunnelstore: comment is a string, capacity is
		// omitted when unknown.
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q,"name":"lab","comment":"","network":"10.250.0.0/24","is_default_network":false,"created_at":"2026-10-20T10:00:00Z","deleted_at":null,"subnet_type":"warp"}}`, subnetID)
	}))
	defer server.Close()

	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	h := test_helpers.NewResourceProtocol(t, client, zero_trust_device_subnet.NewResource)
	prior := h.Import(subnetAccountID + "/" + subnetID)

	config := h.Config(map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, subnetAccountID),
		"name":       tftypes.NewValue(tftypes.String, "lab"),
		"network":    tftypes.NewValue(tftypes.String, "10.250.1.0/24"),
	})
	_, replace := h.Plan(prior, config)

	want := tftypes.NewAttributePath().WithAttributeName("network")
	for _, p := range replace {
		if p.Equal(want) {
			return
		}
	}
	t.Fatalf("a network change must replace the subnet; RequiresReplace = %v", replace)
}
