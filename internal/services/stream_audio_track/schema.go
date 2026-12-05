// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package stream_audio_track

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*StreamAudioTrackResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"AI Search Index Engine",
				"Stream Metadata Read",
				"Stream Read",
				"Stream Write",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description:   "The account identifier tag.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"identifier": schema.StringAttribute{
				Description:   "A Cloudflare-generated unique identifier for a media item.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"audio_identifier": schema.StringAttribute{
				Description:   "The unique identifier for an additional audio track.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"label": schema.StringAttribute{
				Description: "A string to uniquely identify the track amongst other audio track labels for the specified video.",
				Optional:    true,
			},
			"default": schema.BoolAttribute{
				Description: "Denotes whether the audio track will be played by default in a player.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"status": schema.StringAttribute{
				Description: "Specifies the processing status of the video.\nAvailable values: \"queued\", \"ready\", \"error\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"queued",
						"ready",
						"error",
					),
				},
			},
			"uid": schema.StringAttribute{
				Description: "A Cloudflare-generated unique identifier for a media item.",
				Computed:    true,
			},
			"audio": schema.ListNestedAttribute{
				Description: "Array of audio tracks for the video.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[StreamAudioTrackAudioModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"default": schema.BoolAttribute{
							Description: "Denotes whether the audio track will be played by default in a player.",
							Computed:    true,
							Default:     booldefault.StaticBool(false),
						},
						"label": schema.StringAttribute{
							Description: "A string to uniquely identify the track amongst other audio track labels for the specified video.",
							Computed:    true,
						},
						"status": schema.StringAttribute{
							Description: "Specifies the processing status of the video.\nAvailable values: \"queued\", \"ready\", \"error\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"queued",
									"ready",
									"error",
								),
							},
						},
						"uid": schema.StringAttribute{
							Description: "A Cloudflare-generated unique identifier for a media item.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (r *StreamAudioTrackResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *StreamAudioTrackResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
