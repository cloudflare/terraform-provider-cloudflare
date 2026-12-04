package zero_trust_organization_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// PIV authenticators must be accepted by both the provider schema and API.
// Exercise both writes and fresh reads; testing mfa_piv_key_requirements alone
// does not cover the allowed_authenticators enum.
func TestAccCloudflareAccessOrganization_MfaAuthenticatorsPivKey(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	name := "cloudflare_zero_trust_organization." + rnd
	dataName := "data.cloudflare_zero_trust_organization." + rnd
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	config := func(authenticators, orgName string) string {
		return acctest.LoadTestCase("accessorganizationconfigmfaauthenticators.tf", rnd, accountID, testAuthDomain(), authenticators, orgName)
	}
	check := func(authenticators ...string) resource.TestCheckFunc {
		checks := []resource.TestCheckFunc{}
		for _, address := range []string{name, dataName} {
			checks = append(checks,
				resource.TestCheckResourceAttr(address, "mfa_config.allowed_authenticators.#", fmt.Sprint(len(authenticators))),
				resource.TestCheckResourceAttr(address, "mfa_config.session_duration", "24h"),
			)
			for i, authenticator := range authenticators {
				checks = append(checks, resource.TestCheckResourceAttr(address, fmt.Sprintf("mfa_config.allowed_authenticators.%d", i), authenticator))
			}
		}
		return resource.ComposeTestCheckFunc(checks...)
	}
	pivOnly := config(`"piv_key"`, "PIV MFA organization")
	mixed := config(`"totp", "piv_key"`, "PIV MFA organization")
	renamed := config(`"totp", "piv_key"`, "PIV MFA organization renamed")
	emptyPlan := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: pivOnly, Check: check("piv_key")},
			{Config: pivOnly, ConfigPlanChecks: emptyPlan},
			{Config: mixed, Check: check("totp", "piv_key")},
			{Config: mixed, ConfigPlanChecks: emptyPlan},
			{Config: renamed, Check: check("totp", "piv_key")},
			{Config: renamed, ConfigPlanChecks: emptyPlan},
			{
				ResourceName:  name,
				ImportState:   true,
				ImportStateId: accountID,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					attrs := states[0].Attributes
					for key, want := range map[string]string{
						"mfa_config.allowed_authenticators.#": "2",
						"mfa_config.allowed_authenticators.0": "totp",
						"mfa_config.allowed_authenticators.1": "piv_key",
						"mfa_config.session_duration":         "24h",
					} {
						if got := attrs[key]; got != want {
							return fmt.Errorf("imported %s = %q, want %q", key, got, want)
						}
					}
					return nil
				},
			},
		},
	})
}
