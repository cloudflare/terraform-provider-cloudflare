// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waf_payload_logging_key_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/waf_payload_logging_key"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestWAFPayloadLoggingKeyModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*waf_payload_logging_key.WAFPayloadLoggingKeyModel)(nil)
	schema := waf_payload_logging_key.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
