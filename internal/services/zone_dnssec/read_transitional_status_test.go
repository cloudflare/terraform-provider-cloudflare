package zone_dnssec

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The DNSSEC GET response reports "pending" until the DS record is published
// at the parent zone, and "pending-disabled" while DNSSEC is being turned off.
const dnssecGetResponseFormat = `{"result":{"algorithm":"13","digest":"abc","digest_algorithm":"SHA256","digest_type":"2","dnssec_multi_signer":false,"dnssec_presigned":false,"dnssec_use_nsec3":false,"ds":"example.com. 3600 IN DS 2371 13 2 abc","flags":257,"key_tag":2371,"key_type":"ECDSAP256SHA256","modified_on":"2026-11-13T10:00:00Z","public_key":"pk","status":%q},"success":true,"errors":[],"messages":[]}`

func newDNSSECTestServer(t *testing.T, apiStatus string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/zones/test-zone/dnssec" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, dnssecGetResponseFormat, apiStatus)
	}))
}

func TestReadKeepsConfiguredStatusDuringTransition(t *testing.T) {
	t.Parallel()

	null := types.StringNull()
	cases := []struct {
		name      string
		prior     types.String
		apiStatus string
		want      types.String
	}{
		{"active while pending", types.StringValue("active"), "pending", types.StringValue("active")},
		{"disabled while pending-disabled", types.StringValue("disabled"), "pending-disabled", types.StringValue("disabled")},
		{"active with mixed-case config while pending", types.StringValue("Active"), "pending", types.StringValue("Active")},
		{"active settles to active", types.StringValue("active"), "active", types.StringValue("active")},
		{"active drifted to disabled", types.StringValue("active"), "disabled", types.StringValue("disabled")},
		{"active drifted to pending-disabled", types.StringValue("active"), "pending-disabled", types.StringValue("pending-disabled")},
		{"disabled drifted to pending", types.StringValue("disabled"), "pending", types.StringValue("pending")},
		{"active with API error", types.StringValue("active"), "error", types.StringValue("error")},
		{"unset status while pending", null, "pending", types.StringValue("pending")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := newDNSSECTestServer(t, tc.apiStatus)
			defer server.Close()

			r := &ZoneDNSSECResource{client: cloudflare.NewClient(
				option.WithBaseURL(server.URL),
				option.WithAPIToken("test-token"),
				option.WithMaxRetries(0),
			)}
			ctx := context.Background()
			prior := tfsdk.State{Schema: ResourceSchema(ctx)}
			if diags := prior.Set(ctx, &ZoneDNSSECModel{
				ID:     types.StringValue("test-zone"),
				ZoneID: types.StringValue("test-zone"),
				Status: tc.prior,
			}); diags.HasError() {
				t.Fatalf("set prior state: %v", diags)
			}

			resp := resource.ReadResponse{State: prior}
			r.Read(ctx, resource.ReadRequest{State: prior}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read failed: %v", resp.Diagnostics)
			}

			var got types.String
			if diags := resp.State.GetAttribute(ctx, path.Root("status"), &got); diags.HasError() {
				t.Fatalf("get status: %v", diags)
			}
			if !got.Equal(tc.want) {
				t.Errorf("status = %s, want %s", got, tc.want)
			}

			var keyTag types.Float64
			if diags := resp.State.GetAttribute(ctx, path.Root("key_tag"), &keyTag); diags.HasError() {
				t.Fatalf("get key_tag: %v", diags)
			}
			if keyTag.ValueFloat64() != 2371 {
				t.Errorf("key_tag = %s, want 2371: computed fields must still refresh", keyTag)
			}
		})
	}
}
