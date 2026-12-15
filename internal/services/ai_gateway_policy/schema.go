// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway_policy

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*AIGatewayPolicyResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"AI Gateway Metadata Read",
				"AI Gateway Read",
				"AI Gateway Write",
				"AI Search Index Engine",
				"Auto Rag Write Run Engine",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The policy ID.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"account_id": schema.StringAttribute{
				Description:   "The account ID.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"gateway_id": schema.StringAttribute{
				Description:   "The gateway ID.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"actor": schema.StringAttribute{
				Description: "Who the policy applies to: a template whose `{…}` parts are CEL, such as `{cf.user.email}`. Each value gets its own spend limit.",
				Required:    true,
			},
			"condition": schema.StringAttribute{
				Description: "A CEL expression over `cf` and `metadata`; the policy applies when it is true.",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "A label for the policy.",
				Required:    true,
			},
			"action": schema.SingleNestedAttribute{
				Description: "What the policy does to matching requests.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Description: "For `type: no-limit`: Allow matching requests with no limit.\n\nFor `type: block`: Block matching requests.\n\nFor `type: limit`: Limit spend over a time window or a calendar period.\nAvailable values: \"no-limit\", \"block\", \"limit\".",
						Required:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"no-limit",
								"block",
								"limit",
							),
						},
					},
					"except": schema.BoolAttribute{
						Description: "For `type: block`: When true, block requests that do not match `resource` instead.",
						Optional:    true,
					},
					"amount": schema.Float64Attribute{
						Description: "For `type: limit`: The spend limit in USD.",
						Optional:    true,
						Validators: []validator.Float64{
							float64validator.AtLeast(0),
						},
					},
					"technique": schema.StringAttribute{
						Description: "For `type: limit`: How the limit resets: `sliding` covers the last `window` seconds, `fixed` resets every `window` seconds, and `named-interval` resets at the start of each `period`.\nAvailable values: \"fixed\", \"sliding\", \"named-interval\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"fixed",
								"sliding",
								"named-interval",
							),
						},
					},
					"alerts": schema.ListNestedAttribute{
						Description: "For `type: limit`: Up to 5 alerts. Only for `named-interval`.",
						Optional:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"percentage": schema.Int64Attribute{
									Description: "The share of the limit, in whole percent, at which to alert.",
									Required:    true,
									Validators: []validator.Int64{
										int64validator.Between(1, 100),
									},
								},
							},
						},
					},
					"period": schema.StringAttribute{
						Description: "For `type: limit`: A UTC calendar period. Required for `named-interval`, and only for it.\nAvailable values: \"monthly\", \"weekly\", \"daily\", \"hourly\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"monthly",
								"weekly",
								"daily",
								"hourly",
							),
						},
					},
					"window": schema.Int64Attribute{
						Description: "For `type: limit`: The window length in seconds. Required for `fixed` and `sliding`, and only for them.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
				},
			},
			"resource": schema.SingleNestedAttribute{
				Description: "The requests the policy applies to. Omit both fields to match every request.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"models": schema.ListAttribute{
						Description: "The models to match. Omit to match every model.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"providers": schema.ListAttribute{
						Description: "The providers to match. Omit to match every provider. With `models`, list exactly one.",
						Optional:    true,
						ElementType: types.StringType,
					},
				},
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether the policy applies to requests. Defaults to true.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(true),
			},
			"created_at": schema.StringAttribute{
				Description:   "When the policy was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"modified_at": schema.StringAttribute{
				Description: "When the policy was last changed.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
		},
	}
}

func (r *AIGatewayPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *AIGatewayPolicyResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
