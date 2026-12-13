// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dns_record

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customvalidator"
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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var _ datasource.DataSourceWithConfigValidators = (*DNSRecordDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"DNS Read",
				"DNS Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier.",
				Computed:    true,
			},
			"dns_record_id": schema.StringAttribute{
				Description: "Identifier.",
				Optional:    true,
			},
			"zone_id": schema.StringAttribute{
				Description: "Identifier.",
				Optional:    true,
			},
			"include_shadow_metadata": schema.BoolAttribute{
				Description: "Whether to include shadow metadata in the `meta` field of each record in the response. See [Shadowed records](https://developers.cloudflare.com/dns/manage-dns-records/reference/shadowed-records).",
				Computed:    true,
				Optional:    true,
			},
			"comment": schema.StringAttribute{
				Description: "Comments or notes about the DNS record. This field has no effect on DNS responses.",
				Computed:    true,
			},
			"comment_modified_on": schema.StringAttribute{
				Description: "When the record comment was last modified. Omitted if there is no comment.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"content": schema.StringAttribute{
				Description: "A valid IPv4 address.\n\nA valid IPv6 address.\n\nA valid hostname. Must not match the record's name.\n\nA valid mail server hostname.\n\nA valid name server host name.\n\nA single Base64-encoded OpenPGP Transferable Public Key (RFC 4880 Section 11.1)\n\nDomain name pointing to the address.\n\nText content for the record. The content must consist of quoted \"character strings\" (RFC 1035), each with a length of up to 255 bytes. Strings exceeding this allowed maximum length are automatically split.\n\nLearn more at <https://www.cloudflare.com/learning/dns/dns-records/dns-txt-record/>.\n\nFormatted CAA content. See 'data' to set CAA properties.\n\nFormatted CERT content. See 'data' to set CERT properties.\n\nFormatted DNSKEY content. See 'data' to set DNSKEY properties.\n\nFormatted DS content. See 'data' to set DS properties.\n\nFormatted HTTPS content. See 'data' to set HTTPS properties.\n\nFormatted LOC content. See 'data' to set LOC properties.\n\nFormatted NAPTR content. See 'data' to set NAPTR properties.\n\nFormatted SMIMEA content. See 'data' to set SMIMEA properties.\n\nPriority, weight, port, and SRV target. See 'data' for setting the individual component values.\n\nFormatted SSHFP content. See 'data' to set SSHFP properties.\n\nFormatted SVCB content. See 'data' to set SVCB properties.\n\nFormatted TLSA content. See 'data' to set TLSA properties.\n\nFormatted URI content. See 'data' to set URI properties.",
				Computed:    true,
			},
			"created_on": schema.StringAttribute{
				Description: "When the record was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"modified_on": schema.StringAttribute{
				Description: "When the record was last modified.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"name": schema.StringAttribute{
				Description: "Complete DNS record name, including the zone name, in Punycode.",
				Computed:    true,
			},
			"priority": schema.Float64Attribute{
				Description: "Required for MX and URI records; ignored for other record types (but may still be returned by the API). Records with lower priorities are preferred. This field is to be deprecated in favor of the priority field within the data map.",
				Computed:    true,
				Validators: []validator.Float64{
					float64validator.Between(0, 65535),
				},
			},
			"private_routing": schema.BoolAttribute{
				Description: "Enables private network routing to the origin.",
				Computed:    true,
			},
			"proxiable": schema.BoolAttribute{
				Description: "Whether the record can be proxied by Cloudflare or not.",
				Computed:    true,
			},
			"proxied": schema.BoolAttribute{
				Description: "Whether the record is receiving the performance and security benefits of Cloudflare.",
				Computed:    true,
			},
			"tags_modified_on": schema.StringAttribute{
				Description: "When the record tags were last modified. Omitted if there are no tags.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"ttl": schema.Float64Attribute{
				Description: "Time To Live (TTL) of the DNS record in seconds. Setting to 1 means 'automatic'. Value must be between 60 and 86400, with the minimum reduced to 30 for Enterprise zones.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "Record type.\nAvailable values: \"A\", \"AAAA\", \"CNAME\", \"MX\", \"NS\", \"OPENPGPKEY\", \"PTR\", \"TXT\", \"CAA\", \"CERT\", \"DNSKEY\", \"DS\", \"HTTPS\", \"LOC\", \"NAPTR\", \"SMIMEA\", \"SRV\", \"SSHFP\", \"SVCB\", \"TLSA\", \"URI\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"A",
						"AAAA",
						"CNAME",
						"MX",
						"NS",
						"OPENPGPKEY",
						"PTR",
						"TXT",
						"CAA",
						"CERT",
						"DNSKEY",
						"DS",
						"HTTPS",
						"LOC",
						"NAPTR",
						"SMIMEA",
						"SRV",
						"SSHFP",
						"SVCB",
						"TLSA",
						"URI",
					),
				},
			},
			"tags": schema.SetAttribute{
				Description: "Custom tags for the DNS record. This field has no effect on DNS responses.",
				Computed:    true,
				CustomType:  customfield.NewSetType[types.String](ctx),
				ElementType: types.StringType,
			},
			"data": schema.SingleNestedAttribute{
				Description: "Components of a CAA record.\n\nComponents of a CERT record.\n\nComponents of a DNSKEY record.\n\nComponents of a DS record.\n\nComponents of a HTTPS record.\n\nComponents of a LOC record.\n\nComponents of a NAPTR record.\n\nComponents of a SMIMEA record.\n\nComponents of a SRV record.\n\nComponents of a SSHFP record.\n\nComponents of a SVCB record.\n\nComponents of a TLSA record.\n\nComponents of a URI record.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[DNSRecordDataDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"priority": schema.Float64Attribute{
						Description: "Required for MX and URI records; ignored for other record types (but may still be returned by the API). Records with lower priorities are preferred. This field is to be deprecated in favor of the priority field within the data map.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 65535),
						},
					},
					"target": schema.StringAttribute{
						Description: `A valid mail server hostname, or "." for a NULL MX record.`,
						Computed:    true,
					},
					"flags": schema.DynamicAttribute{
						Description: "Flags for the CAA record.\n\nFlags.",
						Computed:    true,
						Validators: []validator.Dynamic{
							customvalidator.AllowedSubtypes(basetypes.Float64Type{}, basetypes.StringType{}),
						},
						CustomType: customfield.NormalizedDynamicType{},
					},
					"tag": schema.StringAttribute{
						Description: "Name of the property controlled by this record (e.g.: issue, issuewild, iodef).",
						Computed:    true,
					},
					"value": schema.StringAttribute{
						Description: "Value of the record. This field's semantics depend on the chosen tag.\n\nValue.",
						Computed:    true,
					},
					"algorithm": schema.Float64Attribute{
						Description: "Algorithm.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 255),
						},
					},
					"certificate": schema.StringAttribute{
						Description: "Certificate.",
						Computed:    true,
					},
					"key_tag": schema.Float64Attribute{
						Description: "Key Tag.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 65535),
						},
					},
					"type": schema.Float64Attribute{
						Description: "Type.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.AtLeast(0),
						},
					},
					"protocol": schema.Float64Attribute{
						Description: "Protocol.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 255),
						},
					},
					"public_key": schema.StringAttribute{
						Description: "Public Key.",
						Computed:    true,
					},
					"digest": schema.StringAttribute{
						Description: "Digest.",
						Computed:    true,
					},
					"digest_type": schema.Float64Attribute{
						Description: "Digest Type.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 255),
						},
					},
					"altitude": schema.Float64Attribute{
						Description: "Altitude of location in meters.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(-100000, 42849672.95),
						},
					},
					"lat_degrees": schema.Float64Attribute{
						Description: "Degrees of latitude.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 90),
						},
					},
					"lat_direction": schema.StringAttribute{
						Description: "Latitude direction.\nAvailable values: \"N\", \"S\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("N", "S"),
						},
					},
					"lat_minutes": schema.Float64Attribute{
						Description: "Minutes of latitude.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 59),
						},
					},
					"lat_seconds": schema.Float64Attribute{
						Description: "Seconds of latitude.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 59.999),
						},
					},
					"long_degrees": schema.Float64Attribute{
						Description: "Degrees of longitude.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 180),
						},
					},
					"long_direction": schema.StringAttribute{
						Description: "Longitude direction.\nAvailable values: \"E\", \"W\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("E", "W"),
						},
					},
					"long_minutes": schema.Float64Attribute{
						Description: "Minutes of longitude.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 59),
						},
					},
					"long_seconds": schema.Float64Attribute{
						Description: "Seconds of longitude.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 59.999),
						},
					},
					"precision_horz": schema.Float64Attribute{
						Description: "Horizontal precision of location.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 90000000),
						},
					},
					"precision_vert": schema.Float64Attribute{
						Description: "Vertical precision of location.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 90000000),
						},
					},
					"size": schema.Float64Attribute{
						Description: "Size of location in meters.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 90000000),
						},
					},
					"order": schema.Float64Attribute{
						Description: "Order.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 65535),
						},
					},
					"preference": schema.Float64Attribute{
						Description: "Preference.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 65535),
						},
					},
					"regex": schema.StringAttribute{
						Description: "Regex.",
						Computed:    true,
					},
					"replacement": schema.StringAttribute{
						Description: "Replacement.",
						Computed:    true,
					},
					"service": schema.StringAttribute{
						Description: "Service.",
						Computed:    true,
					},
					"matching_type": schema.Float64Attribute{
						Description: "Matching Type.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 255),
						},
					},
					"selector": schema.Float64Attribute{
						Description: "Selector.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 255),
						},
					},
					"usage": schema.Float64Attribute{
						Description: "Usage.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 255),
						},
					},
					"port": schema.Float64Attribute{
						Description: "The port of the service.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 65535),
						},
					},
					"weight": schema.Float64Attribute{
						Description: "The record weight.",
						Computed:    true,
						Validators: []validator.Float64{
							float64validator.Between(0, 65535),
						},
					},
					"fingerprint": schema.StringAttribute{
						Description: "Fingerprint.",
						Computed:    true,
					},
				},
			},
			"meta": schema.SingleNestedAttribute{
				Description: "Extra Cloudflare-specific metadata about the record.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[DNSRecordMetaDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"dead_glue": schema.BoolAttribute{
						Description: "Whether this glue record is not served because a shallower NS delegation takes precedence over the deeper delegation that needs it. Present only when true; reachable glue carries only `is_glue`. See [Unreachable glue records](https://developers.cloudflare.com/dns/manage-dns-records/reference/shadowed-records#unreachable-glue-records).",
						Computed:    true,
					},
					"is_glue": schema.BoolAttribute{
						Description: "Whether this A or AAAA record is glue for a subdomain NS delegation. See [Glue records](https://developers.cloudflare.com/dns/manage-dns-records/reference/shadowed-records#glue-records).",
						Computed:    true,
					},
					"shadowed_by": schema.ListAttribute{
						Description: "IDs of the NS records that shadow this record. See [Shadowed records](https://developers.cloudflare.com/dns/manage-dns-records/reference/shadowed-records).",
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"shadowed_records_count": schema.Int64Attribute{
						Description: "Number of records shadowed by this NS delegation. See [Shadowed records](https://developers.cloudflare.com/dns/manage-dns-records/reference/shadowed-records).",
						Computed:    true,
						Validators: []validator.Int64{
							int64validator.Between(0, 10000),
						},
					},
				},
			},
			"settings": schema.SingleNestedAttribute{
				Description: "Settings for the DNS record.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[DNSRecordSettingsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"ipv4_only": schema.BoolAttribute{
						Description: "When enabled, only A records will be generated, and AAAA records will not be created. This setting is intended for exceptional cases. Note that this option only applies to proxied records and it has no effect on whether Cloudflare communicates with the origin using IPv4 or IPv6.",
						Computed:    true,
					},
					"ipv6_only": schema.BoolAttribute{
						Description: "When enabled, only AAAA records will be generated, and A records will not be created. This setting is intended for exceptional cases. Note that this option only applies to proxied records and it has no effect on whether Cloudflare communicates with the origin using IPv4 or IPv6.",
						Computed:    true,
					},
					"flatten_cname": schema.BoolAttribute{
						Description: "If enabled, causes the CNAME record to be resolved externally and the resulting address records (e.g., A and AAAA) to be returned instead of the CNAME record itself. This setting is unavailable for proxied records, since they are always flattened.",
						Computed:    true,
					},
				},
			},
			"filter": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"comment": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"absent": schema.StringAttribute{
								Description: "If this parameter is present, only records *without* a comment are returned.",
								Optional:    true,
							},
							"contains": schema.StringAttribute{
								Description: "Substring of the DNS record comment. Comment filters are case-insensitive.",
								Optional:    true,
							},
							"endswith": schema.StringAttribute{
								Description: "Suffix of the DNS record comment. Comment filters are case-insensitive.",
								Optional:    true,
							},
							"exact": schema.StringAttribute{
								Description: "Exact value of the DNS record comment. Comment filters are case-insensitive.",
								Optional:    true,
							},
							"present": schema.StringAttribute{
								Description: "If this parameter is present, only records *with* a comment are returned.",
								Optional:    true,
							},
							"startswith": schema.StringAttribute{
								Description: "Prefix of the DNS record comment. Comment filters are case-insensitive.",
								Optional:    true,
							},
						},
					},
					"content": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"contains": schema.StringAttribute{
								Description: "Substring of the DNS record content. Content filters are case-insensitive.",
								Optional:    true,
							},
							"endswith": schema.StringAttribute{
								Description: "Suffix of the DNS record content. Content filters are case-insensitive.",
								Optional:    true,
							},
							"exact": schema.StringAttribute{
								Description: "Exact value of the DNS record content. Content filters are case-insensitive.",
								Optional:    true,
							},
							"startswith": schema.StringAttribute{
								Description: "Prefix of the DNS record content. Content filters are case-insensitive.",
								Optional:    true,
							},
						},
					},
					"cursor": schema.StringAttribute{
						Description: "Opaque token for cursor pagination, obtained from `result_info.cursor` of the previous response. An empty value starts cursor pagination. Mutually exclusive with `page` and `prev_cursor`.",
						Optional:    true,
					},
					"direction": schema.StringAttribute{
						Description: "Direction to order DNS records in.\nAvailable values: \"asc\", \"desc\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("asc", "desc"),
						},
					},
					"match": schema.StringAttribute{
						Description: "Whether to match all search requirements or at least one (any). If set to `all`, acts like a logical AND between filters. If set to `any`, acts like a logical OR instead. Note that the interaction between tag filters is controlled by the `tag-match` parameter instead.\nAvailable values: \"any\", \"all\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("any", "all"),
						},
					},
					"name": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"contains": schema.StringAttribute{
								Description: "Substring of the DNS record name. Name filters are case-insensitive.",
								Optional:    true,
							},
							"endswith": schema.StringAttribute{
								Description: "Suffix of the DNS record name. Name filters are case-insensitive.",
								Optional:    true,
							},
							"exact": schema.StringAttribute{
								Description: "Exact value of the DNS record name. Name filters are case-insensitive.",
								Optional:    true,
							},
							"startswith": schema.StringAttribute{
								Description: "Prefix of the DNS record name. Name filters are case-insensitive.",
								Optional:    true,
							},
						},
					},
					"order": schema.StringAttribute{
						Description: "Field to order DNS records by.\nAvailable values: \"type\", \"name\", \"content\", \"ttl\", \"proxied\", \"created_on\", \"modified_on\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"type",
								"name",
								"content",
								"ttl",
								"proxied",
								"created_on",
								"modified_on",
							),
						},
					},
					"prev_cursor": schema.StringAttribute{
						Description: "Opaque token for requesting the previous page in cursor pagination, obtained from `result_info.prev_cursor` of the previous response. Mutually exclusive with `page` and `cursor`.",
						Optional:    true,
					},
					"proxied": schema.BoolAttribute{
						Description: "Whether the record is receiving the performance and security benefits of Cloudflare.",
						Computed:    true,
						Optional:    true,
					},
					"search": schema.StringAttribute{
						Description: "Allows searching in multiple properties of a DNS record simultaneously. This parameter is intended for human users, not automation. Its exact behavior is intentionally left unspecified and is subject to change in the future. This parameter works independently of the `match` setting. For automated searches, please use the other available parameters.",
						Optional:    true,
					},
					"shadowed_by_name": schema.StringAttribute{
						Description: "Filters the response to records at or below the specified NS delegation name. NS, DS, and NSEC records at the delegation name are excluded because they are not shadowed by that delegation. Those record types are included only when they exist below the delegation. The value must be a non-apex subdomain of the zone. Requires `include_shadow_metadata=true`. See [Shadowed records](https://developers.cloudflare.com/dns/manage-dns-records/reference/shadowed-records).",
						Optional:    true,
					},
					"shadowing_name": schema.StringAttribute{
						Description: "Returns NS records that shadow the given name, searching at the name itself and each of its ancestor names within the zone, excluding the zone apex. The value must be a subdomain of the zone; the zone apex is not accepted. See [Shadowed records](https://developers.cloudflare.com/dns/manage-dns-records/reference/shadowed-records).",
						Optional:    true,
					},
					"tag": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"absent": schema.StringAttribute{
								Description: "Name of a tag which must *not* be present on the DNS record. Tag filters are case-insensitive.",
								Optional:    true,
							},
							"contains": schema.StringAttribute{
								Description: "A tag and value, of the form `<tag-name>:<tag-value>`. The API will only return DNS records that have a tag named `<tag-name>` whose value contains `<tag-value>`. Tag filters are case-insensitive.",
								Optional:    true,
							},
							"endswith": schema.StringAttribute{
								Description: "A tag and value, of the form `<tag-name>:<tag-value>`. The API will only return DNS records that have a tag named `<tag-name>` whose value ends with `<tag-value>`. Tag filters are case-insensitive.",
								Optional:    true,
							},
							"exact": schema.StringAttribute{
								Description: "A tag and value, of the form `<tag-name>:<tag-value>`. The API will only return DNS records that have a tag named `<tag-name>` whose value is `<tag-value>`. Tag filters are case-insensitive.",
								Optional:    true,
							},
							"present": schema.StringAttribute{
								Description: "Name of a tag which must be present on the DNS record. Tag filters are case-insensitive.",
								Optional:    true,
							},
							"startswith": schema.StringAttribute{
								Description: "A tag and value, of the form `<tag-name>:<tag-value>`. The API will only return DNS records that have a tag named `<tag-name>` whose value starts with `<tag-value>`. Tag filters are case-insensitive.",
								Optional:    true,
							},
						},
					},
					"tag_match": schema.StringAttribute{
						Description: "Whether to match all tag search requirements or at least one (any). If set to `all`, acts like a logical AND between tag filters. If set to `any`, acts like a logical OR instead. Note that the regular `match` parameter is still used to combine the resulting condition with other filters that aren't related to tags. The legacy `tag-match` parameter is an alias for this parameter.\nAvailable values: \"any\", \"all\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("any", "all"),
						},
					},
					"type": schema.StringAttribute{
						Description: "Record type.\nAvailable values: \"A\", \"AAAA\", \"CAA\", \"CERT\", \"CNAME\", \"DNSKEY\", \"DS\", \"HTTPS\", \"LOC\", \"MX\", \"NAPTR\", \"NS\", \"OPENPGPKEY\", \"PTR\", \"SMIMEA\", \"SRV\", \"SSHFP\", \"SVCB\", \"TLSA\", \"TXT\", \"URI\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"A",
								"AAAA",
								"CAA",
								"CERT",
								"CNAME",
								"DNSKEY",
								"DS",
								"HTTPS",
								"LOC",
								"MX",
								"NAPTR",
								"NS",
								"OPENPGPKEY",
								"PTR",
								"SMIMEA",
								"SRV",
								"SSHFP",
								"SVCB",
								"TLSA",
								"TXT",
								"URI",
							),
						},
					},
				},
			},
		},
	}
}

func (d *DNSRecordDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *DNSRecordDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("dns_record_id"), path.MatchRoot("filter")),
	}
}
