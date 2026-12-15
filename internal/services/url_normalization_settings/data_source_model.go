// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package url_normalization_settings

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/url_normalization"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type URLNormalizationSettingsResultDataSourceEnvelope struct {
	Result URLNormalizationSettingsDataSourceModel `json:"result,computed"`
}

type URLNormalizationSettingsDataSourceModel struct {
	ID     types.String `tfsdk:"id" path:"zone_id,computed"`
	ZoneID types.String `tfsdk:"zone_id" path:"zone_id,optional"`
	Scope  types.String `tfsdk:"scope" json:"scope,computed"`
	Type   types.String `tfsdk:"type" json:"type,computed"`
}

func (m *URLNormalizationSettingsDataSourceModel) toReadParams(_ context.Context) (params url_normalization.URLNormalizationGetParams, diags diag.Diagnostics) {
	params = url_normalization.URLNormalizationGetParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}
