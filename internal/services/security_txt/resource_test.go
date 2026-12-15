package security_txt_test

import (
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/security_txt"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccCloudflareSecurityTxt_Basic(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	name := "cloudflare_security_txt." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_ZoneID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("basic.tf", rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", zoneID),
					resource.TestCheckResourceAttr(name, "zone_id", zoneID),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "contact.#", "1"),
					resource.TestCheckResourceAttr(name, "contact.0", "mailto:security@cloudflare.invalid"),
					resource.TestCheckResourceAttr(name, "expires", "2027-12-31T00:00:00Z"),
				),
			},
			{
				Config: acctest.LoadTestCase("basic_update.tf", rnd, zoneID),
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
			{
				// Check import works correctly
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccCloudflareSecurityTxt_NullableFields(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	name := "cloudflare_security_txt." + rnd

	// Check that clearing nullable/optional fields sets the values back to defaults.
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_ZoneID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("basic_update.tf", rnd, zoneID),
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
			{
				Config: acctest.LoadTestCase("basic.tf", rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", zoneID),
					resource.TestCheckResourceAttr(name, "zone_id", zoneID),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "contact.#", "1"),
					resource.TestCheckResourceAttr(name, "contact.0", "mailto:security@cloudflare.invalid"),
					resource.TestCheckResourceAttr(name, "expires", "2027-12-31T00:00:00Z"),
					resource.TestCheckResourceAttr(name, "encryption.#", "0"),
					resource.TestCheckResourceAttr(name, "hiring.#", "0"),
					resource.TestCheckResourceAttr(name, "policy.#", "0"),
					resource.TestCheckResourceAttr(name, "canonical.#", "0"),
					resource.TestCheckResourceAttr(name, "acknowledgments.#", "0"),
					resource.TestCheckResourceAttr(name, "preferred_languages", ""),
				),
			},
			{
				// Check import works correctly
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccCloudflareSecurityTxt_ExternalDeletion(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := utils.GenerateRandomResourceName()
	name := "cloudflare_security_txt." + rnd
	client := cloudflare.NewClient()

	// Check that deleting the security.txt file externally is correctly registered:
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_ZoneID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("basic.tf", rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", zoneID),
					resource.TestCheckResourceAttr(name, "zone_id", zoneID),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "contact.#", "1"),
					resource.TestCheckResourceAttr(name, "contact.0", "mailto:security@cloudflare.invalid"),
					resource.TestCheckResourceAttr(name, "expires", "2027-12-31T00:00:00Z"),
				),
				PostApplyFunc: func() {
					// Delete the security.txt config outside of Terraform
					_, err := client.SecurityTXT.Delete(t.Context(), security_txt.SecurityTXTDeleteParams{ZoneID: cloudflare.F(zoneID)})
					if err != nil {
						t.Fatalf("error deleting resource: %v", err)
					}
				},
			},
			{
				// Another apply should recreate the missing configuration.
				Config: acctest.LoadTestCase("basic.tf", rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", zoneID),
					resource.TestCheckResourceAttr(name, "zone_id", zoneID),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "contact.#", "1"),
					resource.TestCheckResourceAttr(name, "contact.0", "mailto:security@cloudflare.invalid"),
					resource.TestCheckResourceAttr(name, "expires", "2027-12-31T00:00:00Z"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							name,
							plancheck.ResourceActionCreate,
						),
						plancheck.ExpectKnownValue(
							name,
							tfjsonpath.New("enabled"),
							knownvalue.Bool(true),
						),
						plancheck.ExpectKnownValue(
							name,
							tfjsonpath.New("contact"),
							knownvalue.ListExact([]knownvalue.Check{
								knownvalue.StringExact("mailto:security@cloudflare.invalid"),
							}),
						),
						plancheck.ExpectKnownValue(
							name,
							tfjsonpath.New("expires"),
							knownvalue.StringExact("2027-12-31T00:00:00Z"),
						),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}
