// This file is intentionally NOT code-generated.

package zero_trust_access_ai_controls_mcp_portal

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithValidateConfig = (*ZeroTrustAccessAIControlsMcpPortalResource)(nil)

// ValidateConfig warns about each updated_tools or updated_prompts entry that
// sets only name. The API stores it, but it changes nothing, and reads report
// no portal_* key for it, so refresh drops it and every plan adds it back.
func (r *ZeroTrustAccessAIControlsMcpPortalResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var servers customfield.NestedObjectList[ZeroTrustAccessAIControlsMcpPortalServersModel]
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("servers"), &servers)...)
	if resp.Diagnostics.HasError() || servers.IsNull() || servers.IsUnknown() {
		return
	}
	for i, e := range servers.Elements() {
		server, ok := e.(types.Object)
		if !ok || server.IsNull() || server.IsUnknown() {
			continue
		}
		attrs := server.Attributes()
		for _, list := range []string{"updated_tools", "updated_prompts"} {
			for _, j := range nameOnlyOverrides(attrs[list]) {
				resp.Diagnostics.AddAttributeWarning(
					path.Root("servers").AtListIndex(i).AtName(list).AtListIndex(j),
					"Override has no effect",
					"This override sets only name. The API ignores it, and Terraform will plan to add it on every run. Remove it, or set enabled, alias or description.",
				)
			}
		}
	}
}

// nameOnlyOverrides returns the index of each override in v that is known and
// sets none of enabled, alias and description.
func nameOnlyOverrides(v attr.Value) []int {
	list, ok := v.(types.List)
	if !ok || list.IsNull() || list.IsUnknown() {
		return nil
	}
	var idx []int
	for j, e := range list.Elements() {
		obj, ok := e.(types.Object)
		if !ok || obj.IsNull() || obj.IsUnknown() {
			continue
		}
		attrs := obj.Attributes()
		nameOnly := true
		for _, key := range []string{"enabled", "alias", "description"} {
			if a, ok := attrs[key]; !ok || !a.IsNull() {
				nameOnly = false
				break
			}
		}
		if nameOnly {
			idx = append(idx, j)
		}
	}
	return idx
}
