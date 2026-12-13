package zero_trust_gateway_policy_test

import (
	"strings"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// An in-place update plans the attributes a PUT doesn't change from state,
// including the ones that are null on the account's own rules, and leaves
// the ones the service changes on update unknown. The fake returns the same
// stable values, so apply doesn't report an inconsistent result.
func TestZeroTrustGatewayPolicy_UpdatePlansStableComputedAttributesFromState(t *testing.T) {
	serveFakeGatewayRules(t)
	config := gatewayPolicyConfig("")
	renamed := strings.Replace(config, `name        = "block example"`, `name        = "block example renamed"`, 1)
	if renamed == config {
		t.Fatal("rename did not change the config")
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config: renamed,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(gatewayPolicyAddr, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("created_at"), knownvalue.StringExact("2026-11-05T10:00:00Z")),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("precedence"), knownvalue.Int64Exact(1000)),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("source_account"), knownvalue.StringExact("699d98642c564d2e855e9661899b7252")),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("read_only"), knownvalue.Null()),
						plancheck.ExpectKnownValue(gatewayPolicyAddr, tfjsonpath.New("deleted_at"), knownvalue.Null()),
						plancheck.ExpectUnknownValue(gatewayPolicyAddr, tfjsonpath.New("sharable")),
						plancheck.ExpectUnknownValue(gatewayPolicyAddr, tfjsonpath.New("warning_status")),
						plancheck.ExpectUnknownValue(gatewayPolicyAddr, tfjsonpath.New("version")),
						plancheck.ExpectUnknownValue(gatewayPolicyAddr, tfjsonpath.New("updated_at")),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "name", "block example renamed"),
					resource.TestCheckResourceAttr(gatewayPolicyAddr, "version", "2"),
				),
			},
			{
				Config: renamed,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// warning_status is computed on every render, so an update that changes it
// must plan it unknown.
func TestZeroTrustGatewayPolicy_UpdateLeavesWarningStatusUnknown(t *testing.T) {
	serveFakeGatewayRules(t)
	withHost := strings.Replace(gatewayPolicyConfig(""), `filters     = ["dns"]
  traffic     = "any(dns.domains[*] == \"example.com\")"`, `filters     = ["http"]
  traffic     = "http.request.host == \"example.com\""`, 1)
	withoutHost := strings.Replace(withHost, `http.request.host == \"example.com\"`, `any(http.request.domains[*] == \"example.com\")`, 1)
	if withHost == gatewayPolicyConfig("") || withoutHost == withHost {
		t.Fatal("traffic replacement did not change the config")
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: withHost,
				Check:  resource.TestCheckResourceAttr(gatewayPolicyAddr, "warning_status", "host selector is disabled for this account"),
			},
			{
				Config: withoutHost,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectUnknownValue(gatewayPolicyAddr, tfjsonpath.New("warning_status")),
					},
				},
				Check: resource.TestCheckNoResourceAttr(gatewayPolicyAddr, "warning_status"),
			},
			{
				Config: withoutHost,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
