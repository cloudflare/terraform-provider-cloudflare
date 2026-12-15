package email_routing_catch_all_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/email_routing"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers("cloudflare_email_routing_catch_all", &resource.Sweeper{
		Name: "cloudflare_email_routing_catch_all",
		F: func(region string) error {
			ctx := context.Background()
			client := acctest.SharedClient()
			zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")

			if zoneID == "" {
				tflog.Info(ctx, "Skipping email routing catch-all sweep: CLOUDFLARE_ZONE_ID not set")
				return nil
			}

			// Get the catch-all rule
			catchAll, err := client.EmailRouting.Rules.CatchAlls.Get(ctx, email_routing.RuleCatchAllGetParams{
				ZoneID: cloudflare.F(zoneID),
			})
			if err != nil {
				tflog.Error(ctx, fmt.Sprintf("Failed to fetch email routing catch-all: %s", err))
				return fmt.Errorf("failed to fetch email routing catch-all: %w", err)
			}

			// Disable the catch-all rule if it's enabled
			if catchAll.Enabled {
				tflog.Info(ctx, fmt.Sprintf("Disabling email routing catch-all rule (zone: %s)", zoneID))
				actionParams := make([]email_routing.CatchAllActionParam, 0)
				for _, action := range catchAll.Actions {
					actionParams = append(actionParams, email_routing.CatchAllActionParam{
						Type:  cloudflare.F(action.Type),
						Value: cloudflare.F(action.Value),
					})
				}
				matcherParams := make([]email_routing.CatchAllMatcherParam, 0)
				for _, matcher := range catchAll.Matchers {
					matcherParams = append(matcherParams, email_routing.CatchAllMatcherParam{
						Type: cloudflare.F(matcher.Type),
					})
				}
				_, err := client.EmailRouting.Rules.CatchAlls.Update(ctx, email_routing.RuleCatchAllUpdateParams{
					ZoneID:   cloudflare.F(zoneID),
					Actions:  cloudflare.F(actionParams),
					Matchers: cloudflare.F(matcherParams),
					Enabled:  cloudflare.F(email_routing.RuleCatchAllUpdateParamsEnabledFalse),
				})
				if err != nil {
					tflog.Error(ctx, fmt.Sprintf("Failed to disable email routing catch-all: %s", err))
					return fmt.Errorf("failed to disable email routing catch-all: %w", err)
				}
				tflog.Info(ctx, "Disabled email routing catch-all rule")
			} else {
				tflog.Info(ctx, "Email routing catch-all rule is already disabled")
			}

			return nil
		},
	})
}

// The forward destination must be verified in the test account; it comes from
// CLOUDFLARE_EMAIL_ROUTING_DESTINATION_ADDRESS (see acctest.TestAccPreCheck_EmailRoutingDestinationAddress).
func testEmailRoutingRuleCatchAllConfig(resourceID, zoneID string, enabled bool) string {
	return acctest.LoadTestCase("emailroutingrulecatchallconfig.tf", resourceID, zoneID, enabled, os.Getenv(consts.EmailRoutingDestinationAddressEnvVarKey))
}

func TestAccCloudflareEmailRoutingCatchAll(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	name := "cloudflare_email_routing_catch_all." + rnd
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t); acctest.TestAccPreCheck_EmailRoutingDestinationAddress(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testEmailRoutingRuleCatchAllConfig(rnd, zoneID, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, consts.ZoneIDSchemaKey, zoneID),
					resource.TestCheckResourceAttr(name, "name", "terraform rule catch all"),

					resource.TestCheckResourceAttr(name, "matchers.0.type", "all"),

					resource.TestCheckResourceAttr(name, "actions.0.type", "forward"),
					resource.TestCheckResourceAttr(name, "actions.0.value.#", "1"),
					resource.TestCheckResourceAttr(name, "actions.0.value.0", os.Getenv(consts.EmailRoutingDestinationAddressEnvVarKey)),
				),
			},
		},
	})
}

func TestAccUpgradeEmailRoutingCatchAll_FromPublishedV5(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")

	config := testEmailRoutingRuleCatchAllConfig(rnd, zoneID, true)

	resource.Test(t, resource.TestCase{
		PreCheck: func() { acctest.TestAccPreCheck(t); acctest.TestAccPreCheck_EmailRoutingDestinationAddress(t) },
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
