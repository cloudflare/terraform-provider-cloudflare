// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package hyperdrive_config

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/hyperdrive"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type HyperdriveConfigResultDataSourceEnvelope struct {
	Result HyperdriveConfigDataSourceModel `json:"result,computed"`
}

type HyperdriveConfigDataSourceModel struct {
	ID                    types.String                                                         `tfsdk:"id" path:"hyperdrive_id,computed"`
	HyperdriveID          types.String                                                         `tfsdk:"hyperdrive_id" path:"hyperdrive_id,required"`
	AccountID             types.String                                                         `tfsdk:"account_id" path:"account_id,optional"`
	CreatedOn             timetypes.RFC3339                                                    `tfsdk:"created_on" json:"created_on,computed" format:"date-time"`
	ModifiedOn            timetypes.RFC3339                                                    `tfsdk:"modified_on" json:"modified_on,computed" format:"date-time"`
	Name                  types.String                                                         `tfsdk:"name" json:"name,computed"`
	OriginConnectionLimit types.Int64                                                          `tfsdk:"origin_connection_limit" json:"origin_connection_limit,computed"`
	RestartedOn           timetypes.RFC3339                                                    `tfsdk:"restarted_on" json:"restarted_on,computed" format:"date-time"`
	Caching               customfield.NestedObject[HyperdriveConfigCachingDataSourceModel]     `tfsdk:"caching" json:"caching,computed"`
	Integration           customfield.NestedObject[HyperdriveConfigIntegrationDataSourceModel] `tfsdk:"integration" json:"integration,computed"`
	MTLS                  customfield.NestedObject[HyperdriveConfigMTLSDataSourceModel]        `tfsdk:"mtls" json:"mtls,computed"`
	Origin                customfield.NestedObject[HyperdriveConfigOriginDataSourceModel]      `tfsdk:"origin" json:"origin,computed"`
}

func (m *HyperdriveConfigDataSourceModel) toReadParams(_ context.Context) (params hyperdrive.ConfigGetParams, diags diag.Diagnostics) {
	params = hyperdrive.ConfigGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

type HyperdriveConfigCachingDataSourceModel struct {
	Disabled             types.Bool  `tfsdk:"disabled" json:"disabled,computed"`
	MaxAge               types.Int64 `tfsdk:"max_age" json:"max_age,computed"`
	StaleWhileRevalidate types.Int64 `tfsdk:"stale_while_revalidate" json:"stale_while_revalidate,computed"`
}

type HyperdriveConfigIntegrationDataSourceModel struct {
	DatabaseBranchName       types.String `tfsdk:"database_branch_name" json:"database_branch_name,computed"`
	DatabaseName             types.String `tfsdk:"database_name" json:"database_name,computed"`
	OrganizationName         types.String `tfsdk:"organization_name" json:"organization_name,computed"`
	HyperdriveConfigProvider types.String `tfsdk:"hyperdrive_config_provider" json:"provider,computed"`
	Scheme                   types.String `tfsdk:"scheme" json:"scheme,computed"`
	CustomDatabaseName       types.String `tfsdk:"custom_database_name" json:"custom_database_name,computed"`
}

type HyperdriveConfigMTLSDataSourceModel struct {
	CACertificateID   types.String `tfsdk:"ca_certificate_id" json:"ca_certificate_id,computed"`
	MTLSCertificateID types.String `tfsdk:"mtls_certificate_id" json:"mtls_certificate_id,computed"`
	Sslmode           types.String `tfsdk:"sslmode" json:"sslmode,computed"`
}

type HyperdriveConfigOriginDataSourceModel struct {
	Database           types.String `tfsdk:"database" json:"database,computed"`
	Host               types.String `tfsdk:"host" json:"host,computed"`
	Password           types.String `tfsdk:"password" json:"password,computed"`
	Port               types.Int64  `tfsdk:"port" json:"port,computed"`
	Scheme             types.String `tfsdk:"scheme" json:"scheme,computed"`
	User               types.String `tfsdk:"user" json:"user,computed"`
	AccessClientID     types.String `tfsdk:"access_client_id" json:"access_client_id,computed"`
	AccessClientSecret types.String `tfsdk:"access_client_secret" json:"access_client_secret,computed"`
	ServiceID          types.String `tfsdk:"service_id" json:"service_id,computed"`
}
