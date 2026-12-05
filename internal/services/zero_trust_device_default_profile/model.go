// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_device_default_profile

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustDeviceDefaultProfileResultEnvelope struct {
	Result ZeroTrustDeviceDefaultProfileModel `json:"result"`
}

type ZeroTrustDeviceDefaultProfileModel struct {
	ID                                   types.String                                                                      `tfsdk:"id" json:"-,computed"`
	AccountID                            types.String                                                                      `tfsdk:"account_id" path:"account_id,required"`
	Description                          types.String                                                                      `tfsdk:"description" json:"description,optional"`
	LANAllowMinutes                      types.Float64                                                                     `tfsdk:"lan_allow_minutes" json:"lan_allow_minutes,optional,no_refresh"`
	LANAllowSubnetSize                   types.Float64                                                                     `tfsdk:"lan_allow_subnet_size" json:"lan_allow_subnet_size,optional,no_refresh"`
	AlwaysExclude                        *[]*map[string]jsontypes.Normalized                                               `tfsdk:"always_exclude" json:"always_exclude,optional,no_refresh"`
	AlwaysInclude                        *[]*map[string]jsontypes.Normalized                                               `tfsdk:"always_include" json:"always_include,optional,no_refresh"`
	SpeedTestSettings                    *map[string]jsontypes.Normalized                                                  `tfsdk:"speed_test_settings" json:"speed_test_settings,optional,no_refresh"`
	GlobalAcceleration                   *ZeroTrustDeviceDefaultProfileGlobalAccelerationModel                             `tfsdk:"global_acceleration" json:"global_acceleration,optional"`
	VirtualNetworks                      *ZeroTrustDeviceDefaultProfileVirtualNetworksModel                                `tfsdk:"virtual_networks" json:"virtual_networks,optional"`
	AllowModeSwitch                      types.Bool                                                                        `tfsdk:"allow_mode_switch" json:"allow_mode_switch,computed_optional"`
	AllowUpdates                         types.Bool                                                                        `tfsdk:"allow_updates" json:"allow_updates,computed_optional"`
	AllowedToLeave                       types.Bool                                                                        `tfsdk:"allowed_to_leave" json:"allowed_to_leave,computed_optional"`
	AutoConnect                          types.Float64                                                                     `tfsdk:"auto_connect" json:"auto_connect,computed_optional"`
	CaptivePortal                        types.Float64                                                                     `tfsdk:"captive_portal" json:"captive_portal,computed_optional"`
	DisableAutoFallback                  types.Bool                                                                        `tfsdk:"disable_auto_fallback" json:"disable_auto_fallback,computed_optional"`
	EnableDeviceCredentialAuthentication types.Bool                                                                        `tfsdk:"enable_device_credential_authentication" json:"enable_device_credential_authentication,computed_optional"`
	EnableNetbt                          types.Bool                                                                        `tfsdk:"enable_netbt" json:"enable_netbt,computed_optional"`
	ExcludeOfficeIPs                     types.Bool                                                                        `tfsdk:"exclude_office_ips" json:"exclude_office_ips,computed_optional"`
	RegisterInterfaceIPWithDNS           types.Bool                                                                        `tfsdk:"register_interface_ip_with_dns" json:"register_interface_ip_with_dns,computed_optional"`
	SccmVpnBoundarySupport               types.Bool                                                                        `tfsdk:"sccm_vpn_boundary_support" json:"sccm_vpn_boundary_support,computed_optional"`
	SupportURL                           types.String                                                                      `tfsdk:"support_url" json:"support_url,computed_optional"`
	SwitchLocked                         types.Bool                                                                        `tfsdk:"switch_locked" json:"switch_locked,computed_optional"`
	TunnelProtocol                       types.String                                                                      `tfsdk:"tunnel_protocol" json:"tunnel_protocol,computed_optional"`
	UninstallProtection                  types.Bool                                                                        `tfsdk:"uninstall_protection" json:"uninstall_protection,computed_optional"`
	DNSSearchSuffixes                    customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileDNSSearchSuffixesModel] `tfsdk:"dns_search_suffixes" json:"dns_search_suffixes,computed_optional"`
	Exclude                              customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileExcludeModel]           `tfsdk:"exclude" json:"exclude,computed_optional"`
	Include                              customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileIncludeModel]           `tfsdk:"include" json:"include,computed_optional"`
	ServiceModeV2                        customfield.NestedObject[ZeroTrustDeviceDefaultProfileServiceModeV2Model]         `tfsdk:"service_mode_v2" json:"service_mode_v2,computed_optional"`
	Default                              types.Bool                                                                        `tfsdk:"default" json:"default,computed"`
	Enabled                              types.Bool                                                                        `tfsdk:"enabled" json:"enabled,computed"`
	GatewayUniqueID                      types.String                                                                      `tfsdk:"gateway_unique_id" json:"gateway_unique_id,computed"`
	PolicyID                             types.String                                                                      `tfsdk:"policy_id" json:"policy_id,computed"`
	ProfileType                          types.String                                                                      `tfsdk:"profile_type" json:"profile_type,computed"`
	FallbackDomains                      customfield.NestedObjectList[ZeroTrustDeviceDefaultProfileFallbackDomainsModel]   `tfsdk:"fallback_domains" json:"fallback_domains,computed"`
}

func (m ZeroTrustDeviceDefaultProfileModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ZeroTrustDeviceDefaultProfileModel) MarshalJSONForUpdate(state ZeroTrustDeviceDefaultProfileModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type ZeroTrustDeviceDefaultProfileVirtualNetworksModel struct {
	Allowed *[]types.String `tfsdk:"allowed" json:"allowed,optional"`
	Default types.String    `tfsdk:"default" json:"default,optional"`
}

type ZeroTrustDeviceDefaultProfileDNSSearchSuffixesModel struct {
	Suffix      types.String `tfsdk:"suffix" json:"suffix,required"`
	Description types.String `tfsdk:"description" json:"description,computed_optional"`
}

type ZeroTrustDeviceDefaultProfileExcludeModel struct {
	Address     types.String `tfsdk:"address" json:"address,optional"`
	Description types.String `tfsdk:"description" json:"description,optional"`
	Host        types.String `tfsdk:"host" json:"host,optional"`
}

type ZeroTrustDeviceDefaultProfileGlobalAccelerationModel struct {
	APIEndpoints        *[]types.String `tfsdk:"api_endpoints" json:"api_endpoints,required"`
	Enabled             types.Bool      `tfsdk:"enabled" json:"enabled,required"`
	MasqueEndpoints     *[]types.String `tfsdk:"masque_endpoints" json:"masque_endpoints,required"`
	WireguardEndpoints  *[]types.String `tfsdk:"wireguard_endpoints" json:"wireguard_endpoints,required"`
	AllowManualOverride types.Bool      `tfsdk:"allow_manual_override" json:"allow_manual_override,computed_optional"`
	Autoswitch          types.Bool      `tfsdk:"autoswitch" json:"autoswitch,computed_optional"`
}

type ZeroTrustDeviceDefaultProfileIncludeModel struct {
	Address     types.String `tfsdk:"address" json:"address,optional"`
	Description types.String `tfsdk:"description" json:"description,optional"`
	Host        types.String `tfsdk:"host" json:"host,optional"`
}

type ZeroTrustDeviceDefaultProfileServiceModeV2Model struct {
	Mode types.String  `tfsdk:"mode" json:"mode,optional"`
	Port types.Float64 `tfsdk:"port" json:"port,optional"`
}

type ZeroTrustDeviceDefaultProfileFallbackDomainsModel struct {
	Suffix      types.String                   `tfsdk:"suffix" json:"suffix,computed"`
	Description types.String                   `tfsdk:"description" json:"description,computed"`
	DNSServer   customfield.List[types.String] `tfsdk:"dns_server" json:"dns_server,computed"`
}
