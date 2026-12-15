// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_insights_configuration

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/security_center"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SecurityInsightsConfigurationResultDataSourceEnvelope struct {
	Result SecurityInsightsConfigurationDataSourceModel `json:"result,computed"`
}

type SecurityInsightsConfigurationDataSourceModel struct {
	ID           types.String `tfsdk:"id" path:"account_id,computed"`
	AccountID    types.String `tfsdk:"account_id" path:"account_id,required"`
	ScansEnabled types.Bool   `tfsdk:"scans_enabled" json:"scans_enabled,computed"`
}

func (m *SecurityInsightsConfigurationDataSourceModel) toReadParams(_ context.Context) (params security_center.StateGetParams, diags diag.Diagnostics) {
	params = security_center.StateGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}
