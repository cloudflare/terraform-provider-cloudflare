// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_gateway_certificate

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustGatewayCertificatesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[ZeroTrustGatewayCertificatesResultDataSourceModel] `json:"result,computed"`
}

type ZeroTrustGatewayCertificatesDataSourceModel struct {
	AccountID types.String                                                                    `tfsdk:"account_id" path:"account_id,optional"`
	KeyType   types.String                                                                    `tfsdk:"key_type" query:"key_type,optional"`
	KeyTypeNe types.String                                                                    `tfsdk:"key_type_ne" query:"key_type_ne,optional"`
	MaxItems  types.Int64                                                                     `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[ZeroTrustGatewayCertificatesResultDataSourceModel] `tfsdk:"result"`
}

func (m *ZeroTrustGatewayCertificatesDataSourceModel) toListParams(_ context.Context) (params zero_trust.GatewayCertificateListParams, diags diag.Diagnostics) {
	params = zero_trust.GatewayCertificateListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.KeyType.IsNull() {
		params.KeyType = cloudflare.F(zero_trust.GatewayCertificateListParamsKeyType(m.KeyType.ValueString()))
	}
	if !m.KeyTypeNe.IsNull() {
		params.KeyTypeNe = cloudflare.F(zero_trust.GatewayCertificateListParamsKeyTypeNe(m.KeyTypeNe.ValueString()))
	}

	return
}

type ZeroTrustGatewayCertificatesResultDataSourceModel struct {
	ID            types.String      `tfsdk:"id" json:"id,computed"`
	BindingStatus types.String      `tfsdk:"binding_status" json:"binding_status,computed"`
	Certificate   types.String      `tfsdk:"certificate" json:"certificate,computed"`
	CreatedAt     timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ExpiresOn     timetypes.RFC3339 `tfsdk:"expires_on" json:"expires_on,computed" format:"date-time"`
	Fingerprint   types.String      `tfsdk:"fingerprint" json:"fingerprint,computed"`
	InUse         types.Bool        `tfsdk:"in_use" json:"in_use,computed"`
	IssuerOrg     types.String      `tfsdk:"issuer_org" json:"issuer_org,computed"`
	IssuerRaw     types.String      `tfsdk:"issuer_raw" json:"issuer_raw,computed"`
	KeyType       types.String      `tfsdk:"key_type" json:"key_type,computed"`
	Region        types.String      `tfsdk:"region" json:"region,computed"`
	Type          types.String      `tfsdk:"type" json:"type,computed"`
	UpdatedAt     timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UploadedOn    timetypes.RFC3339 `tfsdk:"uploaded_on" json:"uploaded_on,computed" format:"date-time"`
}
