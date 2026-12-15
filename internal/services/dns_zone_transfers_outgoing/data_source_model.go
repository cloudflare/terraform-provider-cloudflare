// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dns_zone_transfers_outgoing

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/dns"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type DNSZoneTransfersOutgoingResultDataSourceEnvelope struct {
	Result DNSZoneTransfersOutgoingDataSourceModel `json:"result,computed"`
}

type DNSZoneTransfersOutgoingDataSourceModel struct {
	ID                  types.String                  `tfsdk:"id" path:"zone_id,computed"`
	ZoneID              types.String                  `tfsdk:"zone_id" path:"zone_id,optional"`
	CheckedTime         types.String                  `tfsdk:"checked_time" json:"checked_time,computed"`
	CreatedTime         types.String                  `tfsdk:"created_time" json:"created_time,computed"`
	LastTransferredTime types.String                  `tfsdk:"last_transferred_time" json:"last_transferred_time,computed"`
	Name                types.String                  `tfsdk:"name" json:"name,computed"`
	SOASerial           types.Float64                 `tfsdk:"soa_serial" json:"soa_serial,computed"`
	Peers               customfield.Set[types.String] `tfsdk:"peers" json:"peers,computed"`
}

func (m *DNSZoneTransfersOutgoingDataSourceModel) toReadParams(_ context.Context) (params dns.ZoneTransferOutgoingGetParams, diags diag.Diagnostics) {
	params = dns.ZoneTransferOutgoingGetParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}
