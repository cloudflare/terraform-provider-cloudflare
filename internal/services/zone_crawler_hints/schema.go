package zone_crawler_hints

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages [Crawler Hints](https://developers.cloudflare.com/cache/advanced-configuration/crawler-hints/) " +
			"for a zone. When enabled, Cloudflare tells search engines that support IndexNow when a page may have changed.\n\n" +
			"~> This resource uses an API that Cloudflare does not document, and that may refuse API tokens for writes. " +
			"If applying fails with an authentication error, configure the provider with `api_key` and `email`, and without an API token. " +
			"Reading and importing work with an API token.\n\n" +
			"~> Destroying this resource only removes it from the Terraform state. To turn Crawler Hints off, " +
			"apply `enabled = false` first.",
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier. Same as the zone ID.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"zone_id": schema.StringAttribute{
				Description:   "Identifier of the zone.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether Crawler Hints is on. It applies to every hostname of the zone.",
				Required:    true,
			},
		},
	}
}

func (r *ZoneCrawlerHintsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}
