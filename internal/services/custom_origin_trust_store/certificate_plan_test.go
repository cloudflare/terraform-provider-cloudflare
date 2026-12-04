package custom_origin_trust_store_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/custom_origin_trust_store"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestCustomOriginTrustStoreCertificateNewlineOnlyDiffPlansNoChange(t *testing.T) {
	r, ok := custom_origin_trust_store.NewResource().(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("NewResource does not implement resource.ResourceWithModifyPlan")
	}
	test_helpers.AssertCertificateNewlineOnlyDiffPlansNoChange(t, r, custom_origin_trust_store.ResourceSchema(context.Background()), "certificate")
}
