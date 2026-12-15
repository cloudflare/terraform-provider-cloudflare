// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package byo_ip_prefix

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/addressing"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ByoIPPrefixesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[ByoIPPrefixesResultDataSourceModel] `json:"result,computed"`
}

type ByoIPPrefixesDataSourceModel struct {
	AccountID types.String                                                     `tfsdk:"account_id" path:"account_id,optional"`
	MaxItems  types.Int64                                                      `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[ByoIPPrefixesResultDataSourceModel] `tfsdk:"result"`
}

func (m *ByoIPPrefixesDataSourceModel) toListParams(_ context.Context) (params addressing.PrefixListParams, diags diag.Diagnostics) {
	params = addressing.PrefixListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

type ByoIPPrefixesResultDataSourceModel struct {
	ID                          types.String      `tfsdk:"id" json:"id,computed"`
	AccountID                   types.String      `tfsdk:"account_id" json:"account_id,computed"`
	Advertised                  types.Bool        `tfsdk:"advertised" json:"advertised,computed"`
	AdvertisedModifiedAt        timetypes.RFC3339 `tfsdk:"advertised_modified_at" json:"advertised_modified_at,computed" format:"date-time"`
	Approved                    types.String      `tfsdk:"approved" json:"approved,computed"`
	ASN                         types.Int64       `tfsdk:"asn" json:"asn,computed"`
	ASNOwnershipValidationState types.String      `tfsdk:"asn_ownership_validation_state" json:"asn_ownership_validation_state,computed"`
	ASPAValidationState         types.String      `tfsdk:"aspa_validation_state" json:"aspa_validation_state,computed"`
	CIDR                        types.String      `tfsdk:"cidr" json:"cidr,computed"`
	CreatedAt                   timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DelegateLOACreation         types.Bool        `tfsdk:"delegate_loa_creation" json:"delegate_loa_creation,computed"`
	Description                 types.String      `tfsdk:"description" json:"description,computed"`
	IrrValidationState          types.String      `tfsdk:"irr_validation_state" json:"irr_validation_state,computed"`
	LOADocumentID               types.String      `tfsdk:"loa_document_id" json:"loa_document_id,computed"`
	ModifiedAt                  timetypes.RFC3339 `tfsdk:"modified_at" json:"modified_at,computed" format:"date-time"`
	OnDemandEnabled             types.Bool        `tfsdk:"on_demand_enabled" json:"on_demand_enabled,computed"`
	OnDemandLocked              types.Bool        `tfsdk:"on_demand_locked" json:"on_demand_locked,computed"`
	OwnershipValidationState    types.String      `tfsdk:"ownership_validation_state" json:"ownership_validation_state,computed"`
	OwnershipValidationToken    types.String      `tfsdk:"ownership_validation_token" json:"ownership_validation_token,computed"`
	RPKIValidationState         types.String      `tfsdk:"rpki_validation_state" json:"rpki_validation_state,computed"`
}
