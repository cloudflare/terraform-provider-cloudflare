// This file is intentionally NOT code-generated.

package spectrum_application

import (
	"context"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// copyPriorForRead copies the attributes normalizeRead compares, so decoding
// the response into the same model cannot change them.
func copyPriorForRead(m *SpectrumApplicationModel) SpectrumApplicationModel {
	c := *m
	if m.DNS != nil {
		dns := *m.DNS
		c.DNS = &dns
	}
	if m.OriginDNS != nil {
		originDNS := *m.OriginDNS
		c.OriginDNS = &originDNS
	}
	return c
}

// normalizeRead adjusts a fully decoded Read response to match how the API
// shapes it (pa-config-service models/app/app_config.go and store.go).
//
// The API lowercases protocol and dns.name, uppercases dns.type and
// origin_dns.type, and omits an empty origin_dns.type. A value that differs
// from the prior state only in that way keeps the prior spelling.
//
// The API omits origin_dns and origin_port when the app has no DNS origin.
// apijson decodes a missing key into an existing pointer as an object of nulls,
// so those become null here.
func normalizeRead(prior SpectrumApplicationModel, refreshed *SpectrumApplicationModel) {
	if o := refreshed.OriginDNS; o != nil && o.Name.IsNull() && o.TTL.IsNull() && o.Type.IsNull() {
		refreshed.OriginDNS = nil
	}
	if !refreshed.OriginPort.IsNull() && refreshed.OriginPort.IsUnderlyingValueNull() {
		refreshed.OriginPort = customfield.RawNormalizedDynamicValue(types.DynamicNull())
	}

	refreshed.Protocol = keepEqualFold(prior.Protocol, refreshed.Protocol)
	if prior.DNS != nil && refreshed.DNS != nil {
		refreshed.DNS.Name = keepEqualFold(prior.DNS.Name, refreshed.DNS.Name)
		refreshed.DNS.Type = keepEqualFold(prior.DNS.Type, refreshed.DNS.Type)
	}
	refreshed.EdgeIPs = keepEdgeIPsOrder(prior.EdgeIPs, refreshed.EdgeIPs)
	if prior.OriginDNS != nil && refreshed.OriginDNS != nil {
		refreshed.OriginDNS.Name = keepEqualFold(prior.OriginDNS.Name, refreshed.OriginDNS.Name)
		if prior.OriginDNS.Type.ValueString() == "" && !prior.OriginDNS.Type.IsNull() && refreshed.OriginDNS.Type.IsNull() {
			refreshed.OriginDNS.Type = prior.OriginDNS.Type
		} else {
			refreshed.OriginDNS.Type = keepEqualFold(prior.OriginDNS.Type, refreshed.OriginDNS.Type)
		}
	}
}

// edge_ips.connectivity and edge_ips.type are Computed with UseStateForUnknown
// in schema.go (custom edit, which can be dropped once the OpenAPI spec marks
// both as computed_optional). Read refreshes edge_ips from the API, so when
// edge_ips or one of its fields is not configured Terraform must keep the
// refreshed value instead of proposing null, or every plan after a refresh is
// an update.

// keepEdgeIPsOrder keeps the prior order of edge_ips.ips when the API returns
// the same IPs in another order. pa-config-service compares static edge IPs as
// a set and does not keep the request order.
func keepEdgeIPsOrder(prior, refreshed customfield.NestedObject[SpectrumApplicationEdgeIPsModel]) customfield.NestedObject[SpectrumApplicationEdgeIPsModel] {
	ctx := context.Background()
	if prior.IsNull() || prior.IsUnknown() || refreshed.IsNull() || refreshed.IsUnknown() {
		return refreshed
	}
	p, d := prior.Value(ctx)
	if d.HasError() || p == nil || p.IPs.IsNullOrUnknown() {
		return refreshed
	}
	r, d := refreshed.Value(ctx)
	if d.HasError() || r == nil || r.IPs.IsUnknown() {
		return refreshed
	}
	// The API omits ips for dynamic edge IPs, so a configured ips = [] would
	// refresh to null and plan an update on every run.
	if r.IPs.IsNull() {
		if len(p.IPs.Elements()) == 0 {
			r.IPs = p.IPs
			return customfield.NewObjectMust(ctx, r)
		}
		return refreshed
	}
	pIPs, rIPs := p.IPs.Elements(), r.IPs.Elements()
	if len(pIPs) != len(rIPs) || p.IPs.Equal(r.IPs) {
		return refreshed
	}
	count := make(map[string]int, len(pIPs))
	for _, ip := range pIPs {
		count[ip.String()]++
	}
	for _, ip := range rIPs {
		if count[ip.String()] == 0 {
			return refreshed
		}
		count[ip.String()]--
	}
	r.IPs = p.IPs
	return customfield.NewObjectMust(ctx, r)
}

func keepEqualFold(prior, refreshed types.String) types.String {
	if prior.IsNull() || prior.IsUnknown() || refreshed.IsNull() || refreshed.IsUnknown() {
		return refreshed
	}
	if strings.EqualFold(prior.ValueString(), refreshed.ValueString()) {
		return prior
	}
	return refreshed
}

// nullConnectivityForStaticEdgeIPs plans a null edge_ips.connectivity when it
// is not configured and edge_ips.type is "static". connectivity only applies
// to dynamic edge IPs, and as a computed attribute its prior value would
// otherwise carry over when an application changes from dynamic to static.
func nullConnectivityForStaticEdgeIPs() planmodifier.String {
	return nullConnectivityForStatic{}
}

type nullConnectivityForStatic struct{}

func (nullConnectivityForStatic) Description(context.Context) string {
	return "Plans null connectivity for static edge IPs when connectivity is not configured."
}

func (m nullConnectivityForStatic) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (nullConnectivityForStatic) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	var edgeType types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, req.Path.ParentPath().AtName("type"), &edgeType)...)
	if strings.EqualFold(edgeType.ValueString(), "static") {
		resp.PlanValue = types.StringNull()
	}
}
