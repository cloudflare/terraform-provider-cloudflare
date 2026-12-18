package custom_hostname_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	customCertZoneID     = "023e105f4ecef8ad9ca31a8372d0c353"
	customCertHostnameID = "0d89c70d-ad9f-4843-b99f-6cc0252067e9"
	customCertPackID     = "7b163417-1d2b-4c84-a38a-2fb7a0cd7752"
)

// customCertHostnameServer mocks MHS for a custom hostname with an uploaded
// certificate. The ssl object mirrors hostname.SSLResponse as built by
// convertToSSLResponse in cloudflare/https/mhs: an uploaded (mh_custom) pack
// carries no type, method or certificate_authority, and the certificate and
// key are never echoed back.
type customCertHostnameServer struct {
	t        *testing.T
	mu       sync.Mutex
	exists   bool
	metadata map[string]any
	uploads  int
	patches  []map[string]any
}

func (s *customCertHostnameServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")

	base := "/zones/" + customCertZoneID + "/custom_hostnames"
	switch {
	case r.Method == http.MethodPost && r.URL.Path == base:
		body := s.decode(r)
		s.recordUpload(body)
		s.exists = true
		s.metadata = metadataMap(body["custom_metadata"])
	case r.Method == http.MethodPatch && r.URL.Path == base+"/"+customCertHostnameID:
		body := s.decode(r)
		s.patches = append(s.patches, body)
		s.recordUpload(body)
		if _, ok := body["custom_metadata"]; ok {
			s.metadata = metadataMap(body["custom_metadata"])
		}
	case r.Method == http.MethodGet && r.URL.Path == base+"/"+customCertHostnameID:
		if !s.exists {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"success":false,"errors":[{"code":1436,"message":"The custom hostname was not found."}],"messages":[],"result":null}`)
			return
		}
	case r.Method == http.MethodDelete && r.URL.Path == base+"/"+customCertHostnameID:
		s.exists = false
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q}}`, customCertHostnameID)
		return
	default:
		s.t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
		return
	}
	fmt.Fprint(w, s.response())
}

func (s *customCertHostnameServer) decode(r *http.Request) map[string]any {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		s.t.Fatalf("read request body: %v", err)
	}
	body := map[string]any{}
	if err := json.Unmarshal(raw, &body); err != nil {
		s.t.Fatalf("decode request body %s: %v", raw, err)
	}
	return body
}

func (s *customCertHostnameServer) recordUpload(body map[string]any) {
	ssl, _ := body["ssl"].(map[string]any)
	if _, ok := ssl["custom_certificate"]; ok {
		s.uploads++
	}
	if _, ok := ssl["certificate_authority"]; ok {
		// MHS rejects a certificate authority on a custom certificate (api.go:1950).
		s.t.Errorf("request sent ssl.certificate_authority with a custom certificate: %v", ssl)
	}
}

func (s *customCertHostnameServer) response() string {
	metadata := ""
	if len(s.metadata) > 0 {
		raw, _ := json.Marshal(s.metadata)
		metadata = fmt.Sprintf(`"custom_metadata": %s,`, raw)
	}
	return fmt.Sprintf(`{
  "success": true,
  "errors": [],
  "messages": [],
  "result": {
    "id": %q,
    "hostname": "app.example.com",
    "ssl": {
      "id": %q,
      "status": "active",
      "hosts": ["app.example.com"],
      "issuer": "DigiCertInc",
      "serial_number": "6743787633689793699141714808227354901",
      "signature": "SHA256WithRSA",
      "uploaded_on": "2026-11-01T18:11:23.531995Z",
      "expires_on": "2027-11-01T18:11:23.531995Z",
      "settings": {"http2": "on", "min_tls_version": "1.2", "tls_1_3": "on"},
      "bundle_method": "ubiquitous",
      "certificates": [
        {
          "issuer": "DigiCertInc",
          "serial_number": "6743787633689793699141714808227354901",
          "signature": "SHA256WithRSA",
          "expires_on": "2027-11-01T18:11:23.531995Z",
          "issued_on": "2026-11-01T18:11:23.531995Z",
          "fingerprint_sha256": "b6ff2b1d0c0f4f7c2c4e1b3a0d9e8f7a6b5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e",
          "id": "f0c2e2b3-5a6b-4c7d-8e9f-0a1b2c3d4e5f"
        }
      ],
      "wildcard": false
    },
    %s
    "status": "active",
    "ownership_verification": {
      "type": "txt",
      "name": "_cf-custom-hostname.app.example.com",
      "value": "5cc07c04-ea62-4a5a-95f0-419334a875a4"
    },
    "ownership_verification_http": {
      "http_url": "http://app.example.com/.well-known/cf-custom-hostname-challenge/%s",
      "http_body": "5cc07c04-ea62-4a5a-95f0-419334a875a4"
    },
    "created_at": "2026-11-01T18:11:23.531995Z"
  }
}`, customCertHostnameID, customCertPackID, metadata, customCertHostnameID)
}

func metadataMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, val := range m {
		out[k] = val
	}
	return out
}

func customCertHostnameConfig(serial, metadata string) string {
	return fmt.Sprintf(`
resource "cloudflare_custom_hostname" "test" {
  zone_id  = %q
  hostname = "app.example.com"

  ssl = {
    type               = "dv"
    custom_certificate = <<-EOT
      -----BEGIN CERTIFICATE-----
      MIIFJDCCBAygAwIBAgIQD0ifmj/Yi5NP/2gdUySbfzANBgkqhkiG9w0BAQsFADBN%s
      -----END CERTIFICATE-----
    EOT
    custom_key         = <<-EOT
      -----BEGIN RSA PRIVATE KEY-----
      MIIEowIBAAKCAQEAwQHoetcl9+5ikGzV6cMzWtWPJHqXT3wpbEkRU9Yz7lgvddmG
      -----END RSA PRIVATE KEY-----
    EOT

    settings = {
      http2           = "on"
      min_tls_version = "1.2"
      tls_1_3         = "on"
    }
  }
  %s
}
`, customCertZoneID, serial, metadata)
}

// TestCustomHostnameCustomCertificateNoDrift covers GitHub #7298: an uploaded
// certificate must not produce a diff after apply, an unrelated change must
// not upload the certificate again, and a rotated certificate is still sent.
func TestCustomHostnameCustomCertificateNoDrift(t *testing.T) {
	srv := &customCertHostnameServer{t: t}
	server := httptest.NewServer(srv)
	defer server.Close()
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")

	name := "cloudflare_custom_hostname.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: customCertHostnameConfig("", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(name, "ssl.custom_certificate"),
					resource.TestCheckResourceAttrSet(name, "ssl.custom_key"),
					resource.TestCheckResourceAttr(name, "ssl.type", "dv"),
				),
			},
			{
				Config: customCertHostnameConfig("", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: customCertHostnameConfig("", `custom_metadata = { customer = "acme" }`),
				Check: func(*terraform.State) error {
					srv.mu.Lock()
					defer srv.mu.Unlock()
					if len(srv.patches) != 1 {
						return fmt.Errorf("got %d PATCH requests, want 1", len(srv.patches))
					}
					if ssl, ok := srv.patches[0]["ssl"]; ok {
						return fmt.Errorf("PATCH for a metadata change re-sent ssl: %v", ssl)
					}
					if _, ok := srv.patches[0]["custom_metadata"]; !ok {
						return fmt.Errorf("PATCH for a metadata change did not send custom_metadata: %v", srv.patches[0])
					}
					return nil
				},
			},
			{
				Config: customCertHostnameConfig("", `custom_metadata = { customer = "acme" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: customCertHostnameConfig("A", `custom_metadata = { customer = "acme" }`),
				Check: func(*terraform.State) error {
					srv.mu.Lock()
					defer srv.mu.Unlock()
					if len(srv.patches) != 2 {
						return fmt.Errorf("got %d PATCH requests, want 2", len(srv.patches))
					}
					ssl, _ := srv.patches[1]["ssl"].(map[string]any)
					cert, _ := ssl["custom_certificate"].(string)
					if !strings.Contains(cert, "ADBNA\n") {
						return fmt.Errorf("PATCH for a rotated certificate did not send it: %v", srv.patches[1])
					}
					if _, ok := ssl["custom_key"]; !ok {
						return fmt.Errorf("PATCH for a rotated certificate did not send the key: %v", srv.patches[1])
					}
					return nil
				},
			},
			{
				Config: customCertHostnameConfig("A", `custom_metadata = { customer = "acme" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			srv.mu.Lock()
			defer srv.mu.Unlock()
			if srv.uploads != 2 {
				return fmt.Errorf("certificate uploaded %d times, want 2", srv.uploads)
			}
			return nil
		},
	})
}

// TestCustomHostnameCustomMetadataKeyRemoval covers GitHub #7538: removing a
// key from custom_metadata without changing ssl must send the full desired
// custom_metadata map (not an RFC 7396 null tombstone) so sibling keys are not
// wiped by Cloudflare's full-map replacement PATCH semantics.
func TestCustomHostnameCustomMetadataKeyRemoval(t *testing.T) {
	srv := &customCertHostnameServer{t: t}
	server := httptest.NewServer(srv)
	defer server.Close()
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")

	name := "cloudflare_custom_hostname.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: customCertHostnameConfig("", `custom_metadata = { provisioned_by = "terraform", target = "app", extra_key = "remove-me" }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "custom_metadata.provisioned_by", "terraform"),
					resource.TestCheckResourceAttr(name, "custom_metadata.target", "app"),
					resource.TestCheckResourceAttr(name, "custom_metadata.extra_key", "remove-me"),
				),
			},
			{
				Config: customCertHostnameConfig("", `custom_metadata = { provisioned_by = "terraform", target = "app" }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "custom_metadata.provisioned_by", "terraform"),
					resource.TestCheckResourceAttr(name, "custom_metadata.target", "app"),
					resource.TestCheckNoResourceAttr(name, "custom_metadata.extra_key"),
					func(*terraform.State) error {
						srv.mu.Lock()
						defer srv.mu.Unlock()
						if len(srv.patches) != 1 {
							return fmt.Errorf("got %d PATCH requests, want 1", len(srv.patches))
						}
						if ssl, ok := srv.patches[0]["ssl"]; ok {
							return fmt.Errorf("PATCH for metadata key removal re-sent ssl: %v", ssl)
						}
						cm, ok := srv.patches[0]["custom_metadata"].(map[string]any)
						if !ok {
							return fmt.Errorf("PATCH did not include custom_metadata object: %v", srv.patches[0])
						}
						if _, hasNullKey := cm["extra_key"]; hasNullKey {
							return fmt.Errorf("PATCH sent null tombstone for removed key: %v", cm)
						}
						if cm["provisioned_by"] != "terraform" || cm["target"] != "app" || len(cm) != 2 {
							return fmt.Errorf("PATCH custom_metadata = %v, want {provisioned_by:terraform target:app}", cm)
						}
						return nil
					},
				),
			},
			{
				Config: customCertHostnameConfig("", `custom_metadata = { provisioned_by = "terraform", target = "app" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			srv.mu.Lock()
			defer srv.mu.Unlock()
			if srv.uploads != 1 {
				return fmt.Errorf("certificate uploaded %d times, want 1", srv.uploads)
			}
			return nil
		},
	})
}
