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

type ZeroTrustGatewayProfilesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[ZeroTrustGatewayProfilesResultDataSourceModel] `json:"result,computed"`
}

type ZeroTrustGatewayProfilesDataSourceModel struct {
	AccountID types.String                                                                `tfsdk:"account_id" path:"account_id,required"`
	Direction types.String                                                                `tfsdk:"direction" query:"direction,optional"`
	OrderBy   types.String                                                                `tfsdk:"order_by" query:"order_by,optional"`
	Search    types.String                                                                `tfsdk:"search" query:"search,optional"`
	Filter    *[]types.String                                                             `tfsdk:"filter" query:"filter,optional"`
	MaxItems  types.Int64                                                                 `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[ZeroTrustGatewayProfilesResultDataSourceModel] `tfsdk:"result"`
}

func (m *ZeroTrustGatewayProfilesDataSourceModel) toListParams(_ context.Context) (params zero_trust.GatewayProfileListParams, diags diag.Diagnostics) {
	mFilter := []string{}
	if m.Filter != nil {
		for _, item := range *m.Filter {
			mFilter = append(mFilter, item.ValueString())
		}
	}

	params = zero_trust.GatewayProfileListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
		Filter:    cloudflare.F(mFilter),
	}

	if !m.Direction.IsNull() {
		params.Direction = cloudflare.F(zero_trust.GatewayProfileListParamsDirection(m.Direction.ValueString()))
	}
	if !m.OrderBy.IsNull() {
		params.OrderBy = cloudflare.F(zero_trust.GatewayProfileListParamsOrderBy(m.OrderBy.ValueString()))
	}
	if !m.Search.IsNull() {
		params.Search = cloudflare.F(m.Search.ValueString())
	}

	return
}

type ZeroTrustGatewayProfilesResultDataSourceModel struct {
	ID                types.String                                                                      `tfsdk:"id" json:"id,computed"`
	CompatibleFilters customfield.List[types.String]                                                    `tfsdk:"compatible_filters" json:"compatible_filters,computed"`
	CreatedAt         timetypes.RFC3339                                                                 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                                                                      `tfsdk:"description" json:"description,computed"`
	Expression        types.String                                                                      `tfsdk:"expression" json:"expression,computed"`
	Name              types.String                                                                      `tfsdk:"name" json:"name,computed"`
	Section           types.String                                                                      `tfsdk:"section" json:"section,computed"`
	UpdatedAt         timetypes.RFC3339                                                                 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	ReferencingCount  customfield.NestedObject[ZeroTrustGatewayProfilesReferencingCountDataSourceModel] `tfsdk:"referencing_count" json:"referencing_count,computed"`
}

type ZeroTrustGatewayProfilesReferencingCountDataSourceModel struct {
	Rules types.Int64 `tfsdk:"rules" json:"rules,computed"`
}
