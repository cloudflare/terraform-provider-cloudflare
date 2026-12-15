package zero_trust_access_ai_controls_mcp_portal_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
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
	resource.AddTestSweepers("cloudflare_zero_trust_access_ai_controls_mcp_portal", &resource.Sweeper{
		Name: "cloudflare_zero_trust_access_ai_controls_mcp_portal",
		F:    testSweepCloudflareZeroTrustAccessAIControlsMcpPortal,
	})
}

func testSweepCloudflareZeroTrustAccessAIControlsMcpPortal(r string) error {
	ctx := context.Background()
	client := acctest.SharedClient()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	portalsResp, err := client.ZeroTrust.Access.AIControls.Mcp.Portals.List(
		ctx,
		zero_trust.AccessAIControlMcpPortalListParams{
			AccountID: cloudflare.F(accountID),
		},
	)
	if err != nil {
		tflog.Error(ctx, fmt.Sprintf("Failed to fetch Zero Trust Access AI Controls MCP Portals: %s", err))
		return err
	}

	for _, portal := range portalsResp.Result {
		if !utils.ShouldSweepResource(portal.Name) {
			continue
		}

		tflog.Info(ctx, fmt.Sprintf("Deleting Zero Trust Access AI Controls MCP Portal: %s", portal.ID))
		_, err := client.ZeroTrust.Access.AIControls.Mcp.Portals.Delete(
			ctx,
			portal.ID,
			zero_trust.AccessAIControlMcpPortalDeleteParams{
				AccountID: cloudflare.F(accountID),
			},
		)
		if err != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to delete Zero Trust Access AI Controls MCP Portal %s: %s", portal.ID, err))
		}
	}

	return nil
}

func TestAccZeroTrustAccessAIControlsMcpPortal_basic(t *testing.T) {
	resourceName := "cloudflare_zero_trust_access_ai_controls_mcp_portal.tf-test"
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	domain := os.Getenv("CLOUDFLARE_DOMAIN")
	name1 := "Test Portal"
	name2 := "Updated Test Portal"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareZeroTrustAccessAIControlsMcpPortalDestroy,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: acctest.LoadTestCase("basic.tf", accountID, domain, name1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "id", "tf-test"),
					resource.TestCheckResourceAttr(resourceName, "account_id", accountID),
					resource.TestCheckResourceAttr(resourceName, "hostname", domain),
					resource.TestCheckResourceAttr(resourceName, "name", name1),
				),
			},
			// Update and Read testing
			{
				Config: acctest.LoadTestCase("basic.tf", accountID, domain, name2),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "id", "tf-test"),
					resource.TestCheckResourceAttr(resourceName, "account_id", accountID),
					resource.TestCheckResourceAttr(resourceName, "hostname", domain),
					resource.TestCheckResourceAttr(resourceName, "name", name2),
				),
			},
			// ImportState testing
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("not found: %s", resourceName)
					}
					return fmt.Sprintf("%s/%s", rs.Primary.Attributes["account_id"], rs.Primary.ID), nil
				},
			},
		},
	})
}

// TestAccZeroTrustAccessAIControlsMcpPortal_serversOrder verifies servers list
// ordering. The backend ignores client write order and returns its own order,
// so the provider reorders responses to match plan/state by server_id. That
// must hold regardless of which order the user writes, without perpetual diffs
// or "inconsistent result after apply" errors.
func TestAccZeroTrustAccessAIControlsMcpPortal_serversOrder(t *testing.T) {
	resourceName := "cloudflare_zero_trust_access_ai_controls_mcp_portal.tf-test"
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	domain := os.Getenv("CLOUDFLARE_DOMAIN")
	name := utils.GenerateRandomResourceName()
	srvA := name + "-srv-a"
	srvB := name + "-srv-b"

	expectServers := func(ids ...string) statecheck.StateCheck {
		elems := make([]knownvalue.Check, len(ids))
		for i, id := range ids {
			elems[i] = knownvalue.ObjectPartial(map[string]knownvalue.Check{
				"server_id": knownvalue.StringExact(id),
			})
		}
		return statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("servers"), knownvalue.ListExact(elems))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareZeroTrustAccessAIControlsMcpPortalDestroy,
		Steps: []resource.TestStep{
			// Create with servers in non-canonical order [b, a]. State must keep
			// the configured order even if the API returns [a, b].
			{
				Config:            acctest.LoadTestCase("servers_order_reordered.tf", accountID, domain, name),
				ConfigStateChecks: []statecheck.StateCheck{expectServers(srvB, srvA)},
			},
			// Re-apply identical config: refresh must not reorder, so no diff.
			{
				Config: acctest.LoadTestCase("servers_order_reordered.tf", accountID, domain, name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Reorder servers to [a, b]: list semantics => benign in-place update.
			{
				Config: acctest.LoadTestCase("servers_order.tf", accountID, domain, name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{expectServers(srvA, srvB)},
			},
			// And it converges.
			{
				Config: acctest.LoadTestCase("servers_order.tf", accountID, domain, name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Import round-trips successfully (import sorts servers by server_id,
			// which matches the [a, b] configuration).
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("not found: %s", resourceName)
					}
					return fmt.Sprintf("%s/%s", rs.Primary.Attributes["account_id"], rs.Primary.ID), nil
				},
			},
		},
	})
}

// TestAccZeroTrustAccessAIControlsMcpPortal_onBehalf is the acceptance
// regression test for GitHub #7294. With servers as a set, a stale
// on_behalf = true in state was applied to an arbitrary server and the
// resource never converged. Each server's on_behalf must follow its own
// configuration, and every change must converge to an empty plan.
func TestAccZeroTrustAccessAIControlsMcpPortal_onBehalf(t *testing.T) {
	resourceName := "cloudflare_zero_trust_access_ai_controls_mcp_portal.tf-test"
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	domain := os.Getenv("CLOUDFLARE_DOMAIN")
	name := utils.GenerateRandomResourceName()
	srvA := name + "-srv-a"
	srvB := name + "-srv-b"

	config := func(a, b bool) string {
		return acctest.LoadTestCase("on_behalf.tf", accountID, domain, name, a, b)
	}
	expectOnBehalf := func(a, b bool) statecheck.StateCheck {
		return statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("servers"), knownvalue.ListExact([]knownvalue.Check{
			knownvalue.ObjectPartial(map[string]knownvalue.Check{
				"server_id": knownvalue.StringExact(srvA),
				"on_behalf": knownvalue.Bool(a),
			}),
			knownvalue.ObjectPartial(map[string]knownvalue.Check{
				"server_id": knownvalue.StringExact(srvB),
				"on_behalf": knownvalue.Bool(b),
			}),
		}))
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
	}
	empty := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareZeroTrustAccessAIControlsMcpPortalDestroy,
		Steps: []resource.TestStep{
			// Create with on_behalf = true on both servers.
			{
				Config:            config(true, true),
				ConfigStateChecks: []statecheck.StateCheck{expectOnBehalf(true, true)},
			},
			// The #7294 trigger: switch both to false. Both must be false and
			// no true may be carried onto either server.
			{
				Config:            config(false, false),
				ConfigPlanChecks:  update,
				ConfigStateChecks: []statecheck.StateCheck{expectOnBehalf(false, false)},
			},
			{Config: config(false, false), ConfigPlanChecks: empty},
			// Mixed values stay on the right server.
			{
				Config:            config(true, false),
				ConfigPlanChecks:  update,
				ConfigStateChecks: []statecheck.StateCheck{expectOnBehalf(true, false)},
			},
			{Config: config(true, false), ConfigPlanChecks: empty},
			// Unset uses the API default (true) for every server.
			{
				Config:            acctest.LoadTestCase("servers_order.tf", accountID, domain, name),
				ConfigPlanChecks:  update,
				ConfigStateChecks: []statecheck.StateCheck{expectOnBehalf(true, true)},
			},
			{Config: acctest.LoadTestCase("servers_order.tf", accountID, domain, name), ConfigPlanChecks: empty},
		},
	})
}

func testAccCheckCloudflareZeroTrustAccessAIControlsMcpPortalDestroy(s *terraform.State) error {
	client := acctest.SharedClient()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "cloudflare_zero_trust_access_ai_controls_mcp_portal" {
			continue
		}

		_, err := client.ZeroTrust.Access.AIControls.Mcp.Portals.Read(
			context.Background(),
			rs.Primary.ID,
			zero_trust.AccessAIControlMcpPortalReadParams{
				AccountID: cloudflare.F(accountID),
			},
		)

		if err == nil {
			return fmt.Errorf("Zero Trust Access AI Controls Mcp Portal %s still exists", rs.Primary.ID)
		}
	}

	return nil
}
