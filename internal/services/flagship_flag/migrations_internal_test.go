package flagship_flag

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// State as written by v5.29.x (schema version 500, variations = map(string)).
const v500State = `{"id":"f1","key":"f1","account_id":"a","app_id":"app","default_variation":"off","enabled":true,"rules":[],"variations":{"on":"true","off":"false"},"description":null,"metadata":null,"type":"boolean","updated_at":"2026-11-01T00:00:00Z","updated_by":"u"}`

func TestV500StateDoesNotDecodeWithCurrentSchema(t *testing.T) {
	ctx := context.Background()
	_, err := (&tfprotov6.RawState{JSON: []byte(v500State)}).Unmarshal(ResourceSchema(ctx).Type().TerraformType(ctx))
	if err == nil {
		t.Fatal("expected v500 state to fail decoding with the current schema; if this passes, the 500 upgrader may be unnecessary")
	}
}

func TestUpgradeStateFromV500(t *testing.T) {
	ctx := context.Background()
	if v := ResourceSchema(ctx).Version; v != 501 {
		t.Fatalf("schema version = %d, want 501", v)
	}

	upgrader, ok := (&FlagshipFlagResource{}).UpgradeState(ctx)[500]
	if !ok {
		t.Fatal("no state upgrader registered for version 500")
	}

	req := resource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(v500State)}}
	resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	upgrader.StateUpgrader(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}

	var got FlagshipFlagModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading upgraded state: %v", diags)
	}
	if got.Key.ValueString() != "f1" || got.DefaultVariation.ValueString() != "off" || !got.Enabled.ValueBool() {
		t.Fatalf("scalar attributes not preserved: %+v", got)
	}

	dyn, diags := got.Variations.ToDynamicValue(ctx)
	if diags.HasError() || dyn.IsNull() || dyn.IsUnknown() {
		t.Fatalf("variations not preserved: %v %v", dyn, diags)
	}
	m, ok := dyn.UnderlyingValue().(types.Map)
	if !ok {
		t.Fatalf("variations underlying type = %T, want types.Map", dyn.UnderlyingValue())
	}
	elems := m.Elements()
	if len(elems) != 2 || elems["on"].(types.String).ValueString() != "true" || elems["off"].(types.String).ValueString() != "false" {
		t.Fatalf("variations = %v, want on=true off=false", elems)
	}
}

func TestUpgradeStateFromV500NullVariations(t *testing.T) {
	ctx := context.Background()
	raw := `{"id":"f1","key":"f1","account_id":"a","app_id":"app","default_variation":"off","enabled":true,"rules":[],"variations":null,"description":null,"metadata":null,"type":null,"updated_at":null,"updated_by":null}`
	req := resource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(raw)}}
	resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	(&FlagshipFlagResource{}).UpgradeState(ctx)[500].StateUpgrader(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}
}
