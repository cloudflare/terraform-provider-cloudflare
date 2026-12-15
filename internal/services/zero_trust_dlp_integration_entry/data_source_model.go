// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_dlp_integration_entry

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustDLPIntegrationEntryResultDataSourceEnvelope struct {
	Result ZeroTrustDLPIntegrationEntryDataSourceModel `json:"result,computed"`
}

type ZeroTrustDLPIntegrationEntryDataSourceModel struct {
	ID            types.String                                                                      `tfsdk:"id" path:"entry_id,computed"`
	EntryID       types.String                                                                      `tfsdk:"entry_id" path:"entry_id,required"`
	AccountID     types.String                                                                      `tfsdk:"account_id" path:"account_id,optional"`
	CaseSensitive types.Bool                                                                        `tfsdk:"case_sensitive" json:"case_sensitive,computed"`
	CreatedAt     timetypes.RFC3339                                                                 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Deprecated    types.Bool                                                                        `tfsdk:"deprecated" json:"deprecated,computed"`
	Description   types.String                                                                      `tfsdk:"description" json:"description,computed"`
	Enabled       types.Bool                                                                        `tfsdk:"enabled" json:"enabled,computed"`
	Name          types.String                                                                      `tfsdk:"name" json:"name,computed"`
	ProfileID     types.String                                                                      `tfsdk:"profile_id" json:"profile_id,computed"`
	Secret        types.Bool                                                                        `tfsdk:"secret" json:"secret,computed"`
	Type          types.String                                                                      `tfsdk:"type" json:"type,computed"`
	UpdatedAt     timetypes.RFC3339                                                                 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UploadStatus  types.String                                                                      `tfsdk:"upload_status" json:"upload_status,computed"`
	ValidatorIDs  customfield.Set[types.String]                                                     `tfsdk:"validator_ids" json:"validator_ids,computed"`
	WordList      customfield.List[types.String]                                                    `tfsdk:"word_list" json:"word_list,computed"`
	Confidence    customfield.NestedObject[ZeroTrustDLPIntegrationEntryConfidenceDataSourceModel]   `tfsdk:"confidence" json:"confidence,computed"`
	Pattern       customfield.NestedObject[ZeroTrustDLPIntegrationEntryPatternDataSourceModel]      `tfsdk:"pattern" json:"pattern,computed"`
	Profiles      customfield.NestedObjectList[ZeroTrustDLPIntegrationEntryProfilesDataSourceModel] `tfsdk:"profiles" json:"profiles,computed"`
	Variant       customfield.NestedObject[ZeroTrustDLPIntegrationEntryVariantDataSourceModel]      `tfsdk:"variant" json:"variant,computed"`
}

func (m *ZeroTrustDLPIntegrationEntryDataSourceModel) toReadParams(_ context.Context) (params zero_trust.DLPEntryIntegrationGetParams, diags diag.Diagnostics) {
	params = zero_trust.DLPEntryIntegrationGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

type ZeroTrustDLPIntegrationEntryConfidenceDataSourceModel struct {
	AIContextAvailable types.Bool `tfsdk:"ai_context_available" json:"ai_context_available,computed"`
	Available          types.Bool `tfsdk:"available" json:"available,computed"`
}

type ZeroTrustDLPIntegrationEntryPatternDataSourceModel struct {
	Regex      types.String `tfsdk:"regex" json:"regex,computed"`
	Validation types.String `tfsdk:"validation" json:"validation,computed"`
}

type ZeroTrustDLPIntegrationEntryProfilesDataSourceModel struct {
	ID   types.String `tfsdk:"id" json:"id,computed"`
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type ZeroTrustDLPIntegrationEntryVariantDataSourceModel struct {
	TopicType   types.String `tfsdk:"topic_type" json:"topic_type,computed"`
	Type        types.String `tfsdk:"type" json:"type,computed"`
	Description types.String `tfsdk:"description" json:"description,computed"`
}
