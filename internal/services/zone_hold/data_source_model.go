// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zone_hold

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zones"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZoneHoldResultDataSourceEnvelope struct {
	Result ZoneHoldDataSourceModel `json:"result,computed"`
}

type ZoneHoldDataSourceModel struct {
	ID                types.String `tfsdk:"id" path:"zone_id,computed"`
	ZoneID            types.String `tfsdk:"zone_id" path:"zone_id,optional"`
	Hold              types.Bool   `tfsdk:"hold" json:"hold,computed"`
	HoldAfter         types.String `tfsdk:"hold_after" json:"hold_after,computed"`
	IncludeSubdomains types.Bool   `tfsdk:"include_subdomains" json:"include_subdomains,computed"`
}

func (m *ZoneHoldDataSourceModel) toReadParams(_ context.Context) (params zones.HoldGetParams, diags diag.Diagnostics) {
	params = zones.HoldGetParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}
