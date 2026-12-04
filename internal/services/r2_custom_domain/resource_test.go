package r2_custom_domain_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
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
	resource.AddTestSweepers("cloudflare_r2_custom_domain", &resource.Sweeper{
		Name: "cloudflare_r2_custom_domain",
		F:    testSweepCloudflareR2CustomDomain,
	})
}

func testSweepCloudflareR2CustomDomain(r string) error {
	ctx := context.Background()
	// R2 Custom Domain is a bucket-level configuration.
	// When R2 buckets are swept, custom domains are cleaned up automatically.
	// No sweeping required.
	tflog.Info(ctx, "R2 Custom Domain doesn't require sweeping (bucket-level resource)")
	return nil
}

func TestAccCloudflareR2CustomDomain_Basic(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	domainName := rnd + "." + os.Getenv("CLOUDFLARE_DOMAIN")
	resourceName := "cloudflare_r2_custom_domain." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccR2CustomDomainConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("bucket_name"), knownvalue.StringExact(rnd)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("domain"), knownvalue.StringExact(domainName)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("zone_id"), knownvalue.StringExact(zoneID)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("default")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.Null()),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.Null()),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("bucket_name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("domain"), knownvalue.StringExact(domainName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("zone_id"), knownvalue.StringExact(zoneID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("default")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.Null()),
				},
			},
			{
				Config: testAccR2CustomDomainConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.Null()),
				},
			},
			testAccR2CustomDomainImportStep(resourceName, false),
			testAccR2CustomDomainImportBlockStep(resourceName, false),
		},
	})
}

func TestAccCloudflareR2CustomDomain_Update(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	domainName := rnd + "." + os.Getenv("CLOUDFLARE_DOMAIN")
	resourceName := "cloudflare_r2_custom_domain." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccR2CustomDomainConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.Null()),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.Null()),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.Null()),
				},
			},
			{
				Config: testAccR2CustomDomainUpdateConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.StringExact("1.2")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.ListSizeExact(2)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.StringExact("1.2")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.ListSizeExact(2)),
				},
			},
			{
				Config: testAccR2CustomDomainUpdateConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.StringExact("1.2")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.ListSizeExact(2)),
				},
			},
			// The only test that sets min_tls and ciphers, so the only one that
			// checks non-null values survive an import.
			testAccR2CustomDomainImportStep(resourceName, false),
			testAccR2CustomDomainImportBlockStep(resourceName, false),
		},
	})
}

func TestAccCloudflareR2CustomDomain_JurisdictionEU(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	domainName := rnd + "." + os.Getenv("CLOUDFLARE_DOMAIN")
	resourceName := "cloudflare_r2_custom_domain." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccR2CustomDomainJurisdictionEUConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("eu")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.StringExact("1.3")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("eu")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.StringExact("1.3")),
				},
			},
			testAccR2CustomDomainImportStep(resourceName, true),
			testAccR2CustomDomainImportBlockStep(resourceName, true),
		},
	})
}

func TestAccCloudflareR2CustomDomain_JurisdictionFedramp(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	domainName := rnd + "." + os.Getenv("CLOUDFLARE_DOMAIN")
	resourceName := "cloudflare_r2_custom_domain." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccR2CustomDomainJurisdictionFedrampConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("fedramp")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.StringExact("1.3")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("fedramp")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.StringExact("1.3")),
				},
			},
		},
	})
}

func TestAccCloudflareR2CustomDomain_Minimal(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	domainName := rnd + "." + os.Getenv("CLOUDFLARE_DOMAIN")
	resourceName := "cloudflare_r2_custom_domain." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccR2CustomDomainMinimalConfig(rnd, accountID, zoneID, domainName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("default")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.Null()),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.Null()),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("jurisdiction"), knownvalue.StringExact("default")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("min_tls"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ciphers"), knownvalue.Null()),
				},
			},
		},
	})
}

// testAccR2CustomDomainImportID builds "<account_id>/<bucket_name>/<domain>",
// with "/<jurisdiction>" appended when withJurisdiction is set.
func testAccR2CustomDomainImportID(resourceName string, withJurisdiction bool) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("resource %s not found in state", resourceName)
		}
		attrs := rs.Primary.Attributes
		id := fmt.Sprintf("%s/%s/%s", attrs["account_id"], attrs["bucket_name"], attrs["domain"])
		if withJurisdiction {
			id += "/" + attrs["jurisdiction"]
		}
		return id, nil
	}
}

// testAccR2CustomDomainImportStep imports with terraform import and checks the
// imported state matches the created one, apart from status.
func testAccR2CustomDomainImportStep(resourceName string, withJurisdiction bool) resource.TestStep {
	return resource.TestStep{
		ResourceName:                         resourceName,
		ImportState:                          true,
		ImportStateIdFunc:                    testAccR2CustomDomainImportID(resourceName, withJurisdiction),
		ImportStateVerify:                    true,
		ImportStateVerifyIdentifierAttribute: "domain",
		// status.ssl and status.ownership change while the certificate is
		// provisioned, for example from "initializing" to "pending", so they
		// can differ between the last refresh and the import.
		ImportStateVerifyIgnore: []string{"status"},
	}
}

// testAccR2CustomDomainImportBlockStep imports with an import block, which
// fails unless the plan for the existing config is a no-op.
func testAccR2CustomDomainImportBlockStep(resourceName string, withJurisdiction bool) resource.TestStep {
	return resource.TestStep{
		ResourceName:      resourceName,
		ImportState:       true,
		ImportStateKind:   resource.ImportBlockWithID,
		ImportStateIdFunc: testAccR2CustomDomainImportID(resourceName, withJurisdiction),
	}
}

func testAccR2CustomDomainConfig(rnd, accountID, zoneID, domainName string) string {
	return acctest.LoadTestCase("r2custom_basic.tf", rnd, accountID, zoneID, domainName)
}

func testAccR2CustomDomainUpdateConfig(rnd, accountID, zoneID, domainName string) string {
	return acctest.LoadTestCase("r2custom_update.tf", rnd, accountID, zoneID, domainName)
}

func testAccR2CustomDomainJurisdictionEUConfig(rnd, accountID, zoneID, domainName string) string {
	return acctest.LoadTestCase("r2custom_jurisdiction_eu.tf", rnd, accountID, zoneID, domainName)
}

func testAccR2CustomDomainMinimalConfig(rnd, accountID, zoneID, domainName string) string {
	return acctest.LoadTestCase("r2custom_minimal.tf", rnd, accountID, zoneID, domainName)
}

func testAccR2CustomDomainJurisdictionFedrampConfig(rnd, accountID, zoneID, domainName string) string {
	return acctest.LoadTestCase("r2custom_jurisdiction_fedramp.tf", rnd, accountID, zoneID, domainName)
}
