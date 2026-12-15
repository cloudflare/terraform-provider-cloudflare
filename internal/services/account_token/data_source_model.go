// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package account_token

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/accounts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AccountTokenResultDataSourceEnvelope struct {
	Result AccountTokenDataSourceModel `json:"result,computed"`
}

type AccountTokenDataSourceModel struct {
	ID                     types.String                                                      `tfsdk:"id" path:"token_id,computed"`
	TokenID                types.String                                                      `tfsdk:"token_id" path:"token_id,optional"`
	AccountID              types.String                                                      `tfsdk:"account_id" path:"account_id,optional"`
	CreatorEmailAtCreation types.String                                                      `tfsdk:"creator_email_at_creation" json:"creator_email_at_creation,computed"`
	ExpiresOn              timetypes.RFC3339                                                 `tfsdk:"expires_on" json:"expires_on,computed" format:"date-time"`
	IssuedOn               timetypes.RFC3339                                                 `tfsdk:"issued_on" json:"issued_on,computed" format:"date-time"`
	LastUsedOn             timetypes.RFC3339                                                 `tfsdk:"last_used_on" json:"last_used_on,computed" format:"date-time"`
	ModifiedOn             timetypes.RFC3339                                                 `tfsdk:"modified_on" json:"modified_on,computed" format:"date-time"`
	Name                   types.String                                                      `tfsdk:"name" json:"name,computed"`
	NotBefore              timetypes.RFC3339                                                 `tfsdk:"not_before" json:"not_before,computed" format:"date-time"`
	ProvisionerID          types.String                                                      `tfsdk:"provisioner_id" json:"provisioner_id,computed"`
	ProvisionerType        types.String                                                      `tfsdk:"provisioner_type" json:"provisioner_type,computed"`
	Status                 types.String                                                      `tfsdk:"status" json:"status,computed"`
	TokenPrefix            types.String                                                      `tfsdk:"token_prefix" json:"token_prefix,computed"`
	TokenSuffix            types.String                                                      `tfsdk:"token_suffix" json:"token_suffix,computed"`
	Condition              customfield.NestedObject[AccountTokenConditionDataSourceModel]    `tfsdk:"condition" json:"condition,computed"`
	Policies               customfield.NestedObjectList[AccountTokenPoliciesDataSourceModel] `tfsdk:"policies" json:"policies,computed"`
	Filter                 *AccountTokenFindOneByDataSourceModel                             `tfsdk:"filter"`
}

func (m *AccountTokenDataSourceModel) toReadParams(_ context.Context) (params accounts.TokenGetParams, diags diag.Diagnostics) {
	params = accounts.TokenGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

func (m *AccountTokenDataSourceModel) toListParams(_ context.Context) (params accounts.TokenListParams, diags diag.Diagnostics) {
	params = accounts.TokenListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Filter.Direction.IsNull() {
		params.Direction = cloudflare.F(accounts.TokenListParamsDirection(m.Filter.Direction.ValueString()))
	}
	if !m.Filter.IncludeExpired.IsNull() {
		params.IncludeExpired = cloudflare.F(m.Filter.IncludeExpired.ValueBool())
	}

	return
}

type AccountTokenConditionDataSourceModel struct {
	RequestIP customfield.NestedObject[AccountTokenConditionRequestIPDataSourceModel] `tfsdk:"request_ip" json:"request_ip,computed"`
}

type AccountTokenConditionRequestIPDataSourceModel struct {
	In    customfield.List[types.String] `tfsdk:"in" json:"in,computed"`
	NotIn customfield.List[types.String] `tfsdk:"not_in" json:"not_in,computed"`
}

type AccountTokenPoliciesDataSourceModel struct {
	ID               types.String                                                                      `tfsdk:"id" json:"id,computed,force_encode,encode_state_for_unknown"`
	Effect           types.String                                                                      `tfsdk:"effect" json:"effect,computed"`
	PermissionGroups customfield.NestedObjectList[AccountTokenPoliciesPermissionGroupsDataSourceModel] `tfsdk:"permission_groups" json:"permission_groups,computed"`
	Resources        customfield.Map[types.String]                                                     `tfsdk:"resources" json:"resources,computed"`
}

type AccountTokenPoliciesPermissionGroupsDataSourceModel struct {
	ID   types.String                                                                      `tfsdk:"id" json:"id,computed"`
	Meta customfield.NestedObject[AccountTokenPoliciesPermissionGroupsMetaDataSourceModel] `tfsdk:"meta" json:"meta,computed"`
	Name types.String                                                                      `tfsdk:"name" json:"name,computed"`
}

type AccountTokenPoliciesPermissionGroupsMetaDataSourceModel struct {
	Category    types.String      `tfsdk:"category" json:"category,computed"`
	Deprecated  types.String      `tfsdk:"deprecated" json:"deprecated,computed"`
	Description types.String      `tfsdk:"description" json:"description,computed"`
	Editable    types.String      `tfsdk:"editable" json:"editable,computed"`
	EolAt       timetypes.RFC3339 `tfsdk:"eol_at" json:"eol_at,computed" format:"date-time"`
	Label       types.String      `tfsdk:"label" json:"label,computed"`
	Scopes      types.String      `tfsdk:"scopes" json:"scopes,computed"`
	Visibility  types.String      `tfsdk:"visibility" json:"visibility,computed"`
}

type AccountTokenFindOneByDataSourceModel struct {
	Direction      types.String `tfsdk:"direction" query:"direction,optional"`
	IncludeExpired types.Bool   `tfsdk:"include_expired" query:"include_expired,computed_optional"`
}
