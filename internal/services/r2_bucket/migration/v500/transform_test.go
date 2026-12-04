package v500_test

import (
	"context"
	"testing"

	v500 "github.com/cloudflare/terraform-provider-cloudflare/internal/services/r2_bucket/migration/v500"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestTransformLeavesForceDestroyOff checks that a bucket upgraded from v4
// state has force_destroy null, so destroying it still refuses a non-empty
// bucket and the first plan after the upgrade shows no change for it.
func TestTransformLeavesForceDestroyOff(t *testing.T) {
	t.Parallel()
	target, diags := v500.Transform(context.Background(), v500.SourceR2BucketModel{
		ID:        types.StringValue("bucket"),
		Name:      types.StringValue("bucket"),
		AccountID: types.StringValue("0123456789abcdef0123456789abcdef"),
		Location:  types.StringValue("enam"),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if !target.ForceDestroy.IsNull() {
		t.Errorf("force_destroy = %v, want null", target.ForceDestroy)
	}
}
