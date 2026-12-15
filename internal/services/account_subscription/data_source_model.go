// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package account_subscription

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/accounts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AccountSubscriptionResultDataSourceEnvelope struct {
	Result AccountSubscriptionDataSourceModel `json:"result,computed"`
}

type AccountSubscriptionDataSourceModel struct {
	ID            types.String                                                                  `tfsdk:"id" path:"zone_id,computed"`
	ZoneID        types.String                                                                  `tfsdk:"zone_id" path:"zone_id,optional"`
	AccountID     types.String                                                                  `tfsdk:"account_id" path:"account_id,optional"`
	Page          types.Int64                                                                   `tfsdk:"page" query:"page,computed_optional"`
	PerPage       types.Int64                                                                   `tfsdk:"per_page" query:"per_page,computed_optional"`
	Subscriptions customfield.NestedObjectList[AccountSubscriptionSubscriptionsDataSourceModel] `tfsdk:"subscriptions" json:"subscriptions,computed"`
}

func (m *AccountSubscriptionDataSourceModel) toReadParams(_ context.Context) (params accounts.SubscriptionGetParams, diags diag.Diagnostics) {
	params = accounts.SubscriptionGetParams{}

	if !m.Page.IsNull() {
		params.Page = cloudflare.F(m.Page.ValueInt64())
	}
	if !m.PerPage.IsNull() {
		params.PerPage = cloudflare.F(m.PerPage.ValueInt64())
	}

	if !m.AccountID.IsNull() {
		params.AccountID = cloudflare.F(m.AccountID.ValueString())
	} else {
		params.ZoneID = cloudflare.F(m.ZoneID.ValueString())
	}

	return
}

type AccountSubscriptionSubscriptionsDataSourceModel struct {
	ID                 types.String                                                                      `tfsdk:"id" json:"id,computed"`
	Currency           types.String                                                                      `tfsdk:"currency" json:"currency,computed"`
	CurrentPeriodEnd   timetypes.RFC3339                                                                 `tfsdk:"current_period_end" json:"current_period_end,computed" format:"date-time"`
	CurrentPeriodStart timetypes.RFC3339                                                                 `tfsdk:"current_period_start" json:"current_period_start,computed" format:"date-time"`
	Frequency          types.String                                                                      `tfsdk:"frequency" json:"frequency,computed"`
	Price              types.Float64                                                                     `tfsdk:"price" json:"price,computed"`
	RatePlan           customfield.NestedObject[AccountSubscriptionSubscriptionsRatePlanDataSourceModel] `tfsdk:"rate_plan" json:"rate_plan,computed"`
	State              types.String                                                                      `tfsdk:"state" json:"state,computed"`
}

type AccountSubscriptionSubscriptionsRatePlanDataSourceModel struct {
	ID                types.String                   `tfsdk:"id" json:"id,computed"`
	Currency          types.String                   `tfsdk:"currency" json:"currency,computed"`
	ExternallyManaged types.Bool                     `tfsdk:"externally_managed" json:"externally_managed,computed"`
	IsContract        types.Bool                     `tfsdk:"is_contract" json:"is_contract,computed"`
	PublicName        types.String                   `tfsdk:"public_name" json:"public_name,computed"`
	Scope             types.String                   `tfsdk:"scope" json:"scope,computed"`
	Sets              customfield.List[types.String] `tfsdk:"sets" json:"sets,computed"`
}
