package test_helpers

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	ds "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rs "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
)

var _ codingerror = (*mismatch)(nil)
var _ codingerror = (*missing)(nil)
var _ codingerror = (*bug)(nil)
var _ codingerror = (*unmodelled)(nil)
var _ codingerror = (*unknownable)(nil)
var _ error = (*codingerrors)(nil)
var _ attrlike = (*att)(nil)
var _ attrlike = (*attri)(nil)

type codingerror interface {
	error
	id() string
}

type path []string

type attrlike interface {
	val() any
	tag() string
	custom(path) any
}

type bug struct {
	path path
	msg  string
}

type missing struct {
	path path
	kind string
	what string
}

type mismatch struct {
	path     path
	expected string
	tagging  bool
	tags     string
	actual   reflect.Type
}

// unmodelled: a model struct field carries a `tfsdk` tag that has no schema
// attribute at the same path. The framework fails every state/plan conversion
// for such a model with "Value Conversion Error" (#7383).
type unmodelled struct {
	path   path
	field  string
	actual reflect.Type
}

// unknownable: the schema attribute is Computed (or Optional+Computed) with a
// customfield.* CustomType, but the model field is a plain Go type that cannot
// hold an unknown value, so req.Plan.Get fails whenever the attribute is
// unknown in the plan (#7400).
type unknownable struct {
	path     path
	tag      string
	expected reflect.Type
	actual   reflect.Type
}

func (path path) pathName() string {
	return "." + strings.Join(path, ".")
}

func (e *bug) Error() string {
	return fmt.Sprintf("bug at %q: %q", e.id(), e.msg)
}
func (e *missing) Error() string {
	return fmt.Sprintf("missing at %q on %s: %q", e.id(), e.kind, e.what)
}
func (e *mismatch) Error() string {
	found := "<MISSING>"
	if e.tagging {
		found = e.tags
	} else if e.actual != nil {
		found = e.actual.Name()
		if found == "" {
			found = e.actual.Kind().String()
		}
	}
	return fmt.Sprintf("mismatch at %q: expected %q, received %q", e.id(), e.expected, found)
}

func (e *unmodelled) Error() string {
	return fmt.Sprintf("mismatch at %q: model field %s (%s) has no schema attribute", e.id(), e.field, e.actual)
}
func (e *unknownable) Error() string {
	return fmt.Sprintf("mismatch at %q: schema attribute is %s with CustomType value %s, but model field type %s cannot hold unknown", e.id(), e.tag, e.expected, e.actual)
}

func (e *unmodelled) id() string {
	return e.path.pathName()
}
func (e *unknownable) id() string {
	return e.path.pathName()
}
func (e *bug) id() string {
	return e.path.pathName()
}
func (e *missing) id() string {
	return e.path.pathName()
}
func (e *mismatch) id() string {
	return e.path.pathName()
}

type codingerrors []codingerror

func (errs *codingerrors) Ignore(t *testing.T, paths ...string) {
	acc := map[string]any{}
	for _, path := range paths {
		acc[path] = nil
	}
	*errs = slices.DeleteFunc(*errs, func(err codingerror) bool {
		id := err.id()
		_, ok := acc[id]
		if ok {
			delete(acc, id)
		}
		return ok
	})
	if len(acc) > 0 {
		t.Errorf("Superfluous ignore paths: %v", acc)
	}
}

func (errs *codingerrors) Error() string {
	e := []string{}
	for _, err := range *errs {
		e = append(e, err.Error())
	}
	return strings.Join(e, "\n")
}

func (errs *codingerrors) Report(t *testing.T) {
	for _, err := range *errs {
		t.Error(err.Error())
	}
	if len(*errs) > 0 {
		t.Logf("If you are implementing a custom solution, you can suppress these warning(s) by adding the following to the test, as an example:\n + errs.Ignore(%q)\n", (*errs)[0].id())
	}
}

type att struct{ v attr.Type }
type attri struct{ v ds.Attribute }

func (a *att) val() any {
	return a.v
}
func (a *attri) val() any {
	return a.v
}

func (a *att) tag() string {
	return ""
}
func (a *attri) tag() string {
	if a.v.IsRequired() {
		return "required"
	}

	computed, optional := a.v.IsComputed(), a.v.IsOptional()
	if computed && optional {
		return "computed_optional"
	} else if computed {
		return "computed"
	} else if optional {
		return "optional"
	} else {
		return ""
	}
}

func (a *att) custom(path) any {
	return nil
}
func (a *attri) custom(path path) any {
	switch v := (a.v).(type) {
	case ds.BoolAttribute:
		return v.CustomType
	case rs.BoolAttribute:
		return v.CustomType

	case ds.Int64Attribute:
		return v.CustomType
	case rs.Int64Attribute:
		return v.CustomType

	case ds.Float64Attribute:
		return v.CustomType
	case rs.Float64Attribute:
		return v.CustomType

	case ds.NumberAttribute:
		return v.CustomType
	case rs.NumberAttribute:
		return v.CustomType

	case ds.StringAttribute:
		return v.CustomType
	case rs.StringAttribute:
		return v.CustomType

	case ds.ListAttribute:
		return v.CustomType
	case rs.ListAttribute:
		return v.CustomType

	case ds.SetAttribute:
		return v.CustomType
	case rs.SetAttribute:
		return v.CustomType

	case ds.MapAttribute:
		return v.CustomType
	case rs.MapAttribute:
		return v.CustomType

	case ds.ObjectAttribute:
		return v.CustomType
	case rs.ObjectAttribute:
		return v.CustomType

	case ds.SingleNestedAttribute:
		return v.CustomType
	case rs.SingleNestedAttribute:
		return v.CustomType

	case ds.ListNestedAttribute:
		return v.CustomType
	case rs.ListNestedAttribute:
		return v.CustomType

	case ds.SetNestedAttribute:
		return v.CustomType
	case rs.SetNestedAttribute:
		return v.CustomType

	case ds.MapNestedAttribute:
		return v.CustomType
	case rs.MapNestedAttribute:
		return v.CustomType

	default:
		log.Printf("custom: Unexpected attribute type at %q: %T", path.pathName(), v)
		return nil
	}
}

// walker carries per-entrypoint options through the recursive walk.
//
// strict enables the checks that only apply to resources, whose plan can carry
// unknown values for computed attributes:
//   - reverse walk: every `tfsdk`-tagged model field must have a schema attribute
//   - a Computed attribute with a customfield.* CustomType must be modelled with
//     that custom value type, not a plain Go type that cannot hold unknown
type walker struct {
	strict bool
}

func ValidateDataSourceModelSchemaIntegrity(model any, schema ds.Schema) codingerrors {
	w := walker{}
	path := []string{}
	attributes := map[string]attrlike{}
	for name, attr := range schema.Attributes {
		attributes[name] = &attri{attr}
	}
	return w.walkAttributes(path, reflect.TypeOf(model), attributes)
}

func ValidateResourceModelSchemaIntegrity(model any, schema rs.Schema) codingerrors {
	w := walker{strict: true}
	path := []string{}
	attributes := map[string]attrlike{}
	for name, attr := range schema.Attributes {
		attributes[name] = &attri{attr}
	}
	return w.walkAttributes(path, reflect.TypeOf(model), attributes)
}

func deref(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Ptr {
		return deref(t.Elem())
	}
	return t
}

func checkTag(path []string, attr attrlike, field reflect.StructField) (errs codingerrors) {
	tag := attr.tag()
	if tag == "" {
		return
	}
	tagged, tags := false, []string{}

	for _, label := range []string{"path", "query", "json"} {
		if labelled, ok := field.Tag.Lookup(label); ok {
			tagged = true
			tags = append(tags, strings.Split(labelled, ",")...)
		}
	}

	if !tagged {
		return
	}
	if slices.Contains(tags, tag) {
		return
	}
	return codingerrors{&mismatch{path: path, expected: tag, tagging: true, tags: strings.Join(tags, ",")}}
}

func (w walker) checkCustom(path []string, attribute attrlike, model reflect.Type) (errs codingerrors) {
	custom := attribute.custom(path)
	if custom == nil {
		return
	}

	if a, ok := custom.(attr.Type); ok {
		custom = a.ValueType(context.TODO())
	}

	t := deref(reflect.TypeOf(custom))

	// plain Go model type (slice, map, struct, ...): only the framework's own
	// value types and customfield values can represent unknown. The plain type
	// is tolerated unless the attribute can be unknown in a resource plan and
	// the schema already opted into a customfield type for exactly that reason.
	if !model.Implements(attrValueType) {
		if !w.strict || t.PkgPath() != customfieldPkgPath {
			return
		}
		if tag := attribute.tag(); strings.HasPrefix(tag, "computed") {
			return codingerrors{&unknownable{path: slices.Clone(path), tag: tag, expected: t, actual: model}}
		}
		return
	}

	if model.ConvertibleTo(t) {
		return
	}

	return codingerrors{&mismatch{path: path, expected: t.Name(), actual: model}}
}

var attrValueType = reflect.TypeOf((*attr.Value)(nil)).Elem()
var customfieldPkgPath = reflect.TypeOf(customfield.NormalizedDynamicType{}).PkgPath()

func (w walker) walkAttributes(path []string, model reflect.Type, attributes map[string]attrlike) (errs codingerrors) {
	model = deref(model)
	if model.Kind() != reflect.Struct {
		return append(errs, &mismatch{path: path, expected: "Struct", actual: model})
	}

	path = append(path, "@"+model.Name())
	fields := map[string]reflect.StructField{}
	for i := 0; i < model.NumField(); i++ {
		field := model.Field(i)
		if tag, ok := field.Tag.Lookup("tfsdk"); ok {
			fields[tag] = field
		}
	}
	for name, attr := range attributes {
		index := append(slices.Clone(path), name)
		if field, ok := fields[name]; ok {
			errs = append(append(errs, checkTag(index, attr, field)...), w.walk(index, attr, field.Type)...)
		} else {
			errs = append(errs, &mismatch{path: index, expected: fmt.Sprintf("%T", attr.val()), actual: nil})
		}
	}
	if !w.strict {
		return
	}
	// reverse walk: model -> schema. Nested structs are reached through the
	// forward walk above, so this runs at every level the forward walk visits.
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if _, ok := attributes[name]; ok || name == "-" {
			continue
		}
		field := fields[name]
		errs = append(errs, &unmodelled{path: append(slices.Clone(path), name), field: field.Name, actual: field.Type})
	}
	return
}

// workaround for lack of generic param in reflection
// we store an instance of the generics in struct itself
// https://github.com/golang/go/issues/54393
func genericParam(t reflect.Type, idx int) reflect.Type {
	t = deref(t)
	if t.Kind() != reflect.Struct {
		return nil
	}
	if t.NumField() <= idx {
		return nil
	}
	return t.Field(idx).Type
}

func checkMapKeys(path []string, model reflect.Type) (errs codingerrors) {
	if model.Kind() != reflect.Map {
		return
	}
	if deref(model.Key()).Kind() != reflect.String {
		return append(errs, &bug{path: path, msg: "checkMapKeys: Expected string keys"})
	}
	return
}

func (w walker) walkCollection(path path, collection attr.TypeWithElementType, kind reflect.Kind, model reflect.Type) (errs codingerrors) {
	model = deref(model)
	idx, exp, eltype := "[]", "List[T]", collection.ElementType()
	bstype, reflectype := reflect.TypeOf((*basetypes.ListValuable)(nil)), reflect.Slice

	if eltype == nil {
		return append(errs, &bug{path: path, msg: "walkCollection: Unexpected nil ElementType"})
	}
	switch t := collection.(type) {
	case basetypes.ListTypable:
	case basetypes.SetTypable:
		idx, exp = "<>", "Set<T>"
		bstype = reflect.TypeOf((*basetypes.SetValuable)(nil))
	case basetypes.MapTypable:
		idx, exp, reflectype = "{}", "Map{T}", reflect.Map
		bstype = reflect.TypeOf((*basetypes.MapValuable)(nil))
	default:
		log.Printf("walkCollection: Unexpected attribute type at %q: %T", path.pathName(), t)
		return
	}

	if kind == reflectype {
		errs = append(errs, checkMapKeys(path, model)...)
		model = deref(model.Elem())
	} else if model.Implements(bstype.Elem()) {
		model = genericParam(model, 0)
	} else {
		return append(errs, &mismatch{path: path, expected: exp, actual: model})
	}
	return append(errs, w.walk(append(path, idx), &att{eltype}, model)...)
}

func (w walker) walkAttriCollection(path path, attribute ds.Attribute, kind reflect.Kind, model reflect.Type) (errs codingerrors) {
	model = deref(model)
	idx, exp, eltype := "[]", "List[T]", (attr.Type)(nil)
	bstype, reflectype := reflect.TypeOf((*basetypes.ListValuable)(nil)), reflect.Slice

	switch t := attribute.(type) {
	case ds.ListAttribute:
		eltype = t.ElementType
	case rs.ListAttribute:
		eltype = t.ElementType
	case ds.SetAttribute:
		idx, exp, eltype = "<>", "Set<T>", t.ElementType
		bstype = reflect.TypeOf((*basetypes.SetValuable)(nil))
	case rs.SetAttribute:
		idx, exp, eltype = "<>", "Set<T>", t.ElementType
		bstype = reflect.TypeOf((*basetypes.SetValuable)(nil))
	case ds.MapAttribute:
		idx, exp, eltype = "{}", "Map{T}", t.ElementType
		bstype, reflectype = reflect.TypeOf((*basetypes.MapValuable)(nil)), reflect.Map
	case rs.MapAttribute:
		idx, exp, eltype = "{}", "Map{T}", t.ElementType
		bstype, reflectype = reflect.TypeOf((*basetypes.MapValuable)(nil)), reflect.Map
	default:
		log.Printf("walkAttriCollection: Unexpected attribute type at %q: %T", path.pathName(), t)
		return
	}

	if eltype == nil {
		return append(errs, &bug{path: path, msg: "walkAttriCollection: Unexpected nil ElementType"})
	}

	if kind == reflectype {
		errs = append(errs, checkMapKeys(path, model)...)
		errs = append(errs, w.checkCustom(path, &attri{attribute}, model)...)
		model = deref(model.Elem())
	} else if model.Implements(bstype.Elem()) {
		for ty, t := range map[string]reflect.Type{
			"List": reflect.TypeOf(basetypes.ListValue{}),
			"Set":  reflect.TypeOf(basetypes.SetValue{}),
			"Map":  reflect.TypeOf(basetypes.MapValue{}),
		} {
			if model.AssignableTo(t) {
				return append(errs, &bug{path: path, msg: fmt.Sprintf("walkAttriCollection: Should use customfield.%s instead of %s", ty, t)})
			}
		}
		model = genericParam(model, 0)
	} else {
		return append(errs, &mismatch{path: path, expected: exp, actual: model})
	}
	return append(errs, w.walk(append(path, idx), &att{eltype}, model)...)
}

func (w walker) walkNested(path path, attribute ds.NestedAttribute, kind reflect.Kind, model reflect.Type) (errs codingerrors) {
	model = deref(model)
	idx, exp := []string{}, "{...}"
	basetype, reflectype := reflect.TypeOf((*basetypes.ObjectValuable)(nil)), reflect.Struct

	switch a := attribute.(type) {
	case ds.SingleNestedAttribute, rs.SingleNestedAttribute:
	case ds.ListNestedAttribute, rs.ListNestedAttribute:
		basetype, reflectype = reflect.TypeOf((*basetypes.ListValuable)(nil)), reflect.Slice
		idx, exp = []string{"[]"}, "List[...]"
	case ds.SetNestedAttribute, rs.SetNestedAttribute:
		basetype, reflectype = reflect.TypeOf((*basetypes.SetValuable)(nil)), reflect.Slice
		idx, exp = []string{"<>"}, "Set<...>"
	case ds.MapNestedAttribute, rs.MapNestedAttribute:
		basetype, reflectype = reflect.TypeOf((*basetypes.MapValuable)(nil)), reflect.Map
		idx, exp = []string{"{}"}, "Map{...}"
	default:
		log.Printf("walkNested: Unexpected attribute type %q: %T", path.pathName(), a)
		return
	}

	if kind == reflectype && reflectype != reflect.Struct {
		errs = append(errs, checkMapKeys(path, model)...)
		errs = append(errs, w.checkCustom(path, &attri{attribute}, model)...)
		model = deref(model.Elem())
	} else if model.Implements(basetype.Elem()) {
		errs = append(errs, w.checkCustom(append(path, idx...), &attri{attribute}, model)...)
		model = genericParam(model, 0)
	} else if kind == reflect.Struct {
		errs = append(errs, w.checkCustom(path, &attri{attribute}, model)...)
	}

	if model.Kind() != reflect.Struct {
		return append(errs, &mismatch{path: path, expected: exp, actual: model})
	}

	attributes := map[string]attrlike{}
	for name, nested := range attribute.GetNestedObject().GetAttributes() {
		attributes[name] = &attri{nested}
	}
	return append(errs, w.walkAttributes(append(path, idx...), model, attributes)...)
}

func (w walker) walk(path path, attribute attrlike, model reflect.Type) (errs codingerrors) {
	model = deref(model)
	kind := model.Kind()

	switch a := attribute.val().(type) {
	case ds.DynamicAttribute, rs.DynamicAttribute:
		if !model.Implements(reflect.TypeOf((*basetypes.DynamicValuable)(nil)).Elem()) {
			return append(errs, &mismatch{path: path, expected: "Dynamic", actual: model})
		}
		if at, ok := a.(rs.DynamicAttribute); ok {
			if !slices.ContainsFunc(at.PlanModifiers, func(m planmodifier.Dynamic) bool {
				_, ok := m.(customfield.NormalizingDynamicPlanModifier)
				return ok
			}) {
				return append(errs, &missing{path: path, kind: "schema", what: "PlanModifiers: []planmodifier.Dynamic{customfield.NormalizeDynamicPlanModifier()}"})
			}
		}
	case ds.BoolAttribute, rs.BoolAttribute, basetypes.BoolType:
		if model.Implements(reflect.TypeOf((*basetypes.BoolValuable)(nil)).Elem()) {
			return append(errs, w.checkCustom(path, attribute, model)...)
		} else if kind != reflect.Bool {
			return append(errs, &mismatch{path: path, expected: "Bool", actual: model})
		}
	case ds.Int64Attribute, rs.Int64Attribute, basetypes.Int64Type:
		if model.Implements(reflect.TypeOf((*basetypes.Int64Valuable)(nil)).Elem()) {
			return append(errs, w.checkCustom(path, attribute, model)...)
		} else if kind != reflect.Int && kind != reflect.Int64 {
			return append(errs, &mismatch{path: path, expected: "Int", actual: model})
		}
	case ds.Float64Attribute, rs.Float64Attribute, basetypes.Float64Type:
		if model.Implements(reflect.TypeOf((*basetypes.Float64Valuable)(nil)).Elem()) {
			return append(errs, w.checkCustom(path, attribute, model)...)
		} else if kind != reflect.Float64 {
			return append(errs, &mismatch{path: path, expected: "Float", actual: model})
		}
	case ds.NumberAttribute, rs.NumberAttribute, basetypes.NumberType:
		if model.Implements(reflect.TypeOf((*basetypes.NumberValuable)(nil)).Elem()) {
			return append(errs, w.checkCustom(path, attribute, model)...)
		} else if model.ConvertibleTo(reflect.TypeOf(big.Int{})) || model.ConvertibleTo(reflect.TypeOf(big.Float{})) {
			return append(errs, &mismatch{path: path, expected: "Number", actual: model})
		}
	case timetypes.RFC3339Type:
		if !model.ConvertibleTo(reflect.TypeOf(timetypes.RFC3339{})) {
			return append(errs, &mismatch{path: path, expected: "Time", actual: model})
		}
	case jsontypes.NormalizedType:
		if !model.ConvertibleTo(reflect.TypeOf(jsontypes.Normalized{})) {
			return append(errs, &mismatch{path: path, expected: "JSON", actual: model})
		}
	case ds.StringAttribute, rs.StringAttribute, basetypes.StringType:
		if model.Implements(reflect.TypeOf((*basetypes.StringValuable)(nil)).Elem()) {
			return append(errs, w.checkCustom(path, attribute, model)...)
		} else if kind != reflect.String {
			return append(errs, &mismatch{path: path, expected: "String", actual: model})
		}
	case basetypes.ListType, basetypes.SetType, basetypes.MapType:
		return append(errs, w.walkCollection(path, a.(attr.TypeWithElementType), kind, model)...)
	case ds.ListAttribute, ds.SetAttribute, ds.MapAttribute, rs.ListAttribute, rs.SetAttribute, rs.MapAttribute:
		return append(errs, w.walkAttriCollection(path, a.(ds.Attribute), kind, model)...)
	case ds.ObjectAttribute, rs.ObjectAttribute, basetypes.ObjectType:
		if model.Implements(reflect.TypeOf((*basetypes.ObjectValuable)(nil)).Elem()) {
			errs = append(errs, w.checkCustom(path, attribute, model)...)
			model = genericParam(model, 0)
		} else if kind != reflect.Struct {
			return append(errs, &mismatch{path: path, expected: "Object", actual: model})
		} else {
			errs = append(errs, w.checkCustom(path, attribute, model)...)
		}
		attributes := map[string]attrlike{}
		switch objt := a.(type) {
		case ds.ObjectAttribute:
			for name, nested := range objt.AttributeTypes {
				attributes[name] = &att{nested}
			}
		case rs.ObjectAttribute:
			for name, nested := range objt.AttributeTypes {
				attributes[name] = &att{nested}
			}
		case basetypes.ObjectType:
			for name, nested := range objt.AttrTypes {
				attributes[name] = &att{nested}
			}
		}
		return append(errs, w.walkAttributes(path, model, attributes)...)
	case ds.SingleNestedAttribute, ds.ListNestedAttribute, ds.MapNestedAttribute, ds.SetNestedAttribute, rs.SingleNestedAttribute, rs.SetNestedAttribute, rs.ListNestedAttribute, rs.MapNestedAttribute:
		return append(errs, w.walkNested(path, a.(ds.NestedAttribute), kind, model)...)
	default:
		log.Printf("walk: Unexpected attribute type at %q: %T", path.pathName(), a)
	}

	return
}
