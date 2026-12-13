// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package worker

import (
	"context"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/workers"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkersResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[WorkersResultDataSourceModel] `json:"result,computed"`
}

type WorkersDataSourceModel struct {
	AccountID types.String                                               `tfsdk:"account_id" path:"account_id,optional"`
	Order     types.String                                               `tfsdk:"order" query:"order,computed_optional"`
	OrderBy   types.String                                               `tfsdk:"order_by" query:"order_by,computed_optional"`
	MaxItems  types.Int64                                                `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[WorkersResultDataSourceModel] `tfsdk:"result"`
}

func (m *WorkersDataSourceModel) toListParams(_ context.Context) (params workers.BetaWorkerListParams, diags diag.Diagnostics) {
	params = workers.BetaWorkerListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Order.IsNull() {
		params.Order = cloudflare.F(workers.BetaWorkerListParamsOrder(m.Order.ValueString()))
	}
	if !m.OrderBy.IsNull() {
		params.OrderBy = cloudflare.F(workers.BetaWorkerListParamsOrderBy(m.OrderBy.ValueString()))
	}

	return
}

type WorkersResultDataSourceModel struct {
	ID                 types.String                                                       `tfsdk:"id" json:"id,computed"`
	CreatedOn          timetypes.RFC3339                                                  `tfsdk:"created_on" json:"created_on,computed" format:"date-time"`
	Logpush            types.Bool                                                         `tfsdk:"logpush" json:"logpush,computed"`
	Name               types.String                                                       `tfsdk:"name" json:"name,computed"`
	Observability      customfield.NestedObject[WorkersObservabilityDataSourceModel]      `tfsdk:"observability" json:"observability,computed"`
	References         customfield.NestedObject[WorkersReferencesDataSourceModel]         `tfsdk:"references" json:"references,computed"`
	Subdomain          customfield.NestedObject[WorkersSubdomainDataSourceModel]          `tfsdk:"subdomain" json:"subdomain,computed"`
	Tags               customfield.Set[types.String]                                      `tfsdk:"tags" json:"tags,computed"`
	TailConsumers      customfield.NestedObjectSet[WorkersTailConsumersDataSourceModel]   `tfsdk:"tail_consumers" json:"tail_consumers,computed"`
	UpdatedOn          timetypes.RFC3339                                                  `tfsdk:"updated_on" json:"updated_on,computed" format:"date-time"`
	DeployedOn         timetypes.RFC3339                                                  `tfsdk:"deployed_on" json:"deployed_on,computed" format:"date-time"`
	PreviewsBaseConfig customfield.NestedObject[WorkersPreviewsBaseConfigDataSourceModel] `tfsdk:"previews_base_config" json:"previews_base_config,computed"`
}

type WorkersObservabilityDataSourceModel struct {
	Agents            customfield.NestedObject[WorkersObservabilityAgentsDataSourceModel] `tfsdk:"agents" json:"agents,computed"`
	Enabled           types.Bool                                                          `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate  types.Float64                                                       `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Issues            customfield.NestedObject[WorkersObservabilityIssuesDataSourceModel] `tfsdk:"issues" json:"issues,computed"`
	Logs              customfield.NestedObject[WorkersObservabilityLogsDataSourceModel]   `tfsdk:"logs" json:"logs,computed"`
	RedactQueryString types.Bool                                                          `tfsdk:"redact_query_string" json:"redact_query_string,computed"`
	Traces            customfield.NestedObject[WorkersObservabilityTracesDataSourceModel] `tfsdk:"traces" json:"traces,computed"`
}

type WorkersObservabilityAgentsDataSourceModel struct {
	Enabled          types.Bool    `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate types.Float64 `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Persist          types.Bool    `tfsdk:"persist" json:"persist,computed"`
}

type WorkersObservabilityIssuesDataSourceModel struct {
	Enabled types.Bool `tfsdk:"enabled" json:"enabled,computed"`
}

type WorkersObservabilityLogsDataSourceModel struct {
	Destinations     customfield.List[types.String] `tfsdk:"destinations" json:"destinations,computed"`
	Enabled          types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate types.Float64                  `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	InvocationLogs   types.Bool                     `tfsdk:"invocation_logs" json:"invocation_logs,computed"`
	Persist          types.Bool                     `tfsdk:"persist" json:"persist,computed"`
}

type WorkersObservabilityTracesDataSourceModel struct {
	Destinations      customfield.List[types.String] `tfsdk:"destinations" json:"destinations,computed"`
	Enabled           types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate  types.Float64                  `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Persist           types.Bool                     `tfsdk:"persist" json:"persist,computed"`
	PropagationPolicy types.String                   `tfsdk:"propagation_policy" json:"propagation_policy,computed"`
}

type WorkersReferencesDataSourceModel struct {
	DispatchNamespaceOutbounds customfield.NestedObjectList[WorkersReferencesDispatchNamespaceOutboundsDataSourceModel] `tfsdk:"dispatch_namespace_outbounds" json:"dispatch_namespace_outbounds,computed"`
	Domains                    customfield.NestedObjectList[WorkersReferencesDomainsDataSourceModel]                    `tfsdk:"domains" json:"domains,computed"`
	DurableObjects             customfield.NestedObjectList[WorkersReferencesDurableObjectsDataSourceModel]             `tfsdk:"durable_objects" json:"durable_objects,computed"`
	Queues                     customfield.NestedObjectList[WorkersReferencesQueuesDataSourceModel]                     `tfsdk:"queues" json:"queues,computed"`
	Workers                    customfield.NestedObjectList[WorkersReferencesWorkersDataSourceModel]                    `tfsdk:"workers" json:"workers,computed"`
}

type WorkersReferencesDispatchNamespaceOutboundsDataSourceModel struct {
	NamespaceID   types.String `tfsdk:"namespace_id" json:"namespace_id,computed"`
	NamespaceName types.String `tfsdk:"namespace_name" json:"namespace_name,computed"`
	WorkerID      types.String `tfsdk:"worker_id" json:"worker_id,computed"`
	WorkerName    types.String `tfsdk:"worker_name" json:"worker_name,computed"`
}

type WorkersReferencesDomainsDataSourceModel struct {
	ID            types.String `tfsdk:"id" json:"id,computed"`
	CertificateID types.String `tfsdk:"certificate_id" json:"certificate_id,computed"`
	Hostname      types.String `tfsdk:"hostname" json:"hostname,computed"`
	ZoneID        types.String `tfsdk:"zone_id" json:"zone_id,computed"`
	ZoneName      types.String `tfsdk:"zone_name" json:"zone_name,computed"`
}

type WorkersReferencesDurableObjectsDataSourceModel struct {
	NamespaceID   types.String `tfsdk:"namespace_id" json:"namespace_id,computed"`
	NamespaceName types.String `tfsdk:"namespace_name" json:"namespace_name,computed"`
	WorkerID      types.String `tfsdk:"worker_id" json:"worker_id,computed"`
	WorkerName    types.String `tfsdk:"worker_name" json:"worker_name,computed"`
}

type WorkersReferencesQueuesDataSourceModel struct {
	QueueConsumerID types.String `tfsdk:"queue_consumer_id" json:"queue_consumer_id,computed"`
	QueueID         types.String `tfsdk:"queue_id" json:"queue_id,computed"`
	QueueName       types.String `tfsdk:"queue_name" json:"queue_name,computed"`
}

type WorkersReferencesWorkersDataSourceModel struct {
	ID   types.String `tfsdk:"id" json:"id,computed"`
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type WorkersSubdomainDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PreviewURLSuffix types.String `tfsdk:"preview_url_suffix" json:"preview_url_suffix,computed"`
	PreviewsEnabled  types.Bool   `tfsdk:"previews_enabled" json:"previews_enabled,computed"`
	URL              types.String `tfsdk:"url" json:"url,computed"`
}

type WorkersTailConsumersDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type WorkersPreviewsBaseConfigDataSourceModel struct {
	CacheOptions  customfield.NestedObject[WorkersPreviewsBaseConfigCacheOptionsDataSourceModel]     `tfsdk:"cache_options" json:"cache_options,computed"`
	Env           customfield.NestedObjectMap[WorkersPreviewsBaseConfigEnvDataSourceModel]           `tfsdk:"env" json:"env,computed"`
	Limits        customfield.NestedObject[WorkersPreviewsBaseConfigLimitsDataSourceModel]           `tfsdk:"limits" json:"limits,computed"`
	Logpush       types.Bool                                                                         `tfsdk:"logpush" json:"logpush,computed"`
	Observability customfield.NestedObject[WorkersPreviewsBaseConfigObservabilityDataSourceModel]    `tfsdk:"observability" json:"observability,computed"`
	Placement     customfield.NestedObject[WorkersPreviewsBaseConfigPlacementDataSourceModel]        `tfsdk:"placement" json:"placement,computed"`
	TailConsumers customfield.NestedObjectSet[WorkersPreviewsBaseConfigTailConsumersDataSourceModel] `tfsdk:"tail_consumers" json:"tail_consumers,computed"`
}

type WorkersPreviewsBaseConfigCacheOptionsDataSourceModel struct {
	Enabled           types.Bool `tfsdk:"enabled" json:"enabled,computed"`
	CrossVersionCache types.Bool `tfsdk:"cross_version_cache" json:"cross_version_cache,computed"`
}

type WorkersPreviewsBaseConfigEnvDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}

type WorkersPreviewsBaseConfigLimitsDataSourceModel struct {
	CPUMs       types.Int64 `tfsdk:"cpu_ms" json:"cpu_ms,computed"`
	Subrequests types.Int64 `tfsdk:"subrequests" json:"subrequests,computed"`
}

type WorkersPreviewsBaseConfigObservabilityDataSourceModel struct {
	Agents            customfield.NestedObject[WorkersPreviewsBaseConfigObservabilityAgentsDataSourceModel] `tfsdk:"agents" json:"agents,computed"`
	Enabled           types.Bool                                                                            `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate  types.Float64                                                                         `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Issues            customfield.NestedObject[WorkersPreviewsBaseConfigObservabilityIssuesDataSourceModel] `tfsdk:"issues" json:"issues,computed"`
	Logs              customfield.NestedObject[WorkersPreviewsBaseConfigObservabilityLogsDataSourceModel]   `tfsdk:"logs" json:"logs,computed"`
	RedactQueryString types.Bool                                                                            `tfsdk:"redact_query_string" json:"redact_query_string,computed"`
	Traces            customfield.NestedObject[WorkersPreviewsBaseConfigObservabilityTracesDataSourceModel] `tfsdk:"traces" json:"traces,computed"`
}

type WorkersPreviewsBaseConfigObservabilityAgentsDataSourceModel struct {
	Enabled          types.Bool    `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate types.Float64 `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Persist          types.Bool    `tfsdk:"persist" json:"persist,computed"`
}

type WorkersPreviewsBaseConfigObservabilityIssuesDataSourceModel struct {
	Enabled types.Bool `tfsdk:"enabled" json:"enabled,computed"`
}

type WorkersPreviewsBaseConfigObservabilityLogsDataSourceModel struct {
	Destinations     customfield.List[types.String] `tfsdk:"destinations" json:"destinations,computed"`
	Enabled          types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate types.Float64                  `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	InvocationLogs   types.Bool                     `tfsdk:"invocation_logs" json:"invocation_logs,computed"`
	Persist          types.Bool                     `tfsdk:"persist" json:"persist,computed"`
}

type WorkersPreviewsBaseConfigObservabilityTracesDataSourceModel struct {
	Destinations      customfield.List[types.String] `tfsdk:"destinations" json:"destinations,computed"`
	Enabled           types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate  types.Float64                  `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Persist           types.Bool                     `tfsdk:"persist" json:"persist,computed"`
	PropagationPolicy types.String                   `tfsdk:"propagation_policy" json:"propagation_policy,computed"`
}

type WorkersPreviewsBaseConfigPlacementDataSourceModel struct {
	Mode     types.String                                                                          `tfsdk:"mode" json:"mode,computed"`
	Region   types.String                                                                          `tfsdk:"region" json:"region,computed"`
	Hostname types.String                                                                          `tfsdk:"hostname" json:"hostname,computed"`
	Host     types.String                                                                          `tfsdk:"host" json:"host,computed"`
	Target   customfield.NestedObjectList[WorkersPreviewsBaseConfigPlacementTargetDataSourceModel] `tfsdk:"target" json:"target,computed"`
}

type WorkersPreviewsBaseConfigPlacementTargetDataSourceModel struct {
	Region   types.String `tfsdk:"region" json:"region,computed"`
	Hostname types.String `tfsdk:"hostname" json:"hostname,computed"`
	Host     types.String `tfsdk:"host" json:"host,computed"`
}

type WorkersPreviewsBaseConfigTailConsumersDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}
