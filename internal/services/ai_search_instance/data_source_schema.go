// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_search_instance

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*AISearchInstanceDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"AI Search Metadata Read",
				"AI Search Read",
				"AI Search Write",
				"Auto Rag Read",
				"Auto Rag Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				Optional: true,
			},
			"account_id": schema.StringAttribute{
				Optional: true,
			},
			"namespace": schema.StringAttribute{
				Computed: true,
				Optional: true,
			},
			"ai_gateway_id": schema.StringAttribute{
				Computed: true,
			},
			"aisearch_model": schema.StringAttribute{
				Description: "A Workers AI model ID or an AI Gateway model ID compatible with the OpenAI Chat Completions API. An empty string uses the configured or default model.",
				Computed:    true,
			},
			"cache": schema.BoolAttribute{
				Computed: true,
			},
			"cache_threshold": schema.StringAttribute{
				Description: `Available values: "super_strict_match", "close_enough", "flexible_friend", "anything_goes".`,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"super_strict_match",
						"close_enough",
						"flexible_friend",
						"anything_goes",
					),
				},
			},
			"cache_ttl": schema.Float64Attribute{
				Description: "Cache entry TTL in seconds. Allowed values: 600 (10min), 1800 (30min), 3600 (1h), 7200 (2h), 21600 (6h), 43200 (12h), 86400 (24h), 172800 (48h), 259200 (72h), 518400 (6d).\nAvailable values: 600, 1800, 3600, 7200, 21600, 43200, 86400, 172800, 259200, 518400.",
				Computed:    true,
				Validators: []validator.Float64{
					float64validator.OneOf(
						600,
						1800,
						3600,
						7200,
						21600,
						43200,
						86400,
						172800,
						259200,
						518400,
					),
				},
			},
			"chunk_overlap": schema.Int64Attribute{
				Computed: true,
				Validators: []validator.Int64{
					int64validator.Between(0, 30),
				},
			},
			"chunk_size": schema.Int64Attribute{
				Computed: true,
				Validators: []validator.Int64{
					int64validator.AtLeast(64),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"created_by": schema.StringAttribute{
				Computed: true,
			},
			"embedding_model": schema.StringAttribute{
				Computed: true,
			},
			"enable": schema.BoolAttribute{
				Computed: true,
			},
			"engine_version": schema.Float64Attribute{
				Computed: true,
			},
			"fusion_method": schema.StringAttribute{
				Description: `Available values: "max", "rrf".`,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("max", "rrf"),
				},
			},
			"hybrid_search_enabled": schema.BoolAttribute{
				Description:        "Deprecated — use index_method instead. Defaults to true for new instances; set false to create a vector-only instance.",
				Computed:           true,
				DeprecationMessage: "This attribute is deprecated.",
			},
			"last_activity": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"max_num_results": schema.Int64Attribute{
				Computed: true,
				Validators: []validator.Int64{
					int64validator.Between(1, 50),
				},
			},
			"modified_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"modified_by": schema.StringAttribute{
				Computed: true,
			},
			"paused": schema.BoolAttribute{
				Computed: true,
			},
			"public_endpoint_id": schema.StringAttribute{
				Computed: true,
			},
			"reranking": schema.BoolAttribute{
				Computed: true,
			},
			"reranking_model": schema.StringAttribute{
				Computed: true,
			},
			"rewrite_model": schema.StringAttribute{
				Description: "A Workers AI model ID or an AI Gateway model ID compatible with the OpenAI Chat Completions API. An empty string uses the configured or default model.",
				Computed:    true,
			},
			"rewrite_query": schema.BoolAttribute{
				Computed: true,
			},
			"score_threshold": schema.Float64Attribute{
				Description: "Minimum similarity score a chunk must reach to be returned. Defaults to 0.4.",
				Computed:    true,
				Validators: []validator.Float64{
					float64validator.Between(0, 1),
				},
			},
			"source": schema.StringAttribute{
				Description: "The R2 bucket name for r2, the website URL for web-crawler, or the D1 database ID (UUID) for d1. A d1 instance also requires token_id, and the token needs D1 Read permission. The d1 database cannot be changed after creation.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Computed: true,
			},
			"sync_interval": schema.Float64Attribute{
				Description: "Interval between automatic syncs, in seconds. Allowed values: 900 (15min), 1800 (30min), 3600 (1h), 7200 (2h), 14400 (4h), 21600 (6h), 43200 (12h), 86400 (24h). Defaults to 86400 (24h).\nAvailable values: 900, 1800, 3600, 7200, 14400, 21600, 43200, 86400.",
				Computed:    true,
				Validators: []validator.Float64{
					float64validator.OneOf(
						900,
						1800,
						3600,
						7200,
						14400,
						21600,
						43200,
						86400,
					),
				},
			},
			"token_id": schema.StringAttribute{
				Computed: true,
			},
			"type": schema.StringAttribute{
				Description: "Source type. When omitted or null with a non-blank source, HTTP(S) URLs infer web-crawler and existing R2 bucket names infer r2. A missing or blank source without a type uses managed upload-only storage. d1 is never inferred; it indexes the rows returned by source_params.d1.query.\nAvailable values: \"r2\", \"web-crawler\", \"d1\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"r2",
						"web-crawler",
						"d1",
					),
				},
			},
			"custom_metadata": schema.ListNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectListType[AISearchInstanceCustomMetadataDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"data_type": schema.StringAttribute{
							Description: `Available values: "text", "number", "boolean", "datetime".`,
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"text",
									"number",
									"boolean",
									"datetime",
								),
							},
						},
						"field_name": schema.StringAttribute{
							Computed: true,
						},
					},
				},
			},
			"index_method": schema.SingleNestedAttribute{
				Description: "Controls which storage backends indexing uses. Defaults to vector and keyword indexing for new instances. When set, both vector and keyword are required.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[AISearchInstanceIndexMethodDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"keyword": schema.BoolAttribute{
						Description: "Enable keyword (BM25) storage backend.",
						Computed:    true,
					},
					"vector": schema.BoolAttribute{
						Description: "Enable vector (embedding) storage backend.",
						Computed:    true,
					},
				},
			},
			"indexing_options": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[AISearchInstanceIndexingOptionsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"file_summary": schema.BoolAttribute{
						Description: "Generates a per-file summary, topics, and keywords during indexing for text files and media transcripts of at least three chunks. The summary and keywords are stored as the item's context metadata (a context you set is kept), and the topics are added to chunk context headers where they fit. Best effort: a file whose summary fails is indexed without one. The model calls are billed to your account through the instance's AI Gateway. Changing this triggers a full re-index. Defaults to false.",
						Computed:    true,
					},
					"keyword_tokenizer": schema.StringAttribute{
						Description: "Tokenizer used for keyword search indexing. porter provides word-level tokenization with Porter stemming (good for natural language queries). trigram enables character-level substring matching (good for partial matches, code, identifiers). Changing this rebuilds the keyword index and triggers a full re-index. Defaults to porter on create; on update, omitting it keeps the current tokenizer.\nAvailable values: \"porter\", \"trigram\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("porter", "trigram"),
						},
					},
					"use_ocr": schema.BoolAttribute{
						Description: "Enables OCR ingestion for PDFs and images. Changing this triggers a full re-index. Defaults to false.",
						Computed:    true,
					},
				},
			},
			"metadata": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[AISearchInstanceMetadataDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"created_from_aisearch_wizard": schema.BoolAttribute{
						Computed: true,
					},
					"created_from_emdash_plugin": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[AISearchInstanceMetadataCreatedFromEmdashPluginDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Description: `Available values: "native", "rest".`,
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("native", "rest"),
								},
							},
							"version": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"worker_domain": schema.StringAttribute{
						Computed: true,
					},
				},
			},
			"public_endpoint_params": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[AISearchInstancePublicEndpointParamsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"authorized_hosts": schema.ListAttribute{
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"chat_completions_endpoint": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[AISearchInstancePublicEndpointParamsChatCompletionsEndpointDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"disabled": schema.BoolAttribute{
								Description: "Disable chat completions endpoint for this public endpoint.",
								Computed:    true,
							},
						},
					},
					"custom_domains": schema.ListAttribute{
						Description: "Custom domain hostnames that alias this public endpoint. GET and create responses return the current set; on update (PUT) this field is only echoed back when supplied in the request body, otherwise it is null (omit it to leave domains unchanged).",
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"default_domain_enabled": schema.BoolAttribute{
						Description: "When false, the instance is reachable only via a registered custom domain and the default <public_endpoint_id>.search.ai.cloudflare.com host returns 404. Requires at least one custom domain. Defaults to true. public_endpoint_params is replaced wholesale on update, so resend default_domain_enabled on every update to keep the default host off — omitting it resets to true.",
						Computed:    true,
					},
					"enabled": schema.BoolAttribute{
						Computed: true,
					},
					"mcp": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[AISearchInstancePublicEndpointParamsMcpDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"description": schema.StringAttribute{
								Computed: true,
							},
							"disabled": schema.BoolAttribute{
								Description: "Disable MCP endpoint for this public endpoint.",
								Computed:    true,
							},
						},
					},
					"rate_limit": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[AISearchInstancePublicEndpointParamsRateLimitDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"period_ms": schema.Int64Attribute{
								Computed: true,
								Validators: []validator.Int64{
									int64validator.Between(60000, 3600000),
								},
							},
							"requests": schema.Int64Attribute{
								Computed: true,
								Validators: []validator.Int64{
									int64validator.AtLeast(1),
								},
							},
							"technique": schema.StringAttribute{
								Description: `Available values: "fixed", "sliding".`,
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("fixed", "sliding"),
								},
							},
						},
					},
					"search_endpoint": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[AISearchInstancePublicEndpointParamsSearchEndpointDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"disabled": schema.BoolAttribute{
								Description: "Disable search endpoint for this public endpoint.",
								Computed:    true,
							},
						},
					},
				},
			},
			"retrieval_options": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[AISearchInstanceRetrievalOptionsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"boost_by": schema.ListNestedAttribute{
						Description: "Metadata fields to boost search results by. Each entry specifies a metadata field and an optional direction. Direction defaults to 'asc' for numeric/datetime fields and 'exists' for text/boolean fields. Fields must match 'timestamp' or a defined custom_metadata field.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectListType[AISearchInstanceRetrievalOptionsBoostByDataSourceModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"field": schema.StringAttribute{
									Description: "Metadata field name to boost by. Use 'timestamp' for document freshness, or any custom_metadata field. Numeric and datetime fields support all four directions (asc, desc, exists, not_exists); text/boolean fields only support exists/not_exists.",
									Computed:    true,
								},
								"direction": schema.StringAttribute{
									Description: "Boost direction. 'desc' = higher values rank higher (e.g. newer timestamps). 'asc' = lower values rank higher. 'exists' = boost chunks that have the field. 'not_exists' = boost chunks that lack the field. Optional — defaults to 'asc' for numeric/datetime fields, 'exists' for text/boolean fields.\nAvailable values: \"asc\", \"desc\", \"exists\", \"not_exists\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"asc",
											"desc",
											"exists",
											"not_exists",
										),
									},
								},
							},
						},
					},
					"keyword_match_mode": schema.StringAttribute{
						Description: "Controls which documents become candidates for BM25 scoring. 'and' restricts candidates to documents containing all query terms; 'or' includes any document containing at least one term and ranks results according to BM25 relevance. When omitted on an update, the existing stored value stays unchanged; when never set, search falls back to 'and'.\nAvailable values: \"and\", \"or\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("and", "or"),
						},
					},
				},
			},
			"search_for_agents": schema.SingleNestedAttribute{
				Description: "Search for Agents configuration: the zone and hostname whose agent traffic this instance answers. A new or changed value needs a non-empty zone_id and hostname without colons, a non-empty zone_name, and a canonical DNS hostname (lowercase, no trailing dot) not used by another namespace of the account. Set to null to remove it; omitting it keeps the current value. A null returns error 7133 while the server's current view does not yet show a valid stored link: retry the unlink once the link is visible on read; on unrelated updates, omit search_for_agents. On update, changing it cannot include paused (even unchanged) or a tokenizer change that requires a keyword index reset (error 7134), nor be combined with a public endpoint change that restricts access or cannot be classified safely, or with any submitted custom_domains (error 7110): send those in a separate update. A concurrent update can return error 7133; retry after the Retry-After delay. A value that conflicts with another Search for Agents change in the same request returns error 7132.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[AISearchInstanceSearchForAgentsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"hostname": schema.StringAttribute{
						Description: "Hostname served by Search for Agents.",
						Computed:    true,
					},
					"zone_id": schema.StringAttribute{
						Description: "Zone ID of the hostname.",
						Computed:    true,
					},
					"zone_name": schema.StringAttribute{
						Description: "Name of the zone that owns the hostname.",
						Computed:    true,
					},
				},
			},
			"source_params": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[AISearchInstanceSourceParamsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"d1": schema.SingleNestedAttribute{
						Description: "D1 source configuration. Required when creating a d1 instance and ignored for other types. For d1, include_items and exclude_items match each row's item key, `<id>.md`; a submitted source_params replaces both lists (an omitted list is cleared), so omit source_params to keep them.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[AISearchInstanceSourceParamsD1DataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"query": schema.StringAttribute{
								Description: "Read-only SELECT query run against the D1 database. It must return an `id` column that uniquely identifies each row. Columns named `title` and `content` set the document title and body, and up to 5 `meta_*` columns become filterable custom metadata; any other column is indexed as a labelled field. Every sync reads the full result, up to 100,000 rows, with the instance's token, and those reads count against your D1 usage. Leading and trailing whitespace is trimmed before the query is stored.",
								Computed:    true,
							},
							"template": schema.StringAttribute{
								Description: "How each row is rendered into the indexed document: labelled renders the title, the labelled fields, then the content; content_only renders the title and content (labelled fields only when there is no content); key_value renders every column as name: value; json renders every column as a JSON object.\nAvailable values: \"labelled\", \"content_only\", \"key_value\", \"json\".",
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive(
										"labelled",
										"content_only",
										"key_value",
										"json",
									),
								},
							},
						},
					},
					"exclude_items": schema.ListAttribute{
						Description: "List of path patterns to exclude. Uses micromatch glob syntax: * matches within a path segment, ** matches across path segments (e.g., /admin/** matches /admin/users and /admin/settings/advanced). Most accounts have a limit of 10 rules; contact support to raise it.",
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"include_items": schema.ListAttribute{
						Description: "List of path patterns to include. Uses micromatch glob syntax: * matches within a path segment, ** matches across path segments (e.g., /blog/** matches /blog/post and /blog/2024/post). Most accounts have a limit of 10 rules; contact support to raise it.",
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"prefix": schema.StringAttribute{
						Computed: true,
					},
					"r2_jurisdiction": schema.StringAttribute{
						Computed: true,
					},
					"web_crawler": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[AISearchInstanceSourceParamsWebCrawlerDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"discover_options": schema.SingleNestedAttribute{
								Description: "Options for parse_type 'discover', where Browser Run discovers URLs through link following and sitemaps. Ignored for 'sitemap'.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[AISearchInstanceSourceParamsWebCrawlerDiscoverOptionsDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"depth": schema.Float64Attribute{
										Description: "Maximum link-follow depth from the seed URL.",
										Computed:    true,
										Validators: []validator.Float64{
											float64validator.Between(1, 100000),
										},
									},
									"include_external_links": schema.BoolAttribute{
										Description: "Follow links that point outside the source domain. Must stay `false` because discover crawls only cover the zone you own.",
										Computed:    true,
									},
									"include_subdomains": schema.BoolAttribute{
										Description: "Follow links to subdomains of the source host.",
										Computed:    true,
									},
									"limit": schema.Float64Attribute{
										Description: "Maximum number of pages to crawl (1-100000).",
										Computed:    true,
										Validators: []validator.Float64{
											float64validator.Between(1, 100000),
										},
									},
									"max_age": schema.Float64Attribute{
										Description: "Maximum content age in seconds to accept (0–604800).",
										Computed:    true,
										Validators: []validator.Float64{
											float64validator.Between(0, 604800),
										},
									},
									"source": schema.StringAttribute{
										Description: "Where the crawler looks for URLs: 'sitemaps' reads sitemap XML only, 'links' follows page links only, 'all' does both.\nAvailable values: \"all\", \"sitemaps\", \"links\".",
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive(
												"all",
												"sitemaps",
												"links",
											),
										},
									},
								},
							},
							"parse_options": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[AISearchInstanceSourceParamsWebCrawlerParseOptionsDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"browser_rendering_wait_until": schema.StringAttribute{
										Description: "Page load event Browser Rendering waits for before capturing content. New web-crawler instances created with `parse_options` default to `networkidle0` when this is omitted. When unset, per-page rendering uses `networkidle2` and discover-mode `/crawl` uses Browser Rendering's default. An update that omits `source_params` keeps the stored value, while one that replaces `source_params` without it clears it. Use `load` or `domcontentloaded` for pages that keep network connections open and never reach network idle. Ignored when `use_browser_rendering` is false.\nAvailable values: \"load\", \"domcontentloaded\", \"networkidle0\", \"networkidle2\".",
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive(
												"load",
												"domcontentloaded",
												"networkidle0",
												"networkidle2",
											),
										},
									},
									"content_selector": schema.ListNestedAttribute{
										Description: "List of path-to-selector mappings for extracting specific content from crawled pages. Each entry pairs a URL glob pattern with a CSS selector. The first matching path wins. The crawler stores and indexes only the matched HTML fragment. Omit the field to disable content selection; the API rejects empty arrays.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectListType[AISearchInstanceSourceParamsWebCrawlerParseOptionsContentSelectorDataSourceModel](ctx),
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"path": schema.StringAttribute{
													Description: "Glob pattern to match against the page URL path. Uses standard glob syntax: * matches within a segment, ** crosses directories.",
													Computed:    true,
												},
												"selector": schema.StringAttribute{
													Description: "CSS selector to extract content from pages matching the path pattern. Disallowed characters: ;, `, $, {, }, \\. Must target a single element; if multiple elements match, the crawler ignores the selector and uses the full page.",
													Computed:    true,
												},
											},
										},
									},
									"include_headers": schema.MapAttribute{
										Description: "Up to 5 custom HTTP headers sent with each crawl request. Names must use RFC-7230 token characters, excluding spaces, colons, and control characters. Values must use HTAB and printable ASCII only, excluding CR and LF.",
										Computed:    true,
										CustomType:  customfield.NewMapType[types.String](ctx),
										ElementType: types.StringType,
									},
									"include_images": schema.BoolAttribute{
										Computed: true,
									},
									"specific_sitemaps": schema.ListAttribute{
										Description: "List of specific sitemap URLs to use for crawling. Only valid when parse_type is 'sitemap'.",
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"use_browser_rendering": schema.BoolAttribute{
										Computed: true,
									},
								},
							},
							"parse_type": schema.StringAttribute{
								Description: "How the crawler finds URLs. 'sitemap' reads XML sitemaps; 'discover' follows links recursively and requires the source to belong to a Verified zone on this account.\nAvailable values: \"sitemap\", \"discover\".",
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("sitemap", "discover"),
								},
							},
						},
					},
				},
			},
			"filter": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"hostname": schema.StringAttribute{
						Description: "Return only instances with this exact Search for Agents hostname (case-insensitive).",
						Optional:    true,
					},
					"order_by": schema.StringAttribute{
						Description: "Field to order results by.\nAvailable values: \"created_at\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("created_at"),
						},
					},
					"order_by_direction": schema.StringAttribute{
						Description: "Order direction.\nAvailable values: \"asc\", \"desc\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("asc", "desc"),
						},
					},
					"search": schema.StringAttribute{
						Description: "Filter instances whose id contains this string (case-insensitive).",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (d *AISearchInstanceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *AISearchInstanceDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("filter")),
	}
}
