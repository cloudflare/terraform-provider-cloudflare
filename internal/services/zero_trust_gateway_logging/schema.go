// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_gateway_logging

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var _ resource.ResourceWithConfigValidators = (*ZeroTrustGatewayLoggingResource)(nil)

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
				Description:   "Specify the Cloudflare account identifier.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"account_id": schema.StringAttribute{
				Description:   "Specify the Cloudflare account identifier.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"redact_pii": schema.BoolAttribute{
				Description: "Indicate whether to redact personally identifiable information from activity logging (PII fields include source IP, user email, user ID, device ID, URL, referrer, and user agent).",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"settings_by_rule_type": schema.SingleNestedAttribute{
				Description: "Configure logging settings for each rule type.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[ZeroTrustGatewayLoggingSettingsByRuleTypeModel](ctx),
				Attributes: map[string]schema.Attribute{
					"dns": schema.SingleNestedAttribute{
						Description: "Configure logging settings for DNS firewall.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectType[ZeroTrustGatewayLoggingSettingsByRuleTypeDNSModel](ctx),
						Attributes: map[string]schema.Attribute{
							"log_all": schema.BoolAttribute{
								Description: "Specify whether to log all requests to this service.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
							"log_blocks": schema.BoolAttribute{
								Description: "Specify whether to log only blocking requests to this service.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
						},
						PlanModifiers: []planmodifier.Object{objectplanmodifier.UseNonNullStateForUnknown()},
					},
					"http": schema.SingleNestedAttribute{
						Description: "Configure logging settings for HTTP/HTTPS firewall.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectType[ZeroTrustGatewayLoggingSettingsByRuleTypeHTTPModel](ctx),
						Attributes: map[string]schema.Attribute{
							"log_all": schema.BoolAttribute{
								Description: "Specify whether to log all requests to this service.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
							"log_blocks": schema.BoolAttribute{
								Description: "Specify whether to log only blocking requests to this service.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
						},
						PlanModifiers: []planmodifier.Object{objectplanmodifier.UseNonNullStateForUnknown()},
					},
					"l4": schema.SingleNestedAttribute{
						Description: "Configure logging settings for Network firewall.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectType[ZeroTrustGatewayLoggingSettingsByRuleTypeL4Model](ctx),
						Attributes: map[string]schema.Attribute{
							"log_all": schema.BoolAttribute{
								Description: "Specify whether to log all requests to this service.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
							"log_blocks": schema.BoolAttribute{
								Description: "Specify whether to log only blocking requests to this service.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
						},
						PlanModifiers: []planmodifier.Object{objectplanmodifier.UseNonNullStateForUnknown()},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseNonNullStateForUnknown()},
			},
		},
	}
}

func (r *ZeroTrustGatewayLoggingResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ZeroTrustGatewayLoggingResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
