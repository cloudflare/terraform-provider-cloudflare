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

type ZeroTrustDLPIntegrationEntriesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[ZeroTrustDLPIntegrationEntriesResultDataSourceModel] `json:"result,computed"`
}

type ZeroTrustDLPIntegrationEntriesDataSourceModel struct {
	AccountID types.String                                                                      `tfsdk:"account_id" path:"account_id,optional"`
	MaxItems  types.Int64                                                                       `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[ZeroTrustDLPIntegrationEntriesResultDataSourceModel] `tfsdk:"result"`
}

func (m *ZeroTrustDLPIntegrationEntriesDataSourceModel) toListParams(_ context.Context) (params zero_trust.DLPEntryIntegrationListParams, diags diag.Diagnostics) {
	params = zero_trust.DLPEntryIntegrationListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

type ZeroTrustDLPIntegrationEntriesResultDataSourceModel struct {
	ID            types.String                                                                      `tfsdk:"id" json:"id,computed"`
	CreatedAt     timetypes.RFC3339                                                                 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Enabled       types.Bool                                                                        `tfsdk:"enabled" json:"enabled,computed"`
	Name          types.String                                                                      `tfsdk:"name" json:"name,computed"`
	Pattern       customfield.NestedObject[ZeroTrustDLPIntegrationEntriesPatternDataSourceModel]    `tfsdk:"pattern" json:"pattern,computed"`
	Type          types.String                                                                      `tfsdk:"type" json:"type,computed"`
	UpdatedAt     timetypes.RFC3339                                                                 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Description   types.String                                                                      `tfsdk:"description" json:"description,computed"`
	ProfileID     types.String                                                                      `tfsdk:"profile_id" json:"profile_id,computed"`
	UploadStatus  types.String                                                                      `tfsdk:"upload_status" json:"upload_status,computed"`
	ValidatorIDs  customfield.Set[types.String]                                                     `tfsdk:"validator_ids" json:"validator_ids,computed"`
	Confidence    customfield.NestedObject[ZeroTrustDLPIntegrationEntriesConfidenceDataSourceModel] `tfsdk:"confidence" json:"confidence,computed"`
	Deprecated    types.Bool                                                                        `tfsdk:"deprecated" json:"deprecated,computed"`
	Variant       customfield.NestedObject[ZeroTrustDLPIntegrationEntriesVariantDataSourceModel]    `tfsdk:"variant" json:"variant,computed"`
	CaseSensitive types.Bool                                                                        `tfsdk:"case_sensitive" json:"case_sensitive,computed"`
	Secret        types.Bool                                                                        `tfsdk:"secret" json:"secret,computed"`
	WordList      customfield.List[types.String]                                                    `tfsdk:"word_list" json:"word_list,computed"`
}

type ZeroTrustDLPIntegrationEntriesPatternDataSourceModel struct {
	Regex      types.String `tfsdk:"regex" json:"regex,computed"`
	Validation types.String `tfsdk:"validation" json:"validation,computed"`
}

type ZeroTrustDLPIntegrationEntriesConfidenceDataSourceModel struct {
	AIContextAvailable types.Bool `tfsdk:"ai_context_available" json:"ai_context_available,computed"`
	Available          types.Bool `tfsdk:"available" json:"available,computed"`
}

type ZeroTrustDLPIntegrationEntriesVariantDataSourceModel struct {
	TopicType   types.String `tfsdk:"topic_type" json:"topic_type,computed"`
	Type        types.String `tfsdk:"type" json:"type,computed"`
	Description types.String `tfsdk:"description" json:"description,computed"`
}
