package pages_project

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNormalizeDeploymentConfigs_PlacementWithSource(t *testing.T) {
	testCases := []struct {
		name            string
		sourcePresent   bool
		sourceMode      types.String
		responsePresent bool
		responseMode    types.String
		expectedPresent bool
		expectedMode    types.String
	}{
		{name: "empty source and omitted response", sourcePresent: true, sourceMode: types.StringNull(), expectedPresent: true, expectedMode: types.StringNull()},
		{name: "empty source and empty response", sourcePresent: true, sourceMode: types.StringNull(), responsePresent: true, responseMode: types.StringNull(), expectedPresent: true, expectedMode: types.StringNull()},
		{name: "empty source and off response", sourcePresent: true, sourceMode: types.StringNull(), responsePresent: true, responseMode: types.StringValue(""), expectedPresent: true, expectedMode: types.StringNull()},
		{name: "off source and omitted response", sourcePresent: true, sourceMode: types.StringValue(""), expectedPresent: true, expectedMode: types.StringValue("")},
		{name: "off source and empty response", sourcePresent: true, sourceMode: types.StringValue(""), responsePresent: true, responseMode: types.StringNull(), expectedPresent: true, expectedMode: types.StringValue("")},
		{name: "omitted source and omitted response"},
		{name: "omitted source and empty response", responsePresent: true, responseMode: types.StringNull()},
		{name: "unknown source and omitted response", sourcePresent: true, sourceMode: types.StringUnknown()},
		{name: "unknown source and empty response", sourcePresent: true, sourceMode: types.StringUnknown(), responsePresent: true, responseMode: types.StringNull()},
		{name: "smart source and empty response", sourcePresent: true, sourceMode: types.StringValue("smart"), responsePresent: true, responseMode: types.StringNull()},
		{name: "empty source and smart response", sourcePresent: true, sourceMode: types.StringNull(), responsePresent: true, responseMode: types.StringValue("smart"), expectedPresent: true, expectedMode: types.StringValue("smart")},
		{name: "omitted source and smart response", responsePresent: true, responseMode: types.StringValue("smart"), expectedPresent: true, expectedMode: types.StringValue("smart")},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx := context.Background()
			sourcePreview := &PagesProjectDeploymentConfigsPreviewModel{}
			sourceProduction := &PagesProjectDeploymentConfigsProductionModel{}
			responsePreview := &PagesProjectDeploymentConfigsPreviewModel{}
			responseProduction := &PagesProjectDeploymentConfigsProductionModel{}

			if testCase.sourcePresent {
				sourcePreview.Placement = &PagesProjectDeploymentConfigsPreviewPlacementModel{Mode: testCase.sourceMode}
				sourceProduction.Placement = &PagesProjectDeploymentConfigsProductionPlacementModel{Mode: testCase.sourceMode}
			}

			if testCase.responsePresent {
				responsePreview.Placement = &PagesProjectDeploymentConfigsPreviewPlacementModel{Mode: testCase.responseMode}
				responseProduction.Placement = &PagesProjectDeploymentConfigsProductionPlacementModel{Mode: testCase.responseMode}
			}

			sourcePreviewObject, diags := customfield.NewObject(ctx, sourcePreview)
			sourceProductionObject, nextDiags := customfield.NewObject(ctx, sourceProduction)
			diags.Append(nextDiags...)
			source, nextDiags := customfield.NewObject(ctx, &PagesProjectDeploymentConfigsModel{
				Preview: sourcePreviewObject, Production: sourceProductionObject,
			})
			diags.Append(nextDiags...)
			responsePreviewObject, nextDiags := customfield.NewObject(ctx, responsePreview)
			diags.Append(nextDiags...)
			responseProductionObject, nextDiags := customfield.NewObject(ctx, responseProduction)
			diags.Append(nextDiags...)
			response, nextDiags := customfield.NewObject(ctx, &PagesProjectDeploymentConfigsModel{
				Preview: responsePreviewObject, Production: responseProductionObject,
			})
			diags.Append(nextDiags...)

			if diags.HasError() {
				t.Fatalf("construct deployment configs: %v", diags)
			}

			result, diags := normalizeDeploymentConfigs(ctx, &PagesProjectModel{DeploymentConfigs: response}, source)

			if diags.HasError() {
				t.Fatalf("normalize deployment configs: %v", diags)
			}

			configs, diags := result.DeploymentConfigs.Value(ctx)

			if diags.HasError() {
				t.Fatalf("decode deployment configs: %v", diags)
			}

			preview, diags := configs.Preview.Value(ctx)
			production, nextDiags := configs.Production.Value(ctx)
			diags.Append(nextDiags...)

			if diags.HasError() {
				t.Fatalf("decode environments: %v", diags)
			}

			checkPlacement := func(environment string, placement *types.String) {
				t.Helper()

				if (placement != nil) != testCase.expectedPresent {
					t.Errorf("%s placement present = %t, want %t", environment, placement != nil, testCase.expectedPresent)
				} else if placement != nil && !placement.Equal(testCase.expectedMode) {
					t.Errorf("%s placement mode = %s, want %s", environment, placement, testCase.expectedMode)
				}
			}

			if preview.Placement == nil {
				checkPlacement("preview", nil)
			} else {
				checkPlacement("preview", &preview.Placement.Mode)
			}

			if production.Placement == nil {
				checkPlacement("production", nil)
			} else {
				checkPlacement("production", &production.Placement.Mode)
			}
		})
	}
}
