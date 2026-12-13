package customfield_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
)

func TestNormalizedDynamicValueEqual(t *testing.T) {
	null := customfield.RawNormalizedDynamicValue(types.DynamicNull())
	unknown := customfield.RawNormalizedDynamicValue(types.DynamicUnknown())
	port := customfield.RawNormalizedDynamicValueFrom(types.Int64Value(443))
	otherPort := customfield.RawNormalizedDynamicValueFrom(types.Int64Value(80))
	portRange := customfield.RawNormalizedDynamicValueFrom(types.StringValue("443-450"))

	cases := map[string]struct {
		lhs, rhs attr.Value
		want     bool
	}{
		"null equals null":                   {null, null, true},
		"unknown equals unknown":             {unknown, unknown, true},
		"same value":                         {port, customfield.RawNormalizedDynamicValueFrom(types.Int64Value(443)), true},
		"different value":                    {port, otherPort, false},
		"different underlying type":          {port, portRange, false},
		"null and known":                     {null, port, false},
		"null and unknown":                   {null, unknown, false},
		"plain dynamic is a different type":  {null, types.DynamicNull(), false},
		"plain dynamic with same underlying": {port, types.DynamicValue(types.Int64Value(443)), false},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := tc.lhs.Equal(tc.rhs); got != tc.want {
				t.Errorf("Equal() = %v, want %v", got, tc.want)
			}
		})
	}
}
