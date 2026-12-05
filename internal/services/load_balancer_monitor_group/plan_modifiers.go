package load_balancer_monitor_group

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// modifyPlanMemberTimestamps plans members[].created_at and updated_at as
// unknown on any update. The PUT rewrites the member rows, so the values in
// state do not survive it, and a set element's plan modifier is matched to
// prior state by index, which can hand one member another member's
// created_at.
//
// Update (resource.go, custom edit) pairs with this: the PUT response carries
// zero-value timestamps ("0001-01-01T00:00:00Z") for created_on and the
// members, so Update closes the unused PUT body and takes the computed values
// from a follow-up GET.
func modifyPlanMemberTimestamps(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	// Read the raw set first: *[]*Model cannot hold an unknown value, and members
	// (or one of its elements) can be unknown at plan time, for example when it is
	// built from a collection that is not known yet. Leave those plans alone.
	var raw types.Set
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("members"), &raw)...)
	if resp.Diagnostics.HasError() || raw.IsNull() || raw.IsUnknown() {
		return
	}
	for _, e := range raw.Elements() {
		if e.IsUnknown() {
			return
		}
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
