package zero_trust_gateway_certificate

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// region is read back from the API for certificates created with a region.
// It must stay Computed so that configs which omit it (including imported,
// region-pinned certificates) do not plan region -> null and force a replace.
func TestRegionIsComputedOptional(t *testing.T) {
	a, ok := ResourceSchema(context.Background()).Attributes["region"].(schema.StringAttribute)
	if !ok {
		t.Fatal("region attribute missing or not a string")
	}
	if !a.Optional || !a.Computed {
		t.Fatalf("region Optional=%v Computed=%v, want both true", a.Optional, a.Computed)
	}
	if len(a.PlanModifiers) != 2 {
		t.Fatalf("region has %d plan modifiers, want UseStateForUnknown + RequiresReplaceIfConfigured", len(a.PlanModifiers))
	}
}
