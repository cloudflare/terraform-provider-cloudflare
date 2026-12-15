// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package google_tag_gateway

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var _ resource.ResourceWithConfigValidators = (*GoogleTagGatewayResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zaraz Admin",
				"Zaraz Edit",
				"Zaraz Read",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"zone_id": schema.StringAttribute{
				Description:   "Identifier.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"enabled": schema.BoolAttribute{
				Description: "Enables or disables Google Tag Gateway for this zone.",
				Required:    true,
			},
			"endpoint": schema.StringAttribute{
				Description: "Specifies the endpoint path for proxying Google Tag Manager requests. Use an absolute path starting with '/', with no nested paths and alphanumeric characters only (e.g. /metrics).",
				Required:    true,
			},
			"measurement_id": schema.StringAttribute{
				Description: "Specify the Google Tag Manager container or measurement ID (e.g. GTM-XXXXXXX or G-XXXXXXXXXX).",
				Required:    true,
			},
			"forward_client_ip_headers": schema.BoolAttribute{
				Description: "Requests forwarding of client IP-related headers when enabled. Forwarding occurs only when the deployed Google Tag Gateway worker supports this setting; otherwise, the headers are stripped. When disabled, client IP-related headers are stripped. If omitted, the previously stored value is kept; new configurations default to true.",
				Optional:    true,
			},
			"hide_original_ip": schema.BoolAttribute{
				Description:        "Deprecated. This value is stored but has no effect on traffic. Use `forwardClientIpHeaders` to request forwarding of client IP-related headers to Google. Optional in requests: if omitted, the previously stored value is kept. Responses always include it.",
				Optional:           true,
				Computed:           true,
				DeprecationMessage: "This attribute is deprecated.",
				PlanModifiers:      []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"set_up_tag": schema.BoolAttribute{
				Description: "Set up the associated Google Tag on the zone automatically when enabled.",
				Optional:    true,
			},
		},
	}
}

func (r *GoogleTagGatewayResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *GoogleTagGatewayResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
