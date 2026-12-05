package load_balancer_pool

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func origin(name, address string) *LoadBalancerPoolOriginsModel {
	return &LoadBalancerPoolOriginsModel{
		Name:    types.StringValue(name),
		Address: types.StringValue(address),
	}
}

func names(origins *[]*LoadBalancerPoolOriginsModel) []string {
	out := make([]string, 0, len(*origins))
	for _, o := range *origins {
		out = append(out, o.Name.ValueString())
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestReorderOriginsMatchesPlannedOrder is the core regression test: the API
// returns origins sorted ascending by name, but they must be reordered back to
// the order the user planned so Terraform sees no diff.
func TestReorderOriginsMatchesPlannedOrder(t *testing.T) {
	// User planned descending order.
	planned := &[]*LoadBalancerPoolOriginsModel{
		origin("clusterB", "192.0.2.2"),
		origin("clusterA", "192.0.2.1"),
	}
	snap := snapshotOriginOrder(planned)

	// API returns ascending-by-name order.
	apiResp := &[]*LoadBalancerPoolOriginsModel{
		origin("clusterA", "192.0.2.1"),
		origin("clusterB", "192.0.2.2"),
	}
	reorderOriginsFromSnapshot(apiResp, snap)

	want := []string{"clusterB", "clusterA"}
	if got := names(apiResp); !eq(got, want) {
		t.Fatalf("reordered origins = %v, want %v", got, want)
	}
}

// TestReorderOriginsNoSnapshotCanonicalSort verifies that with no prior order
// (e.g. import), origins fall back to a deterministic canonical sort by name.
func TestReorderOriginsNoSnapshotCanonicalSort(t *testing.T) {
	apiResp := &[]*LoadBalancerPoolOriginsModel{
		origin("clusterB", "192.0.2.2"),
		origin("clusterA", "192.0.2.1"),
	}
	reorderOriginsFromSnapshot(apiResp, nil)

	want := []string{"clusterA", "clusterB"}
	if got := names(apiResp); !eq(got, want) {
		t.Fatalf("canonical sort = %v, want %v", got, want)
	}
}

// TestReorderOriginsAddedOriginSortsAfterMatched verifies that an origin present
// in the API response but absent from the prior plan is placed after the matched
// origins, in canonical name order, rather than dropped or causing instability.
func TestReorderOriginsAddedOriginSortsAfterMatched(t *testing.T) {
	planned := &[]*LoadBalancerPoolOriginsModel{
		origin("clusterB", "192.0.2.2"),
		origin("clusterA", "192.0.2.1"),
	}
	snap := snapshotOriginOrder(planned)

	apiResp := &[]*LoadBalancerPoolOriginsModel{
		origin("clusterA", "192.0.2.1"),
		origin("clusterZ", "192.0.2.9"), // not in plan
		origin("clusterB", "192.0.2.2"),
	}
	reorderOriginsFromSnapshot(apiResp, snap)

	want := []string{"clusterB", "clusterA", "clusterZ"}
	if got := names(apiResp); !eq(got, want) {
		t.Fatalf("reordered origins = %v, want %v", got, want)
	}
}

// TestReorderOriginsSameNameDifferentAddress verifies that identity uses both
// name and address, so origins are matched precisely when names collide.
func TestReorderOriginsSameNameDifferentAddress(t *testing.T) {
	planned := &[]*LoadBalancerPoolOriginsModel{
		origin("dup", "192.0.2.9"),
		origin("dup", "192.0.2.1"),
	}
	snap := snapshotOriginOrder(planned)

	apiResp := &[]*LoadBalancerPoolOriginsModel{
		origin("dup", "192.0.2.1"),
		origin("dup", "192.0.2.9"),
	}
	reorderOriginsFromSnapshot(apiResp, snap)

	wantAddrs := []string{"192.0.2.9", "192.0.2.1"}
	got := make([]string, 0, 2)
	for _, o := range *apiResp {
		got = append(got, o.Address.ValueString())
	}
	if !eq(got, wantAddrs) {
		t.Fatalf("reordered addresses = %v, want %v", got, wantAddrs)
	}
}

// TestUnmarshalCustomRestoresOmittedZeroValues uses a GET body shaped like the
// Load Balancing API's: port and the load shedding percents are omitempty, so
// zeros are missing. Refresh must store 0, not null (GitHub #7401, #7329).
func TestUnmarshalCustomRestoresOmittedZeroValues(t *testing.T) {
	body := []byte(`{"success":true,"errors":[],"messages":[],"result":{
		"description":"","created_on":"2026-11-05T12:00:00Z","modified_on":"2026-11-05T12:01:00Z",
		"id":"17b5962d775c646f3f9725cbc7a53df4","enabled":true,"minimum_origins":1,
		"name":"example-pool","notification_email":"","check_regions":null,
		"load_shedding":{"default_policy":"random","session_policy":"hash"},
		"origins":[
			{"name":"custom-port","address":"192.0.2.3","enabled":true,"weight":1,"port":8443,"flatten_cname":true},
			{"name":"primary","address":"192.0.2.1","enabled":true,"weight":1,"flatten_cname":true}
		],
		"networks":["cloudflare"]}}`)

	env := LoadBalancerPoolResultEnvelope{}
	if err := UnmarshalCustom(body, &env); err != nil {
		t.Fatal(err)
	}

	ports := map[string]types.Int64{}
	for _, o := range *env.Result.Origins {
		ports[o.Name.ValueString()] = o.Port
	}
	if got := ports["custom-port"]; !got.Equal(types.Int64Value(8443)) {
		t.Errorf("custom-port port = %v, want 8443", got)
	}
	if got := ports["primary"]; !got.Equal(types.Int64Value(0)) {
		t.Errorf("primary port = %v, want 0", got)
	}

	ls, diags := env.Result.LoadShedding.Value(context.Background())
	if diags.HasError() || ls == nil {
		t.Fatalf("load_shedding = %v, %v", ls, diags)
	}
	if !ls.DefaultPercent.Equal(types.Float64Value(0)) {
		t.Errorf("default_percent = %v, want 0", ls.DefaultPercent)
	}
	if !ls.SessionPercent.Equal(types.Float64Value(0)) {
		t.Errorf("session_percent = %v, want 0", ls.SessionPercent)
	}
	if !ls.DefaultPolicy.Equal(types.StringValue("random")) || !ls.SessionPolicy.Equal(types.StringValue("hash")) {
		t.Errorf("policies = %v, %v, want random, hash", ls.DefaultPolicy, ls.SessionPolicy)
	}
}

// TestUnmarshalCustomLeavesOmittedLoadSheddingNull checks that a pool with no
// load shedding stays null rather than gaining an object of zeros.
func TestUnmarshalCustomLeavesOmittedLoadSheddingNull(t *testing.T) {
	body := []byte(`{"success":true,"errors":[],"messages":[],"result":{
		"id":"17b5962d775c646f3f9725cbc7a53df4","name":"example-pool",
		"origins":[{"name":"primary","address":"192.0.2.1","enabled":true,"weight":1,"flatten_cname":true}]}}`)

	env := LoadBalancerPoolResultEnvelope{}
	if err := UnmarshalCustom(body, &env); err != nil {
		t.Fatal(err)
	}
	if !env.Result.LoadShedding.IsNull() {
		t.Errorf("load_shedding = %v, want null", env.Result.LoadShedding)
	}
}

// TestOriginPortDefaultsToZero guards the generated `Default: 0` on
// origins[].port, which stale custom code once commented out.
func TestOriginPortDefaultsToZero(t *testing.T) {
	origins, ok := ResourceSchema(context.Background()).Attributes["origins"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatal("origins is not a list nested attribute")
	}
	port, ok := origins.NestedObject.Attributes["port"].(schema.Int64Attribute)
	if !ok {
		t.Fatal("origins.port is not an int64 attribute")
	}
	if port.Default == nil {
		t.Fatal("origins.port has no default, want 0")
	}
	resp := &defaults.Int64Response{}
	port.Default.DefaultInt64(context.Background(), defaults.Int64Request{}, resp)
	if !resp.PlanValue.Equal(types.Int64Value(0)) {
		t.Errorf("origins.port default = %v, want 0", resp.PlanValue)
	}
}
