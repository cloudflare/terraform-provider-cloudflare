// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waiting_room_settings

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/waiting_rooms"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WaitingRoomSettingsResultDataSourceEnvelope struct {
	Result WaitingRoomSettingsDataSourceModel `json:"result,computed"`
}

type WaitingRoomSettingsDataSourceModel struct {
	ID                        types.String `tfsdk:"id" path:"zone_id,computed"`
	ZoneID                    types.String `tfsdk:"zone_id" path:"zone_id,optional"`
	SearchEngineCrawlerBypass types.Bool   `tfsdk:"search_engine_crawler_bypass" json:"search_engine_crawler_bypass,computed"`
}

func (m *WaitingRoomSettingsDataSourceModel) toReadParams(_ context.Context) (params waiting_rooms.SettingGetParams, diags diag.Diagnostics) {
	params = waiting_rooms.SettingGetParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}
