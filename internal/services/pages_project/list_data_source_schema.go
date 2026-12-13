// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pages_project

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*PagesProjectsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Pages Metadata Read",
				"Pages Read",
				"Pages Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Identifier.",
				Optional:    true,
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"result": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[PagesProjectsResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "ID of the project.",
							Computed:    true,
						},
						"canonical_deployment": schema.SingleNestedAttribute{
							Description: "Most recent production deployment of the project.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[PagesProjectsCanonicalDeploymentDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "Id of the deployment.",
									Computed:    true,
								},
								"aliases": schema.ListAttribute{
									Description: "A list of alias URLs pointing to this deployment.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"build_config": schema.SingleNestedAttribute{
									Description: "Configs for the project build process.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsCanonicalDeploymentBuildConfigDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"web_analytics_tag": schema.StringAttribute{
											Description: "The classifying tag for analytics.",
											Computed:    true,
										},
										"web_analytics_token": schema.StringAttribute{
											Description: "The auth token for analytics.",
											Computed:    true,
											Sensitive:   true,
										},
										"build_caching": schema.BoolAttribute{
											Description: "Enable build caching for the project.",
											Computed:    true,
										},
										"build_command": schema.StringAttribute{
											Description: "Command used to build project.",
											Computed:    true,
										},
										"destination_dir": schema.StringAttribute{
											Description: "Assets output directory of the build.",
											Computed:    true,
										},
										"root_dir": schema.StringAttribute{
											Description: "Directory to run the command.",
											Computed:    true,
										},
									},
								},
								"created_on": schema.StringAttribute{
									Description: "When the deployment was created.",
									Computed:    true,
									CustomType:  timetypes.RFC3339Type{},
								},
								"deployment_trigger": schema.SingleNestedAttribute{
									Description: "Info about what caused the deployment.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsCanonicalDeploymentDeploymentTriggerDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"metadata": schema.SingleNestedAttribute{
											Description: "Additional info about the trigger.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[PagesProjectsCanonicalDeploymentDeploymentTriggerMetadataDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"branch": schema.StringAttribute{
													Description: "Where the trigger happened.",
													Computed:    true,
												},
												"commit_dirty": schema.BoolAttribute{
													Description: "Whether the deployment trigger commit was dirty.",
													Computed:    true,
												},
												"commit_hash": schema.StringAttribute{
													Description: "Hash of the deployment trigger commit.",
													Computed:    true,
												},
												"commit_message": schema.StringAttribute{
													Description: "Message of the deployment trigger commit.",
													Computed:    true,
												},
											},
										},
										"type": schema.StringAttribute{
											Description: "What caused the deployment.\nAvailable values: \"github:push\", \"ad_hoc\", \"deploy_hook\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"github:push",
													"ad_hoc",
													"deploy_hook",
												),
											},
										},
									},
								},
								"env_vars": schema.MapNestedAttribute{
									Description: "Environment variables used for builds and Pages Functions.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectMapType[PagesProjectsCanonicalDeploymentEnvVarsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"type": schema.StringAttribute{
												Description: `Available values: "plain_text", "secret_text".`,
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("plain_text", "secret_text"),
												},
											},
											"value": schema.StringAttribute{
												Description: "For `type: plain_text`: Environment variable value.\n\nFor `type: secret_text`: Secret value.",
												Computed:    true,
												Sensitive:   true,
											},
										},
									},
								},
								"environment": schema.StringAttribute{
									Description: "Type of deploy.\nAvailable values: \"preview\", \"production\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("preview", "production"),
									},
								},
								"is_skipped": schema.BoolAttribute{
									Description: "Whether the deployment was skipped.",
									Computed:    true,
								},
								"latest_stage": schema.SingleNestedAttribute{
									Description: "The status of the deployment.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsCanonicalDeploymentLatestStageDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"ended_on": schema.StringAttribute{
											Description: "When the stage ended.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"name": schema.StringAttribute{
											Description: "The current build stage.\nAvailable values: \"queued\", \"initialize\", \"clone_repo\", \"build\", \"deploy\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"queued",
													"initialize",
													"clone_repo",
													"build",
													"deploy",
												),
											},
										},
										"started_on": schema.StringAttribute{
											Description: "When the stage started.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"status": schema.StringAttribute{
											Description: "State of the current stage.\nAvailable values: \"success\", \"idle\", \"active\", \"failure\", \"canceled\", \"skipped\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"success",
													"idle",
													"active",
													"failure",
													"canceled",
													"skipped",
												),
											},
										},
									},
								},
								"modified_on": schema.StringAttribute{
									Description: "When the deployment was last modified.",
									Computed:    true,
									CustomType:  timetypes.RFC3339Type{},
								},
								"project_id": schema.StringAttribute{
									Description: "Id of the project.",
									Computed:    true,
								},
								"project_name": schema.StringAttribute{
									Description: "Name of the Pages project. Must begin with a lowercase letter or digit and contain only lowercase letters, digits, and hyphens.",
									Computed:    true,
								},
								"short_id": schema.StringAttribute{
									Description: "Short Id (8 character) of the deployment.",
									Computed:    true,
								},
								"source": schema.SingleNestedAttribute{
									Description: "Configs for the project source control.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsCanonicalDeploymentSourceDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"config": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[PagesProjectsCanonicalDeploymentSourceConfigDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"deployments_enabled": schema.BoolAttribute{
													Description:        "Whether to enable automatic deployments when pushing to the source repository.\nWhen disabled, no deployments (production or preview) will be triggered automatically.",
													Computed:           true,
													DeprecationMessage: "Use `production_deployments_enabled` and `preview_deployment_setting` for more granular control.",
												},
												"owner": schema.StringAttribute{
													Description: "The owner of the repository.",
													Computed:    true,
												},
												"owner_id": schema.StringAttribute{
													Description: "The owner ID of the repository.",
													Computed:    true,
												},
												"path_excludes": schema.ListAttribute{
													Description: "A list of paths that should be excluded from triggering a preview deployment. Wildcard syntax (`*`) is supported.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"path_includes": schema.ListAttribute{
													Description: "A list of paths that should be watched to trigger a preview deployment. Wildcard syntax (`*`) is supported.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"pr_comments_enabled": schema.BoolAttribute{
													Description: "Whether to enable PR comments.",
													Computed:    true,
												},
												"preview_branch_excludes": schema.ListAttribute{
													Description: "A list of branches that should not trigger a preview deployment. Wildcard syntax (`*`) is supported. Must be used with `preview_deployment_setting` set to `custom`.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"preview_branch_includes": schema.ListAttribute{
													Description: "A list of branches that should trigger a preview deployment. Wildcard syntax (`*`) is supported. Must be used with `preview_deployment_setting` set to `custom`.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"preview_deployment_setting": schema.StringAttribute{
													Description: "Controls whether commits to preview branches trigger a preview deployment.\nAvailable values: \"all\", \"none\", \"custom\".",
													Computed:    true,
													Validators: []validator.String{
														stringvalidator.OneOfCaseInsensitive(
															"all",
															"none",
															"custom",
														),
													},
												},
												"production_branch": schema.StringAttribute{
													Description: "The production branch of the repository.",
													Computed:    true,
												},
												"production_deployments_enabled": schema.BoolAttribute{
													Description: "Whether to trigger a production deployment on commits to the production branch.",
													Computed:    true,
												},
												"repo_id": schema.StringAttribute{
													Description: "The ID of the repository.",
													Computed:    true,
												},
												"repo_name": schema.StringAttribute{
													Description: "The name of the repository.",
													Computed:    true,
												},
											},
										},
										"type": schema.StringAttribute{
											Description: "The source control management provider.\nAvailable values: \"github\", \"gitlab\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("github", "gitlab"),
											},
										},
									},
								},
								"stages": schema.ListNestedAttribute{
									Description: "List of past stages.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[PagesProjectsCanonicalDeploymentStagesDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"ended_on": schema.StringAttribute{
												Description: "When the stage ended.",
												Computed:    true,
												CustomType:  timetypes.RFC3339Type{},
											},
											"name": schema.StringAttribute{
												Description: "The current build stage.\nAvailable values: \"queued\", \"initialize\", \"clone_repo\", \"build\", \"deploy\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"queued",
														"initialize",
														"clone_repo",
														"build",
														"deploy",
													),
												},
											},
											"started_on": schema.StringAttribute{
												Description: "When the stage started.",
												Computed:    true,
												CustomType:  timetypes.RFC3339Type{},
											},
											"status": schema.StringAttribute{
												Description: "State of the current stage.\nAvailable values: \"success\", \"idle\", \"active\", \"failure\", \"canceled\", \"skipped\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"success",
														"idle",
														"active",
														"failure",
														"canceled",
														"skipped",
													),
												},
											},
										},
									},
								},
								"url": schema.StringAttribute{
									Description: "The live URL to view this deployment.",
									Computed:    true,
								},
								"skip_reason": schema.StringAttribute{
									Description: "Why the deployment was skipped.\nAvailable values: \"commit_message\", \"preview_deployments_disabled\", \"production_deployments_disabled\", \"path_config\", \"branch_config\", \"pages_to_workers_conversion\", \"superseded_queued_build\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"commit_message",
											"preview_deployments_disabled",
											"production_deployments_disabled",
											"path_config",
											"branch_config",
											"pages_to_workers_conversion",
											"superseded_queued_build",
										),
									},
								},
								"uses_functions": schema.BoolAttribute{
									Description: "Whether the deployment uses functions.",
									Computed:    true,
								},
							},
						},
						"created_on": schema.StringAttribute{
							Description: "When the project was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"deployment_configs": schema.SingleNestedAttribute{
							Description: "Configs for deployments in a project.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[PagesProjectsDeploymentConfigsDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"preview": schema.SingleNestedAttribute{
									Description: "Configs for preview deploys.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsDeploymentConfigsPreviewDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"always_use_latest_compatibility_date": schema.BoolAttribute{
											Description: "Whether to always use the latest compatibility date for Pages Functions.",
											Computed:    true,
										},
										"build_image_major_version": schema.Int64Attribute{
											Description: "The major version of the build image to use for Pages Functions. Version 1 is retired and its projects are moved to version 3. Once a project's builds have been moved, this is the version the builds run on and `build_image_auto_upgrade` is set on the project.",
											Computed:    true,
										},
										"compatibility_date": schema.StringAttribute{
											Description: "Compatibility date used for Pages Functions.",
											Computed:    true,
										},
										"compatibility_flags": schema.ListAttribute{
											Description: "Compatibility flags used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"env_vars": schema.MapNestedAttribute{
											Description: "Environment variables used for builds and Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewEnvVarsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"type": schema.StringAttribute{
														Description: `Available values: "plain_text", "secret_text".`,
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive("plain_text", "secret_text"),
														},
													},
													"value": schema.StringAttribute{
														Description: "For `type: plain_text`: Environment variable value.\n\nFor `type: secret_text`: Secret value.",
														Computed:    true,
														Sensitive:   true,
													},
												},
											},
										},
										"fail_open": schema.BoolAttribute{
											Description: "Whether to fail open when the deployment config cannot be applied.",
											Computed:    true,
										},
										"usage_model": schema.StringAttribute{
											Description:        "The usage model for Pages Functions.\nAvailable values: \"standard\", \"bundled\", \"unbound\".",
											Computed:           true,
											DeprecationMessage: "All new projects now use the Standard usage model.",
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"standard",
													"bundled",
													"unbound",
												),
											},
										},
										"ai_bindings": schema.MapNestedAttribute{
											Description: "Constellation bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewAIBindingsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"project_id": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"analytics_engine_datasets": schema.MapNestedAttribute{
											Description: "Analytics Engine bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewAnalyticsEngineDatasetsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"dataset": schema.StringAttribute{
														Description: "Name of the dataset.",
														Computed:    true,
													},
												},
											},
										},
										"browsers": schema.MapNestedAttribute{
											Description: "Browser bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewBrowsersDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{},
											},
										},
										"d1_databases": schema.MapNestedAttribute{
											Description: "D1 databases used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewD1DatabasesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"id": schema.StringAttribute{
														Description: "UUID of the D1 database.",
														Computed:    true,
													},
												},
											},
										},
										"durable_object_namespaces": schema.MapNestedAttribute{
											Description: "Durable Object namespaces used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewDurableObjectNamespacesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"namespace_id": schema.StringAttribute{
														Description: "ID of the Durable Object namespace.",
														Computed:    true,
													},
												},
											},
										},
										"hyperdrive_bindings": schema.MapNestedAttribute{
											Description: "Hyperdrive bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewHyperdriveBindingsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"id": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"kv_namespaces": schema.MapNestedAttribute{
											Description: "KV namespaces used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewKVNamespacesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"namespace_id": schema.StringAttribute{
														Description: "ID of the KV namespace.",
														Computed:    true,
													},
												},
											},
										},
										"limits": schema.SingleNestedAttribute{
											Description: "Limits for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[PagesProjectsDeploymentConfigsPreviewLimitsDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"cpu_ms": schema.Int64Attribute{
													Description: "CPU time limit in milliseconds.",
													Computed:    true,
												},
											},
										},
										"mtls_certificates": schema.MapNestedAttribute{
											Description: "mTLS bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewMTLSCertificatesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"certificate_id": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"placement": schema.SingleNestedAttribute{
											Description: "Placement setting used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[PagesProjectsDeploymentConfigsPreviewPlacementDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"mode": schema.StringAttribute{
													Description: "Placement mode.",
													Computed:    true,
												},
											},
										},
										"queue_producers": schema.MapNestedAttribute{
											Description: "Queue Producer bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewQueueProducersDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"name": schema.StringAttribute{
														Description: "Name of the Queue.",
														Computed:    true,
													},
												},
											},
										},
										"r2_buckets": schema.MapNestedAttribute{
											Description: "R2 buckets used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewR2BucketsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"name": schema.StringAttribute{
														Description: "Name of the R2 bucket.",
														Computed:    true,
													},
													"jurisdiction": schema.StringAttribute{
														Description: "Jurisdiction of the R2 bucket.",
														Computed:    true,
													},
												},
											},
										},
										"services": schema.MapNestedAttribute{
											Description: "Services used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewServicesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"environment": schema.StringAttribute{
														Description: "The Service environment.",
														Computed:    true,
													},
													"service": schema.StringAttribute{
														Description: "The Service name.",
														Computed:    true,
													},
													"entrypoint": schema.StringAttribute{
														Description: "The entrypoint to bind to.",
														Computed:    true,
													},
												},
											},
										},
										"vectorize_bindings": schema.MapNestedAttribute{
											Description: "Vectorize bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsPreviewVectorizeBindingsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"index_name": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"wrangler_config_hash": schema.StringAttribute{
											Description: "Hash of the Wrangler configuration used for the deployment.",
											Computed:    true,
										},
									},
								},
								"production": schema.SingleNestedAttribute{
									Description: "Configs for production deploys.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsDeploymentConfigsProductionDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"always_use_latest_compatibility_date": schema.BoolAttribute{
											Description: "Whether to always use the latest compatibility date for Pages Functions.",
											Computed:    true,
										},
										"build_image_major_version": schema.Int64Attribute{
											Description: "The major version of the build image to use for Pages Functions. Version 1 is retired and its projects are moved to version 3. Once a project's builds have been moved, this is the version the builds run on and `build_image_auto_upgrade` is set on the project.",
											Computed:    true,
										},
										"compatibility_date": schema.StringAttribute{
											Description: "Compatibility date used for Pages Functions.",
											Computed:    true,
										},
										"compatibility_flags": schema.ListAttribute{
											Description: "Compatibility flags used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"env_vars": schema.MapNestedAttribute{
											Description: "Environment variables used for builds and Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionEnvVarsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"type": schema.StringAttribute{
														Description: `Available values: "plain_text", "secret_text".`,
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive("plain_text", "secret_text"),
														},
													},
													"value": schema.StringAttribute{
														Description: "For `type: plain_text`: Environment variable value.\n\nFor `type: secret_text`: Secret value.",
														Computed:    true,
														Sensitive:   true,
													},
												},
											},
										},
										"fail_open": schema.BoolAttribute{
											Description: "Whether to fail open when the deployment config cannot be applied.",
											Computed:    true,
										},
										"usage_model": schema.StringAttribute{
											Description:        "The usage model for Pages Functions.\nAvailable values: \"standard\", \"bundled\", \"unbound\".",
											Computed:           true,
											DeprecationMessage: "All new projects now use the Standard usage model.",
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"standard",
													"bundled",
													"unbound",
												),
											},
										},
										"ai_bindings": schema.MapNestedAttribute{
											Description: "Constellation bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionAIBindingsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"project_id": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"analytics_engine_datasets": schema.MapNestedAttribute{
											Description: "Analytics Engine bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionAnalyticsEngineDatasetsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"dataset": schema.StringAttribute{
														Description: "Name of the dataset.",
														Computed:    true,
													},
												},
											},
										},
										"browsers": schema.MapNestedAttribute{
											Description: "Browser bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionBrowsersDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{},
											},
										},
										"d1_databases": schema.MapNestedAttribute{
											Description: "D1 databases used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionD1DatabasesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"id": schema.StringAttribute{
														Description: "UUID of the D1 database.",
														Computed:    true,
													},
												},
											},
										},
										"durable_object_namespaces": schema.MapNestedAttribute{
											Description: "Durable Object namespaces used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionDurableObjectNamespacesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"namespace_id": schema.StringAttribute{
														Description: "ID of the Durable Object namespace.",
														Computed:    true,
													},
												},
											},
										},
										"hyperdrive_bindings": schema.MapNestedAttribute{
											Description: "Hyperdrive bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionHyperdriveBindingsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"id": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"kv_namespaces": schema.MapNestedAttribute{
											Description: "KV namespaces used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionKVNamespacesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"namespace_id": schema.StringAttribute{
														Description: "ID of the KV namespace.",
														Computed:    true,
													},
												},
											},
										},
										"limits": schema.SingleNestedAttribute{
											Description: "Limits for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[PagesProjectsDeploymentConfigsProductionLimitsDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"cpu_ms": schema.Int64Attribute{
													Description: "CPU time limit in milliseconds.",
													Computed:    true,
												},
											},
										},
										"mtls_certificates": schema.MapNestedAttribute{
											Description: "mTLS bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionMTLSCertificatesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"certificate_id": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"placement": schema.SingleNestedAttribute{
											Description: "Placement setting used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[PagesProjectsDeploymentConfigsProductionPlacementDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"mode": schema.StringAttribute{
													Description: "Placement mode.",
													Computed:    true,
												},
											},
										},
										"queue_producers": schema.MapNestedAttribute{
											Description: "Queue Producer bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionQueueProducersDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"name": schema.StringAttribute{
														Description: "Name of the Queue.",
														Computed:    true,
													},
												},
											},
										},
										"r2_buckets": schema.MapNestedAttribute{
											Description: "R2 buckets used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionR2BucketsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"name": schema.StringAttribute{
														Description: "Name of the R2 bucket.",
														Computed:    true,
													},
													"jurisdiction": schema.StringAttribute{
														Description: "Jurisdiction of the R2 bucket.",
														Computed:    true,
													},
												},
											},
										},
										"services": schema.MapNestedAttribute{
											Description: "Services used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionServicesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"environment": schema.StringAttribute{
														Description: "The Service environment.",
														Computed:    true,
													},
													"service": schema.StringAttribute{
														Description: "The Service name.",
														Computed:    true,
													},
													"entrypoint": schema.StringAttribute{
														Description: "The entrypoint to bind to.",
														Computed:    true,
													},
												},
											},
										},
										"vectorize_bindings": schema.MapNestedAttribute{
											Description: "Vectorize bindings used for Pages Functions.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[PagesProjectsDeploymentConfigsProductionVectorizeBindingsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"index_name": schema.StringAttribute{
														Computed: true,
													},
												},
											},
										},
										"wrangler_config_hash": schema.StringAttribute{
											Description: "Hash of the Wrangler configuration used for the deployment.",
											Computed:    true,
										},
									},
								},
							},
						},
						"framework": schema.StringAttribute{
							Description: "Framework the project is using.",
							Computed:    true,
						},
						"framework_version": schema.StringAttribute{
							Description: "Version of the framework the project is using.",
							Computed:    true,
						},
						"latest_deployment": schema.SingleNestedAttribute{
							Description: "Most recent deployment of the project.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[PagesProjectsLatestDeploymentDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "Id of the deployment.",
									Computed:    true,
								},
								"aliases": schema.ListAttribute{
									Description: "A list of alias URLs pointing to this deployment.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"build_config": schema.SingleNestedAttribute{
									Description: "Configs for the project build process.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsLatestDeploymentBuildConfigDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"web_analytics_tag": schema.StringAttribute{
											Description: "The classifying tag for analytics.",
											Computed:    true,
										},
										"web_analytics_token": schema.StringAttribute{
											Description: "The auth token for analytics.",
											Computed:    true,
											Sensitive:   true,
										},
										"build_caching": schema.BoolAttribute{
											Description: "Enable build caching for the project.",
											Computed:    true,
										},
										"build_command": schema.StringAttribute{
											Description: "Command used to build project.",
											Computed:    true,
										},
										"destination_dir": schema.StringAttribute{
											Description: "Assets output directory of the build.",
											Computed:    true,
										},
										"root_dir": schema.StringAttribute{
											Description: "Directory to run the command.",
											Computed:    true,
										},
									},
								},
								"created_on": schema.StringAttribute{
									Description: "When the deployment was created.",
									Computed:    true,
									CustomType:  timetypes.RFC3339Type{},
								},
								"deployment_trigger": schema.SingleNestedAttribute{
									Description: "Info about what caused the deployment.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsLatestDeploymentDeploymentTriggerDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"metadata": schema.SingleNestedAttribute{
											Description: "Additional info about the trigger.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[PagesProjectsLatestDeploymentDeploymentTriggerMetadataDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"branch": schema.StringAttribute{
													Description: "Where the trigger happened.",
													Computed:    true,
												},
												"commit_dirty": schema.BoolAttribute{
													Description: "Whether the deployment trigger commit was dirty.",
													Computed:    true,
												},
												"commit_hash": schema.StringAttribute{
													Description: "Hash of the deployment trigger commit.",
													Computed:    true,
												},
												"commit_message": schema.StringAttribute{
													Description: "Message of the deployment trigger commit.",
													Computed:    true,
												},
											},
										},
										"type": schema.StringAttribute{
											Description: "What caused the deployment.\nAvailable values: \"github:push\", \"ad_hoc\", \"deploy_hook\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"github:push",
													"ad_hoc",
													"deploy_hook",
												),
											},
										},
									},
								},
								"env_vars": schema.MapNestedAttribute{
									Description: "Environment variables used for builds and Pages Functions.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectMapType[PagesProjectsLatestDeploymentEnvVarsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"type": schema.StringAttribute{
												Description: `Available values: "plain_text", "secret_text".`,
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("plain_text", "secret_text"),
												},
											},
											"value": schema.StringAttribute{
												Description: "For `type: plain_text`: Environment variable value.\n\nFor `type: secret_text`: Secret value.",
												Computed:    true,
												Sensitive:   true,
											},
										},
									},
								},
								"environment": schema.StringAttribute{
									Description: "Type of deploy.\nAvailable values: \"preview\", \"production\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("preview", "production"),
									},
								},
								"is_skipped": schema.BoolAttribute{
									Description: "Whether the deployment was skipped.",
									Computed:    true,
								},
								"latest_stage": schema.SingleNestedAttribute{
									Description: "The status of the deployment.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsLatestDeploymentLatestStageDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"ended_on": schema.StringAttribute{
											Description: "When the stage ended.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"name": schema.StringAttribute{
											Description: "The current build stage.\nAvailable values: \"queued\", \"initialize\", \"clone_repo\", \"build\", \"deploy\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"queued",
													"initialize",
													"clone_repo",
													"build",
													"deploy",
												),
											},
										},
										"started_on": schema.StringAttribute{
											Description: "When the stage started.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"status": schema.StringAttribute{
											Description: "State of the current stage.\nAvailable values: \"success\", \"idle\", \"active\", \"failure\", \"canceled\", \"skipped\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"success",
													"idle",
													"active",
													"failure",
													"canceled",
													"skipped",
												),
											},
										},
									},
								},
								"modified_on": schema.StringAttribute{
									Description: "When the deployment was last modified.",
									Computed:    true,
									CustomType:  timetypes.RFC3339Type{},
								},
								"project_id": schema.StringAttribute{
									Description: "Id of the project.",
									Computed:    true,
								},
								"project_name": schema.StringAttribute{
									Description: "Name of the Pages project. Must begin with a lowercase letter or digit and contain only lowercase letters, digits, and hyphens.",
									Computed:    true,
								},
								"short_id": schema.StringAttribute{
									Description: "Short Id (8 character) of the deployment.",
									Computed:    true,
								},
								"source": schema.SingleNestedAttribute{
									Description: "Configs for the project source control.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[PagesProjectsLatestDeploymentSourceDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"config": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[PagesProjectsLatestDeploymentSourceConfigDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"deployments_enabled": schema.BoolAttribute{
													Description:        "Whether to enable automatic deployments when pushing to the source repository.\nWhen disabled, no deployments (production or preview) will be triggered automatically.",
													Computed:           true,
													DeprecationMessage: "Use `production_deployments_enabled` and `preview_deployment_setting` for more granular control.",
												},
												"owner": schema.StringAttribute{
													Description: "The owner of the repository.",
													Computed:    true,
												},
												"owner_id": schema.StringAttribute{
													Description: "The owner ID of the repository.",
													Computed:    true,
												},
												"path_excludes": schema.ListAttribute{
													Description: "A list of paths that should be excluded from triggering a preview deployment. Wildcard syntax (`*`) is supported.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"path_includes": schema.ListAttribute{
													Description: "A list of paths that should be watched to trigger a preview deployment. Wildcard syntax (`*`) is supported.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"pr_comments_enabled": schema.BoolAttribute{
													Description: "Whether to enable PR comments.",
													Computed:    true,
												},
												"preview_branch_excludes": schema.ListAttribute{
													Description: "A list of branches that should not trigger a preview deployment. Wildcard syntax (`*`) is supported. Must be used with `preview_deployment_setting` set to `custom`.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"preview_branch_includes": schema.ListAttribute{
													Description: "A list of branches that should trigger a preview deployment. Wildcard syntax (`*`) is supported. Must be used with `preview_deployment_setting` set to `custom`.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"preview_deployment_setting": schema.StringAttribute{
													Description: "Controls whether commits to preview branches trigger a preview deployment.\nAvailable values: \"all\", \"none\", \"custom\".",
													Computed:    true,
													Validators: []validator.String{
														stringvalidator.OneOfCaseInsensitive(
															"all",
															"none",
															"custom",
														),
													},
												},
												"production_branch": schema.StringAttribute{
													Description: "The production branch of the repository.",
													Computed:    true,
												},
												"production_deployments_enabled": schema.BoolAttribute{
													Description: "Whether to trigger a production deployment on commits to the production branch.",
													Computed:    true,
												},
												"repo_id": schema.StringAttribute{
													Description: "The ID of the repository.",
													Computed:    true,
												},
												"repo_name": schema.StringAttribute{
													Description: "The name of the repository.",
													Computed:    true,
												},
											},
										},
										"type": schema.StringAttribute{
											Description: "The source control management provider.\nAvailable values: \"github\", \"gitlab\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("github", "gitlab"),
											},
										},
									},
								},
								"stages": schema.ListNestedAttribute{
									Description: "List of past stages.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[PagesProjectsLatestDeploymentStagesDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"ended_on": schema.StringAttribute{
												Description: "When the stage ended.",
												Computed:    true,
												CustomType:  timetypes.RFC3339Type{},
											},
											"name": schema.StringAttribute{
												Description: "The current build stage.\nAvailable values: \"queued\", \"initialize\", \"clone_repo\", \"build\", \"deploy\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"queued",
														"initialize",
														"clone_repo",
														"build",
														"deploy",
													),
												},
											},
											"started_on": schema.StringAttribute{
												Description: "When the stage started.",
												Computed:    true,
												CustomType:  timetypes.RFC3339Type{},
											},
											"status": schema.StringAttribute{
												Description: "State of the current stage.\nAvailable values: \"success\", \"idle\", \"active\", \"failure\", \"canceled\", \"skipped\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"success",
														"idle",
														"active",
														"failure",
														"canceled",
														"skipped",
													),
												},
											},
										},
									},
								},
								"url": schema.StringAttribute{
									Description: "The live URL to view this deployment.",
									Computed:    true,
								},
								"skip_reason": schema.StringAttribute{
									Description: "Why the deployment was skipped.\nAvailable values: \"commit_message\", \"preview_deployments_disabled\", \"production_deployments_disabled\", \"path_config\", \"branch_config\", \"pages_to_workers_conversion\", \"superseded_queued_build\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"commit_message",
											"preview_deployments_disabled",
											"production_deployments_disabled",
											"path_config",
											"branch_config",
											"pages_to_workers_conversion",
											"superseded_queued_build",
										),
									},
								},
								"uses_functions": schema.BoolAttribute{
									Description: "Whether the deployment uses functions.",
									Computed:    true,
								},
							},
						},
						"name": schema.StringAttribute{
							Description: "Name of the Pages project. Must begin with a lowercase letter or digit and contain only lowercase letters, digits, and hyphens.",
							Computed:    true,
						},
						"preview_script_name": schema.StringAttribute{
							Description: "Name of the preview script.",
							Computed:    true,
						},
						"production_branch": schema.StringAttribute{
							Description: "Production branch of the project. Used to identify production deployments.",
							Computed:    true,
						},
						"production_script_name": schema.StringAttribute{
							Description: "Name of the production script.",
							Computed:    true,
						},
						"uses_functions": schema.BoolAttribute{
							Description: "Whether the project uses functions.",
							Computed:    true,
						},
						"build_config": schema.SingleNestedAttribute{
							Description: "Configs for the project build process.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[PagesProjectsBuildConfigDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"web_analytics_tag": schema.StringAttribute{
									Description: "The classifying tag for analytics.",
									Computed:    true,
								},
								"web_analytics_token": schema.StringAttribute{
									Description: "The auth token for analytics.",
									Computed:    true,
									Sensitive:   true,
								},
								"build_caching": schema.BoolAttribute{
									Description: "Enable build caching for the project.",
									Computed:    true,
								},
								"build_command": schema.StringAttribute{
									Description: "Command used to build project.",
									Computed:    true,
								},
								"destination_dir": schema.StringAttribute{
									Description: "Assets output directory of the build.",
									Computed:    true,
								},
								"root_dir": schema.StringAttribute{
									Description: "Directory to run the command.",
									Computed:    true,
								},
							},
						},
						"build_image_auto_upgrade": schema.SingleNestedAttribute{
							Description: "Present when the project is set to a retired build image major version and its builds have been moved to a newer one. `build_image_major_version` in `deployment_configs` then reports the version the builds run on.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[PagesProjectsBuildImageAutoUpgradeDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"from_version": schema.Int64Attribute{
									Description: "The retired build image major version the project is set to.",
									Computed:    true,
								},
								"to_version": schema.Int64Attribute{
									Description: "The build image major version the project's builds run on.",
									Computed:    true,
								},
							},
						},
						"domains": schema.ListAttribute{
							Description: "A list of associated custom domains for the project.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"source": schema.SingleNestedAttribute{
							Description: "Configs for the project source control.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[PagesProjectsSourceDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"config": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[PagesProjectsSourceConfigDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"deployments_enabled": schema.BoolAttribute{
											Description:        "Whether to enable automatic deployments when pushing to the source repository.\nWhen disabled, no deployments (production or preview) will be triggered automatically.",
											Computed:           true,
											DeprecationMessage: "Use `production_deployments_enabled` and `preview_deployment_setting` for more granular control.",
										},
										"owner": schema.StringAttribute{
											Description: "The owner of the repository.",
											Computed:    true,
										},
										"owner_id": schema.StringAttribute{
											Description: "The owner ID of the repository.",
											Computed:    true,
										},
										"path_excludes": schema.ListAttribute{
											Description: "A list of paths that should be excluded from triggering a preview deployment. Wildcard syntax (`*`) is supported.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"path_includes": schema.ListAttribute{
											Description: "A list of paths that should be watched to trigger a preview deployment. Wildcard syntax (`*`) is supported.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"pr_comments_enabled": schema.BoolAttribute{
											Description: "Whether to enable PR comments.",
											Computed:    true,
										},
										"preview_branch_excludes": schema.ListAttribute{
											Description: "A list of branches that should not trigger a preview deployment. Wildcard syntax (`*`) is supported. Must be used with `preview_deployment_setting` set to `custom`.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"preview_branch_includes": schema.ListAttribute{
											Description: "A list of branches that should trigger a preview deployment. Wildcard syntax (`*`) is supported. Must be used with `preview_deployment_setting` set to `custom`.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"preview_deployment_setting": schema.StringAttribute{
											Description: "Controls whether commits to preview branches trigger a preview deployment.\nAvailable values: \"all\", \"none\", \"custom\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"all",
													"none",
													"custom",
												),
											},
										},
										"production_branch": schema.StringAttribute{
											Description: "The production branch of the repository.",
											Computed:    true,
										},
										"production_deployments_enabled": schema.BoolAttribute{
											Description: "Whether to trigger a production deployment on commits to the production branch.",
											Computed:    true,
										},
										"repo_id": schema.StringAttribute{
											Description: "The ID of the repository.",
											Computed:    true,
										},
										"repo_name": schema.StringAttribute{
											Description: "The name of the repository.",
											Computed:    true,
										},
									},
								},
								"type": schema.StringAttribute{
									Description: "The source control management provider.\nAvailable values: \"github\", \"gitlab\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("github", "gitlab"),
									},
								},
							},
						},
						"subdomain": schema.StringAttribute{
							Description: "The Cloudflare subdomain associated with the project.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *PagesProjectsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *PagesProjectsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
