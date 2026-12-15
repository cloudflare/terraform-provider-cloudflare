package r2_custom_domain_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/r2_custom_domain"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	testR2AccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	testR2ZoneID    = "36ca64a6d92827b8a6b90be344bb1bfd"
)

// customDomainAPI stands in for GET /accounts/{account_id}/r2/buckets/{bucket_name}/domains/custom/{domain},
// returning the shape the R2 API returns for an existing custom domain.
func customDomainAPI(t *testing.T, gotJurisdiction *atomic.Value, requests *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		want := "/accounts/" + testR2AccountID + "/r2/buckets/my-bucket/domains/custom/cdn.example.com"
		if req.Method != http.MethodGet || req.URL.Path != want {
			t.Errorf("unexpected request %s %s, want GET %s", req.Method, req.URL.Path, want)
			http.NotFound(w, req)
			return
		}
		gotJurisdiction.Store(req.Header.Get("cf-r2-jurisdiction"))
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
			"result": map[string]any{
				"domain":   "cdn.example.com",
				"enabled":  true,
				"status":   map[string]any{"ownership": "active", "ssl": "active"},
				"minTLS":   "1.2",
				"ciphers":  []string{"ECDHE-RSA-AES128-GCM-SHA256"},
				"zoneId":   testR2ZoneID,
				"zoneName": "example.com",
			},
		}); err != nil {
			t.Errorf("failed to encode response: %v", err)
		}
	}))
}

func importCustomDomain(t *testing.T, serverURL, id string) (resource.ResourceWithImportState, *resource.ImportStateResponse) {
	t.Helper()
	ctx := context.Background()

	r, ok := r2_custom_domain.NewResource().(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("cloudflare_r2_custom_domain does not implement resource.ResourceWithImportState")
	}
	configurable, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("cloudflare_r2_custom_domain does not implement resource.ResourceWithConfigure")
	}
	configureResp := &resource.ConfigureResponse{}
	configurable.Configure(ctx, resource.ConfigureRequest{
		ProviderData: cloudflare.NewClient(option.WithBaseURL(serverURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0)),
	}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatal(configureResp.Diagnostics)
	}

	schema := r2_custom_domain.ResourceSchema(ctx)
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)},
	}
	r.ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
	return r, resp
}

func TestR2CustomDomainImportState(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		id               string
		wantJurisdiction string
	}{
		"without jurisdiction": {
			id:               testR2AccountID + "/my-bucket/cdn.example.com",
			wantJurisdiction: "default",
		},
		"with jurisdiction": {
			id:               testR2AccountID + "/my-bucket/cdn.example.com/eu",
			wantJurisdiction: "eu",
		},
		"with uppercase jurisdiction": {
			id:               testR2AccountID + "/my-bucket/cdn.example.com/EU",
			wantJurisdiction: "eu",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			var gotHeader atomic.Value
			var requests atomic.Int32
			server := customDomainAPI(t, &gotHeader, &requests)
			defer server.Close()

			r, resp := importCustomDomain(t, server.URL, tc.id)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if n := requests.Load(); n != 1 {
				t.Fatalf("got %d requests, want 1", n)
			}
			if got := gotHeader.Load(); got != tc.wantJurisdiction {
				t.Errorf("cf-r2-jurisdiction header = %q, want %q", got, tc.wantJurisdiction)
			}

			var got r2_custom_domain.R2CustomDomainModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatal(diags)
			}
			for attribute, pair := range map[string][2]string{
				"account_id":   {got.AccountID.ValueString(), testR2AccountID},
				"bucket_name":  {got.BucketName.ValueString(), "my-bucket"},
				"domain":       {got.Domain.ValueString(), "cdn.example.com"},
				"jurisdiction": {got.Jurisdiction.ValueString(), tc.wantJurisdiction},
				"zone_id":      {got.ZoneID.ValueString(), testR2ZoneID},
				"zone_name":    {got.ZoneName.ValueString(), "example.com"},
				"min_tls":      {got.MinTLS.ValueString(), "1.2"},
			} {
				if pair[0] != pair[1] {
					t.Errorf("%s = %q, want %q", attribute, pair[0], pair[1])
				}
			}
			if !got.Enabled.ValueBool() {
				t.Errorf("enabled = %v, want true", got.Enabled)
			}
			if got.Ciphers == nil || len(*got.Ciphers) != 1 || (*got.Ciphers)[0].ValueString() != "ECDHE-RSA-AES128-GCM-SHA256" {
				t.Errorf("ciphers = %v, want [ECDHE-RSA-AES128-GCM-SHA256]", got.Ciphers)
			}
			status, diags := got.Status.Value(ctx)
			if diags.HasError() || status == nil || status.SSL.ValueString() != "active" || status.Ownership.ValueString() != "active" {
				t.Errorf("status = %v, want ssl and ownership active", got.Status)
			}

			// Terraform reads the resource right after import. That refresh must
			// keep the jurisdiction and change nothing else.
			readResp := &resource.ReadResponse{State: resp.State}
			r.Read(ctx, resource.ReadRequest{State: resp.State}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatal(readResp.Diagnostics)
			}
			if n := requests.Load(); n != 2 {
				t.Fatalf("got %d requests after the refresh, want 2", n)
			}
			if got := gotHeader.Load(); got != tc.wantJurisdiction {
				t.Errorf("refresh cf-r2-jurisdiction header = %q, want %q", got, tc.wantJurisdiction)
			}
			if !readResp.State.Raw.Equal(resp.State.Raw) {
				t.Errorf("refresh after import changed state:\nimported %v\nrefreshed %v", resp.State.Raw, readResp.State.Raw)
			}
		})
	}
}

func TestR2CustomDomainImportStateRejectsBadID(t *testing.T) {
	t.Parallel()

	for name, id := range map[string]string{
		"too few segments":   testR2AccountID + "/my-bucket",
		"too many segments":  testR2AccountID + "/my-bucket/cdn.example.com/eu/extra",
		"empty account":      "/my-bucket/cdn.example.com",
		"empty bucket":       testR2AccountID + "//cdn.example.com",
		"empty domain":       testR2AccountID + "/my-bucket/",
		"empty jurisdiction": testR2AccountID + "/my-bucket/cdn.example.com/",
		"empty":              "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var gotHeader atomic.Value
			var requests atomic.Int32
			server := customDomainAPI(t, &gotHeader, &requests)
			defer server.Close()

			_, resp := importCustomDomain(t, server.URL, id)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("import of %q succeeded, want an invalid ID error", id)
			}
			if summary := resp.Diagnostics.Errors()[0].Summary(); summary != "invalid ID" {
				t.Errorf("error summary = %q, want %q", summary, "invalid ID")
			}
			if n := requests.Load(); n != 0 {
				t.Errorf("got %d requests for a bad ID, want 0", n)
			}
		})
	}
}

// The registry docs come from the generated docs page and the example it
// embeds. Both must keep saying import is supported.
func TestR2CustomDomainImportDocs(t *testing.T) {
	t.Parallel()

	doc, err := os.ReadFile("../../../docs/resources/r2_custom_domain.md")
	if err != nil {
		t.Fatal(err)
	}
	example, err := os.ReadFile("../../../examples/resources/cloudflare_r2_custom_domain/import.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"'<account_id>/<bucket_name>/<domain>'", "'<account_id>/<bucket_name>/<domain>/<jurisdiction>'"} {
		for file, content := range map[string]string{"docs": string(doc), "import.sh": string(example)} {
			if !strings.Contains(content, "terraform import cloudflare_r2_custom_domain.example "+id) {
				t.Errorf("%s does not show the import ID %s", file, id)
			}
		}
	}
	if strings.Contains(string(doc), "does not currently support `terraform import`") {
		t.Error("docs still say the resource does not support terraform import")
	}
}

// TestR2CustomDomainImportStateRejectsDegradedResponse checks that an import
// fails, and writes no state, when the API returns the degraded response it
// sends while SSL for SaaS is unavailable: status "unknown" and zone_name,
// min_tls and ciphers left out. Read keeps those from the previous state, but
// an import has none.
func TestR2CustomDomainImportStateRejectsDegradedResponse(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
			"result": map[string]any{
				"domain":  "cdn.example.com",
				"enabled": true,
				"status":  map[string]any{"ownership": "unknown", "ssl": "unknown"},
				"zoneId":  testR2ZoneID,
			},
		})
	}))
	defer server.Close()

	_, resp := importCustomDomain(t, server.URL, testR2AccountID+"/my-bucket/cdn.example.com")
	if !resp.Diagnostics.HasError() {
		t.Fatal("import of a degraded response succeeded, want an error")
	}
	if summary := resp.Diagnostics.Errors()[0].Summary(); summary != "custom domain status is temporarily unavailable" {
		t.Errorf("error summary = %q", summary)
	}
	if !resp.State.Raw.IsNull() {
		t.Errorf("import wrote state for a degraded response: %v", resp.State.Raw)
	}
}
