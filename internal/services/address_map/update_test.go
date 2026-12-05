package address_map

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func addressMap(ips *[]types.String, memberships *[]*AddressMapMembershipsModel) AddressMapModel {
	return AddressMapModel{
		ID:           types.StringValue(testMapID),
		AccountID:    types.StringValue(testAccountID),
		IPs:          ips,
		Memberships:  memberships,
		Description:  types.StringValue("example BYOIP map"),
		Enabled:      types.BoolValue(true),
		CanDelete:    types.BoolValue(true),
		CanModifyIPs: types.BoolValue(true),
		CreatedAt:    timetypes.NewRFC3339ValueMust("2025-01-01T00:00:00Z"),
		ModifiedAt:   timetypes.NewRFC3339ValueMust("2025-06-01T00:00:00Z"),
	}
}

func updateWithAPI(t *testing.T, api *fakeAddressMapAPI, prior, planned AddressMapModel) (AddressMapModel, resource.UpdateResponse) {
	t.Helper()
	ctx := context.Background()
	_, client := api.serve()
	r := &AddressMapResource{client: client}
	state := testState(t, prior)
	plan := tfsdk.Plan{Schema: state.Schema, Raw: testState(t, planned).Raw}
	resp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
	return stateModel(t, resp.State), resp
}

func planChange(t *testing.T, prior, proposed AddressMapModel) *tfprotov6.PlanResourceChangeResponse {
	t.Helper()
	return planRawChange(t, testState(t, prior).Raw, testState(t, proposed).Raw)
}

func planRawChange(t *testing.T, priorRaw, proposedRaw tftypes.Value) *tfprotov6.PlanResourceChangeResponse {
	t.Helper()
	ctx := context.Background()
	typ := ResourceSchema(ctx).Type().TerraformType(ctx)
	dv := func(v tftypes.Value) *tfprotov6.DynamicValue {
		d, err := tfprotov6.NewDynamicValue(typ, v)
		require.NoError(t, err)
		return &d
	}
	resp, err := protoServer(t).PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "cloudflare_address_map",
		PriorState:       dv(priorRaw),
		ProposedNewState: dv(proposedRaw),
		Config:           dv(proposedRaw),
	})
	require.NoError(t, err)
	return resp
}

func TestPlanListChangesAreInPlace(t *testing.T) {
	prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA))

	for name, proposed := range map[string]AddressMapModel{
		"add membership":    addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA, zoneB)),
		"remove membership": addressMap(stringValues("192.0.2.10"), nil),
		"add ip":            addressMap(stringValues("192.0.2.10", "192.0.2.11"), zoneMemberships(zoneA)),
		"replace ip":        addressMap(stringValues("192.0.2.11"), zoneMemberships(zoneA)),
	} {
		t.Run(name, func(t *testing.T) {
			resp := planChange(t, prior, proposed)
			for _, d := range resp.Diagnostics {
				t.Errorf("plan diagnostic: %s: %s", d.Summary, d.Detail)
			}
			require.Empty(t, resp.RequiresReplace, "the change forces replacement of the address map")
		})
	}
}

func TestPlanRejectsIPChangeWhenIPsCantBeModified(t *testing.T) {
	prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA))
	prior.CanModifyIPs = types.BoolValue(false)

	resp := planChange(t, prior, addressMap(stringValues("192.0.2.10", "192.0.2.11"), zoneMemberships(zoneA)))
	require.Len(t, resp.Diagnostics, 1)
	require.Equal(t, tfprotov6.DiagnosticSeverityError, resp.Diagnostics[0].Severity)
	require.Contains(t, resp.Diagnostics[0].Detail, "can_modify_ips = false")

	resp = planChange(t, prior, addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA, zoneB)))
	require.Empty(t, resp.Diagnostics, "a membership change is allowed when can_modify_ips is false")

	resp = planChange(t, prior, addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA)))
	require.Empty(t, resp.Diagnostics)

	ipsPath := tftypes.NewAttributePath().WithAttributeName("ips")
	unknownIPs, err := tftypes.Transform(testState(t, prior).Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if p.Equal(ipsPath) {
			return tftypes.NewValue(v.Type(), tftypes.UnknownValue), nil
		}
		return v, nil
	})
	require.NoError(t, err)
	resp = planRawChange(t, testState(t, prior).Raw, unknownIPs)
	require.Empty(t, resp.Diagnostics, "ips unknown until apply")
}

func TestUpdateAddsAndRemovesMembersInPlace(t *testing.T) {
	api := newFakeAddressMapAPI(t, []string{"192.0.2.10"}, fakeMembership{"zone", zoneA}, fakeMembership{"zone", zoneB})
	prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA, zoneB))
	planned := addressMap(stringValues("192.0.2.11", "192.0.2.10"), zoneMemberships(zoneC, zoneB))
	planned.Description = types.StringValue("renamed")

	got, resp := updateWithAPI(t, api, prior, planned)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

	require.Equal(t, []string{
		"PATCH " + testMapPath,
		"PUT " + testMapPath + "/ips/192.0.2.11",
		"PUT " + testMapPath + "/zones/" + zoneC,
		"DELETE " + testMapPath + "/zones/" + zoneA,
		"GET " + testMapPath,
	}, api.requests)
	require.Equal(t, []string{`{"description":"renamed"}`}, api.patchBodies)

	require.Equal(t, testMapID, got.ID.ValueString())
	require.Equal(t, []string{"192.0.2.11", "192.0.2.10"}, ipStrings(got.IPs))
	require.Equal(t, []string{zoneC, zoneB}, membershipIDs(got.Memberships))
	require.Equal(t, "renamed", got.Description.ValueString())
}

func TestUpdateOrdersCallsForAPIConstraints(t *testing.T) {
	t.Run("adds IPs before the first membership", func(t *testing.T) {
		api := newFakeAddressMapAPI(t, nil)
		got, resp := updateWithAPI(t, api, addressMap(nil, nil), addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA)))
		require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
		require.Equal(t, []string{
			"PUT " + testMapPath + "/ips/192.0.2.10",
			"PUT " + testMapPath + "/zones/" + zoneA,
			"GET " + testMapPath,
		}, api.requests)
		require.Equal(t, []string{"192.0.2.10"}, ipStrings(got.IPs))
		require.Equal(t, []string{zoneA}, membershipIDs(got.Memberships))
	})

	t.Run("removes memberships before the last IP", func(t *testing.T) {
		api := newFakeAddressMapAPI(t, []string{"192.0.2.10"}, fakeMembership{"zone", zoneA}, fakeMembership{"account", testAccountID})
		prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA))
		*prior.Memberships = append(*prior.Memberships, &AddressMapMembershipsModel{Identifier: types.StringValue(testAccountID), Kind: types.StringValue("account")})
		got, resp := updateWithAPI(t, api, prior, addressMap(nil, nil))
		require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
		require.Equal(t, []string{
			"DELETE " + testMapPath + "/zones/" + zoneA,
			"DELETE " + testMapPath + "/accounts/" + testAccountID,
			"DELETE " + testMapPath + "/ips/192.0.2.10",
			"GET " + testMapPath,
		}, api.requests)
		require.Nil(t, got.IPs)
		require.Nil(t, got.Memberships)
	})
}

func TestUpdateToleratesChangesAlreadyMade(t *testing.T) {
	// The state is stale: 192.0.2.11 is already on the map and zone A is already gone.
	api := newFakeAddressMapAPI(t, []string{"192.0.2.10", "192.0.2.11"}, fakeMembership{"zone", zoneB})
	prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA, zoneB))
	planned := addressMap(stringValues("192.0.2.10", "192.0.2.11"), zoneMemberships(zoneB))

	got, resp := updateWithAPI(t, api, prior, planned)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	require.Equal(t, []string{"192.0.2.10", "192.0.2.11"}, ipStrings(got.IPs))
	require.Equal(t, []string{zoneB}, membershipIDs(got.Memberships))
}

func TestUpdateRecordsPartialChangesOnFailure(t *testing.T) {
	api := newFakeAddressMapAPI(t, []string{"192.0.2.10"}, fakeMembership{"zone", zoneA})
	api.forbidden = "PUT " + testMapPath + "/zones/" + zoneC
	prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA))
	planned := addressMap(stringValues("192.0.2.10", "192.0.2.11"), zoneMemberships(zoneA, zoneC))
	planned.Description = types.StringValue("renamed")

	got, resp := updateWithAPI(t, api, prior, planned)
	require.True(t, resp.Diagnostics.HasError())
	require.Equal(t, "renamed", got.Description.ValueString())
	require.Equal(t, []string{"192.0.2.10", "192.0.2.11"}, ipStrings(got.IPs))
	require.Equal(t, []string{zoneA}, membershipIDs(got.Memberships))
}

func TestUpdateWithoutChangesMakesNoWrites(t *testing.T) {
	api := newFakeAddressMapAPI(t, []string{"192.0.2.10"}, fakeMembership{"zone", zoneA})
	prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA))
	planned := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneA))

	_, resp := updateWithAPI(t, api, prior, planned)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	require.Equal(t, []string{"GET " + testMapPath}, api.requests)
}

func TestReadKeepsMembershipOrder(t *testing.T) {
	api := newFakeAddressMapAPI(t, []string{"192.0.2.10"}, fakeMembership{"zone", zoneA}, fakeMembership{"zone", zoneB})
	prior := addressMap(stringValues("192.0.2.10"), zoneMemberships(zoneB, zoneA))
	(*prior.Memberships)[1].Kind = types.StringValue("Zone")

	got := readWithAPI(t, api, prior)
	require.Equal(t, []string{zoneB, zoneA}, membershipIDs(got.Memberships))
	require.Equal(t, "Zone", (*got.Memberships)[1].Kind.ValueString())
}
