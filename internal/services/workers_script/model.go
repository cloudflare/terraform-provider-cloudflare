// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package workers_script

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"mime/multipart"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jinzhu/copier"
)

type WorkersServiceResultEnvelope struct {
	Result WorkersServiceModel `json:"result"`
}

type WorkersScriptResultEnvelope struct {
	Result WorkersScriptModel `json:"result"`
}

type WorkersScriptMetadataResultEnvelope struct {
	Result WorkersScriptMetadataModel `json:"result"`
}

type WorkersServiceModel struct {
	DefaultEnvironment WorkersEnvironmentModel `json:"default_environment"`
}

type WorkersEnvironmentModel struct {
	Script WorkersScriptModel `json:"script"`
}

type WorkersScriptModel struct {
	ID               types.String                                                  `tfsdk:"id" json:"-,computed"`
	ScriptName       types.String                                                  `tfsdk:"script_name" path:"script_name,required"`
	AccountID        types.String                                                  `tfsdk:"account_id" path:"account_id,required"`
	BindingsInherit  types.String                                                  `tfsdk:"bindings_inherit" query:"bindings_inherit,optional"`
	Force            types.Bool                                                    `tfsdk:"force" query:"force,optional"`
	Content          types.String                                                  `tfsdk:"content" json:"-"`
	ContentFile      types.String                                                  `tfsdk:"content_file" json:"-"`
	ContentSHA256    types.String                                                  `tfsdk:"content_sha256" json:"-"`
	ContentType      types.String                                                  `tfsdk:"content_type" json:"-"`
	Files            *map[string]WorkersScriptFileModel                            `tfsdk:"files" json:"-"`
	CreatedOn        timetypes.RFC3339                                             `tfsdk:"created_on" json:"created_on,computed" format:"date-time"`
	Etag             types.String                                                  `tfsdk:"etag" json:"etag,computed"`
	HasAssets        types.Bool                                                    `tfsdk:"has_assets" json:"has_assets,computed"`
	HasModules       types.Bool                                                    `tfsdk:"has_modules" json:"has_modules,computed"`
	LastDeployedFrom types.String                                                  `tfsdk:"last_deployed_from" json:"last_deployed_from,computed"`
	MigrationTag     types.String                                                  `tfsdk:"migration_tag" json:"migration_tag,computed"`
	ModifiedOn       timetypes.RFC3339                                             `tfsdk:"modified_on" json:"modified_on,computed" format:"date-time"`
	PlacementMode    types.String                                                  `tfsdk:"placement_mode" json:"placement_mode,computed"`
	PlacementStatus  types.String                                                  `tfsdk:"placement_status" json:"placement_status,computed"`
	StartupTimeMs    types.Int64                                                   `tfsdk:"startup_time_ms" json:"startup_time_ms,computed"`
	Handlers         customfield.List[types.String]                                `tfsdk:"handlers" json:"handlers,computed"`
	NamedHandlers    customfield.NestedObjectList[WorkersScriptNamedHandlersModel] `tfsdk:"named_handlers" json:"named_handlers,computed"`

	WorkersScriptMetadataModel
}

func (r WorkersScriptModel) MarshalMultipart() (data []byte, formDataContentType string, err error) {
	buf := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buf)
	var metadata WorkersScriptMetadataModel

	if r.Content.ValueString() != "" {
		workerBody := bytes.NewReader([]byte(r.Content.ValueString()))

		contentType := r.ContentType.ValueString()

		if r.MainModule.ValueString() != "" {
			if contentType == "" {
				contentType = "application/javascript+module"
			}
			mainModuleName := r.MainModule.ValueString()
			if err := writeFileBytes(mainModuleName, mainModuleName, contentType, workerBody, writer); err != nil {
				return nil, "", err
			}
		} else {
			if contentType == "" {
				contentType = "application/javascript"
			}
			if err := writeFileBytes("script", "script", contentType, workerBody, writer); err != nil {
				return nil, "", err
			}
			r.BodyPart = types.StringValue("script")
		}
	}

	if r.Files != nil {
		for name, file := range *r.Files {
			content, err := base64.StdEncoding.DecodeString(file.ContentBase64.ValueString())
			if err != nil {
				return nil, "", fmt.Errorf("failed to decode file %q: %w", name, err)
			}
			if err := writeFileBytes(name, name, file.ContentType.ValueString(), bytes.NewReader(content), writer); err != nil {
				return nil, "", err
			}
		}
	}

	topLevelMetadata := r.WorkersScriptMetadataModel
	copier.Copy(&metadata, &topLevelMetadata)

	payload, err := apijson.Marshal(metadata)
	if err != nil {
		return nil, "", err
	}
	metadataContent := bytes.NewReader(payload)
	if err := writeFileBytes("metadata", "", "application/json", metadataContent, writer); err != nil {
		return nil, "", err
	}

	err = writer.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

type WorkersScriptFileModel struct {
	ContentBase64 types.String `tfsdk:"content_base64" json:"-"`
	ContentFile   types.String `tfsdk:"content_file" json:"-"`
	ContentSHA256 types.String `tfsdk:"content_sha256" json:"-"`
	ContentType   types.String `tfsdk:"content_type" json:"-"`
}

type WorkersScriptMetadataModel struct {
	Annotations         customfield.NestedObject[WorkersScriptMetadataAnnotationsModel]  `tfsdk:"annotations" json:"annotations,computed_optional"`
	Assets              *WorkersScriptMetadataAssetsModel                                `tfsdk:"assets" json:"assets,optional"`
	Bindings            customfield.NestedObjectList[WorkersScriptMetadataBindingsModel] `tfsdk:"bindings" json:"bindings,computed_optional"`
	BodyPart            types.String                                                     `tfsdk:"body_part" json:"body_part,computed_optional"`
	CacheOptions        *WorkersScriptMetadataCacheOptionsModel                          `tfsdk:"cache_options" json:"cache_options,optional"`
	CodeUpdateStrategy  *WorkersScriptMetadataCodeUpdateStrategyModel                    `tfsdk:"code_update_strategy" json:"code_update_strategy,optional"`
	CompatibilityDate   types.String                                                     `tfsdk:"compatibility_date" json:"compatibility_date,computed_optional"`
	CompatibilityFlags  customfield.Set[types.String]                                    `tfsdk:"compatibility_flags" json:"compatibility_flags,computed_optional"`
	Exports             *map[string]WorkersScriptMetadataExportsModel                    `tfsdk:"exports" json:"exports,optional"`
	KeepAssets          types.Bool                                                       `tfsdk:"keep_assets" json:"keep_assets,optional"`
	KeepBindings        *[]types.String                                                  `tfsdk:"keep_bindings" json:"keep_bindings,optional"`
	Limits              *WorkersScriptMetadataLimitsModel                                `tfsdk:"limits" json:"limits,optional"`
	Logpush             types.Bool                                                       `tfsdk:"logpush" json:"logpush,computed_optional"`
	MainModule          types.String                                                     `tfsdk:"main_module" json:"main_module,optional"`
	Migrations          customfield.NestedObject[WorkersScriptMetadataMigrationsModel]   `tfsdk:"migrations" json:"migrations,optional"`
	Observability       *WorkersScriptMetadataObservabilityModel                         `tfsdk:"observability" json:"observability,optional"`
	PackageDependencies *[]*WorkersScriptMetadataPackageDependenciesModel                `tfsdk:"package_dependencies" json:"package_dependencies,optional"`
	Placement           customfield.NestedObject[WorkersScriptMetadataPlacementModel]    `tfsdk:"placement" json:"placement,computed_optional"`
	//Tags                *[]types.String                                   `tfsdk:"tags" json:"tags,optional"`
	TailConsumers customfield.NestedObjectSet[WorkersScriptMetadataTailConsumersModel] `tfsdk:"tail_consumers" json:"tail_consumers,computed_optional"`
	UsageModel    types.String                                                         `tfsdk:"usage_model" json:"usage_model,computed_optional"`
}

type WorkersScriptMetadataAnnotationsModel struct {
	WorkersMessage     types.String `tfsdk:"workers_message" json:"workers/message,optional"`
	WorkersTag         types.String `tfsdk:"workers_tag" json:"workers/tag,optional"`
	WorkersTriggeredBy types.String `tfsdk:"workers_triggered_by" json:"workers/triggered_by,computed"`
}

type WorkersScriptMetadataAssetsModel struct {
	Config              *WorkersScriptMetadataAssetsConfigModel `tfsdk:"config" json:"config,optional"`
	JWT                 types.String                            `tfsdk:"jwt" json:"jwt,optional"`
	Directory           types.String                            `tfsdk:"directory" json:"-,optional"`
	AssetManifestSHA256 types.String                            `tfsdk:"asset_manifest_sha256" json:"-,computed"`
}

type WorkersScriptMetadataAssetsConfigModel struct {
	Headers          types.String                       `tfsdk:"headers" json:"_headers,optional"`
	Redirects        types.String                       `tfsdk:"redirects" json:"_redirects,optional"`
	HTMLHandling     types.String                       `tfsdk:"html_handling" json:"html_handling,optional"`
	NotFoundHandling types.String                       `tfsdk:"not_found_handling" json:"not_found_handling,optional"`
	RunWorkerFirst   customfield.NormalizedDynamicValue `tfsdk:"run_worker_first" json:"run_worker_first,optional"`
	ServeDirectly    types.Bool                         `tfsdk:"serve_directly" json:"serve_directly,optional"`
	BasePath         types.String                       `tfsdk:"base_path" json:"base_path,computed_optional"`
}

type WorkersScriptMetadataBindingsModel struct {
	Name                        types.String                                `tfsdk:"name" json:"name,required"`
	Type                        types.String                                `tfsdk:"type" json:"type,required"`
	InstanceName                types.String                                `tfsdk:"instance_name" json:"instance_name,optional"`
	Namespace                   types.String                                `tfsdk:"namespace" json:"namespace,optional"`
	Dataset                     types.String                                `tfsdk:"dataset" json:"dataset,optional"`
	DatabaseID                  types.String                                `tfsdk:"database_id" json:"database_id,optional"`
	ID                          types.String                                `tfsdk:"id" json:"id,optional"`
	Outbound                    *WorkersScriptMetadataBindingsOutboundModel `tfsdk:"outbound" json:"outbound,optional"`
	ClassName                   types.String                                `tfsdk:"class_name" json:"class_name,computed_optional"`
	NamespaceID                 types.String                                `tfsdk:"namespace_id" json:"namespace_id,computed_optional"`
	Retry                       *WorkersScriptMetadataBindingsRetryModel    `tfsdk:"retry" json:"retry,optional"`
	ScriptName                  types.String                                `tfsdk:"script_name" json:"script_name,optional"`
	Json                        jsontypes.Normalized                        `tfsdk:"json" json:"json,optional"`
	CertificateID               types.String                                `tfsdk:"certificate_id" json:"certificate_id,optional"`
	Text                        types.String                                `tfsdk:"text" json:"text,optional"`
	Pipeline                    types.String                                `tfsdk:"pipeline" json:"pipeline,optional"`
	Stream                      types.String                                `tfsdk:"stream" json:"stream,optional"`
	QueueName                   types.String                                `tfsdk:"queue_name" json:"queue_name,optional"`
	Simple                      *WorkersScriptMetadataBindingsSimpleModel   `tfsdk:"simple" json:"simple,optional"`
	BucketName                  types.String                                `tfsdk:"bucket_name" json:"bucket_name,optional"`
	Jurisdiction                types.String                                `tfsdk:"jurisdiction" json:"jurisdiction,optional"`
	IndexName                   types.String                                `tfsdk:"index_name" json:"index_name,optional"`
	SecretName                  types.String                                `tfsdk:"secret_name" json:"secret_name,optional"`
	StoreID                     types.String                                `tfsdk:"store_id" json:"store_id,optional"`
	AppID                       types.String                                `tfsdk:"app_id" json:"app_id,optional"`
	Algorithm                   jsontypes.Normalized                        `tfsdk:"algorithm" json:"algorithm,optional"`
	Format                      types.String                                `tfsdk:"format" json:"format,optional"`
	Usages                      customfield.Set[types.String]               `tfsdk:"usages" json:"usages,optional"`
	KeyBase64                   types.String                                `tfsdk:"key_base64" json:"key_base64,optional"`
	KeyJwk                      jsontypes.Normalized                        `tfsdk:"key_jwk" json:"key_jwk,optional"`
	WorkflowName                types.String                                `tfsdk:"workflow_name" json:"workflow_name,optional"`
	VersionID                   types.String                                `tfsdk:"version_id" json:"version_id,optional"`
	Part                        types.String                                `tfsdk:"part" json:"part,optional"`
	Environment                 types.String                                `tfsdk:"environment" json:"environment,optional"`
	OldName                     types.String                                `tfsdk:"old_name" json:"old_name,optional"`
	AllowedDestinationAddresses *[]types.String                             `tfsdk:"allowed_destination_addresses" json:"allowed_destination_addresses,optional"`
	AllowedSenderAddresses      *[]types.String                             `tfsdk:"allowed_sender_addresses" json:"allowed_sender_addresses,optional"`
	DestinationAddress          types.String                                `tfsdk:"destination_address" json:"destination_address,optional"`
	Service                     types.String                                `tfsdk:"service" json:"service,optional"`
	DispatchNamespace           types.String                                `tfsdk:"dispatch_namespace" json:"dispatch_namespace,optional"`
	Entrypoint                  types.String                                `tfsdk:"entrypoint" json:"entrypoint,optional"`
	ServiceID                   types.String                                `tfsdk:"service_id" json:"service_id,optional"`
	NetworkID                   types.String                                `tfsdk:"network_id" json:"network_id,optional"`
	TunnelID                    types.String                                `tfsdk:"tunnel_id" json:"tunnel_id,optional"`
}

type WorkersScriptMetadataBindingsOutboundModel struct {
	Params *[]*WorkersScriptMetadataBindingsOutboundParamsModel `tfsdk:"params" json:"params,optional"`
	Worker *WorkersScriptMetadataBindingsOutboundWorkerModel    `tfsdk:"worker" json:"worker,optional"`
}

type WorkersScriptMetadataBindingsOutboundParamsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
}

type WorkersScriptMetadataBindingsOutboundWorkerModel struct {
	Entrypoint  types.String `tfsdk:"entrypoint" json:"entrypoint,optional"`
	Environment types.String `tfsdk:"environment" json:"environment,optional"`
	Service     types.String `tfsdk:"service" json:"service,optional"`
}

type WorkersScriptMetadataBindingsRetryModel struct {
	MaxAttempts types.Int64 `tfsdk:"max_attempts" json:"max_attempts,optional"`
	TimeoutMs   types.Int64 `tfsdk:"timeout_ms" json:"timeout_ms,optional"`
}

type WorkersScriptMetadataBindingsSimpleModel struct {
	Limit             types.Float64 `tfsdk:"limit" json:"limit,required"`
	Period            types.Int64   `tfsdk:"period" json:"period,required"`
	MitigationTimeout types.Int64   `tfsdk:"mitigation_timeout" json:"mitigation_timeout,optional"`
}

type WorkersScriptMetadataCacheOptionsModel struct {
	Enabled           types.Bool `tfsdk:"enabled" json:"enabled,computed_optional"`
	CrossVersionCache types.Bool `tfsdk:"cross_version_cache" json:"cross_version_cache,computed_optional"`
}

type WorkersScriptMetadataCodeUpdateStrategyModel struct {
	Mode     types.String  `tfsdk:"mode" json:"mode,required"`
	MaxDelay types.Float64 `tfsdk:"max_delay" json:"max_delay,optional"`
}

type WorkersScriptMetadataExportsModel struct {
	Type  types.String                            `tfsdk:"type" json:"type,required"`
	Cache *WorkersScriptMetadataExportsCacheModel `tfsdk:"cache" json:"cache,optional"`
}

type WorkersScriptMetadataExportsCacheModel struct {
	Enabled types.Bool `tfsdk:"enabled" json:"enabled,required"`
}

type WorkersScriptMetadataExportsReconciliationModel struct {
	Created          customfield.List[types.String]                                                               `tfsdk:"created" json:"created,computed"`
	Deleted          customfield.List[types.String]                                                               `tfsdk:"deleted" json:"deleted,computed"`
	Info             customfield.NestedObjectList[WorkersScriptMetadataExportsReconciliationInfoModel]            `tfsdk:"info" json:"info,computed"`
	RemovableEntries customfield.List[types.String]                                                               `tfsdk:"removable_entries" json:"removable_entries,computed"`
	Renamed          customfield.NestedObjectList[WorkersScriptMetadataExportsReconciliationRenamedModel]         `tfsdk:"renamed" json:"renamed,computed"`
	TransferPending  customfield.NestedObjectList[WorkersScriptMetadataExportsReconciliationTransferPendingModel] `tfsdk:"transfer_pending" json:"transfer_pending,computed"`
	Transferred      customfield.NestedObjectList[WorkersScriptMetadataExportsReconciliationTransferredModel]     `tfsdk:"transferred" json:"transferred,computed"`
	Updated          customfield.List[types.String]                                                               `tfsdk:"updated" json:"updated,computed"`
	Warnings         customfield.NestedObjectList[WorkersScriptMetadataExportsReconciliationWarningsModel]        `tfsdk:"warnings" json:"warnings,computed"`
}

type WorkersScriptMetadataExportsReconciliationInfoModel struct {
	Class              types.String                   `tfsdk:"class" json:"class,computed"`
	Message            types.String                   `tfsdk:"message" json:"message,computed"`
	Scenario           types.String                   `tfsdk:"scenario" json:"scenario,computed"`
	NamespaceID        types.String                   `tfsdk:"namespace_id" json:"namespace_id,computed"`
	ReferencingScripts customfield.List[types.String] `tfsdk:"referencing_scripts" json:"referencing_scripts,computed"`
}

type WorkersScriptMetadataExportsReconciliationRenamedModel struct {
	From types.String `tfsdk:"from" json:"from,computed"`
	To   types.String `tfsdk:"to" json:"to,computed"`
}

type WorkersScriptMetadataExportsReconciliationTransferPendingModel struct {
	Class types.String `tfsdk:"class" json:"class,computed"`
	From  types.String `tfsdk:"from" json:"from,computed"`
}

type WorkersScriptMetadataExportsReconciliationTransferredModel struct {
	Class types.String `tfsdk:"class" json:"class,computed"`
	Phase types.String `tfsdk:"phase" json:"phase,computed"`
	To    types.String `tfsdk:"to" json:"to,computed"`
}

type WorkersScriptMetadataExportsReconciliationWarningsModel struct {
	Class       types.String `tfsdk:"class" json:"class,computed"`
	Message     types.String `tfsdk:"message" json:"message,computed"`
	Scenario    types.String `tfsdk:"scenario" json:"scenario,computed"`
	NamespaceID types.String `tfsdk:"namespace_id" json:"namespace_id,computed"`
}

type WorkersScriptMetadataLimitsModel struct {
	CPUMs       types.Int64 `tfsdk:"cpu_ms" json:"cpu_ms,optional"`
	Subrequests types.Int64 `tfsdk:"subrequests" json:"subrequests,optional"`
}

type WorkersScriptMetadataMigrationsModel struct {
	DeletedClasses     *[]types.String                                            `tfsdk:"deleted_classes" json:"deleted_classes,optional"`
	NewClasses         *[]types.String                                            `tfsdk:"new_classes" json:"new_classes,optional"`
	NewSqliteClasses   *[]types.String                                            `tfsdk:"new_sqlite_classes" json:"new_sqlite_classes,optional"`
	NewTag             types.String                                               `tfsdk:"new_tag" json:"new_tag,optional"`
	OldTag             types.String                                               `tfsdk:"old_tag" json:"old_tag,optional"`
	RenamedClasses     *[]*WorkersScriptMetadataMigrationsRenamedClassesModel     `tfsdk:"renamed_classes" json:"renamed_classes,optional"`
	TransferredClasses *[]*WorkersScriptMetadataMigrationsTransferredClassesModel `tfsdk:"transferred_classes" json:"transferred_classes,optional"`
	Steps              *[]*WorkersScriptMetadataMigrationsStepsModel              `tfsdk:"steps" json:"steps,optional"`
}

type WorkersScriptMetadataMigrationsRenamedClassesModel struct {
	From types.String `tfsdk:"from" json:"from,optional"`
	To   types.String `tfsdk:"to" json:"to,optional"`
}

type WorkersScriptMetadataMigrationsTransferredClassesModel struct {
	From       types.String `tfsdk:"from" json:"from,optional"`
	FromScript types.String `tfsdk:"from_script" json:"from_script,optional"`
	To         types.String `tfsdk:"to" json:"to,optional"`
}

type WorkersScriptMetadataMigrationsStepsModel struct {
	DeletedClasses     *[]types.String                                                 `tfsdk:"deleted_classes" json:"deleted_classes,optional"`
	NewClasses         *[]types.String                                                 `tfsdk:"new_classes" json:"new_classes,optional"`
	NewSqliteClasses   *[]types.String                                                 `tfsdk:"new_sqlite_classes" json:"new_sqlite_classes,optional"`
	RenamedClasses     *[]*WorkersScriptMetadataMigrationsStepsRenamedClassesModel     `tfsdk:"renamed_classes" json:"renamed_classes,optional"`
	TransferredClasses *[]*WorkersScriptMetadataMigrationsStepsTransferredClassesModel `tfsdk:"transferred_classes" json:"transferred_classes,optional"`
}

type WorkersScriptMetadataMigrationsStepsRenamedClassesModel struct {
	From types.String `tfsdk:"from" json:"from,optional"`
	To   types.String `tfsdk:"to" json:"to,optional"`
}

type WorkersScriptMetadataMigrationsStepsTransferredClassesModel struct {
	From       types.String `tfsdk:"from" json:"from,optional"`
	FromScript types.String `tfsdk:"from_script" json:"from_script,optional"`
	To         types.String `tfsdk:"to" json:"to,optional"`
}

type WorkersScriptMetadataObservabilityModel struct {
	Enabled           types.Bool                                     `tfsdk:"enabled" json:"enabled,required"`
	Agents            *WorkersScriptMetadataObservabilityAgentsModel `tfsdk:"agents" json:"agents,optional"`
	HeadSamplingRate  types.Float64                                  `tfsdk:"head_sampling_rate" json:"head_sampling_rate,optional"`
	Issues            *WorkersScriptMetadataObservabilityIssuesModel `tfsdk:"issues" json:"issues,optional"`
	Logs              *WorkersScriptMetadataObservabilityLogsModel   `tfsdk:"logs" json:"logs,optional"`
	RedactQueryString types.Bool                                     `tfsdk:"redact_query_string" json:"redact_query_string,computed_optional"`
	Traces            *WorkersScriptMetadataObservabilityTracesModel `tfsdk:"traces" json:"traces,optional"`
}

type WorkersScriptMetadataObservabilityAgentsModel struct {
	Enabled          types.Bool    `tfsdk:"enabled" json:"enabled,optional"`
	HeadSamplingRate types.Float64 `tfsdk:"head_sampling_rate" json:"head_sampling_rate,optional"`
	Persist          types.Bool    `tfsdk:"persist" json:"persist,computed_optional"`
}

type WorkersScriptMetadataObservabilityIssuesModel struct {
	Enabled types.Bool `tfsdk:"enabled" json:"enabled,optional"`
}

type WorkersScriptMetadataObservabilityLogsModel struct {
	Enabled          types.Bool      `tfsdk:"enabled" json:"enabled,required"`
	InvocationLogs   types.Bool      `tfsdk:"invocation_logs" json:"invocation_logs,required"`
	Destinations     *[]types.String `tfsdk:"destinations" json:"destinations,optional"`
	HeadSamplingRate types.Float64   `tfsdk:"head_sampling_rate" json:"head_sampling_rate,optional"`
	Persist          types.Bool      `tfsdk:"persist" json:"persist,computed_optional"`
}

type WorkersScriptMetadataObservabilityTracesModel struct {
	Destinations      *[]types.String `tfsdk:"destinations" json:"destinations,optional"`
	Enabled           types.Bool      `tfsdk:"enabled" json:"enabled,optional"`
	HeadSamplingRate  types.Float64   `tfsdk:"head_sampling_rate" json:"head_sampling_rate,optional"`
	Persist           types.Bool      `tfsdk:"persist" json:"persist,computed_optional"`
	PropagationPolicy types.String    `tfsdk:"propagation_policy" json:"propagation_policy,optional"`
}

type WorkersScriptMetadataPackageDependenciesModel struct {
	InstalledVersion   types.String `tfsdk:"installed_version" json:"installedVersion,required"`
	Name               types.String `tfsdk:"name" json:"name,required"`
	PackageJsonVersion types.String `tfsdk:"package_json_version" json:"packageJsonVersion,required"`
}

type WorkersScriptMetadataPlacementModel struct {
	Mode           types.String                                  `tfsdk:"mode" json:"mode,optional"`
	LastAnalyzedAt timetypes.RFC3339                             `tfsdk:"last_analyzed_at" json:"last_analyzed_at,computed" format:"date-time"`
	Status         types.String                                  `tfsdk:"status" json:"status,computed"`
	Region         types.String                                  `tfsdk:"region" json:"region,optional"`
	Hostname       types.String                                  `tfsdk:"hostname" json:"hostname,optional"`
	Host           types.String                                  `tfsdk:"host" json:"host,optional"`
	Target         *[]*WorkersScriptMetadataPlacementTargetModel `tfsdk:"target" json:"target,optional"`
}

type WorkersScriptMetadataPlacementTargetModel struct {
	Region   types.String `tfsdk:"region" json:"region,optional"`
	Hostname types.String `tfsdk:"hostname" json:"hostname,optional"`
	Host     types.String `tfsdk:"host" json:"host,optional"`
}

type WorkersScriptMetadataTailConsumersModel struct {
	Service     types.String `tfsdk:"service" json:"service,required"`
	Environment types.String `tfsdk:"environment" json:"environment,optional"`
	Namespace   types.String `tfsdk:"namespace" json:"namespace,optional"`
}

type WorkersScriptNamedHandlersModel struct {
	Handlers customfield.List[types.String] `tfsdk:"handlers" json:"handlers,computed"`
	Name     types.String                   `tfsdk:"name" json:"name,computed"`
}

type WorkersScriptObservabilityModel struct {
	Enabled           types.Bool                                                      `tfsdk:"enabled" json:"enabled,computed"`
	Agents            customfield.NestedObject[WorkersScriptObservabilityAgentsModel] `tfsdk:"agents" json:"agents,computed"`
	HeadSamplingRate  types.Float64                                                   `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Issues            customfield.NestedObject[WorkersScriptObservabilityIssuesModel] `tfsdk:"issues" json:"issues,computed"`
	Logs              customfield.NestedObject[WorkersScriptObservabilityLogsModel]   `tfsdk:"logs" json:"logs,computed"`
	RedactQueryString types.Bool                                                      `tfsdk:"redact_query_string" json:"redact_query_string,computed"`
	Traces            customfield.NestedObject[WorkersScriptObservabilityTracesModel] `tfsdk:"traces" json:"traces,computed"`
}

type WorkersScriptObservabilityAgentsModel struct {
	Enabled          types.Bool    `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate types.Float64 `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Persist          types.Bool    `tfsdk:"persist" json:"persist,computed"`
}

type WorkersScriptObservabilityIssuesModel struct {
	Enabled types.Bool `tfsdk:"enabled" json:"enabled,computed"`
}

type WorkersScriptObservabilityLogsModel struct {
	Enabled          types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	InvocationLogs   types.Bool                     `tfsdk:"invocation_logs" json:"invocation_logs,computed"`
	Destinations     customfield.List[types.String] `tfsdk:"destinations" json:"destinations,computed"`
	HeadSamplingRate types.Float64                  `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Persist          types.Bool                     `tfsdk:"persist" json:"persist,computed"`
}

type WorkersScriptObservabilityTracesModel struct {
	Destinations      customfield.List[types.String] `tfsdk:"destinations" json:"destinations,computed"`
	Enabled           types.Bool                     `tfsdk:"enabled" json:"enabled,computed"`
	HeadSamplingRate  types.Float64                  `tfsdk:"head_sampling_rate" json:"head_sampling_rate,computed"`
	Persist           types.Bool                     `tfsdk:"persist" json:"persist,computed"`
	PropagationPolicy types.String                   `tfsdk:"propagation_policy" json:"propagation_policy,computed"`
}

type WorkersScriptPlacementModel struct {
	Mode           types.String                                                    `tfsdk:"mode" json:"mode,computed"`
	LastAnalyzedAt timetypes.RFC3339                                               `tfsdk:"last_analyzed_at" json:"last_analyzed_at,computed" format:"date-time"`
	Status         types.String                                                    `tfsdk:"status" json:"status,computed"`
	Region         types.String                                                    `tfsdk:"region" json:"region,computed"`
	Hostname       types.String                                                    `tfsdk:"hostname" json:"hostname,computed"`
	Host           types.String                                                    `tfsdk:"host" json:"host,computed"`
	Target         customfield.NestedObjectList[WorkersScriptPlacementTargetModel] `tfsdk:"target" json:"target,computed"`
}

type WorkersScriptPlacementTargetModel struct {
	Region   types.String `tfsdk:"region" json:"region,computed"`
	Hostname types.String `tfsdk:"hostname" json:"hostname,computed"`
	Host     types.String `tfsdk:"host" json:"host,computed"`
}

type WorkersScriptTailConsumersModel struct {
	Service     types.String `tfsdk:"service" json:"service,computed"`
	Environment types.String `tfsdk:"environment" json:"environment,computed"`
	Namespace   types.String `tfsdk:"namespace" json:"namespace,computed"`
}
