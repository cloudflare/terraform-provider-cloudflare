package load_balancer_monitor_group

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestModifyPlanMemberTimestamps(t *testing.T) {
	ctx := context.Background()
	s := ResourceSchema(ctx)
	ts, _ := timetypes.NewRFC3339Value("2026-12-04T18:31:45Z")
	model := func(desc string) *LoadBalancerMonitorGroupModel {
		return &LoadBalancerMonitorGroupModel{
			ID: types.StringValue("g"), AccountID: types.StringValue("a"), Description: types.StringValue(desc),
			Members: &[]*LoadBalancerMonitorGroupMembersModel{{
				Enabled: types.BoolValue(true), MonitorID: types.StringValue("m"), MonitoringOnly: types.BoolValue(false),
				MustBeHealthy: types.BoolValue(true), CreatedAt: ts, UpdatedAt: ts,
			}},
			CreatedOn: ts, ModifiedOn: ts,
		}
	}
	run := func(planDesc string) *LoadBalancerMonitorGroupMembersModel {
		state := tfsdk.State{Schema: s}
		state.Set(ctx, model("old"))
		plan := tfsdk.Plan{Schema: s}
		plan.Set(ctx, model(planDesc))
		resp := &resource.ModifyPlanResponse{Plan: plan}
		modifyPlanMemberTimestamps(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		var got *LoadBalancerMonitorGroupModel
		resp.Plan.Get(ctx, &got)
		return (*got.Members)[0]
	}
	if m := run("new"); !m.CreatedAt.IsUnknown() || !m.UpdatedAt.IsUnknown() {
		t.Fatalf("update: want unknown timestamps, got %v %v", m.CreatedAt, m.UpdatedAt)
	}
	if m := run("old"); !m.CreatedAt.Equal(ts) {
		t.Fatalf("no-op: want state timestamps kept, got %v", m.CreatedAt)
	}
}

// An update whose members set is unknown at plan time must still plan.
func TestModifyPlanMemberTimestampsUnknownMembers(t *testing.T) {
	ctx := context.Background()
	s := ResourceSchema(ctx)
	ts, _ := timetypes.NewRFC3339Value("2026-12-04T18:31:45Z")
	m := &LoadBalancerMonitorGroupModel{
		ID: types.StringValue("g"), AccountID: types.StringValue("a"), Description: types.StringValue("old"),
		Members: &[]*LoadBalancerMonitorGroupMembersModel{{
			Enabled: types.BoolValue(true), MonitorID: types.StringValue("m"), MonitoringOnly: types.BoolValue(false),
			MustBeHealthy: types.BoolValue(true), CreatedAt: ts, UpdatedAt: ts,
		}},
		CreatedOn: ts, ModifiedOn: ts,
	}
	state := tfsdk.State{Schema: s}
	if d := state.Set(ctx, m); d.HasError() {
		t.Fatal(d)
	}
	plan := tfsdk.Plan{Schema: s}
	if d := plan.Set(ctx, m); d.HasError() {
		t.Fatal(d)
	}
	setType, ok := s.Attributes["members"].GetType().(types.SetType)
	if !ok {
		t.Fatalf("members type = %T, want types.SetType", s.Attributes["members"].GetType())
	}
	elemType := setType.ElemType
	if d := plan.SetAttribute(ctx, path.Root("members"), types.SetUnknown(elemType)); d.HasError() {
		t.Fatal(d)
	}
	resp := &resource.ModifyPlanResponse{Plan: plan}
	modifyPlanMemberTimestamps(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unknown members: unexpected diagnostics: %v", resp.Diagnostics)
	}
	var got types.Set
	resp.Plan.GetAttribute(ctx, path.Root("members"), &got)
	if !got.IsUnknown() {
		t.Fatalf("unknown members: want the plan left unknown, got %v", got)
	}
}
