package load_balancer_monitor_group

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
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
