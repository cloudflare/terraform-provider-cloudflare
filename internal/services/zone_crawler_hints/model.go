package zone_crawler_hints

import "github.com/hashicorp/terraform-plugin-framework/types"

type ZoneCrawlerHintsModel struct {
	ID      types.String `tfsdk:"id" json:"-,computed"`
	ZoneID  types.String `tfsdk:"zone_id" path:"zone_id,required"`
	Enabled types.Bool   `tfsdk:"enabled" json:"enabled,required"`
}
