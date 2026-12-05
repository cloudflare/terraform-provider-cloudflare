package test_helpers_test

// Fixtures trimmed from real provider resources (terraform-provider-cloudflare),
// covering the two directions/kinds of model/schema drift that the forward-only
// parity walk let ship:
//
//   - #7383: a `tfsdk`-tagged model field with no schema attribute
//     (account_subscription, ai_search_instance@v5.28.1, stream_download).
//   - #7400: a Computed attribute with a customfield.* CustomType modelled with a
//     plain Go type that cannot hold unknown (zero_trust_dns_location).
//
// Each broken fixture has a correctly-shaped twin that must pass, and
// web_analytics_site is copied whole as a known-good generator-shaped resource
// with computed nested lists/objects.

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	ds "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rs "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

// --- #7383 account_subscription (model has zone_id, schema does not) ---

type AccountSubscriptionRatePlanModel struct {
	ID   types.String                   `tfsdk:"id" json:"id,optional"`
	Sets customfield.List[types.String] `tfsdk:"sets" json:"sets,computed"`
}

type AccountSubscriptionModel struct {
	ID        types.String                                               `tfsdk:"id" json:"id,computed"`
	AccountID types.String                                               `tfsdk:"account_id" path:"account_id,optional"`
	ZoneID    types.String                                               `tfsdk:"zone_id" path:"zone_id,optional"`
	Frequency types.String                                               `tfsdk:"frequency" json:"frequency,computed_optional"`
	RatePlan  customfield.NestedObject[AccountSubscriptionRatePlanModel] `tfsdk:"rate_plan" json:"rate_plan,computed_optional"`
	Price     types.Float64                                              `tfsdk:"price" json:"price,computed"`
}

type AccountSubscriptionFixedModel struct {
	ID        types.String                                               `tfsdk:"id" json:"id,computed"`
	AccountID types.String                                               `tfsdk:"account_id" path:"account_id,optional"`
	Frequency types.String                                               `tfsdk:"frequency" json:"frequency,computed_optional"`
	RatePlan  customfield.NestedObject[AccountSubscriptionRatePlanModel] `tfsdk:"rate_plan" json:"rate_plan,computed_optional"`
	Price     types.Float64                                              `tfsdk:"price" json:"price,computed"`
}

func accountSubscriptionSchema() rs.Schema {
	return rs.Schema{
		Attributes: map[string]rs.Attribute{
			"id":         rs.StringAttribute{Computed: true},
			"account_id": rs.StringAttribute{Optional: true},
			"frequency":  rs.StringAttribute{Computed: true, Optional: true},
			"rate_plan": rs.SingleNestedAttribute{
				Computed:   true,
				Optional:   true,
				CustomType: customfield.NewNestedObjectType[AccountSubscriptionRatePlanModel](ctx),
				Attributes: map[string]rs.Attribute{
					"id": rs.StringAttribute{Optional: true},
					"sets": rs.ListAttribute{
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
				},
			},
			"price": rs.Float64Attribute{Computed: true},
		},
	}
}

// --- #7383 ai_search_instance @ v5.28.1 (model has vectorize_name, schema does not) ---

type AISearchInstanceModel struct {
	ID            types.String      `tfsdk:"id" json:"id,required"`
	AccountID     types.String      `tfsdk:"account_id" path:"account_id,required"`
	CreatedAt     timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	VectorizeName types.String      `tfsdk:"vectorize_name" json:"vectorize_name,computed"`
}

type AISearchInstanceFixedModel struct {
	ID        types.String      `tfsdk:"id" json:"id,required"`
	AccountID types.String      `tfsdk:"account_id" path:"account_id,required"`
	CreatedAt timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
}

func aiSearchInstanceSchema() rs.Schema {
	return rs.Schema{
		Attributes: map[string]rs.Attribute{
			"id":         rs.StringAttribute{Required: true},
			"account_id": rs.StringAttribute{Required: true},
			"created_at": rs.StringAttribute{Computed: true, CustomType: timetypes.RFC3339Type{}},
		},
	}
}

// --- #7383 stream_download (percent_complete/status/url hoisted to top level in the model) ---

type StreamDownloadDefaultModel struct {
	PercentComplete types.Float64 `tfsdk:"percent_complete" json:"percentComplete,computed"`
	Status          types.String  `tfsdk:"status" json:"status,computed"`
	URL             types.String  `tfsdk:"url" json:"url,computed"`
}

type StreamDownloadModel struct {
	AccountID       types.String                                         `tfsdk:"account_id" path:"account_id,required"`
	Identifier      types.String                                         `tfsdk:"identifier" path:"identifier,required"`
	PercentComplete types.Float64                                        `tfsdk:"percent_complete" json:"percentComplete,computed,no_refresh"`
	Status          types.String                                         `tfsdk:"status" json:"status,computed,no_refresh"`
	URL             types.String                                         `tfsdk:"url" json:"url,computed,no_refresh"`
	Default         customfield.NestedObject[StreamDownloadDefaultModel] `tfsdk:"default" json:"default,computed"`
}

type StreamDownloadFixedModel struct {
	AccountID  types.String                                         `tfsdk:"account_id" path:"account_id,required"`
	Identifier types.String                                         `tfsdk:"identifier" path:"identifier,required"`
	Default    customfield.NestedObject[StreamDownloadDefaultModel] `tfsdk:"default" json:"default,computed"`
}

func streamDownloadSchema() rs.Schema {
	return rs.Schema{
		Attributes: map[string]rs.Attribute{
			"account_id": rs.StringAttribute{Required: true},
			"identifier": rs.StringAttribute{Required: true},
			"default": rs.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[StreamDownloadDefaultModel](ctx),
				Attributes: map[string]rs.Attribute{
					"percent_complete": rs.Float64Attribute{Computed: true},
					"status":           rs.StringAttribute{Computed: true},
					"url":              rs.StringAttribute{Computed: true},
				},
			},
		},
	}
}

// --- #7400 zero_trust_dns_location (schema Computed+customfield, model *[]*T / *T) ---

type ZeroTrustDNSLocationEndpointsDOTNetworksModel struct {
	Network types.String `tfsdk:"network" json:"network,required"`
}

type ZeroTrustDNSLocationNetworksModel struct {
	Network types.String `tfsdk:"network" json:"network,required"`
}

type ZeroTrustDNSLocationMaxTTLModel struct {
	Mode    types.String `tfsdk:"mode" json:"mode,required"`
	TTLSecs types.Int64  `tfsdk:"ttl_secs" json:"ttl_secs,optional"`
}

// as shipped (provider main@f83a8e675c)
type ZeroTrustDNSLocationModel struct {
	AccountID types.String                          `tfsdk:"account_id" path:"account_id,required"`
	Endpoints *ZeroTrustDNSLocationEndpointsModel   `tfsdk:"endpoints" json:"endpoints,optional"`
	MaxTTL    *ZeroTrustDNSLocationMaxTTLModel      `tfsdk:"max_ttl" json:"max_ttl,computed_optional"`
	Networks  *[]*ZeroTrustDNSLocationNetworksModel `tfsdk:"networks" json:"networks,computed_optional"`
}

type ZeroTrustDNSLocationEndpointsModel struct {
	DOT *ZeroTrustDNSLocationEndpointsDOTModel `tfsdk:"dot" json:"dot,required"`
}

type ZeroTrustDNSLocationEndpointsDOTModel struct {
	Enabled  types.Bool                                        `tfsdk:"enabled" json:"enabled,computed_optional"`
	Networks *[]*ZeroTrustDNSLocationEndpointsDOTNetworksModel `tfsdk:"networks" json:"networks,computed_optional"`
}

// generator-shaped (what ModelFile.ts emits for computed_optional nested attributes);
// endpoints/dot stay plain pointers because they are Optional/Required, not Computed.
type ZeroTrustDNSLocationFixedModel struct {
	AccountID types.String                                                    `tfsdk:"account_id" path:"account_id,required"`
	Endpoints *ZeroTrustDNSLocationEndpointsFixedModel                        `tfsdk:"endpoints" json:"endpoints,optional"`
	MaxTTL    customfield.NestedObject[ZeroTrustDNSLocationMaxTTLModel]       `tfsdk:"max_ttl" json:"max_ttl,computed_optional"`
	Networks  customfield.NestedObjectList[ZeroTrustDNSLocationNetworksModel] `tfsdk:"networks" json:"networks,computed_optional"`
}

type ZeroTrustDNSLocationEndpointsFixedModel struct {
	DOT *ZeroTrustDNSLocationEndpointsDOTFixedModel `tfsdk:"dot" json:"dot,required"`
}

type ZeroTrustDNSLocationEndpointsDOTFixedModel struct {
	Enabled  types.Bool                                                                  `tfsdk:"enabled" json:"enabled,computed_optional"`
	Networks customfield.NestedObjectList[ZeroTrustDNSLocationEndpointsDOTNetworksModel] `tfsdk:"networks" json:"networks,computed_optional"`
}

func zeroTrustDNSLocationSchema() rs.Schema {
	network := rs.NestedAttributeObject{
		Attributes: map[string]rs.Attribute{
			"network": rs.StringAttribute{Required: true},
		},
	}
	return rs.Schema{
		Attributes: map[string]rs.Attribute{
			"account_id": rs.StringAttribute{Required: true},
			"endpoints": rs.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]rs.Attribute{
					"dot": rs.SingleNestedAttribute{
						Required: true,
						Attributes: map[string]rs.Attribute{
							"enabled": rs.BoolAttribute{Computed: true, Optional: true},
							"networks": rs.ListNestedAttribute{
								Computed:     true,
								Optional:     true,
								CustomType:   customfield.NewNestedObjectListType[ZeroTrustDNSLocationEndpointsDOTNetworksModel](ctx),
								NestedObject: network,
							},
						},
					},
				},
			},
			"max_ttl": rs.SingleNestedAttribute{
				Computed:   true,
				Optional:   true,
				CustomType: customfield.NewNestedObjectType[ZeroTrustDNSLocationMaxTTLModel](ctx),
				Attributes: map[string]rs.Attribute{
					"mode":     rs.StringAttribute{Required: true},
					"ttl_secs": rs.Int64Attribute{Optional: true},
				},
			},
			"networks": rs.ListNestedAttribute{
				Computed:     true,
				Optional:     true,
				CustomType:   customfield.NewNestedObjectListType[ZeroTrustDNSLocationNetworksModel](ctx),
				NestedObject: network,
			},
		},
	}
}

// --- known good: web_analytics_site, copied whole (provider main@f83a8e675c) ---

type WebAnalyticsSiteModel struct {
	ID          types.String                                             `tfsdk:"id" json:"-,computed"`
	SiteTag     types.String                                             `tfsdk:"site_tag" json:"site_tag,computed"`
	AccountID   types.String                                             `tfsdk:"account_id" path:"account_id,required"`
	AutoInstall types.Bool                                               `tfsdk:"auto_install" json:"auto_install,optional"`
	Enabled     types.Bool                                               `tfsdk:"enabled" json:"enabled,optional,no_refresh"`
	Host        types.String                                             `tfsdk:"host" json:"host,optional,no_refresh"`
	Lite        types.Bool                                               `tfsdk:"lite" json:"lite,optional,no_refresh"`
	ZoneTag     types.String                                             `tfsdk:"zone_tag" json:"zone_tag,optional,no_refresh"`
	Created     timetypes.RFC3339                                        `tfsdk:"created" json:"created,computed" format:"date-time"`
	SiteToken   types.String                                             `tfsdk:"site_token" json:"site_token,computed"`
	Snippet     types.String                                             `tfsdk:"snippet" json:"snippet,computed"`
	Rules       customfield.NestedObjectList[WebAnalyticsSiteRulesModel] `tfsdk:"rules" json:"rules,computed"`
	Ruleset     customfield.NestedObject[WebAnalyticsSiteRulesetModel]   `tfsdk:"ruleset" json:"ruleset,computed"`
}

type WebAnalyticsSiteRulesModel struct {
	ID        types.String                   `tfsdk:"id" json:"id,computed"`
	Created   timetypes.RFC3339              `tfsdk:"created" json:"created,computed" format:"date-time"`
	Host      types.String                   `tfsdk:"host" json:"host,computed"`
	Inclusive types.Bool                     `tfsdk:"inclusive" json:"inclusive,computed"`
	IsPaused  types.Bool                     `tfsdk:"is_paused" json:"is_paused,computed"`
	Paths     customfield.List[types.String] `tfsdk:"paths" json:"paths,computed"`
	Priority  types.Float64                  `tfsdk:"priority" json:"priority,computed"`
}

type WebAnalyticsSiteRulesetModel struct {
	ID       types.String `tfsdk:"id" json:"id,computed"`
	Enabled  types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	ZoneName types.String `tfsdk:"zone_name" json:"zone_name,computed"`
	ZoneTag  types.String `tfsdk:"zone_tag" json:"zone_tag,computed"`
}

func webAnalyticsSiteSchema() rs.Schema {
	return rs.Schema{
		Attributes: map[string]rs.Attribute{
			"id":           rs.StringAttribute{Computed: true},
			"site_tag":     rs.StringAttribute{Computed: true},
			"account_id":   rs.StringAttribute{Required: true},
			"auto_install": rs.BoolAttribute{Optional: true},
			"enabled":      rs.BoolAttribute{Optional: true},
			"host":         rs.StringAttribute{Optional: true},
			"lite":         rs.BoolAttribute{Optional: true},
			"zone_tag":     rs.StringAttribute{Optional: true},
			"created":      rs.StringAttribute{Computed: true, CustomType: timetypes.RFC3339Type{}},
			"site_token":   rs.StringAttribute{Computed: true},
			"snippet":      rs.StringAttribute{Computed: true},
			"rules": rs.ListNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectListType[WebAnalyticsSiteRulesModel](ctx),
				NestedObject: rs.NestedAttributeObject{
					Attributes: map[string]rs.Attribute{
						"id":        rs.StringAttribute{Computed: true},
						"created":   rs.StringAttribute{Computed: true, CustomType: timetypes.RFC3339Type{}},
						"host":      rs.StringAttribute{Computed: true},
						"inclusive": rs.BoolAttribute{Computed: true},
						"is_paused": rs.BoolAttribute{Computed: true},
						"paths": rs.ListAttribute{
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"priority": rs.Float64Attribute{Computed: true},
					},
				},
			},
			"ruleset": rs.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[WebAnalyticsSiteRulesetModel](ctx),
				Attributes: map[string]rs.Attribute{
					"id":        rs.StringAttribute{Computed: true},
					"enabled":   rs.BoolAttribute{Computed: true},
					"zone_name": rs.StringAttribute{Computed: true},
					"zone_tag":  rs.StringAttribute{Computed: true},
				},
			},
		},
	}
}

// --- plain Go types are still tolerated where the schema has no customfield CustomType ---

type webAnalyticsPlainRulesModel struct {
	ID    types.String    `tfsdk:"id"`
	Paths *[]types.String `tfsdk:"paths"`
}

type webAnalyticsPlainModel struct {
	Rules    *[]*webAnalyticsPlainRulesModel `tfsdk:"rules"`
	Ruleset  *WebAnalyticsSiteRulesetModel   `tfsdk:"ruleset"`
	Ignored  types.String                    `tfsdk:"-"`
	Untagged types.String
}

func webAnalyticsPlainSchema() rs.Schema {
	return rs.Schema{
		Attributes: map[string]rs.Attribute{
			// Computed, but no CustomType: not this check's business
			"rules": rs.ListNestedAttribute{
				Computed: true,
				NestedObject: rs.NestedAttributeObject{
					Attributes: map[string]rs.Attribute{
						"id":    rs.StringAttribute{Computed: true},
						"paths": rs.ListAttribute{Computed: true, ElementType: types.StringType},
					},
				},
			},
			// Optional only, with a customfield CustomType: can't be unknown from
			// a Computed default, so a plain pointer is tolerated
			"ruleset": rs.SingleNestedAttribute{
				Optional:   true,
				CustomType: customfield.NewNestedObjectType[WebAnalyticsSiteRulesetModel](ctx),
				Attributes: map[string]rs.Attribute{
					"id":        rs.StringAttribute{Computed: true},
					"enabled":   rs.BoolAttribute{Computed: true},
					"zone_name": rs.StringAttribute{Computed: true},
					"zone_tag":  rs.StringAttribute{Computed: true},
				},
			},
		},
	}
}

func TestProviderShapedParity(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		model  any
		schema rs.Schema
		// substrings each expected error must contain, keyed by error path
		want map[string]string
	}{
		"7383_account_subscription": {
			(*AccountSubscriptionModel)(nil), accountSubscriptionSchema(),
			map[string]string{
				".@AccountSubscriptionModel.zone_id": "model field ZoneID (basetypes.StringValue) has no schema attribute",
			},
		},
		"7383_account_subscription_fixed": {
			(*AccountSubscriptionFixedModel)(nil), accountSubscriptionSchema(), nil,
		},
		"7383_ai_search_instance": {
			(*AISearchInstanceModel)(nil), aiSearchInstanceSchema(),
			map[string]string{
				".@AISearchInstanceModel.vectorize_name": "model field VectorizeName (basetypes.StringValue) has no schema attribute",
			},
		},
		"7383_ai_search_instance_fixed": {
			(*AISearchInstanceFixedModel)(nil), aiSearchInstanceSchema(), nil,
		},
		"7383_stream_download": {
			(*StreamDownloadModel)(nil), streamDownloadSchema(),
			map[string]string{
				".@StreamDownloadModel.percent_complete": "model field PercentComplete (basetypes.Float64Value) has no schema attribute",
				".@StreamDownloadModel.status":           "model field Status (basetypes.StringValue) has no schema attribute",
				".@StreamDownloadModel.url":              "model field URL (basetypes.StringValue) has no schema attribute",
			},
		},
		"7383_stream_download_fixed": {
			(*StreamDownloadFixedModel)(nil), streamDownloadSchema(), nil,
		},
		"7400_zero_trust_dns_location": {
			(*ZeroTrustDNSLocationModel)(nil), zeroTrustDNSLocationSchema(),
			map[string]string{
				".@ZeroTrustDNSLocationModel.endpoints.@ZeroTrustDNSLocationEndpointsModel.dot.@ZeroTrustDNSLocationEndpointsDOTModel.networks": "schema attribute is computed_optional with CustomType value customfield.NestedObjectList[",
				".@ZeroTrustDNSLocationModel.networks": "schema attribute is computed_optional with CustomType value customfield.NestedObjectList[",
				".@ZeroTrustDNSLocationModel.max_ttl":  "schema attribute is computed_optional with CustomType value customfield.NestedObject[",
			},
		},
		"7400_zero_trust_dns_location_fixed": {
			(*ZeroTrustDNSLocationFixedModel)(nil), zeroTrustDNSLocationSchema(), nil,
		},
		"good_web_analytics_site": {
			(*WebAnalyticsSiteModel)(nil), webAnalyticsSiteSchema(), nil,
		},
		"good_plain_types_without_customfield": {
			(*webAnalyticsPlainModel)(nil), webAnalyticsPlainSchema(), nil,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			errs := test_helpers.ValidateResourceModelSchemaIntegrity(tc.model, tc.schema)
			got := map[string]string{}
			for _, line := range strings.Split(errs.Error(), "\n") {
				if line == "" {
					continue
				}
				// `mismatch at ".path": ...`
				start := strings.Index(line, `"`)
				end := strings.Index(line[start+1:], `"`) + start + 1
				got[line[start+1:end]] = line
			}
			for path, sub := range tc.want {
				line, ok := got[path]
				if !ok {
					t.Errorf("expected an error at %s, got none", path)
					continue
				}
				if !strings.Contains(line, sub) {
					t.Errorf("error at %s = %q, want it to contain %q", path, line, sub)
				}
				delete(got, path)
			}
			for _, line := range got {
				t.Errorf("unexpected error: %s", line)
			}
		})
	}
}

// Data sources have no plan, so neither strict check applies to them: the data
// source entrypoint keeps today's forward-only behaviour.
func TestProviderShapedParityDataSourceUnaffected(t *testing.T) {
	t.Parallel()
	schema := ds.Schema{
		Attributes: map[string]ds.Attribute{
			"account_id": ds.StringAttribute{Required: true},
			"identifier": ds.StringAttribute{Required: true},
			"default": ds.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[StreamDownloadDefaultModel](ctx),
				Attributes: map[string]ds.Attribute{
					"percent_complete": ds.Float64Attribute{Computed: true},
					"status":           ds.StringAttribute{Computed: true},
					"url":              ds.StringAttribute{Computed: true},
				},
			},
		},
	}
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity((*StreamDownloadModel)(nil), schema)
	errs.Report(t)
}
