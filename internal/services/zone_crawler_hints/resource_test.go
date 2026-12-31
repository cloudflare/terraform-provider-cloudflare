package zone_crawler_hints_test

import (
	"context"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers("cloudflare_zone_crawler_hints", &resource.Sweeper{
		Name: "cloudflare_zone_crawler_hints",
		F:    testSweepCloudflareZoneCrawlerHints,
	})
}

func testSweepCloudflareZoneCrawlerHints(r string) error {
	ctx := context.Background()
	// Crawler Hints is one setting per zone, so nothing accumulates.
	// No sweeping required.
	tflog.Info(ctx, "Zone Crawler Hints doesn't require sweeping (zone setting)")
	return nil
}

// The write endpoint may refuse API tokens, so this test needs a global API key
// (CLOUDFLARE_API_KEY and CLOUDFLARE_EMAIL). It ends with the setting off,
// Cloudflare's default, because destroy does not change it.
func TestAccCloudflareZoneCrawlerHints_Basic(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	name := "cloudflare_zone_crawler_hints." + rnd
	dataName := "data." + name

	step := func(enabled string) resource.TestStep {
		return resource.TestStep{
			Config: acctest.LoadTestCase("basic.tf", rnd, zoneID, enabled),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(name, consts.ZoneIDSchemaKey, zoneID),
				resource.TestCheckResourceAttr(name, "id", zoneID),
				resource.TestCheckResourceAttr(name, "enabled", enabled),
				resource.TestCheckResourceAttr(dataName, "enabled", enabled),
			),
		}
	}

	// Not parallel: every test of this resource changes the same zone setting.
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck_ZoneID(t)
			acctest.TestAccPreCheck_APIKey(t)
			acctest.TestAccPreCheck_Email(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			step("true"),
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateId:     zoneID,
				ImportStateVerify: true,
			},
			step("false"),
		},
	})
}
