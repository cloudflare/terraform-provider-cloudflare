// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_txt

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SecurityTXTResultEnvelope struct {
	Result SecurityTXTModel `json:"result"`
}

type SecurityTXTModel struct {
	ID                 types.String      `tfsdk:"id" json:"-,computed"`
	ZoneID             types.String      `tfsdk:"zone_id" path:"zone_id,required"`
	Expires            timetypes.RFC3339 `tfsdk:"expires" json:"expires,required" format:"date-time"`
	Contact            *[]types.String   `tfsdk:"contact" json:"contact,required"`
	Acknowledgments    *[]types.String   `tfsdk:"acknowledgments" json:"acknowledgments,optional"`
	Canonical          *[]types.String   `tfsdk:"canonical" json:"canonical,optional"`
	Encryption         *[]types.String   `tfsdk:"encryption" json:"encryption,optional"`
	Hiring             *[]types.String   `tfsdk:"hiring" json:"hiring,optional"`
	Policy             *[]types.String   `tfsdk:"policy" json:"policy,optional"`
	Enabled            types.Bool        `tfsdk:"enabled" json:"enabled,required"`
	PreferredLanguages types.String      `tfsdk:"preferred_languages" json:"preferred_languages,computed_optional"`
}

func (m SecurityTXTModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m SecurityTXTModel) MarshalJSONForUpdate(state SecurityTXTModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
