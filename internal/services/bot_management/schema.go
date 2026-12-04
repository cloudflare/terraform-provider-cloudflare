// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bot_management

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*BotManagementResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Bot Management Read",
				"Bot Management Write",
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
			"ai_bots_migration_opt_out": schema.BoolAttribute{
				Description: "Temporary migration flag tracking zones opted out of AI bots managed-rule updates.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"ai_bots_protection": schema.StringAttribute{
				Description: "Enable rule to block AI Scrapers and Crawlers.\nAvailable values: \"block\", \"disabled\", \"only_on_ad_pages\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"block",
						"disabled",
						"only_on_ad_pages",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"ai_training": schema.StringAttribute{
				Description: "Configure robots.txt policy for AI model training bots.\nAvailable values: \"disabled\", \"disallow\", \"block\", \"only_on_ad_pages\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"disabled",
						"disallow",
						"block",
						"only_on_ad_pages",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"ai_user": schema.StringAttribute{
				Description: "Configure robots.txt policy for AI assistant and agent bots.\nAvailable values: \"disabled\", \"block\", \"only_on_ad_pages\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"disabled",
						"block",
						"only_on_ad_pages",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"aisearch": schema.StringAttribute{
				Description: "Configure robots.txt policy for AI search bots.\nAvailable values: \"disabled\", \"block\", \"only_on_ad_pages\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"disabled",
						"block",
						"only_on_ad_pages",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"auto_update_model": schema.BoolAttribute{
				Description:   "Automatically update to the newest bot detection models created by Cloudflare as they are released. [Learn more.](https://developers.cloudflare.com/bots/reference/machine-learning-models#model-versions-and-release-notes)",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"bm_cookie_enabled": schema.BoolAttribute{
				Description:   "Indicates that the bot management cookie can be placed on end user devices accessing the site. Defaults to true",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"bot_preference_sync_enabled": schema.BoolAttribute{
				Description:   "Enable Bot Preference Sync for this zone. When enabled, Cloudflare can serve robots.txt content derived from the zone's AI Search, AI User, and AI Training preferences.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"cf_robots_variant": schema.StringAttribute{
				Description: "Specifies the Robots Access Control License variant to use.\nAvailable values: \"off\", \"policy_only\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("off", "policy_only"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"content_bots_protection": schema.StringAttribute{
				Description:   "Enable rule to block content bots. When enabled, blocks automated traffic with low bot scores, excluding safe verified bot categories. Exceptions should be managed via skip rules.\nAvailable values: \"block\", \"disabled\".",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("block", "disabled"),
				},
			},
			"crawler_protection": schema.StringAttribute{
				Description: "Enable rule to punish AI Scrapers and Crawlers via a link maze.\nAvailable values: \"enabled\", \"disabled\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("enabled", "disabled"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"enable_js": schema.BoolAttribute{
				Description:   "Use lightweight, invisible JavaScript detections to improve Bot Management. [Learn more about JavaScript Detections](https://developers.cloudflare.com/bots/reference/javascript-detections/).",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"fight_mode": schema.BoolAttribute{
				Description:   "Whether to enable Bot Fight Mode.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"is_robots_txt_managed": schema.BoolAttribute{
				Description: "Enable cloudflare managed robots.txt. If an existing robots.txt is detected, then managed robots.txt will be prepended to the existing robots.txt.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"jsd_api_results_enabled": schema.BoolAttribute{
				Description:   "Whether to use JavaScript Detection results submitted through the API for this zone.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"optimize_wordpress": schema.BoolAttribute{
				Description:   "Whether to optimize Super Bot Fight Mode protections for Wordpress.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"sbfm_definitely_automated": schema.StringAttribute{
				Description: "Super Bot Fight Mode (SBFM) action to take on definitely automated requests.\nAvailable values: \"allow\", \"block\", \"managed_challenge\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"allow",
						"block",
						"managed_challenge",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"sbfm_likely_automated": schema.StringAttribute{
				Description: "Super Bot Fight Mode (SBFM) action to take on likely automated requests.\nAvailable values: \"allow\", \"block\", \"managed_challenge\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"allow",
						"block",
						"managed_challenge",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"sbfm_static_resource_protection": schema.BoolAttribute{
				Description:   "Super Bot Fight Mode (SBFM) to enable static resource protection.\nEnable if static resources on your application need bot protection.\nNote: Static resource protection can also result in legitimate traffic being blocked.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"sbfm_verified_bots": schema.StringAttribute{
				Description: "Super Bot Fight Mode (SBFM) action to take on verified bots requests.\nAvailable values: \"allow\", \"block\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("allow", "block"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"suppress_session_score": schema.BoolAttribute{
				Description:   "Whether to disable tracking the highest bot score for a session in the Bot Management cookie.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseNonNullStateForUnknown()},
			},
			"ai_agents": schema.SingleNestedAttribute{
				Description: "Configure blocking behavior for supported personal AI agents.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[BotManagementAIAgentsModel](ctx),
				Attributes: map[string]schema.Attribute{
					"anthropic_agent": schema.StringAttribute{
						Description: "Action to apply to one supported personal AI agent.\nAvailable values: \"disabled\", \"block\", \"only_on_ad_pages\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"disabled",
								"block",
								"only_on_ad_pages",
							),
						},
					},
					"google_agent": schema.StringAttribute{
						Description: "Action to apply to one supported personal AI agent.\nAvailable values: \"disabled\", \"block\", \"only_on_ad_pages\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"disabled",
								"block",
								"only_on_ad_pages",
							),
						},
					},
					"instinct": schema.StringAttribute{
						Description: "Action to apply to one supported personal AI agent.\nAvailable values: \"disabled\", \"block\", \"only_on_ad_pages\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"disabled",
								"block",
								"only_on_ad_pages",
							),
						},
					},
					"muse": schema.StringAttribute{
						Description: "Action to apply to one supported personal AI agent.\nAvailable values: \"disabled\", \"block\", \"only_on_ad_pages\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"disabled",
								"block",
								"only_on_ad_pages",
							),
						},
					},
					"openai_agent": schema.StringAttribute{
						Description: "Action to apply to one supported personal AI agent.\nAvailable values: \"disabled\", \"block\", \"only_on_ad_pages\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"disabled",
								"block",
								"only_on_ad_pages",
							),
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseNonNullStateForUnknown()},
			},
			"using_latest_model": schema.BoolAttribute{
				Description: "A read-only field that indicates whether the zone currently is running the latest ML model.",
				Computed:    true,
			},
			"stale_zone_configuration": schema.SingleNestedAttribute{
				Description: "A read-only field that shows which unauthorized settings are currently active on the zone. These settings typically result from upgrades or downgrades.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BotManagementStaleZoneConfigurationModel](ctx),
				Attributes: map[string]schema.Attribute{
					"optimize_wordpress": schema.BoolAttribute{
						Description: "Indicates that the zone's wordpress optimization for SBFM is turned on.",
						Computed:    true,
					},
					"sbfm_definitely_automated": schema.StringAttribute{
						Description: "Indicates that the zone's definitely automated requests are being blocked or challenged.",
						Computed:    true,
					},
					"sbfm_likely_automated": schema.StringAttribute{
						Description: "Indicates that the zone's likely automated requests are being blocked or challenged.",
						Computed:    true,
					},
					"sbfm_static_resource_protection": schema.StringAttribute{
						Description: "Indicates that the zone's static resource protection is turned on.",
						Computed:    true,
					},
					"sbfm_verified_bots": schema.StringAttribute{
						Description: "Indicates that the zone's verified bot requests are being blocked.",
						Computed:    true,
					},
					"suppress_session_score": schema.BoolAttribute{
						Description: "Indicates that the zone's session score tracking is disabled.",
						Computed:    true,
					},
					"fight_mode": schema.BoolAttribute{
						Description: "Indicates that the zone's Bot Fight Mode is turned on.",
						Computed:    true,
					},
				},
			},
		},
	}
}

func (r *BotManagementResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BotManagementResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
