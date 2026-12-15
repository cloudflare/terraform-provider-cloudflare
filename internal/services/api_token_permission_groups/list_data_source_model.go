// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package api_token_permission_groups

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/user"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type APITokenPermissionGroupsListResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[APITokenPermissionGroupsListResultDataSourceModel] `json:"result,computed"`
}

type APITokenPermissionGroupsListDataSourceModel struct {
	Name     types.String                                                                    `tfsdk:"name" query:"name,optional"`
	Scope    types.String                                                                    `tfsdk:"scope" query:"scope,optional"`
	MaxItems types.Int64                                                                     `tfsdk:"max_items"`
	Result   customfield.NestedObjectList[APITokenPermissionGroupsListResultDataSourceModel] `tfsdk:"result"`
}

func (m *APITokenPermissionGroupsListDataSourceModel) toListParams(_ context.Context) (params user.TokenPermissionGroupListParams, diags diag.Diagnostics) {
	params = user.TokenPermissionGroupListParams{}

	if !m.Name.IsNull() {
		params.Name = cloudflare.F(m.Name.ValueString())
	}
	if !m.Scope.IsNull() {
		params.Scope = cloudflare.F(m.Scope.ValueString())
	}

	return
}

type APITokenPermissionGroupsListResultDataSourceModel struct {
	ID           types.String                   `tfsdk:"id" json:"id,computed"`
	Category     types.String                   `tfsdk:"category" json:"category,computed"`
	IsSelectable types.Bool                     `tfsdk:"is_selectable" json:"is_selectable,computed"`
	Name         types.String                   `tfsdk:"name" json:"name,computed"`
	Scopes       customfield.List[types.String] `tfsdk:"scopes" json:"scopes,computed"`
}
