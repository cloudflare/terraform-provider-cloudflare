package zone

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNormalizePermissions(t *testing.T) {
	ctx := context.Background()
	list := func(values ...string) customfield.List[types.String] {
		elements := make([]types.String, len(values))
		for i, value := range values {
			elements[i] = types.StringValue(value)
		}
		result, diags := customfield.NewList[types.String](ctx, elements)
		if diags.HasError() {
			t.Fatal(diags)
		}
		return result
	}
	null := customfield.NullList[types.String](ctx)
	unknown := customfield.UnknownList[types.String](ctx)
	partial, diags := customfield.NewList[types.String](ctx, []types.String{types.StringUnknown(), types.StringValue("a")})
	if diags.HasError() {
		t.Fatal(diags)
	}
	tests := []struct {
		name                  string
		prior, response, want customfield.List[types.String]
	}{
		{"permutation preserves existing unsorted state", list("c", "a", "b"), list("b", "c", "a"), list("c", "a", "b")},
		{"addition is retained", list("c", "a"), list("c", "b", "a"), list("a", "b", "c")},
		{"removal is retained", list("c", "b", "a"), list("c", "a"), list("a", "c")},
		{"replacement is retained", list("a", "b"), list("c", "a"), list("a", "c")},
		{"duplicates preserved on permutation", list("b", "a", "a"), list("a", "b", "a"), list("b", "a", "a")},
		{"duplicate count change is retained", list("a", "a", "b"), list("b", "b", "a"), list("a", "b", "b")},
		{"first read sorted", null, list("b", "a"), list("a", "b")},
		{"unknown prior sorted", unknown, list("b", "a"), list("a", "b")},
		{"unknown element in prior is not preserved", partial, list("b", "a"), list("a", "b")},
		{"unknown element in response is preserved", list("b", "a"), partial, partial},
		{"null response is retained", list("b", "a"), null, null},
		{"unknown response is retained", list("b", "a"), unknown, unknown},
		{"empty differs from null", null, list(), list()},
		{"all permissions removed", list("a"), list(), list()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := normalizePermissions(ctx, test.prior, test.response)
			if !got.Equal(test.want) {
				t.Fatalf("got %s, want %s", got, test.want)
			}
		})
	}
}
