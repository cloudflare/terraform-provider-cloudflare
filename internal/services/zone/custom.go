package zone

import (
	"context"
	"slices"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// normalizePermissions preserves the prior order of this legacy, computed list
// when the API returns the same permissions in a different order. New values are
// sorted deterministically, without hiding additions, removals, or duplicates.
func normalizePermissions(ctx context.Context, prior, response customfield.List[types.String]) customfield.List[types.String] {
	if response.IsNull() || response.IsUnknown() {
		return response
	}

	elements := response.Elements()
	counts := make(map[string]int, len(elements))
	for _, element := range elements {
		value := element.(types.String)
		if value.IsNull() || value.IsUnknown() {
			return response
		}
		counts[value.ValueString()]++
	}

	if !prior.IsNull() && !prior.IsUnknown() && len(prior.Elements()) == len(elements) {
		equivalent := true
		for _, element := range prior.Elements() {
			value := element.(types.String)
			if value.IsNull() || value.IsUnknown() || counts[value.ValueString()] == 0 {
				equivalent = false
				break
			}
			counts[value.ValueString()]--
		}
		if equivalent {
			return prior
		}
	}

	slices.SortFunc(elements, func(a, b attr.Value) int {
		return strings.Compare(a.(types.String).ValueString(), b.(types.String).ValueString())
	})
	return customfield.NewListMust[types.String](ctx, elements)
}
