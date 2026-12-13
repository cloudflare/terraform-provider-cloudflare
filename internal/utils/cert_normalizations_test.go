package utils_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const testCert = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----"

func TestUseStateForCertificateSemanticEquality(t *testing.T) {
	for _, tt := range []struct {
		name          string
		config, state types.String
		want          types.String
	}{
		{"state has trailing newline", types.StringValue(testCert), types.StringValue(testCert + "\n"), types.StringValue(testCert + "\n")},
		{"config has trailing newline", types.StringValue(testCert + "\n\n"), types.StringValue(testCert), types.StringValue(testCert)},
		{"config has CRLF", types.StringValue("-----BEGIN CERTIFICATE-----\r\nMIIB\r\n-----END CERTIFICATE-----\r\n"), types.StringValue(testCert + "\n"), types.StringValue(testCert + "\n")},
		{"different certificate", types.StringValue(testCert + "X"), types.StringValue(testCert + "\n"), types.StringValue(testCert + "X")},
		{"no state", types.StringValue(testCert), types.StringNull(), types.StringValue(testCert)},
		{"unknown config", types.StringUnknown(), types.StringValue(testCert + "\n"), types.StringUnknown()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := planmodifier.StringRequest{ConfigValue: tt.config, PlanValue: tt.config, StateValue: tt.state}
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			utils.UseStateForCertificateSemanticEquality().PlanModifyString(context.Background(), req, resp)
			if !resp.PlanValue.Equal(tt.want) {
				t.Errorf("plan = %q, want %q", resp.PlanValue, tt.want)
			}
			if resp.RequiresReplace {
				t.Error("unexpected replacement")
			}
		})
	}
}

func TestUseStateIfNothingConfigurableChanged(t *testing.T) {
	ctx := context.Background()
	s := schema.Schema{Attributes: map[string]schema.Attribute{
		"name":   schema.StringAttribute{Required: true},
		"issuer": schema.StringAttribute{Computed: true},
	}}
	objType := s.Type().TerraformType(ctx)
	obj := func(name, issuer tftypes.Value) tftypes.Value {
		return tftypes.NewValue(objType, map[string]tftypes.Value{"name": name, "issuer": issuer})
	}
	str := func(v any) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	state := obj(str("a"), str("CN=Test"))

	for _, tt := range []struct {
		name      string
		state     tftypes.Value
		plan      tftypes.Value
		wantPlan  tftypes.Value
		writeOnly []string
	}{
		{"only computed unknown", state, obj(str("a"), str(tftypes.UnknownValue)), state, nil},
		{"configurable changed", state, obj(str("b"), str(tftypes.UnknownValue)), obj(str("b"), str(tftypes.UnknownValue)), nil},
		{"configurable unknown", state, obj(str(tftypes.UnknownValue), str(tftypes.UnknownValue)), obj(str(tftypes.UnknownValue), str(tftypes.UnknownValue)), nil},
		{"create", tftypes.NewValue(objType, nil), obj(str("a"), str(tftypes.UnknownValue)), obj(str("a"), str(tftypes.UnknownValue)), nil},
		{"write-only null in state", obj(str(nil), str("CN=Test")), obj(str("a"), str(tftypes.UnknownValue)), obj(str("a"), str("CN=Test")), []string{"name"}},
		{"write-only changed", state, obj(str("b"), str(tftypes.UnknownValue)), obj(str("b"), str(tftypes.UnknownValue)), []string{"name"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			plan := tfsdk.Plan{Schema: s, Raw: tt.plan}
			req := resource.ModifyPlanRequest{Plan: plan, State: tfsdk.State{Schema: s, Raw: tt.state}}
			resp := &resource.ModifyPlanResponse{Plan: plan}
			utils.UseStateIfNothingConfigurableChanged(ctx, req, resp, tt.writeOnly...)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if !resp.Plan.Raw.Equal(tt.wantPlan) {
				t.Errorf("plan = %s, want %s", resp.Plan.Raw, tt.wantPlan)
			}
		})
	}
}

func TestStoreWriteOnlyFromPlan(t *testing.T) {
	ctx := context.Background()
	s := schema.Schema{Attributes: map[string]schema.Attribute{
		"private_key": schema.StringAttribute{Required: true, Sensitive: true},
	}}
	objType := s.Type().TerraformType(ctx)
	obj := func(v any) tftypes.Value {
		return tftypes.NewValue(objType, map[string]tftypes.Value{"private_key": tftypes.NewValue(tftypes.String, v)})
	}
	for _, tt := range []struct {
		name              string
		state, plan, want tftypes.Value
	}{
		{"null in state", obj(nil), obj("key"), obj("key")},
		{"set in state", obj("old"), obj("new"), obj("old")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			state := tfsdk.State{Schema: s, Raw: tt.state}
			resp := &resource.UpdateResponse{State: state}
			utils.StoreWriteOnlyFromPlan(ctx, resource.UpdateRequest{Plan: tfsdk.Plan{Schema: s, Raw: tt.plan}, State: state}, resp, "private_key")
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if !resp.State.Raw.Equal(tt.want) {
				t.Errorf("state = %s, want %s", resp.State.Raw, tt.want)
			}
		})
	}
}

func TestRequiresReplaceUnlessStateNull(t *testing.T) {
	ctx := context.Background()
	s := schema.Schema{Attributes: map[string]schema.Attribute{"private_key": schema.StringAttribute{Required: true}}}
	objType := s.Type().TerraformType(ctx)
	raw := tftypes.NewValue(objType, map[string]tftypes.Value{"private_key": tftypes.NewValue(tftypes.String, "new")})
	for _, tt := range []struct {
		name  string
		state types.String
		want  bool
	}{
		{"null in state", types.StringNull(), false},
		{"changed", types.StringValue("old"), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := planmodifier.StringRequest{
				Plan:        tfsdk.Plan{Schema: s, Raw: raw},
				State:       tfsdk.State{Schema: s, Raw: raw},
				ConfigValue: types.StringValue("new"),
				PlanValue:   types.StringValue("new"),
				StateValue:  tt.state,
			}
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			utils.RequiresReplaceUnlessStateNull().PlanModifyString(ctx, req, resp)
			if resp.RequiresReplace != tt.want {
				t.Errorf("RequiresReplace = %v, want %v", resp.RequiresReplace, tt.want)
			}
		})
	}
}
