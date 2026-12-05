package address_map

import (
	"context"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/require"
)

func upgradeState(t *testing.T, version int64, fixture string) AddressMapModel {
	t.Helper()
	ctx := context.Background()
	stateJSON, err := os.ReadFile(fixture)
	require.NoError(t, err)

	resp, err := protoServer(t).UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
		TypeName: "cloudflare_address_map",
		Version:  version,
		RawState: &tfprotov6.RawState{JSON: stateJSON},
	})
	require.NoError(t, err)
	for _, d := range resp.Diagnostics {
		t.Errorf("upgrade diagnostic: %s: %s", d.Summary, d.Detail)
	}
	require.NotNil(t, resp.UpgradedState)

	schema := ResourceSchema(ctx)
	raw, err := resp.UpgradedState.Unmarshal(schema.Type().TerraformType(ctx))
	require.NoError(t, err)
	return stateModel(t, tfsdk.State{Schema: schema, Raw: raw})
}

func TestUpgradeStateFromV4(t *testing.T) {
	got := upgradeState(t, 0, "testdata/state_v4.json")

	require.Equal(t, testMapID, got.ID.ValueString())
	require.Equal(t, testAccountID, got.AccountID.ValueString())
	require.Equal(t, []string{"192.0.2.10", "192.0.2.11"}, ipStrings(got.IPs))
	require.Equal(t, []string{zoneA}, membershipIDs(got.Memberships))
	require.Equal(t, "zone", (*got.Memberships)[0].Kind.ValueString())
	require.Equal(t, "example BYOIP map", got.Description.ValueString())
	require.True(t, got.DefaultSNI.IsNull(), "v4's empty default_sni should become null, got %s", got.DefaultSNI)
	require.True(t, got.Enabled.ValueBool())
	require.True(t, got.CreatedAt.IsNull())
}

func TestUpgradeStateFromEarlyV5(t *testing.T) {
	got := upgradeState(t, 0, "testdata/state_v5_early.json")

	require.Equal(t, []string{"192.0.2.10", "192.0.2.11"}, ipStrings(got.IPs))
	require.Equal(t, []string{zoneA}, membershipIDs(got.Memberships))
	require.Equal(t, "2025-01-01T00:00:00Z", got.CreatedAt.ValueString())
}

func TestUpgradeStateFromV5PassesThrough(t *testing.T) {
	for _, version := range []int64{0, 1} {
		got := upgradeState(t, version, "testdata/state_v5.json")

		require.Equal(t, []string{"192.0.2.10", "192.0.2.11"}, ipStrings(got.IPs))
		require.Equal(t, []string{zoneA}, membershipIDs(got.Memberships))
		require.Equal(t, "example BYOIP map", got.Description.ValueString())
		require.True(t, got.DefaultSNI.IsNull())
		require.Equal(t, "2025-06-01T00:00:00Z", got.ModifiedAt.ValueString())
	}
}
