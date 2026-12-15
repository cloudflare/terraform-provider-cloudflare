// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package load_balancer_pool

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*LoadBalancerPoolsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Load Balancing: Monitors and Pools Read",
				"Load Balancing: Monitors and Pools Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Identifier.",
				Optional:    true,
			},
			"monitor": schema.StringAttribute{
				Description: "The ID of the Monitor to use for checking the health of origins within this pool.",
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
				CustomType:  customfield.NewNestedObjectListType[LoadBalancerPoolsResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"check_regions": schema.ListAttribute{
							Description: "A list of regions from which to run health checks. Null means every Cloudflare data center.",
							Computed:    true,
							Validators: []validator.List{
								listvalidator.ValueStringsAre(
									stringvalidator.OneOfCaseInsensitive(
										"WNAM",
										"ENAM",
										"WEU",
										"EEU",
										"NSAM",
										"SSAM",
										"OC",
										"ME",
										"NAF",
										"SAF",
										"SAS",
										"SEAS",
										"NEAS",
										"CHINA",
										"ALL_REGIONS",
									),
								),
							},
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"created_on": schema.StringAttribute{
							Computed: true,
						},
						"description": schema.StringAttribute{
							Description: "A human-readable description of the pool.",
							Computed:    true,
						},
						"disabled_at": schema.StringAttribute{
							Description: "This field shows up only if the pool is disabled. This field is set with the time the pool was disabled at.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"enabled": schema.BoolAttribute{
							Description: "Whether to enable (the default) or disable this pool. Disabled pools will not receive traffic and are excluded from health checks. Disabling a pool will cause any load balancers using it to failover to the next pool (if any).",
							Computed:    true,
						},
						"health_sources": schema.ListAttribute{
							Description: `A list of health sources, ordered from highest to lowest priority, used to evaluate individual origin health and overall pool health. The load balancer uses the first source that has data and falls back to the next. Currently accepted values are null or the exact array ["regional", "global"]; any other combination is rejected. Null (the default) behaves like ["local", "global"]. ["regional", "global"] makes each region steer on its own health, falling back to the global decision when a region has no fresh data. Setting regional requires at least one region in check_regions.`,
							Computed:    true,
							Validators: []validator.List{
								listvalidator.ValueStringsAre(
									stringvalidator.OneOfCaseInsensitive(
										"local",
										"regional",
										"global",
									),
								),
							},
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"latitude": schema.Float64Attribute{
							Description: "The latitude of the data center containing the origins used in this pool in decimal degrees. If this is set, longitude must also be set.",
							Computed:    true,
						},
						"load_shedding": schema.SingleNestedAttribute{
							Description: "Configures load shedding policies and percentages for the pool. When mode is omitted, default_percent and session_percent set a fixed percentage of traffic to shed, and target_load and scaling_factor cannot be set. When mode is dynamic, traffic is shed based on load reported by the pool's origins, using target_load and scaling_factor. In that case default_percent and session_percent must be 0 or omitted, session_policy cannot be set, and default_policy must be random or omitted.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[LoadBalancerPoolsLoadSheddingDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"default_percent": schema.Float64Attribute{
									Description: "The percent of traffic to shed from the pool, according to the default policy. Applies to new sessions and traffic without session affinity. Must be 0 or omitted when mode is dynamic.",
									Computed:    true,
									Validators: []validator.Float64{
										float64validator.Between(0, 100),
									},
								},
								"default_policy": schema.StringAttribute{
									Description: "The default policy to use when load shedding. A random policy randomly sheds a given percent of requests. A hash policy computes a hash over the CF-Connecting-IP address and sheds all requests originating from a percent of IPs. When mode is dynamic, only random is supported.\nAvailable values: \"random\", \"hash\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("random", "hash"),
									},
								},
								"mode": schema.StringAttribute{
									Description: "How the amount of traffic to shed is determined. Omit to shed a fixed percentage of traffic set by default_percent and session_percent. Set to dynamic to shed traffic automatically when the load reported by the pool's origins exceeds target_load. Dynamic load shedding only applies to new sessions and traffic without session affinity. Dynamic load shedding is currently in beta.\nAvailable values: \"dynamic\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("dynamic"),
									},
								},
								"scaling_factor": schema.Float64Attribute{
									Description: "Controls how aggressively traffic is shed once the pool load exceeds target_load. Higher values shed more traffic for the same amount of excess load. Must be greater than 0. Required when mode is dynamic, and cannot be set otherwise.",
									Computed:    true,
									Validators: []validator.Float64{
										float64validator.AtLeast(0),
									},
								},
								"session_percent": schema.Float64Attribute{
									Description: "The percent of existing sessions to shed from the pool, according to the session policy. Must be 0 or omitted when mode is dynamic.",
									Computed:    true,
									Validators: []validator.Float64{
										float64validator.Between(0, 100),
									},
								},
								"session_policy": schema.StringAttribute{
									Description: "Only the hash policy is supported for existing sessions (to avoid exponential decay). If omitted, hash is used when session_percent is greater than 0. Cannot be set when mode is dynamic.\nAvailable values: \"hash\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("hash"),
									},
								},
								"target_load": schema.Float64Attribute{
									Description: "The load threshold for the pool. Only used in dynamic mode, and cannot be set otherwise. Defaults to 0 if omitted, which sheds traffic as soon as the pool load is above 0, so set it explicitly. Origins report their load as a non-negative number in the CF-Origin-Load-Factor header of their responses to HTTP and HTTPS health monitor requests. Cloudflare smooths these values over time into a pool load and starts shedding traffic when the pool load exceeds target_load. Use the same units your origins report in the header.",
									Computed:    true,
									Validators: []validator.Float64{
										float64validator.AtLeast(0),
									},
								},
							},
						},
						"longitude": schema.Float64Attribute{
							Description: "The longitude of the data center containing the origins used in this pool in decimal degrees. If this is set, latitude must also be set.",
							Computed:    true,
						},
						"minimum_origins": schema.Int64Attribute{
							Description: "The minimum number of origins that must be healthy for this pool to serve traffic. If the number of healthy origins falls below this number, the pool will be marked unhealthy and will failover to the next available pool.",
							Computed:    true,
						},
						"modified_on": schema.StringAttribute{
							Computed: true,
						},
						"monitor": schema.StringAttribute{
							Description: "The ID of the Monitor to use for checking the health of origins within this pool.",
							Computed:    true,
						},
						"monitor_group": schema.StringAttribute{
							Description: "The ID of the Monitor Group to use for checking the health of origins within this pool.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "A short name (tag) for the pool. Only alphanumeric characters, hyphens, and underscores are allowed.",
							Computed:    true,
						},
						"networks": schema.ListAttribute{
							Description: "List of networks where Load Balancer or Pool is enabled.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"notification_email": schema.StringAttribute{
							Description: "This field is now deprecated. It has been moved to Cloudflare's Centralized Notification service https://developers.cloudflare.com/fundamentals/notifications/. The email address to send health status notifications to. This can be an individual mailbox or a mailing list. Multiple emails can be supplied as a comma delimited list.",
							Computed:    true,
						},
						"notification_filter": schema.SingleNestedAttribute{
							Description: "Filter pool and origin health notifications by resource type or health status. Use null to reset.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[LoadBalancerPoolsNotificationFilterDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"origin": schema.SingleNestedAttribute{
									Description: "Filter options for a particular resource type (pool or origin). Use null to reset.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[LoadBalancerPoolsNotificationFilterOriginDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"disable": schema.BoolAttribute{
											Description: "If set true, disable notifications for this type of resource (pool or origin).",
											Computed:    true,
										},
										"healthy": schema.BoolAttribute{
											Description: "If present, send notifications only for this health status (e.g. false for only DOWN events). Use null to reset (all events).",
											Computed:    true,
										},
									},
								},
								"pool": schema.SingleNestedAttribute{
									Description: "Filter options for a particular resource type (pool or origin). Use null to reset.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[LoadBalancerPoolsNotificationFilterPoolDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"disable": schema.BoolAttribute{
											Description: "If set true, disable notifications for this type of resource (pool or origin).",
											Computed:    true,
										},
										"healthy": schema.BoolAttribute{
											Description: "If present, send notifications only for this health status (e.g. false for only DOWN events). Use null to reset (all events).",
											Computed:    true,
										},
									},
								},
							},
						},
						"origin_steering": schema.SingleNestedAttribute{
							Description: "Configures origin steering for the pool. Controls how origins are selected for new sessions and traffic without session affinity.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[LoadBalancerPoolsOriginSteeringDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"policy": schema.StringAttribute{
									Description: "The type of origin steering policy to use.\n- `\"random\"`: Select an origin randomly.\n- `\"hash\"`: Select an origin by computing a hash over the CF-Connecting-IP address.\n- `\"least_outstanding_requests\"`: Select an origin by taking into consideration origin weights, as well as each origin's number of outstanding requests. Origins with more pending requests are weighted proportionately less relative to others.\n- `\"least_connections\"`: Select an origin by taking into consideration origin weights, as well as each origin's number of open connections. Origins with more open connections are weighted proportionately less relative to others. Supported for HTTP/1 and HTTP/2 connections.\nAvailable values: \"random\", \"hash\", \"least_outstanding_requests\", \"least_connections\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"random",
											"hash",
											"least_outstanding_requests",
											"least_connections",
										),
									},
								},
							},
						},
						"origins": schema.SetNestedAttribute{
							Description: "The list of origins within this pool. Traffic directed at this pool is balanced across all currently healthy origins, provided the pool itself is healthy.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectSetType[LoadBalancerPoolsOriginsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"address": schema.StringAttribute{
										Description: "The IP address (IPv4 or IPv6) of the origin, or its publicly addressable hostname. Hostnames entered here should resolve directly to the origin, and not be a hostname proxied by Cloudflare. To set an internal/reserved address, virtual_network_id must also be set.",
										Computed:    true,
									},
									"disabled_at": schema.StringAttribute{
										Description: "This field shows up only if the origin is disabled. This field is set with the time the origin was disabled.",
										Computed:    true,
										CustomType:  timetypes.RFC3339Type{},
									},
									"enabled": schema.BoolAttribute{
										Description: "Whether to enable (the default) this origin within the pool. Disabled origins will not receive traffic and are excluded from health checks. The origin will only be disabled for the current pool.",
										Computed:    true,
									},
									"flatten_cname": schema.BoolAttribute{
										Description: "Whether to flatten CNAME records for this origin, resolving them to A/AAAA records before returning to the client. When true (the default), the director resolves CNAME addresses to their underlying A/AAAA records. When false, the origin address is returned as a raw CNAME record without resolution. This setting mirrors the DNS API record flatten_cname setting.",
										Computed:    true,
									},
									"header": schema.SingleNestedAttribute{
										Description: "The request header is used to pass additional information with an HTTP request. Currently supported header is 'Host'.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[LoadBalancerPoolsOriginsHeaderDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"host": schema.ListAttribute{
												Description: "The 'Host' header allows to override the hostname set in the HTTP request. Current support is 1 'Host' header override per origin.",
												Computed:    true,
												CustomType:  customfield.NewListType[types.String](ctx),
												ElementType: types.StringType,
											},
										},
									},
									"name": schema.StringAttribute{
										Description: "A human-identifiable name for the origin.",
										Computed:    true,
									},
									"port": schema.Int64Attribute{
										Description: "The port for upstream connections. A value of 0 means the default port for the protocol will be used.",
										Computed:    true,
									},
									"virtual_network_id": schema.StringAttribute{
										Description: "The virtual network subnet ID the origin belongs in. Virtual network must also belong to the account.",
										Computed:    true,
									},
									"weight": schema.Float64Attribute{
										Description: "The weight of this origin relative to other origins in the pool. Based on the configured weight the total traffic is distributed among origins within the pool.\n- `origin_steering.policy=\"least_outstanding_requests\"`: Use weight to scale the origin's outstanding requests.\n- `origin_steering.policy=\"least_connections\"`: Use weight to scale the origin's open connections.",
										Computed:    true,
										Validators: []validator.Float64{
											float64validator.Between(0, 1),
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

func (d *LoadBalancerPoolsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *LoadBalancerPoolsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
