// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_device_default_profile_local_domain_fallback

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustDeviceDefaultProfileLocalDomainFallbackResultDataSourceEnvelope struct {
	Result ZeroTrustDeviceDefaultProfileLocalDomainFallbackDataSourceModel `json:"result,computed"`
}

type ZeroTrustDeviceDefaultProfileLocalDomainFallbackDataSourceModel struct {
	ID          types.String                   `tfsdk:"id" path:"account_id,computed"`
	AccountID   types.String                   `tfsdk:"account_id" path:"account_id,optional"`
	Description types.String                   `tfsdk:"description" json:"description,computed"`
	Suffix      types.String                   `tfsdk:"suffix" json:"suffix,computed"`
	DNSServer   customfield.List[types.String] `tfsdk:"dns_server" json:"dns_server,computed"`
}

func (m *ZeroTrustDeviceDefaultProfileLocalDomainFallbackDataSourceModel) toReadParams(_ context.Context) (params zero_trust.DevicePolicyDefaultFallbackDomainGetParams, diags diag.Diagnostics) {
	params = zero_trust.DevicePolicyDefaultFallbackDomainGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}
