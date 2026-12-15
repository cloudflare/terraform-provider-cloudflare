// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package email_routing_catch_all

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/email_routing"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type EmailRoutingCatchAllResultDataSourceEnvelope struct {
	Result EmailRoutingCatchAllDataSourceModel `json:"result,computed"`
}

type EmailRoutingCatchAllDataSourceModel struct {
	ID       types.String                                                              `tfsdk:"id" path:"zone_id,computed"`
	ZoneID   types.String                                                              `tfsdk:"zone_id" path:"zone_id,optional"`
	Enabled  types.Bool                                                                `tfsdk:"enabled" json:"enabled,computed"`
	Name     types.String                                                              `tfsdk:"name" json:"name,computed"`
	Source   types.String                                                              `tfsdk:"source" json:"source,computed"`
	Tag      types.String                                                              `tfsdk:"tag" json:"tag,computed"`
	Actions  customfield.NestedObjectList[EmailRoutingCatchAllActionsDataSourceModel]  `tfsdk:"actions" json:"actions,computed"`
	Matchers customfield.NestedObjectList[EmailRoutingCatchAllMatchersDataSourceModel] `tfsdk:"matchers" json:"matchers,computed"`
}

func (m *EmailRoutingCatchAllDataSourceModel) toReadParams(_ context.Context) (params email_routing.RuleCatchAllGetParams, diags diag.Diagnostics) {
	params = email_routing.RuleCatchAllGetParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}

type EmailRoutingCatchAllActionsDataSourceModel struct {
	Type  types.String                   `tfsdk:"type" json:"type,computed"`
	Value customfield.List[types.String] `tfsdk:"value" json:"value,computed"`
}

type EmailRoutingCatchAllMatchersDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}
