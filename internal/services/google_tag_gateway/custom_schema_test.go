package google_tag_gateway_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/google_tag_gateway"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// hide_original_ip must stay Optional+Computed with a plan modifier that keeps
// the state value, or configurations that omit it plan null on every run. This
// is custom code in a generated file; the test guards it across regeneration.
func TestGoogleTagGatewayHideOriginalIPComputedOptional(t *testing.T) {
	s := google_tag_gateway.ResourceSchema(context.Background())
	attr, ok := s.Attributes["hide_original_ip"].(schema.BoolAttribute)
	if !ok {
		t.Fatalf("hide_original_ip type = %T, want schema.BoolAttribute", s.Attributes["hide_original_ip"])
	}
	if !attr.Optional || !attr.Computed {
		t.Fatalf("hide_original_ip Optional=%v Computed=%v, want both true", attr.Optional, attr.Computed)
	}
	if len(attr.PlanModifiers) == 0 {
		t.Fatal("hide_original_ip has no plan modifiers, want UseStateForUnknown")
	}
}
