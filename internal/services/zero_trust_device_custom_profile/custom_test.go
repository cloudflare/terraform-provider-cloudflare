package zero_trust_device_custom_profile

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNormalizeSplitTunnelList_ResolvesUnknownToNull(t *testing.T) {
	ctx := context.Background()

	// Build a plan list with one entry where host and description are unknown
	// (simulates user setting only address).
	planEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Description: types.StringUnknown(),
			Host:        types.StringUnknown(),
		},
	}
	planList := customfield.NewObjectListMust(ctx, planEntries)

	// State list is empty (new element, no prior state).
	stateList := customfield.NullObjectList[ZeroTrustDeviceCustomProfileExcludeModel](ctx)

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if result.IsNull() || result.IsUnknown() {
		t.Fatal("expected non-null, non-unknown result")
	}

	elements := result.Elements()
	if len(elements) != 1 {
		t.Fatalf("expected 1 element, got %d", len(elements))
	}

	// Extract the normalized entry.
	var entries []ZeroTrustDeviceCustomProfileExcludeModel
	diags = result.ElementsAs(ctx, &entries, false)
	if diags.HasError() {
		t.Fatalf("failed to extract entries: %v", diags)
	}

	entry := entries[0]
	if entry.Address.ValueString() != "10.0.0.0/8" {
		t.Errorf("expected address '10.0.0.0/8', got '%s'", entry.Address.ValueString())
	}
	if !entry.Host.IsNull() {
		t.Errorf("expected host to be null, got '%s' (unknown=%v)", entry.Host.ValueString(), entry.Host.IsUnknown())
	}
	if !entry.Description.IsNull() {
		t.Errorf("expected description to be null, got '%s' (unknown=%v)", entry.Description.ValueString(), entry.Description.IsUnknown())
	}
}

func TestNormalizeSplitTunnelList_PreservesStateForExistingEntries(t *testing.T) {
	ctx := context.Background()

	// Plan has an existing entry with unknown host (user only set address).
	planEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Description: types.StringUnknown(),
			Host:        types.StringUnknown(),
		},
	}
	planList := customfield.NewObjectListMust(ctx, planEntries)

	// State has the same entry with null host and description (from API response).
	stateEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Description: types.StringNull(),
			Host:        types.StringNull(),
		},
	}
	stateList := customfield.NewObjectListMust(ctx, stateEntries)

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	var entries []ZeroTrustDeviceCustomProfileExcludeModel
	diags = result.ElementsAs(ctx, &entries, false)
	if diags.HasError() {
		t.Fatalf("failed to extract entries: %v", diags)
	}

	entry := entries[0]
	if entry.Address.ValueString() != "10.0.0.0/8" {
		t.Errorf("expected address '10.0.0.0/8', got '%s'", entry.Address.ValueString())
	}
	if !entry.Host.IsNull() {
		t.Errorf("expected host to be null (from state), got unknown=%v value='%s'", entry.Host.IsUnknown(), entry.Host.ValueString())
	}
	if !entry.Description.IsNull() {
		t.Errorf("expected description to be null (from state), got unknown=%v value='%s'", entry.Description.IsUnknown(), entry.Description.ValueString())
	}
}

func TestNormalizeSplitTunnelList_MixedNewAndExistingEntries(t *testing.T) {
	ctx := context.Background()

	// Plan: existing entry + new entry.
	planEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Description: types.StringUnknown(),
			Host:        types.StringUnknown(),
		},
		{
			Address:     types.StringUnknown(),
			Description: types.StringValue("Company domain"),
			Host:        types.StringValue("*.example.com"),
		},
	}
	planList := customfield.NewObjectListMust(ctx, planEntries)

	// State only has 1 entry.
	stateEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Description: types.StringNull(),
			Host:        types.StringNull(),
		},
	}
	stateList := customfield.NewObjectListMust(ctx, stateEntries)

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	var entries []ZeroTrustDeviceCustomProfileExcludeModel
	diags = result.ElementsAs(ctx, &entries, false)
	if diags.HasError() {
		t.Fatalf("failed to extract entries: %v", diags)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// Entry 0: same address as the state entry, unknown fields resolved from it (null).
	if !entries[0].Host.IsNull() {
		t.Errorf("entry[0].host: expected null, got unknown=%v value='%s'", entries[0].Host.IsUnknown(), entries[0].Host.ValueString())
	}
	if !entries[0].Description.IsNull() {
		t.Errorf("entry[0].description: expected null, got unknown=%v", entries[0].Description.IsUnknown())
	}

	// Entry 1: new, unknown address resolved to null (no state entry with its host).
	if !entries[1].Address.IsNull() {
		t.Errorf("entry[1].address: expected null, got unknown=%v value='%s'", entries[1].Address.IsUnknown(), entries[1].Address.ValueString())
	}
	if entries[1].Host.ValueString() != "*.example.com" {
		t.Errorf("entry[1].host: expected '*.example.com', got '%s'", entries[1].Host.ValueString())
	}
	if entries[1].Description.ValueString() != "Company domain" {
		t.Errorf("entry[1].description: expected 'Company domain', got '%s'", entries[1].Description.ValueString())
	}
}

func TestNormalizeSplitTunnelList_NullAndUnknownListsPassThrough(t *testing.T) {
	ctx := context.Background()

	nullList := customfield.NullObjectList[ZeroTrustDeviceCustomProfileExcludeModel](ctx)
	unknownList := customfield.UnknownObjectList[ZeroTrustDeviceCustomProfileExcludeModel](ctx)
	emptyState := customfield.NullObjectList[ZeroTrustDeviceCustomProfileExcludeModel](ctx)

	result, diags := normalizeSplitTunnelList(ctx, nullList, emptyState)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !result.IsNull() {
		t.Error("expected null list to pass through")
	}

	result, diags = normalizeSplitTunnelList(ctx, unknownList, emptyState)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !result.IsUnknown() {
		t.Error("expected unknown list to pass through")
	}
}

// TestNormalizeSplitTunnelList_HostEntryDoesNotInheritAddressFromState reproduces
// GH-7307: when a host entry is inserted before existing address entries, plan[i]
// has host=known and address=unknown while state[i] is the displaced address entry.
// The code must NOT inherit the state address into the host entry — that would
// send both fields to the API, triggering error 2049 ("host and Address both cannot
// be present").
func TestNormalizeSplitTunnelList_HostEntryDoesNotInheritAddressFromState(t *testing.T) {
	ctx := context.Background()

	// Plan: host entry prepended in front of an existing address entry.
	// plan[0] = new host entry — address is unknown (optional+computed, not set by user).
	// plan[1] = existing address entry — host is unknown.
	planEntries := []ZeroTrustDeviceCustomProfileIncludeModel{
		{
			Host:        types.StringValue("example.com"),
			Address:     types.StringUnknown(),
			Description: types.StringValue("Example host"),
		},
		{
			Address:     types.StringValue("172.64.128.0/20"),
			Host:        types.StringUnknown(),
			Description: types.StringValue("Gateway initial resolved IPs"),
		},
	}
	planList := customfield.NewObjectListMust(ctx, planEntries)

	// State: before the edit, only the address entry existed at index 0.
	stateEntries := []ZeroTrustDeviceCustomProfileIncludeModel{
		{
			Address:     types.StringValue("172.64.128.0/20"),
			Host:        types.StringNull(),
			Description: types.StringValue("Gateway initial resolved IPs"),
		},
	}
	stateList := customfield.NewObjectListMust(ctx, stateEntries)

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	var entries []ZeroTrustDeviceCustomProfileIncludeModel
	diags = result.ElementsAs(ctx, &entries, false)
	if diags.HasError() {
		t.Fatalf("failed to extract entries: %v", diags)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// entries[0] is the new host entry. address must be null — NOT inherited from
	// the displaced state[0] address entry, because host is already set.
	e0 := entries[0]
	if e0.Host.ValueString() != "example.com" {
		t.Errorf("entries[0].host: expected 'example.com', got %q", e0.Host.ValueString())
	}
	if !e0.Address.IsNull() {
		t.Errorf("entries[0].address: expected null (host is set — must not inherit state address), got unknown=%v value=%q",
			e0.Address.IsUnknown(), e0.Address.ValueString())
	}

	// entries[1] is the existing address entry. host must be null (from state or
	// null fallback — either is correct since state[1] doesn't exist).
	e1 := entries[1]
	if e1.Address.ValueString() != "172.64.128.0/20" {
		t.Errorf("entries[1].address: expected '172.64.128.0/20', got %q", e1.Address.ValueString())
	}
	if !e1.Host.IsNull() {
		t.Errorf("entries[1].host: expected null, got unknown=%v value=%q", e1.Host.IsUnknown(), e1.Host.ValueString())
	}
}

// TestNormalizeSplitTunnelList_AddressEntryDoesNotInheritHostFromState is the
// symmetric case: an address entry inserted before an existing host entry must
// not inherit the displaced host value.
func TestNormalizeSplitTunnelList_AddressEntryDoesNotInheritHostFromState(t *testing.T) {
	ctx := context.Background()

	// Plan: address entry prepended in front of an existing host entry.
	planEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Host:        types.StringUnknown(),
			Description: types.StringValue("Corporate network"),
		},
		{
			Host:        types.StringValue("example.com"),
			Address:     types.StringUnknown(),
			Description: types.StringValue("Corporate app"),
		},
	}
	planList := customfield.NewObjectListMust(ctx, planEntries)

	// State: before the edit, only the host entry existed at index 0.
	stateEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Host:        types.StringValue("example.com"),
			Address:     types.StringNull(),
			Description: types.StringValue("Corporate app"),
		},
	}
	stateList := customfield.NewObjectListMust(ctx, stateEntries)

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	var entries []ZeroTrustDeviceCustomProfileExcludeModel
	diags = result.ElementsAs(ctx, &entries, false)
	if diags.HasError() {
		t.Fatalf("failed to extract entries: %v", diags)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// entries[0] is the new address entry. host must be null — NOT inherited from
	// the displaced state[0] host entry.
	e0 := entries[0]
	if e0.Address.ValueString() != "10.0.0.0/8" {
		t.Errorf("entries[0].address: expected '10.0.0.0/8', got %q", e0.Address.ValueString())
	}
	if !e0.Host.IsNull() {
		t.Errorf("entries[0].host: expected null (address is set — must not inherit state host), got unknown=%v value=%q",
			e0.Host.IsUnknown(), e0.Host.ValueString())
	}

	// entries[1] is the existing host entry.
	e1 := entries[1]
	if e1.Host.ValueString() != "example.com" {
		t.Errorf("entries[1].host: expected 'example.com', got %q", e1.Host.ValueString())
	}
	if !e1.Address.IsNull() {
		t.Errorf("entries[1].address: expected null, got unknown=%v value=%q", e1.Address.IsUnknown(), e1.Address.ValueString())
	}
}

// GH-7388: inserting an entry must not shift descriptions onto the wrong
// entries. Unknown descriptions are resolved from the state entry with the same
// address or host, not from the state entry at the same index.
func TestNormalizeSplitTunnelList_InsertedEntryDoesNotTakeDisplacedDescription(t *testing.T) {
	ctx := context.Background()

	stateList := customfield.NewObjectListMust(ctx, []ZeroTrustDeviceCustomProfileIncludeModel{
		{
			Host:        types.StringValue("example.com"),
			Address:     types.StringNull(),
			Description: types.StringValue("host entry"),
		},
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Host:        types.StringNull(),
			Description: types.StringValue("first"),
		},
	})

	// A new address entry is inserted at the front; descriptions are not in config.
	planList := customfield.NewObjectListMust(ctx, []ZeroTrustDeviceCustomProfileIncludeModel{
		{
			Address:     types.StringValue("192.168.0.0/16"),
			Host:        types.StringUnknown(),
			Description: types.StringUnknown(),
		},
		{
			Host:        types.StringValue("example.com"),
			Address:     types.StringUnknown(),
			Description: types.StringUnknown(),
		},
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Host:        types.StringUnknown(),
			Description: types.StringUnknown(),
		},
	})

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	var entries []ZeroTrustDeviceCustomProfileIncludeModel
	if diags := result.ElementsAs(ctx, &entries, false); diags.HasError() {
		t.Fatalf("failed to extract entries: %v", diags)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}

	if !entries[0].Description.IsNull() {
		t.Errorf("entries[0] (new 192.168.0.0/16): description must be null, got unknown=%v value=%q",
			entries[0].Description.IsUnknown(), entries[0].Description.ValueString())
	}
	if !entries[0].Host.IsNull() {
		t.Errorf("entries[0].host: expected null, got %s", entries[0].Host)
	}
	if got := entries[1].Description; !got.Equal(types.StringValue("host entry")) {
		t.Errorf("entries[1] (example.com): description = %s, want \"host entry\"", got)
	}
	if !entries[1].Address.IsNull() {
		t.Errorf("entries[1].address: expected null, got %s", entries[1].Address)
	}
	if got := entries[2].Description; !got.Equal(types.StringValue("first")) {
		t.Errorf("entries[2] (10.0.0.0/8): description = %s, want \"first\"", got)
	}
	if !entries[2].Host.IsNull() {
		t.Errorf("entries[2].host: expected null, got %s", entries[2].Host)
	}
}

// An entry whose address changed in place is a different entry: it must not
// keep the old entry's description.
func TestNormalizeSplitTunnelList_ChangedAddressDoesNotKeepDescription(t *testing.T) {
	ctx := context.Background()

	stateList := customfield.NewObjectListMust(ctx, []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Host:        types.StringNull(),
			Description: types.StringValue("first"),
		},
	})
	planList := customfield.NewObjectListMust(ctx, []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("172.16.0.0/12"),
			Host:        types.StringUnknown(),
			Description: types.StringUnknown(),
		},
	})

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	var entries []ZeroTrustDeviceCustomProfileExcludeModel
	if diags := result.ElementsAs(ctx, &entries, false); diags.HasError() {
		t.Fatalf("failed to extract entries: %v", diags)
	}
	if !entries[0].Description.IsNull() {
		t.Errorf("description must be null for a changed address, got unknown=%v value=%q",
			entries[0].Description.IsUnknown(), entries[0].Description.ValueString())
	}
}

func TestNormalizeSplitTunnelList_NoChangeWhenAllKnown(t *testing.T) {
	ctx := context.Background()

	// All attributes are known -- nothing to normalize.
	planEntries := []ZeroTrustDeviceCustomProfileExcludeModel{
		{
			Address:     types.StringValue("10.0.0.0/8"),
			Description: types.StringValue("desc"),
			Host:        types.StringNull(),
		},
	}
	planList := customfield.NewObjectListMust(ctx, planEntries)
	stateList := customfield.NullObjectList[ZeroTrustDeviceCustomProfileExcludeModel](ctx)

	result, diags := normalizeSplitTunnelList(ctx, planList, stateList)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	// Should return the original list unchanged.
	if !result.Equal(planList) {
		t.Error("expected unchanged list when all attributes are known")
	}
}

// A dashboard view response from GET /accounts/{account_id}/devices/policy/{policy_id}.
const customProfileResponse = `{"result":{"policy_id":"f174e90a-fafe-4643-bbbc-4a0ed4fc8415","name":"some name","description":"","default":false,"enabled":true,"match":"identity.email == \"test@example.com\"","precedence":101,"profile_type":"warp","allow_mode_switch":false,"allow_updates":false,"allowed_to_leave":false,"auto_connect":0,"captive_portal":180,"disable_auto_fallback":true,"service_mode_v2":{"mode":"warp"},"gateway_unique_id":"0da42c8d2132a9ddaf714f9e7c920711","support_url":"","switch_locked":false,"exclude":[{"address":"10.0.0.0/8","description":"RFC 1918"}],"exclude_office_ips":true,"fallback_domains":[{"suffix":"intranet"}],"dns_search_suffixes":[{"suffix":"corp.example.com"}],"register_interface_ip_with_dns":true,"sccm_vpn_boundary_support":false,"enable_netbt":false,"uninstall_protection":false,"enable_device_credential_authentication":false,"tunnel_protocol":"wireguard"},"success":true,"errors":[],"messages":[]}`

// gateway_unique_id is the account ID, and no write changes it, so a plan
// must keep it from state instead of showing "(known after apply)" (GH-7456).
func TestModifyPlanKeepsGatewayUniqueIDFromState(t *testing.T) {
	ctx := context.Background()
	s := ResourceSchema(ctx)

	env := ZeroTrustDeviceCustomProfileResultEnvelope{}
	if err := apijson.Unmarshal([]byte(customProfileResponse), &env); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	stateModel := env.Result
	stateModel.AccountID = types.StringValue("0da42c8d2132a9ddaf714f9e7c920711")
	stateModel.ID = stateModel.PolicyID

	// The framework marks every computed attribute unknown once anything in
	// the plan differs from state.
	planModel := stateModel
	planModel.CaptivePortal = types.Float64Value(300)
	planModel.GatewayUniqueID = types.StringUnknown()

	state := tfsdk.State{Schema: s}
	if diags := state.Set(ctx, &stateModel); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(ctx, &planModel); diags.HasError() {
		t.Fatalf("set plan: %v", diags)
	}

	resp := &resource.ModifyPlanResponse{Plan: plan}
	(&ZeroTrustDeviceCustomProfileResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: s, Raw: plan.Raw},
		Plan:   plan,
		State:  state,
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan: %v", resp.Diagnostics)
	}

	var got types.String
	if diags := resp.Plan.GetAttribute(ctx, path.Root("gateway_unique_id"), &got); diags.HasError() {
		t.Fatalf("get gateway_unique_id: %v", diags)
	}
	if got.IsUnknown() || got.ValueString() != "0da42c8d2132a9ddaf714f9e7c920711" {
		t.Fatalf("gateway_unique_id = %s, want the state value", got)
	}
}
