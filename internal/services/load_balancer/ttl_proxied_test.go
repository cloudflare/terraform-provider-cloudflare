package load_balancer

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func proxiedLB(ttl types.Float64) LoadBalancerModel {
	return LoadBalancerModel{
		ID:           types.StringValue("x"),
		ZoneID:       types.StringValue("z"),
		FallbackPool: types.StringValue("p"),
		Name:         types.StringValue("lb"),
		Proxied:      types.BoolValue(true),
		TTL:          ttl,
	}
}

func payloadTTL(t *testing.T, body []byte) (any, bool) {
	t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err != nil {
		t.Fatal(err)
	}
	v, ok := obj["ttl"]
	return v, ok
}

func TestMarshalJSONForUpdateClearsProxiedZeroTTL(t *testing.T) {
	state := proxiedLB(types.Float64Value(0))
	plan := state

	body, err := plan.MarshalJSONForUpdate(state)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := payloadTTL(t, body)
	if v != nil {
		t.Fatalf("proxied update should send an unset ttl, got %v in %s", v, body)
	}
}

func TestMarshalJSONForUpdateKeepsExplicitTTL(t *testing.T) {
	state := proxiedLB(types.Float64Value(0))
	plan := proxiedLB(types.Float64Value(30))

	body, err := plan.MarshalJSONForUpdate(state)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := payloadTTL(t, body)
	if v != float64(30) {
		t.Fatalf("explicit ttl should be kept, got %v in %s", v, body)
	}
}

func TestMarshalJSONClearsProxiedZeroTTL(t *testing.T) {
	lb := proxiedLB(types.Float64Value(0))

	body, err := lb.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	v, _ := payloadTTL(t, body)
	if v != nil {
		t.Fatalf("proxied create should send an unset ttl, got %v in %s", v, body)
	}
}

func TestMarshalJSONKeepsUnproxiedTTL(t *testing.T) {
	lb := proxiedLB(types.Float64Value(0))
	lb.Proxied = types.BoolValue(false)

	body, err := lb.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	v, _ := payloadTTL(t, body)
	if v != float64(0) {
		t.Fatalf("unproxied ttl should be kept, got %v in %s", v, body)
	}
}
