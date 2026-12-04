package zero_trust_access_policy_test

import (
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The service leaves an empty purpose_justification_prompt out of its
// responses. A config that sets it to "" plans clean after the apply, and a
// prompt set outside Terraform still shows as drift (GitHub #7478).
func TestAccessPolicyEmptyPurposeJustificationPrompt(t *testing.T) {
	config := accessPolicyConfig(`  purpose_justification_prompt = ""`)
	t.Run("plans clean", func(t *testing.T) {
		serveFakeAccessPolicy(t)
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{Config: config},
				expectEmptyPolicyPlan(config),
			},
		})
	})
	t.Run("prompt set outside Terraform", func(t *testing.T) {
		api := serveFakeAccessPolicy(t)
		update := expectPolicyUpdate(config, checkStoredPolicy(api, "purpose_justification_prompt", nil))
		update.PreConfig = func() {
			api.mu.Lock()
			defer api.mu.Unlock()
			api.policy["purpose_justification_prompt"] = "Why do you need access?"
		}
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{Config: config},
				update,
				expectEmptyPolicyPlan(config),
			},
		})
	})
}
