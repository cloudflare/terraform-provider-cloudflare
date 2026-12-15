// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_device_posture_rule

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zero_trust"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ZeroTrustDevicePostureRuleResultDataSourceEnvelope struct {
	Result ZeroTrustDevicePostureRuleDataSourceModel `json:"result,computed"`
}

type ZeroTrustDevicePostureRuleDataSourceModel struct {
	ID          types.String                                                                 `tfsdk:"id" path:"rule_id,computed"`
	RuleID      types.String                                                                 `tfsdk:"rule_id" path:"rule_id,required"`
	AccountID   types.String                                                                 `tfsdk:"account_id" path:"account_id,optional"`
	Description types.String                                                                 `tfsdk:"description" json:"description,computed"`
	Enabled     types.Bool                                                                   `tfsdk:"enabled" json:"enabled,computed"`
	Expiration  types.String                                                                 `tfsdk:"expiration" json:"expiration,computed"`
	Name        types.String                                                                 `tfsdk:"name" json:"name,computed"`
	Schedule    types.String                                                                 `tfsdk:"schedule" json:"schedule,computed"`
	Type        types.String                                                                 `tfsdk:"type" json:"type,computed"`
	Input       customfield.NestedObject[ZeroTrustDevicePostureRuleInputDataSourceModel]     `tfsdk:"input" json:"input,computed"`
	Match       customfield.NestedObjectList[ZeroTrustDevicePostureRuleMatchDataSourceModel] `tfsdk:"match" json:"match,computed"`
}

func (m *ZeroTrustDevicePostureRuleDataSourceModel) toReadParams(_ context.Context) (params zero_trust.DevicePostureGetParams, diags diag.Diagnostics) {
	params = zero_trust.DevicePostureGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

type ZeroTrustDevicePostureRuleInputDataSourceModel struct {
	OperatingSystem         types.String                                                                                 `tfsdk:"operating_system" json:"operating_system,computed"`
	Path                    types.String                                                                                 `tfsdk:"path" json:"path,computed"`
	Exists                  types.Bool                                                                                   `tfsdk:"exists" json:"exists,computed"`
	Sha256                  types.String                                                                                 `tfsdk:"sha256" json:"sha256,computed"`
	Thumbprint              types.String                                                                                 `tfsdk:"thumbprint" json:"thumbprint,computed"`
	ID                      types.String                                                                                 `tfsdk:"id" json:"id,computed"`
	Domain                  types.String                                                                                 `tfsdk:"domain" json:"domain,computed"`
	Operator                types.String                                                                                 `tfsdk:"operator" json:"operator,computed"`
	Version                 types.String                                                                                 `tfsdk:"version" json:"version,computed"`
	OSDistroName            types.String                                                                                 `tfsdk:"os_distro_name" json:"os_distro_name,computed"`
	OSDistroRevision        types.String                                                                                 `tfsdk:"os_distro_revision" json:"os_distro_revision,computed"`
	OSVersionExtra          types.String                                                                                 `tfsdk:"os_version_extra" json:"os_version_extra,computed"`
	Enabled                 types.Bool                                                                                   `tfsdk:"enabled" json:"enabled,computed"`
	CheckDisks              customfield.List[types.String]                                                               `tfsdk:"check_disks" json:"checkDisks,computed"`
	RequireAll              types.Bool                                                                                   `tfsdk:"require_all" json:"requireAll,computed"`
	CertificateID           types.String                                                                                 `tfsdk:"certificate_id" json:"certificate_id,computed"`
	Cn                      types.String                                                                                 `tfsdk:"cn" json:"cn,computed"`
	CheckPrivateKey         types.Bool                                                                                   `tfsdk:"check_private_key" json:"check_private_key,computed"`
	ExtendedKeyUsage        customfield.List[types.String]                                                               `tfsdk:"extended_key_usage" json:"extended_key_usage,computed"`
	Locations               customfield.NestedObject[ZeroTrustDevicePostureRuleInputLocationsDataSourceModel]            `tfsdk:"locations" json:"locations,computed"`
	SubjectAlternativeNames customfield.List[types.String]                                                               `tfsdk:"subject_alternative_names" json:"subject_alternative_names,computed"`
	SystemExtensions        customfield.NestedObjectList[ZeroTrustDevicePostureRuleInputSystemExtensionsDataSourceModel] `tfsdk:"system_extensions" json:"system_extensions,computed"`
	UpdateWindowDays        types.Float64                                                                                `tfsdk:"update_window_days" json:"update_window_days,computed"`
	ComplianceStatus        types.String                                                                                 `tfsdk:"compliance_status" json:"compliance_status,computed"`
	ConnectionID            types.String                                                                                 `tfsdk:"connection_id" json:"connection_id,computed"`
	LastSeen                types.String                                                                                 `tfsdk:"last_seen" json:"last_seen,computed"`
	OS                      types.String                                                                                 `tfsdk:"os" json:"os,computed"`
	Overall                 types.String                                                                                 `tfsdk:"overall" json:"overall,computed"`
	SensorConfig            types.String                                                                                 `tfsdk:"sensor_config" json:"sensor_config,computed"`
	State                   types.String                                                                                 `tfsdk:"state" json:"state,computed"`
	VersionOperator         types.String                                                                                 `tfsdk:"version_operator" json:"versionOperator,computed"`
	AuthState               customfield.List[types.String]                                                               `tfsdk:"auth_state" json:"auth_state,computed"`
	CountOperator           types.String                                                                                 `tfsdk:"count_operator" json:"countOperator,computed"`
	IssueCount              types.String                                                                                 `tfsdk:"issue_count" json:"issue_count,computed"`
	EidLastSeen             types.String                                                                                 `tfsdk:"eid_last_seen" json:"eid_last_seen,computed"`
	RiskLevel               types.String                                                                                 `tfsdk:"risk_level" json:"risk_level,computed"`
	ScoreOperator           types.String                                                                                 `tfsdk:"score_operator" json:"scoreOperator,computed"`
	TotalScore              types.Float64                                                                                `tfsdk:"total_score" json:"total_score,computed"`
	ActiveThreats           types.Float64                                                                                `tfsdk:"active_threats" json:"active_threats,computed"`
	Infected                types.Bool                                                                                   `tfsdk:"infected" json:"infected,computed"`
	IsActive                types.Bool                                                                                   `tfsdk:"is_active" json:"is_active,computed"`
	NetworkStatus           types.String                                                                                 `tfsdk:"network_status" json:"network_status,computed"`
	OperationalState        types.String                                                                                 `tfsdk:"operational_state" json:"operational_state,computed"`
	Score                   types.Float64                                                                                `tfsdk:"score" json:"score,computed"`
}

type ZeroTrustDevicePostureRuleInputLocationsDataSourceModel struct {
	Paths       customfield.List[types.String] `tfsdk:"paths" json:"paths,computed"`
	TrustStores customfield.List[types.String] `tfsdk:"trust_stores" json:"trust_stores,computed"`
}

type ZeroTrustDevicePostureRuleInputSystemExtensionsDataSourceModel struct {
	BundleID types.String `tfsdk:"bundle_id" json:"bundle_id,computed"`
	TeamID   types.String `tfsdk:"team_id" json:"team_id,computed"`
}

type ZeroTrustDevicePostureRuleMatchDataSourceModel struct {
	Platform types.String `tfsdk:"platform" json:"platform,computed"`
}
