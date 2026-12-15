// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zone_setting

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zones"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZoneSettingResultDataSourceEnvelope struct {
	Result ZoneSettingDataSourceModel `json:"result,computed"`
}

type ZoneSettingDataSourceModel struct {
	ID            types.String                       `tfsdk:"id" path:"setting_id,computed"`
	SettingID     types.String                       `tfsdk:"setting_id" path:"setting_id,required"`
	ZoneID        types.String                       `tfsdk:"zone_id" path:"zone_id,optional"`
	Editable      types.Bool                         `tfsdk:"editable" json:"editable,computed"`
	Enabled       types.Bool                         `tfsdk:"enabled" json:"enabled,computed"`
	ModifiedOn    timetypes.RFC3339                  `tfsdk:"modified_on" json:"modified_on,computed" format:"date-time"`
	TimeRemaining types.Float64                      `tfsdk:"time_remaining" json:"time_remaining,computed"`
	Value         customfield.NormalizedDynamicValue `tfsdk:"value" json:"value,computed"`
}

func (m *ZoneSettingDataSourceModel) toReadParams(_ context.Context) (params zones.SettingGetParams, diags diag.Diagnostics) {
	params = zones.SettingGetParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}
