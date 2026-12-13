// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_insights_configuration

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SecurityInsightsConfigurationResultEnvelope struct {
	Result SecurityInsightsConfigurationModel `json:"result"`
}

type SecurityInsightsConfigurationModel struct {
	ID           types.String `tfsdk:"id" json:"-,computed"`
	AccountID    types.String `tfsdk:"account_id" path:"account_id,required"`
	ScansEnabled types.Bool   `tfsdk:"scans_enabled" json:"scans_enabled,required"`
}

func (m SecurityInsightsConfigurationModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m SecurityInsightsConfigurationModel) MarshalJSONForUpdate(state SecurityInsightsConfigurationModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
