// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package spectrum_application

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customvalidator"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var _ datasource.DataSourceWithConfigValidators = (*SpectrumApplicationDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zone Settings Read",
				"Zone Settings Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "App identifier.",
				Computed:    true,
			},
			"app_id": schema.StringAttribute{
				Description: "App identifier.",
				Optional:    true,
			},
			"zone_id": schema.StringAttribute{
				Description: "Zone identifier.",
				Optional:    true,
			},
			"argo_smart_routing": schema.BoolAttribute{
				Description: "Enables Argo Smart Routing for this application.\nNotes: Only available for TCP or UDP applications with traffic_type set to \"direct\".",
				Computed:    true,
			},
			"created_on": schema.StringAttribute{
				Description: "When the Application was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"ip_firewall": schema.BoolAttribute{
				Description: "Enables IP Access Rules for this application.\nNotes: Only available for TCP applications.",
				Computed:    true,
			},
			"modified_on": schema.StringAttribute{
				Description: "When the Application was last modified.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"origin_worker_id": schema.StringAttribute{
				Description: `Optional Worker script tag (worker ID) to use as the application's origin. Requires traffic_type "worker"; mutually exclusive with origin_direct, origin_dns, origin_port, proxy_protocol, and argo_smart_routing. For TCP applications, tls may be "off" or "flexible"; UDP applications require tls "off".`,
				Computed:    true,
			},
			"origin_worker_name": schema.StringAttribute{
				Description: "Name of the Worker origin. Omitted when the Worker is not found or its name cannot be resolved.",
				Computed:    true,
			},
			"origin_worker_status": schema.StringAttribute{
				Description: "Lookup status of the Worker origin. Unknown indicates that its name could not be resolved. Only returned for Worker origins.\nAvailable values: \"available\", \"not_found\", \"unknown\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"available",
						"not_found",
						"unknown",
					),
				},
			},
			"protocol": schema.StringAttribute{
				Description: "The port configuration at Cloudflare's edge. May specify a single port, for example `\"tcp/1000\"`, or a range of ports, for example `\"tcp/1000-2000\"`.",
				Computed:    true,
			},
			"proxy_protocol": schema.StringAttribute{
				Description: "Enables Proxy Protocol to the origin. Refer to [Enable Proxy protocol](https://developers.cloudflare.com/spectrum/getting-started/proxy-protocol/) for implementation details on PROXY Protocol V1, PROXY Protocol V2, and Simple Proxy Protocol.\nAvailable values: \"off\", \"v1\", \"v2\", \"simple\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"off",
						"v1",
						"v2",
						"simple",
					),
				},
			},
			"tls": schema.StringAttribute{
				Description: "The type of TLS termination associated with the application.\nAvailable values: \"off\", \"flexible\", \"full\", \"strict\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"off",
						"flexible",
						"full",
						"strict",
					),
				},
			},
			"traffic_type": schema.StringAttribute{
				Description: "Determines how data travels from the edge to your origin. When set to \"direct\", Spectrum will send traffic directly to your origin, and the application's type is derived from the `protocol`. When set to \"http\" or \"https\", Spectrum will apply Cloudflare's HTTP/HTTPS features as it sends traffic to your origin, and the application type matches this property exactly. When set to \"worker\", traffic is sent to the Worker specified by `origin_worker_id`.\n\nDetermines how traffic is sent to the origin. If absent, defaults to \"direct\". Direct mode uses origin_direct. Worker mode requires origin_worker_id, TCP or UDP with a single port, and CNAME DNS; origin_worker_id and origin_direct are mutually exclusive. A PAYG zone may have at most one Worker application per transport (one TCP and one UDP); creating another for the same transport, or converting another application to Worker while that quota is full, is rejected with error code 11034 and HTTP status 400.\nAvailable values: \"direct\", \"http\", \"https\", \"worker\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"direct",
						"http",
						"https",
						"worker",
					),
				},
			},
			"virtual_network_id": schema.StringAttribute{
				Description: "Optional UUID of a virtual network for routing origin traffic through tunnel virtual networks.",
				Computed:    true,
			},
			"edge_alpn_protocols": schema.ListAttribute{
				Description: "ALPN protocol IDs the edge offers on client TLS connections, in preference order, for example `[\"h2\"]` for gRPC or `[\"postgresql\"]` for PostgreSQL direct TLS. When set, clients that offer none of these protocols, or no ALPN at all, are disconnected. Empty means no ALPN.\nNotes: Requires tls \"flexible\", \"full\" or \"strict\", and is not available with traffic_type \"ftp\". IDs are case-sensitive and unique, each 1 to 255 bytes; the list encodes to at most 65535 bytes, counting each ID plus one length byte.",
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"origin_direct": schema.ListAttribute{
				Description: "List of origin IP addresses. Array may contain multiple IP addresses for load balancing.",
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"dns": schema.SingleNestedAttribute{
				Description: "The name and type of DNS record for the Spectrum application.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[SpectrumApplicationDNSDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{
						Description: "The name of the DNS record associated with the application.",
						Computed:    true,
					},
					"type": schema.StringAttribute{
						Description: "The type of DNS record associated with the application.\nAvailable values: \"CNAME\", \"ADDRESS\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("CNAME", "ADDRESS"),
						},
					},
				},
			},
			"edge_ips": schema.SingleNestedAttribute{
				Description: "The anycast edge IP configuration for the hostname of this application.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[SpectrumApplicationEdgeIPsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"connectivity": schema.StringAttribute{
						Description: "For `type: dynamic`: The IP versions supported for inbound connections on Spectrum anycast IPs.\nAvailable values: \"all\", \"ipv4\", \"ipv6\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"all",
								"ipv4",
								"ipv6",
							),
						},
					},
					"type": schema.StringAttribute{
						Description: "For `type: dynamic`: The type of edge IP configuration specified. Dynamically allocated edge IPs use Spectrum anycast IPs in accordance with the connectivity you specify. Only valid with CNAME DNS names.\n\nFor `type: static`: The type of edge IP configuration specified. Statically allocated edge IPs use customer IPs in accordance with the ips array you specify. Only valid with ADDRESS DNS names.\nAvailable values: \"dynamic\", \"static\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("dynamic", "static"),
						},
					},
					"ips": schema.ListAttribute{
						Description: "For `type: static`: The array of customer owned IPs we broadcast via anycast for this hostname and application.",
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
				},
			},
			"origin_dns": schema.SingleNestedAttribute{
				Description: "The name and type of DNS record for the Spectrum application.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[SpectrumApplicationOriginDNSDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{
						Description: "The name of the DNS record associated with the origin.",
						Computed:    true,
					},
					"ttl": schema.Int64Attribute{
						Description: "The TTL of our resolution of your DNS record in seconds.",
						Computed:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(600),
						},
					},
					"type": schema.StringAttribute{
						Description: "The type of DNS record associated with the origin. \"\" is used to specify a combination of A/AAAA records.\nAvailable values: \"\", \"A\", \"AAAA\", \"SRV\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"",
								"A",
								"AAAA",
								"SRV",
							),
						},
					},
				},
			},
			"origin_port": schema.DynamicAttribute{
				Description: "The destination port at the origin. Only specified in conjunction with origin_dns. May use an integer to specify a single origin port, for example `1000`, or a string to specify a range of origin ports, for example `\"1000-2000\"`.\nNotes: If specifying a port range, the number of ports in the range must match the number of ports specified in the \"protocol\" field.",
				Computed:    true,
				Validators: []validator.Dynamic{
					customvalidator.AllowedSubtypes(basetypes.Int64Type{}, basetypes.StringType{}),
				},
				CustomType: customfield.NormalizedDynamicType{},
			},
			"filter": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"direction": schema.StringAttribute{
						Description: "Sets the direction by which results are ordered.\nAvailable values: \"asc\", \"desc\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("asc", "desc"),
						},
					},
					"order": schema.StringAttribute{
						Description: "Application field by which results are ordered.\nAvailable values: \"protocol\", \"app_id\", \"created_on\", \"modified_on\", \"dns\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"protocol",
								"app_id",
								"created_on",
								"modified_on",
								"dns",
							),
						},
					},
				},
			},
		},
	}
}

func (d *SpectrumApplicationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *SpectrumApplicationDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("app_id"), path.MatchRoot("filter")),
	}
}
