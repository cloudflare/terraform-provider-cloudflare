// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waf_payload_logging_key

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WAFPayloadLoggingKeyResultEnvelope struct {
	Result WAFPayloadLoggingKeyModel `json:"result"`
}

type WAFPayloadLoggingKeyModel struct {
	AccountID types.String `tfsdk:"account_id" path:"account_id,optional"`
	ZoneID    types.String `tfsdk:"zone_id" path:"zone_id,optional"`
	PublicKey types.String `tfsdk:"public_key" json:"public_key,required"`
}

func (m WAFPayloadLoggingKeyModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m WAFPayloadLoggingKeyModel) MarshalJSONForUpdate(state WAFPayloadLoggingKeyModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
