// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"sort"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithUpgradeState = (*ZeroTrustAccessAIControlsMcpPortalResource)(nil)

// State history for servers:
//   - 0 / 500: List (releases through v5.21.1). v5.22.0 switched to a Set
//     without bumping the version, so 500 may hold either shape.
//   - 501:     Set.
//   - 502:     List again (the Set made plan time O(N^2) in updated_tools).
//
// List and Set state are both persisted as JSON arrays, so every prior version
// is decoded through the current list-shaped schema. Version 501 state is in
// set order, which is unrelated to configuration order, so servers are sorted
// by server_id to keep the result deterministic. Older (list) state keeps its
// stored order, which already matches configuration.
func (r *ZeroTrustAccessAIControlsMcpPortalResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0:   mcpPortalStateUpgrader(ctx, 0, false),
		500: mcpPortalStateUpgrader(ctx, 500, false),
		501: mcpPortalStateUpgrader(ctx, 501, true),
	}
}

func mcpPortalStateUpgrader(ctx context.Context, version int64, sortServers bool) resource.StateUpgrader {
	priorSchema := resourceSchemaPrior(ctx, version)
	return resource.StateUpgrader{
		PriorSchema: &priorSchema,
		StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
			var prior ZeroTrustAccessAIControlsMcpPortalModel
			resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
			if resp.Diagnostics.HasError() {
				return
			}

			upgraded, diags := upgradeMcpPortalToV502(ctx, prior, sortServers)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}

			resp.Diagnostics.Append(resp.State.Set(ctx, upgraded)...)
		},
	}
}

// upgradeMcpPortalToV502 normalizes prior portal state into the current model.
// When sortServers is set, servers are sorted by server_id. Elements are moved
// as attr.Values so nested null/unknown values are preserved. It is a pure
// function so it can be unit-tested without constructing a tfsdk.State.
func upgradeMcpPortalToV502(
	ctx context.Context,
	prior ZeroTrustAccessAIControlsMcpPortalModel,
	sortServers bool,
) (ZeroTrustAccessAIControlsMcpPortalModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	upgraded := prior

	if !sortServers || prior.Servers.IsNull() || prior.Servers.IsUnknown() {
		return upgraded, diags
	}

	elems := append([]attr.Value(nil), prior.Servers.Elements()...)
	sort.SliceStable(elems, func(i, j int) bool {
		return serverIDOf(elems[i]) < serverIDOf(elems[j])
	})

	list, d := customfield.NewObjectListFromAttributes[ZeroTrustAccessAIControlsMcpPortalServersModel](ctx, elems)
	diags.Append(d...)
	if diags.HasError() {
		return upgraded, diags
	}
	upgraded.Servers = list
	return upgraded, diags
}

func serverIDOf(v attr.Value) string {
	obj, ok := v.(types.Object)
	if !ok || obj.IsNull() || obj.IsUnknown() {
		return ""
	}
	id, _ := stringAttr(obj.Attributes(), "server_id")
	return id
}

// resourceSchemaPrior returns the schema used to decode state written at a
// prior version. The current schema already models servers as a list, which
// decodes both list- and set-era state (see UpgradeState).
func resourceSchemaPrior(ctx context.Context, version int64) schema.Schema {
	s := ResourceSchema(ctx)
	s.Version = version
	return s
}
