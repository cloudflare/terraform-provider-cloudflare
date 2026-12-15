// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_device_settings

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustDeviceSettingsResultDataSourceEnvelope struct {
	Result ZeroTrustDeviceSettingsDataSourceModel `json:"result,computed"`
}

type ZeroTrustDeviceSettingsDataSourceModel struct {
	ID                                 types.String  `tfsdk:"id" path:"account_id,computed"`
	AccountID                          types.String  `tfsdk:"account_id" path:"account_id,optional"`
	DisableForTime                     types.Float64 `tfsdk:"disable_for_time" json:"disable_for_time,computed"`
	ExternalEmergencySignalEnabled     types.Bool    `tfsdk:"external_emergency_signal_enabled" json:"external_emergency_signal_enabled,computed"`
	ExternalEmergencySignalFingerprint types.String  `tfsdk:"external_emergency_signal_fingerprint" json:"external_emergency_signal_fingerprint,computed"`
	ExternalEmergencySignalInterval    types.String  `tfsdk:"external_emergency_signal_interval" json:"external_emergency_signal_interval,computed"`
	ExternalEmergencySignalURL         types.String  `tfsdk:"external_emergency_signal_url" json:"external_emergency_signal_url,computed"`
	GatewayProxyEnabled                types.Bool    `tfsdk:"gateway_proxy_enabled" json:"gateway_proxy_enabled,computed"`
	GatewayUdpProxyEnabled             types.Bool    `tfsdk:"gateway_udp_proxy_enabled" json:"gateway_udp_proxy_enabled,computed"`
	RootCertificateInstallationEnabled types.Bool    `tfsdk:"root_certificate_installation_enabled" json:"root_certificate_installation_enabled,computed"`
	UseZtVirtualIP                     types.Bool    `tfsdk:"use_zt_virtual_ip" json:"use_zt_virtual_ip,computed"`
}

func (m *ZeroTrustDeviceSettingsDataSourceModel) toReadParams(_ context.Context) (params zero_trust.DeviceSettingGetParams, diags diag.Diagnostics) {
	params = zero_trust.DeviceSettingGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}
