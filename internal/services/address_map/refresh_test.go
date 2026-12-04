package address_map

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func stringValues(items ...string) *[]types.String {
	out := make([]types.String, len(items))
	for i, item := range items {
		out[i] = types.StringValue(item)
	}
	return &out
}

func ipStrings(ips *[]types.String) []string {
	if ips == nil {
		return nil
	}
	out := make([]string, len(*ips))
	for i, ip := range *ips {
		out[i] = ip.ValueString()
	}
	return out
}

func zoneMemberships(ids ...string) *[]*AddressMapMembershipsModel {
	out := make([]*AddressMapMembershipsModel, len(ids))
	for i, id := range ids {
		out[i] = &AddressMapMembershipsModel{Identifier: types.StringValue(id), Kind: types.StringValue("zone")}
	}
	return &out
}

func membershipIDs(memberships *[]*AddressMapMembershipsModel) []string {
	if memberships == nil {
		return nil
	}
	out := make([]string, len(*memberships))
	for i, m := range *memberships {
		out[i] = m.Identifier.ValueString()
	}
	return out
}

func testState(t *testing.T, model AddressMapModel) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	diags := state.Set(ctx, &model)
	require.False(t, diags.HasError(), "%v", diags)
	return state
}

func stateModel(t *testing.T, state tfsdk.State) AddressMapModel {
	t.Helper()
	var model AddressMapModel
	diags := state.Get(context.Background(), &model)
	require.False(t, diags.HasError(), "%v", diags)
	return model
}

func readWithAPI(t *testing.T, api *fakeAddressMapAPI, prior AddressMapModel) AddressMapModel {
	t.Helper()
	_, client := api.serve()
	r := &AddressMapResource{client: client}
	state := testState(t, prior)
	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return stateModel(t, resp.State)
}

func TestImportStateReadsIPObjects(t *testing.T) {
	api := newFakeAddressMapAPI(t, []string{"192.0.2.11", "192.0.2.10"}, fakeMembership{"zone", zoneA})
	_, client := api.serve()
	r := &AddressMapResource{client: client}
	ctx := context.Background()

	resp := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: testAccountID + "/" + testMapID}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

	got := stateModel(t, resp.State)
	require.Equal(t, []string{"192.0.2.10", "192.0.2.11"}, ipStrings(got.IPs))
	require.Equal(t, []string{zoneA}, membershipIDs(got.Memberships))
}

func TestImportStateKeepsNoIPsNull(t *testing.T) {
	api := newFakeAddressMapAPI(t, nil)
	_, client := api.serve()
	r := &AddressMapResource{client: client}
	ctx := context.Background()

	resp := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: testAccountID + "/" + testMapID}, &resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	require.Nil(t, stateModel(t, resp.State).IPs)
}

func TestReadRefreshesIPs(t *testing.T) {
	prior := AddressMapModel{
		ID:        types.StringValue(testMapID),
		AccountID: types.StringValue(testAccountID),
		IPs:       stringValues("2001:DB8::1", "192.0.2.11", "192.0.2.10"),
	}

	t.Run("keeps configured order and spelling", func(t *testing.T) {
		api := newFakeAddressMapAPI(t, []string{"192.0.2.10", "192.0.2.11", "2001:db8::1"})
		got := readWithAPI(t, api, prior)
		require.Equal(t, []string{"2001:DB8::1", "192.0.2.11", "192.0.2.10"}, ipStrings(got.IPs))
	})

	t.Run("shows IPs changed outside Terraform", func(t *testing.T) {
		api := newFakeAddressMapAPI(t, []string{"192.0.2.10", "192.0.2.12"})
		got := readWithAPI(t, api, prior)
		require.Equal(t, []string{"192.0.2.10", "192.0.2.12"}, ipStrings(got.IPs))
	})
}
