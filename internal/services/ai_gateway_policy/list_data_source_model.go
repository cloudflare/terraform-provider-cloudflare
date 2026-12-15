// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway_policy

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/ai_gateway"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AIGatewayPoliciesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[AIGatewayPoliciesResultDataSourceModel] `json:"result,computed"`
}

type AIGatewayPoliciesDataSourceModel struct {
	AccountID types.String                                                         `tfsdk:"account_id" path:"account_id,required"`
	GatewayID types.String                                                         `tfsdk:"gateway_id" path:"gateway_id,required"`
	MaxItems  types.Int64                                                          `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[AIGatewayPoliciesResultDataSourceModel] `tfsdk:"result"`
}

func (m *AIGatewayPoliciesDataSourceModel) toListParams(_ context.Context) (params ai_gateway.PolicyListParams, diags diag.Diagnostics) {
	params = ai_gateway.PolicyListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

type AIGatewayPoliciesResultDataSourceModel struct {
	ID         types.String                                                       `tfsdk:"id" json:"id,computed"`
	Action     customfield.NestedObject[AIGatewayPoliciesActionDataSourceModel]   `tfsdk:"action" json:"action,computed"`
	Actor      types.String                                                       `tfsdk:"actor" json:"actor,computed"`
	Condition  types.String                                                       `tfsdk:"condition" json:"condition,computed"`
	CreatedAt  timetypes.RFC3339                                                  `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Enabled    types.Bool                                                         `tfsdk:"enabled" json:"enabled,computed"`
	ModifiedAt timetypes.RFC3339                                                  `tfsdk:"modified_at" json:"modified_at,computed" format:"date-time"`
	Name       types.String                                                       `tfsdk:"name" json:"name,computed"`
	Resource   customfield.NestedObject[AIGatewayPoliciesResourceDataSourceModel] `tfsdk:"resource" json:"resource,computed"`
}

type AIGatewayPoliciesActionDataSourceModel struct {
	Type      types.String                                                               `tfsdk:"type" json:"type,computed"`
	Except    types.Bool                                                                 `tfsdk:"except" json:"except,computed"`
	Amount    types.Float64                                                              `tfsdk:"amount" json:"amount,computed"`
	Technique types.String                                                               `tfsdk:"technique" json:"technique,computed"`
	Alerts    customfield.NestedObjectList[AIGatewayPoliciesActionAlertsDataSourceModel] `tfsdk:"alerts" json:"alerts,computed"`
	Period    types.String                                                               `tfsdk:"period" json:"period,computed"`
	Window    types.Int64                                                                `tfsdk:"window" json:"window,computed"`
}

type AIGatewayPoliciesActionAlertsDataSourceModel struct {
	Percentage types.Int64 `tfsdk:"percentage" json:"percentage,computed"`
}

type AIGatewayPoliciesResourceDataSourceModel struct {
	Models    customfield.List[types.String] `tfsdk:"models" json:"models,computed"`
	Providers customfield.List[types.String] `tfsdk:"providers" json:"providers,computed"`
}
