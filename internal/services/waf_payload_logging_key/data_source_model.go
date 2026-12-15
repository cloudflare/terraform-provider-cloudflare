// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waf_payload_logging_key

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/firewall"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WAFPayloadLoggingKeyResultDataSourceEnvelope struct {
	Result WAFPayloadLoggingKeyDataSourceModel `json:"result,computed"`
}

type WAFPayloadLoggingKeyDataSourceModel struct {
	AccountID types.String `tfsdk:"account_id" path:"account_id,optional"`
	ZoneID    types.String `tfsdk:"zone_id" path:"zone_id,optional"`
	PublicKey types.String `tfsdk:"public_key" json:"public_key,computed"`
}

func (m *WAFPayloadLoggingKeyDataSourceModel) toReadParams(_ context.Context) (params firewall.PayloadLoggingGetParams, diags diag.Diagnostics) {
	params = firewall.PayloadLoggingGetParams{}

	if !m.AccountID.IsNull() {
		params.AccountID = cloudflare.F(m.AccountID.ValueString())
	} else {
		params.ZoneID = cloudflare.F(m.ZoneID.ValueString())
	}

	return
}
