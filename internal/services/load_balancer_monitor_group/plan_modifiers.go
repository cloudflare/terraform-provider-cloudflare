package load_balancer_monitor_group

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// modifyPlanMemberTimestamps plans members[].created_at and updated_at as
// unknown on any update. The PUT rewrites the member rows, so the values in
// state do not survive it, and a set element's plan modifier is matched to
// prior state by index, which can hand one member another member's
// created_at.
func modifyPlanMemberTimestamps(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	var members *[]*LoadBalancerMonitorGroupMembersModel
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("members"), &members)...)
	if resp.Diagnostics.HasError() || members == nil {
		return
	}
	for _, m := range *members {
		if m == nil {
			continue
		}
		m.CreatedAt = timetypes.NewRFC3339Unknown()
		m.UpdatedAt = timetypes.NewRFC3339Unknown()
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("members"), members)...)
}
