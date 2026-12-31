// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package load_balancer

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type LoadBalancerResultEnvelope struct {
	Result LoadBalancerModel `json:"result"`
}

type LoadBalancerModel struct {
	ID                        types.String                                                         `tfsdk:"id" json:"id,computed"`
	ZoneID                    types.String                                                         `tfsdk:"zone_id" path:"zone_id,required"`
	FallbackPool              types.String                                                         `tfsdk:"fallback_pool" json:"fallback_pool,required"`
	Name                      types.String                                                         `tfsdk:"name" json:"name,required"`
	DefaultPools              *[]types.String                                                      `tfsdk:"default_pools" json:"default_pools,required"`
	Description               types.String                                                         `tfsdk:"description" json:"description,computed_optional"`
	SessionAffinityTTL        types.Float64                                                        `tfsdk:"session_affinity_ttl" json:"session_affinity_ttl,computed_optional"`
	TTL                       types.Float64                                                        `tfsdk:"ttl" json:"ttl,computed_optional"`
	CountryPools              customfield.Map[customfield.List[types.String]]                      `tfsdk:"country_pools" json:"country_pools,computed_optional"`
	Networks                  customfield.List[types.String]                                       `tfsdk:"networks" json:"networks,computed_optional"`
	POPPools                  customfield.Map[customfield.List[types.String]]                      `tfsdk:"pop_pools" json:"pop_pools,computed_optional"`
	RegionPools               customfield.Map[customfield.List[types.String]]                      `tfsdk:"region_pools" json:"region_pools,computed_optional"`
	Enabled                   types.Bool                                                           `tfsdk:"enabled" json:"enabled,computed_optional"`
	Proxied                   types.Bool                                                           `tfsdk:"proxied" json:"proxied,computed_optional"`
	SessionAffinity           types.String                                                         `tfsdk:"session_affinity" json:"session_affinity,computed_optional"`
	SteeringPolicy            types.String                                                         `tfsdk:"steering_policy" json:"steering_policy,computed_optional"`
	AdaptiveRouting           customfield.NestedObject[LoadBalancerAdaptiveRoutingModel]           `tfsdk:"adaptive_routing" json:"adaptive_routing,computed_optional"`
	LocationStrategy          customfield.NestedObject[LoadBalancerLocationStrategyModel]          `tfsdk:"location_strategy" json:"location_strategy,computed_optional"`
	PoolSets                  customfield.NestedObjectList[LoadBalancerPoolSetsModel]              `tfsdk:"pool_sets" json:"pool_sets,computed_optional"`
	RandomSteering            customfield.NestedObject[LoadBalancerRandomSteeringModel]            `tfsdk:"random_steering" json:"random_steering,computed_optional"`
	Rules                     customfield.NestedObjectList[LoadBalancerRulesModel]                 `tfsdk:"rules" json:"rules,computed_optional"`
	SessionAffinityAttributes customfield.NestedObject[LoadBalancerSessionAffinityAttributesModel] `tfsdk:"session_affinity_attributes" json:"session_affinity_attributes,computed_optional"`
	CreatedOn                 types.String                                                         `tfsdk:"created_on" json:"created_on,computed"`
	ModifiedOn                types.String                                                         `tfsdk:"modified_on" json:"modified_on,computed"`
	ZoneName                  types.String                                                         `tfsdk:"zone_name" json:"zone_name,computed"`
}

func (m LoadBalancerModel) MarshalJSON() (data []byte, err error) {
	m.clearUnsetProxiedTTL()
	return apijson.MarshalRoot(m)
}

func (m LoadBalancerModel) MarshalJSONForUpdate(state LoadBalancerModel) (data []byte, err error) {
	m.clearUnsetProxiedTTL()
	return apijson.MarshalForUpdate(m, state)
}

// clearUnsetProxiedTTL drops a zero or missing ttl for proxied load balancers.
// The API rejects ttl=0 ("must be >= 1 sec") even though ttl does not apply to
// proxied balancers; imported resources can carry ttl=0 in state forever.
func (m *LoadBalancerModel) clearUnsetProxiedTTL() {
	if m.Proxied.ValueBool() && m.TTL.ValueFloat64() < 1 {
		m.TTL = types.Float64Null()
	}
}

type LoadBalancerAdaptiveRoutingModel struct {
	FailoverAcrossPools types.Bool `tfsdk:"failover_across_pools" json:"failover_across_pools,computed_optional"`
}

type LoadBalancerLocationStrategyModel struct {
	Mode      types.String `tfsdk:"mode" json:"mode,computed_optional"`
	PreferECS types.String `tfsdk:"prefer_ecs" json:"prefer_ecs,computed_optional"`
}

type LoadBalancerPoolSetsModel struct {
	Disabled      types.Bool                                                   `tfsdk:"disabled" json:"disabled,computed_optional"`
	FixedResponse *LoadBalancerPoolSetsFixedResponseModel                      `tfsdk:"fixed_response" json:"fixed_response,optional"`
	Match         customfield.NestedObject[LoadBalancerPoolSetsMatchModel]     `tfsdk:"match" json:"match,computed_optional"`
	Name          types.String                                                 `tfsdk:"name" json:"name,optional"`
	Overrides     customfield.NestedObject[LoadBalancerPoolSetsOverridesModel] `tfsdk:"overrides" json:"overrides,computed_optional"`
}

type LoadBalancerPoolSetsFixedResponseModel struct {
	ContentType types.String `tfsdk:"content_type" json:"content_type,optional"`
	Location    types.String `tfsdk:"location" json:"location,optional"`
	MessageBody types.String `tfsdk:"message_body" json:"message_body,optional"`
	StatusCode  types.Int64  `tfsdk:"status_code" json:"status_code,optional"`
}

type LoadBalancerPoolSetsMatchModel struct {
	Default  types.Bool                                                       `tfsdk:"default" json:"default,computed_optional"`
	Topology customfield.NestedObject[LoadBalancerPoolSetsMatchTopologyModel] `tfsdk:"topology" json:"topology,computed_optional"`
}

type LoadBalancerPoolSetsMatchTopologyModel struct {
	Countries *[]types.String `tfsdk:"countries" json:"countries,optional"`
	POPs      *[]types.String `tfsdk:"pops" json:"pops,optional"`
	Regions   *[]types.String `tfsdk:"regions" json:"regions,optional"`
}

type LoadBalancerPoolSetsOverridesModel struct {
	FallbackPool      types.String                   `tfsdk:"fallback_pool" json:"fallback_pool,optional"`
	PoolDefaultWeight types.Float64                  `tfsdk:"pool_default_weight" json:"pool_default_weight,computed_optional"`
	PoolWeights       customfield.Map[types.Float64] `tfsdk:"pool_weights" json:"pool_weights,computed_optional"`
	Pools             customfield.List[types.String] `tfsdk:"pools" json:"pools,computed_optional"`
	SteeringPolicy    types.String                   `tfsdk:"steering_policy" json:"steering_policy,computed_optional"`
}

type LoadBalancerRandomSteeringModel struct {
	DefaultWeight types.Float64             `tfsdk:"default_weight" json:"default_weight,computed_optional"`
	PoolWeights   *map[string]types.Float64 `tfsdk:"pool_weights" json:"pool_weights,optional"`
}

type LoadBalancerRulesModel struct {
	Condition     types.String                                              `tfsdk:"condition" json:"condition,optional"`
	Disabled      types.Bool                                                `tfsdk:"disabled" json:"disabled,computed_optional"`
	FixedResponse *LoadBalancerRulesFixedResponseModel                      `tfsdk:"fixed_response" json:"fixed_response,optional"`
	Name          types.String                                              `tfsdk:"name" json:"name,optional"`
	Overrides     customfield.NestedObject[LoadBalancerRulesOverridesModel] `tfsdk:"overrides" json:"overrides,computed_optional"`
	Priority      types.Int64                                               `tfsdk:"priority" json:"priority,computed_optional"`
	Terminates    types.Bool                                                `tfsdk:"terminates" json:"terminates,optional"`
}

type LoadBalancerRulesFixedResponseModel struct {
	ContentType types.String `tfsdk:"content_type" json:"content_type,optional"`
	Location    types.String `tfsdk:"location" json:"location,optional"`
	MessageBody types.String `tfsdk:"message_body" json:"message_body,optional"`
	StatusCode  types.Int64  `tfsdk:"status_code" json:"status_code,optional"`
}

type LoadBalancerRulesOverridesModel struct {
	AdaptiveRouting           customfield.NestedObject[LoadBalancerRulesOverridesAdaptiveRoutingModel]           `tfsdk:"adaptive_routing" json:"adaptive_routing,computed_optional"`
	CountryPools              customfield.Map[customfield.List[types.String]]                                    `tfsdk:"country_pools" json:"country_pools,computed_optional"`
	DefaultPools              *[]types.String                                                                    `tfsdk:"default_pools" json:"default_pools,optional"`
	FallbackPool              types.String                                                                       `tfsdk:"fallback_pool" json:"fallback_pool,optional"`
	LocationStrategy          customfield.NestedObject[LoadBalancerRulesOverridesLocationStrategyModel]          `tfsdk:"location_strategy" json:"location_strategy,computed_optional"`
	POPPools                  customfield.Map[customfield.List[types.String]]                                    `tfsdk:"pop_pools" json:"pop_pools,computed_optional"`
	RandomSteering            customfield.NestedObject[LoadBalancerRulesOverridesRandomSteeringModel]            `tfsdk:"random_steering" json:"random_steering,computed_optional"`
	RegionPools               customfield.Map[customfield.List[types.String]]                                    `tfsdk:"region_pools" json:"region_pools,computed_optional"`
	SessionAffinity           types.String                                                                       `tfsdk:"session_affinity" json:"session_affinity,computed_optional"`
	SessionAffinityAttributes customfield.NestedObject[LoadBalancerRulesOverridesSessionAffinityAttributesModel] `tfsdk:"session_affinity_attributes" json:"session_affinity_attributes,computed_optional"`
	SessionAffinityTTL        types.Float64                                                                      `tfsdk:"session_affinity_ttl" json:"session_affinity_ttl,computed_optional"`
	SteeringPolicy            types.String                                                                       `tfsdk:"steering_policy" json:"steering_policy,computed_optional"`
	TTL                       types.Float64                                                                      `tfsdk:"ttl" json:"ttl,computed_optional"`
}

type LoadBalancerRulesOverridesAdaptiveRoutingModel struct {
	FailoverAcrossPools types.Bool `tfsdk:"failover_across_pools" json:"failover_across_pools,computed_optional"`
}

type LoadBalancerRulesOverridesLocationStrategyModel struct {
	Mode      types.String `tfsdk:"mode" json:"mode,computed_optional"`
	PreferECS types.String `tfsdk:"prefer_ecs" json:"prefer_ecs,computed_optional"`
}

type LoadBalancerRulesOverridesRandomSteeringModel struct {
	DefaultWeight types.Float64             `tfsdk:"default_weight" json:"default_weight,computed_optional"`
	PoolWeights   *map[string]types.Float64 `tfsdk:"pool_weights" json:"pool_weights,optional"`
}

type LoadBalancerRulesOverridesSessionAffinityAttributesModel struct {
	DrainDuration        types.Float64                  `tfsdk:"drain_duration" json:"drain_duration,computed_optional"`
	Headers              customfield.List[types.String] `tfsdk:"headers" json:"headers,computed_optional"`
	RequireAllHeaders    types.Bool                     `tfsdk:"require_all_headers" json:"require_all_headers,computed_optional"`
	Samesite             types.String                   `tfsdk:"samesite" json:"samesite,computed_optional"`
	Secure               types.String                   `tfsdk:"secure" json:"secure,computed_optional"`
	ZeroDowntimeFailover types.String                   `tfsdk:"zero_downtime_failover" json:"zero_downtime_failover,computed_optional"`
}

type LoadBalancerSessionAffinityAttributesModel struct {
	DrainDuration        types.Float64                  `tfsdk:"drain_duration" json:"drain_duration,computed_optional"`
	Headers              customfield.List[types.String] `tfsdk:"headers" json:"headers,computed_optional"`
	RequireAllHeaders    types.Bool                     `tfsdk:"require_all_headers" json:"require_all_headers,computed_optional"`
	Samesite             types.String                   `tfsdk:"samesite" json:"samesite,computed_optional"`
	Secure               types.String                   `tfsdk:"secure" json:"secure,computed_optional"`
	ZeroDowntimeFailover types.String                   `tfsdk:"zero_downtime_failover" json:"zero_downtime_failover,computed_optional"`
}
