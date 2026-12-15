package zone_dnssec

import (
	"context"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/dns"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func disableDNSSECRecord(ctx context.Context, r *ZoneDNSSECResource, zoneID string, resp *resource.DeleteResponse) {
	var err error
	_, err = r.client.DNS.DNSSEC.Edit(
		ctx,
		dns.DNSSECEditParams{
			ZoneID: cloudflare.F(zoneID),
			Status: cloudflare.F[dns.DNSSECEditParamsStatus](dns.DNSSECEditParamsStatusDisabled),
		},
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
}

// settleTransitionalStatus keeps the configured status while the API reports
// the matching transitional status. The API reports "pending" until the DS
// record is published at the parent zone and "pending-disabled" while DNSSEC is
// being turned off. Neither value can be configured, so writing them to state
// would plan a change on every run until the transition finishes. Any other
// combination returns the API value unchanged so real drift still shows.
func settleTransitionalStatus(prior, current types.String) types.String {
	if prior.IsNull() || prior.IsUnknown() || current.IsNull() || current.IsUnknown() {
		return current
	}
	switch {
	case current.ValueString() == string(dns.DNSSECStatusPending) && strings.EqualFold(prior.ValueString(), string(dns.DNSSECStatusActive)):
		return prior
	case current.ValueString() == string(dns.DNSSECStatusPendingDisabled) && strings.EqualFold(prior.ValueString(), string(dns.DNSSECStatusDisabled)):
		return prior
	}
	return current
}
