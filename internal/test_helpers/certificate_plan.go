package test_helpers

import (
	"context"
	"slices"
	"testing"

	tfpath "github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// AssertCertificateNewlineOnlyDiffPlansNoChange plans a resource whose state
// holds certAttr with a trailing newline (as import stores the API value)
// against a config without it. nullInState names write-only attributes that
// import leaves null in state while the config sets them. It follows the
// framework's order: computed attributes are marked unknown, then the schema
// plan modifiers run, then the resource's ModifyPlan.
//
// The plan must require no replacement and equal the state, except that
// nullInState attributes take their configured values. If that plan is not
// empty, Update must return it unchanged, so apply makes no API call and
// produces no inconsistent result.
func AssertCertificateNewlineOnlyDiffPlansNoChange(t *testing.T, r resource.ResourceWithModifyPlan, s schema.Schema, certAttr string, nullInState ...string) {
	t.Helper()
	ctx := context.Background()
	resp, state, config, want := planCertificate(t, r, s, certAttr, nullInState)
	if len(resp.RequiresReplace) > 0 {
		t.Errorf("plan requires replacement: %v", resp.RequiresReplace)
	}
	if !resp.Plan.Raw.Equal(want) {
		t.Fatalf("unexpected plan:\nplan: %s\nwant: %s", resp.Plan.Raw, want)
	}
	if resp.Plan.Raw.Equal(state.Raw) {
		return
	}

	updateResp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Config: config, Plan: resp.Plan, State: state}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	if !updateResp.State.Raw.Equal(resp.Plan.Raw) {
		t.Errorf("Update result differs from the plan:\nstate: %s\nplan:  %s", updateResp.State.Raw, resp.Plan.Raw)
	}
}

// AssertCertificateNullWriteOnlyPlansReplacement plans like
// AssertCertificateNewlineOnlyDiffPlansNoChange with writeOnly null in state
// and set in the config, and no private state, as for a resource created
// without it. The plan must replace the resource, so the API receives the
// value.
func AssertCertificateNullWriteOnlyPlansReplacement(t *testing.T, r resource.ResourceWithModifyPlan, s schema.Schema, certAttr, writeOnly string) {
	t.Helper()
	resp, _, _, _ := planCertificate(t, r, s, certAttr, []string{writeOnly})
	if !resp.RequiresReplace.Contains(tfpath.Root(writeOnly)) {
		t.Errorf("plan does not replace for %s: replace %v, plan %s", writeOnly, resp.RequiresReplace, resp.Plan.Raw)
	}
}

func planCertificate(t *testing.T, r resource.ResourceWithModifyPlan, s schema.Schema, certAttr string, nullInState []string) (*resource.ModifyPlanResponse, tfsdk.State, tfsdk.Config, tftypes.Value) {
	t.Helper()
	ctx := context.Background()
	const cert = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----"

	stateVals := map[string]tftypes.Value{}
	configVals := map[string]tftypes.Value{}
	planVals := map[string]tftypes.Value{}
	wantVals := map[string]tftypes.Value{}
	for name, a := range s.Attributes {
		typ := a.GetType().TerraformType(ctx)
		var v tftypes.Value
		switch {
		case name == certAttr:
			v = tftypes.NewValue(typ, cert+"\n")
		case typ.Is(tftypes.String):
			v = tftypes.NewValue(typ, "2026-01-01T00:00:00Z")
		case typ.Is(tftypes.Bool):
			v = tftypes.NewValue(typ, true)
		default:
			t.Fatalf("attribute %s: unsupported type %s", name, typ)
		}
		stateVals[name] = v
		wantVals[name] = v
		switch {
		case name == certAttr:
			configVals[name] = tftypes.NewValue(typ, cert)
			planVals[name] = configVals[name]
		case a.IsRequired() || a.IsOptional():
			configVals[name] = v
			planVals[name] = v
		default:
			configVals[name] = tftypes.NewValue(typ, nil)
			planVals[name] = tftypes.NewValue(typ, tftypes.UnknownValue)
		}
		if slices.Contains(nullInState, name) {
			stateVals[name] = tftypes.NewValue(typ, nil)
		}
	}
	objType := s.Type().TerraformType(ctx)
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, stateVals)}
	config := tfsdk.Config{Schema: s, Raw: tftypes.NewValue(objType, configVals)}
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objType, planVals)}
	want := tftypes.NewValue(objType, wantVals)

	var replace tfpath.Paths
	for name, a := range s.Attributes {
		p := tfpath.Root(name)
		switch a := a.(type) {
		case schema.StringAttribute:
			if len(a.PlanModifiers) == 0 {
				continue
			}
			var req planmodifier.StringRequest
			req.Path, req.Config, req.Plan, req.State = p, config, plan, state
			getValues(t, config, plan, state, p, &req.ConfigValue, &req.PlanValue, &req.StateValue)
			for _, m := range a.PlanModifiers {
				resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
				m.PlanModifyString(ctx, req, resp)
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				if resp.RequiresReplace {
					replace.Append(p)
				}
				req.PlanValue = resp.PlanValue
			}
			if d := plan.SetAttribute(ctx, p, req.PlanValue); d.HasError() {
				t.Fatal(d)
			}
		case schema.BoolAttribute:
			if len(a.PlanModifiers) == 0 {
				continue
			}
			var req planmodifier.BoolRequest
			req.Path, req.Config, req.Plan, req.State = p, config, plan, state
			getValues(t, config, plan, state, p, &req.ConfigValue, &req.PlanValue, &req.StateValue)
			for _, m := range a.PlanModifiers {
				resp := &planmodifier.BoolResponse{PlanValue: req.PlanValue}
				m.PlanModifyBool(ctx, req, resp)
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				if resp.RequiresReplace {
					replace.Append(p)
				}
				req.PlanValue = resp.PlanValue
			}
			if d := plan.SetAttribute(ctx, p, req.PlanValue); d.HasError() {
				t.Fatal(d)
			}
		}
	}

	resp := &resource.ModifyPlanResponse{Plan: plan, RequiresReplace: replace}
	r.ModifyPlan(ctx, resource.ModifyPlanRequest{Config: config, Plan: plan, State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp, state, config, want
}

func getValues[T any](t *testing.T, config tfsdk.Config, plan tfsdk.Plan, state tfsdk.State, p tfpath.Path, configV, planV, stateV *T) {
	t.Helper()
	ctx := context.Background()
	for _, d := range []interface{ HasError() bool }{
		config.GetAttribute(ctx, p, configV),
		plan.GetAttribute(ctx, p, planV),
		state.GetAttribute(ctx, p, stateV),
	} {
		if d.HasError() {
			t.Fatal(d)
		}
	}
}
