package customfield

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ basetypes.SetTypable  = (*NestedObjectSetType[basetypes.StringValue])(nil)
	_ basetypes.SetValuable = (*NestedObjectSet[basetypes.StringValue])(nil)
)

// NestedObjectSetType represents a basetypes.SetType that declares the type of the nested data statically.
type NestedObjectSetType[T any] struct {
	basetypes.SetType
}

func NewNestedObjectSetType[T any](ctx context.Context) NestedObjectSetType[T] {
	elemType, _ := attrType[T](ctx)
	t := NestedObjectSetType[T]{SetType: basetypes.SetType{ElemType: elemType}}
	return t
}

func (t NestedObjectSetType[T]) Equal(o attr.Type) bool {
	other, ok := o.(NestedObjectSetType[T])
	if !ok {
		return false
	}

	return t.SetType.Equal(other.SetType)
}

func (t NestedObjectSetType[T]) String() string {
	var zero T
	return fmt.Sprintf("SetType[%T]", zero)
}

func (t NestedObjectSetType[T]) ValueFromSet(ctx context.Context, in basetypes.SetValue) (basetypes.SetValuable, diag.Diagnostics) {
	var diags diag.Diagnostics

	if in.IsNull() {
		return NullObjectSet[T](ctx), diags
	}
	if in.IsUnknown() {
		return UnknownObjectSet[T](ctx), diags
	}

	ty, d := attrType[T](ctx)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), diags
	}

	v, d := basetypes.NewSetValue(ty, in.Elements())
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), diags
	}

	value := NestedObjectSet[T]{
		SetValue: v,
	}

	return value, diags
}

func (t NestedObjectSetType[T]) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.SetType.ValueFromTerraform(ctx, in)

	if err != nil {
		return nil, err
	}

	setValue, ok := attrValue.(basetypes.SetValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}

	setValuable, diags := t.ValueFromSet(ctx, setValue)
	if diags.HasError() {
		return nil, fmt.Errorf("unexpected error converting SetValue to SetValuable: %v", diags)
	}

	return setValuable, nil
}

func (t NestedObjectSetType[T]) ValueType(ctx context.Context) attr.Value {
	return NestedObjectSet[T]{}
}

func (t NestedObjectSetType[T]) NullValue(ctx context.Context) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics
	return NullObjectSet[T](ctx), diags
}

var _ NestedObjectListLike = (*NestedObjectSet[basetypes.StringValue])(nil)

// NestedObjectSet represents a basetypes.SetValue that is defined by a struct.
type NestedObjectSet[T any] struct {
	//lint:ignore U1000 the placeholder is for easy reflection-based-access
	placeholder T
	basetypes.SetValue
}

func (v NestedObjectSet[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.SetValue
	if tv.ElementType(ctx) == nil {
		tv = NullObjectSet[T](ctx).SetValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v NestedObjectSet[T]) NullValue(ctx context.Context) NestedObjectListLike {
	return NullObjectSet[T](ctx)
}

func (v NestedObjectSet[T]) UnknownValue(ctx context.Context) NestedObjectListLike {
	return UnknownObjectSet[T](ctx)
}

// KnownValue builds a known set from a []T. Because a set cannot hold
// duplicates and the input is often API-derived, exact duplicate elements are
// collapsed rather than causing a panic. Prefer [NestedObjectSet.KnownValueWithDiagnostics]
// (reports duplicates as an error) or [NestedObjectSet.KnownValueDeduped]
// (reports how many were dropped) in new code.
//
// It still panics when anyValues is not a []T or T cannot be converted to the
// set's element type; both are programming errors, not API input.
func (v NestedObjectSet[T]) KnownValue(ctx context.Context, anyValues any) NestedObjectListLike {
	r, diags := v.KnownValueWithDiagnostics(ctx, anyValues)
	if !diags.HasError() {
		return r
	}
	if HasDuplicateSetElementError(diags) {
		deduped, _, d := v.KnownValueDeduped(ctx, anyValues)
		if !d.HasError() {
			return deduped
		}
		diags = d
	}
	panic(fmt.Errorf("unexpected error creating NestedObjectSet: %v", diags))
}

// KnownValueWithDiagnostics is like KnownValue but never panics: any failure,
// including duplicate elements, is returned as an error diagnostic alongside
// an unknown set.
func (v NestedObjectSet[T]) KnownValueWithDiagnostics(ctx context.Context, anyValues any) (NestedObjectListLike, diag.Diagnostics) {
	values, ok := anyValues.([]T)
	if !ok {
		var diags diag.Diagnostics
		diags.AddError("unexpected type of values", fmt.Sprintf("expected %T, got %T", []T{}, anyValues))
		return UnknownObjectSet[T](ctx), diags
	}
	return NewObjectSet(ctx, values)
}

// KnownValueDeduped is like KnownValueWithDiagnostics but drops exact
// duplicate elements (keeping the first occurrence) before building the set.
// It returns the number of elements dropped. Elements that are not fully
// known are never treated as duplicates.
func (v NestedObjectSet[T]) KnownValueDeduped(ctx context.Context, anyValues any) (NestedObjectListLike, int, diag.Diagnostics) {
	values, ok := anyValues.([]T)
	if !ok {
		var diags diag.Diagnostics
		diags.AddError("unexpected type of values", fmt.Sprintf("expected %T, got %T", []T{}, anyValues))
		return UnknownObjectSet[T](ctx), 0, diags
	}
	return NewObjectSetDeduped(ctx, values)
}

func (v NestedObjectSet[T]) IsNullOrUnknown() bool {
	return v.IsNull() || v.IsUnknown()
}

func (v NestedObjectSet[T]) Equal(o attr.Value) bool {
	other, ok := o.(NestedObjectSet[T])
	if !ok {
		return false
	}

	return v.SetValue.Equal(other.SetValue)
}

func (v NestedObjectSet[T]) Type(ctx context.Context) attr.Type {
	return NewNestedObjectSetType[T](ctx)
}

func (v NestedObjectSet[T]) AsStructSlice(ctx context.Context) (any, diag.Diagnostics) {
	return v.AsStructSliceT(ctx)
}

func (v NestedObjectSet[T]) AsStructSliceT(ctx context.Context) ([]T, diag.Diagnostics) {
	ts := []T{}
	if len(v.SetValue.Elements()) == 0 {
		return ts, nil
	}
	diags := v.SetValue.ElementsAs(ctx, &ts, true)
	if diags.HasError() {
		return nil, diags
	}
	return ts, nil
}

func (v NestedObjectSet[T]) Value(ctx context.Context) ([]attr.Value, diag.Diagnostics) {
	return v.SetValue.Elements(), nil
}

func NullObjectSet[T any](ctx context.Context) NestedObjectSet[T] {
	var diags diag.Diagnostics

	elemType, d := attrType[T](ctx)
	diags.Append(d...)
	if diags.HasError() {
		panic(fmt.Errorf("unexpected error creating NestedObjectSet: %v", diags))
	}
	return NestedObjectSet[T]{SetValue: basetypes.NewSetNull(elemType)}
}

func UnknownObjectSet[T any](ctx context.Context) NestedObjectSet[T] {
	var diags diag.Diagnostics

	elemType, d := attrType[T](ctx)
	diags.Append(d...)
	if diags.HasError() {
		panic(fmt.Errorf("unexpected error creating NestedObjectSet: %v", diags))
	}
	return NestedObjectSet[T]{SetValue: basetypes.NewSetUnknown(elemType)}
}

func NewObjectSet[T any](ctx context.Context, values []T) (NestedObjectSet[T], diag.Diagnostics) {
	var diags diag.Diagnostics

	elemType, d := attrType[T](ctx)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), diags
	}
	setValue, d := basetypes.NewSetValueFrom(ctx, elemType, values)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), diags
	}

	return NestedObjectSet[T]{SetValue: setValue}, nil
}

// NewObjectSetDeduped is like NewObjectSet but drops exact duplicate elements
// (keeping the first occurrence) instead of failing with a "Duplicate Set
// Element" diagnostic. It returns the number of elements dropped.
func NewObjectSetDeduped[T any](ctx context.Context, values []T) (NestedObjectSet[T], int, diag.Diagnostics) {
	var diags diag.Diagnostics

	elemType, d := attrType[T](ctx)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), 0, diags
	}
	// A list performs the same element conversion as a set but has no
	// uniqueness check, so we can compare the converted elements ourselves.
	listValue, d := basetypes.NewListValueFrom(ctx, elemType, values)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), 0, diags
	}
	kept, dropped, d := dedupeSetElements(ctx, listValue.Elements())
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), 0, diags
	}
	setValue, d := basetypes.NewSetValue(elemType, kept)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), 0, diags
	}
	return NestedObjectSet[T]{SetValue: setValue}, dropped, diags
}

// dedupeSetElements drops elements equal to an earlier element, using the same
// equality the framework uses for its "Duplicate Set Element" check
// (tftypes.Value.Equal on fully known values).
func dedupeSetElements(ctx context.Context, elems []attr.Value) ([]attr.Value, int, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := make([]attr.Value, 0, len(elems))
	seen := make([]tftypes.Value, 0, len(elems))
	dropped := 0
	for _, e := range elems {
		tv, err := e.ToTerraformValue(ctx)
		if err != nil {
			diags.AddError("unexpected error converting set element", err.Error())
			return nil, 0, diags
		}
		if !tv.IsFullyKnown() {
			kept = append(kept, e)
			continue
		}
		dup := false
		for _, s := range seen {
			if s.Equal(tv) {
				dup = true
				break
			}
		}
		if dup {
			dropped++
			continue
		}
		seen = append(seen, tv)
		kept = append(kept, e)
	}
	return kept, dropped, diags
}

// DuplicateSetElementSummary is the summary the framework uses for its
// set-uniqueness diagnostic.
const DuplicateSetElementSummary = "Duplicate Set Element"

// HasDuplicateSetElementError reports whether diags contains the framework's
// "Duplicate Set Element" error.
func HasDuplicateSetElementError(diags diag.Diagnostics) bool {
	for _, d := range diags.Errors() {
		if d.Summary() == DuplicateSetElementSummary {
			return true
		}
	}
	return false
}

func NewObjectSetFromAttributes[T any](ctx context.Context, values []attr.Value) (NestedObjectSet[T], diag.Diagnostics) {
	var diags diag.Diagnostics

	elemType, d := attrType[T](ctx)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), diags
	}
	setValue, d := basetypes.NewSetValue(elemType, values)
	diags.Append(d...)
	if diags.HasError() {
		return UnknownObjectSet[T](ctx), diags
	}

	return NestedObjectSet[T]{SetValue: setValue}, nil
}

func NewObjectSetMust[T any](ctx context.Context, values []T) NestedObjectSet[T] {
	o, diags := NewObjectSet(ctx, values)
	if diags.HasError() {
		panic(fmt.Errorf("unexpected error creating NestedObjectSet: %v", diags))
	}
	return o
}
