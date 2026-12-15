// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_device_custom_profile

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustDeviceCustomProfileResultDataSourceEnvelope struct {
	Result ZeroTrustDeviceCustomProfileDataSourceModel `json:"result,computed"`
}

type ZeroTrustDeviceCustomProfileDataSourceModel struct {
	ID                                   types.String                                                                                `tfsdk:"id" path:"policy_id,computed"`
	PolicyID                             types.String                                                                                `tfsdk:"policy_id" path:"policy_id,computed_optional"`
	AccountID                            types.String                                                                                `tfsdk:"account_id" path:"account_id,optional"`
	AllowModeSwitch                      types.Bool                                                                                  `tfsdk:"allow_mode_switch" json:"allow_mode_switch,computed"`
	AllowUpdates                         types.Bool                                                                                  `tfsdk:"allow_updates" json:"allow_updates,computed"`
	AllowedToLeave                       types.Bool                                                                                  `tfsdk:"allowed_to_leave" json:"allowed_to_leave,computed"`
	AutoConnect                          types.Float64                                                                               `tfsdk:"auto_connect" json:"auto_connect,computed"`
	CaptivePortal                        types.Float64                                                                               `tfsdk:"captive_portal" json:"captive_portal,computed"`
	Default                              types.Bool                                                                                  `tfsdk:"default" json:"default,computed"`
	Description                          types.String                                                                                `tfsdk:"description" json:"description,computed"`
	DisableAutoFallback                  types.Bool                                                                                  `tfsdk:"disable_auto_fallback" json:"disable_auto_fallback,computed"`
	EnableDeviceCredentialAuthentication types.Bool                                                                                  `tfsdk:"enable_device_credential_authentication" json:"enable_device_credential_authentication,computed"`
	EnableNetbt                          types.Bool                                                                                  `tfsdk:"enable_netbt" json:"enable_netbt,computed"`
	Enabled                              types.Bool                                                                                  `tfsdk:"enabled" json:"enabled,computed"`
	ExcludeOfficeIPs                     types.Bool                                                                                  `tfsdk:"exclude_office_ips" json:"exclude_office_ips,computed"`
	GatewayUniqueID                      types.String                                                                                `tfsdk:"gateway_unique_id" json:"gateway_unique_id,computed"`
	LANAllowMinutes                      types.Float64                                                                               `tfsdk:"lan_allow_minutes" json:"lan_allow_minutes,computed"`
	LANAllowSubnetSize                   types.Float64                                                                               `tfsdk:"lan_allow_subnet_size" json:"lan_allow_subnet_size,computed"`
	Match                                types.String                                                                                `tfsdk:"match" json:"match,computed"`
	Name                                 types.String                                                                                `tfsdk:"name" json:"name,computed"`
	Precedence                           types.Float64                                                                               `tfsdk:"precedence" json:"precedence,computed"`
	ProfileType                          types.String                                                                                `tfsdk:"profile_type" json:"profile_type,computed"`
	RegisterInterfaceIPWithDNS           types.Bool                                                                                  `tfsdk:"register_interface_ip_with_dns" json:"register_interface_ip_with_dns,computed"`
	SccmVpnBoundarySupport               types.Bool                                                                                  `tfsdk:"sccm_vpn_boundary_support" json:"sccm_vpn_boundary_support,computed"`
	SupportURL                           types.String                                                                                `tfsdk:"support_url" json:"support_url,computed"`
	SwitchLocked                         types.Bool                                                                                  `tfsdk:"switch_locked" json:"switch_locked,computed"`
	TunnelProtocol                       types.String                                                                                `tfsdk:"tunnel_protocol" json:"tunnel_protocol,computed"`
	UninstallProtection                  types.Bool                                                                                  `tfsdk:"uninstall_protection" json:"uninstall_protection,computed"`
	BrowserExtensionConfig               customfield.NestedObject[ZeroTrustDeviceCustomProfileBrowserExtensionConfigDataSourceModel] `tfsdk:"browser_extension_config" json:"browser_extension_config,computed"`
	DNSSearchSuffixes                    customfield.NestedObjectList[ZeroTrustDeviceCustomProfileDNSSearchSuffixesDataSourceModel]  `tfsdk:"dns_search_suffixes" json:"dns_search_suffixes,computed"`
	Exclude                              customfield.NestedObjectList[ZeroTrustDeviceCustomProfileExcludeDataSourceModel]            `tfsdk:"exclude" json:"exclude,computed"`
	FallbackDomains                      customfield.NestedObjectList[ZeroTrustDeviceCustomProfileFallbackDomainsDataSourceModel]    `tfsdk:"fallback_domains" json:"fallback_domains,computed"`

	Include         customfield.NestedObjectList[ZeroTrustDeviceCustomProfileIncludeDataSourceModel]     `tfsdk:"include" json:"include,computed"`
	ServiceModeV2   customfield.NestedObject[ZeroTrustDeviceCustomProfileServiceModeV2DataSourceModel]   `tfsdk:"service_mode_v2" json:"service_mode_v2,computed"`
	TargetTests     customfield.NestedObjectList[ZeroTrustDeviceCustomProfileTargetTestsDataSourceModel] `tfsdk:"target_tests" json:"target_tests,computed"`
	VirtualNetworks customfield.NestedObject[ZeroTrustDeviceCustomProfileVirtualNetworksDataSourceModel] `tfsdk:"virtual_networks" json:"virtual_networks,computed"`
	Filter          *ZeroTrustDeviceCustomProfileFindOneByDataSourceModel                                `tfsdk:"filter"`
}

func (m *ZeroTrustDeviceCustomProfileDataSourceModel) toReadParams(_ context.Context) (params zero_trust.DevicePolicyCustomGetParams, diags diag.Diagnostics) {
	params = zero_trust.DevicePolicyCustomGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

func (m *ZeroTrustDeviceCustomProfileDataSourceModel) toListParams(_ context.Context) (params zero_trust.DevicePolicyCustomListParams, diags diag.Diagnostics) {
	params = zero_trust.DevicePolicyCustomListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Filter.ProfileType.IsNull() {
		params.ProfileType = cloudflare.F(zero_trust.DevicePolicyCustomListParamsProfileType(m.Filter.ProfileType.ValueString()))
	}

	return
}

type ZeroTrustDeviceCustomProfileBrowserExtensionConfigDataSourceModel struct {
	ProxyControl types.String `tfsdk:"proxy_control" json:"proxy_control,computed"`
	ProxyEnabled types.Bool   `tfsdk:"proxy_enabled" json:"proxy_enabled,computed"`
}

type ZeroTrustDeviceCustomProfileDNSSearchSuffixesDataSourceModel struct {
	Suffix      types.String `tfsdk:"suffix" json:"suffix,computed"`
	Description types.String `tfsdk:"description" json:"description,computed"`
}

type ZeroTrustDeviceCustomProfileExcludeDataSourceModel struct {
	Address     types.String `tfsdk:"address" json:"address,computed"`
	Description types.String `tfsdk:"description" json:"description,computed"`
	Host        types.String `tfsdk:"host" json:"host,computed"`
}

type ZeroTrustDeviceCustomProfileFallbackDomainsDataSourceModel struct {
	Suffix      types.String                   `tfsdk:"suffix" json:"suffix,computed"`
	Description types.String                   `tfsdk:"description" json:"description,computed"`
	DNSServer   customfield.List[types.String] `tfsdk:"dns_server" json:"dns_server,computed"`
}

type ZeroTrustDeviceCustomProfileGlobalAccelerationDataSourceModel struct {
	APIEndpoints        customfield.List[types.String] `tfsdk:"api_endpoints" json:"api_endpoints,computed"`
	Enabled             types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	MasqueEndpoints     customfield.List[types.String] `tfsdk:"masque_endpoints" json:"masque_endpoints,computed"`
	WireguardEndpoints  customfield.List[types.String] `tfsdk:"wireguard_endpoints" json:"wireguard_endpoints,computed"`
	AllowManualOverride types.Bool                     `tfsdk:"allow_manual_override" json:"allow_manual_override,computed"`
	Autoswitch          types.Bool                     `tfsdk:"autoswitch" json:"autoswitch,computed"`
}

type ZeroTrustDeviceCustomProfileIncludeDataSourceModel struct {
	Address     types.String `tfsdk:"address" json:"address,computed"`
	Description types.String `tfsdk:"description" json:"description,computed"`
	Host        types.String `tfsdk:"host" json:"host,computed"`
}

type ZeroTrustDeviceCustomProfileServiceModeV2DataSourceModel struct {
	Mode types.String  `tfsdk:"mode" json:"mode,computed"`
	Port types.Float64 `tfsdk:"port" json:"port,computed"`
}

type ZeroTrustDeviceCustomProfileTargetTestsDataSourceModel struct {
	ID   types.String `tfsdk:"id" json:"id,computed"`
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type ZeroTrustDeviceCustomProfileVirtualNetworksDataSourceModel struct {
	Allowed customfield.List[types.String] `tfsdk:"allowed" json:"allowed,computed"`
	Default types.String                   `tfsdk:"default" json:"default,computed"`
}

type ZeroTrustDeviceCustomProfileFindOneByDataSourceModel struct {
	ProfileType types.String `tfsdk:"profile_type" query:"profile_type,computed_optional"`
}
