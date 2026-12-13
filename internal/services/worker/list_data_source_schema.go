// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package worker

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

var _ datasource.DataSourceWithConfigValidators = (*WorkersDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Individual Workers Admin",
				"Individual Workers Content Read-Only",
				"Individual Workers Editor",
				"Individual Workers Metadata Read-Only",
				"Workers Admin",
				"Workers Content Read-Only",
				"Workers Editor",
				"Workers Metadata Read-Only",
				"Workers Scripts Read",
				"Workers Scripts Write",
				"Workers Tail Read",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Identifier.",
				Optional:    true,
			},
			"order": schema.StringAttribute{
				Description: "Sort direction.\nAvailable values: \"asc\", \"desc\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("asc", "desc"),
				},
			},
			"order_by": schema.StringAttribute{
				Description: "Property to sort results by.\nAvailable values: \"deployed_on\", \"updated_on\", \"created_on\", \"name\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"deployed_on",
						"updated_on",
						"created_on",
						"name",
					),
				},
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
				CustomType:  customfield.NewNestedObjectListType[WorkersResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Immutable ID of the Worker.",
							Computed:    true,
						},
						"created_on": schema.StringAttribute{
							Description: "When the Worker was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"logpush": schema.BoolAttribute{
							Description: "Whether logpush is enabled for the Worker.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Name of the Worker.",
							Computed:    true,
						},
						"observability": schema.SingleNestedAttribute{
							Description: "Observability settings for the Worker.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WorkersObservabilityDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"agents": schema.SingleNestedAttribute{
									Description: "Agents observability settings for the Worker.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersObservabilityAgentsDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Description: "Whether Agents observability is enabled for the Worker.",
											Computed:    true,
										},
										"head_sampling_rate": schema.Float64Attribute{
											Description: "The sampling rate for Agents observability. From 0 to 1 (1 = 100%, 0.1 = 10%).",
											Computed:    true,
										},
										"persist": schema.BoolAttribute{
											Description: "Whether Agents observability data is persisted for the Worker.",
											Computed:    true,
										},
									},
								},
								"enabled": schema.BoolAttribute{
									Description: "Whether observability is enabled for the Worker.",
									Computed:    true,
								},
								"head_sampling_rate": schema.Float64Attribute{
									Description: "The sampling rate for observability. From 0 to 1 (1 = 100%, 0.1 = 10%).",
									Computed:    true,
								},
								"issues": schema.SingleNestedAttribute{
									Description: "Real-time Issues settings for the Worker.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersObservabilityIssuesDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Description: "Whether real-time Issues are enabled for the Worker.",
											Computed:    true,
										},
									},
								},
								"logs": schema.SingleNestedAttribute{
									Description: "Log settings for the Worker.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersObservabilityLogsDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"destinations": schema.ListAttribute{
											Description: "A list of destinations where logs will be exported to.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"enabled": schema.BoolAttribute{
											Description: "Whether logs are enabled for the Worker.",
											Computed:    true,
										},
										"head_sampling_rate": schema.Float64Attribute{
											Description: "The sampling rate for logs. From 0 to 1 (1 = 100%, 0.1 = 10%).",
											Computed:    true,
										},
										"invocation_logs": schema.BoolAttribute{
											Description: "Whether [invocation logs](https://developers.cloudflare.com/workers/observability/logs/workers-logs/#invocation-logs) are enabled for the Worker.",
											Computed:    true,
										},
										"persist": schema.BoolAttribute{
											Description: "Whether log persistence is enabled for the Worker.",
											Computed:    true,
										},
									},
								},
								"redact_query_string": schema.BoolAttribute{
									Description: "Whether query strings are removed from request URLs in logs and traces.",
									Computed:    true,
								},
								"traces": schema.SingleNestedAttribute{
									Description: "Trace settings for the Worker.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersObservabilityTracesDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"destinations": schema.ListAttribute{
											Description: "A list of destinations where traces will be exported to.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
										"enabled": schema.BoolAttribute{
											Description: "Whether traces are enabled for the Worker.",
											Computed:    true,
										},
										"head_sampling_rate": schema.Float64Attribute{
											Description: "The sampling rate for traces. From 0 to 1 (1 = 100%, 0.1 = 10%).",
											Computed:    true,
										},
										"persist": schema.BoolAttribute{
											Description: "Whether trace persistence is enabled for the Worker.",
											Computed:    true,
										},
										"propagation_policy": schema.StringAttribute{
											Description: "Controls how inbound trace context (traceparent/tracestate) headers on incoming requests are handled. \"authenticated\" honors inbound trace context only when accompanied by a valid trace auth token. \"accept\" unconditionally accepts inbound trace context. Requires the trace propagation feature to be enabled. Returns null when the trace propagation feature is not enabled for the account.\nAvailable values: \"authenticated\", \"accept\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("authenticated", "accept"),
											},
										},
									},
								},
							},
						},
						"references": schema.SingleNestedAttribute{
							Description: "Other resources that reference the Worker and depend on it existing.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WorkersReferencesDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"dispatch_namespace_outbounds": schema.ListNestedAttribute{
									Description: "Other Workers that reference the Worker as an outbound for a dispatch namespace.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[WorkersReferencesDispatchNamespaceOutboundsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"namespace_id": schema.StringAttribute{
												Description: "ID of the dispatch namespace.",
												Computed:    true,
											},
											"namespace_name": schema.StringAttribute{
												Description: "Name of the dispatch namespace.",
												Computed:    true,
											},
											"worker_id": schema.StringAttribute{
												Description: "ID of the Worker using the dispatch namespace.",
												Computed:    true,
											},
											"worker_name": schema.StringAttribute{
												Description: "Name of the Worker using the dispatch namespace.",
												Computed:    true,
											},
										},
									},
								},
								"domains": schema.ListNestedAttribute{
									Description: "Custom domains connected to the Worker.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[WorkersReferencesDomainsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Description: "ID of the custom domain.",
												Computed:    true,
											},
											"certificate_id": schema.StringAttribute{
												Description: "ID of the TLS certificate issued for the custom domain.",
												Computed:    true,
											},
											"hostname": schema.StringAttribute{
												Description: "Full hostname of the custom domain, including the zone name.",
												Computed:    true,
											},
											"zone_id": schema.StringAttribute{
												Description: "ID of the zone.",
												Computed:    true,
											},
											"zone_name": schema.StringAttribute{
												Description: "Name of the zone.",
												Computed:    true,
											},
										},
									},
								},
								"durable_objects": schema.ListNestedAttribute{
									Description: "Other Workers that reference Durable Object classes implemented by the Worker.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[WorkersReferencesDurableObjectsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"namespace_id": schema.StringAttribute{
												Description: "ID of the Durable Object namespace being used.",
												Computed:    true,
											},
											"namespace_name": schema.StringAttribute{
												Description: "Name of the Durable Object namespace being used.",
												Computed:    true,
											},
											"worker_id": schema.StringAttribute{
												Description: "ID of the Worker using the Durable Object implementation.",
												Computed:    true,
											},
											"worker_name": schema.StringAttribute{
												Description: "Name of the Worker using the Durable Object implementation.",
												Computed:    true,
											},
										},
									},
								},
								"queues": schema.ListNestedAttribute{
									Description: "Queues that send messages to the Worker.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[WorkersReferencesQueuesDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"queue_consumer_id": schema.StringAttribute{
												Description: "ID of the queue consumer configuration.",
												Computed:    true,
											},
											"queue_id": schema.StringAttribute{
												Description: "ID of the queue.",
												Computed:    true,
											},
											"queue_name": schema.StringAttribute{
												Description: "Name of the queue.",
												Computed:    true,
											},
										},
									},
								},
								"workers": schema.ListNestedAttribute{
									Description: "Other Workers that reference the Worker using [service bindings](https://developers.cloudflare.com/workers/runtime-apis/bindings/service-bindings/).",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[WorkersReferencesWorkersDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Description: "ID of the referencing Worker.",
												Computed:    true,
											},
											"name": schema.StringAttribute{
												Description: "Name of the referencing Worker.",
												Computed:    true,
											},
										},
									},
								},
							},
						},
						"subdomain": schema.SingleNestedAttribute{
							Description: "Subdomain settings for the Worker.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WorkersSubdomainDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"enabled": schema.BoolAttribute{
									Description: "Whether the *.workers.dev subdomain is enabled for the Worker.",
									Computed:    true,
								},
								"preview_url_suffix": schema.StringAttribute{
									Description: "Prepend a version or preview prefix to this host suffix to form the *.workers.dev [preview URL](https://developers.cloudflare.com/workers/configuration/previews/) the Worker would serve on once previews are enabled, e.g. `https://<prefix>-my-worker.my-subdomain.workers.dev`. Present whenever the account owns a workers.dev subdomain, regardless of whether `previews_enabled` is true, so presence does not imply preview URLs are currently live. Absent only when the account owns no workers.dev subdomain.",
									Computed:    true,
								},
								"previews_enabled": schema.BoolAttribute{
									Description: "Whether [preview URLs](https://developers.cloudflare.com/workers/configuration/previews/) are enabled for the Worker.",
									Computed:    true,
								},
								"url": schema.StringAttribute{
									Description: "The address the Worker would serve on once its *.workers.dev subdomain is enabled. Present whenever the account owns a workers.dev subdomain, regardless of whether `enabled` is true, so presence does not imply the Worker is currently live at this URL. Absent only when the account owns no workers.dev subdomain.",
									Computed:    true,
								},
							},
						},
						"tags": schema.SetAttribute{
							Description: "Tags associated with the Worker.",
							Computed:    true,
							CustomType:  customfield.NewSetType[types.String](ctx),
							ElementType: types.StringType,
						},
						"tail_consumers": schema.SetNestedAttribute{
							Description: "Other Workers that should consume logs from the Worker.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectSetType[WorkersTailConsumersDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Description: "Name of the consumer Worker.",
										Computed:    true,
									},
								},
							},
						},
						"updated_on": schema.StringAttribute{
							Description: "When the Worker was most recently updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"deployed_on": schema.StringAttribute{
							Description: "When the Worker's most recent deployment was created. `null` if the Worker has never been deployed.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"previews_base_config": schema.SingleNestedAttribute{
							Description: "Template configuration used when creating new Previews for this Worker.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"cache_options": schema.SingleNestedAttribute{
									Description: "Cache options used when creating new Previews.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigCacheOptionsDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Description: "Whether caching is enabled for this Worker.",
											Computed:    true,
										},
										"cross_version_cache": schema.BoolAttribute{
											Description: "Whether cached responses are shared across Worker version\nuploads. This is independent of `enabled`. It can stay true\nwhile caching is off, so the preference survives turning\ncaching off and back on.",
											Computed:    true,
										},
									},
								},
								"env": schema.MapNestedAttribute{
									Description: "Bindings used when creating new Previews, keyed by binding name.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectMapType[WorkersPreviewsBaseConfigEnvDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"type": schema.StringAttribute{
												Description: "The kind of resource that the binding provides.",
												Computed:    true,
											},
										},
									},
								},
								"limits": schema.SingleNestedAttribute{
									Description: "Resource limits enforced at runtime for newly created Previews.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigLimitsDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"cpu_ms": schema.Int64Attribute{
											Description: "The amount of CPU time this Worker can use in milliseconds.",
											Computed:    true,
										},
										"subrequests": schema.Int64Attribute{
											Description: "The number of subrequests this Worker can make per request.",
											Computed:    true,
										},
									},
								},
								"logpush": schema.BoolAttribute{
									Description: "Whether logpush is enabled when creating new Previews.",
									Computed:    true,
								},
								"observability": schema.SingleNestedAttribute{
									Description: "Observability settings used when creating new Previews.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigObservabilityDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"agents": schema.SingleNestedAttribute{
											Description: "Agents observability settings for the Worker.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigObservabilityAgentsDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"enabled": schema.BoolAttribute{
													Description: "Whether Agents observability is enabled for the Worker.",
													Computed:    true,
												},
												"head_sampling_rate": schema.Float64Attribute{
													Description: "The sampling rate for Agents observability. From 0 to 1 (1 = 100%, 0.1 = 10%).",
													Computed:    true,
												},
												"persist": schema.BoolAttribute{
													Description: "Whether Agents observability data is persisted for the Worker.",
													Computed:    true,
												},
											},
										},
										"enabled": schema.BoolAttribute{
											Description: "Whether observability is enabled for the Worker.",
											Computed:    true,
										},
										"head_sampling_rate": schema.Float64Attribute{
											Description: "The sampling rate for observability. From 0 to 1 (1 = 100%, 0.1 = 10%).",
											Computed:    true,
										},
										"issues": schema.SingleNestedAttribute{
											Description: "Real-time Issues settings for the Worker.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigObservabilityIssuesDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"enabled": schema.BoolAttribute{
													Description: "Whether real-time Issues are enabled for the Worker.",
													Computed:    true,
												},
											},
										},
										"logs": schema.SingleNestedAttribute{
											Description: "Log settings for the Worker.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigObservabilityLogsDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"destinations": schema.ListAttribute{
													Description: "A list of destinations where logs will be exported to.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"enabled": schema.BoolAttribute{
													Description: "Whether logs are enabled for the Worker.",
													Computed:    true,
												},
												"head_sampling_rate": schema.Float64Attribute{
													Description: "The sampling rate for logs. From 0 to 1 (1 = 100%, 0.1 = 10%).",
													Computed:    true,
												},
												"invocation_logs": schema.BoolAttribute{
													Description: "Whether [invocation logs](https://developers.cloudflare.com/workers/observability/logs/workers-logs/#invocation-logs) are enabled for the Worker.",
													Computed:    true,
												},
												"persist": schema.BoolAttribute{
													Description: "Whether log persistence is enabled for the Worker.",
													Computed:    true,
												},
											},
										},
										"redact_query_string": schema.BoolAttribute{
											Description: "Whether query strings are removed from request URLs in logs and traces.",
											Computed:    true,
										},
										"traces": schema.SingleNestedAttribute{
											Description: "Trace settings for the Worker.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigObservabilityTracesDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"destinations": schema.ListAttribute{
													Description: "A list of destinations where traces will be exported to.",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"enabled": schema.BoolAttribute{
													Description: "Whether traces are enabled for the Worker.",
													Computed:    true,
												},
												"head_sampling_rate": schema.Float64Attribute{
													Description: "The sampling rate for traces. From 0 to 1 (1 = 100%, 0.1 = 10%).",
													Computed:    true,
												},
												"persist": schema.BoolAttribute{
													Description: "Whether trace persistence is enabled for the Worker.",
													Computed:    true,
												},
												"propagation_policy": schema.StringAttribute{
													Description: "Controls how inbound trace context (traceparent/tracestate) headers on incoming requests are handled. \"authenticated\" honors inbound trace context only when accompanied by a valid trace auth token. \"accept\" unconditionally accepts inbound trace context. Requires the trace propagation feature to be enabled. Returns null when the trace propagation feature is not enabled for the account.\nAvailable values: \"authenticated\", \"accept\".",
													Computed:    true,
													Validators: []validator.String{
														stringvalidator.OneOfCaseInsensitive("authenticated", "accept"),
													},
												},
											},
										},
									},
								},
								"placement": schema.SingleNestedAttribute{
									Description: "Placement configuration used when creating new Previews.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkersPreviewsBaseConfigPlacementDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"mode": schema.StringAttribute{
											Description: "Enables [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).\n\nTargeted placement mode.\nAvailable values: \"smart\", \"targeted\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("smart", "targeted"),
											},
										},
										"region": schema.StringAttribute{
											Description: "Cloud region for targeted placement in format 'provider:region'.",
											Computed:    true,
										},
										"hostname": schema.StringAttribute{
											Description: "HTTP hostname for targeted placement.",
											Computed:    true,
										},
										"host": schema.StringAttribute{
											Description: "TCP host and port for targeted placement.",
											Computed:    true,
										},
										"target": schema.ListNestedAttribute{
											Description: "Array of placement targets (currently limited to single target).",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectListType[WorkersPreviewsBaseConfigPlacementTargetDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"region": schema.StringAttribute{
														Description: "Cloud region in format 'provider:region'.",
														Computed:    true,
													},
													"hostname": schema.StringAttribute{
														Description: "HTTP hostname for targeted placement.",
														Computed:    true,
													},
													"host": schema.StringAttribute{
														Description: "TCP host:port for targeted placement.",
														Computed:    true,
													},
												},
											},
										},
									},
								},
								"tail_consumers": schema.SetNestedAttribute{
									Description: "Other Workers that should consume logs from newly created Previews.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectSetType[WorkersPreviewsBaseConfigTailConsumersDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Description: "Name of the consumer Worker.",
												Computed:    true,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *WorkersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *WorkersDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
