// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package connectivity_directory_service

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/connectivity"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ConnectivityDirectoryServicesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[ConnectivityDirectoryServicesResultDataSourceModel] `json:"result,computed"`
}

type ConnectivityDirectoryServicesDataSourceModel struct {
	AccountID types.String                                                                     `tfsdk:"account_id" path:"account_id,optional"`
	Type      types.String                                                                     `tfsdk:"type" query:"type,optional"`
	MaxItems  types.Int64                                                                      `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[ConnectivityDirectoryServicesResultDataSourceModel] `tfsdk:"result"`
}

func (m *ConnectivityDirectoryServicesDataSourceModel) toListParams(_ context.Context) (params connectivity.DirectoryServiceListParams, diags diag.Diagnostics) {
	params = connectivity.DirectoryServiceListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Type.IsNull() {
		params.Type = cloudflare.F(connectivity.DirectoryServiceListParamsType(m.Type.ValueString()))
	}

	return
}

type ConnectivityDirectoryServicesResultDataSourceModel struct {
	Host        customfield.NestedObject[ConnectivityDirectoryServicesHostDataSourceModel]        `tfsdk:"host" json:"host,computed"`
	Name        types.String                                                                      `tfsdk:"name" json:"name,computed"`
	Type        types.String                                                                      `tfsdk:"type" json:"type,computed"`
	CreatedAt   timetypes.RFC3339                                                                 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	HTTPPort    types.Int64                                                                       `tfsdk:"http_port" json:"http_port,computed"`
	HTTPSPort   types.Int64                                                                       `tfsdk:"https_port" json:"https_port,computed"`
	ServiceID   types.String                                                                      `tfsdk:"service_id" json:"service_id,computed"`
	TLSSettings customfield.NestedObject[ConnectivityDirectoryServicesTLSSettingsDataSourceModel] `tfsdk:"tls_settings" json:"tls_settings,computed"`
	UpdatedAt   timetypes.RFC3339                                                                 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	AppProtocol types.String                                                                      `tfsdk:"app_protocol" json:"app_protocol,computed"`
	TCPPort     types.Int64                                                                       `tfsdk:"tcp_port" json:"tcp_port,computed"`
}

type ConnectivityDirectoryServicesHostDataSourceModel struct {
	IPV4            types.String                                                                              `tfsdk:"ipv4" json:"ipv4,computed"`
	Network         customfield.NestedObject[ConnectivityDirectoryServicesHostNetworkDataSourceModel]         `tfsdk:"network" json:"network,computed"`
	IPV6            types.String                                                                              `tfsdk:"ipv6" json:"ipv6,computed"`
	Hostname        types.String                                                                              `tfsdk:"hostname" json:"hostname,computed"`
	ResolverNetwork customfield.NestedObject[ConnectivityDirectoryServicesHostResolverNetworkDataSourceModel] `tfsdk:"resolver_network" json:"resolver_network,computed"`
}

type ConnectivityDirectoryServicesHostNetworkDataSourceModel struct {
	TunnelID types.String `tfsdk:"tunnel_id" json:"tunnel_id,computed"`
}

type ConnectivityDirectoryServicesHostResolverNetworkDataSourceModel struct {
	TunnelID    types.String                   `tfsdk:"tunnel_id" json:"tunnel_id,computed"`
	ResolverIPs customfield.List[types.String] `tfsdk:"resolver_ips" json:"resolver_ips,computed"`
}

type ConnectivityDirectoryServicesTLSSettingsDataSourceModel struct {
	CERTVerificationMode types.String `tfsdk:"cert_verification_mode" json:"cert_verification_mode,computed"`
	CertificateAuthority types.String `tfsdk:"certificate_authority" json:"certificate_authority,computed"`
	ClientCertificate    types.String `tfsdk:"client_certificate" json:"client_certificate,computed"`
}
