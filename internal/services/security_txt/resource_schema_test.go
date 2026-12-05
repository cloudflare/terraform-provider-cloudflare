// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_txt_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/security_txt"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestSecurityTXTModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*security_txt.SecurityTXTModel)(nil)
	schema := security_txt.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
