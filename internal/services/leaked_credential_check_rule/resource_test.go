package leaked_credential_check_rule_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	cloudflare "github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/leaked_credential_checks"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers("cloudflare_leaked_credential_check_rule", &resource.Sweeper{
		Name: "cloudflare_leaked_credential_check_rule",
		F:    testSweepCloudflareLeakedCredentialCheckRule,
	})
}

func testSweepCloudflareLeakedCredentialCheckRule(r string) error {
	ctx := context.Background()
	client := acctest.SharedClient()

	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	if zoneID == "" {
		tflog.Info(ctx, "Skipping leaked credential check rule sweep: CLOUDFLARE_ZONE_ID not set")
		return nil
	}

	tflog.Info(ctx, fmt.Sprintf("Sweeping leaked credential check rules for zone: %s", zoneID))

	// List all leaked credential check rules in the zone
	page, err := client.LeakedCredentialChecks.Detections.List(
		ctx,
		leaked_credential_checks.DetectionListParams{
			ZoneID: cloudflare.F(zoneID),
		},
	)
	if err != nil {
		tflog.Error(ctx, fmt.Sprintf("Failed to list leaked credential check rules: %s", err))
		return fmt.Errorf("failed to list leaked credential check rules: %w", err)
	}

	if page == nil || len(page.Result) == 0 {
		tflog.Info(ctx, "No leaked credential check rules to sweep")
		return nil
	}

	// Delete each rule
	// Note: There's no naming convention for these rules since they don't have a "name" field.
	// We'll sweep all rules in the test zone, as test zones should be dedicated to testing.
	for _, rule := range page.Result {
		tflog.Info(ctx, fmt.Sprintf("Deleting leaked credential check rule: %s (zone: %s)", rule.ID, zoneID))

		_, err := client.LeakedCredentialChecks.Detections.Delete(
			ctx,
			rule.ID,
			leaked_credential_checks.DetectionDeleteParams{
				ZoneID: cloudflare.F(zoneID),
			},
		)
		if err != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to delete leaked credential check rule %s: %s", rule.ID, err))
			// Continue with other rules even if one fails
			continue
		}

		tflog.Info(ctx, fmt.Sprintf("Deleted leaked credential check rule: %s", rule.ID))
	}

	return nil
}

func testAccCheckCloudflareLeakedCredentialCheckRuleDestroy(s *terraform.State) error {
	client := acctest.SharedClient()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "cloudflare_leaked_credential_check_rule" {
			continue
		}

		res := new(http.Response)
		_, err := client.LeakedCredentialChecks.Detections.Get(
			context.Background(),
			rs.Primary.ID,
			leaked_credential_checks.DetectionGetParams{
				ZoneID: cloudflare.F(rs.Primary.Attributes[consts.ZoneIDSchemaKey]),
			},
			option.WithResponseBodyInto(&res),
		)

		// Check HTTP status code for 404
		if res != nil && res.StatusCode == 404 {
			continue // Resource is deleted, as expected
		}

		if err == nil {
			return fmt.Errorf("leaked credential check rule %s still exists", rs.Primary.ID)
		}
	}

	return nil
}

func TestAccCloudflareLeakedCredentialsCheckRule_Basic(t *testing.T) {
	t.Skip("skipping: leaked credential check product is not enabled on the test zone")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	resourceName := fmt.Sprintf("cloudflare_leaked_credential_check_rule.%s", rnd)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck_ZoneID(t)
			acctest.TestAccPreCheck_Credentials(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareLeakedCredentialCheckRuleDestroy,
		Steps: []resource.TestStep{
			// Step 1: Create + Read
			{
				Config: testAccCloudflareLeakedCredentialsCheckEnabled(zoneID, rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(consts.ZoneIDSchemaKey), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("username"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"username_%s\")", rnd))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("password"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"pass_%s\")", rnd))),
				},
			},
			// Step 2: Update + Read
			{
				Config: testAccCloudflareLeakedCredentialsCheckModified(zoneID, rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("username"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"username_modified_%s\")", rnd))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("password"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"pass_modified_%s\")", rnd))),
				},
			},
		},
	})
}

func TestAccCloudflareLeakedCredentialsCheckRule_StateConsistency(t *testing.T) {
	t.Skip("skipping: leaked credential check product is not enabled on the test zone")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	resourceName := fmt.Sprintf("cloudflare_leaked_credential_check_rule.%s", rnd)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck_ZoneID(t)
			acctest.TestAccPreCheck_Credentials(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareLeakedCredentialCheckRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudflareLeakedCredentialsCheckEnabled(zoneID, rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(consts.ZoneIDSchemaKey), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("username"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"username_%s\")", rnd))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("password"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"pass_%s\")", rnd))),
				},
			},
			{
				Config: testAccCloudflareLeakedCredentialsCheckEnabled(zoneID, rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("username"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"username_%s\")", rnd))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("password"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"pass_%s\")", rnd))),
				},
			},
		},
	})
}

func TestAccCloudflareLeakedCredentialsCheckRule_Import(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	resourceName := fmt.Sprintf("cloudflare_leaked_credential_check_rule.%s", rnd)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck_ZoneID(t)
			acctest.TestAccPreCheck_Credentials(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareLeakedCredentialCheckRuleDestroy,
		Steps: []resource.TestStep{
			// Step 1: Create the resource
			{
				Config: testAccCloudflareLeakedCredentialsCheckEnabled(zoneID, rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(consts.ZoneIDSchemaKey), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("username"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"username_%s\")", rnd))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("password"), knownvalue.StringExact(fmt.Sprintf("lookup_json_string(http.request.body.raw, \"pass_%s\")", rnd))),
				},
			},
			// Step 2: Import the resource using zone_id/detection_id format
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: generateLeakedCredentialCheckRuleImportStateId(resourceName),
			},
		},
	})
}

// generateLeakedCredentialCheckRuleImportStateId generates the import ID in the format zone_id/detection_id
func generateLeakedCredentialCheckRuleImportStateId(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("resource not found: %s", resourceName)
		}

		zoneID := rs.Primary.Attributes[consts.ZoneIDSchemaKey]
		detectionID := rs.Primary.ID

		return fmt.Sprintf("%s/%s", zoneID, detectionID), nil
	}
}

// Helper functions to load test case configurations
func testAccCloudflareLeakedCredentialsCheckEnabled(zoneID, name string) string {
	return acctest.LoadTestCase("enabled.tf", zoneID, name)
}

func testAccCloudflareLeakedCredentialsCheckModified(zoneID, name string) string {
	return acctest.LoadTestCase("modified.tf", zoneID, name)
}
