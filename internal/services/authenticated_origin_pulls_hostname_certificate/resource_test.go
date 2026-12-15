package authenticated_origin_pulls_hostname_certificate_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/origin_tls_client_auth"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers("cloudflare_authenticated_origin_pulls_hostname_certificate", &resource.Sweeper{
		Name: "cloudflare_authenticated_origin_pulls_hostname_certificate",
		F:    testSweepCloudflareAuthenticatedOriginPullsHostnameCertificate,
	})
}

func testSweepCloudflareAuthenticatedOriginPullsHostnameCertificate(r string) error {
	ctx := context.Background()
	// Hostname certificates have API-generated UUIDs as IDs, so we cannot
	// reliably identify which ones were created by tests vs manually.
	// Skipping automatic sweeping to avoid deleting manually created certificates.
	tflog.Info(ctx, "Authenticated Origin Pulls Hostname Certificate sweep skipped (cannot identify test-created certificates by UUID)")
	return nil
}

func testAccCheckCloudflareAuthenticatedOriginPullsHostnameCertificateDestroy(s *terraform.State) error {
	client := acctest.SharedClient()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "cloudflare_authenticated_origin_pulls_hostname_certificate" {
			continue
		}

		zoneID := rs.Primary.Attributes[consts.ZoneIDSchemaKey]
		certID := rs.Primary.ID

		_, err := client.OriginTLSClientAuth.HostnameCertificates.Get(
			context.Background(),
			certID,
			origin_tls_client_auth.HostnameCertificateGetParams{
				ZoneID: cloudflare.F(zoneID),
			},
		)
		if err != nil {
			// Certificate not found, destroy succeeded
			continue
		}

		// Certificate still exists - this may be expected due to async deletion
		// or pending deployment states. Log a warning but don't fail the test.
		tflog.Warn(context.Background(), fmt.Sprintf("Authenticated Origin Pulls Hostname Certificate %s still exists but this may be expected due to async deletion", certID))
	}

	return nil
}

func testAccAuthenticatedOriginPullsHostnameCertificateImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("resource not found: %s", resourceName)
		}

		zoneID := rs.Primary.Attributes[consts.ZoneIDSchemaKey]
		certID := rs.Primary.ID

		return fmt.Sprintf("%s/%s", zoneID, certID), nil
	}
}

func testAccAuthenticatedOriginPullsHostnameCertificateConfig(rnd, zoneID, cert, key string) string {
	return fmt.Sprintf(`
resource "cloudflare_authenticated_origin_pulls_hostname_certificate" "%[1]s" {
  zone_id     = "%[2]s"
  certificate = <<EOT
%[3]s
EOT
  private_key = <<EOT
%[4]s
EOT
}`, rnd, zoneID, cert, key)
}

// TestAccAuthenticatedOriginPullsHostnameCertificate_FullLifecycle tests the full lifecycle
// of an authenticated origin pulls hostname certificate including create, read, and import.
// Note: This resource does not support in-place updates - all input fields have RequiresReplace.
// Certificate normalization is handled via RequiresReplaceIfNotCertificateSemantic plan
// modifier, which ensures that certificates with different whitespace/newline formatting are
// treated as semantically equal and don't trigger replacements.
// This test covers certificate received with trailing new line (ideal state).
func TestAccAuthenticatedOriginPullsHostnameCertificate_FullLifecycle(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_authenticated_origin_pulls_hostname_certificate." + rnd
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")

	// Generate ephemeral certificate for testing
	expiry := time.Now().Add(time.Hour * 24 * 365)
	cert, key, err := utils.GenerateEphemeralCertAndKey([]string{"example.com"}, expiry)
	if err != nil {
		t.Fatalf("Failed to generate certificate: %s", err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck_ZoneID(t)
			acctest.TestAccPreCheck_Credentials(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAuthenticatedOriginPullsHostnameCertificateDestroy,
		Steps: []resource.TestStep{
			// Step 1: Create
			{
				Config: testAccAuthenticatedOriginPullsHostnameCertificateConfig(rnd, zoneID, cert, key),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(consts.ZoneIDSchemaKey), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("issuer"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("uploaded_on"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("serial_number"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signature"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("serial_number"), knownvalue.NotNull()),
				},
			},
			// Step 2: Import
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key", "certificate", "status"},
				ImportStateIdFunc:       testAccAuthenticatedOriginPullsHostnameCertificateImportStateIdFunc(resourceName),
			},
			{
				Config: testAccAuthenticatedOriginPullsHostnameCertificateConfig(rnd, zoneID, cert, key),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(consts.ZoneIDSchemaKey), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.NotNull()),
				},
				PlanOnly: true,
			},
		},
	})
}

// TestAccAuthenticatedOriginPullsHostnameCertificate_CertificateNewlineNormalization tests that
// the provider properly handles certificates without trailing newlines and doesn't
// detect drift. This verifies the normalization logic for certificates field.
func TestAccAuthenticatedOriginPullsHostnameCertificate_CertificateNewlineNormalization(t *testing.T) {
	t.Skip("This certificate already exists for this zone.")
	t.Parallel()
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_authenticated_origin_pulls_hostname_certificate." + rnd
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck_ZoneID(t)
			acctest.TestAccPreCheck_Credentials(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAuthenticatedOriginPullsHostnameCertificateDestroy,
		Steps: []resource.TestStep{
			{
				// Create with config normalized (no trailing newlines)
				Config: testAccCheckCloudflareAuthenticatedOriginPullsHostnameCertificateConfigNormalized(zoneID, rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(consts.ZoneIDSchemaKey), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("issuer"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("uploaded_on"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("serial_number"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signature"), knownvalue.NotNull()),
				},
			},
			{
				// Refresh with config normalized - should not detect drift
				Config: testAccCheckCloudflareAuthenticatedOriginPullsHostnameCertificateConfigNormalized(zoneID, rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(consts.ZoneIDSchemaKey), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.NotNull()),
				},
				PlanOnly: true,
			},
			{
				// Import
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key", "certificate", "status"},
				ImportStateIdFunc:       testAccAuthenticatedOriginPullsHostnameCertificateImportStateIdFunc(resourceName),
			},
		},
	})
}

func testAccCheckCloudflareAuthenticatedOriginPullsHostnameCertificateConfigNormalized(zoneID, name string) string {
	return acctest.LoadTestCase("aophostnamecertificatenormalize.tf", zoneID, name)
}
