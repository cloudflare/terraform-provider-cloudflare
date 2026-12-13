package workers_script_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/workers_script"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resource_schema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The Read path decodes a worker_loader binding into state, so the type
// validator has to accept it too.
// Regression test for
// https://github.com/cloudflare/terraform-provider-cloudflare/issues/7309.
func TestWorkersScriptBindingTypeAcceptsWorkerLoader(t *testing.T) {
	ctx := context.Background()
	bindings, ok := workers_script.ResourceSchema(ctx).Attributes["bindings"].(resource_schema.ListNestedAttribute)
	if !ok {
		t.Fatal("bindings is not a list nested attribute")
	}
	bindingType, ok := bindings.NestedObject.Attributes["type"].(resource_schema.StringAttribute)
	if !ok {
		t.Fatal("bindings[].type is not a string attribute")
	}

	req := validator.StringRequest{
		Path:        path.Root("bindings").AtListIndex(0).AtName("type"),
		ConfigValue: types.StringValue("worker_loader"),
	}
	for _, v := range bindingType.Validators {
		resp := &validator.StringResponse{}
		v.ValidateString(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("bindings[0].type rejects worker_loader: %v", resp.Diagnostics)
		}
	}
}
