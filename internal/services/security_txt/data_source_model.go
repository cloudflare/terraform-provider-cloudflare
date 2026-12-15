// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_txt

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/security_txt"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SecurityTXTResultDataSourceEnvelope struct {
	Result SecurityTXTDataSourceModel `json:"result,computed"`
}

type SecurityTXTDataSourceModel struct {
	ID                 types.String                   `tfsdk:"id" path:"zone_id,computed"`
	ZoneID             types.String                   `tfsdk:"zone_id" path:"zone_id,required"`
	Enabled            types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	Expires            timetypes.RFC3339              `tfsdk:"expires" json:"expires,computed" format:"date-time"`
	PreferredLanguages types.String                   `tfsdk:"preferred_languages" json:"preferred_languages,computed"`
	Acknowledgments    customfield.List[types.String] `tfsdk:"acknowledgments" json:"acknowledgments,computed"`
	Canonical          customfield.List[types.String] `tfsdk:"canonical" json:"canonical,computed"`
	Contact            customfield.List[types.String] `tfsdk:"contact" json:"contact,computed"`
	Encryption         customfield.List[types.String] `tfsdk:"encryption" json:"encryption,computed"`
	Hiring             customfield.List[types.String] `tfsdk:"hiring" json:"hiring,computed"`
	Policy             customfield.List[types.String] `tfsdk:"policy" json:"policy,computed"`
}

func (m *SecurityTXTDataSourceModel) toReadParams(_ context.Context) (params security_txt.SecurityTXTGetParams, diags diag.Diagnostics) {
	params = security_txt.SecurityTXTGetParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}
