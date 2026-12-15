// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_gateway_profile

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustGatewayProfileResultEnvelope struct {
	Result ZeroTrustGatewayProfileModel `json:"result"`
}

type ZeroTrustGatewayProfileModel struct {
	ID                types.String                                                           `tfsdk:"id" json:"id,computed"`
	AccountID         types.String                                                           `tfsdk:"account_id" path:"account_id,required"`
	Expression        types.String                                                           `tfsdk:"expression" json:"expression,required"`
	Name              types.String                                                           `tfsdk:"name" json:"name,required"`
	Description       types.String                                                           `tfsdk:"description" json:"description,computed_optional"`
	CreatedAt         timetypes.RFC3339                                                      `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Section           types.String                                                           `tfsdk:"section" json:"section,computed"`
	UpdatedAt         timetypes.RFC3339                                                      `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	CompatibleFilters customfield.List[types.String]                                         `tfsdk:"compatible_filters" json:"compatible_filters,computed"`
	ReferencingCount  customfield.NestedObject[ZeroTrustGatewayProfileReferencingCountModel] `tfsdk:"referencing_count" json:"referencing_count,computed"`
}

func (m ZeroTrustGatewayProfileModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ZeroTrustGatewayProfileModel) MarshalJSONForUpdate(state ZeroTrustGatewayProfileModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type ZeroTrustGatewayProfileReferencingCountModel struct {
	Rules types.Int64 `tfsdk:"rules" json:"rules,computed"`
}
