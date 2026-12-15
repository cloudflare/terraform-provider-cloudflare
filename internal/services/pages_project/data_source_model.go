// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pages_project

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/pages"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type PagesProjectResultDataSourceEnvelope struct {
	Result PagesProjectDataSourceModel `json:"result,computed"`
}

type PagesProjectDataSourceModel struct {
	ID                    types.String                                                               `tfsdk:"id" path:"project_name,computed"`
	ProjectName           types.String                                                               `tfsdk:"project_name" path:"project_name,required"`
	AccountID             types.String                                                               `tfsdk:"account_id" path:"account_id,optional"`
	CreatedOn             timetypes.RFC3339                                                          `tfsdk:"created_on" json:"created_on,computed" format:"date-time"`
	Framework             types.String                                                               `tfsdk:"framework" json:"framework,computed"`
	FrameworkVersion      types.String                                                               `tfsdk:"framework_version" json:"framework_version,computed"`
	Name                  types.String                                                               `tfsdk:"name" json:"name,computed"`
	PreviewScriptName     types.String                                                               `tfsdk:"preview_script_name" json:"preview_script_name,computed"`
	ProductionBranch      types.String                                                               `tfsdk:"production_branch" json:"production_branch,computed"`
	ProductionScriptName  types.String                                                               `tfsdk:"production_script_name" json:"production_script_name,computed"`
	Subdomain             types.String                                                               `tfsdk:"subdomain" json:"subdomain,computed"`
	UsesFunctions         types.Bool                                                                 `tfsdk:"uses_functions" json:"uses_functions,computed"`
	Domains               customfield.List[types.String]                                             `tfsdk:"domains" json:"domains,computed"`
	BuildConfig           customfield.NestedObject[PagesProjectBuildConfigDataSourceModel]           `tfsdk:"build_config" json:"build_config,computed"`
	BuildImageAutoUpgrade customfield.NestedObject[PagesProjectBuildImageAutoUpgradeDataSourceModel] `tfsdk:"build_image_auto_upgrade" json:"build_image_auto_upgrade,computed"`
	CanonicalDeployment   customfield.NestedObject[PagesProjectCanonicalDeploymentDataSourceModel]   `tfsdk:"canonical_deployment" json:"canonical_deployment,computed"`
	DeploymentConfigs     customfield.NestedObject[PagesProjectDeploymentConfigsDataSourceModel]     `tfsdk:"deployment_configs" json:"deployment_configs,computed"`
	LatestDeployment      customfield.NestedObject[PagesProjectLatestDeploymentDataSourceModel]      `tfsdk:"latest_deployment" json:"latest_deployment,computed"`
	Source                customfield.NestedObject[PagesProjectSourceDataSourceModel]                `tfsdk:"source" json:"source,computed"`
}

func (m *PagesProjectDataSourceModel) toReadParams(_ context.Context) (params pages.ProjectGetParams, diags diag.Diagnostics) {
	params = pages.ProjectGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}

type PagesProjectBuildConfigDataSourceModel struct {
	WebAnalyticsTag   types.String `tfsdk:"web_analytics_tag" json:"web_analytics_tag,computed"`
	WebAnalyticsToken types.String `tfsdk:"web_analytics_token" json:"web_analytics_token,computed"`
	BuildCaching      types.Bool   `tfsdk:"build_caching" json:"build_caching,computed"`
	BuildCommand      types.String `tfsdk:"build_command" json:"build_command,computed"`
	DestinationDir    types.String `tfsdk:"destination_dir" json:"destination_dir,computed"`
	RootDir           types.String `tfsdk:"root_dir" json:"root_dir,computed"`
}

type PagesProjectBuildImageAutoUpgradeDataSourceModel struct {
	FromVersion types.Int64 `tfsdk:"from_version" json:"from_version,computed"`
	ToVersion   types.Int64 `tfsdk:"to_version" json:"to_version,computed"`
}

type PagesProjectCanonicalDeploymentDataSourceModel struct {
	ID                types.String                                                                              `tfsdk:"id" json:"id,computed"`
	Aliases           customfield.List[types.String]                                                            `tfsdk:"aliases" json:"aliases,computed"`
	BuildConfig       customfield.NestedObject[PagesProjectCanonicalDeploymentBuildConfigDataSourceModel]       `tfsdk:"build_config" json:"build_config,computed"`
	CreatedOn         timetypes.RFC3339                                                                         `tfsdk:"created_on" json:"created_on,computed" format:"date-time"`
	DeploymentTrigger customfield.NestedObject[PagesProjectCanonicalDeploymentDeploymentTriggerDataSourceModel] `tfsdk:"deployment_trigger" json:"deployment_trigger,computed"`
	EnvVars           customfield.NestedObjectMap[PagesProjectCanonicalDeploymentEnvVarsDataSourceModel]        `tfsdk:"env_vars" json:"env_vars,computed"`
	Environment       types.String                                                                              `tfsdk:"environment" json:"environment,computed"`
	IsSkipped         types.Bool                                                                                `tfsdk:"is_skipped" json:"is_skipped,computed"`
	LatestStage       customfield.NestedObject[PagesProjectCanonicalDeploymentLatestStageDataSourceModel]       `tfsdk:"latest_stage" json:"latest_stage,computed"`
	ModifiedOn        timetypes.RFC3339                                                                         `tfsdk:"modified_on" json:"modified_on,computed" format:"date-time"`
	ProjectID         types.String                                                                              `tfsdk:"project_id" json:"project_id,computed"`
	ProjectName       types.String                                                                              `tfsdk:"project_name" json:"project_name,computed"`
	ShortID           types.String                                                                              `tfsdk:"short_id" json:"short_id,computed"`
	Source            customfield.NestedObject[PagesProjectCanonicalDeploymentSourceDataSourceModel]            `tfsdk:"source" json:"source,computed"`
	Stages            customfield.NestedObjectList[PagesProjectCanonicalDeploymentStagesDataSourceModel]        `tfsdk:"stages" json:"stages,computed"`
	URL               types.String                                                                              `tfsdk:"url" json:"url,computed"`
	SkipReason        types.String                                                                              `tfsdk:"skip_reason" json:"skip_reason,computed"`
	UsesFunctions     types.Bool                                                                                `tfsdk:"uses_functions" json:"uses_functions,computed"`
}

type PagesProjectCanonicalDeploymentBuildConfigDataSourceModel struct {
	WebAnalyticsTag   types.String `tfsdk:"web_analytics_tag" json:"web_analytics_tag,computed"`
	WebAnalyticsToken types.String `tfsdk:"web_analytics_token" json:"web_analytics_token,computed"`
	BuildCaching      types.Bool   `tfsdk:"build_caching" json:"build_caching,computed"`
	BuildCommand      types.String `tfsdk:"build_command" json:"build_command,computed"`
	DestinationDir    types.String `tfsdk:"destination_dir" json:"destination_dir,computed"`
	RootDir           types.String `tfsdk:"root_dir" json:"root_dir,computed"`
}

type PagesProjectCanonicalDeploymentDeploymentTriggerDataSourceModel struct {
	Metadata customfield.NestedObject[PagesProjectCanonicalDeploymentDeploymentTriggerMetadataDataSourceModel] `tfsdk:"metadata" json:"metadata,computed"`
	Type     types.String                                                                                      `tfsdk:"type" json:"type,computed"`
}

type PagesProjectCanonicalDeploymentDeploymentTriggerMetadataDataSourceModel struct {
	Branch        types.String `tfsdk:"branch" json:"branch,computed"`
	CommitDirty   types.Bool   `tfsdk:"commit_dirty" json:"commit_dirty,computed"`
	CommitHash    types.String `tfsdk:"commit_hash" json:"commit_hash,computed"`
	CommitMessage types.String `tfsdk:"commit_message" json:"commit_message,computed"`
}

type PagesProjectCanonicalDeploymentEnvVarsDataSourceModel struct {
	Type  types.String `tfsdk:"type" json:"type,computed"`
	Value types.String `tfsdk:"value" json:"value,computed"`
}

type PagesProjectCanonicalDeploymentLatestStageDataSourceModel struct {
	EndedOn   timetypes.RFC3339 `tfsdk:"ended_on" json:"ended_on,computed" format:"date-time"`
	Name      types.String      `tfsdk:"name" json:"name,computed"`
	StartedOn timetypes.RFC3339 `tfsdk:"started_on" json:"started_on,computed" format:"date-time"`
	Status    types.String      `tfsdk:"status" json:"status,computed"`
}

type PagesProjectCanonicalDeploymentSourceDataSourceModel struct {
	Config customfield.NestedObject[PagesProjectCanonicalDeploymentSourceConfigDataSourceModel] `tfsdk:"config" json:"config,computed"`
	Type   types.String                                                                         `tfsdk:"type" json:"type,computed"`
}

type PagesProjectCanonicalDeploymentSourceConfigDataSourceModel struct {
	DeploymentsEnabled           types.Bool                     `tfsdk:"deployments_enabled" json:"deployments_enabled,computed"`
	Owner                        types.String                   `tfsdk:"owner" json:"owner,computed"`
	OwnerID                      types.String                   `tfsdk:"owner_id" json:"owner_id,computed"`
	PathExcludes                 customfield.List[types.String] `tfsdk:"path_excludes" json:"path_excludes,computed"`
	PathIncludes                 customfield.List[types.String] `tfsdk:"path_includes" json:"path_includes,computed"`
	PrCommentsEnabled            types.Bool                     `tfsdk:"pr_comments_enabled" json:"pr_comments_enabled,computed"`
	PreviewBranchExcludes        customfield.List[types.String] `tfsdk:"preview_branch_excludes" json:"preview_branch_excludes,computed"`
	PreviewBranchIncludes        customfield.List[types.String] `tfsdk:"preview_branch_includes" json:"preview_branch_includes,computed"`
	PreviewDeploymentSetting     types.String                   `tfsdk:"preview_deployment_setting" json:"preview_deployment_setting,computed"`
	ProductionBranch             types.String                   `tfsdk:"production_branch" json:"production_branch,computed"`
	ProductionDeploymentsEnabled types.Bool                     `tfsdk:"production_deployments_enabled" json:"production_deployments_enabled,computed"`
	RepoID                       types.String                   `tfsdk:"repo_id" json:"repo_id,computed"`
	RepoName                     types.String                   `tfsdk:"repo_name" json:"repo_name,computed"`
}

type PagesProjectCanonicalDeploymentStagesDataSourceModel struct {
	EndedOn   timetypes.RFC3339 `tfsdk:"ended_on" json:"ended_on,computed" format:"date-time"`
	Name      types.String      `tfsdk:"name" json:"name,computed"`
	StartedOn timetypes.RFC3339 `tfsdk:"started_on" json:"started_on,computed" format:"date-time"`
	Status    types.String      `tfsdk:"status" json:"status,computed"`
}

type PagesProjectDeploymentConfigsDataSourceModel struct {
	Preview    customfield.NestedObject[PagesProjectDeploymentConfigsPreviewDataSourceModel]    `tfsdk:"preview" json:"preview,computed"`
	Production customfield.NestedObject[PagesProjectDeploymentConfigsProductionDataSourceModel] `tfsdk:"production" json:"production,computed"`
}

type PagesProjectDeploymentConfigsPreviewDataSourceModel struct {
	AlwaysUseLatestCompatibilityDate types.Bool                                                                                              `tfsdk:"always_use_latest_compatibility_date" json:"always_use_latest_compatibility_date,computed"`
	BuildImageMajorVersion           types.Int64                                                                                             `tfsdk:"build_image_major_version" json:"build_image_major_version,computed"`
	CompatibilityDate                types.String                                                                                            `tfsdk:"compatibility_date" json:"compatibility_date,computed"`
	CompatibilityFlags               customfield.List[types.String]                                                                          `tfsdk:"compatibility_flags" json:"compatibility_flags,computed"`
	EnvVars                          customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewEnvVarsDataSourceModel]                 `tfsdk:"env_vars" json:"env_vars,computed"`
	FailOpen                         types.Bool                                                                                              `tfsdk:"fail_open" json:"fail_open,computed"`
	UsageModel                       types.String                                                                                            `tfsdk:"usage_model" json:"usage_model,computed"`
	AIBindings                       customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewAIBindingsDataSourceModel]              `tfsdk:"ai_bindings" json:"ai_bindings,computed"`
	AnalyticsEngineDatasets          customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewAnalyticsEngineDatasetsDataSourceModel] `tfsdk:"analytics_engine_datasets" json:"analytics_engine_datasets,computed"`
	Browsers                         customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewBrowsersDataSourceModel]                `tfsdk:"browsers" json:"browsers,computed"`
	D1Databases                      customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewD1DatabasesDataSourceModel]             `tfsdk:"d1_databases" json:"d1_databases,computed"`
	DurableObjectNamespaces          customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewDurableObjectNamespacesDataSourceModel] `tfsdk:"durable_object_namespaces" json:"durable_object_namespaces,computed"`
	HyperdriveBindings               customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewHyperdriveBindingsDataSourceModel]      `tfsdk:"hyperdrive_bindings" json:"hyperdrive_bindings,computed"`
	KVNamespaces                     customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewKVNamespacesDataSourceModel]            `tfsdk:"kv_namespaces" json:"kv_namespaces,computed"`
	Limits                           customfield.NestedObject[PagesProjectDeploymentConfigsPreviewLimitsDataSourceModel]                     `tfsdk:"limits" json:"limits,computed"`
	MTLSCertificates                 customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewMTLSCertificatesDataSourceModel]        `tfsdk:"mtls_certificates" json:"mtls_certificates,computed"`
	Placement                        customfield.NestedObject[PagesProjectDeploymentConfigsPreviewPlacementDataSourceModel]                  `tfsdk:"placement" json:"placement,computed"`
	QueueProducers                   customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewQueueProducersDataSourceModel]          `tfsdk:"queue_producers" json:"queue_producers,computed"`
	R2Buckets                        customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewR2BucketsDataSourceModel]               `tfsdk:"r2_buckets" json:"r2_buckets,computed"`
	Services                         customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewServicesDataSourceModel]                `tfsdk:"services" json:"services,computed"`
	VectorizeBindings                customfield.NestedObjectMap[PagesProjectDeploymentConfigsPreviewVectorizeBindingsDataSourceModel]       `tfsdk:"vectorize_bindings" json:"vectorize_bindings,computed"`
	WranglerConfigHash               types.String                                                                                            `tfsdk:"wrangler_config_hash" json:"wrangler_config_hash,computed"`
}

type PagesProjectDeploymentConfigsPreviewEnvVarsDataSourceModel struct {
	Type  types.String `tfsdk:"type" json:"type,computed"`
	Value types.String `tfsdk:"value" json:"value,computed"`
}

type PagesProjectDeploymentConfigsPreviewAIBindingsDataSourceModel struct {
	ProjectID types.String `tfsdk:"project_id" json:"project_id,computed"`
}

type PagesProjectDeploymentConfigsPreviewAnalyticsEngineDatasetsDataSourceModel struct {
	Dataset types.String `tfsdk:"dataset" json:"dataset,computed"`
}

type PagesProjectDeploymentConfigsPreviewBrowsersDataSourceModel struct {
}

type PagesProjectDeploymentConfigsPreviewD1DatabasesDataSourceModel struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type PagesProjectDeploymentConfigsPreviewDurableObjectNamespacesDataSourceModel struct {
	NamespaceID types.String `tfsdk:"namespace_id" json:"namespace_id,computed"`
}

type PagesProjectDeploymentConfigsPreviewHyperdriveBindingsDataSourceModel struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type PagesProjectDeploymentConfigsPreviewKVNamespacesDataSourceModel struct {
	NamespaceID types.String `tfsdk:"namespace_id" json:"namespace_id,computed"`
}

type PagesProjectDeploymentConfigsPreviewLimitsDataSourceModel struct {
	CPUMs types.Int64 `tfsdk:"cpu_ms" json:"cpu_ms,computed"`
}

type PagesProjectDeploymentConfigsPreviewMTLSCertificatesDataSourceModel struct {
	CertificateID types.String `tfsdk:"certificate_id" json:"certificate_id,computed"`
}

type PagesProjectDeploymentConfigsPreviewPlacementDataSourceModel struct {
	Mode types.String `tfsdk:"mode" json:"mode,computed"`
}

type PagesProjectDeploymentConfigsPreviewQueueProducersDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type PagesProjectDeploymentConfigsPreviewR2BucketsDataSourceModel struct {
	Name         types.String `tfsdk:"name" json:"name,computed"`
	Jurisdiction types.String `tfsdk:"jurisdiction" json:"jurisdiction,computed"`
}

type PagesProjectDeploymentConfigsPreviewServicesDataSourceModel struct {
	Environment types.String `tfsdk:"environment" json:"environment,computed"`
	Service     types.String `tfsdk:"service" json:"service,computed"`
	Entrypoint  types.String `tfsdk:"entrypoint" json:"entrypoint,computed"`
}

type PagesProjectDeploymentConfigsPreviewVectorizeBindingsDataSourceModel struct {
	IndexName types.String `tfsdk:"index_name" json:"index_name,computed"`
}

type PagesProjectDeploymentConfigsProductionDataSourceModel struct {
	AlwaysUseLatestCompatibilityDate types.Bool                                                                                                 `tfsdk:"always_use_latest_compatibility_date" json:"always_use_latest_compatibility_date,computed"`
	BuildImageMajorVersion           types.Int64                                                                                                `tfsdk:"build_image_major_version" json:"build_image_major_version,computed"`
	CompatibilityDate                types.String                                                                                               `tfsdk:"compatibility_date" json:"compatibility_date,computed"`
	CompatibilityFlags               customfield.List[types.String]                                                                             `tfsdk:"compatibility_flags" json:"compatibility_flags,computed"`
	EnvVars                          customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionEnvVarsDataSourceModel]                 `tfsdk:"env_vars" json:"env_vars,computed"`
	FailOpen                         types.Bool                                                                                                 `tfsdk:"fail_open" json:"fail_open,computed"`
	UsageModel                       types.String                                                                                               `tfsdk:"usage_model" json:"usage_model,computed"`
	AIBindings                       customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionAIBindingsDataSourceModel]              `tfsdk:"ai_bindings" json:"ai_bindings,computed"`
	AnalyticsEngineDatasets          customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionAnalyticsEngineDatasetsDataSourceModel] `tfsdk:"analytics_engine_datasets" json:"analytics_engine_datasets,computed"`
	Browsers                         customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionBrowsersDataSourceModel]                `tfsdk:"browsers" json:"browsers,computed"`
	D1Databases                      customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionD1DatabasesDataSourceModel]             `tfsdk:"d1_databases" json:"d1_databases,computed"`
	DurableObjectNamespaces          customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionDurableObjectNamespacesDataSourceModel] `tfsdk:"durable_object_namespaces" json:"durable_object_namespaces,computed"`
	HyperdriveBindings               customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionHyperdriveBindingsDataSourceModel]      `tfsdk:"hyperdrive_bindings" json:"hyperdrive_bindings,computed"`
	KVNamespaces                     customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionKVNamespacesDataSourceModel]            `tfsdk:"kv_namespaces" json:"kv_namespaces,computed"`
	Limits                           customfield.NestedObject[PagesProjectDeploymentConfigsProductionLimitsDataSourceModel]                     `tfsdk:"limits" json:"limits,computed"`
	MTLSCertificates                 customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionMTLSCertificatesDataSourceModel]        `tfsdk:"mtls_certificates" json:"mtls_certificates,computed"`
	Placement                        customfield.NestedObject[PagesProjectDeploymentConfigsProductionPlacementDataSourceModel]                  `tfsdk:"placement" json:"placement,computed"`
	QueueProducers                   customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionQueueProducersDataSourceModel]          `tfsdk:"queue_producers" json:"queue_producers,computed"`
	R2Buckets                        customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionR2BucketsDataSourceModel]               `tfsdk:"r2_buckets" json:"r2_buckets,computed"`
	Services                         customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionServicesDataSourceModel]                `tfsdk:"services" json:"services,computed"`
	VectorizeBindings                customfield.NestedObjectMap[PagesProjectDeploymentConfigsProductionVectorizeBindingsDataSourceModel]       `tfsdk:"vectorize_bindings" json:"vectorize_bindings,computed"`
	WranglerConfigHash               types.String                                                                                               `tfsdk:"wrangler_config_hash" json:"wrangler_config_hash,computed"`
}

type PagesProjectDeploymentConfigsProductionEnvVarsDataSourceModel struct {
	Type  types.String `tfsdk:"type" json:"type,computed"`
	Value types.String `tfsdk:"value" json:"value,computed"`
}

type PagesProjectDeploymentConfigsProductionAIBindingsDataSourceModel struct {
	ProjectID types.String `tfsdk:"project_id" json:"project_id,computed"`
}

type PagesProjectDeploymentConfigsProductionAnalyticsEngineDatasetsDataSourceModel struct {
	Dataset types.String `tfsdk:"dataset" json:"dataset,computed"`
}

type PagesProjectDeploymentConfigsProductionBrowsersDataSourceModel struct {
}

type PagesProjectDeploymentConfigsProductionD1DatabasesDataSourceModel struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type PagesProjectDeploymentConfigsProductionDurableObjectNamespacesDataSourceModel struct {
	NamespaceID types.String `tfsdk:"namespace_id" json:"namespace_id,computed"`
}

type PagesProjectDeploymentConfigsProductionHyperdriveBindingsDataSourceModel struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type PagesProjectDeploymentConfigsProductionKVNamespacesDataSourceModel struct {
	NamespaceID types.String `tfsdk:"namespace_id" json:"namespace_id,computed"`
}

type PagesProjectDeploymentConfigsProductionLimitsDataSourceModel struct {
	CPUMs types.Int64 `tfsdk:"cpu_ms" json:"cpu_ms,computed"`
}

type PagesProjectDeploymentConfigsProductionMTLSCertificatesDataSourceModel struct {
	CertificateID types.String `tfsdk:"certificate_id" json:"certificate_id,computed"`
}

type PagesProjectDeploymentConfigsProductionPlacementDataSourceModel struct {
	Mode types.String `tfsdk:"mode" json:"mode,computed"`
}

type PagesProjectDeploymentConfigsProductionQueueProducersDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type PagesProjectDeploymentConfigsProductionR2BucketsDataSourceModel struct {
	Name         types.String `tfsdk:"name" json:"name,computed"`
	Jurisdiction types.String `tfsdk:"jurisdiction" json:"jurisdiction,computed"`
}

type PagesProjectDeploymentConfigsProductionServicesDataSourceModel struct {
	Environment types.String `tfsdk:"environment" json:"environment,computed"`
	Service     types.String `tfsdk:"service" json:"service,computed"`
	Entrypoint  types.String `tfsdk:"entrypoint" json:"entrypoint,computed"`
}

type PagesProjectDeploymentConfigsProductionVectorizeBindingsDataSourceModel struct {
	IndexName types.String `tfsdk:"index_name" json:"index_name,computed"`
}

type PagesProjectLatestDeploymentDataSourceModel struct {
	ID                types.String                                                                           `tfsdk:"id" json:"id,computed"`
	Aliases           customfield.List[types.String]                                                         `tfsdk:"aliases" json:"aliases,computed"`
	BuildConfig       customfield.NestedObject[PagesProjectLatestDeploymentBuildConfigDataSourceModel]       `tfsdk:"build_config" json:"build_config,computed"`
	CreatedOn         timetypes.RFC3339                                                                      `tfsdk:"created_on" json:"created_on,computed" format:"date-time"`
	DeploymentTrigger customfield.NestedObject[PagesProjectLatestDeploymentDeploymentTriggerDataSourceModel] `tfsdk:"deployment_trigger" json:"deployment_trigger,computed"`
	EnvVars           customfield.NestedObjectMap[PagesProjectLatestDeploymentEnvVarsDataSourceModel]        `tfsdk:"env_vars" json:"env_vars,computed"`
	Environment       types.String                                                                           `tfsdk:"environment" json:"environment,computed"`
	IsSkipped         types.Bool                                                                             `tfsdk:"is_skipped" json:"is_skipped,computed"`
	LatestStage       customfield.NestedObject[PagesProjectLatestDeploymentLatestStageDataSourceModel]       `tfsdk:"latest_stage" json:"latest_stage,computed"`
	ModifiedOn        timetypes.RFC3339                                                                      `tfsdk:"modified_on" json:"modified_on,computed" format:"date-time"`
	ProjectID         types.String                                                                           `tfsdk:"project_id" json:"project_id,computed"`
	ProjectName       types.String                                                                           `tfsdk:"project_name" json:"project_name,computed"`
	ShortID           types.String                                                                           `tfsdk:"short_id" json:"short_id,computed"`
	Source            customfield.NestedObject[PagesProjectLatestDeploymentSourceDataSourceModel]            `tfsdk:"source" json:"source,computed"`
	Stages            customfield.NestedObjectList[PagesProjectLatestDeploymentStagesDataSourceModel]        `tfsdk:"stages" json:"stages,computed"`
	URL               types.String                                                                           `tfsdk:"url" json:"url,computed"`
	SkipReason        types.String                                                                           `tfsdk:"skip_reason" json:"skip_reason,computed"`
	UsesFunctions     types.Bool                                                                             `tfsdk:"uses_functions" json:"uses_functions,computed"`
}

type PagesProjectLatestDeploymentBuildConfigDataSourceModel struct {
	WebAnalyticsTag   types.String `tfsdk:"web_analytics_tag" json:"web_analytics_tag,computed"`
	WebAnalyticsToken types.String `tfsdk:"web_analytics_token" json:"web_analytics_token,computed"`
	BuildCaching      types.Bool   `tfsdk:"build_caching" json:"build_caching,computed"`
	BuildCommand      types.String `tfsdk:"build_command" json:"build_command,computed"`
	DestinationDir    types.String `tfsdk:"destination_dir" json:"destination_dir,computed"`
	RootDir           types.String `tfsdk:"root_dir" json:"root_dir,computed"`
}

type PagesProjectLatestDeploymentDeploymentTriggerDataSourceModel struct {
	Metadata customfield.NestedObject[PagesProjectLatestDeploymentDeploymentTriggerMetadataDataSourceModel] `tfsdk:"metadata" json:"metadata,computed"`
	Type     types.String                                                                                   `tfsdk:"type" json:"type,computed"`
}

type PagesProjectLatestDeploymentDeploymentTriggerMetadataDataSourceModel struct {
	Branch        types.String `tfsdk:"branch" json:"branch,computed"`
	CommitDirty   types.Bool   `tfsdk:"commit_dirty" json:"commit_dirty,computed"`
	CommitHash    types.String `tfsdk:"commit_hash" json:"commit_hash,computed"`
	CommitMessage types.String `tfsdk:"commit_message" json:"commit_message,computed"`
}

type PagesProjectLatestDeploymentEnvVarsDataSourceModel struct {
	Type  types.String `tfsdk:"type" json:"type,computed"`
	Value types.String `tfsdk:"value" json:"value,computed"`
}

type PagesProjectLatestDeploymentLatestStageDataSourceModel struct {
	EndedOn   timetypes.RFC3339 `tfsdk:"ended_on" json:"ended_on,computed" format:"date-time"`
	Name      types.String      `tfsdk:"name" json:"name,computed"`
	StartedOn timetypes.RFC3339 `tfsdk:"started_on" json:"started_on,computed" format:"date-time"`
	Status    types.String      `tfsdk:"status" json:"status,computed"`
}

type PagesProjectLatestDeploymentSourceDataSourceModel struct {
	Config customfield.NestedObject[PagesProjectLatestDeploymentSourceConfigDataSourceModel] `tfsdk:"config" json:"config,computed"`
	Type   types.String                                                                      `tfsdk:"type" json:"type,computed"`
}

type PagesProjectLatestDeploymentSourceConfigDataSourceModel struct {
	DeploymentsEnabled           types.Bool                     `tfsdk:"deployments_enabled" json:"deployments_enabled,computed"`
	Owner                        types.String                   `tfsdk:"owner" json:"owner,computed"`
	OwnerID                      types.String                   `tfsdk:"owner_id" json:"owner_id,computed"`
	PathExcludes                 customfield.List[types.String] `tfsdk:"path_excludes" json:"path_excludes,computed"`
	PathIncludes                 customfield.List[types.String] `tfsdk:"path_includes" json:"path_includes,computed"`
	PrCommentsEnabled            types.Bool                     `tfsdk:"pr_comments_enabled" json:"pr_comments_enabled,computed"`
	PreviewBranchExcludes        customfield.List[types.String] `tfsdk:"preview_branch_excludes" json:"preview_branch_excludes,computed"`
	PreviewBranchIncludes        customfield.List[types.String] `tfsdk:"preview_branch_includes" json:"preview_branch_includes,computed"`
	PreviewDeploymentSetting     types.String                   `tfsdk:"preview_deployment_setting" json:"preview_deployment_setting,computed"`
	ProductionBranch             types.String                   `tfsdk:"production_branch" json:"production_branch,computed"`
	ProductionDeploymentsEnabled types.Bool                     `tfsdk:"production_deployments_enabled" json:"production_deployments_enabled,computed"`
	RepoID                       types.String                   `tfsdk:"repo_id" json:"repo_id,computed"`
	RepoName                     types.String                   `tfsdk:"repo_name" json:"repo_name,computed"`
}

type PagesProjectLatestDeploymentStagesDataSourceModel struct {
	EndedOn   timetypes.RFC3339 `tfsdk:"ended_on" json:"ended_on,computed" format:"date-time"`
	Name      types.String      `tfsdk:"name" json:"name,computed"`
	StartedOn timetypes.RFC3339 `tfsdk:"started_on" json:"started_on,computed" format:"date-time"`
	Status    types.String      `tfsdk:"status" json:"status,computed"`
}

type PagesProjectSourceDataSourceModel struct {
	Config customfield.NestedObject[PagesProjectSourceConfigDataSourceModel] `tfsdk:"config" json:"config,computed"`
	Type   types.String                                                      `tfsdk:"type" json:"type,computed"`
}

type PagesProjectSourceConfigDataSourceModel struct {
	DeploymentsEnabled           types.Bool                     `tfsdk:"deployments_enabled" json:"deployments_enabled,computed"`
	Owner                        types.String                   `tfsdk:"owner" json:"owner,computed"`
	OwnerID                      types.String                   `tfsdk:"owner_id" json:"owner_id,computed"`
	PathExcludes                 customfield.List[types.String] `tfsdk:"path_excludes" json:"path_excludes,computed"`
	PathIncludes                 customfield.List[types.String] `tfsdk:"path_includes" json:"path_includes,computed"`
	PrCommentsEnabled            types.Bool                     `tfsdk:"pr_comments_enabled" json:"pr_comments_enabled,computed"`
	PreviewBranchExcludes        customfield.List[types.String] `tfsdk:"preview_branch_excludes" json:"preview_branch_excludes,computed"`
	PreviewBranchIncludes        customfield.List[types.String] `tfsdk:"preview_branch_includes" json:"preview_branch_includes,computed"`
	PreviewDeploymentSetting     types.String                   `tfsdk:"preview_deployment_setting" json:"preview_deployment_setting,computed"`
	ProductionBranch             types.String                   `tfsdk:"production_branch" json:"production_branch,computed"`
	ProductionDeploymentsEnabled types.Bool                     `tfsdk:"production_deployments_enabled" json:"production_deployments_enabled,computed"`
	RepoID                       types.String                   `tfsdk:"repo_id" json:"repo_id,computed"`
	RepoName                     types.String                   `tfsdk:"repo_name" json:"repo_name,computed"`
}
