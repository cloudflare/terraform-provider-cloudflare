// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package api_token

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/user"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type APITokensResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[APITokensResultDataSourceModel] `json:"result,computed"`
}

type APITokensDataSourceModel struct {
	Direction      types.String                                                 `tfsdk:"direction" query:"direction,optional"`
	IncludeExpired types.Bool                                                   `tfsdk:"include_expired" query:"include_expired,computed_optional"`
	MaxItems       types.Int64                                                  `tfsdk:"max_items"`
	Result         customfield.NestedObjectList[APITokensResultDataSourceModel] `tfsdk:"result"`
}

func (m *APITokensDataSourceModel) toListParams(_ context.Context) (params user.TokenListParams, diags diag.Diagnostics) {
	params = user.TokenListParams{}

	if !m.Direction.IsNull() {
		params.Direction = cloudflare.F(user.TokenListParamsDirection(m.Direction.ValueString()))
	}
	if !m.IncludeExpired.IsNull() {
		params.IncludeExpired = cloudflare.F(m.IncludeExpired.ValueBool())
	}

	return
}

type APITokensResultDataSourceModel struct {
	ID                     types.String                                                   `tfsdk:"id" json:"id,computed"`
	Condition              customfield.NestedObject[APITokensConditionDataSourceModel]    `tfsdk:"condition" json:"condition,computed"`
	CreatorEmailAtCreation types.String                                                   `tfsdk:"creator_email_at_creation" json:"creator_email_at_creation,computed"`
	ExpiresOn              timetypes.RFC3339                                              `tfsdk:"expires_on" json:"expires_on,computed" format:"date-time"`
	IssuedOn               timetypes.RFC3339                                              `tfsdk:"issued_on" json:"issued_on,computed" format:"date-time"`
	LastUsedOn             timetypes.RFC3339                                              `tfsdk:"last_used_on" json:"last_used_on,computed" format:"date-time"`
	ModifiedOn             timetypes.RFC3339                                              `tfsdk:"modified_on" json:"modified_on,computed" format:"date-time"`
	Name                   types.String                                                   `tfsdk:"name" json:"name,computed"`
	NotBefore              timetypes.RFC3339                                              `tfsdk:"not_before" json:"not_before,computed" format:"date-time"`
	Policies               customfield.NestedObjectList[APITokensPoliciesDataSourceModel] `tfsdk:"policies" json:"policies,computed"`
	ProvisionerID          types.String                                                   `tfsdk:"provisioner_id" json:"provisioner_id,computed"`
	ProvisionerType        types.String                                                   `tfsdk:"provisioner_type" json:"provisioner_type,computed"`
	Status                 types.String                                                   `tfsdk:"status" json:"status,computed"`
	TokenPrefix            types.String                                                   `tfsdk:"token_prefix" json:"token_prefix,computed"`
	TokenSuffix            types.String                                                   `tfsdk:"token_suffix" json:"token_suffix,computed"`
}

type APITokensConditionDataSourceModel struct {
	RequestIP customfield.NestedObject[APITokensConditionRequestIPDataSourceModel] `tfsdk:"request_ip" json:"request_ip,computed"`
}

type APITokensConditionRequestIPDataSourceModel struct {
	In    customfield.List[types.String] `tfsdk:"in" json:"in,computed"`
	NotIn customfield.List[types.String] `tfsdk:"not_in" json:"not_in,computed"`
}

type APITokensPoliciesDataSourceModel struct {
	ID               types.String                                                                   `tfsdk:"id" json:"id,computed,force_encode,encode_state_for_unknown"`
	Effect           types.String                                                                   `tfsdk:"effect" json:"effect,computed"`
	PermissionGroups customfield.NestedObjectList[APITokensPoliciesPermissionGroupsDataSourceModel] `tfsdk:"permission_groups" json:"permission_groups,computed"`
	Resources        customfield.Map[types.String]                                                  `tfsdk:"resources" json:"resources,computed"`
}

type APITokensPoliciesPermissionGroupsDataSourceModel struct {
	ID   types.String                                                                   `tfsdk:"id" json:"id,computed"`
	Meta customfield.NestedObject[APITokensPoliciesPermissionGroupsMetaDataSourceModel] `tfsdk:"meta" json:"meta,computed"`
	Name types.String                                                                   `tfsdk:"name" json:"name,computed"`
}

type APITokensPoliciesPermissionGroupsMetaDataSourceModel struct {
	Category    types.String      `tfsdk:"category" json:"category,computed"`
	Deprecated  types.String      `tfsdk:"deprecated" json:"deprecated,computed"`
	Description types.String      `tfsdk:"description" json:"description,computed"`
	Editable    types.String      `tfsdk:"editable" json:"editable,computed"`
	EolAt       timetypes.RFC3339 `tfsdk:"eol_at" json:"eol_at,computed" format:"date-time"`
	Label       types.String      `tfsdk:"label" json:"label,computed"`
	Scopes      types.String      `tfsdk:"scopes" json:"scopes,computed"`
	Visibility  types.String      `tfsdk:"visibility" json:"visibility,computed"`
}
