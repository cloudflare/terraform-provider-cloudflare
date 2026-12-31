package zone_crawler_hints

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reads whether [Crawler Hints](https://developers.cloudflare.com/cache/advanced-configuration/crawler-hints/) " +
			"is on for a zone.\n\n~> This data source uses an API that Cloudflare does not document.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier. Same as the zone ID.",
				Computed:    true,
			},
			"zone_id": schema.StringAttribute{
				Description: "Identifier of the zone.",
				Required:    true,
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether Crawler Hints is on.",
				Computed:    true,
			},
		},
	}
}

func (d *ZoneCrawlerHintsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}
