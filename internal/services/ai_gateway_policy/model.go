// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway_policy

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AIGatewayPolicyResultEnvelope struct {
	Result AIGatewayPolicyModel `json:"result"`
}

type AIGatewayPolicyModel struct {
	ID         types.String                  `tfsdk:"id" json:"id,computed"`
	AccountID  types.String                  `tfsdk:"account_id" path:"account_id,required"`
	GatewayID  types.String                  `tfsdk:"gateway_id" path:"gateway_id,required"`
	Actor      types.String                  `tfsdk:"actor" json:"actor,required"`
	Condition  types.String                  `tfsdk:"condition" json:"condition,required"`
	Name       types.String                  `tfsdk:"name" json:"name,required"`
	Action     *AIGatewayPolicyActionModel   `tfsdk:"action" json:"action,required"`
	Resource   *AIGatewayPolicyResourceModel `tfsdk:"resource" json:"resource,required"`
	Enabled    types.Bool                    `tfsdk:"enabled" json:"enabled,computed_optional"`
	CreatedAt  timetypes.RFC3339             `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ModifiedAt timetypes.RFC3339             `tfsdk:"modified_at" json:"modified_at,computed" format:"date-time"`
}

func (m AIGatewayPolicyModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m AIGatewayPolicyModel) MarshalJSONForUpdate(state AIGatewayPolicyModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type AIGatewayPolicyActionModel struct {
	Type      types.String                         `tfsdk:"type" json:"type,required"`
	Except    types.Bool                           `tfsdk:"except" json:"except,optional"`
	Amount    types.Float64                        `tfsdk:"amount" json:"amount,optional"`
	Technique types.String                         `tfsdk:"technique" json:"technique,optional"`
	Alerts    *[]*AIGatewayPolicyActionAlertsModel `tfsdk:"alerts" json:"alerts,optional"`
	Period    types.String                         `tfsdk:"period" json:"period,optional"`
	Window    types.Int64                          `tfsdk:"window" json:"window,optional"`
}

type AIGatewayPolicyActionAlertsModel struct {
	Percentage types.Int64 `tfsdk:"percentage" json:"percentage,required"`
}

type AIGatewayPolicyResourceModel struct {
	Models    *[]types.String `tfsdk:"models" json:"models,optional"`
	Providers *[]types.String `tfsdk:"providers" json:"providers,optional"`
}
