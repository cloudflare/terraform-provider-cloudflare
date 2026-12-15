package workers_cron_trigger_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/workers"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers("cloudflare_workers_cron_trigger", &resource.Sweeper{
		Name: "cloudflare_workers_cron_trigger",
		F:    testSweepCloudflareWorkersCronTrigger,
	})
}

func testSweepCloudflareWorkersCronTrigger(r string) error {
	ctx := context.Background()
	// Workers Cron Trigger is a worker script-level configuration.
	// When worker scripts are swept, cron triggers are cleaned up automatically.
	// No sweeping required.
	tflog.Info(ctx, "Workers Cron Trigger doesn't require sweeping (worker script configuration)")
	return nil
}

func TestAccCloudflareWorkerCronTrigger_Basic(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	name := fmt.Sprintf("cloudflare_workers_cron_trigger.%s", rnd)
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudflareWorkerCronTriggerConfigBasic(rnd, accountID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "script_name", "mute-truth-fdb1"),
					resource.TestCheckResourceAttr(name, "schedules.#", "2"),
				),
			},
		},
	})
}

func testAccCloudflareWorkerCronTriggerConfigBasic(rnd, accountID string) string {
	return acctest.LoadTestCase("workercrontriggerconfigbasic.tf", rnd, accountID)
}

// Schedules changed or removed outside Terraform show up in the next plan, and
// import reads them (GH-7484).
func TestAccCloudflareWorkerCronTrigger_RefreshAndImport(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	name := fmt.Sprintf("cloudflare_workers_cron_trigger.%s", rnd)
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	config := func(cron string) string {
		return acctest.LoadTestCase("workercrontriggerrefresh.tf", rnd, accountID, cron)
	}
	replaceSchedules := func(crons ...string) func() {
		return func() {
			body := []workers.ScriptScheduleUpdateParamsBody{}
			for _, cron := range crons {
				body = append(body, workers.ScriptScheduleUpdateParamsBody{Cron: cloudflare.F(cron)})
			}
			_, err := acctest.SharedClient().Workers.Scripts.Schedules.Update(context.Background(), rnd, workers.ScriptScheduleUpdateParams{AccountID: cloudflare.F(accountID), Body: body})
			if err != nil {
				t.Fatalf("change schedules outside Terraform: %s", err)
			}
		}
	}
	expectUpdate := resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}}
	expectEmpty := resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("0 0 1 1 *"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "schedules.#", "2"),
					resource.TestCheckResourceAttr(name, "schedules.0.cron", "0 0 1 1 *"),
					resource.TestCheckResourceAttr(name, "schedules.1.cron", "10 7 * * mon-fri"),
				),
			},
			{Config: config("0 0 1 1 *"), PlanOnly: true, ConfigPlanChecks: expectEmpty},
			{Config: config("0 0 1 1 *"), PreConfig: replaceSchedules("0 12 1 1 *"), PlanOnly: true, ExpectNonEmptyPlan: true, ConfigPlanChecks: expectUpdate},
			{Config: config("0 0 1 1 *"), Check: resource.TestCheckResourceAttr(name, "schedules.#", "2")},
			{Config: config("0 0 1 1 *"), PlanOnly: true, ConfigPlanChecks: expectEmpty},
			{Config: config("0 0 1 1 *"), PreConfig: replaceSchedules(), PlanOnly: true, ExpectNonEmptyPlan: true, ConfigPlanChecks: expectUpdate},
			{Config: config("0 0 1 1 *"), Check: resource.TestCheckResourceAttr(name, "schedules.#", "2")},
			// Import has no prior state to take the order from, and the API
			// returns schedules in no set order, so check them as a set.
			{
				ResourceName:        name,
				ImportState:         true,
				ImportStateIdPrefix: fmt.Sprintf("%s/", accountID),
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("imported %d resources, want 1", len(states))
					}
					attrs := states[0].Attributes
					crons := map[string]bool{}
					for i := 0; i < 2; i++ {
						crons[attrs[fmt.Sprintf("schedules.%d.cron", i)]] = true
					}
					if attrs["schedules.#"] != "2" || !crons["0 0 1 1 *"] || !crons["10 7 * * mon-fri"] {
						return fmt.Errorf("imported schedules = %v", attrs)
					}
					return nil
				},
			},
			{
				Config: config("0 6 1 1 *"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "schedules.0.cron", "0 6 1 1 *"),
					resource.TestCheckResourceAttrSet(name, "schedules.0.created_on"),
				),
			},
			{Config: config("0 6 1 1 *"), PlanOnly: true, ConfigPlanChecks: expectEmpty},
		},
	})
}

func TestAccUpgradeWorkersCronTrigger_FromPublishedV5(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	config := testAccCloudflareWorkerCronTriggerConfigBasic(rnd, accountID)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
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
