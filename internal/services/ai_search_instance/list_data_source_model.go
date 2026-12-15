// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_search_instance

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/ai_search"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AISearchInstancesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[AISearchInstancesResultDataSourceModel] `json:"result,computed"`
}

type AISearchInstancesDataSourceModel struct {
	AccountID        types.String                                                         `tfsdk:"account_id" path:"account_id,optional"`
	Namespace        types.String                                                         `tfsdk:"namespace" path:"namespace,computed_optional"`
	Hostname         types.String                                                         `tfsdk:"hostname" query:"hostname,optional"`
	Search           types.String                                                         `tfsdk:"search" query:"search,optional"`
	OrderBy          types.String                                                         `tfsdk:"order_by" query:"order_by,computed_optional"`
	OrderByDirection types.String                                                         `tfsdk:"order_by_direction" query:"order_by_direction,computed_optional"`
	MaxItems         types.Int64                                                          `tfsdk:"max_items"`
	Result           customfield.NestedObjectList[AISearchInstancesResultDataSourceModel] `tfsdk:"result"`
}

func (m *AISearchInstancesDataSourceModel) toListParams(_ context.Context) (params ai_search.NamespaceInstanceListParams, diags diag.Diagnostics) {
	params = ai_search.NamespaceInstanceListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Hostname.IsNull() {
		params.Hostname = cloudflare.F(m.Hostname.ValueString())
	}
	if !m.OrderBy.IsNull() {
		params.OrderBy = cloudflare.F(ai_search.NamespaceInstanceListParamsOrderBy(m.OrderBy.ValueString()))
	}
	if !m.OrderByDirection.IsNull() {
		params.OrderByDirection = cloudflare.F(ai_search.NamespaceInstanceListParamsOrderByDirection(m.OrderByDirection.ValueString()))
	}
	if !m.Search.IsNull() {
		params.Search = cloudflare.F(m.Search.ValueString())
	}

	return
}

type AISearchInstancesResultDataSourceModel struct {
	ID                             types.String                                                                   `tfsdk:"id" json:"id,computed"`
	AIGatewayID                    types.String                                                                   `tfsdk:"ai_gateway_id" json:"ai_gateway_id,computed"`
	AISearchModel                  types.String                                                                   `tfsdk:"aisearch_model" json:"ai_search_model,computed"`
	Cache                          types.Bool                                                                     `tfsdk:"cache" json:"cache,computed"`
	CacheThreshold                 types.String                                                                   `tfsdk:"cache_threshold" json:"cache_threshold,computed"`
	CacheTTL                       types.Float64                                                                  `tfsdk:"cache_ttl" json:"cache_ttl,computed"`
	Chunk                          types.Bool                                                                     `tfsdk:"chunk" json:"chunk,computed"`
	ChunkOverlap                   types.Float64                                                                  `tfsdk:"chunk_overlap" json:"chunk_overlap,computed"`
	ChunkSize                      types.Float64                                                                  `tfsdk:"chunk_size" json:"chunk_size,computed"`
	CreatedAt                      timetypes.RFC3339                                                              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedBy                      types.String                                                                   `tfsdk:"created_by" json:"created_by,computed"`
	CustomMetadata                 customfield.NestedObjectList[AISearchInstancesCustomMetadataDataSourceModel]   `tfsdk:"custom_metadata" json:"custom_metadata,computed"`
	EmbeddingModel                 types.String                                                                   `tfsdk:"embedding_model" json:"embedding_model,computed"`
	Enable                         types.Bool                                                                     `tfsdk:"enable" json:"enable,computed"`
	EngineVersion                  types.Float64                                                                  `tfsdk:"engine_version" json:"engine_version,computed"`
	FusionMethod                   types.String                                                                   `tfsdk:"fusion_method" json:"fusion_method,computed"`
	HybridSearchEnabled            types.Bool                                                                     `tfsdk:"hybrid_search_enabled" json:"hybrid_search_enabled,computed"`
	IndexMethod                    customfield.NestedObject[AISearchInstancesIndexMethodDataSourceModel]          `tfsdk:"index_method" json:"index_method,computed"`
	IndexingOptions                customfield.NestedObject[AISearchInstancesIndexingOptionsDataSourceModel]      `tfsdk:"indexing_options" json:"indexing_options,computed"`
	LastActivity                   timetypes.RFC3339                                                              `tfsdk:"last_activity" json:"last_activity,computed" format:"date-time"`
	MaxNumResults                  types.Float64                                                                  `tfsdk:"max_num_results" json:"max_num_results,computed"`
	Metadata                       customfield.NestedObject[AISearchInstancesMetadataDataSourceModel]             `tfsdk:"metadata" json:"metadata,computed"`
	ModifiedAt                     timetypes.RFC3339                                                              `tfsdk:"modified_at" json:"modified_at,computed" format:"date-time"`
	ModifiedBy                     types.String                                                                   `tfsdk:"modified_by" json:"modified_by,computed"`
	Namespace                      types.String                                                                   `tfsdk:"namespace" json:"namespace,computed"`
	Paused                         types.Bool                                                                     `tfsdk:"paused" json:"paused,computed"`
	PublicEndpointID               types.String                                                                   `tfsdk:"public_endpoint_id" json:"public_endpoint_id,computed"`
	PublicEndpointParams           customfield.NestedObject[AISearchInstancesPublicEndpointParamsDataSourceModel] `tfsdk:"public_endpoint_params" json:"public_endpoint_params,computed"`
	Reranking                      types.Bool                                                                     `tfsdk:"reranking" json:"reranking,computed"`
	RerankingModel                 types.String                                                                   `tfsdk:"reranking_model" json:"reranking_model,computed"`
	RetrievalOptions               customfield.NestedObject[AISearchInstancesRetrievalOptionsDataSourceModel]     `tfsdk:"retrieval_options" json:"retrieval_options,computed"`
	RewriteModel                   types.String                                                                   `tfsdk:"rewrite_model" json:"rewrite_model,computed"`
	RewriteQuery                   types.Bool                                                                     `tfsdk:"rewrite_query" json:"rewrite_query,computed"`
	ScoreThreshold                 types.Float64                                                                  `tfsdk:"score_threshold" json:"score_threshold,computed"`
	SearchForAgents                customfield.NestedObject[AISearchInstancesSearchForAgentsDataSourceModel]      `tfsdk:"search_for_agents" json:"search_for_agents,computed"`
	Source                         types.String                                                                   `tfsdk:"source" json:"source,computed"`
	SourceParams                   customfield.NestedObject[AISearchInstancesSourceParamsDataSourceModel]         `tfsdk:"source_params" json:"source_params,computed"`
	Status                         types.String                                                                   `tfsdk:"status" json:"status,computed"`
	Summarization                  types.Bool                                                                     `tfsdk:"summarization" json:"summarization,computed"`
	SummarizationModel             types.String                                                                   `tfsdk:"summarization_model" json:"summarization_model,computed"`
	SyncInterval                   types.Float64                                                                  `tfsdk:"sync_interval" json:"sync_interval,computed"`
	SystemPromptAISearch           types.String                                                                   `tfsdk:"system_prompt_aisearch" json:"system_prompt_ai_search,computed"`
	SystemPromptIndexSummarization types.String                                                                   `tfsdk:"system_prompt_index_summarization" json:"system_prompt_index_summarization,computed"`
	SystemPromptRewriteQuery       types.String                                                                   `tfsdk:"system_prompt_rewrite_query" json:"system_prompt_rewrite_query,computed"`
	TokenID                        types.String                                                                   `tfsdk:"token_id" json:"token_id,computed"`
	Type                           types.String                                                                   `tfsdk:"type" json:"type,computed"`
}

type AISearchInstancesCustomMetadataDataSourceModel struct {
	DataType  types.String `tfsdk:"data_type" json:"data_type,computed"`
	FieldName types.String `tfsdk:"field_name" json:"field_name,computed"`
}

type AISearchInstancesIndexMethodDataSourceModel struct {
	Keyword types.Bool `tfsdk:"keyword" json:"keyword,computed"`
	Vector  types.Bool `tfsdk:"vector" json:"vector,computed"`
}

type AISearchInstancesIndexingOptionsDataSourceModel struct {
	FileSummary      types.Bool   `tfsdk:"file_summary" json:"file_summary,computed"`
	KeywordTokenizer types.String `tfsdk:"keyword_tokenizer" json:"keyword_tokenizer,computed"`
	UseOCR           types.Bool   `tfsdk:"use_ocr" json:"use_ocr,computed"`
}

type AISearchInstancesMetadataDataSourceModel struct {
	CreatedFromAISearchWizard types.Bool                                                                                `tfsdk:"created_from_aisearch_wizard" json:"created_from_aisearch_wizard,computed"`
	CreatedFromEmdashPlugin   customfield.NestedObject[AISearchInstancesMetadataCreatedFromEmdashPluginDataSourceModel] `tfsdk:"created_from_emdash_plugin" json:"created_from_emdash_plugin,computed"`
	WorkerDomain              types.String                                                                              `tfsdk:"worker_domain" json:"worker_domain,computed"`
}

type AISearchInstancesMetadataCreatedFromEmdashPluginDataSourceModel struct {
	Type    types.String `tfsdk:"type" json:"type,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type AISearchInstancesPublicEndpointParamsDataSourceModel struct {
	AuthorizedHosts         customfield.List[types.String]                                                                        `tfsdk:"authorized_hosts" json:"authorized_hosts,computed"`
	ChatCompletionsEndpoint customfield.NestedObject[AISearchInstancesPublicEndpointParamsChatCompletionsEndpointDataSourceModel] `tfsdk:"chat_completions_endpoint" json:"chat_completions_endpoint,computed"`
	CustomDomains           customfield.List[types.String]                                                                        `tfsdk:"custom_domains" json:"custom_domains,computed"`
	DefaultDomainEnabled    types.Bool                                                                                            `tfsdk:"default_domain_enabled" json:"default_domain_enabled,computed"`
	Enabled                 types.Bool                                                                                            `tfsdk:"enabled" json:"enabled,computed"`
	Mcp                     customfield.NestedObject[AISearchInstancesPublicEndpointParamsMcpDataSourceModel]                     `tfsdk:"mcp" json:"mcp,computed"`
	RateLimit               customfield.NestedObject[AISearchInstancesPublicEndpointParamsRateLimitDataSourceModel]               `tfsdk:"rate_limit" json:"rate_limit,computed"`
	SearchEndpoint          customfield.NestedObject[AISearchInstancesPublicEndpointParamsSearchEndpointDataSourceModel]          `tfsdk:"search_endpoint" json:"search_endpoint,computed"`
}

type AISearchInstancesPublicEndpointParamsChatCompletionsEndpointDataSourceModel struct {
	Disabled types.Bool `tfsdk:"disabled" json:"disabled,computed"`
}

type AISearchInstancesPublicEndpointParamsMcpDataSourceModel struct {
	Description types.String `tfsdk:"description" json:"description,computed"`
	Disabled    types.Bool   `tfsdk:"disabled" json:"disabled,computed"`
}

type AISearchInstancesPublicEndpointParamsRateLimitDataSourceModel struct {
	PeriodMs  types.Int64  `tfsdk:"period_ms" json:"period_ms,computed"`
	Requests  types.Int64  `tfsdk:"requests" json:"requests,computed"`
	Technique types.String `tfsdk:"technique" json:"technique,computed"`
}

type AISearchInstancesPublicEndpointParamsSearchEndpointDataSourceModel struct {
	Disabled types.Bool `tfsdk:"disabled" json:"disabled,computed"`
}

type AISearchInstancesRetrievalOptionsDataSourceModel struct {
	BoostBy          customfield.NestedObjectList[AISearchInstancesRetrievalOptionsBoostByDataSourceModel] `tfsdk:"boost_by" json:"boost_by,computed"`
	KeywordMatchMode types.String                                                                          `tfsdk:"keyword_match_mode" json:"keyword_match_mode,computed"`
}

type AISearchInstancesRetrievalOptionsBoostByDataSourceModel struct {
	Field     types.String `tfsdk:"field" json:"field,computed"`
	DataType  types.String `tfsdk:"data_type" json:"dataType,computed"`
	Direction types.String `tfsdk:"direction" json:"direction,computed"`
}

type AISearchInstancesSearchForAgentsDataSourceModel struct {
	Hostname types.String `tfsdk:"hostname" json:"hostname,computed"`
	ZoneID   types.String `tfsdk:"zone_id" json:"zone_id,computed"`
	ZoneName types.String `tfsdk:"zone_name" json:"zone_name,computed"`
}

type AISearchInstancesSourceParamsDataSourceModel struct {
	D1             customfield.NestedObject[AISearchInstancesSourceParamsD1DataSourceModel]         `tfsdk:"d1" json:"d1,computed"`
	ExcludeItems   customfield.List[types.String]                                                   `tfsdk:"exclude_items" json:"exclude_items,computed"`
	IncludeItems   customfield.List[types.String]                                                   `tfsdk:"include_items" json:"include_items,computed"`
	Prefix         types.String                                                                     `tfsdk:"prefix" json:"prefix,computed"`
	R2Jurisdiction types.String                                                                     `tfsdk:"r2_jurisdiction" json:"r2_jurisdiction,computed"`
	WebCrawler     customfield.NestedObject[AISearchInstancesSourceParamsWebCrawlerDataSourceModel] `tfsdk:"web_crawler" json:"web_crawler,computed"`
}

type AISearchInstancesSourceParamsD1DataSourceModel struct {
	Query    types.String `tfsdk:"query" json:"query,computed"`
	Template types.String `tfsdk:"template" json:"template,computed"`
}

type AISearchInstancesSourceParamsWebCrawlerDataSourceModel struct {
	DiscoverOptions customfield.NestedObject[AISearchInstancesSourceParamsWebCrawlerDiscoverOptionsDataSourceModel] `tfsdk:"discover_options" json:"discover_options,computed"`
	ParseOptions    customfield.NestedObject[AISearchInstancesSourceParamsWebCrawlerParseOptionsDataSourceModel]    `tfsdk:"parse_options" json:"parse_options,computed"`
	ParseType       types.String                                                                                    `tfsdk:"parse_type" json:"parse_type,computed"`
}

type AISearchInstancesSourceParamsWebCrawlerDiscoverOptionsDataSourceModel struct {
	Depth                types.Float64 `tfsdk:"depth" json:"depth,computed"`
	IncludeExternalLinks types.Bool    `tfsdk:"include_external_links" json:"include_external_links,computed"`
	IncludeSubdomains    types.Bool    `tfsdk:"include_subdomains" json:"include_subdomains,computed"`
	Limit                types.Float64 `tfsdk:"limit" json:"limit,computed"`
	MaxAge               types.Float64 `tfsdk:"max_age" json:"max_age,computed"`
	Source               types.String  `tfsdk:"source" json:"source,computed"`
}

type AISearchInstancesSourceParamsWebCrawlerParseOptionsDataSourceModel struct {
	BrowserRenderingWaitUntil types.String                                                                                                    `tfsdk:"browser_rendering_wait_until" json:"browser_rendering_wait_until,computed"`
	ContentSelector           customfield.NestedObjectList[AISearchInstancesSourceParamsWebCrawlerParseOptionsContentSelectorDataSourceModel] `tfsdk:"content_selector" json:"content_selector,computed"`
	IncludeHeaders            customfield.Map[types.String]                                                                                   `tfsdk:"include_headers" json:"include_headers,computed"`
	IncludeImages             types.Bool                                                                                                      `tfsdk:"include_images" json:"include_images,computed"`
	SpecificSitemaps          customfield.List[types.String]                                                                                  `tfsdk:"specific_sitemaps" json:"specific_sitemaps,computed"`
	UseBrowserRendering       types.Bool                                                                                                      `tfsdk:"use_browser_rendering" json:"use_browser_rendering,computed"`
}

type AISearchInstancesSourceParamsWebCrawlerParseOptionsContentSelectorDataSourceModel struct {
	Path     types.String `tfsdk:"path" json:"path,computed"`
	Selector types.String `tfsdk:"selector" json:"selector,computed"`
}
