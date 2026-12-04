package worker_version

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func sortByName[T any](values []T, name func(T) string) bool {
	compare := func(a, b T) int {
		return strings.Compare(name(a), name(b))
	}
	reordered := !slices.IsSortedFunc(values, compare)
	slices.SortFunc(values, compare)
	return reordered
}

func bindingName(binding attr.Value, diags *diag.Diagnostics) (types.String, bool) {
	obj, ok := binding.(basetypes.ObjectValue)
	if !ok {
		if diags != nil {
			diags.AddError("Invalid element type", "Expected element type to be basetypes.ObjectType.")
		}
		return types.StringNull(), false
	}
	nameAttr, ok := obj.Attributes()["name"]
	if !ok {
		if diags != nil {
			diags.AddError("Invalid element", "Missing 'name' attribute")
		}
		return types.StringNull(), false
	}
	name, ok := nameAttr.(types.String)
	if !ok {
		if diags != nil {
			diags.AddError("Invalid element", "'name' attribute must be a string")
		}
		return types.StringNull(), false
	}
	return name, true
}

// ReorderResponseBindingsToMatchPlan reorders response bindings by name so
// UnmarshalComputed merges each binding's computed fields with the matching
// planned binding. planBindings must already be sorted by name.
func ReorderResponseBindingsToMatchPlan(response []byte, planBindings customfield.NestedObjectList[WorkerVersionBindingsModel]) ([]byte, error) {
	if planBindings.IsNull() || planBindings.IsUnknown() {
		return response, nil
	}

	responseBindings := gjson.GetBytes(response, "result.bindings")
	bindings := responseBindings.Array()
	if !responseBindings.IsArray() || len(bindings) == 0 {
		return response, nil
	}

	reordered := sortByName(bindings, func(binding gjson.Result) string {
		return binding.Get("name").String()
	})

	plan := planBindings.Elements()
	if len(bindings) != len(plan) {
		return response, fmt.Errorf("binding count mismatch: response has %d, plan has %d", len(bindings), len(plan))
	}

	reorderedBindings := make([]string, len(bindings))
	for i, binding := range bindings {
		planName, ok := bindingName(plan[i], nil)
		responseName := binding.Get("name")
		if !responseName.Exists() || responseName.Type != gjson.String {
			return response, fmt.Errorf("response binding %d has an invalid name", i)
		}
		if !ok || planName.IsNull() || planName.IsUnknown() || planName.ValueString() != responseName.String() {
			return response, fmt.Errorf("binding name mismatch: response has %q, plan has %q", responseName.String(), planName.ValueString())
		}
		reorderedBindings[i] = binding.Raw
	}
	if !reordered {
		return response, nil
	}

	reorderedResponse, err := sjson.SetRawBytes(response, "result.bindings", []byte("["+strings.Join(reorderedBindings, ",")+"]"))
	if err != nil {
		return response, fmt.Errorf("update response JSON: %w", err)
	}

	return reorderedResponse, nil
}

// ReorderResponseBindingsToMatchState puts response bindings in the order of
// the same-named bindings in state, with any others last, so Unmarshal merges
// each binding into its own prior value. The API returns bindings sorted by
// the database's collation, which can differ from the order in state.
func ReorderResponseBindingsToMatchState(response []byte, stateBindings customfield.NestedObjectList[WorkerVersionBindingsModel]) ([]byte, error) {
	if stateBindings.IsNull() || stateBindings.IsUnknown() {
		return response, nil
	}

	responseBindings := gjson.GetBytes(response, "result.bindings")
	bindings := responseBindings.Array()
	if !responseBindings.IsArray() || len(bindings) < 2 {
		return response, nil
	}

	position := make(map[string]int, len(stateBindings.Elements()))
	for i, binding := range stateBindings.Elements() {
		if name, ok := bindingName(binding, nil); ok && !name.IsNull() && !name.IsUnknown() {
			position[name.ValueString()] = i
		}
	}
	rank := func(binding gjson.Result) int {
		if i, ok := position[binding.Get("name").String()]; ok {
			return i
		}
		return len(position)
	}
	compare := func(a, b gjson.Result) int {
		return rank(a) - rank(b)
	}
	if slices.IsSortedFunc(bindings, compare) {
		return response, nil
	}
	slices.SortStableFunc(bindings, compare)

	reorderedBindings := make([]string, len(bindings))
	for i, binding := range bindings {
		reorderedBindings[i] = binding.Raw
	}
	reorderedResponse, err := sjson.SetRawBytes(response, "result.bindings", []byte("["+strings.Join(reorderedBindings, ",")+"]"))
	if err != nil {
		return response, fmt.Errorf("update response JSON: %w", err)
	}
	return reorderedResponse, nil
}

func readFile(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		dirname, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not expand home directory in path %s: %w", path, err)
		}
		path = filepath.Join(dirname, path[2:])
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("could not read file %s: %w", path, err)
	}

	return string(content), nil
}

func calculateFileHash(filePath string) (string, error) {
	if strings.HasPrefix(filePath, "~/") {
		dirname, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not expand home directory in path %s: %w", filePath, err)
		}
		filePath = filepath.Join(dirname, filePath[2:])
	}
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func calculateStringHash(content string) (string, error) {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:]), nil
}

func ComputeSHA256HashOfContent() planmodifier.String {
	return computeSHA256HashOfContentModifier{}
}

var _ planmodifier.String = &computeSHA256HashOfContentModifier{}

type computeSHA256HashOfContentModifier struct{}

func (c computeSHA256HashOfContentModifier) Description(_ context.Context) string {
	return "Calculates the SHA-256 hash of the provided module content."
}

func (c computeSHA256HashOfContentModifier) MarkdownDescription(ctx context.Context) string {
	return c.Description(ctx)
}

func (c computeSHA256HashOfContentModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.Config.Raw.IsNull() {
		return
	}

	contentFilePath := req.Path.ParentPath().AtName("content_file")
	contentBase64Path := req.Path.ParentPath().AtName("content_base64")

	var contentFile types.String
	var contentBase64 types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, contentFilePath, &contentFile)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, contentBase64Path, &contentBase64)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !contentFile.IsNull() && !contentFile.IsUnknown() {
		contentSHA256, err := calculateFileHash(contentFile.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, "Error computing SHA-256 hash", err.Error())
			return
		}
		resp.PlanValue = types.StringValue(contentSHA256)
	} else if !contentBase64.IsNull() && !contentBase64.IsUnknown() {
		content, err := base64.StdEncoding.DecodeString(contentBase64.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, "Error decoding base64", err.Error())
			return
		}
		contentSHA256, err := calculateStringHash(string(content))
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, "Error computing SHA-256 hash", err.Error())
			return
		}
		resp.PlanValue = types.StringValue(contentSHA256)
	}
}

// bindingTypeHasSensitiveText returns true if the binding type has a sensitive
// "text" field not returned by the API.
func bindingTypeHasSensitiveText(bindingType string) bool {
	return bindingType == "secret_text" || bindingType == "plain_text"
}

func UpdateSecretTextsFromState[T any](
	ctx context.Context,
	refreshed customfield.NestedObjectList[T],
	state customfield.NestedObjectList[T],
) (customfield.NestedObjectList[T], diag.Diagnostics) {
	var diags diag.Diagnostics

	if refreshed.IsNull() {
		return refreshed, diags
	}

	refreshedElems := refreshed.Elements()
	stateElems := state.Elements()

	updatedElems := make([]attr.Value, 0, len(refreshedElems))

	elemType := refreshed.ElementType(ctx)

	objType, ok := elemType.(basetypes.ObjectType)
	if !ok {
		diags.AddError("Invalid element type", "Expected element type to be basetypes.ObjectType.")
		return refreshed, diags
	}

	attrTypes := objType.AttributeTypes()

	for _, val := range refreshedElems {
		refreshedObj, ok := val.(basetypes.ObjectValue)
		if !ok {
			updatedElems = append(updatedElems, val)
			continue
		}

		refreshedAttrs := refreshedObj.Attributes()
		typeAttr := refreshedAttrs["type"]
		nameAttr := refreshedAttrs["name"]

		if typeAttr.IsNull() || nameAttr.IsNull() {
			updatedElems = append(updatedElems, val)
			continue
		}

		bindingType := typeAttr.(types.String).ValueString()
		if !bindingTypeHasSensitiveText(bindingType) {
			updatedElems = append(updatedElems, val)
			continue
		}

		name := nameAttr.(types.String).ValueString()

		var originalText attr.Value
		var foundInState bool
		for _, stateVal := range stateElems {
			stateObj, ok := stateVal.(basetypes.ObjectValue)
			if !ok {
				continue
			}
			stateAttrs := stateObj.Attributes()
			stateBindingType := stateAttrs["type"].(types.String).ValueString()
			if bindingTypeHasSensitiveText(stateBindingType) &&
				stateAttrs["name"].(types.String).ValueString() == name {
				originalText = stateAttrs["text"]
				foundInState = true
				break
			}
		}

		if !foundInState {
			updatedElems = append(updatedElems, val)
			continue
		}

		if originalText != nil && !originalText.IsNull() && !originalText.IsUnknown() {
			refreshedAttrs["text"] = originalText

			newObj, d := basetypes.NewObjectValue(attrTypes, refreshedAttrs)
			diags.Append(d...)
			refreshedObj = newObj
		}

		updatedElems = append(updatedElems, refreshedObj)
	}

	value, d := types.ListValue(refreshed.ElementType(ctx), updatedElems)
	diags.Append(d...)

	return customfield.NestedObjectList[T]{
		ListValue: value,
	}, diags
}

// Sorts the list of refreshed bindings to match the order they appear in state
// (or planned state), with refreshed bindings that don't appear in state
// ordered last.
func SortRefreshedBindingsToMatchPrevious[T any](
	ctx context.Context,
	refreshedBindings customfield.NestedObjectList[T],
	previousBindings customfield.NestedObjectList[T],
) (customfield.NestedObjectList[T], diag.Diagnostics) {
	var diags diag.Diagnostics
	if refreshedBindings.IsNull() {
		return refreshedBindings, diags
	}

	refreshedBindingElements := refreshedBindings.Elements()
	// Mapping of binding name to refreshed binding value.
	refreshedBindingsByName := make(map[string]attr.Value, len(refreshedBindingElements))
	for _, val := range refreshedBindingElements {
		name, ok := bindingName(val, &diags)
		if !ok {
			return refreshedBindings, diags
		}
		refreshedBindingsByName[name.ValueString()] = val
	}

	// Refreshed bindings sorted to match the order they appear in state (or
	// planned state), with refreshed bindings that don't appear in state
	// ordered last.
	sortedBindings := make([]attr.Value, 0, len(refreshedBindingElements))
	for _, val := range previousBindings.Elements() {
		name, ok := bindingName(val, &diags)
		if !ok {
			return refreshedBindings, diags
		}

		// Reorder refreshed bindings that exist in state (or planned state) to
		// match the order they appear in state.
		if refreshedBinding, ok := refreshedBindingsByName[name.ValueString()]; ok {
			sortedBindings = append(sortedBindings, refreshedBinding)
			// Binding names must be unique, the API will never return multiple
			// bindings with the same name.
			delete(refreshedBindingsByName, name.ValueString())
		}
	}

	// Add any refreshed bindings that don't exist in state (or planned state).
	for _, refreshedBinding := range refreshedBindingsByName {
		sortedBindings = append(sortedBindings, refreshedBinding)
	}

	value, d := types.ListValue(refreshedBindings.ElementType(ctx), sortedBindings)
	diags.Append(d...)

	return customfield.NestedObjectList[T]{
		ListValue: value,
	}, diags
}

// Sorts the given list of bindings in ascending order by name for deterministic
// request serialization.
func SortBindingsByName[T any](
	ctx context.Context,
	bindings customfield.NestedObjectList[T],
) (customfield.NestedObjectList[T], diag.Diagnostics) {
	var diags diag.Diagnostics
	if bindings.IsNull() {
		return bindings, diags
	}

	sortedBindings := bindings.Elements()
	sortByName(sortedBindings, func(binding attr.Value) string {
		name, ok := bindingName(binding, &diags)
		if !ok {
			return ""
		}
		return name.ValueString()
	})

	value, d := types.ListValue(bindings.ElementType(ctx), sortedBindings)
	diags.Append(d...)

	return customfield.NestedObjectList[T]{
		ListValue: value,
	}, diags
}

// UnknownOnlyIfModifier only allows a value to be marked as unknown if
// some other attribute is equal to a given value.
//
// This can be useful in cases where a collection type is polymorphic and a
// Computed nested attribute is causing unwanted plan diffs for unaffected element types.
// Essentially, this plan modifier is a workaround for the lack of support for
// discriminated unions in Terraform's resource schemas.
type UnknownOnlyIfModifier struct {
	conditionAttributeName string
	triggerValue           attr.Value
}

func (m UnknownOnlyIfModifier) Description(_ context.Context) string {
	return fmt.Sprintf("Marks attribute as known unless %s equals %s", m.conditionAttributeName, m.triggerValue.String())
}

func (m UnknownOnlyIfModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m UnknownOnlyIfModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	m.planModify(ctx, req.Path, req.ConfigValue, req.Plan, &resp.Diagnostics, func(knownValue attr.Value) {
		resp.PlanValue = knownValue.(types.String)
	})
}

func (m UnknownOnlyIfModifier) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	m.planModify(ctx, req.Path, req.ConfigValue, req.Plan, &resp.Diagnostics, func(knownValue attr.Value) {
		resp.PlanValue = knownValue.(types.Int64)
	})
}

func (m UnknownOnlyIfModifier) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	m.planModify(ctx, req.Path, req.ConfigValue, req.Plan, &resp.Diagnostics, func(knownValue attr.Value) {
		resp.PlanValue = knownValue.(types.Bool)
	})
}

func (m UnknownOnlyIfModifier) planModify(ctx context.Context, attrPath path.Path, configValue attr.Value, plan tfsdk.Plan, diags *diag.Diagnostics, setPlanValue func(attr.Value)) {
	parentPath := attrPath.ParentPath()
	conditionPath := parentPath.AtName(m.conditionAttributeName)

	var planValue attr.Value
	var conditionValue attr.Value

	diags.Append(plan.GetAttribute(ctx, attrPath, &planValue)...)
	diags.Append(plan.GetAttribute(ctx, conditionPath, &conditionValue)...)

	if diags.HasError() {
		return
	}

	if conditionValue.Equal(m.triggerValue) {
		return
	}

	if planValue.IsUnknown() {
		setPlanValue(configValue)
	}
}

// UnknownOnlyIf creates a modifier that keeps an attribute from being marked as unknown unless a sibling attribute has a given value
func UnknownOnlyIf(siblingName string, triggerValue string) planmodifier.String {
	return UnknownOnlyIfModifier{
		conditionAttributeName: siblingName,
		triggerValue:           types.StringValue(triggerValue),
	}
}

func RequiresReplaceIfStateValueExists() planmodifier.String {
	description := "Requires replacement if the state value is not null or unknown."
	return stringplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.StringRequest, res *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			res.RequiresReplace = !req.StateValue.IsNull() && !req.StateValue.IsUnknown()
		},
		description,
		description,
	)
}

// RequiresReplaceIfConfiguredIgnoringSensitiveTextDiff requires replacement when
// configured, but ignores text field diffs where state is null (e.g. after import).
func RequiresReplaceIfConfiguredIgnoringSensitiveTextDiff() planmodifier.List {
	return &bindingsRequiresReplaceModifier{}
}

type bindingsRequiresReplaceModifier struct{}

func (m *bindingsRequiresReplaceModifier) Description(_ context.Context) string {
	return "Plans API-defaulted binding environments and requires replacement if configured, ignoring null-state sensitive text diffs."
}

func (m *bindingsRequiresReplaceModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m *bindingsRequiresReplaceModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}

	planValue, diags := planBindingEnvironments(ctx, req.ConfigValue, req.PlanValue, req.StateValue)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.PlanValue = planValue

	if req.StateValue.IsNull() {
		return
	}

	stateElems := req.StateValue.Elements()
	planElems := planValue.Elements()

	if len(stateElems) != len(planElems) {
		resp.RequiresReplace = true
		return
	}

	stateBindingsByName := make(map[string]basetypes.ObjectValue)
	for _, val := range stateElems {
		obj, ok := val.(basetypes.ObjectValue)
		if !ok {
			continue
		}
		attrs := obj.Attributes()
		if nameAttr, ok := attrs["name"]; ok {
			if nameStr, ok := nameAttr.(types.String); ok && !nameStr.IsNull() {
				stateBindingsByName[nameStr.ValueString()] = obj
			}
		}
	}

	planBindingsByName := make(map[string]basetypes.ObjectValue)
	for _, val := range planElems {
		obj, ok := val.(basetypes.ObjectValue)
		if !ok {
			continue
		}
		attrs := obj.Attributes()
		if nameAttr, ok := attrs["name"]; ok {
			if nameStr, ok := nameAttr.(types.String); ok && !nameStr.IsNull() {
				planBindingsByName[nameStr.ValueString()] = obj
			}
		}
	}

	// Check if binding names match
	if len(stateBindingsByName) != len(planBindingsByName) {
		resp.RequiresReplace = true
		return
	}

	for name, stateBinding := range stateBindingsByName {
		planBinding, exists := planBindingsByName[name]
		if !exists {
			resp.RequiresReplace = true
			return
		}
		if !bindingsEqualIgnoringSensitiveText(stateBinding, planBinding) {
			resp.RequiresReplace = true
			return
		}
	}
	resp.RequiresReplace = false
}

// bindingsEqualIgnoringSensitiveText compares bindings, treating null state text
// as equal to any plan text for sensitive binding types. Keys in ignored are
// not compared.
func bindingsEqualIgnoringSensitiveText(stateBinding, planBinding basetypes.ObjectValue, ignored ...string) bool {
	stateAttrs := stateBinding.Attributes()
	planAttrs := planBinding.Attributes()

	bindingType := ""
	if typeAttr, ok := stateAttrs["type"]; ok {
		if typeStr, ok := typeAttr.(types.String); ok && !typeStr.IsNull() {
			bindingType = typeStr.ValueString()
		}
	}
	hasSensitiveText := bindingTypeHasSensitiveText(bindingType)

	for key, stateVal := range stateAttrs {
		if slices.Contains(ignored, key) {
			continue
		}
		planVal, exists := planAttrs[key]
		if !exists {
			return false
		}
		// Skip text diff if state is null (from import) and binding has sensitive text
		if key == "text" && hasSensitiveText && stateVal.IsNull() && !planVal.IsNull() {
			continue
		}
		if !stateVal.Equal(planVal) {
			return false
		}
	}

	for key := range planAttrs {
		if slices.Contains(ignored, key) {
			continue
		}
		if _, exists := stateAttrs[key]; !exists {
			if key == "text" && hasSensitiveText && !planAttrs[key].IsNull() {
				continue
			}
			return false
		}
	}
	return true
}

// bindingTypeDefaultsEnvironment returns true if the API can fill in
// environment when the binding leaves it unset. Service bindings always get
// the target Worker's environment, and Durable Object bindings to another
// script get that script's environment.
func bindingTypeDefaultsEnvironment(bindingType string) bool {
	return bindingType == "service" || bindingType == "durable_object_namespace"
}

func bindingStringAttr(obj basetypes.ObjectValue, key string) (types.String, bool) {
	value, ok := obj.Attributes()[key].(types.String)
	return value, ok
}

func bindingObjectsByName(elems []attr.Value) map[string]basetypes.ObjectValue {
	byName := make(map[string]basetypes.ObjectValue, len(elems))
	for _, val := range elems {
		obj, ok := val.(basetypes.ObjectValue)
		if !ok || obj.IsNull() || obj.IsUnknown() {
			continue
		}
		if name, ok := bindingStringAttr(obj, "name"); ok && !name.IsNull() && !name.IsUnknown() {
			byName[name.ValueString()] = obj
		}
	}
	return byName
}

// planBindingEnvironments plans environment for each binding that leaves it
// unset. It keeps the value in state when the binding of the same name is
// otherwise unchanged, so the API's default doesn't show as a diff. A new or
// changed binding that the API fills in, such as a service binding with a new
// target, is unknown until apply so the API picks the environment again. Any
// other binding is null.
//
// environment is Computed and Optional, so removing an explicit environment
// from the config keeps the value in state rather than reverting to the API's
// default.
func planBindingEnvironments(ctx context.Context, config, plan, state types.List) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics

	configElems := config.Elements()
	planElems := plan.Elements()
	if len(configElems) != len(planElems) {
		return plan, diags
	}

	stateByName := bindingObjectsByName(state.Elements())

	elems := make([]attr.Value, len(planElems))
	for i, val := range planElems {
		elems[i] = val

		planObj, ok := val.(basetypes.ObjectValue)
		if !ok || planObj.IsNull() || planObj.IsUnknown() {
			continue
		}
		configObj, ok := configElems[i].(basetypes.ObjectValue)
		if !ok || configObj.IsNull() || configObj.IsUnknown() {
			continue
		}
		if configEnv, ok := configObj.Attributes()["environment"]; !ok || !configEnv.IsNull() {
			continue
		}

		bindingType, ok := bindingStringAttr(planObj, "type")
		if !ok {
			continue
		}
		name, _ := bindingStringAttr(planObj, "name")

		environment := types.StringNull()
		if bindingType.IsUnknown() {
			environment = types.StringUnknown()
		} else if stateObj, ok := stateByName[name.ValueString()]; ok && !name.IsUnknown() && bindingsEqualIgnoringSensitiveText(stateObj, planObj, "environment") {
			if stateEnv, ok := bindingStringAttr(stateObj, "environment"); ok {
				environment = stateEnv
			}
		} else if bindingTypeDefaultsEnvironment(bindingType.ValueString()) {
			environment = types.StringUnknown()
		}

		attrs := planObj.Attributes()
		attrs["environment"] = environment
		obj, d := basetypes.NewObjectValue(planObj.AttributeTypes(ctx), attrs)
		diags.Append(d...)
		if d.HasError() {
			return plan, diags
		}
		elems[i] = obj
	}

	value, d := types.ListValue(plan.ElementType(ctx), elems)
	diags.Append(d...)
	if d.HasError() {
		return plan, diags
	}
	return value, diags
}

// RestoreInheritBindings keeps each inherit binding from previous (the plan
// or state) in place of the binding of the same name in refreshed. The API
// resolves an inherit binding when it creates the version and returns the
// inherited binding's own type and fields, which never match the config.
// Unknown values in a restored binding become null.
func RestoreInheritBindings[T any](
	ctx context.Context,
	refreshed customfield.NestedObjectList[T],
	previous customfield.NestedObjectList[T],
) (customfield.NestedObjectList[T], diag.Diagnostics) {
	var diags diag.Diagnostics
	if refreshed.IsNull() || refreshed.IsUnknown() || previous.IsNull() || previous.IsUnknown() {
		return refreshed, diags
	}

	inheritByName := make(map[string]basetypes.ObjectValue)
	for name, obj := range bindingObjectsByName(previous.Elements()) {
		if bindingType, ok := bindingStringAttr(obj, "type"); ok && bindingType.ValueString() == "inherit" {
			inheritByName[name] = obj
		}
	}
	if len(inheritByName) == 0 {
		return refreshed, diags
	}

	refreshedElems := refreshed.Elements()
	elems := make([]attr.Value, len(refreshedElems))
	for i, val := range refreshedElems {
		elems[i] = val

		obj, ok := val.(basetypes.ObjectValue)
		if !ok {
			continue
		}
		name, ok := bindingStringAttr(obj, "name")
		if !ok || name.IsNull() || name.IsUnknown() {
			continue
		}
		inherit, ok := inheritByName[name.ValueString()]
		if !ok {
			continue
		}

		attrTypes := inherit.AttributeTypes(ctx)
		attrs := inherit.Attributes()
		for key, value := range attrs {
			if !value.IsUnknown() {
				continue
			}
			nullValue, err := attrTypes[key].ValueFromTerraform(ctx, tftypes.NewValue(attrTypes[key].TerraformType(ctx), nil))
			if err != nil {
				diags.AddError("Invalid binding attribute", err.Error())
				return refreshed, diags
			}
			attrs[key] = nullValue
		}
		restored, d := basetypes.NewObjectValue(attrTypes, attrs)
		diags.Append(d...)
		if d.HasError() {
			return refreshed, diags
		}
		elems[i] = restored
	}

	value, d := types.ListValue(refreshed.ElementType(ctx), elems)
	diags.Append(d...)
	if d.HasError() {
		return refreshed, diags
	}
	return customfield.NestedObjectList[T]{
		ListValue: value,
	}, diags
}

// RequiresReplaceIfConfiguredIgnoringComputedDiff requires replacement when
// configured, but ignores diffs in computed-only fields (e.g. workers_triggered_by).
func RequiresReplaceIfConfiguredIgnoringComputedDiff(computedFields ...string) planmodifier.Object {
	return &annotationsRequiresReplaceModifier{computedFields: computedFields}
}

type annotationsRequiresReplaceModifier struct {
	computedFields []string
}

func (m *annotationsRequiresReplaceModifier) Description(_ context.Context) string {
	return "Requires replacement if configured, ignoring computed-only field diffs."
}

func (m *annotationsRequiresReplaceModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m *annotationsRequiresReplaceModifier) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.StateValue.IsNull() {
		return
	}

	stateAttrs := req.StateValue.Attributes()
	planAttrs := req.PlanValue.Attributes()

	for key, stateVal := range stateAttrs {
		planVal, exists := planAttrs[key]
		if !exists {
			resp.RequiresReplace = true
			return
		}
		// Skip computed-only fields
		if m.isComputedField(key) {
			continue
		}
		if !stateVal.Equal(planVal) {
			resp.RequiresReplace = true
			return
		}
	}

	for key := range planAttrs {
		if _, exists := stateAttrs[key]; !exists {
			if m.isComputedField(key) {
				continue
			}
			resp.RequiresReplace = true
			return
		}
	}
	resp.RequiresReplace = false
}

func (m *annotationsRequiresReplaceModifier) isComputedField(key string) bool {
	for _, f := range m.computedFields {
		if f == key {
			return true
		}
	}
	return false
}
