// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package account

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/accounts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AccountsResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[AccountsResultDataSourceModel] `json:"result,computed"`
}

type AccountsDataSourceModel struct {
	Direction types.String                                                `tfsdk:"direction" query:"direction,optional"`
	Name      types.String                                                `tfsdk:"name" query:"name,optional"`
	MaxItems  types.Int64                                                 `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[AccountsResultDataSourceModel] `tfsdk:"result"`
}

func (m *AccountsDataSourceModel) toListParams(_ context.Context) (params accounts.AccountListParams, diags diag.Diagnostics) {
	params = accounts.AccountListParams{}

	if !m.Direction.IsNull() {
		params.Direction = cloudflare.F(accounts.AccountListParamsDirection(m.Direction.ValueString()))
	}
	if !m.Name.IsNull() {
		params.Name = cloudflare.F(m.Name.ValueString())
	}

	return
}

type AccountsResultDataSourceModel struct {
	ID          types.String                                                 `tfsdk:"id" json:"id,computed"`
	Name        types.String                                                 `tfsdk:"name" json:"name,computed"`
	Type        types.String                                                 `tfsdk:"type" json:"type,computed"`
	CreatedOn   timetypes.RFC3339                                            `tfsdk:"created_on" json:"created_on,computed" format:"date-time"`
	LegacyFlags customfield.NestedObject[AccountsLegacyFlagsDataSourceModel] `tfsdk:"legacy_flags" json:"legacy_flags,computed"`
	ManagedBy   customfield.NestedObject[AccountsManagedByDataSourceModel]   `tfsdk:"managed_by" json:"managed_by,computed"`
	Settings    customfield.NestedObject[AccountsSettingsDataSourceModel]    `tfsdk:"settings" json:"settings,computed"`
}

type AccountsLegacyFlagsDataSourceModel struct {
	EnterpriseZoneQuota customfield.NestedObject[AccountsLegacyFlagsEnterpriseZoneQuotaDataSourceModel] `tfsdk:"enterprise_zone_quota" json:"enterprise_zone_quota,computed"`
}

type AccountsLegacyFlagsEnterpriseZoneQuotaDataSourceModel struct {
	Available types.Int64 `tfsdk:"available" json:"available,computed"`
	Current   types.Int64 `tfsdk:"current" json:"current,computed"`
	Maximum   types.Int64 `tfsdk:"maximum" json:"maximum,computed"`
}

type AccountsManagedByDataSourceModel struct {
	ParentOrgID             types.String `tfsdk:"parent_org_id" json:"parent_org_id,computed"`
	ParentOrgName           types.String `tfsdk:"parent_org_name" json:"parent_org_name,computed"`
	RootOrgID               types.String `tfsdk:"root_org_id" json:"root_org_id,computed"`
	ShouldDisplayParentOrgs types.Bool   `tfsdk:"should_display_parent_orgs" json:"should_display_parent_orgs,computed"`
}

type AccountsSettingsDataSourceModel struct {
	AbuseContactEmail types.String `tfsdk:"abuse_contact_email" json:"abuse_contact_email,computed"`
	EnforceTwofactor  types.Bool   `tfsdk:"enforce_twofactor" json:"enforce_twofactor,computed"`
}
