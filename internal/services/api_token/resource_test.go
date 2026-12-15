package api_token_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/user"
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
	resource.AddTestSweepers("cloudflare_api_token", &resource.Sweeper{
		Name: "cloudflare_api_token",
		F:    testSweepCloudflareAPIToken,
	})
}

func testSweepCloudflareAPIToken(r string) error {
	ctx := context.Background()
	client := acctest.SharedClient()

	// List all API tokens
	tokens, err := client.User.Tokens.List(ctx, user.TokenListParams{})
	if err != nil {
		tflog.Error(ctx, fmt.Sprintf("Failed to fetch API tokens: %s", err))
		return err
	}
	if len(tokens.Result) == 0 {
		tflog.Info(ctx, "No Cloudflare API tokens to sweep")
		return nil
	}

	for _, token := range tokens.Result {
		if !utils.ShouldSweepResource(token.Name) {
			continue
		}

		tflog.Info(ctx, fmt.Sprintf("Deleting API token: %s (%s)", token.Name, token.ID))
		_, err := client.User.Tokens.Delete(ctx, token.ID)
		if err != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to delete API token %s (%s): %s", token.Name, token.ID, err))
			continue
		}
		tflog.Info(ctx, fmt.Sprintf("Deleted API token: %s (%s)", token.Name, token.ID))
	}

	return nil
}

func testAccCheckCloudflareAPITokenDestroy(s *terraform.State) error {
	client := acctest.SharedClient()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "cloudflare_api_token" {
			continue
		}

		tokenID := rs.Primary.ID
		_, err := client.User.Tokens.Get(context.Background(), tokenID)
		if err == nil {
			return fmt.Errorf("API token %s still exists", tokenID)
		}
	}

	return nil
}

func TestAccAPIToken_Basic(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_api_token.test_account_token"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-without-condition.tf", rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(1)),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rnd),
					// Verify conditions are not set (ConfigStateChecks can't easily check for absence)
					resource.TestCheckNoResourceAttr(resourceName, "condition.request_ip.0.in"),
					resource.TestCheckNoResourceAttr(resourceName, "condition.request_ip.0.not_in"),
				),
			},
			{
				Config: acctest.LoadTestCase("api_token-without-condition.tf", rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config: acctest.LoadTestCase("api_token-without-condition.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(1)),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rnd+"-updated"),
					// Verify conditions still not set
					resource.TestCheckNoResourceAttr(resourceName, "condition.request_ip.0.in"),
					resource.TestCheckNoResourceAttr(resourceName, "condition.request_ip.0.not_in"),
				),
			},
			{
				Config: acctest.LoadTestCase("api_token-without-condition.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			// Import step
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"}, // API token value is not returned by the API
			},
		},
	})
}

func TestAccAPIToken_SetIndividualCondition(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_api_token.test_account_token"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-with-individual-condition.tf", rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in").AtSliceIndex(0), knownvalue.StringExact("192.0.2.1/32")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rnd),
					resource.TestCheckResourceAttr(resourceName, "condition.request_ip.in.0", "192.0.2.1/32"),
					resource.TestCheckNoResourceAttr(resourceName, "condition.request_ip.not_in"),
				),
			},
			{
				Config: acctest.LoadTestCase("api_token-with-individual-condition.tf", rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			// Import step
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"}, // API token value is not returned by the API
			},
		},
	})
}

func TestAccAPIToken_SetAllCondition(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_api_token.test_account_token"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-with-all-condition.tf", rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					// Validate "in" condition
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in").AtSliceIndex(0), knownvalue.StringExact("192.0.2.1/32")),
					// Validate "not_in" condition
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("not_in"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("not_in").AtSliceIndex(0), knownvalue.StringExact("198.51.100.1/32")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rnd),
					resource.TestCheckResourceAttr(resourceName, "condition.request_ip.in.0", "192.0.2.1/32"),
					resource.TestCheckResourceAttr(resourceName, "condition.request_ip.not_in.0", "198.51.100.1/32"),
				),
			},
			{
				Config: acctest.LoadTestCase("api_token-with-all-condition.tf", rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			// Import step
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"}, // API token value is not returned by the API
			},
		},
	})
}

func TestAccAPIToken_TokenTTL(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_api_token.test_account_token"

	oneDaysFromNow := time.Now().UTC().AddDate(0, 0, 1)
	expireTime := oneDaysFromNow.Format(time.RFC3339)
	twoDaysFromNow := time.Now().UTC().AddDate(0, 0, 2)
	updatedExpireTime := twoDaysFromNow.Format(time.RFC3339)
	notBefore := "2018-07-01T05:20:00Z"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-with-ttl.tf", rnd, expireTime),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("not_before"), knownvalue.StringExact(notBefore)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.StringExact(expireTime)),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rnd),
					resource.TestCheckResourceAttr(resourceName, "not_before", notBefore),
					resource.TestCheckResourceAttr(resourceName, "expires_on", expireTime),
				),
			},
			{
				Config: acctest.LoadTestCase("api_token-with-ttl.tf", rnd, expireTime),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config: acctest.LoadTestCase("api_token-with-ttl.tf", rnd, updatedExpireTime),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.StringExact(updatedExpireTime)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("not_before"), knownvalue.StringExact(notBefore)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.StringExact(updatedExpireTime)),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rnd),
					resource.TestCheckResourceAttr(resourceName, "not_before", notBefore),
					resource.TestCheckResourceAttr(resourceName, "expires_on", updatedExpireTime),
				),
			},
			// Import step
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"}, // API token value is not returned by the API
			},
		},
	})
}

// checkPermissionGroupIDsUnchanged verifies that the set of permission group
// IDs at policies[policyIdx] matches expectedIDs regardless of order.
func checkPermissionGroupIDsUnchanged(resourceName string, policyIdx int, expectedIDs *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		var actualIDs []string
		for i := 0; ; i++ {
			key := fmt.Sprintf("policies.%d.permission_groups.%d.id", policyIdx, i)
			val, ok := rs.Primary.Attributes[key]
			if !ok {
				break
			}
			actualIDs = append(actualIDs, val)
		}
		if len(*expectedIDs) == 0 {
			*expectedIDs = make([]string, len(actualIDs))
			copy(*expectedIDs, actualIDs)
			return nil
		}
		if len(actualIDs) != len(*expectedIDs) {
			return fmt.Errorf("permission_groups count changed: expected %d, got %d", len(*expectedIDs), len(actualIDs))
		}
		expected := make(map[string]bool, len(*expectedIDs))
		for _, id := range *expectedIDs {
			expected[id] = true
		}
		for _, id := range actualIDs {
			if !expected[id] {
				return fmt.Errorf("unexpected permission_group ID %s; expected one of %v", id, *expectedIDs)
			}
		}
		return nil
	}
}

// checkAllPolicyPermGroupIDsUnchanged verifies that the combined set of
// permission group IDs across all policies is unchanged (order-insensitive).
func checkAllPolicyPermGroupIDsUnchanged(resourceName string, expectedIDs *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		var actualIDs []string
		for pi := 0; ; pi++ {
			found := false
			for pgi := 0; ; pgi++ {
				key := fmt.Sprintf("policies.%d.permission_groups.%d.id", pi, pgi)
				val, ok := rs.Primary.Attributes[key]
				if !ok {
					break
				}
				found = true
				actualIDs = append(actualIDs, val)
			}
			if !found {
				break
			}
		}
		if len(*expectedIDs) == 0 {
			*expectedIDs = make([]string, len(actualIDs))
			copy(*expectedIDs, actualIDs)
			return nil
		}
		if len(actualIDs) != len(*expectedIDs) {
			return fmt.Errorf("total permission_group count changed: expected %d, got %d", len(*expectedIDs), len(actualIDs))
		}
		expected := make(map[string]int, len(*expectedIDs))
		for _, id := range *expectedIDs {
			expected[id]++
		}
		for _, id := range actualIDs {
			if expected[id] <= 0 {
				return fmt.Errorf("unexpected permission_group ID %s; expected IDs: %v", id, *expectedIDs)
			}
			expected[id]--
		}
		return nil
	}
}

// Test that reordering permission_groups in HCL is handled correctly.
// `policies` and `permission_groups` are declared as ListNestedAttribute, so
// the framework reports a planned update whenever the HCL ordering differs
// from prior state. The provider tolerates this: after apply, state ends up
// in the new HCL order, the API call is content-equivalent, and the
// underlying set of permission group IDs is preserved across the reorder.
// `checkPermissionGroupIDsUnchanged` verifies the latter across all steps.
func TestAccAPIToken_PermissionGroupOrder(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_api_token.test_account_token"

	var permGroupIDs []string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order1.tf", rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies").AtSliceIndex(0).AtMapKey("permission_groups"), knownvalue.ListSizeExact(2)),
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDs),
			},
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order2.tf", rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDs),
			},
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order2.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies").AtSliceIndex(0).AtMapKey("permission_groups"), knownvalue.ListSizeExact(2)),
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDs),
			},
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order1.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDs),
			},
			// Import step. `policies` is ignored because import has no prior state
			// and uses the API's canonical order, which may differ from the last
			// applied HCL order.
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value", "policies"},
			},
		},
	})

	// Reverse-order variant
	var permGroupIDsReverse []string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order2.tf", rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies").AtSliceIndex(0).AtMapKey("permission_groups"), knownvalue.ListSizeExact(2)),
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDsReverse),
			},
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order1.tf", rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDsReverse),
			},
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order1.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies").AtSliceIndex(0).AtMapKey("permission_groups"), knownvalue.ListSizeExact(2)),
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDsReverse),
			},
			{
				Config: acctest.LoadTestCase("api_token-permissiongroup-order2.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkPermissionGroupIDsUnchanged(resourceName, 0, &permGroupIDsReverse),
			},
			// Import step
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value", "policies"},
			},
		},
	})
}

// Test that reordering policies in HCL is handled correctly. Same rationale
// as TestAccAPIToken_PermissionGroupOrder: List schema means reorder shows a
// planned update, but the set of permission group IDs across all policies is
// preserved (asserted via checkAllPolicyPermGroupIDsUnchanged).
func TestAccAPIToken_PolicyOrder(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_api_token.test_account_token"

	var allPermGroupIDs []string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-policy-order1.tf", rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(2)),
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDs),
			},
			{
				Config: acctest.LoadTestCase("api_token-policy-order2.tf", rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDs),
			},
			{
				Config: acctest.LoadTestCase("api_token-policy-order2.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(2)),
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDs),
			},
			{
				Config: acctest.LoadTestCase("api_token-policy-order1.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDs),
			},
			// Import step. `policies` is ignored because import has no prior state
			// and uses the API's canonical order, which may differ from the last
			// applied HCL order.
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value", "policies"},
			},
		},
	})

	// Reverse-order variant
	var allPermGroupIDsReverse []string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-policy-order2.tf", rnd),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(2)),
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDsReverse),
			},
			{
				Config: acctest.LoadTestCase("api_token-policy-order1.tf", rnd),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDsReverse),
			},
			{
				Config: acctest.LoadTestCase("api_token-policy-order1.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(2)),
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDsReverse),
			},
			{
				Config: acctest.LoadTestCase("api_token-policy-order2.tf", rnd+"-updated"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkAllPolicyPermGroupIDsUnchanged(resourceName, &allPermGroupIDsReverse),
			},
			// Import step
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value", "policies"},
			},
		},
	})
}

func TestAccAPIToken_ResourcesFlexible(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	resourceName := "cloudflare_api_token.test_account_token"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-resources-flexible.tf", rnd, accountID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(2)),
				},
			},
			{
				Config: acctest.LoadTestCase("api_token-resources-flexible.tf", rnd, accountID),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config: acctest.LoadTestCase("api_token-resources-flexible.tf", rnd+"-updated", accountID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(2)),
				},
			},
			{
				Config: acctest.LoadTestCase("api_token-resources-flexible.tf", rnd+"-updated", accountID),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			// Import step. `policies` is ignored because import has no prior state
			// and uses the API's canonical order, which may differ from the last
			// applied HCL order.
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value", "policies"},
			},
		},
	})
}

// Because order is not always preserved by the API, there is a danger of
// "inconsistent results" after an apply. This test ensures that we can handle
// complex cases where we have different policies with different perms and
// different resources and that we can correct identify them when they change.
func TestAccApiToken_FullFlexible(t *testing.T) {
	// The fixture uses permission groups that require the CI runner's API
	// credentials to hold "Account API Tokens Write". The test consistently
	// fails in CI with:
	//
	//   400 Bad Request {"errors":[{"code":1001,"message":"Failed common
	//   permission check against resources. (Permission group: \"Account API
	//   Tokens Write\")"}]}
	//
	// This is an account/credential entitlement issue, not a provider bug.
	// Re-enable once the CI credentials have the required permission.
	t.Skip("requires \"Account API Tokens Write\" permission on the CI API credentials; tracked separately")

	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	resourceName := "cloudflare_api_token.test_account_token"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("api_token-full-flexible1.tf", rnd, accountID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(2)),
				},
			},
			{
				Config: acctest.LoadTestCase("api_token-full-flexible2.tf", rnd, accountID),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			// Import step — ignore policies ordering since import uses canonical
			// sort (no prior state) which may differ from the last config order
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value", "policies"},
			},
		},
	})
}

func TestAccAPIToken_CRUD(t *testing.T) {
	// Comprehensive test covering Create, Read, Update, Delete + Import
	rnd := utils.GenerateRandomResourceName()
	resourceName := "cloudflare_api_token.crud_test"

	initialName := rnd + "-initial"
	updatedName := rnd + "-updated"

	// TTL times
	oneDayFromNow := time.Now().UTC().AddDate(0, 0, 1).Format(time.RFC3339)
	twoDaysFromNow := time.Now().UTC().AddDate(0, 0, 2).Format(time.RFC3339)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareAPITokenDestroy,
		Steps: []resource.TestStep{
			// Create and Read
			{
				Config: testAccAPITokenCRUDConfig(initialName, oneDayFromNow, "192.0.2.1/32"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(initialName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.StringExact(oneDayFromNow)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policies"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in").AtSliceIndex(0), knownvalue.StringExact("192.0.2.1/32")),
				},
			},
			// Update name and TTL
			{
				Config: testAccAPITokenCRUDConfig(updatedName, twoDaysFromNow, "192.0.2.1/32"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.StringExact(twoDaysFromNow)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_on"), knownvalue.StringExact(twoDaysFromNow)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in").AtSliceIndex(0), knownvalue.StringExact("192.0.2.1/32")),
				},
			},
			// Update condition
			{
				Config: testAccAPITokenCRUDConfig(updatedName, twoDaysFromNow, "198.51.100.1/32"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in").AtSliceIndex(0), knownvalue.StringExact("198.51.100.1/32")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("condition").AtMapKey("request_ip").AtMapKey("in").AtSliceIndex(0), knownvalue.StringExact("198.51.100.1/32")),
				},
			},
			// Import
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"}, // Token value is write-only
			},
		},
	})
}

func testAccAPITokenCRUDConfig(name, expiresOn, ipCondition string) string {
	return fmt.Sprintf(`
data "cloudflare_api_token_permission_groups_list" "dns_read" {
  name  = "DNS Read"
  scope = "com.cloudflare.api.account.zone"
}

resource "cloudflare_api_token" "crud_test" {
  name       = "%[1]s"
  expires_on = "%[2]s"

  policies = [
    {
      effect = "allow"
      permission_groups = [
        { id = data.cloudflare_api_token_permission_groups_list.dns_read.result[0].id }
      ]
      resources = jsonencode({
        "com.cloudflare.api.account.zone.*" = "*"
	})
    }
  ]

  condition = {
    request_ip = {
      in = ["%[3]s"]
    }
  }
}
`, name, expiresOn, ipCondition)
}

func TestAccUpgradeApiToken_FromPublishedV5(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()

	config := acctest.LoadTestCase("api_token-without-condition.tf", rnd)

	resource.Test(t, resource.TestCase{
		PreCheck: func() { acctest.TestAccPreCheck(t) },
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
