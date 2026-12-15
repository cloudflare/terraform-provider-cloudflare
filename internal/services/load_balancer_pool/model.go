// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package load_balancer_pool

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type LoadBalancerPoolResultEnvelope struct {
	Result LoadBalancerPoolModel `json:"result"`
}

type LoadBalancerPoolModel struct {
	ID                 types.String                                                      `tfsdk:"id" json:"id,computed"`
	AccountID          types.String                                                      `tfsdk:"account_id" path:"account_id,required"`
	Name               types.String                                                      `tfsdk:"name" json:"name,required"`
	Origins            *[]*LoadBalancerPoolOriginsModel                                  `tfsdk:"origins" json:"origins,required"`
	Latitude           types.Float64                                                     `tfsdk:"latitude" json:"latitude,optional"`
	Longitude          types.Float64                                                     `tfsdk:"longitude" json:"longitude,optional"`
	Monitor            types.String                                                      `tfsdk:"monitor" json:"monitor,optional"`
	MonitorGroup       types.String                                                      `tfsdk:"monitor_group" json:"monitor_group,optional"`
	CheckRegions       *[]types.String                                                   `tfsdk:"check_regions" json:"check_regions,optional"`
	HealthSources      *[]types.String                                                   `tfsdk:"health_sources" json:"health_sources,optional"`
	Networks           customfield.List[types.String]                                    `tfsdk:"networks" json:"networks,computed"`
	Description        types.String                                                      `tfsdk:"description" json:"description,computed_optional"`
	Enabled            types.Bool                                                        `tfsdk:"enabled" json:"enabled,computed_optional"`
	MinimumOrigins     types.Int64                                                       `tfsdk:"minimum_origins" json:"minimum_origins,computed_optional"`
	NotificationEmail  types.String                                                      `tfsdk:"notification_email" json:"notification_email,computed_optional"`
	LoadShedding       customfield.NestedObject[LoadBalancerPoolLoadSheddingModel]       `tfsdk:"load_shedding" json:"load_shedding,computed_optional"`
	NotificationFilter customfield.NestedObject[LoadBalancerPoolNotificationFilterModel] `tfsdk:"notification_filter" json:"notification_filter,computed_optional"`
	OriginSteering     customfield.NestedObject[LoadBalancerPoolOriginSteeringModel]     `tfsdk:"origin_steering" json:"origin_steering,computed_optional"`
	CreatedOn          types.String                                                      `tfsdk:"created_on" json:"created_on,computed"`
	DisabledAt         timetypes.RFC3339                                                 `tfsdk:"disabled_at" json:"disabled_at,computed" format:"date-time"`
	ModifiedOn         types.String                                                      `tfsdk:"modified_on" json:"modified_on,computed"`
}

func (m LoadBalancerPoolModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m LoadBalancerPoolModel) MarshalJSONForUpdate(state LoadBalancerPoolModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type LoadBalancerPoolOriginsModel struct {
	Address          types.String                        `tfsdk:"address" json:"address,optional"`
	DisabledAt       timetypes.RFC3339                   `tfsdk:"disabled_at" json:"disabled_at,computed" format:"date-time"`
	Enabled          types.Bool                          `tfsdk:"enabled" json:"enabled,computed_optional"`
	FlattenCNAME     types.Bool                          `tfsdk:"flatten_cname" json:"flatten_cname,computed_optional"`
	Header           *LoadBalancerPoolOriginsHeaderModel `tfsdk:"header" json:"header,optional"`
	Name             types.String                        `tfsdk:"name" json:"name,optional"`
	Port             types.Int64                         `tfsdk:"port" json:"port,computed_optional"`
	VirtualNetworkID types.String                        `tfsdk:"virtual_network_id" json:"virtual_network_id,optional"`
	Weight           types.Float64                       `tfsdk:"weight" json:"weight,computed_optional"`
}

type LoadBalancerPoolOriginsHeaderModel struct {
	Host *[]types.String `tfsdk:"host" json:"Host,optional"`
}

type LoadBalancerPoolLoadSheddingModel struct {
	DefaultPercent types.Float64 `tfsdk:"default_percent" json:"default_percent,optional"`
	DefaultPolicy  types.String  `tfsdk:"default_policy" json:"default_policy,computed_optional"`
	Mode           types.String  `tfsdk:"mode" json:"mode,optional"`
	ScalingFactor  types.Float64 `tfsdk:"scaling_factor" json:"scaling_factor,optional"`
	SessionPercent types.Float64 `tfsdk:"session_percent" json:"session_percent,optional"`
	SessionPolicy  types.String  `tfsdk:"session_policy" json:"session_policy,optional"`
	TargetLoad     types.Float64 `tfsdk:"target_load" json:"target_load,optional"`
}

type LoadBalancerPoolNotificationFilterModel struct {
	Origin *LoadBalancerPoolNotificationFilterOriginModel `tfsdk:"origin" json:"origin,optional"`
	Pool   *LoadBalancerPoolNotificationFilterPoolModel   `tfsdk:"pool" json:"pool,optional"`
}

type LoadBalancerPoolNotificationFilterOriginModel struct {
	Disable types.Bool `tfsdk:"disable" json:"disable,optional"`
	Healthy types.Bool `tfsdk:"healthy" json:"healthy,optional"`
}

type LoadBalancerPoolNotificationFilterPoolModel struct {
	Disable types.Bool `tfsdk:"disable" json:"disable,optional"`
	Healthy types.Bool `tfsdk:"healthy" json:"healthy,optional"`
}

type LoadBalancerPoolOriginSteeringModel struct {
	Policy types.String `tfsdk:"policy" json:"policy,computed_optional"`
}
