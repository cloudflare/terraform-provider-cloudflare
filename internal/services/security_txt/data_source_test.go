package security_txt_test

import (
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCloudflareSecurityTxtDataSource_Basic(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	name := "data.cloudflare_security_txt." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_ZoneID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSecurityTxtDataSourceConfig(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", zoneID),
					resource.TestCheckResourceAttr(name, "zone_id", zoneID),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "contact.#", "1"),
					resource.TestCheckResourceAttr(name, "contact.0", "mailto:security@cloudflare.invalid"),
					resource.TestCheckResourceAttr(name, "expires", "2027-12-31T00:00:00Z"),
				),
			},
		},
	})
}

func TestAccCloudflareSecurityTxtDataSource_Full(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	name := "data.cloudflare_security_txt." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_ZoneID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSecurityTxtFullDataSourceConfig(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", zoneID),
					resource.TestCheckResourceAttr(name, "zone_id", zoneID),
					resource.TestCheckResourceAttr(name, "enabled", "false"),
					resource.TestCheckResourceAttr(name, "contact.#", "2"),
					resource.TestCheckResourceAttr(name, "contact.0", "mailto:security@cloudflare.invalid"),
					resource.TestCheckResourceAttr(name, "contact.1", "https://cloudflare.invalid/security-contact.html"),
					resource.TestCheckResourceAttr(name, "expires", "2027-12-31T00:00:00+01:00"),
					resource.TestCheckResourceAttr(name, "encryption.#", "1"),
					resource.TestCheckResourceAttr(name, "encryption.0", "https://cloudflare.invalid/pgp-key.txt"),
					resource.TestCheckResourceAttr(name, "hiring.#", "1"),
					resource.TestCheckResourceAttr(name, "hiring.0", "https://cloudflare.invalid/jobs.html"),
					resource.TestCheckResourceAttr(name, "policy.#", "1"),
					resource.TestCheckResourceAttr(name, "policy.0", "https://cloudflare.invalid/disclosure-policy.html"),
					resource.TestCheckResourceAttr(name, "preferred_languages", "en, es"),
					resource.TestCheckResourceAttr(name, "canonical.#", "1"),
					resource.TestCheckResourceAttr(name, "canonical.0", "https://cloudflare.invalid/.well-known/security.txt"),
					resource.TestCheckResourceAttr(name, "acknowledgments.#", "1"),
					resource.TestCheckResourceAttr(name, "acknowledgments.0", "https://cloudflare.invalid/hall-of-fame.html"),
				),
			},
		},
	})
}

func testAccSecurityTxtDataSourceConfig(rnd, zoneID string) string {
	return acctest.LoadTestCase("datasource_basic.tf", rnd, zoneID)
}

func testAccSecurityTxtFullDataSourceConfig(rnd, zoneID string) string {
	return acctest.LoadTestCase("datasource_full.tf", rnd, zoneID)
}
