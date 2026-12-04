// This file is intentionally NOT code-generated.

package spectrum_application

import (
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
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
	if prior.OriginDNS != nil && refreshed.OriginDNS != nil {
		refreshed.OriginDNS.Name = keepEqualFold(prior.OriginDNS.Name, refreshed.OriginDNS.Name)
		if prior.OriginDNS.Type.ValueString() == "" && !prior.OriginDNS.Type.IsNull() && refreshed.OriginDNS.Type.IsNull() {
			refreshed.OriginDNS.Type = prior.OriginDNS.Type
		} else {
			refreshed.OriginDNS.Type = keepEqualFold(prior.OriginDNS.Type, refreshed.OriginDNS.Type)
		}
	}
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
