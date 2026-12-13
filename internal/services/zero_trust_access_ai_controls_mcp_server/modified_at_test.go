package zero_trust_access_ai_controls_mcp_server_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

// modified_at and modified_by are server-managed. Once UpdateServer sets them
// on PUT, as UpdatePortal does, an update that planned the old values from
// state would fail with "Provider produced inconsistent result after apply".
// An update plans them as unknown and stores what the PUT returns.
func TestMcpServerUpdateDoesNotPinModifiedAt(t *testing.T) {
	api := newFakeMcpServerAPI(t, "bearer", "ready", "")
	api.modifiedOnPut = &[2]string{"2026-11-20T15:30:00Z", "admin@example.com"}
	p := newMcpServerProvider(t)

	prior := p.value(t, mcpServerState(mcpServerConfig("My Server"), "ready", ""))
	config := p.value(t, mcpServerConfig("Renamed Server"))
	planned := p.plan(t, prior, config)

	resp, err := p.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     mcpServerTypeName,
		PriorState:   p.dynamic(t, prior),
		PlannedState: planned,
		Config:       p.dynamic(t, config),
	})
	require.NoError(t, err)
	require.Empty(t, resp.Diagnostics)
	require.Len(t, api.putBodies, 1)

	// Terraform core requires every value known at plan time to match the
	// value the provider returns from apply.
	plannedAttrs := p.attributes(t, planned)
	newAttrs := p.attributes(t, resp.NewState)
	for _, name := range slices.Sorted(maps.Keys(plannedAttrs)) {
		plannedValue := plannedAttrs[name]
		if !plannedValue.IsFullyKnown() {
			continue
		}
		require.True(t, plannedValue.Equal(newAttrs[name]),
			"Provider produced inconsistent result after apply: .%s: was %s, but now %s", name, plannedValue, newAttrs[name])
	}

	for _, name := range []string{"modified_at", "modified_by"} {
		require.False(t, plannedAttrs[name].IsKnown(), "planned %s = %s, want unknown", name, plannedAttrs[name])
	}
	// The creation fields don't change on update, so they stay planned from
	// state.
	priorAttrs := p.attributes(t, p.dynamic(t, prior))
	for _, name := range []string{"created_at", "created_by"} {
		require.True(t, plannedAttrs[name].Equal(priorAttrs[name]), "planned %s = %s, want %s", name, plannedAttrs[name], priorAttrs[name])
	}
	require.True(t, newAttrs["modified_at"].Equal(tftypes.NewValue(tftypes.String, "2026-11-20T15:30:00Z")), "modified_at = %s", newAttrs["modified_at"])
	require.True(t, newAttrs["modified_by"].Equal(tftypes.NewValue(tftypes.String, "admin@example.com")), "modified_by = %s", newAttrs["modified_by"])
}

// Without a config change, the plan keeps modified_at and modified_by from
// state, so dropping the pin adds nothing to a no-op plan.
func TestMcpServerNoOpPlanKeepsModifiedAt(t *testing.T) {
	newFakeMcpServerAPI(t, "bearer", "ready", "")
	p := newMcpServerProvider(t)

	prior := p.value(t, mcpServerState(mcpServerConfig("My Server"), "ready", ""))
	planned := p.plan(t, prior, p.value(t, mcpServerConfig("My Server")))

	plannedAttrs := p.attributes(t, planned)
	priorAttrs := p.attributes(t, p.dynamic(t, prior))
	for _, name := range []string{"modified_at", "modified_by"} {
		require.True(t, plannedAttrs[name].Equal(priorAttrs[name]), "planned %s = %s, want %s", name, plannedAttrs[name], priorAttrs[name])
	}
}
