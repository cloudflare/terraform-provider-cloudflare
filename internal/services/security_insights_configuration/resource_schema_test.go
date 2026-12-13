// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_insights_configuration_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/security_insights_configuration"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestSecurityInsightsConfigurationModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*security_insights_configuration.SecurityInsightsConfigurationModel)(nil)
	schema := security_insights_configuration.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
