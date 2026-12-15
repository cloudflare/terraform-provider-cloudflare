package zero_trust_dex_test_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers("cloudflare_zero_trust_dex_test", &resource.Sweeper{
		Name: "cloudflare_zero_trust_dex_test",
		F:    testSweepCloudflareZeroTrustDEXTest,
	})
}

func testSweepCloudflareZeroTrustDEXTest(r string) error {
	ctx := context.Background()
	client := acctest.SharedClient()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	testsResp, err := client.ZeroTrust.Devices.DEXTests.List(
		ctx,
		zero_trust.DeviceDEXTestListParams{
			AccountID: cloudflare.F(accountID),
		},
	)
	if err != nil {
		tflog.Error(ctx, fmt.Sprintf("Failed to fetch Zero Trust DEX Tests: %s", err))
		return err
	}

	for _, test := range testsResp.Result {
		if !utils.ShouldSweepResource(test.Name) {
			continue
		}

		tflog.Info(ctx, fmt.Sprintf("Deleting Zero Trust DEX Test: %s", test.TestID))
		_, err := client.ZeroTrust.Devices.DEXTests.Delete(
			ctx,
			test.TestID,
			zero_trust.DeviceDEXTestDeleteParams{
				AccountID: cloudflare.F(accountID),
			},
		)
		if err != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to delete Zero Trust DEX Test %s: %s", test.TestID, err))
		}
	}

	return nil
}

func TestAccCloudflareDeviceDexTest_Traceroute(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	name := fmt.Sprintf("cloudflare_zero_trust_dex_test.%s", rnd)
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	sharedChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(name, consts.AccountIDSchemaKey, accountID),
		resource.TestCheckResourceAttr(name, "name", rnd),
		resource.TestCheckResourceAttr(name, "interval", "0h30m0s"),
		resource.TestCheckResourceAttr(name, "enabled", "true"),
		resource.TestCheckResourceAttr(name, "targeted", "false"),
		resource.TestCheckResourceAttr(name, "data.kind", "traceroute"),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create test
			{
				Config: testAccCloudflareDeviceDexTestsTraceroute(accountID, rnd, "dash.cloudflare.com", "My Test"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test"),
						resource.TestCheckResourceAttr(name, "data.host", "dash.cloudflare.com"))...,
				),
			},
			// Update test in place
			{
				Config: testAccCloudflareDeviceDexTestsTraceroute(accountID, rnd, "dash.cloudflare.com", "My Test Updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("description"), knownvalue.StringExact("My Test Updated")),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "dash.cloudflare.com"),
					)...,
				),
			},
			// Update test with replace
			{
				Config: testAccCloudflareDeviceDexTestsTraceroute(accountID, rnd, "1.1.1.1", "My Test Updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "1.1.1.1"),
					)...,
				),
			},
			// import resource
			{
				ResourceName:        name,
				ImportStateIdPrefix: fmt.Sprintf("%s/", accountID),
				ImportState:         true,
				ImportStateVerify:   true,
			},
		},
	})
}

func TestAccCloudflareDeviceDexTest_HTTP(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	name := fmt.Sprintf("cloudflare_zero_trust_dex_test.%s", rnd)
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	sharedChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(name, consts.AccountIDSchemaKey, accountID),
		resource.TestCheckResourceAttr(name, "name", rnd),
		resource.TestCheckResourceAttr(name, "interval", "0h30m0s"),
		resource.TestCheckResourceAttr(name, "enabled", "true"),
		resource.TestCheckResourceAttr(name, "targeted", "false"),
		resource.TestCheckResourceAttr(name, "data.kind", "http"),
		resource.TestCheckResourceAttr(name, "data.method", "GET"),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudflareDeviceDexTestsHttp(accountID, rnd, "https://dash.cloudflare.com/home", "My Test"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test"),
						resource.TestCheckResourceAttr(name, "data.host", "https://dash.cloudflare.com/home"))...,
				),
			},
			// Update test in place
			{
				Config: testAccCloudflareDeviceDexTestsHttp(accountID, rnd, "https://dash.cloudflare.com/home", "My Test Updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("description"), knownvalue.StringExact("My Test Updated")),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "https://dash.cloudflare.com/home"),
					)...,
				),
			},
			{
				Config: testAccCloudflareDeviceDexTestsHttp(accountID, rnd, "https://one.dash.cloudflare.com/home/quick-start", "My Test Updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "https://one.dash.cloudflare.com/home/quick-start"),
					)...,
				),
			},
			{
				ResourceName:        name,
				ImportStateIdPrefix: fmt.Sprintf("%s/", accountID),
				ImportState:         true,
				ImportStateVerify:   true,
			},
		},
	})
}

func TestAccUpgradeZeroTrustDexTest_FromPublishedV5(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	config := testAccCloudflareDeviceDexTestsTraceroute(accountID, rnd, "dash.cloudflare.com", "My Test")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"cloudflare": {
						Source:            "cloudflare/cloudflare",
						VersionConstraint: "5.16.0",
					},
				},
				Config: config,
			},
			{
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccCloudflareDeviceDexTest_TracerouteTargeted(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	ruleRnd := utils.GenerateRandomResourceName()
	name := fmt.Sprintf("cloudflare_zero_trust_dex_test.%s", rnd)
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	sharedChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(name, consts.AccountIDSchemaKey, accountID),
		resource.TestCheckResourceAttr(name, "name", rnd),
		resource.TestCheckResourceAttr(name, "interval", "0h30m0s"),
		resource.TestCheckResourceAttr(name, "enabled", "true"),
		resource.TestCheckResourceAttr(name, "targeted", "true"),
		resource.TestCheckResourceAttr(name, "data.kind", "traceroute"),
		resource.TestCheckResourceAttr(name, "target_policies.#", "1"),
		resource.TestCheckResourceAttrSet(name, "target_policies.0.id"),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create test
			{
				Config: testAccCloudflareDeviceDexTestsTracerouteTargeted(accountID, rnd, "dash.cloudflare.com", "My Test", ruleRnd, `group_policy_id == \"bd2f8f7b-d0b0-4d24-ba2b-bdfdf244d9f9\"`, "My Rule"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test"),
						resource.TestCheckResourceAttr(name, "data.host", "dash.cloudflare.com"))...,
				),
			},
			// Update test in place
			{
				Config: testAccCloudflareDeviceDexTestsTracerouteTargeted(accountID, rnd, "dash.cloudflare.com", "My Test Updated", ruleRnd, `group_policy_id == \"bd2f8f7b-d0b0-4d24-ba2b-bdfdf244d9f9\"`, "My Rule"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("description"), knownvalue.StringExact("My Test Updated")),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "dash.cloudflare.com"),
					)...,
				),
			},
			// // Update test with replace
			{
				Config: testAccCloudflareDeviceDexTestsTracerouteTargeted(accountID, rnd, "1.1.1.1", "My Test Updated", ruleRnd, `group_policy_id == \"bd2f8f7b-d0b0-4d24-ba2b-bdfdf244d9f9\"`, "My Rule"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "1.1.1.1"),
					)...,
				),
			},
			// import resource
			{
				ResourceName:        name,
				ImportStateIdPrefix: fmt.Sprintf("%s/", accountID),
				ImportState:         true,
				ImportStateVerify:   true,
			},
		},
	})
}

func TestAccCloudflareDeviceDexTest_HTTPTargeted(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	ruleRnd := utils.GenerateRandomResourceName()
	name := fmt.Sprintf("cloudflare_zero_trust_dex_test.%s", rnd)
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	sharedChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(name, consts.AccountIDSchemaKey, accountID),
		resource.TestCheckResourceAttr(name, "name", rnd),
		resource.TestCheckResourceAttr(name, "interval", "0h30m0s"),
		resource.TestCheckResourceAttr(name, "enabled", "true"),
		resource.TestCheckResourceAttr(name, "data.kind", "http"),
		resource.TestCheckResourceAttr(name, "data.method", "GET"),
		resource.TestCheckResourceAttr(name, "targeted", "true"),
		resource.TestCheckResourceAttr(name, "target_policies.#", "1"),
		resource.TestCheckResourceAttrSet(name, "target_policies.0.id"),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudflareDeviceDexTestsHttpTargeted(accountID, rnd, "https://dash.cloudflare.com/home", "My Test", ruleRnd, `group_policy_id == \"bd2f8f7b-d0b0-4d24-ba2b-bdfdf244d9f9\"`, "My Rule"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test"),
						resource.TestCheckResourceAttr(name, "data.host", "https://dash.cloudflare.com/home"))...,
				),
			},
			// Update test in place
			{
				Config: testAccCloudflareDeviceDexTestsHttpTargeted(accountID, rnd, "https://dash.cloudflare.com/home", "My Test Updated", ruleRnd, `group_policy_id == \"bd2f8f7b-d0b0-4d24-ba2b-bdfdf244d9f9\"`, "My Rule"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("description"), knownvalue.StringExact("My Test Updated")),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "https://dash.cloudflare.com/home"),
					)...,
				),
			},
			{
				Config: testAccCloudflareDeviceDexTestsHttpTargeted(accountID, rnd, "https://one.dash.cloudflare.com/home/quick-start", "My Test Updated", ruleRnd, `group_policy_id == \"bd2f8f7b-d0b0-4d24-ba2b-bdfdf244d9f9\"`, "My Rule"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					append(
						sharedChecks,
						resource.TestCheckResourceAttr(name, "description", "My Test Updated"),
						resource.TestCheckResourceAttr(name, "data.host", "https://one.dash.cloudflare.com/home/quick-start"),
					)...,
				),
			},
			{
				ResourceName:        name,
				ImportStateIdPrefix: fmt.Sprintf("%s/", accountID),
				ImportState:         true,
				ImportStateVerify:   true,
			},
		},
	})
}

func testAccCloudflareDeviceDexTestsHttp(accountID, rnd, host, description string) string {
	return acctest.LoadTestCase("devicedextestshttp.tf", rnd, accountID, host, description)
}

func testAccCloudflareDeviceDexTestsTraceroute(accountID, rnd, target, description string) string {
	return acctest.LoadTestCase("devicedexteststraceroute.tf", rnd, accountID, target, description)
}

func testAccCloudflareDeviceDexTestsHttpTargeted(accountID, rnd, host, description, ruleName, match, ruleDescription string) string {
	return acctest.LoadTestCase("devicedextestshttptargeted.tf", rnd, accountID, host, description, ruleName, match, ruleDescription)
}

func testAccCloudflareDeviceDexTestsTracerouteTargeted(accountID, rnd, target, description, ruleName, match, ruleDescription string) string {
	return acctest.LoadTestCase("devicedexteststraceroutetargeted.tf", rnd, accountID, target, description, ruleName, match, ruleDescription)
}
