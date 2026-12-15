// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_gateway_profile

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*ZeroTrustGatewayProfilesDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zero Trust Read",
				"Zero Trust Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Specify the Cloudflare account identifier.",
				Required:    true,
			},
			"direction": schema.StringAttribute{
				Description: "Sort direction. Applies to the field named in `order_by`; when `order_by`\nis omitted it applies to the default `name` ordering. When `direction` is\nomitted the default is field-specific: `created_at` and `updated_at`\ndefault to descending (newest first); `name` defaults to ascending.\n  * `asc` — ascending.\n  * `desc` — descending.\nAvailable values: \"asc\", \"desc\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("asc", "desc"),
				},
			},
			"order_by": schema.StringAttribute{
				Description: "Field to sort the returned profiles by. When omitted, results are ordered by\n`name` in ascending order. Supported values:\n  * `name` — sort alphabetically by profile name.\n  * `created_at` — sort by creation time; defaults to descending unless `direction` is set.\n  * `updated_at` — sort by last-modified time; defaults to descending unless `direction` is set.\nAvailable values: \"name\", \"created_at\", \"updated_at\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"name",
						"created_at",
						"updated_at",
					),
				},
			},
			"search": schema.StringAttribute{
				Description: "Case-insensitive substring match on the profile name or description. When\ncombined with `filter`, both must match (logical AND).\n\nThe search value may be at most **1024 bytes**; exceeding this limit returns `400`.",
				Optional:    true,
			},
			"filter": schema.ListAttribute{
				Description: "Filter the returned profiles by one or more `field:value` pairs.\nRepeat the parameter to apply multiple filters; they are combined with\nlogical AND (a profile must satisfy every filter to be returned).\n\nSupported fields and their matching behaviour:\n  * `name` — case-insensitive substring match on the profile name.\n  * `id` — substring match on the profile ID (UUID), with or without dashes.\n  * `section` — exact match on the profile section. The value must be one of\n    `traffic`, `identity`, or `device_posture`; any other value returns `400`.\n  * `expression` — case-insensitive substring match on the profile expression.\n\nEach entry must match one of the per-field patterns below: the field must be\none of `name`, `id`, `section`, or `expression`; all accept a free-form value\n(`section` values are validated server-side against the known sections).\n\nLimits: each filter value may be at most **1024 bytes**, and at most **32**\nfilter clauses may be supplied per request. Exceeding either limit returns `400`.",
				Optional:    true,
				ElementType: types.StringType,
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
				CustomType:  customfield.NewNestedObjectListType[ZeroTrustGatewayProfilesResultDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The server-generated identifier of the profile.",
							Computed:    true,
						},
						"compatible_filters": schema.ListAttribute{
							Description: "The filters the profile is compatible with, derived from the expression.",
							Computed:    true,
							Validators: []validator.List{
								listvalidator.ValueStringsAre(
									stringvalidator.OneOfCaseInsensitive(
										"http",
										"dns",
										"dns_resolver",
										"l4",
										"egress",
									),
								),
							},
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"created_at": schema.StringAttribute{
							Description: "The date and time the profile was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"description": schema.StringAttribute{
							Description: "A description of the profile. Defaults to an empty string when omitted on create or update.",
							Computed:    true,
						},
						"expression": schema.StringAttribute{
							Description: "A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters\nconsume more than one byte; the API enforces this byte limit.\nAll selectors must belong to a single section (traffic, identity, or\ndevice posture), and the expression must be compatible with at least\none Gateway filter.\nProfiles cannot reference other profiles using expand().",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Profile name, unique within the account ignoring case. Must be between\n1 and 200 UTF-8 bytes. Multibyte characters consume more than one byte;\nthe API enforces this byte limit.",
							Computed:    true,
						},
						"section": schema.StringAttribute{
							Description: "The section the profile's expression selects, derived from the expression.\nAvailable values: \"traffic\", \"identity\", \"device_posture\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"traffic",
									"identity",
									"device_posture",
								),
							},
						},
						"updated_at": schema.StringAttribute{
							Description: "The date and time the profile was last updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"referencing_count": schema.SingleNestedAttribute{
							Description: "A count of all rules that reference the profile, including rules the caller cannot read. Omitted when no rules reference the profile, and on create.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[ZeroTrustGatewayProfilesReferencingCountDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"rules": schema.Int64Attribute{
									Description: "The number of Secure Web Gateway rules that reference the profile.",
									Computed:    true,
									Validators: []validator.Int64{
										int64validator.AtLeast(0),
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

func (d *ZeroTrustGatewayProfilesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *ZeroTrustGatewayProfilesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
