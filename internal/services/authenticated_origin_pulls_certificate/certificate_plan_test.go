package authenticated_origin_pulls_certificate_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/authenticated_origin_pulls_certificate"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestAuthenticatedOriginPullsCertificateCertificateNewlineOnlyDiffPlansNoChange(t *testing.T) {
	r, ok := authenticated_origin_pulls_certificate.NewResource().(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("NewResource does not implement resource.ResourceWithModifyPlan")
	}
	test_helpers.AssertCertificateNewlineOnlyDiffPlansNoChange(t, r, authenticated_origin_pulls_certificate.ResourceSchema(context.Background()), "certificate")
}

func TestAuthenticatedOriginPullsCertificateImportedNullPrivateKeyPlansNoAPIChange(t *testing.T) {
	r, ok := authenticated_origin_pulls_certificate.NewResource().(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("NewResource does not implement resource.ResourceWithModifyPlan")
	}
	test_helpers.AssertCertificateNewlineOnlyDiffPlansNoChange(t, r, authenticated_origin_pulls_certificate.ResourceSchema(context.Background()), "certificate", "private_key")
}
