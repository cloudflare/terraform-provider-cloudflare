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
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*ZeroTrustGatewayProfileResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zero Trust Read",
				"Zero Trust Write",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The server-generated identifier of the profile.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"account_id": schema.StringAttribute{
				Description:   "Specify the Cloudflare account identifier.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"expression": schema.StringAttribute{
				Description: "A wirefilter expression of 1 to 4096 UTF-8 bytes. Multibyte characters\nconsume more than one byte; the API enforces this byte limit.\nAll selectors must belong to a single section (traffic, identity, or\ndevice posture), and the expression must be compatible with at least\none Gateway filter.\nProfiles cannot reference other profiles using expand().",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "Profile name, unique within the account ignoring case. Must be between\n1 and 200 UTF-8 bytes. Multibyte characters consume more than one byte;\nthe API enforces this byte limit.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "A description of the profile. Defaults to an empty string when omitted on create or update.",
				Computed:    true,
				Optional:    true,
				Default:     stringdefault.StaticString(""),
			},
			"created_at": schema.StringAttribute{
				Description:   "The date and time the profile was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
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
			"referencing_count": schema.SingleNestedAttribute{
				Description: "A count of all rules that reference the profile, including rules the caller cannot read. Omitted when no rules reference the profile, and on create.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[ZeroTrustGatewayProfileReferencingCountModel](ctx),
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
	}
}

func (r *ZeroTrustGatewayProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ZeroTrustGatewayProfileResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
