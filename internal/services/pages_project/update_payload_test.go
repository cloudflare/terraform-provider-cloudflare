package pages_project

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Adding the same R2 binding to preview and production, where state has no
// bindings, must send the bucket name for both (APIX-1500, GitHub #7447).
func TestAddBindingPatchPayload(t *testing.T) {
	ctx := context.Background()

	mkPreview := func(r2 *map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel) *PagesProjectDeploymentConfigsPreviewModel {
		return &PagesProjectDeploymentConfigsPreviewModel{CompatibilityDate: types.StringValue("2024-01-01"), R2Buckets: r2}
	}
	mkProduction := func(r2 *map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel) *PagesProjectDeploymentConfigsProductionModel {
		return &PagesProjectDeploymentConfigsProductionModel{CompatibilityDate: types.StringValue("2024-01-01"), R2Buckets: r2}
	}

	state := PagesProjectModel{
		ID:               types.StringValue("example-project"),
		Name:             types.StringValue("example-project"),
		AccountID:        types.StringValue("0000000000000000000000000000000"),
		ProductionBranch: types.StringValue("main"),
		DeploymentConfigs: customfield.NewObjectMust(ctx, &PagesProjectDeploymentConfigsModel{
			Preview:    customfield.NewObjectMust(ctx, mkPreview(nil)),
			Production: customfield.NewObjectMust(ctx, mkProduction(nil)),
		}),
	}
	prevR2 := map[string]PagesProjectDeploymentConfigsPreviewR2BucketsModel{
		"MY_BINDING": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringNull()},
	}
	prodR2 := map[string]PagesProjectDeploymentConfigsProductionR2BucketsModel{
		"MY_BINDING": {Name: types.StringValue("example-bucket"), Jurisdiction: types.StringNull()},
	}
	plan := state
	plan.DeploymentConfigs = customfield.NewObjectMust(ctx, &PagesProjectDeploymentConfigsModel{
		Preview:    customfield.NewObjectMust(ctx, mkPreview(&prevR2)),
		Production: customfield.NewObjectMust(ctx, mkProduction(&prodR2)),
	})

	payload, err := plan.MarshalJSONForUpdate(state)
	if err != nil {
		t.Fatal(err)
	}
	expected := `{"deployment_configs":{"preview":{"r2_buckets":{"MY_BINDING":{"name":"example-bucket"}}},"production":{"r2_buckets":{"MY_BINDING":{"name":"example-bucket"}}}}}`
	if string(payload) != expected {
		t.Fatalf("expected\n%s\nbut got\n%s", expected, payload)
	}
}
