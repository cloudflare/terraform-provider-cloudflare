// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway_policy_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/ai_gateway_policy"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestAIGatewayPoliciesDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*ai_gateway_policy.AIGatewayPoliciesDataSourceModel)(nil)
	schema := ai_gateway_policy.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
