package pages_project

import (
	"context"
	"errors"
	"reflect"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// PreserveSecretEnvVars returns the source (plan/state) deployment configs if non-secret
// values match, otherwise merges secret values from source into destination.
// Returns source directly when possible to avoid "inconsistent result" errors.
func PreserveSecretEnvVars(
	ctx context.Context,
	sourceConfigs customfield.NestedObject[PagesProjectDeploymentConfigsModel],
	destConfigs customfield.NestedObject[PagesProjectDeploymentConfigsModel],
) (customfield.NestedObject[PagesProjectDeploymentConfigsModel], diag.Diagnostics) {
	var diags diag.Diagnostics

	if destConfigs.IsNull() {
		return destConfigs, diags
	}

	if sourceConfigs.IsNull() || sourceConfigs.IsUnknown() {
		return destConfigs, diags
	}

	// If non-secret values match, return source directly to preserve object identity.
	match, d := deploymentConfigsMatchIgnoringSecrets(ctx, sourceConfigs, destConfigs)
	diags.Append(d...)
	if diags.HasError() {
		return destConfigs, diags
	}

	if match {
		return resolveUnknownsFrom(ctx, sourceConfigs, destConfigs)
	}

	// Non-secret values differ, merge secrets into dest
	return mergeDeploymentConfigsWithSecrets(ctx, sourceConfigs, destConfigs)
}

// resolveUnknownsFrom returns source with each unknown value replaced by the
// value at the same path in dest. A plan can leave a computed value unknown in
// a part the comparison above skips, such as a service binding's environment,
// and returning it unresolved fails the apply.
func resolveUnknownsFrom(
	ctx context.Context,
	source customfield.NestedObject[PagesProjectDeploymentConfigsModel],
	dest customfield.NestedObject[PagesProjectDeploymentConfigsModel],
) (customfield.NestedObject[PagesProjectDeploymentConfigsModel], diag.Diagnostics) {
	var diags diag.Diagnostics

	sourceValue, err := source.ToTerraformValue(ctx)
	if err != nil {
		diags.AddError("failed to read planned deployment_configs", err.Error())
		return source, diags
	}
	if sourceValue.IsFullyKnown() {
		return source, diags
	}
	destValue, err := dest.ToTerraformValue(ctx)
	if err != nil {
		diags.AddError("failed to read deployment_configs from the API", err.Error())
		return source, diags
	}

	resolved, err := tftypes.Transform(sourceValue, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() {
			return v, nil
		}
		found, _, err := tftypes.WalkAttributePath(destValue, p)
		if err != nil {
			return v, nil
		}
		if dv, ok := found.(tftypes.Value); ok {
			return dv, nil
		}
		return v, nil
	})
	if err != nil {
		diags.AddError("failed to resolve deployment_configs", err.Error())
		return source, diags
	}

	value, err := source.Type(ctx).ValueFromTerraform(ctx, resolved)
	if err != nil {
		diags.AddError("failed to resolve deployment_configs", err.Error())
		return source, diags
	}
	result, ok := value.(customfield.NestedObject[PagesProjectDeploymentConfigsModel])
	if !ok {
		diags.AddError("failed to resolve deployment_configs", "unexpected value type")
		return source, diags
	}
	return result, diags
}

// deploymentConfigsMatchIgnoringSecrets returns true if all non-secret values match.
func deploymentConfigsMatchIgnoringSecrets(
	ctx context.Context,
	source customfield.NestedObject[PagesProjectDeploymentConfigsModel],
	dest customfield.NestedObject[PagesProjectDeploymentConfigsModel],
) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	sourceValue, d := source.Value(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return false, diags
	}

	destValue, d := dest.Value(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return false, diags
	}

	// Compare Preview configs
	if !previewConfigsMatchIgnoringSecrets(ctx, sourceValue.Preview, destValue.Preview) {
		return false, diags
	}

	// Compare Production configs
	if !productionConfigsMatchIgnoringSecrets(ctx, sourceValue.Production, destValue.Production) {
		return false, diags
	}

	return true, diags
}

// previewConfigsMatchIgnoringSecrets compares preview configs, ignoring secret values.
func previewConfigsMatchIgnoringSecrets(
	ctx context.Context,
	source customfield.NestedObject[PagesProjectDeploymentConfigsPreviewModel],
	dest customfield.NestedObject[PagesProjectDeploymentConfigsPreviewModel],
) bool {
	// Both null or both unknown means they match
	if source.IsNull() && dest.IsNull() {
		return true
	}
	if source.IsUnknown() && dest.IsUnknown() {
		return true
	}
	// One null/unknown and other isn't means they don't match
	if source.IsNull() || source.IsUnknown() || dest.IsNull() || dest.IsUnknown() {
		return false
	}

	sourceValue, d := source.Value(ctx)
	if d.HasError() {
		return false
	}
	destValue, d := dest.Value(ctx)
	if d.HasError() {
		return false
	}

	// Compare non-secret fields
	if !sourceValue.AlwaysUseLatestCompatibilityDate.Equal(destValue.AlwaysUseLatestCompatibilityDate) {
		return false
	}
	if !sourceValue.BuildImageMajorVersion.Equal(destValue.BuildImageMajorVersion) {
		return false
	}
	if !sourceValue.CompatibilityDate.Equal(destValue.CompatibilityDate) {
		return false
	}
	if !sourceValue.FailOpen.Equal(destValue.FailOpen) {
		return false
	}
	if !sourceValue.UsageModel.Equal(destValue.UsageModel) {
		return false
	}
	if !sourceValue.WranglerConfigHash.Equal(destValue.WranglerConfigHash) {
		return false
	}

	// Compare compatibility flags
	if !compatibilityFlagsEqual(sourceValue.CompatibilityFlags, destValue.CompatibilityFlags) {
		return false
	}

	// Compare env vars (ignoring secret values)
	if !envVarsMatchIgnoringSecrets(sourceValue.EnvVars, destValue.EnvVars) {
		return false
	}

	if !bindingMapsEqual(sourceValue, destValue) {
		return false
	}

	return true
}

// productionConfigsMatchIgnoringSecrets compares production configs, ignoring secret values.
func productionConfigsMatchIgnoringSecrets(
	ctx context.Context,
	source customfield.NestedObject[PagesProjectDeploymentConfigsProductionModel],
	dest customfield.NestedObject[PagesProjectDeploymentConfigsProductionModel],
) bool {
	// Both null or both unknown means they match
	if source.IsNull() && dest.IsNull() {
		return true
	}
	if source.IsUnknown() && dest.IsUnknown() {
		return true
	}
	// One null/unknown and other isn't means they don't match
	if source.IsNull() || source.IsUnknown() || dest.IsNull() || dest.IsUnknown() {
		return false
	}

	sourceValue, d := source.Value(ctx)
	if d.HasError() {
		return false
	}
	destValue, d := dest.Value(ctx)
	if d.HasError() {
		return false
	}

	// Compare non-secret fields
	if !sourceValue.AlwaysUseLatestCompatibilityDate.Equal(destValue.AlwaysUseLatestCompatibilityDate) {
		return false
	}
	if !sourceValue.BuildImageMajorVersion.Equal(destValue.BuildImageMajorVersion) {
		return false
	}
	if !sourceValue.CompatibilityDate.Equal(destValue.CompatibilityDate) {
		return false
	}
	if !sourceValue.FailOpen.Equal(destValue.FailOpen) {
		return false
	}
	if !sourceValue.UsageModel.Equal(destValue.UsageModel) {
		return false
	}
	if !sourceValue.WranglerConfigHash.Equal(destValue.WranglerConfigHash) {
		return false
	}

	// Compare compatibility flags
	if !compatibilityFlagsEqual(sourceValue.CompatibilityFlags, destValue.CompatibilityFlags) {
		return false
	}

	// Compare env vars (ignoring secret values)
	if !envVarsMatchIgnoringSecretsProduction(sourceValue.EnvVars, destValue.EnvVars) {
		return false
	}

	if !bindingMapsEqual(sourceValue, destValue) {
		return false
	}

	return true
}

// compatibilityFlagsEqual compares compatibility flag slices.
func compatibilityFlagsEqual(source, dest *[]types.String) bool {
	if source == nil && dest == nil {
		return true
	}
	if source == nil || dest == nil {
		// One nil, one not - check if the non-nil one is empty
		if source == nil {
			return len(*dest) == 0
		}
		return len(*source) == 0
	}
	if len(*source) != len(*dest) {
		return false
	}
	for i := range *source {
		if !(*source)[i].Equal((*dest)[i]) {
			return false
		}
	}
	return true
}

// envVarsMatchIgnoringSecrets compares env vars, ignoring secret_text values.
func envVarsMatchIgnoringSecrets(
	source *map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel,
	dest *map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel,
) bool {
	if source == nil && dest == nil {
		return true
	}
	if source == nil || dest == nil {
		// One nil, one not - check if the non-nil one is empty
		if source == nil {
			return len(*dest) == 0
		}
		return len(*source) == 0
	}
	if len(*source) != len(*dest) {
		return false
	}
	for name, sourceVar := range *source {
		destVar, exists := (*dest)[name]
		if !exists {
			return false
		}
		// Compare type
		if !sourceVar.Type.Equal(destVar.Type) {
			return false
		}
		// Only compare values for plain_text
		if sourceVar.Type.ValueString() == "plain_text" {
			if !sourceVar.Value.Equal(destVar.Value) {
				return false
			}
		}
	}
	return true
}

// envVarsMatchIgnoringSecretsProduction compares production env vars, ignoring secret_text values.
func envVarsMatchIgnoringSecretsProduction(
	source *map[string]PagesProjectDeploymentConfigsProductionEnvVarsModel,
	dest *map[string]PagesProjectDeploymentConfigsProductionEnvVarsModel,
) bool {
	if source == nil && dest == nil {
		return true
	}
	if source == nil || dest == nil {
		// One nil, one not - check if the non-nil one is empty
		if source == nil {
			return len(*dest) == 0
		}
		return len(*source) == 0
	}
	if len(*source) != len(*dest) {
		return false
	}
	for name, sourceVar := range *source {
		destVar, exists := (*dest)[name]
		if !exists {
			return false
		}
		// Compare type
		if !sourceVar.Type.Equal(destVar.Type) {
			return false
		}
		// Only compare values for plain_text
		if sourceVar.Type.ValueString() == "plain_text" {
			if !sourceVar.Value.Equal(destVar.Value) {
				return false
			}
		}
	}
	return true
}

// mergeDeploymentConfigsWithSecrets merges secret env var values from source into dest.
func mergeDeploymentConfigsWithSecrets(
	ctx context.Context,
	sourceConfigs customfield.NestedObject[PagesProjectDeploymentConfigsModel],
	destConfigs customfield.NestedObject[PagesProjectDeploymentConfigsModel],
) (customfield.NestedObject[PagesProjectDeploymentConfigsModel], diag.Diagnostics) {
	var diags diag.Diagnostics

	destConfigsValue, d := destConfigs.Value(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return destConfigs, diags
	}

	sourceConfigsValue, d := sourceConfigs.Value(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return destConfigs, diags
	}

	// Process Preview environment
	if !destConfigsValue.Preview.IsNull() && !sourceConfigsValue.Preview.IsNull() {
		destPreview, d := destConfigsValue.Preview.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return destConfigs, diags
		}

		sourcePreview, d := sourceConfigsValue.Preview.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return destConfigs, diags
		}

		if destPreview.EnvVars != nil && sourcePreview.EnvVars != nil {
			destPreview.EnvVars = preserveSecretEnvVarsInMap(
				*sourcePreview.EnvVars,
				*destPreview.EnvVars,
			)
		}
		preserveMatchingBindings(sourcePreview, destPreview)

		destConfigsValue.Preview, d = customfield.NewObject(ctx, destPreview)
		diags.Append(d...)
		if diags.HasError() {
			return destConfigs, diags
		}
	}

	// Process Production environment
	if !destConfigsValue.Production.IsNull() && !sourceConfigsValue.Production.IsNull() {
		destProduction, d := destConfigsValue.Production.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return destConfigs, diags
		}

		sourceProduction, d := sourceConfigsValue.Production.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return destConfigs, diags
		}

		if destProduction.EnvVars != nil && sourceProduction.EnvVars != nil {
			destProduction.EnvVars = preserveSecretEnvVarsInMap(
				*sourceProduction.EnvVars,
				*destProduction.EnvVars,
			)
		}
		preserveMatchingBindings(sourceProduction, destProduction)

		destConfigsValue.Production, d = customfield.NewObject(ctx, destProduction)
		diags.Append(d...)
		if diags.HasError() {
			return destConfigs, diags
		}
	}

	result, d := customfield.NewObject(ctx, destConfigsValue)
	diags.Append(d...)
	return result, diags
}

type EnvVarModel interface {
	PagesProjectDeploymentConfigsPreviewEnvVarsModel | PagesProjectDeploymentConfigsProductionEnvVarsModel
}

func preserveSecretEnvVarsInMap[T EnvVarModel](
	sourceEnvVars map[string]T,
	destEnvVars map[string]T,
) *map[string]T {
	updatedEnvVars := make(map[string]T)

	for name, destVar := range destEnvVars {
		var varType, varValue, sourceValue string

		switch v := any(destVar).(type) {
		case PagesProjectDeploymentConfigsPreviewEnvVarsModel:
			varType = v.Type.ValueString()
			varValue = v.Value.ValueString()
			if sourceVar, exists := sourceEnvVars[name]; exists {
				sourceValue = any(sourceVar).(PagesProjectDeploymentConfigsPreviewEnvVarsModel).Value.ValueString()
				if varType == "secret_text" && varValue == "" && sourceValue != "" {
					if sv := any(sourceVar).(PagesProjectDeploymentConfigsPreviewEnvVarsModel).Value; !sv.IsNull() && !sv.IsUnknown() {
						v.Value = sv
						destVar = any(v).(T)
					}
				}
			}
		case PagesProjectDeploymentConfigsProductionEnvVarsModel:
			varType = v.Type.ValueString()
			varValue = v.Value.ValueString()
			if sourceVar, exists := sourceEnvVars[name]; exists {
				sourceValue = any(sourceVar).(PagesProjectDeploymentConfigsProductionEnvVarsModel).Value.ValueString()
				if varType == "secret_text" && varValue == "" && sourceValue != "" {
					if sv := any(sourceVar).(PagesProjectDeploymentConfigsProductionEnvVarsModel).Value; !sv.IsNull() && !sv.IsUnknown() {
						v.Value = sv
						destVar = any(v).(T)
					}
				}
			}
		}

		updatedEnvVars[name] = destVar
	}

	return &updatedEnvVars
}

// PrepareForUpdate converts nil binding maps to empty maps so the API deletes them.
func PrepareForUpdate(ctx context.Context, plan *PagesProjectModel, state *PagesProjectModel) (*PagesProjectModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	if plan == nil || state == nil {
		return plan, diags
	}

	// Only process if both plan and state have deployment configs
	if plan.DeploymentConfigs.IsNull() || plan.DeploymentConfigs.IsUnknown() ||
		state.DeploymentConfigs.IsNull() || state.DeploymentConfigs.IsUnknown() {
		return plan, diags
	}

	planConfigs, d := plan.DeploymentConfigs.Value(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return plan, diags
	}

	stateConfigs, d := state.DeploymentConfigs.Value(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return plan, diags
	}

	modified := false

	// Process Preview config
	if !planConfigs.Preview.IsNull() && !planConfigs.Preview.IsUnknown() &&
		!stateConfigs.Preview.IsNull() && !stateConfigs.Preview.IsUnknown() {
		planPreview, d := planConfigs.Preview.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return plan, diags
		}

		statePreview, d := stateConfigs.Preview.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return plan, diags
		}

		previewModified := false
		planPreview, previewModified = convertNilToEmptyMapsPreview(planPreview, statePreview)
		if previewModified {
			planConfigs.Preview, d = customfield.NewObject(ctx, planPreview)
			diags.Append(d...)
			if diags.HasError() {
				return plan, diags
			}
			modified = true
		}
	}

	// Process Production config
	if !planConfigs.Production.IsNull() && !planConfigs.Production.IsUnknown() &&
		!stateConfigs.Production.IsNull() && !stateConfigs.Production.IsUnknown() {
		planProduction, d := planConfigs.Production.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return plan, diags
		}

		stateProduction, d := stateConfigs.Production.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return plan, diags
		}

		productionModified := false
		planProduction, productionModified = convertNilToEmptyMapsProduction(planProduction, stateProduction)
		if productionModified {
			planConfigs.Production, d = customfield.NewObject(ctx, planProduction)
			diags.Append(d...)
			if diags.HasError() {
				return plan, diags
			}
			modified = true
		}
	}

	if modified {
		plan.DeploymentConfigs, d = customfield.NewObject(ctx, planConfigs)
		diags.Append(d...)
	}

	return plan, diags
}

// PlanStateWhenUnchanged plans the prior state when the plan differs from it
// only in unknown values the configuration leaves unset. The framework marks
// every unset computed value unknown as soon as it sees any change, including
// one a plan modifier later reverts, such as nested defaults applied to a
// deployment_configs the configuration omits. Without this, those unknowns
// alone plan an update that never converges.
func PlanStateWhenUnchanged(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() {
		return
	}

	candidate, err := tftypes.Transform(resp.Plan.Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() || len(p.Steps()) == 0 {
			return v, nil
		}
		configValue, _, err := tftypes.WalkAttributePath(req.Config.Raw, p)
		if err != nil && !errors.Is(err, tftypes.ErrInvalidStep) {
			return v, nil
		}
		if cv, ok := configValue.(tftypes.Value); !ok || !cv.IsNull() {
			return v, nil
		}
		stateValue, _, err := tftypes.WalkAttributePath(req.State.Raw, p)
		if err != nil {
			return v, nil
		}
		if sv, ok := stateValue.(tftypes.Value); ok {
			return sv, nil
		}
		return v, nil
	})
	if err != nil {
		resp.Diagnostics.AddError("failed to compare plan with state", err.Error())
		return
	}

	if candidate.Equal(req.State.Raw) {
		resp.Plan.Raw = req.State.Raw
	}
}

// PlanServiceEnvironmentsFromState plans a service binding's environment from
// state when the configuration leaves it unset. The attribute is computed with
// no plan modifier, so any other change planned it unknown, and the update
// resent the unchanged binding.
func PlanServiceEnvironmentsFromState(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() {
		return
	}

	planned, err := tftypes.Transform(resp.Plan.Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() || !isServiceEnvironmentPath(p) {
			return v, nil
		}
		configValue, _, err := tftypes.WalkAttributePath(req.Config.Raw, p)
		if err != nil && !errors.Is(err, tftypes.ErrInvalidStep) {
			return v, nil
		}
		if cv, ok := configValue.(tftypes.Value); err == nil && (!ok || !cv.IsNull()) {
			return v, nil
		}
		stateValue, _, err := tftypes.WalkAttributePath(req.State.Raw, p)
		if err != nil {
			return v, nil
		}
		if sv, ok := stateValue.(tftypes.Value); ok && sv.IsKnown() && !sv.IsNull() {
			return sv, nil
		}
		return v, nil
	})
	if err != nil {
		resp.Diagnostics.AddError("failed to plan service binding environments", err.Error())
		return
	}
	resp.Plan.Raw = planned
}

// isServiceEnvironmentPath reports whether p is
// deployment_configs.<preview|production>.services[<name>].environment.
func isServiceEnvironmentPath(p *tftypes.AttributePath) bool {
	steps := p.Steps()
	if len(steps) != 5 {
		return false
	}
	env, _ := steps[1].(tftypes.AttributeName)
	_, keyed := steps[3].(tftypes.ElementKeyString)
	return steps[0] == tftypes.AttributeName("deployment_configs") &&
		(env == "preview" || env == "production") &&
		steps[2] == tftypes.AttributeName("services") &&
		keyed &&
		steps[4] == tftypes.AttributeName("environment")
}

// StateForPatch returns a copy of state to diff the plan against in
// MarshalJSONForUpdate. The Pages API stores each binding a request sends as
// given, so a binding patched down to its changed fields loses the rest: a new
// secret value sent without its type is stored as plain_text, and a type sent
// without its value stores an empty secret. Leaving every changed binding out
// of the copy makes the encoder send the plan's whole binding.
func StateForPatch(ctx context.Context, plan *PagesProjectModel, state *PagesProjectModel) (PagesProjectModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	if plan == nil || state == nil {
		return PagesProjectModel{}, diags
	}
	result := *state

	if plan.DeploymentConfigs.IsNull() || plan.DeploymentConfigs.IsUnknown() ||
		state.DeploymentConfigs.IsNull() || state.DeploymentConfigs.IsUnknown() {
		return result, diags
	}

	planConfigs, d := plan.DeploymentConfigs.Value(ctx)
	diags.Append(d...)
	stateConfigs, d := state.DeploymentConfigs.Value(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return result, diags
	}

	modified := false

	if !planConfigs.Preview.IsNull() && !planConfigs.Preview.IsUnknown() &&
		!stateConfigs.Preview.IsNull() && !stateConfigs.Preview.IsUnknown() {
		planPreview, d := planConfigs.Preview.Value(ctx)
		diags.Append(d...)
		statePreview, d := stateConfigs.Preview.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return result, diags
		}
		if dropChangedBindings(planPreview, statePreview) {
			stateConfigs.Preview, d = customfield.NewObject(ctx, statePreview)
			diags.Append(d...)
			modified = true
		}
	}

	if !planConfigs.Production.IsNull() && !planConfigs.Production.IsUnknown() &&
		!stateConfigs.Production.IsNull() && !stateConfigs.Production.IsUnknown() {
		planProduction, d := planConfigs.Production.Value(ctx)
		diags.Append(d...)
		stateProduction, d := stateConfigs.Production.Value(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return result, diags
		}
		if dropChangedBindings(planProduction, stateProduction) {
			stateConfigs.Production, d = customfield.NewObject(ctx, stateProduction)
			diags.Append(d...)
			modified = true
		}
	}

	if modified && !diags.HasError() {
		result.DeploymentConfigs, d = customfield.NewObject(ctx, stateConfigs)
		diags.Append(d...)
	}

	return result, diags
}

// dropChangedBindings removes from state's binding maps every key whose plan
// value differs, replacing the maps rather than editing them.
func dropChangedBindings(plan, state any) bool {
	planVal := reflect.Indirect(reflect.ValueOf(plan))
	stateVal := reflect.Indirect(reflect.ValueOf(state))
	if planVal.Kind() != reflect.Struct || stateVal.Kind() != reflect.Struct || !stateVal.CanSet() {
		return false
	}
	modified := false
	for _, name := range bindingFields {
		planField := planVal.FieldByName(name)
		stateField := stateVal.FieldByName(name)
		if !planField.IsValid() || !stateField.IsValid() || planField.IsNil() || stateField.IsNil() {
			continue
		}
		planMap := planField.Elem()
		stateMap := stateField.Elem()
		kept := reflect.MakeMapWithSize(stateMap.Type(), stateMap.Len())
		changed := false
		iter := stateMap.MapRange()
		for iter.Next() {
			planBinding := planMap.MapIndex(iter.Key())
			if planBinding.IsValid() && !reflect.DeepEqual(planBinding.Interface(), iter.Value().Interface()) {
				changed = true
				continue
			}
			kept.SetMapIndex(iter.Key(), iter.Value())
		}
		if changed {
			keptPtr := reflect.New(kept.Type())
			keptPtr.Elem().Set(kept)
			stateField.Set(keptPtr)
			modified = true
		}
	}
	return modified
}

// bindingFields lists the struct field names that contain binding maps.
var bindingFields = []string{
	"EnvVars", "KVNamespaces", "D1Databases", "R2Buckets", "DurableObjectNamespaces",
	"AIBindings", "AnalyticsEngineDatasets", "Browsers", "HyperdriveBindings",
	"MTLSCertificates", "QueueProducers", "Services", "VectorizeBindings",
}

// bindingMapsEqual reports whether every binding map except env_vars matches.
// Env vars are compared separately because the API blanks secret values.
// A nil map and an empty map are equal, and bindings match as in bindingValuesEqual.
func bindingMapsEqual(source, dest any) bool {
	sourceVal := reflect.Indirect(reflect.ValueOf(source))
	destVal := reflect.Indirect(reflect.ValueOf(dest))
	if sourceVal.Kind() != reflect.Struct || destVal.Kind() != reflect.Struct {
		return false
	}
	for _, name := range bindingFields {
		if name == "EnvVars" {
			continue
		}
		sourceField := sourceVal.FieldByName(name)
		destField := destVal.FieldByName(name)
		if !sourceField.IsValid() || !destField.IsValid() {
			continue
		}
		sourceEmpty := sourceField.IsNil() || sourceField.Elem().Len() == 0
		destEmpty := destField.IsNil() || destField.Elem().Len() == 0
		if sourceEmpty && destEmpty {
			continue
		}
		if sourceEmpty != destEmpty {
			return false
		}
		sourceMap := sourceField.Elem()
		destMap := destField.Elem()
		if sourceMap.Len() != destMap.Len() {
			return false
		}
		iter := sourceMap.MapRange()
		for iter.Next() {
			destBinding := destMap.MapIndex(iter.Key())
			if !destBinding.IsValid() || !bindingValuesEqual(iter.Value(), destBinding) {
				return false
			}
		}
	}
	return true
}

// bindingValuesEqual compares two binding structs field by field. A null string
// and "" are equal, since the API may return "" for an optional field left unset.
func bindingValuesEqual(source, dest reflect.Value) bool {
	if source.Type() != dest.Type() || source.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < source.NumField(); i++ {
		sourceField := source.Field(i).Interface()
		destField := dest.Field(i).Interface()
		sourceString, sourceIsString := sourceField.(types.String)
		destString, destIsString := destField.(types.String)
		if sourceIsString && destIsString && !sourceString.IsUnknown() && !destString.IsUnknown() {
			if sourceString.ValueString() != destString.ValueString() {
				return false
			}
			continue
		}
		if !reflect.DeepEqual(sourceField, destField) {
			return false
		}
	}
	return true
}

// preserveMatchingBindings keeps the source's form of every binding that
// bindingValuesEqual says matches the API's, and of empty binding maps, so a
// merge doesn't turn a null into "" or an empty map into null.
func preserveMatchingBindings(source, dest any) {
	sourceVal := reflect.Indirect(reflect.ValueOf(source))
	destVal := reflect.Indirect(reflect.ValueOf(dest))
	if sourceVal.Kind() != reflect.Struct || destVal.Kind() != reflect.Struct || !destVal.CanSet() {
		return
	}
	for _, name := range bindingFields {
		if name == "EnvVars" {
			continue
		}
		sourceField := sourceVal.FieldByName(name)
		destField := destVal.FieldByName(name)
		if !sourceField.IsValid() || !destField.IsValid() {
			continue
		}
		sourceEmpty := sourceField.IsNil() || sourceField.Elem().Len() == 0
		destEmpty := destField.IsNil() || destField.Elem().Len() == 0
		if sourceEmpty && destEmpty {
			destField.Set(sourceField)
			continue
		}
		if sourceEmpty || destEmpty {
			continue
		}
		sourceMap := sourceField.Elem()
		destMap := destField.Elem()
		merged := reflect.MakeMapWithSize(destMap.Type(), destMap.Len())
		iter := destMap.MapRange()
		for iter.Next() {
			binding := iter.Value()
			if sourceBinding := sourceMap.MapIndex(iter.Key()); sourceBinding.IsValid() && bindingValuesEqual(sourceBinding, binding) {
				binding = sourceBinding
			}
			merged.SetMapIndex(iter.Key(), binding)
		}
		mergedPtr := reflect.New(merged.Type())
		mergedPtr.Elem().Set(merged)
		destField.Set(mergedPtr)
	}
}

// normalizeEmptyMaps sets empty binding map pointers to nil using reflection.
func normalizeEmptyMaps(v any) bool {
	if v == nil {
		return false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return false
	}
	modified := false
	for _, name := range bindingFields {
		field := rv.FieldByName(name)
		if !field.IsValid() || field.Kind() != reflect.Ptr || field.IsNil() {
			continue
		}
		mapVal := field.Elem()
		if mapVal.Kind() == reflect.Map && mapVal.Len() == 0 {
			field.Set(reflect.Zero(field.Type()))
			modified = true
		}
	}
	return modified
}

// convertNilToEmptyMaps sets nil binding maps to empty maps when state has values.
func convertNilToEmptyMaps(plan, state any) bool {
	if plan == nil || state == nil {
		return false
	}
	planVal := reflect.ValueOf(plan)
	stateVal := reflect.ValueOf(state)
	if planVal.Kind() == reflect.Ptr {
		planVal = planVal.Elem()
	}
	if stateVal.Kind() == reflect.Ptr {
		stateVal = stateVal.Elem()
	}
	if planVal.Kind() != reflect.Struct || stateVal.Kind() != reflect.Struct {
		return false
	}
	modified := false
	for _, name := range bindingFields {
		planField := planVal.FieldByName(name)
		stateField := stateVal.FieldByName(name)
		if !planField.IsValid() || !stateField.IsValid() {
			continue
		}
		if planField.Kind() != reflect.Ptr || stateField.Kind() != reflect.Ptr {
			continue
		}
		if planField.IsNil() && !stateField.IsNil() {
			stateMap := stateField.Elem()
			if stateMap.Kind() == reflect.Map && stateMap.Len() > 0 {
				// Create empty map of the same type
				emptyMap := reflect.MakeMap(stateMap.Type())
				newPtr := reflect.New(stateMap.Type())
				newPtr.Elem().Set(emptyMap)
				planField.Set(newPtr)
				modified = true
			}
		}
	}
	return modified
}

// Typed wrappers for the reflection-based helpers.
func normalizeEmptyMapsPreview(v *PagesProjectDeploymentConfigsPreviewModel) bool {
	return normalizeEmptyMaps(v)
}

func normalizeEmptyMapsProduction(v *PagesProjectDeploymentConfigsProductionModel) bool {
	return normalizeEmptyMaps(v)
}

func convertNilToEmptyMapsPreview(plan, state *PagesProjectDeploymentConfigsPreviewModel) (*PagesProjectDeploymentConfigsPreviewModel, bool) {
	return plan, convertNilToEmptyMaps(plan, state)
}

func convertNilToEmptyMapsProduction(plan, state *PagesProjectDeploymentConfigsProductionModel) (*PagesProjectDeploymentConfigsProductionModel, bool) {
	return plan, convertNilToEmptyMaps(plan, state)
}
