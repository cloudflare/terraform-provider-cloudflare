package apijson

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/tidwall/gjson"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	type_helpers "github.com/cloudflare/terraform-provider-cloudflare/internal/types"
)

// decoders is a synchronized map with roughly the following type:
// map[reflect.Type]decoderFunc
var decoders sync.Map

// Unmarshal is similar to [encoding/json.Unmarshal] and parses the JSON-encoded
// data and stores it in the given pointer.
//
// Values the API returned that cannot be represented (e.g. duplicate elements
// for a set attribute) are reported as an error; warnings are dropped. Use
// [UnmarshalWithDiagnostics] to receive warnings and to pass [DecodeOption]s.
func Unmarshal(raw []byte, to any) error {
	d := &decoderBuilder{dateFormat: time.RFC3339, unmarshalComputedOnly: false}
	return d.unmarshal(raw, to)
}

// UnmarshalComputed is similar to [Unmarshal], but leaves non-computed
// properties (e.g. required and optional) unchanged.
func UnmarshalComputed(raw []byte, to any) error {
	d := &decoderBuilder{dateFormat: time.RFC3339, unmarshalComputedOnly: true}
	return d.unmarshal(raw, to)
}

// UnmarshalRoot is like Unmarshal, but doesn't try to call MarshalJSON on the
// root element. Useful if a struct's UnmarshalJSON is overrode to use the
// behavior of this encoder versus the standard library.
func UnmarshalRoot(raw []byte, to any) error {
	d := &decoderBuilder{dateFormat: time.RFC3339, root: true}
	return d.unmarshal(raw, to)
}

// UnmarshalWithDiagnostics is like [Unmarshal] but returns diagnostics
// (errors and warnings) and accepts [DecodeOption]s.
func UnmarshalWithDiagnostics(raw []byte, to any, opts ...DecodeOption) diag.Diagnostics {
	d := &decoderBuilder{dateFormat: time.RFC3339, unmarshalComputedOnly: false}
	return d.unmarshalWithDiagnostics(raw, to, opts)
}

// UnmarshalComputedWithDiagnostics is like [UnmarshalComputed] but returns
// diagnostics (errors and warnings) and accepts [DecodeOption]s.
func UnmarshalComputedWithDiagnostics(raw []byte, to any, opts ...DecodeOption) diag.Diagnostics {
	d := &decoderBuilder{dateFormat: time.RFC3339, unmarshalComputedOnly: true}
	return d.unmarshalWithDiagnostics(raw, to, opts)
}

// DecodeOption changes run-time decoding behaviour. Options are passed to
// [UnmarshalWithDiagnostics] / [UnmarshalComputedWithDiagnostics].
type DecodeOption func(*decoderState)

// WithDedupeSets makes the decoder drop exact duplicate elements the API
// returned for nested object set attributes (keeping the first occurrence),
// emitting a warning diagnostic per affected attribute, instead of failing
// the decode. Intended for resources whose API is known to return duplicates.
//
// Without arguments every set is deduplicated. With arguments only sets inside
// the listed top-level Terraform attributes are deduplicated, including sets
// nested anywhere below them. Attributes are matched by their `tfsdk` struct
// tag name (the Terraform attribute name, not the JSON key), and "top-level"
// is the outermost field carrying a `tfsdk` tag, so response envelopes such as
// `{"result": ...}` (which have no `tfsdk` tag) are transparently skipped.
func WithDedupeSets(attrs ...string) DecodeOption {
	return func(s *decoderState) {
		if len(attrs) == 0 {
			s.dedupeAllSets = true
			return
		}
		if s.dedupeSetAttrs == nil {
			s.dedupeSetAttrs = make(map[string]bool, len(attrs))
		}
		for _, a := range attrs {
			s.dedupeSetAttrs[a] = true
		}
	}
}

// errorFromDecode keeps the error-returning entrypoints' contract: only error
// diagnostics become an error, warnings are dropped.
func errorFromDecode(diags diag.Diagnostics) error {
	errs := diags.Errors()
	if len(errs) == 0 {
		return nil
	}
	if len(errs) == 1 {
		if e, ok := errs[0].(decodeErrorDiagnostic); ok {
			return e.err
		}
	}
	return errorFromDiagnostics(errs)
}

// decodeErrorDiagnostic wraps a plain decoder error so that the
// error-returning entrypoints return it unchanged.
type decodeErrorDiagnostic struct {
	diag.ErrorDiagnostic
	err error
}

func newDecodeErrorDiagnostic(err error) decodeErrorDiagnostic {
	return decodeErrorDiagnostic{
		ErrorDiagnostic: diag.NewErrorDiagnostic("Failed to decode API response", err.Error()),
		err:             err,
	}
}

func (d decodeErrorDiagnostic) Equal(o diag.Diagnostic) bool {
	other, ok := o.(decodeErrorDiagnostic)
	return ok && d.ErrorDiagnostic.Equal(other.ErrorDiagnostic)
}

type TerraformUpdateBehavior int

const (
	// always update the property from JSON
	Always TerraformUpdateBehavior = iota

	// if the value is Null or Undefined, then update the value, otherwise skip
	IfUnset

	// always leave this property unchanged, but possibly update nested values
	OnlyNested
)

// decoderBuilder contains the 'compile-time' state of the decoder.
type decoderBuilder struct {
	// Whether or not this is the first element and called by [UnmarshalRoot], see
	// the documentation there to see why this is necessary.
	root bool
	// The dateFormat (a format string for [time.Format]) which is chosen by the
	// last struct tag that was seen.
	dateFormat string

	// Only updates computed properties on structs
	unmarshalComputedOnly bool

	// This is used to control decoding behavior for computed and computed_optional
	// fields.
	updateBehavior TerraformUpdateBehavior
}

// decoderState contains the 'run-time' state of the decoder.
type decoderState struct {
	strict    bool
	exactness exactness

	// diags collects diagnostics that must reach the caller even though the
	// struct decoder ignores per-field errors (e.g. duplicate set elements).
	diags diag.Diagnostics
	// path is the JSON path of the value being decoded: string elements are
	// object keys, int elements are array indexes. Only used for messages.
	path []any
	// dedupeAllSets / dedupeSetAttrs drop duplicate elements of nested object
	// sets, see [WithDedupeSets].
	dedupeAllSets  bool
	dedupeSetAttrs map[string]bool
	// topAttr is the tfsdk name of the outermost tfsdk-tagged field currently
	// being decoded ("" outside of any), used to scope [WithDedupeSets].
	topAttr string
}

// shouldDedupeSets reports whether the set currently being decoded is covered
// by [WithDedupeSets].
func (s *decoderState) shouldDedupeSets() bool {
	return s.dedupeAllSets || (s.topAttr != "" && s.dedupeSetAttrs[s.topAttr])
}

// enterField records the tfsdk name of a field being decoded if it is the
// outermost tfsdk-tagged field. It reports whether it did, in which case the
// caller must call leaveField after decoding the field.
func (s *decoderState) enterField(df decoderField) bool {
	if df.tag.tfsdk == "" || s.topAttr != "" {
		return false
	}
	s.topAttr = df.tag.tfsdk
	return true
}

func (s *decoderState) leaveField(entered bool) {
	if entered {
		s.topAttr = ""
	}
}

func (s *decoderState) pushPath(p any) { s.path = append(s.path, p) }
func (s *decoderState) popPath()       { s.path = s.path[:len(s.path)-1] }

// pathString renders the current path, e.g. `rules[1].include`.
func (s *decoderState) pathString() string {
	var b strings.Builder
	for _, p := range s.path {
		switch p := p.(type) {
		case int:
			b.WriteString("[")
			b.WriteString(strconv.Itoa(p))
			b.WriteString("]")
		default:
			if b.Len() > 0 {
				b.WriteString(".")
			}
			fmt.Fprint(&b, p)
		}
	}
	if b.Len() == 0 {
		return "(root)"
	}
	return b.String()
}

// Exactness refers to how close to the type the result was if deserialization
// was successful. This is useful in deserializing unions, where you want to try
// each entry, first with strict, then with looser validation, without actually
// having to do a lot of redundant work by marshalling twice (or maybe even more
// times).
type exactness int8

const (
	// Some values had to fudged a bit, for example by converting a string to an
	// int, or an enum with extra values.
	loose exactness = iota
	// Exactly right.
	exact
	// There are some extra arguments, but other wise it matches the union.
	// extras
)

type decoderFunc func(node gjson.Result, value reflect.Value, state *decoderState) error

type decoderField struct {
	tag    parsedStructTag
	fn     decoderFunc
	idx    []int
	goname string
}

type decoderEntry struct {
	reflect.Type
	dateFormat            string
	root                  bool
	unmarshalComputedOnly bool
	tfSkipBehavior        TerraformUpdateBehavior
}

func (d *decoderBuilder) unmarshal(raw []byte, to any) error {
	return errorFromDecode(d.unmarshalWithDiagnostics(raw, to, nil))
}

func (d *decoderBuilder) unmarshalWithDiagnostics(raw []byte, to any, opts []DecodeOption) diag.Diagnostics {
	value := reflect.ValueOf(to).Elem()
	result := gjson.ParseBytes(raw)
	if !value.IsValid() {
		return diag.Diagnostics{newDecodeErrorDiagnostic(fmt.Errorf("apijson: cannot marshal into invalid value"))}
	}
	state := &decoderState{strict: false, exactness: exact}
	for _, opt := range opts {
		opt(state)
	}
	err := d.typeDecoder(value.Type())(result, value, state)
	diags := state.diags
	if err != nil && !diags.HasError() {
		diags = append(diags, newDecodeErrorDiagnostic(err))
	}
	return diags
}

func (d *decoderBuilder) typeDecoder(t reflect.Type) decoderFunc {
	entry := decoderEntry{
		Type:                  t,
		dateFormat:            d.dateFormat,
		root:                  d.root,
		unmarshalComputedOnly: d.unmarshalComputedOnly,
		tfSkipBehavior:        d.updateBehavior,
	}

	if fi, ok := decoders.Load(entry); ok {
		return fi.(decoderFunc)
	}

	// To deal with recursive types, populate the map with an
	// indirect func before we build it. This type waits on the
	// real func (f) to be ready and then calls it. This indirect
	// func is only used for recursive types.
	var (
		wg sync.WaitGroup
		f  decoderFunc
	)
	wg.Add(1)
	fi, loaded := decoders.LoadOrStore(entry, decoderFunc(func(node gjson.Result, v reflect.Value, state *decoderState) error {
		wg.Wait()
		return f(node, v, state)
	}))
	if loaded {
		return fi.(decoderFunc)
	}

	// Compute the real decoder and replace the indirect func with it.
	f = d.newTypeDecoder(t)
	wg.Done()
	decoders.Store(entry, f)
	return f
}

func unmarshalerDecoder(n gjson.Result, v reflect.Value, state *decoderState) error {
	// Check if we can get an addressable value that implements json.Unmarshaler
	if v.CanAddr() {
		if u, ok := v.Addr().Interface().(json.Unmarshaler); ok {
			return u.UnmarshalJSON([]byte(n.Raw))
		}
	}
	// Fallback to direct interface check
	return v.Interface().(json.Unmarshaler).UnmarshalJSON([]byte(n.Raw))
}

func (d *decoderBuilder) newTypeDecoder(t reflect.Type) decoderFunc {
	b := d.updateBehavior

	if t.ConvertibleTo(reflect.TypeOf(time.Time{})) {
		return d.newTimeTypeDecoder(t)
	}
	if t != reflect.TypeOf(jsontypes.Normalized{}) && t.ConvertibleTo(reflect.TypeOf(timetypes.RFC3339{})) {
		return d.newCustomTimeTypeDecoder(t)
	}
	unmarshalerType := reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()
	if !d.root && (t.Implements(unmarshalerType) || reflect.PointerTo(t).Implements(unmarshalerType)) {
		return unmarshalerDecoder
	}
	if t == reflect.TypeOf((*big.Float)(nil)).Elem() {
		return d.newBigFloatDecoder(t)
	}
	d.root = false

	switch t.Kind() {
	case reflect.Pointer:
		inner := t.Elem()
		innerDecoder := d.typeDecoder(inner)

		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			if !v.IsValid() {
				return fmt.Errorf("apijson: unexpected invalid reflection value %+#v", v)
			}

			if (v.IsNil() && b == OnlyNested) || (!v.IsNil() && b == IfUnset) || (v.IsNil() && n.Type == gjson.Null) {
				return nil
			}

			newValue := reflect.New(inner).Elem()
			if !v.IsNil() {
				newValue.Set(v.Elem())
			}
			err := innerDecoder(n, newValue, state)
			if err != nil {
				return err
			}

			v.Set(newValue.Addr())
			return nil
		}
	case reflect.Struct:
		return d.newStructTypeDecoder(t)
	case reflect.Array:
		fallthrough
	case reflect.Slice:
		return d.newArrayTypeDecoder(t)
	case reflect.Map:
		return d.newMapDecoder(t)
	case reflect.Interface:
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !value.IsValid() {
				return fmt.Errorf("apijson: unexpected invalid value %+#v", value)
			}
			if node.Value() != nil && value.CanSet() {
				value.Set(reflect.ValueOf(node.Value()))
			}
			return nil
		}
	default:
		return d.newPrimitiveTypeDecoder(t)
	}
}

func (d *decoderBuilder) newBigFloatDecoder(_ reflect.Type) decoderFunc {
	return func(node gjson.Result, value reflect.Value, state *decoderState) error {
		f, _, err := big.ParseFloat(node.Raw, 10, 0, big.ToNearestEven)
		if err != nil {
			return fmt.Errorf("apijson: failed to parse big.Float: %v", err)
		}
		value.Set(reflect.ValueOf(f))
		return nil
	}
}

func (d *decoderBuilder) newMapDecoder(t reflect.Type) decoderFunc {
	updateBehavior := d.updateBehavior

	keyType := t.Key()
	itemType := t.Elem()
	itemDecoder := d.typeDecoder(itemType)
	alwaysUpdateDecoder := d.alwaysUpdateDecoder(itemType)

	return func(node gjson.Result, value reflect.Value, state *decoderState) (err error) {
		// For IfUnset behavior, if the map already has values, don't update it
		decoder := itemDecoder
		if updateBehavior == IfUnset && !value.IsNil() {
			return nil
		} else if updateBehavior == IfUnset && value.IsNil() {
			// When populating from null, use normal decoder for items
			decoder = alwaysUpdateDecoder
		}

		mapValue := reflect.MakeMapWithSize(t, len(node.Map()))

		extraKeys := map[any]bool{}
		var nonEmpty bool

		if updateBehavior == OnlyNested {
			// populate existing values regardless of whether they are coming from the API
			for _, key := range value.MapKeys() {
				nonEmpty = true
				extraKeys[key.Interface()] = true
				item := value.MapIndex(key)
				mapValue.SetMapIndex(key, item)
			}
		}

		node.ForEach(func(key, jsonValue gjson.Result) bool {
			// It's fine for us to just use `ValueOf` here because the key types will
			// always be primitive types so we don't need to decode it using the standard pattern
			keyValue := reflect.ValueOf(key.Value())
			if !keyValue.IsValid() {
				if err == nil {
					err = fmt.Errorf("apijson: received invalid key type %v", keyValue.String())
				}
				return false
			}
			if keyValue.Type() != keyType {
				if err == nil {
					err = fmt.Errorf("apijson: expected key type %v but got %v", keyType, keyValue.Type())
				}
				return false
			}

			if updateBehavior == OnlyNested && !extraKeys[key.Value()] {
				// skip keys that aren't already in the map
				return true
			}

			existingValue := value.MapIndex(keyValue)
			itemValue := reflect.New(itemType).Elem()
			if existingValue.IsValid() {
				itemValue.Set(existingValue)
			}
			itemerr := decoder(jsonValue, itemValue, state)
			if itemerr != nil {
				if err == nil {
					err = itemerr
				}
				return false
			}

			mapValue.SetMapIndex(keyValue, itemValue)
			extraKeys[key.Value()] = false
			nonEmpty = true
			return true
		})

		if err != nil {
			return err
		}

		// set additional keys not present in JSON to a zero value (or null)
		for key, exists := range extraKeys {
			if !exists {
				continue
			}
			existingValue := value.MapIndex(reflect.ValueOf(key))
			itemValue := reflect.New(itemType).Elem()
			itemValue.Set(existingValue)
			itemerr := decoder(gjson.Result{}, itemValue, state)
			if itemerr != nil {
				return itemerr
			}

			mapValue.SetMapIndex(reflect.ValueOf(key), itemValue)
		}
		if nonEmpty {
			value.Set(mapValue)
		}

		return nil
	}
}

func (d *decoderBuilder) newArrayTypeDecoder(t reflect.Type) decoderFunc {
	updateBehavior := d.updateBehavior

	itemDecoder := d.typeDecoder(t.Elem())

	return func(node gjson.Result, value reflect.Value, state *decoderState) (err error) {

		if node.Type == gjson.Null {
			if updateBehavior == Always {
				value.Set(reflect.Zero(t))
				return nil
			}
		}

		if node.Type != gjson.Null && !node.IsArray() {
			return fmt.Errorf("apijson: could not deserialize to an array")
		}

		arrayNode := node.Array()

		existingLen := value.Len()
		var numItems int

		// if we are only updating nested values, we won't change the length of the array
		switch updateBehavior {
		case OnlyNested:
			numItems = existingLen
		case IfUnset:
			// For IfUnset, we only want to populate the array if the existing value is null
			if value.IsNil() {
				numItems = len(arrayNode)
			} else {
				numItems = existingLen
			}
		case Always:
			numItems = len(arrayNode)
		default:
			numItems = len(arrayNode)
		}

		// populate the array with the existing values
		arrayValue := reflect.MakeSlice(reflect.SliceOf(t.Elem()), numItems, numItems)
		for i := 0; i < existingLen && i < numItems; i++ {
			arrayValue.Index(i).Set(value.Index(i))
		}

		for i, itemNode := range arrayNode {
			if i >= numItems {
				break
			}
			state.pushPath(i)
			err = itemDecoder(itemNode, arrayValue.Index(i), state)
			state.popPath()
			if err != nil {
				return err
			}
		}

		// set any additional values not in the JSON to a zero value (or null)
		for i := len(arrayNode); i < numItems; i++ {
			err = itemDecoder(gjson.Result{}, arrayValue.Index(i), state)
			if err != nil {
				return
			}
		}

		value.Set(arrayValue)
		return nil
	}
}

func (d *decoderBuilder) decodeTerraformPrimitive(nullValue func() any, decodeNonNull decoderFunc) decoderFunc {
	updateBehavior := d.updateBehavior
	return func(node gjson.Result, value reflect.Value, state *decoderState) error {
		var isNullOrUnknown bool
		attr, ok := value.Interface().(attr.Value)
		if !ok || (attr.IsNull() || attr.IsUnknown()) {
			isNullOrUnknown = true
		}

		if updateBehavior == IfUnset && !isNullOrUnknown {
			return nil
		}

		if node.Type == gjson.Null && (updateBehavior == Always || isNullOrUnknown) {
			value.Set(reflect.ValueOf(nullValue()))
			return nil
		}

		if updateBehavior == OnlyNested {
			return nil
		}

		return decodeNonNull(node, value, state)
	}
}

func (d *decoderBuilder) newTerraformTypeDecoder(t reflect.Type) decoderFunc {
	ctx := context.TODO()

	b := d.updateBehavior

	if (t == reflect.TypeOf(basetypes.StringValue{})) {

		return d.decodeTerraformPrimitive(func() any { return types.StringNull() }, func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if node.Type == gjson.String {
				value.Set(reflect.ValueOf(types.StringValue(node.String())))
				return nil
			}
			return fmt.Errorf("apijson: cannot deserialize types.StringValue")
		})
	}

	if (t == reflect.TypeOf(basetypes.Int64Value{})) {
		return d.decodeTerraformPrimitive(func() any { return types.Int64Null() }, func(node gjson.Result, value reflect.Value, state *decoderState) error {
			// use ParseFloat just to validate that it's a valid number
			_, err := strconv.ParseFloat(node.Str, 64)
			if node.Type == gjson.JSON || (node.Type == gjson.String && err != nil) {
				return fmt.Errorf("apijson: failed to parse types.Int64Value")
			}
			value.Set(reflect.ValueOf(types.Int64Value(node.Int())))
			return nil
		})
	}

	if (t == reflect.TypeOf(basetypes.Float64Value{})) {
		return d.decodeTerraformPrimitive(func() any { return types.Float64Null() }, func(node gjson.Result, value reflect.Value, state *decoderState) error {
			var rawVal string
			switch node.Type {
			case gjson.String:
				rawVal = node.Str
			case gjson.Number:
				rawVal = node.Raw
			default:
				return errors.New("apijson: failed to parse as basetypes.Float64Value")
			}

			f64Val, err := type_helpers.NewFloat64ValueFromString(rawVal)
			if err != nil {
				return fmt.Errorf("apijson: %w", err)
			}

			value.Set(reflect.ValueOf(f64Val))
			return nil
		})
	}

	if (t == reflect.TypeOf(basetypes.NumberValue{})) {
		return d.decodeTerraformPrimitive(func() any { return types.NumberNull() }, func(node gjson.Result, value reflect.Value, state *decoderState) error {
			var rawVal string
			switch node.Type {
			case gjson.String:
				rawVal = node.Str
			case gjson.Number:
				rawVal = node.Raw
			default:
				return errors.New("apijson: failed to parse as basetypes.NumberValue")
			}

			numberVal, err := type_helpers.NewNumberValueFromString(rawVal)
			if err != nil {
				return fmt.Errorf("apijson: %w", err)
			}

			value.Set(reflect.ValueOf(numberVal))
			return nil
		})
	}

	if (t == reflect.TypeOf(basetypes.BoolValue{})) {
		return d.decodeTerraformPrimitive(func() any { return types.BoolNull() }, func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if node.Type == gjson.True || node.Type == gjson.False {
				value.Set(reflect.ValueOf(types.BoolValue(node.Bool())))
				return nil
			}
			return fmt.Errorf("cannot deserialize bool")
		})
	}

	if (t == reflect.TypeOf(basetypes.ListValue{})) {
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			eleType := value.Interface().(basetypes.ListValue).ElementType(ctx)
			if b == Always && node.Type == gjson.Null {
				value.Set(reflect.ValueOf(types.ListNull(eleType)))
				return nil
			}
			if node.Type == gjson.JSON {
				attr, err := d.inferTerraformAttrFromValue(node)
				if err != nil {
					return err
				}
				value.Set(reflect.ValueOf(attr))
				return nil
			}
			return fmt.Errorf("apijson: cannot deserialize unexpected type %s to types.ListValue", node.Type)
		}
	}

	if (t == reflect.TypeOf(basetypes.TupleValue{})) {
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			tuple := value.Interface().(basetypes.TupleValue)
			elementTypes := tuple.ElementTypes(ctx)

			// For IfUnset behavior, don't update if the tuple already has a value
			// and the node is either empty (missing from JSON) or has actual data
			if b == IfUnset && !tuple.IsNull() && !tuple.IsUnknown() {
				return nil
			}

			if node.Type == gjson.Null {
				// Only set to null if behavior is Always or tuple is already null/unknown
				// For IfUnset with empty result (missing field), don't change existing value
				if b == Always || (b == IfUnset && (tuple.IsNull() || tuple.IsUnknown())) {
					value.Set(reflect.ValueOf(types.TupleNull(elementTypes)))
				}
				return nil
			} else if node.Type == gjson.JSON && node.IsArray() {
				nodes := node.Array()
				elements := make([]attr.Value, len(elementTypes))
				for i, elementType := range elementTypes {
					elements[i] = elementType.ValueType(ctx)
					element := &elements[i]
					if i >= len(nodes) {
						continue
					}
					decoder := d.newTerraformTypeDecoder(reflect.TypeOf(*element))
					err := decoder(nodes[i], reflect.ValueOf(element).Elem(), state)
					if err != nil {
						return err
					}
				}
				value.Set(reflect.ValueOf(types.TupleValueMust(elementTypes, elements)))
				return nil
			} else {
				return fmt.Errorf("apijson: cannot deserialize unexpected type %s to types.TupleValue", node.Type)
			}
		}
	}

	if (t == reflect.TypeOf(basetypes.SetValue{})) {
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			eleType := value.Interface().(basetypes.SetValue).ElementType(ctx)
			switch node.Type {
			case gjson.Null:
				value.Set(reflect.ValueOf(types.SetNull(eleType)))
				return nil
			case gjson.JSON:
				elementType, attributes, err := d.parseArrayOfValues(node)
				if err != nil {
					return err
				}
				setValue, diags := basetypes.NewSetValue(elementType, attributes)
				if diags.HasError() {
					return errorFromDiagnostics(diags)
				}
				value.Set(reflect.ValueOf(setValue))
				return nil
			default:
				return fmt.Errorf("apijson: cannot deserialize unexpected type %s to types.ListValue", node.Type)
			}
		}
	}

	if (t == reflect.TypeOf(basetypes.MapValue{})) {
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			eleType := value.Interface().(basetypes.MapValue).ElementType(ctx)
			switch node.Type {
			case gjson.Null:
				if b == Always {
					value.Set(reflect.ValueOf(types.MapNull(eleType)))
				}
				return nil
			case gjson.JSON:
				attributes := map[string]attr.Value{}
				loopErr := error(nil)
				node.ForEach(func(key, value gjson.Result) bool {
					attr, err := d.inferTerraformAttrFromValue(value)
					if err != nil {
						loopErr = err
						return false
					}
					attributes[key.String()] = attr
					return true
				})
				if loopErr != nil {
					return loopErr
				}
				mapValue, diags := basetypes.NewMapValue(eleType, attributes)
				if diags.HasError() {
					return errorFromDiagnostics(diags)
				}
				value.Set(reflect.ValueOf(mapValue))
				return nil
			default:
				return fmt.Errorf("apijson: cannot deserialize unexpected type %s to types.MapValue", node.Type)
			}
		}
	}

	if (t == reflect.TypeOf(basetypes.ObjectValue{})) {
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			objValue := value.Interface().(basetypes.ObjectValue)
			attrTypes := objValue.AttributeTypes(ctx)
			switch node.Type {
			case gjson.Null:
				if b == Always {
					value.Set(reflect.ValueOf(types.ObjectNull(attrTypes)))
				}
				return nil
			case gjson.JSON:
				if len(attrTypes) > 0 {
					attributes := objValue.Attributes()
					newAttributes := map[string]attr.Value{}
					for key, attrType := range attrTypes {
						value := attributes[key]
						jsonValue := node.Get(key)
						newValue := attrType.ValueType(ctx)
						if value == nil {
							value = newValue
						}
						dec := d.typeDecoder(reflect.TypeOf(value))
						err := dec(jsonValue, reflect.ValueOf(&newValue).Elem(), state)
						if err != nil {
							return err
						}
						newAttributes[key] = newValue
					}
					newObject, diags := basetypes.NewObjectValue(attrTypes, newAttributes)
					if diags.HasError() {
						return errorFromDiagnostics(diags)
					}
					value.Set(reflect.ValueOf(newObject))
					return nil
				} else {
					attr, err := d.inferTerraformAttrFromValue(node)
					if err != nil {
						return err
					}
					value.Set(reflect.ValueOf(attr))
					return nil
				}
			default:
				return fmt.Errorf("apijson: cannot deserialize unexpected type to types.ObjectValue")
			}
		}
	}

	if t.Implements(reflect.TypeOf((*customfield.NestedObjectLike)(nil)).Elem()) {
		structType := t.Field(0).Type
		decoderFunc := d.newStructTypeDecoder(structType)
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			objectValue := value.Interface().(customfield.NestedObjectLike)
			if node.Type == gjson.Null {
				if b == Always || objectValue.IsNull() || objectValue.IsUnknown() {
					nullValue := objectValue.NullValue(ctx)
					value.Set(reflect.ValueOf(nullValue))
					return nil
				}
			}

			structValue := reflect.New(structType)
			if !objectValue.IsNull() && !objectValue.IsUnknown() {
				objPtr, _ := objectValue.ValueAny(ctx)
				structValue = reflect.ValueOf(objPtr)
			}
			err := decoderFunc(node, structValue.Elem(), state)
			if err != nil {
				return err
			}
			updated := objectValue.KnownValue(ctx, structValue.Interface())
			value.Set(reflect.ValueOf(updated))
			return nil
		}
	}

	if t.Implements(reflect.TypeOf((*customfield.NestedObjectListLike)(nil)).Elem()) {
		structType := t.Field(0).Type
		structSliceType := reflect.SliceOf(structType)
		var dec decoderFunc
		originalDec := d.typeDecoder(structSliceType)
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			existingObjectListValue := value.Interface().(customfield.NestedObjectListLike)
			if node.Type == gjson.Null {
				if b == Always || existingObjectListValue.IsNullOrUnknown() {
					nullValue := existingObjectListValue.NullValue(ctx)
					value.Set(reflect.ValueOf(nullValue))
					return nil
				}
			}
			if b == IfUnset && (existingObjectListValue.IsNull() || existingObjectListValue.IsUnknown()) {
				// if the value is unset, we want to recursively populate the value from the JSON,
				// not just the computed ones
				dec = d.alwaysUpdateDecoder(structSliceType)
			} else {
				dec = originalDec
			}

			newObjectListValue := reflect.New(structSliceType).Elem()
			existingAny, _ := existingObjectListValue.AsStructSlice(ctx)
			newObjectListValue.Set(reflect.ValueOf(existingAny))

			err := dec(node, newObjectListValue, state)
			if err != nil {
				return err
			}
			structInterface := newObjectListValue.Interface()
			updated, err := knownObjectListValue(existingObjectListValue, structInterface, state)
			if err != nil {
				// leave the existing value in place; the diagnostic recorded on
				// state fails the decode.
				return err
			}
			value.Set(reflect.ValueOf(updated))
			return nil
		}
	}

	if t.Implements(reflect.TypeOf((*customfield.ListLike)(nil)).Elem()) {
		structType := t.Field(0).Type
		sliceOfStruct := reflect.SliceOf(structType)
		var dec decoderFunc
		originalDec := d.typeDecoder(sliceOfStruct)
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			objectListValue := value.Interface().(customfield.ListLike)
			if node.Type == gjson.Null {
				if b == Always || objectListValue.IsNullOrUnknown() {
					nullValue := objectListValue.NullValue(ctx)
					value.Set(reflect.ValueOf(nullValue))
					return nil
				}
			}
			if b == IfUnset && (objectListValue.IsNull() || objectListValue.IsUnknown()) {
				// if the value is unset, we want to recursively populate the value from the JSON,
				// not just the computed ones
				dec = d.alwaysUpdateDecoder(sliceOfStruct)
			} else {
				dec = originalDec
			}
			lv, _ := objectListValue.ValueAttr(ctx)
			val := reflect.New(sliceOfStruct).Elem()
			val.Set(reflect.ValueOf(lv))
			err := dec(node, val, state)
			if err != nil {
				return err
			}
			newObjectList := objectListValue.KnownValue(ctx, val.Interface())
			value.Set(reflect.ValueOf(newObjectList))
			return nil
		}
	}

	if t.Implements(reflect.TypeOf((*customfield.NestedObjectMapLike)(nil)).Elem()) {
		structType := t.Field(0).Type
		structMapType := reflect.MapOf(reflect.TypeOf(""), structType)
		var dec decoderFunc
		originalDec := d.typeDecoder(structMapType)
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			existingObjectMapValue := value.Interface().(customfield.NestedObjectMapLike)
			if node.Type == gjson.Null {
				if b == Always || existingObjectMapValue.IsNull() || existingObjectMapValue.IsUnknown() {
					nullValue := existingObjectMapValue.NullValue(ctx)
					value.Set(reflect.ValueOf(nullValue))
					return nil
				}
			}

			if b == IfUnset && (existingObjectMapValue.IsNull() || existingObjectMapValue.IsUnknown()) {
				// if the value is unset, we want to recursively populate the value from the JSON,
				// not just the computed ones
				dec = d.alwaysUpdateDecoder(structMapType)
			} else {
				dec = originalDec
			}

			newObjectMapValue := reflect.New(structMapType).Elem()
			existingAny, _ := existingObjectMapValue.AsStructMap(ctx)
			newObjectMapValue.Set(reflect.ValueOf(existingAny))
			err := dec(node, newObjectMapValue, state)
			if err != nil {
				return err
			}
			structInterface := newObjectMapValue.Interface()
			updated := existingObjectMapValue.KnownValue(ctx, structInterface)
			value.Set(reflect.ValueOf(updated))
			return nil
		}
	}

	if t.Implements(reflect.TypeOf((*customfield.MapLike)(nil)).Elem()) {
		structType := t.Field(0).Type
		mapOfStruct := reflect.MapOf(reflect.TypeOf(""), structType)
		var dec decoderFunc
		originalDec := d.typeDecoder(mapOfStruct)
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdateNested(value, b) {
				return nil
			}
			objectMapValue := value.Interface().(customfield.MapLike)
			if node.Type == gjson.Null {
				if b == Always || objectMapValue.IsNull() || objectMapValue.IsUnknown() {
					nullValue := objectMapValue.NullValue(ctx)
					value.Set(reflect.ValueOf(nullValue))
					return nil
				}
			}
			if b == IfUnset && (objectMapValue.IsNull() || objectMapValue.IsUnknown()) {
				// if the value is unset, we want to recursively populate the value from the JSON,
				// not just the computed ones
				dec = d.alwaysUpdateDecoder(mapOfStruct)
			} else {
				dec = originalDec
			}
			mv, _ := objectMapValue.ValueAttr(ctx)
			val := reflect.New(mapOfStruct).Elem()
			val.Set(reflect.ValueOf(mv))
			err := dec(node, val, state)
			if err != nil {
				return err
			}
			newObjectMap := objectMapValue.KnownValue(ctx, val.Interface())
			value.Set(reflect.ValueOf(newObjectMap))
			return nil
		}
	}

	if t.Implements(reflect.TypeOf((*basetypes.DynamicValuable)(nil)).Elem()) {
		bsValue := t == reflect.TypeOf(basetypes.DynamicValue{})

		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !shouldUpdatePrimitive(value, b) {
				return nil
			}
			dynValuable := value.Interface().(basetypes.DynamicValuable)
			dynamic, _ := dynValuable.ToDynamicValue(ctx)

			underlying := dynamic.UnderlyingValue()
			if !shouldUpdatePrimitive(reflect.ValueOf(underlying), b) {
				return nil
			}
			if node.Type == gjson.Null && underlying == nil {
				// special case of null means we don't have an underlying type
				val := types.DynamicNull()
				if bsValue {
					value.Set(reflect.ValueOf(val))
				} else {
					value.Set(reflect.ValueOf(customfield.RawNormalizedDynamicValue(val)))
				}
				return nil
			}
			if underlying != nil {
				underlyingValue := reflect.New(reflect.TypeOf(underlying)).Elem()
				underlyingValue.Set(reflect.ValueOf(underlying)) // set any existing type information
				// if we have an underlying value, we can use that type to decode
				dec := d.newTerraformTypeDecoder(reflect.TypeOf(underlying))
				err := dec(node, underlyingValue, state)
				if err != nil {
					return err
				}

				val := types.DynamicValue(underlyingValue.Interface().(attr.Value))
				if bsValue {
					value.Set(reflect.ValueOf(val))
				} else {
					value.Set(reflect.ValueOf(customfield.RawNormalizedDynamicValue(val)))
				}
			} else {
				// just decode from the json itself
				attr, err := d.inferTerraformAttrFromValue(node)
				if err != nil {
					return err
				}

				val := types.DynamicValue(attr)
				if bsValue {
					value.Set(reflect.ValueOf(val))
				} else {
					value.Set(reflect.ValueOf(customfield.RawNormalizedDynamicValue(val)))
				}
			}
			return nil
		}
	}

	if (t == reflect.TypeOf(jsontypes.Normalized{})) {
		return d.decodeTerraformPrimitive(func() any { return jsontypes.NewNormalizedNull() }, func(node gjson.Result, value reflect.Value, state *decoderState) error {
			raw := ""
			switch node.Type {
			case gjson.Number:
				fallthrough
			case gjson.String:
				raw = node.Raw
			default:
				raw = node.String()
			}
			value.Set(reflect.ValueOf(jsontypes.NewNormalizedValue(raw)))
			return nil
		})
	}

	return func(node gjson.Result, value reflect.Value, state *decoderState) error {
		return fmt.Errorf("apijson: cannot deserialize terraform type %v", t)
	}
}

func shouldUpdateNested(value reflect.Value, behavior TerraformUpdateBehavior) bool {
	switch behavior {
	case IfUnset:
		// even if the value is set, nested properties may be
		// unset, so we still update recursively.
		return true
	case OnlyNested:
		attr, ok := value.Interface().(attr.Value)
		if ok && attr.IsNull() {
			return false
		}
		// if the value is not null, we may have nested
		// properties to update.
		return true
	case Always:
		return true
	default:
		return true
	}
}

func shouldUpdatePrimitive(value reflect.Value, behavior TerraformUpdateBehavior) bool {
	switch behavior {
	case IfUnset:
		attr, ok := value.Interface().(attr.Value)
		if ok && (attr.IsNull() || attr.IsUnknown()) {
			return true
		}
		return false
	case OnlyNested:
		return false
	case Always:
		return true
	default:
		return true
	}
}

// knownObjectListValue builds the known NestedObjectList/Set from the decoded
// slice without panicking. Failures (notably duplicate set elements returned by
// the API) are recorded on state as an error diagnostic naming the attribute
// path; with [WithDedupeSets] duplicates are dropped with a warning instead.
func knownObjectListValue(existing customfield.NestedObjectListLike, structSlice any, state *decoderState) (customfield.NestedObjectListLike, error) {
	ctx := context.TODO()
	if state.shouldDedupeSets() {
		if deduper, ok := existing.(customfield.NestedObjectSetLikeDeduper); ok {
			updated, dropped, diags := deduper.KnownValueDeduped(ctx, structSlice)
			if diags.HasError() {
				return nil, state.addKnownValueError(diags)
			}
			if dropped > 0 {
				path := state.pathString()
				state.diags.AddWarning(
					"API returned duplicate set elements",
					fmt.Sprintf("The API response for set attribute %q contained %d duplicate element(s). "+
						"A Terraform set cannot hold duplicates, so the duplicates were dropped from state. "+
						"Removing the duplicates on the server side will make this warning go away.", path, dropped),
				)
			}
			return updated, nil
		}
	}

	withDiags, ok := existing.(customfield.NestedObjectListLikeWithDiagnostics)
	if !ok {
		return existing.KnownValue(ctx, structSlice), nil
	}
	updated, diags := withDiags.KnownValueWithDiagnostics(ctx, structSlice)
	if diags.HasError() {
		return nil, state.addKnownValueError(diags)
	}
	return updated, nil
}

func (s *decoderState) addKnownValueError(diags diag.Diagnostics) error {
	path := s.pathString()
	var summary, detail string
	if customfield.HasDuplicateSetElementError(diags) {
		summary = "API returned duplicate set elements"
		detail = fmt.Sprintf("The API response for set attribute %q contains duplicate elements, which a Terraform set cannot hold. "+
			"Remove the duplicates on the server side. Underlying error: %s", path, errorFromDiagnostics(diags.Errors()))
	} else {
		summary = "Failed to decode API response"
		detail = fmt.Sprintf("Could not build the value for attribute %q from the API response: %s", path, errorFromDiagnostics(diags.Errors()))
	}
	s.diags.AddError(summary, detail)
	return fmt.Errorf("apijson: %s: %s", summary, detail)
}

func (d *decoderBuilder) newStructTypeDecoder(t reflect.Type) decoderFunc {
	// map of json field name to struct field decoders
	decoderFields := map[string][]decoderField{}
	extraDecoder := (*decoderField)(nil)
	inlineDecoder := (*decoderField)(nil)

	if t.Implements(reflect.TypeOf((*attr.Value)(nil)).Elem()) {
		return d.newTerraformTypeDecoder(t)
	}

	// This helper allows us to recursively collect field encoders into a flat
	// array. The parameter `index` keeps track of the access patterns necessary
	// to get to some field.
	var collectFieldDecoders func(r reflect.Type, index []int)
	collectFieldDecoders = func(r reflect.Type, index []int) {
		for i := 0; i < r.NumField(); i++ {
			idx := append(index, i)
			field := t.FieldByIndex(idx)
			if !field.IsExported() {
				continue
			}
			// If this is an embedded struct, traverse one level deeper to extract
			// the fields and get their encoders as well.
			if field.Anonymous {
				collectFieldDecoders(field.Type, idx)
				continue
			}
			// If json tag is not present, then we skip, which is intentionally
			// different behavior from the stdlib.
			ptag, ok := parseJSONStructTag(field)
			if !ok {
				continue
			}
			ptag.tfsdk = field.Tag.Get("tfsdk")

			// sets the appropriate unmarshal behavior if we are only un-marshaling
			// computed properties.
			if d.unmarshalComputedOnly {
				// always skip non-computed fields, but update nested fields
				// if the value is not null
				if ptag.required || ptag.optional {
					d.updateBehavior = OnlyNested
				} else if ptag.computed_optional {
					// skip computed_optional fields only if they are non-null
					d.updateBehavior = IfUnset
				} else {
					// if the value is computed, we always update it.
					// note this is also set for untagged properties, so the default
					// is to update.
					d.updateBehavior = Always
				}
			} else if ptag.noRefresh {
				// if no_refresh is set and we're doing a refresh, then skip the value
				continue
			}

			// We only want to support unexported fields if they're tagged with
			// `extras` because that field shouldn't be part of the public API. We
			// also want to only keep the top level extras
			if ptag.extras && len(index) == 0 {
				extraDecoder = &decoderField{ptag, d.typeDecoder(field.Type.Elem()), idx, field.Name}
				continue
			}
			if ptag.inline && len(index) == 0 {
				inlineDecoder = &decoderField{ptag, d.typeDecoder(field.Type), idx, field.Name}
				continue
			}
			if ptag.metadata {
				continue
			}
			if ptag.name == "-" {
				continue
			}

			oldFormat := d.dateFormat
			dateFormat, ok := parseFormatStructTag(field)
			if ok {
				switch dateFormat {
				case "date-time":
					d.dateFormat = time.RFC3339
				case "date":
					d.dateFormat = "2006-01-02"
				}
			}
			decoderFields[ptag.name] = append(decoderFields[ptag.name], decoderField{ptag, d.typeDecoder(field.Type), idx, field.Name})
			d.dateFormat = oldFormat
			d.updateBehavior = Always // reset the flag
		}
	}
	collectFieldDecoders(t, []int{})

	return func(node gjson.Result, value reflect.Value, state *decoderState) (err error) {
		if field := value.FieldByName("JSON"); field.IsValid() {
			if raw := field.FieldByName("raw"); raw.IsValid() {
				setUnexportedField(raw, node.Raw)
			}
		}

		if inlineDecoder != nil {
			dest := value.FieldByIndex(inlineDecoder.idx)

			if dest.IsValid() && node.Type != gjson.Null {
				err = inlineDecoder.fn(node, dest, state)
			}

			return err
		}

		typedExtraType := reflect.Type(nil)
		typedExtraFields := reflect.Value{}
		if extraDecoder != nil {
			typedExtraType = value.FieldByIndex(extraDecoder.idx).Type()
			typedExtraFields = reflect.MakeMap(typedExtraType)
		}

		nodeMap := node.Map()

		for fieldName, itemNode := range nodeMap {
			dfs, explicit := decoderFields[fieldName]
			for i := range max(len(dfs), 1) {
				dest, fn := reflect.Value{}, (decoderFunc)(nil)
				if explicit {
					df := dfs[i]
					fn = df.fn
					dest = value.FieldByIndex(df.idx)
				}
				if !explicit && extraDecoder != nil {
					dest = reflect.New(typedExtraType.Elem()).Elem()
					fn = extraDecoder.fn
				}

				if dest.IsValid() {
					state.pushPath(fieldName)
					entered := explicit && state.enterField(dfs[i])
					_ = fn(itemNode, dest, state)
					state.leaveField(entered)
					state.popPath()
				}

				if !explicit && extraDecoder != nil {
					typedExtraFields.SetMapIndex(reflect.ValueOf(fieldName), dest)
				}
			}
		}

		// Handle struct fields that are not present in the JSON
		// this is in case they should be initialized to a "null" value
		// that is different from the zero value
		for fieldName, dfs := range decoderFields {
			if _, existsInJson := nodeMap[fieldName]; existsInJson {
				continue
			}
			for _, df := range dfs {
				fn := df.fn
				dest := value.FieldByIndex(df.idx)

				// note that we don't include pointers to structs, because
				// that could be recursive and would cause an infinite loop.
				// if dest.IsValid() && dest.Kind() == reflect.Struct {
				if dest.IsValid() {
					state.pushPath(fieldName)
					entered := state.enterField(df)
					_ = fn(gjson.Result{}, dest, state)
					state.leaveField(entered)
					state.popPath()
				}
			}
		}
		if extraDecoder != nil && typedExtraFields.Len() > 0 {
			value.FieldByIndex(extraDecoder.idx).Set(typedExtraFields)
		}

		return nil
	}
}

func (d *decoderBuilder) newPrimitiveTypeDecoder(t reflect.Type) decoderFunc {
	switch t.Kind() {
	case reflect.String:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetString(n.String())
			if guardStrict(state, n.Type != gjson.String) {
				return fmt.Errorf("apijson: failed to parse string strictly")
			}
			// Everything that is not an object can be loosely stringified.
			if n.Type == gjson.JSON {
				return fmt.Errorf("apijson: failed to parse string")
			}
			if guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed string enum validation")
			}
			return nil
		}
	case reflect.Bool:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetBool(n.Bool())
			if guardStrict(state, n.Type != gjson.True && n.Type != gjson.False) {
				return fmt.Errorf("apijson: failed to parse bool strictly")
			}
			// Numbers and strings that are either 'true' or 'false' can be loosely
			// deserialized as bool.
			if n.Type == gjson.String && (n.Raw != "true" && n.Raw != "false") || n.Type == gjson.JSON {
				return fmt.Errorf("apijson: failed to parse bool")
			}
			if guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed bool enum validation")
			}
			return nil
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetInt(n.Int())
			if guardStrict(state, n.Type != gjson.Number || n.Num != float64(int(n.Num))) {
				return fmt.Errorf("apijson: failed to parse int strictly")
			}
			// Numbers, booleans, and strings that maybe look like numbers can be
			// loosely deserialized as numbers.
			if n.Type == gjson.JSON || (n.Type == gjson.String && !canParseAsNumber(n.Str)) {
				return fmt.Errorf("apijson: failed to parse int")
			}
			if guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed int enum validation")
			}
			return nil
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetUint(n.Uint())
			if guardStrict(state, n.Type != gjson.Number || n.Num != float64(int(n.Num)) || n.Num < 0) {
				return fmt.Errorf("apijson: failed to parse uint strictly")
			}
			// Numbers, booleans, and strings that maybe look like numbers can be
			// loosely deserialized as uint.
			if n.Type == gjson.JSON || (n.Type == gjson.String && !canParseAsNumber(n.Str)) {
				return fmt.Errorf("apijson: failed to parse uint")
			}
			if guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed uint enum validation")
			}
			return nil
		}
	case reflect.Float32, reflect.Float64:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetFloat(n.Float())
			if guardStrict(state, n.Type != gjson.Number) {
				return fmt.Errorf("apijson: failed to parse float strictly")
			}
			// Numbers, booleans, and strings that maybe look like numbers can be
			// loosely deserialized as floats.
			if n.Type == gjson.JSON || (n.Type == gjson.String && !canParseAsNumber(n.Str)) {
				return fmt.Errorf("apijson: failed to parse float")
			}
			if guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed float enum validation")
			}
			return nil
		}
	default:
		return func(node gjson.Result, v reflect.Value, state *decoderState) error {
			return fmt.Errorf("unknown type received at primitive decoder: %s", t.String())
		}
	}
}

func decodeTime(format string, value string, state *decoderState) (*time.Time, error) {
	parsed, err := time.Parse(format, value)
	if err == nil {
		return &parsed, nil
	}

	if guardStrict(state, true) {
		return nil, err
	}

	layouts := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05Z0700",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05Z0700",
		"2006-01-02 15:04:05",
	}

	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return &parsed, nil
		}
	}

	return nil, fmt.Errorf("unable to leniently parse date-time string: %s", value)
}

func (d *decoderBuilder) newTimeTypeDecoder(t reflect.Type) decoderFunc {
	format := d.dateFormat
	return func(n gjson.Result, v reflect.Value, state *decoderState) error {
		parsed, err := decodeTime(format, n.Str, state)
		if err == nil {
			v.Set(reflect.ValueOf(*parsed).Convert(t))
		}
		return err
	}
}

func (d *decoderBuilder) newCustomTimeTypeDecoder(t reflect.Type) decoderFunc {
	b := d.updateBehavior
	format := d.dateFormat
	return func(n gjson.Result, v reflect.Value, state *decoderState) error {
		if !shouldUpdatePrimitive(v, b) {
			return nil
		}
		if n.Type == gjson.Null {
			v.Set(reflect.ValueOf(timetypes.NewRFC3339Null()))
			return nil
		}
		parsed, err := decodeTime(format, n.Str, state)
		if err == nil {
			val := timetypes.NewRFC3339TimePointerValue(parsed)
			v.Set(reflect.ValueOf(val).Convert(t))
		}
		return err
	}
}

func setUnexportedField(field reflect.Value, value any) {
	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(reflect.ValueOf(value))
}

func guardStrict(state *decoderState, cond bool) bool {
	if !cond {
		return false
	}

	if state.strict {
		return true
	}

	state.exactness = loose
	return false
}

func canParseAsNumber(str string) bool {
	_, err := strconv.ParseFloat(str, 64)
	return err == nil
}

func guardUnknown(state *decoderState, v reflect.Value) bool {
	if have, ok := v.Interface().(interface{ IsKnown() bool }); guardStrict(state, ok && !have.IsKnown()) {
		return true
	}
	return false
}

func (d *decoderBuilder) inferTerraformAttrFromValue(node gjson.Result) (attr.Value, error) {
	ctx := context.TODO()
	switch node.Type {
	case gjson.Null:
		return types.DynamicNull(), nil
	case gjson.True:
		return types.BoolValue(true), nil
	case gjson.False:
		return types.BoolValue(false), nil
	case gjson.Number:
		_, err := strconv.ParseInt(node.String(), 10, 64)
		if err == nil {
			return types.Int64Value(node.Int()), nil
		}
		return type_helpers.NewFloat64ValueFromString(node.String())
	case gjson.String:
		return types.StringValue(node.String()), nil
	case gjson.JSON:
		if node.IsArray() {
			isHomogeneous, elementType, attributes, elementTypes := d.analyzeArrayTypes(node)
			if isHomogeneous {
				// Create ListValue for homogeneous arrays
				newVal, diags := basetypes.NewListValue(elementType, attributes)
				if diags.HasError() {
					return nil, errorFromDiagnostics(diags)
				}
				return newVal, nil
			} else {
				// Create TupleValue for heterogeneous arrays
				newVal, diags := basetypes.NewTupleValue(elementTypes, attributes)
				if diags.HasError() {
					return nil, errorFromDiagnostics(diags)
				}
				return newVal, nil
			}
		} else if node.IsObject() {
			attributes := map[string]attr.Value{}
			attributeTypes := map[string]attr.Type{}
			loopErr := error(nil)
			node.ForEach(func(key, value gjson.Result) bool {
				attr, err := d.inferTerraformAttrFromValue(value)
				if err != nil {
					loopErr = err
					return false
				}
				attributes[key.String()] = attr
				attributeTypes[key.String()] = attr.Type(ctx)
				return true
			})
			if loopErr != nil {
				return nil, loopErr
			}
			newVal, diags := basetypes.NewObjectValue(attributeTypes, attributes)
			if diags.HasError() {
				return nil, errorFromDiagnostics(diags)
			}
			return newVal, nil
		}

	}
	return nil, fmt.Errorf("apijson: cannot infer terraform attribute from value")
}

// analyzeArrayTypes analyzes a JSON array and determines if it's homogeneous or heterogeneous
// Returns: (isHomogeneous, elementType, attributes, elementTypes)
func (d *decoderBuilder) analyzeArrayTypes(node gjson.Result) (bool, attr.Type, []attr.Value, []attr.Type) {
	ctx := context.TODO()
	attributes := []attr.Value{}
	elementTypes := []attr.Type{}
	var firstElementType attr.Type
	isHomogeneous := true

	node.ForEach(func(_, value gjson.Result) bool {
		val, err := d.inferTerraformAttrFromValue(value)
		if err != nil {
			return false
		}

		valType := val.Type(ctx)
		attributes = append(attributes, val)
		elementTypes = append(elementTypes, valType)

		if firstElementType == nil {
			firstElementType = valType
		} else if !firstElementType.Equal(valType) {
			isHomogeneous = false
		}

		return true
	})

	return isHomogeneous, firstElementType, attributes, elementTypes
}

func (d *decoderBuilder) parseArrayOfValues(node gjson.Result) (attr.Type, []attr.Value, error) {
	ctx := context.TODO()
	loopErr := error(nil)
	attributes := []attr.Value{}
	var elementType attr.Type
	node.ForEach(func(_, value gjson.Result) bool {
		val, err := d.inferTerraformAttrFromValue(value)
		if err != nil {
			loopErr = err
			return false
		}
		elementType = val.Type(ctx)
		attributes = append(attributes, val)
		return true
	})
	if loopErr != nil {
		return nil, nil, loopErr
	}
	return elementType, attributes, nil
}

func (d *decoderBuilder) alwaysUpdateDecoder(t reflect.Type) decoderFunc {
	normalBuilder := &decoderBuilder{
		root:                  d.root,
		dateFormat:            d.dateFormat,
		unmarshalComputedOnly: false,
		updateBehavior:        Always,
	}
	return normalBuilder.typeDecoder(t)
}
