// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_gateway_profile

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustGatewayProfileResultDataSourceEnvelope struct {
	Result ZeroTrustGatewayProfileDataSourceModel `json:"result,computed"`
}

type ZeroTrustGatewayProfileDataSourceModel struct {
	ID                types.String                                                                     `tfsdk:"id" path:"profile_id,computed"`
	ProfileID         types.String                                                                     `tfsdk:"profile_id" path:"profile_id,optional"`
	AccountID         types.String                                                                     `tfsdk:"account_id" path:"account_id,required"`
	CreatedAt         timetypes.RFC3339                                                                `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                                                                     `tfsdk:"description" json:"description,computed"`
	Expression        types.String                                                                     `tfsdk:"expression" json:"expression,computed"`
	Name              types.String                                                                     `tfsdk:"name" json:"name,computed"`
	Section           types.String                                                                     `tfsdk:"section" json:"section,computed"`
	UpdatedAt         timetypes.RFC3339                                                                `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	CompatibleFilters customfield.List[types.String]                                                   `tfsdk:"compatible_filters" json:"compatible_filters,computed"`
	ReferencingCount  customfield.NestedObject[ZeroTrustGatewayProfileReferencingCountDataSourceModel] `tfsdk:"referencing_count" json:"referencing_count,computed"`
	Filter            *ZeroTrustGatewayProfileFindOneByDataSourceModel                                 `tfsdk:"filter"`
}

func (m *ZeroTrustGatewayProfileDataSourceModel) toReadParams(_ context.Context) (params zero_trust.GatewayProfileGetParams, diags diag.Diagnostics) {
	params = zero_trust.GatewayProfileGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

func (m *ZeroTrustGatewayProfileDataSourceModel) toListParams(_ context.Context) (params zero_trust.GatewayProfileListParams, diags diag.Diagnostics) {
	mFilterFilter := []string{}
	if m.Filter.Filter != nil {
		for _, item := range *m.Filter.Filter {
			mFilterFilter = append(mFilterFilter, item.ValueString())
		}
	}

	params = zero_trust.GatewayProfileListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
		Filter:    cloudflare.F(mFilterFilter),
	}

	if !m.Filter.Direction.IsNull() {
		params.Direction = cloudflare.F(zero_trust.GatewayProfileListParamsDirection(m.Filter.Direction.ValueString()))
	}
	if !m.Filter.OrderBy.IsNull() {
		params.OrderBy = cloudflare.F(zero_trust.GatewayProfileListParamsOrderBy(m.Filter.OrderBy.ValueString()))
	}
	if !m.Filter.Search.IsNull() {
		params.Search = cloudflare.F(m.Filter.Search.ValueString())
	}

	return
}

type ZeroTrustGatewayProfileReferencingCountDataSourceModel struct {
	Rules types.Int64 `tfsdk:"rules" json:"rules,computed"`
}

type ZeroTrustGatewayProfileFindOneByDataSourceModel struct {
	Direction types.String    `tfsdk:"direction" query:"direction,optional"`
	Filter    *[]types.String `tfsdk:"filter" query:"filter,optional"`
	OrderBy   types.String    `tfsdk:"order_by" query:"order_by,optional"`
	Search    types.String    `tfsdk:"search" query:"search,optional"`
}
