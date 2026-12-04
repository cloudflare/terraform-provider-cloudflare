package customfield_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
)

type setItem struct {
	Name types.String `tfsdk:"name"`
}

// KnownValue is called by hand-written provider decoders with API-derived
// slices. A set cannot hold duplicates; KnownValue must collapse exact
// duplicates instead of panicking (no recover: a panic fails the test).
func TestNestedObjectSetKnownValueDuplicatesDoesNotPanic(t *testing.T) {
	ctx := context.Background()
	in := []setItem{
		{Name: types.StringValue("okta")},
		{Name: types.StringValue("okta")},
		{Name: types.StringValue("github")},
	}
	got := customfield.NullObjectSet[setItem](ctx).KnownValue(ctx, in)
	set, ok := got.(customfield.NestedObjectSet[setItem])
	if !ok {
		t.Fatalf("unexpected type %T", got)
	}
	if set.IsNull() || set.IsUnknown() {
		t.Fatalf("expected a known set, got %v", set)
	}
	if n := len(set.Elements()); n != 2 {
		t.Fatalf("expected duplicates to collapse to 2 elements, got %d", n)
	}
}

func TestNestedObjectSetKnownValueNoDuplicates(t *testing.T) {
	ctx := context.Background()
	in := []setItem{{Name: types.StringValue("a")}, {Name: types.StringValue("b")}}
	got := customfield.NullObjectSet[setItem](ctx).KnownValue(ctx, in).(customfield.NestedObjectSet[setItem])
	if n := len(got.Elements()); n != 2 {
		t.Fatalf("expected 2 elements, got %d", n)
	}
}

func dupItems() []setItem {
	return []setItem{
		{Name: types.StringValue("okta")},
		{Name: types.StringValue("okta")},
		{Name: types.StringValue("github")},
	}
}

func TestNestedObjectSetKnownValueWithDiagnosticsDuplicates(t *testing.T) {
	ctx := context.Background()
	got, diags := customfield.NullObjectSet[setItem](ctx).KnownValueWithDiagnostics(ctx, dupItems())
	if !diags.HasError() || !customfield.HasDuplicateSetElementError(diags) {
		t.Fatalf("expected a Duplicate Set Element error, got %v", diags)
	}
	if !got.IsUnknown() {
		t.Fatalf("expected unknown value on error, got %v", got)
	}
}

func TestNestedObjectSetKnownValueWithDiagnosticsWrongType(t *testing.T) {
	ctx := context.Background()
	_, diags := customfield.NullObjectSet[setItem](ctx).KnownValueWithDiagnostics(ctx, []string{"x"})
	if !diags.HasError() {
		t.Fatalf("expected an error for wrong input type")
	}
	_, diags = customfield.NullObjectList[setItem](ctx).KnownValueWithDiagnostics(ctx, "x")
	if !diags.HasError() {
		t.Fatalf("expected an error for wrong input type")
	}
}

func TestNestedObjectSetKnownValueDeduped(t *testing.T) {
	ctx := context.Background()
	got, dropped, diags := customfield.NullObjectSet[setItem](ctx).KnownValueDeduped(ctx, dupItems())
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if dropped != 1 {
		t.Fatalf("expected 1 dropped, got %d", dropped)
	}
	set := got.(customfield.NestedObjectSet[setItem])
	items, _ := set.AsStructSliceT(ctx)
	if len(items) != 2 || items[0].Name.ValueString() != "okta" || items[1].Name.ValueString() != "github" {
		t.Fatalf("expected [okta github] (first occurrence kept, order preserved), got %v", items)
	}
	// result must equal the set built from the unique elements
	want := customfield.NewObjectSetMust(ctx, []setItem{{Name: types.StringValue("okta")}, {Name: types.StringValue("github")}})
	if !set.Equal(want) {
		t.Fatalf("deduped set %v != %v", set, want)
	}
}

func TestNewObjectSetDedupedKeepsUnknownElements(t *testing.T) {
	ctx := context.Background()
	in := []setItem{{Name: types.StringUnknown()}, {Name: types.StringUnknown()}, {Name: types.StringValue("a")}}
	set, dropped, diags := customfield.NewObjectSetDeduped(ctx, in)
	if diags.HasError() || dropped != 0 || len(set.Elements()) != 3 {
		t.Fatalf("unknown elements must not be deduped: dropped=%d len=%d diags=%v", dropped, len(set.Elements()), diags)
	}
}
