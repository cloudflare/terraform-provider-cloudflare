package security_insights_configuration_test

import (
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCloudflareSecurityInsightsConfigurationDataSource_Basic(t *testing.T) {
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	rnd := utils.GenerateRandomResourceName()
	name := "data.cloudflare_security_insights_configuration." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSecurityInsightsConfigurationDataSourceConfig(rnd, accountID, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", accountID),
					resource.TestCheckResourceAttr(name, "account_id", accountID),
					resource.TestCheckResourceAttr(name, "scans_enabled", "true"),
				),
			},
			{
				Config: testAccSecurityInsightsConfigurationDataSourceConfig(rnd, accountID, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", accountID),
					resource.TestCheckResourceAttr(name, "account_id", accountID),
					resource.TestCheckResourceAttr(name, "scans_enabled", "false"),
				),
			},
		},
	})
}

func testAccSecurityInsightsConfigurationDataSourceConfig(rnd, accountID string, scansEnabled bool) string {
	return acctest.LoadTestCase("datasource_basic.tf", rnd, accountID, scansEnabled)
}
