// This file is intentionally NOT code-generated.

package zero_trust_gateway_policy

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// customResourceSchema adds UseStateForUnknown to the read-only attributes a
// PUT never changes, so an update plans them from state instead of as known
// after apply.
//
// source_account is set when the rule is created. read_only is set only on
// rules shared from another account, and deleted_at only on deleted rules, so
// both are null on the account's own rules. The generated
// UseNonNullStateForUnknown leaves a null state value unknown, so these need
// the framework modifier, which also carries null forward.
//
// sharable, warning_status, version and updated_at are left unknown: the
// service can change each of them on an update.
func customResourceSchema(s schema.Schema) schema.Schema {
	for _, name := range []string{"source_account", "deleted_at"} {
		attribute, ok := s.Attributes[name].(schema.StringAttribute)
		if !ok {
			panic(fmt.Sprintf("zero_trust_gateway_policy: %s is %T, want schema.StringAttribute", name, s.Attributes[name]))
		}
		attribute.PlanModifiers = append(attribute.PlanModifiers, stringplanmodifier.UseStateForUnknown())
		s.Attributes[name] = attribute
	}
	readOnly, ok := s.Attributes["read_only"].(schema.BoolAttribute)
	if !ok {
		panic(fmt.Sprintf("zero_trust_gateway_policy: read_only is %T, want schema.BoolAttribute", s.Attributes["read_only"]))
	}
	readOnly.PlanModifiers = append(readOnly.PlanModifiers, boolplanmodifier.UseStateForUnknown())
	s.Attributes["read_only"] = readOnly
	return s
}
