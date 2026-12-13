// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_device_custom_profile

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustDeviceCustomProfileResultEnvelope struct {
	Result ZeroTrustDeviceCustomProfileModel `json:"result"`
}

type ZeroTrustDeviceCustomProfileModel struct {
	ID                                   types.String                                                                     `tfsdk:"id" json:"-,computed"`
	PolicyID                             types.String                                                                     `tfsdk:"policy_id" json:"policy_id,computed"`
	AccountID                            types.String                                                                     `tfsdk:"account_id" path:"account_id,required"`
	Match                                types.String                                                                     `tfsdk:"match" json:"match,optional"`
	Name                                 types.String                                                                     `tfsdk:"name" json:"name,required"`
	Precedence                           types.Float64                                                                    `tfsdk:"precedence" json:"precedence,computed_optional"`
	LANAllowMinutes                      types.Float64                                                                    `tfsdk:"lan_allow_minutes" json:"lan_allow_minutes,optional"`
	LANAllowSubnetSize                   types.Float64                                                                    `tfsdk:"lan_allow_subnet_size" json:"lan_allow_subnet_size,optional"`
	AlwaysExclude                        *[]*map[string]jsontypes.Normalized                                              `tfsdk:"always_exclude" json:"always_exclude,optional,no_refresh"`
	AlwaysInclude                        *[]*map[string]jsontypes.Normalized                                              `tfsdk:"always_include" json:"always_include,optional,no_refresh"`
	SpeedTestSettings                    *map[string]jsontypes.Normalized                                                 `tfsdk:"speed_test_settings" json:"speed_test_settings,optional,no_refresh"`
	BrowserExtensionConfig               *ZeroTrustDeviceCustomProfileBrowserExtensionConfigModel                         `tfsdk:"browser_extension_config" json:"browser_extension_config,optional"`
	VirtualNetworks                      *ZeroTrustDeviceCustomProfileVirtualNetworksModel                                `tfsdk:"virtual_networks" json:"virtual_networks,optional"`
	AllowModeSwitch                      types.Bool                                                                       `tfsdk:"allow_mode_switch" json:"allow_mode_switch,computed_optional"`
	AllowUpdates                         types.Bool                                                                       `tfsdk:"allow_updates" json:"allow_updates,computed_optional"`
	AllowedToLeave                       types.Bool                                                                       `tfsdk:"allowed_to_leave" json:"allowed_to_leave,computed_optional"`
	AutoConnect                          types.Float64                                                                    `tfsdk:"auto_connect" json:"auto_connect,computed_optional"`
	CaptivePortal                        types.Float64                                                                    `tfsdk:"captive_portal" json:"captive_portal,computed_optional"`
	Default                              types.Bool                                                                       `tfsdk:"default" json:"default,computed"`
	Description                          types.String                                                                     `tfsdk:"description" json:"description,computed_optional"`
	DisableAutoFallback                  types.Bool                                                                       `tfsdk:"disable_auto_fallback" json:"disable_auto_fallback,computed_optional"`
	EnableDeviceCredentialAuthentication types.Bool                                                                       `tfsdk:"enable_device_credential_authentication" json:"enable_device_credential_authentication,computed_optional"`
	EnableNetbt                          types.Bool                                                                       `tfsdk:"enable_netbt" json:"enable_netbt,computed_optional"`
	Enabled                              types.Bool                                                                       `tfsdk:"enabled" json:"enabled,computed_optional"`
	ExcludeOfficeIPs                     types.Bool                                                                       `tfsdk:"exclude_office_ips" json:"exclude_office_ips,computed_optional"`
	ProfileType                          types.String                                                                     `tfsdk:"profile_type" json:"profile_type,computed_optional"`
	RegisterInterfaceIPWithDNS           types.Bool                                                                       `tfsdk:"register_interface_ip_with_dns" json:"register_interface_ip_with_dns,computed_optional"`
	SccmVpnBoundarySupport               types.Bool                                                                       `tfsdk:"sccm_vpn_boundary_support" json:"sccm_vpn_boundary_support,computed_optional"`
	SupportURL                           types.String                                                                     `tfsdk:"support_url" json:"support_url,computed_optional"`
	SwitchLocked                         types.Bool                                                                       `tfsdk:"switch_locked" json:"switch_locked,computed_optional"`
	TunnelProtocol                       types.String                                                                     `tfsdk:"tunnel_protocol" json:"tunnel_protocol,computed_optional"`
	UninstallProtection                  types.Bool                                                                       `tfsdk:"uninstall_protection" json:"uninstall_protection,computed_optional"`
	DNSSearchSuffixes                    customfield.NestedObjectList[ZeroTrustDeviceCustomProfileDNSSearchSuffixesModel] `tfsdk:"dns_search_suffixes" json:"dns_search_suffixes,computed_optional"`
	Exclude                              customfield.NestedObjectList[ZeroTrustDeviceCustomProfileExcludeModel]           `tfsdk:"exclude" json:"exclude,computed_optional"`
	GlobalAcceleration                   *ZeroTrustDeviceCustomProfileGlobalAccelerationModel                             `tfsdk:"global_acceleration" json:"global_acceleration,optional"`
	Include                              customfield.NestedObjectList[ZeroTrustDeviceCustomProfileIncludeModel]           `tfsdk:"include" json:"include,computed_optional"`
	ServiceModeV2                        customfield.NestedObject[ZeroTrustDeviceCustomProfileServiceModeV2Model]         `tfsdk:"service_mode_v2" json:"service_mode_v2,computed_optional"`
	GatewayUniqueID                      types.String                                                                     `tfsdk:"gateway_unique_id" json:"gateway_unique_id,computed"`
	FallbackDomains                      customfield.NestedObjectList[ZeroTrustDeviceCustomProfileFallbackDomainsModel]   `tfsdk:"fallback_domains" json:"fallback_domains,computed"`
	TargetTests                          customfield.NestedObjectList[ZeroTrustDeviceCustomProfileTargetTestsModel]       `tfsdk:"target_tests" json:"target_tests,computed"`
}

func (m ZeroTrustDeviceCustomProfileModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ZeroTrustDeviceCustomProfileModel) MarshalJSONForUpdate(state ZeroTrustDeviceCustomProfileModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type ZeroTrustDeviceCustomProfileBrowserExtensionConfigModel struct {
	ProxyControl types.String `tfsdk:"proxy_control" json:"proxy_control,required"`
	ProxyEnabled types.Bool   `tfsdk:"proxy_enabled" json:"proxy_enabled,required"`
}

type ZeroTrustDeviceCustomProfileVirtualNetworksModel struct {
	Allowed *[]types.String `tfsdk:"allowed" json:"allowed,required"`
	Default types.String    `tfsdk:"default" json:"default,required"`
}

type ZeroTrustDeviceCustomProfileDNSSearchSuffixesModel struct {
	Suffix      types.String `tfsdk:"suffix" json:"suffix,required"`
	Description types.String `tfsdk:"description" json:"description,computed_optional"`
}

type ZeroTrustDeviceCustomProfileExcludeModel struct {
	Address     types.String `tfsdk:"address" json:"address,computed_optional"`
	Description types.String `tfsdk:"description" json:"description,computed_optional"`
	Host        types.String `tfsdk:"host" json:"host,computed_optional"`
}

type ZeroTrustDeviceCustomProfileGlobalAccelerationModel struct {
	APIEndpoints        *[]types.String `tfsdk:"api_endpoints" json:"api_endpoints,required"`
	Enabled             types.Bool      `tfsdk:"enabled" json:"enabled,required"`
	MasqueEndpoints     *[]types.String `tfsdk:"masque_endpoints" json:"masque_endpoints,required"`
	WireguardEndpoints  *[]types.String `tfsdk:"wireguard_endpoints" json:"wireguard_endpoints,required"`
	AllowManualOverride types.Bool      `tfsdk:"allow_manual_override" json:"allow_manual_override,computed_optional"`
	Autoswitch          types.Bool      `tfsdk:"autoswitch" json:"autoswitch,computed_optional"`
}

type ZeroTrustDeviceCustomProfileIncludeModel struct {
	Address     types.String `tfsdk:"address" json:"address,computed_optional"`
	Description types.String `tfsdk:"description" json:"description,computed_optional"`
	Host        types.String `tfsdk:"host" json:"host,computed_optional"`
}

type ZeroTrustDeviceCustomProfileServiceModeV2Model struct {
	Mode types.String  `tfsdk:"mode" json:"mode,computed_optional"`
	Port types.Float64 `tfsdk:"port" json:"port,computed_optional"`
}

type ZeroTrustDeviceCustomProfileFallbackDomainsModel struct {
	Suffix      types.String                   `tfsdk:"suffix" json:"suffix,computed"`
	Description types.String                   `tfsdk:"description" json:"description,computed"`
	DNSServer   customfield.List[types.String] `tfsdk:"dns_server" json:"dns_server,computed"`
}

type ZeroTrustDeviceCustomProfileTargetTestsModel struct {
	ID   types.String `tfsdk:"id" json:"id,computed"`
	Name types.String `tfsdk:"name" json:"name,computed"`
}
