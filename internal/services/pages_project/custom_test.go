package pages_project

import (
	"context"
	"reflect"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestPreserveSecretEnvVars_ReturnsSourceWhenNonSecretValuesMatch tests the fix for #6526.
func TestPreserveSecretEnvVars_ReturnsSourceWhenNonSecretValuesMatch(t *testing.T) {
	ctx := context.Background()

	// Create source (plan) with secret env var value
	sourcePreview := &PagesProjectDeploymentConfigsPreviewModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		FailOpen:          types.BoolValue(true),
		EnvVars: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
			"HUGO_VERSION": {
				Type:  types.StringValue("plain_text"),
				Value: types.StringValue("0.145.0"),
			},
			"SECRET_KEY": {
				Type:  types.StringValue("secret_text"),
				Value: types.StringValue("my-secret-value"),
			},
		},
	}
	sourceProduction := &PagesProjectDeploymentConfigsProductionModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		FailOpen:          types.BoolValue(true),
		EnvVars: &map[string]PagesProjectDeploymentConfigsProductionEnvVarsModel{
			"HUGO_VERSION": {
				Type:  types.StringValue("plain_text"),
				Value: types.StringValue("0.145.0"),
			},
			"SECRET_KEY": {
				Type:  types.StringValue("secret_text"),
				Value: types.StringValue("my-secret-value"),
			},
		},
	}

	sourcePreviewObj, _ := customfield.NewObject(ctx, sourcePreview)
	sourceProductionObj, _ := customfield.NewObject(ctx, sourceProduction)
	sourceConfigs := &PagesProjectDeploymentConfigsModel{
		Preview:    sourcePreviewObj,
		Production: sourceProductionObj,
	}
	source, _ := customfield.NewObject(ctx, sourceConfigs)

	// Create destination (API response) with empty secret value (as API returns)
	destPreview := &PagesProjectDeploymentConfigsPreviewModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		FailOpen:          types.BoolValue(true),
		EnvVars: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
			"HUGO_VERSION": {
				Type:  types.StringValue("plain_text"),
				Value: types.StringValue("0.145.0"),
			},
			"SECRET_KEY": {
				Type:  types.StringValue("secret_text"),
				Value: types.StringValue(""),
			},
		},
	}
	destProduction := &PagesProjectDeploymentConfigsProductionModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		FailOpen:          types.BoolValue(true),
		EnvVars: &map[string]PagesProjectDeploymentConfigsProductionEnvVarsModel{
			"HUGO_VERSION": {
				Type:  types.StringValue("plain_text"),
				Value: types.StringValue("0.145.0"),
			},
			"SECRET_KEY": {
				Type:  types.StringValue("secret_text"),
				Value: types.StringValue(""),
			},
		},
	}

	destPreviewObj, _ := customfield.NewObject(ctx, destPreview)
	destProductionObj, _ := customfield.NewObject(ctx, destProduction)
	destConfigs := &PagesProjectDeploymentConfigsModel{
		Preview:    destPreviewObj,
		Production: destProductionObj,
	}
	dest, _ := customfield.NewObject(ctx, destConfigs)

	// Call PreserveSecretEnvVars
	result, diags := PreserveSecretEnvVars(ctx, source, dest)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	// Verify values are equal - fix returns source directly when non-secret values match
	if !result.Equal(source) {
		t.Errorf("expected result to equal source")
	}

	// Verify the secret value is preserved
	resultValue, _ := result.Value(ctx)
	resultPreview, _ := resultValue.Preview.Value(ctx)
	if resultPreview.EnvVars == nil {
		t.Fatal("expected env_vars to be present")
	}
	secretVar, exists := (*resultPreview.EnvVars)["SECRET_KEY"]
	if !exists {
		t.Fatal("expected SECRET_KEY to exist")
	}
	if secretVar.Value.ValueString() != "my-secret-value" {
		t.Errorf("expected secret value to be preserved, got %q", secretVar.Value.ValueString())
	}
}

// TestPreserveSecretEnvVars_MergesWhenNonSecretValuesDiffer tests merging when values differ.
func TestPreserveSecretEnvVars_MergesWhenNonSecretValuesDiffer(t *testing.T) {
	ctx := context.Background()

	// Create source (plan) with certain values
	sourcePreview := &PagesProjectDeploymentConfigsPreviewModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		FailOpen:          types.BoolValue(true),
		EnvVars: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
			"SECRET_KEY": {
				Type:  types.StringValue("secret_text"),
				Value: types.StringValue("my-secret-value"),
			},
		},
	}
	sourceProduction := &PagesProjectDeploymentConfigsProductionModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		FailOpen:          types.BoolValue(true),
	}

	sourcePreviewObj, _ := customfield.NewObject(ctx, sourcePreview)
	sourceProductionObj, _ := customfield.NewObject(ctx, sourceProduction)
	sourceConfigs := &PagesProjectDeploymentConfigsModel{
		Preview:    sourcePreviewObj,
		Production: sourceProductionObj,
	}
	source, _ := customfield.NewObject(ctx, sourceConfigs)

	// Create destination (API response) with DIFFERENT non-secret values
	destPreview := &PagesProjectDeploymentConfigsPreviewModel{
		CompatibilityDate: types.StringValue("2024-01-18"), // Different date!
		FailOpen:          types.BoolValue(true),
		EnvVars: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
			"SECRET_KEY": {
				Type:  types.StringValue("secret_text"),
				Value: types.StringValue(""),
			},
		},
	}
	destProduction := &PagesProjectDeploymentConfigsProductionModel{
		CompatibilityDate: types.StringValue("2024-01-18"), // Different date!
		FailOpen:          types.BoolValue(true),
	}

	destPreviewObj, _ := customfield.NewObject(ctx, destPreview)
	destProductionObj, _ := customfield.NewObject(ctx, destProduction)
	destConfigs := &PagesProjectDeploymentConfigsModel{
		Preview:    destPreviewObj,
		Production: destProductionObj,
	}
	dest, _ := customfield.NewObject(ctx, destConfigs)

	// Call PreserveSecretEnvVars
	result, diags := PreserveSecretEnvVars(ctx, source, dest)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	// Result should NOT equal source since non-secret values differ
	if result.Equal(source) {
		t.Errorf("expected result to differ from source when non-secret values differ")
	}

	// But secret values should still be preserved
	resultValue, _ := result.Value(ctx)
	resultPreview, _ := resultValue.Preview.Value(ctx)
	if resultPreview.EnvVars == nil {
		t.Fatal("expected env_vars to be present")
	}
	secretVar, exists := (*resultPreview.EnvVars)["SECRET_KEY"]
	if !exists {
		t.Fatal("expected SECRET_KEY to exist")
	}
	if secretVar.Value.ValueString() != "my-secret-value" {
		t.Errorf("expected secret value to be preserved, got %q", secretVar.Value.ValueString())
	}

	// And non-secret values should come from destination
	if resultPreview.CompatibilityDate.ValueString() != "2024-01-18" {
		t.Errorf("expected compatibility_date from dest, got %q", resultPreview.CompatibilityDate.ValueString())
	}
}

// TestPreserveSecretEnvVars_HandlesNullSource tests null source handling.
func TestPreserveSecretEnvVars_HandlesNullSource(t *testing.T) {
	ctx := context.Background()

	source := customfield.NullObject[PagesProjectDeploymentConfigsModel](ctx)

	destPreview := &PagesProjectDeploymentConfigsPreviewModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
	}
	destPreviewObj, _ := customfield.NewObject(ctx, destPreview)
	destConfigs := &PagesProjectDeploymentConfigsModel{
		Preview: destPreviewObj,
	}
	dest, _ := customfield.NewObject(ctx, destConfigs)

	result, diags := PreserveSecretEnvVars(ctx, source, dest)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if !result.Equal(dest) {
		t.Error("expected result to equal dest when source is null")
	}
}

// TestPreserveSecretEnvVars_HandlesNullDest tests null destination handling.
func TestPreserveSecretEnvVars_HandlesNullDest(t *testing.T) {
	ctx := context.Background()

	sourcePreview := &PagesProjectDeploymentConfigsPreviewModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
	}
	sourcePreviewObj, _ := customfield.NewObject(ctx, sourcePreview)
	sourceConfigs := &PagesProjectDeploymentConfigsModel{
		Preview: sourcePreviewObj,
	}
	source, _ := customfield.NewObject(ctx, sourceConfigs)

	dest := customfield.NullObject[PagesProjectDeploymentConfigsModel](ctx)

	result, diags := PreserveSecretEnvVars(ctx, source, dest)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if !result.IsNull() {
		t.Error("expected result to be null when dest is null")
	}
}

// TestEnvVarsMatchIgnoringSecrets tests env var comparison.
func TestEnvVarsMatchIgnoringSecrets(t *testing.T) {
	tests := []struct {
		name     string
		source   *map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel
		dest     *map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel
		expected bool
	}{
		{
			name:     "both nil",
			source:   nil,
			dest:     nil,
			expected: true,
		},
		{
			name:     "source nil, dest empty",
			source:   nil,
			dest:     &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{},
			expected: true,
		},
		{
			name: "plain_text values match",
			source: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY": {Type: types.StringValue("plain_text"), Value: types.StringValue("value")},
			},
			dest: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY": {Type: types.StringValue("plain_text"), Value: types.StringValue("value")},
			},
			expected: true,
		},
		{
			name: "plain_text values differ",
			source: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY": {Type: types.StringValue("plain_text"), Value: types.StringValue("value1")},
			},
			dest: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY": {Type: types.StringValue("plain_text"), Value: types.StringValue("value2")},
			},
			expected: false,
		},
		{
			name: "secret_text values differ but should be ignored",
			source: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"SECRET": {Type: types.StringValue("secret_text"), Value: types.StringValue("secret-value")},
			},
			dest: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"SECRET": {Type: types.StringValue("secret_text"), Value: types.StringValue("")}, // API returns empty
			},
			expected: true,
		},
		{
			name: "mixed plain and secret, plain values match",
			source: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"PLAIN":  {Type: types.StringValue("plain_text"), Value: types.StringValue("plain-value")},
				"SECRET": {Type: types.StringValue("secret_text"), Value: types.StringValue("secret-value")},
			},
			dest: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"PLAIN":  {Type: types.StringValue("plain_text"), Value: types.StringValue("plain-value")},
				"SECRET": {Type: types.StringValue("secret_text"), Value: types.StringValue("")},
			},
			expected: true,
		},
		{
			name: "different keys",
			source: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY1": {Type: types.StringValue("plain_text"), Value: types.StringValue("value")},
			},
			dest: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY2": {Type: types.StringValue("plain_text"), Value: types.StringValue("value")},
			},
			expected: false,
		},
		{
			name: "type mismatch",
			source: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY": {Type: types.StringValue("plain_text"), Value: types.StringValue("value")},
			},
			dest: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
				"KEY": {Type: types.StringValue("secret_text"), Value: types.StringValue("value")},
			},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := envVarsMatchIgnoringSecrets(tc.source, tc.dest)
			if result != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, result)
			}
		})
	}
}

// TestCompatibilityFlagsEqual tests flag comparison.
func TestCompatibilityFlagsEqual(t *testing.T) {
	tests := []struct {
		name     string
		source   *[]types.String
		dest     *[]types.String
		expected bool
	}{
		{
			name:     "both nil",
			source:   nil,
			dest:     nil,
			expected: true,
		},
		{
			name:     "source nil, dest empty",
			source:   nil,
			dest:     &[]types.String{},
			expected: true,
		},
		{
			name:     "source empty, dest nil",
			source:   &[]types.String{},
			dest:     nil,
			expected: true,
		},
		{
			name:     "same values",
			source:   &[]types.String{types.StringValue("flag1"), types.StringValue("flag2")},
			dest:     &[]types.String{types.StringValue("flag1"), types.StringValue("flag2")},
			expected: true,
		},
		{
			name:     "different values",
			source:   &[]types.String{types.StringValue("flag1")},
			dest:     &[]types.String{types.StringValue("flag2")},
			expected: false,
		},
		{
			name:     "different lengths",
			source:   &[]types.String{types.StringValue("flag1")},
			dest:     &[]types.String{types.StringValue("flag1"), types.StringValue("flag2")},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := compatibilityFlagsEqual(tc.source, tc.dest)
			if result != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, result)
			}
		})
	}
}

// TestNormalizeBuildConfig_EmptyStrings tests that build_config with empty strings
// is normalized to null. This is the fix for the issue where the API returns empty
// strings for build_config fields (like build_command = ""), and the provider would
// incorrectly preserve these in the plan, causing "planned value for a non-computed
// attribute" errors.
func TestNormalizeBuildConfig_EmptyStrings(t *testing.T) {
	ctx := context.Background()

	// Create a model with build_config that has empty strings (as API returns)
	data := &PagesProjectModel{
		Name:             types.StringValue("test-project"),
		AccountID:        types.StringValue("abc123"),
		ProductionBranch: types.StringValue("main"),
		BuildConfig: customfield.NewObjectMust(ctx, &PagesProjectBuildConfigModel{
			BuildCaching:      types.BoolNull(),      // null bool
			BuildCommand:      types.StringValue(""), // empty string
			DestinationDir:    types.StringValue(""), // empty string
			RootDir:           types.StringValue(""), // empty string
			WebAnalyticsTag:   types.StringValue(""), // empty string
			WebAnalyticsToken: types.StringValue(""), // empty string
		}),
	}

	// Call NormalizeDeploymentConfigs
	result, diags := NormalizeDeploymentConfigs(ctx, data)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	// build_config should be normalized to null when all fields are empty/null
	if !result.BuildConfig.IsNull() {
		t.Errorf("expected build_config to be null when all fields are empty/null, got %+v", result.BuildConfig)
	}
}

// TestNormalizeBuildConfig_WithActualValues tests that build_config with actual
// values is NOT normalized to null.
func TestNormalizeBuildConfig_WithActualValues(t *testing.T) {
	ctx := context.Background()

	// Create a model with build_config that has actual values
	data := &PagesProjectModel{
		Name:             types.StringValue("test-project"),
		AccountID:        types.StringValue("abc123"),
		ProductionBranch: types.StringValue("main"),
		BuildConfig: customfield.NewObjectMust(ctx, &PagesProjectBuildConfigModel{
			BuildCaching:      types.BoolValue(true),
			BuildCommand:      types.StringValue("npm run build"),
			DestinationDir:    types.StringValue("dist"),
			RootDir:           types.StringValue("/"),
			WebAnalyticsTag:   types.StringValue(""), // empty is ok if others have values
			WebAnalyticsToken: types.StringValue(""), // empty is ok if others have values
		}),
	}

	// Call NormalizeDeploymentConfigs
	result, diags := NormalizeDeploymentConfigs(ctx, data)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	// build_config should NOT be null when fields have actual values
	if result.BuildConfig.IsNull() {
		t.Error("expected build_config to be preserved when fields have actual values")
	}
}

// TestMergeBuildConfigFromState tests that partial build_config in plan
// is properly merged with values from state.
func TestMergeBuildConfigFromState(t *testing.T) {
	// Plan has some values but not all
	plan := &PagesProjectBuildConfigModel{
		BuildCaching:      types.BoolNull(),                // not specified by user
		BuildCommand:      types.StringValue("yarn build"), // user specified
		DestinationDir:    types.StringUnknown(),           // unknown
		RootDir:           types.StringValue("/app"),       // user specified
		WebAnalyticsTag:   types.StringNull(),              // not specified
		WebAnalyticsToken: types.StringNull(),              // not specified
	}

	// State has values from a previous apply/import
	state := &PagesProjectBuildConfigModel{
		BuildCaching:      types.BoolValue(false),
		BuildCommand:      types.StringValue("npm run build"),
		DestinationDir:    types.StringValue("dist"),
		RootDir:           types.StringValue("/"),
		WebAnalyticsTag:   types.StringValue("tag123"),
		WebAnalyticsToken: types.StringValue("token456"),
	}

	// Merge state into plan
	mergeBuildConfigFromState(plan, state)

	// User-specified values should be preserved
	if plan.BuildCommand.ValueString() != "yarn build" {
		t.Errorf("expected build_command to be 'yarn build', got %q", plan.BuildCommand.ValueString())
	}
	if plan.RootDir.ValueString() != "/app" {
		t.Errorf("expected root_dir to be '/app', got %q", plan.RootDir.ValueString())
	}

	// Unknown/null values should be filled from state
	if plan.BuildCaching.ValueBool() != false {
		t.Errorf("expected build_caching to be false from state, got %v", plan.BuildCaching.ValueBool())
	}
	if plan.DestinationDir.ValueString() != "dist" {
		t.Errorf("expected destination_dir to be 'dist' from state, got %q", plan.DestinationDir.ValueString())
	}
	if plan.WebAnalyticsTag.ValueString() != "tag123" {
		t.Errorf("expected web_analytics_tag to be 'tag123' from state, got %q", plan.WebAnalyticsTag.ValueString())
	}
	if plan.WebAnalyticsToken.ValueString() != "token456" {
		t.Errorf("expected web_analytics_token to be 'token456' from state, got %q", plan.WebAnalyticsToken.ValueString())
	}
}

// TestMergeBuildConfigFromState_NilInputs tests nil handling
func TestMergeBuildConfigFromState_NilInputs(t *testing.T) {
	// Should not panic with nil inputs
	mergeBuildConfigFromState(nil, nil)
	mergeBuildConfigFromState(nil, &PagesProjectBuildConfigModel{})
	mergeBuildConfigFromState(&PagesProjectBuildConfigModel{}, nil)
}

func newDeploymentConfigsForBindingTest(
	t *testing.T,
	secretValue string,
	previewR2 *map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel,
	productionR2 *map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel,
) customfield.NestedObject[PagesProjectDeploymentConfigsModel] {
	t.Helper()
	ctx := context.Background()

	preview, d := customfield.NewObject(ctx, &PagesProjectDeploymentConfigsPreviewModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		EnvVars: &map[string]PagesProjectDeploymentConfigsPreviewEnvVarsModel{
			"SECRET_KEY": {Type: types.StringValue("secret_text"), Value: types.StringValue(secretValue)},
		},
		R2Buckets: previewR2,
	})
	if d.HasError() {
		t.Fatalf("unexpected diagnostics: %v", d)
	}
	production, d := customfield.NewObject(ctx, &PagesProjectDeploymentConfigsProductionModel{
		CompatibilityDate: types.StringValue("2024-01-17"),
		EnvVars: &map[string]PagesProjectDeploymentConfigsProductionEnvVarsModel{
			"SECRET_KEY": {Type: types.StringValue("secret_text"), Value: types.StringValue(secretValue)},
		},
		R2Buckets: productionR2,
	})
	if d.HasError() {
		t.Fatalf("unexpected diagnostics: %v", d)
	}
	configs, d := customfield.NewObject(ctx, &PagesProjectDeploymentConfigsModel{
		Preview:    preview,
		Production: production,
	})
	if d.HasError() {
		t.Fatalf("unexpected diagnostics: %v", d)
	}
	return configs
}

// TestPreserveSecretEnvVars_ReadsBackBindingsAddedOutsideTerraform tests the read-back half of #7447.
func TestPreserveSecretEnvVars_ReadsBackBindingsAddedOutsideTerraform(t *testing.T) {
	ctx := context.Background()

	state := newDeploymentConfigsForBindingTest(t, "my-secret-value", nil, nil)
	api := newDeploymentConfigsForBindingTest(t, "",
		&map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket")},
		},
		&map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket")},
		},
	)

	result, diags := PreserveSecretEnvVars(ctx, state, api)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	resultValue, _ := result.Value(ctx)
	preview, _ := resultValue.Preview.Value(ctx)
	production, _ := resultValue.Production.Value(ctx)

	if preview.R2Buckets == nil || (*preview.R2Buckets)["LIVE"].Name.ValueString() != "example-bucket" {
		t.Errorf("expected preview r2_buckets.LIVE from the API, got %v", preview.R2Buckets)
	}
	if production.R2Buckets == nil || (*production.R2Buckets)["LIVE"].Name.ValueString() != "example-bucket" {
		t.Errorf("expected production r2_buckets.LIVE from the API, got %v", production.R2Buckets)
	}

	if got := (*preview.EnvVars)["SECRET_KEY"].Value.ValueString(); got != "my-secret-value" {
		t.Errorf("expected preview secret value to be preserved, got %q", got)
	}
	if got := (*production.EnvVars)["SECRET_KEY"].Value.ValueString(); got != "my-secret-value" {
		t.Errorf("expected production secret value to be preserved, got %q", got)
	}
}

// TestPreserveSecretEnvVars_ReturnsSourceWhenBindingsMatch tests that unchanged bindings keep the source.
func TestPreserveSecretEnvVars_ReturnsSourceWhenBindingsMatch(t *testing.T) {
	ctx := context.Background()

	previewR2 := func() *map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel {
		return &map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket")},
		}
	}
	productionR2 := func() *map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel {
		return &map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket")},
		}
	}

	state := newDeploymentConfigsForBindingTest(t, "my-secret-value", previewR2(), productionR2())
	api := newDeploymentConfigsForBindingTest(t, "", previewR2(), productionR2())

	result, diags := PreserveSecretEnvVars(ctx, state, api)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !result.Equal(state) {
		t.Errorf("expected result to equal source when bindings match")
	}
}

// TestPreserveSecretEnvVars_EmptyBindingMapMatchesNull tests that {} in the plan matches a missing map from the API.
func TestPreserveSecretEnvVars_EmptyBindingMapMatchesNull(t *testing.T) {
	ctx := context.Background()

	plan := newDeploymentConfigsForBindingTest(t, "my-secret-value",
		&map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{},
		&map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{},
	)
	api := newDeploymentConfigsForBindingTest(t, "", nil, nil)

	result, diags := PreserveSecretEnvVars(ctx, plan, api)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !result.Equal(plan) {
		t.Errorf("expected result to equal source when an empty binding map meets a null one")
	}
}

// TestPreserveSecretEnvVars_NullAndEmptyBindingFieldMatch tests that a null optional field matches "" from the API.
func TestPreserveSecretEnvVars_NullAndEmptyBindingFieldMatch(t *testing.T) {
	ctx := context.Background()

	state := newDeploymentConfigsForBindingTest(t, "my-secret-value",
		&map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringNull()},
		},
		&map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringNull()},
		},
	)
	api := newDeploymentConfigsForBindingTest(t, "",
		&map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringValue("")},
		},
		&map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringValue("")},
		},
	)

	result, diags := PreserveSecretEnvVars(ctx, state, api)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !result.Equal(state) {
		t.Errorf("expected result to equal source when jurisdiction is null in state and \"\" from the API")
	}
}

// TestPreserveSecretEnvVars_AddedBindingKeepsNullFieldsOnExistingBindings tests that the merge keeps nulls on unchanged bindings.
func TestPreserveSecretEnvVars_AddedBindingKeepsNullFieldsOnExistingBindings(t *testing.T) {
	ctx := context.Background()

	state := newDeploymentConfigsForBindingTest(t, "my-secret-value",
		&map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringNull()},
		},
		&map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{
			"LIVE": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringNull()},
		},
	)
	api := newDeploymentConfigsForBindingTest(t, "",
		&map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{
			"LIVE":  {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringValue("")},
			"OTHER": {Name: types.StringValue("other-bucket"), Jurisdiction: types.StringValue("eu")},
		},
		&map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{
			"LIVE":  {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringValue("")},
			"OTHER": {Name: types.StringValue("other-bucket"), Jurisdiction: types.StringValue("eu")},
		},
	)

	result, diags := PreserveSecretEnvVars(ctx, state, api)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	resultValue, _ := result.Value(ctx)
	preview, _ := resultValue.Preview.Value(ctx)
	production, _ := resultValue.Production.Value(ctx)

	if preview.R2Buckets == nil || len(*preview.R2Buckets) != 2 {
		t.Fatalf("expected two preview r2_buckets, got %v", preview.R2Buckets)
	}
	if production.R2Buckets == nil || len(*production.R2Buckets) != 2 {
		t.Fatalf("expected two production r2_buckets, got %v", production.R2Buckets)
	}
	if got := (*preview.R2Buckets)["LIVE"].Jurisdiction; !got.IsNull() {
		t.Errorf("expected preview LIVE jurisdiction to stay null, got %v", got)
	}
	if got := (*production.R2Buckets)["LIVE"].Jurisdiction; !got.IsNull() {
		t.Errorf("expected production LIVE jurisdiction to stay null, got %v", got)
	}
	if got := (*preview.R2Buckets)["OTHER"].Jurisdiction.ValueString(); got != "eu" {
		t.Errorf("expected preview OTHER jurisdiction from the API, got %q", got)
	}
	if got := (*preview.EnvVars)["SECRET_KEY"].Value.ValueString(); got != "my-secret-value" {
		t.Errorf("expected preview secret value to be preserved, got %q", got)
	}
}

func TestBindingValuesEqual(t *testing.T) {
	tests := []struct {
		name     string
		source   PagesProjectDeploymentConfigsPreviewServicesModel
		dest     PagesProjectDeploymentConfigsPreviewServicesModel
		expected bool
	}{
		{
			name:     "null and empty string match",
			source:   PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Entrypoint: types.StringNull()},
			dest:     PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Entrypoint: types.StringValue("")},
			expected: true,
		},
		{
			name:     "different values differ",
			source:   PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Entrypoint: types.StringValue("A")},
			dest:     PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Entrypoint: types.StringValue("B")},
			expected: false,
		},
		{
			name:     "null and a value differ",
			source:   PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Entrypoint: types.StringNull()},
			dest:     PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Entrypoint: types.StringValue("A")},
			expected: false,
		},
		{
			name:     "unknown and empty string differ",
			source:   PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Environment: types.StringUnknown()},
			dest:     PagesProjectDeploymentConfigsPreviewServicesModel{Service: types.StringValue("worker"), Environment: types.StringValue("")},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := bindingValuesEqual(reflect.ValueOf(tt.source), reflect.ValueOf(tt.dest)); got != tt.expected {
				t.Errorf("bindingValuesEqual() = %v, want %v", got, tt.expected)
			}
		})
	}
}
