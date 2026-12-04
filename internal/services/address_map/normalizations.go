// This file is intentionally NOT code-generated.

package address_map

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// GET /address_maps/{id} returns ips as objects ({"ip": ..., "created_at": ...}),
// while the resource stores plain strings. The generated decoder skips the field
// (no_refresh), so it is read here. Memberships are read here too, so Update can
// refresh them without decoding the rest of the response over the plan.
type addressMapListsEnvelope struct {
	Result struct {
		IPs []struct {
			IP string `json:"ip"`
		} `json:"ips"`
		Memberships []struct {
			Kind       string `json:"kind"`
			Identifier string `json:"identifier"`
		} `json:"memberships"`
	} `json:"result"`
}

// refreshFromState applies refreshFromResponse with the prior state as reference.
func refreshFromState(ctx context.Context, state tfsdk.State, body []byte, data *AddressMapModel) diag.Diagnostics {
	var prior AddressMapModel
	diags := state.Get(ctx, &prior)
	if diags.HasError() {
		return diags
	}
	return refreshFromResponse(body, &prior, data)
}

// refreshFromResponse sets the attributes the generated decoder can't read from a
// GET response. prior is the state or plan the response is compared against, or
// nil on import.
func refreshFromResponse(body []byte, prior, data *AddressMapModel) diag.Diagnostics {
	var diags diag.Diagnostics
	var env addressMapListsEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		diags.AddError("failed to deserialize http request", err.Error())
		return diags
	}

	remote := make([]types.String, len(env.Result.IPs))
	for i, ip := range env.Result.IPs {
		remote[i] = types.StringValue(ip.IP)
	}
	var priorIPs *[]types.String
	var priorMemberships *[]*AddressMapMembershipsModel
	if prior != nil {
		priorIPs = prior.IPs
		priorMemberships = prior.Memberships
	}
	data.IPs = keepPriorOrder(priorIPs, remote, ipKey)

	remoteMemberships := make([]*AddressMapMembershipsModel, len(env.Result.Memberships))
	for i, m := range env.Result.Memberships {
		remoteMemberships[i] = &AddressMapMembershipsModel{Kind: types.StringValue(m.Kind), Identifier: types.StringValue(m.Identifier)}
	}
	data.Memberships = keepPriorOrder(priorMemberships, remoteMemberships, membershipKey)
	return diags
}

// keepPriorOrder returns the remote items, with each one that matches a prior item
// replaced by that prior item, in the prior order. The API sorts its lists and
// canonicalizes addresses, so this keeps the configured order and spelling, such
// as "2001:DB8::1" for the API's "2001:db8::1". Remote items with no prior match
// follow in API order, and prior items missing from the API are dropped, so real
// drift still shows. An empty result stays null when the prior list was null.
func keepPriorOrder[T any](prior *[]T, remote []T, key func(T) string) *[]T {
	if len(remote) == 0 && prior == nil {
		return nil
	}
	unmatched := map[string][]int{}
	for i, item := range remote {
		k := key(item)
		unmatched[k] = append(unmatched[k], i)
	}
	used := make([]bool, len(remote))
	out := make([]T, 0, len(remote))
	if prior != nil {
		for _, item := range *prior {
			k := key(item)
			if idx := unmatched[k]; len(idx) > 0 {
				used[idx[0]] = true
				unmatched[k] = idx[1:]
				out = append(out, item)
			}
		}
	}
	for i, item := range remote {
		if !used[i] {
			out = append(out, item)
		}
	}
	return &out
}

func ipKey(ip types.String) string {
	if addr, err := netip.ParseAddr(ip.ValueString()); err == nil {
		return addr.String()
	}
	return strings.ToLower(ip.ValueString())
}

// The kind validator is case-insensitive and the API returns it lowercase.
func membershipKey(m *AddressMapMembershipsModel) string {
	if m == nil {
		return ""
	}
	return strings.ToLower(m.Kind.ValueString()) + "/" + m.Identifier.ValueString()
}
