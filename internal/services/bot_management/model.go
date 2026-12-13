// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bot_management

import (
	"context"
	"fmt"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BotManagementResultEnvelope struct {
	Result BotManagementAPIModel `json:"result"`
}

// BotManagementAPIModel represents the API response/request model with pointers for problematic boolean fields
type BotManagementAPIModel struct {
	AIBotsMigrationOptOut        *bool                                        `json:"ai_bots_migration_opt_out,omitempty"`
	AIBotsProtection             *string                                      `json:"ai_bots_protection,omitempty"`
	AISearch                     *string                                      `json:"ai_search,omitempty"`
	AITraining                   *string                                      `json:"ai_training,omitempty"`
	AIUser                       *string                                      `json:"ai_user,omitempty"`
	AutoUpdateModel              *bool                                        `json:"auto_update_model,omitempty"`
	BmCookieEnabled              *bool                                        `json:"bm_cookie_enabled,omitempty"`
	BotPreferenceSyncEnabled     *bool                                        `json:"bot_preference_sync_enabled,omitempty"`
	CfRobotsVariant              *string                                      `json:"cf_robots_variant,omitempty"`
	ContentBotsProtection        *string                                      `json:"content_bots_protection,omitempty"`
	CrawlerProtection            *string                                      `json:"crawler_protection,omitempty"`
	EnableJS                     *bool                                        `json:"enable_js,omitempty"`
	FightMode                    *bool                                        `json:"fight_mode,omitempty"`
	IsRobotsTXTManaged           *bool                                        `json:"is_robots_txt_managed,omitempty"`
	JsdAPIResultsEnabled         *bool                                        `json:"jsd_api_results_enabled,omitempty"`
	OptimizeWordpress            *bool                                        `json:"optimize_wordpress,omitempty"`
	SBFMDefinitelyAutomated      *string                                      `json:"sbfm_definitely_automated,omitempty"`
	SBFMLikelyAutomated          *string                                      `json:"sbfm_likely_automated,omitempty"`
	SBFMStaticResourceProtection *bool                                        `json:"sbfm_static_resource_protection,omitempty"`
	SBFMVerifiedBots             *string                                      `json:"sbfm_verified_bots,omitempty"`
	SuppressSessionScore         *bool                                        `json:"suppress_session_score,omitempty"`
	UsingLatestModel             *bool                                        `json:"using_latest_model,omitempty"`
	StaleZoneConfiguration       *BotManagementStaleZoneConfigurationAPIModel `json:"stale_zone_configuration,omitempty"`
	AIAgents                     *BotManagementAIAgentsAPIModel               `json:"ai_agents,omitempty"`
}

type BotManagementAIAgentsAPIModel struct {
	AnthropicAgent *string `json:"anthropic_agent,omitempty"`
	GoogleAgent    *string `json:"google_agent,omitempty"`
	Instinct       *string `json:"instinct,omitempty"`
	Muse           *string `json:"muse,omitempty"`
	OpenAIAgent    *string `json:"openai_agent,omitempty"`
}

type BotManagementStaleZoneConfigurationAPIModel struct {
	OptimizeWordpress            *bool   `json:"optimize_wordpress,omitempty"`
	SBFMDefinitelyAutomated      *string `json:"sbfm_definitely_automated,omitempty"`
	SBFMLikelyAutomated          *string `json:"sbfm_likely_automated,omitempty"`
	SBFMStaticResourceProtection *bool   `json:"sbfm_static_resource_protection,omitempty"`
	SBFMVerifiedBots             *string `json:"sbfm_verified_bots,omitempty"`
	SuppressSessionScore         *bool   `json:"suppress_session_score,omitempty"`
	FightMode                    *bool   `json:"fight_mode,omitempty"`
}

// BotManagementModel represents the Terraform state model
type BotManagementModel struct {
	ID                           types.String                                                       `tfsdk:"id" json:"-,computed"`
	ZoneID                       types.String                                                       `tfsdk:"zone_id" path:"zone_id,required"`
	AIBotsMigrationOptOut        types.Bool                                                         `tfsdk:"ai_bots_migration_opt_out" json:"ai_bots_migration_opt_out,computed_optional"`
	AIBotsProtection             types.String                                                       `tfsdk:"ai_bots_protection" json:"ai_bots_protection,computed_optional"`
	AITraining                   types.String                                                       `tfsdk:"ai_training" json:"ai_training,computed_optional"`
	AIUser                       types.String                                                       `tfsdk:"ai_user" json:"ai_user,computed_optional"`
	AISearch                     types.String                                                       `tfsdk:"aisearch" json:"ai_search,computed_optional"`
	AutoUpdateModel              types.Bool                                                         `tfsdk:"auto_update_model" json:"auto_update_model,computed_optional"`
	BmCookieEnabled              types.Bool                                                         `tfsdk:"bm_cookie_enabled" json:"bm_cookie_enabled,computed_optional"`
	BotPreferenceSyncEnabled     types.Bool                                                         `tfsdk:"bot_preference_sync_enabled" json:"bot_preference_sync_enabled,computed_optional"`
	CfRobotsVariant              types.String                                                       `tfsdk:"cf_robots_variant" json:"cf_robots_variant,computed_optional"`
	ContentBotsProtection        types.String                                                       `tfsdk:"content_bots_protection" json:"content_bots_protection,computed_optional"`
	CrawlerProtection            types.String                                                       `tfsdk:"crawler_protection" json:"crawler_protection,computed_optional"`
	EnableJS                     types.Bool                                                         `tfsdk:"enable_js" json:"enable_js,computed_optional"`
	FightMode                    types.Bool                                                         `tfsdk:"fight_mode" json:"fight_mode,computed_optional"`
	IsRobotsTXTManaged           types.Bool                                                         `tfsdk:"is_robots_txt_managed" json:"is_robots_txt_managed,computed_optional"`
	JsdAPIResultsEnabled         types.Bool                                                         `tfsdk:"jsd_api_results_enabled" json:"jsd_api_results_enabled,computed_optional"`
	OptimizeWordpress            types.Bool                                                         `tfsdk:"optimize_wordpress" json:"optimize_wordpress,computed_optional"`
	SBFMDefinitelyAutomated      types.String                                                       `tfsdk:"sbfm_definitely_automated" json:"sbfm_definitely_automated,computed_optional"`
	SBFMLikelyAutomated          types.String                                                       `tfsdk:"sbfm_likely_automated" json:"sbfm_likely_automated,computed_optional"`
	SBFMStaticResourceProtection types.Bool                                                         `tfsdk:"sbfm_static_resource_protection" json:"sbfm_static_resource_protection,computed_optional"`
	SBFMVerifiedBots             types.String                                                       `tfsdk:"sbfm_verified_bots" json:"sbfm_verified_bots,computed_optional"`
	SuppressSessionScore         types.Bool                                                         `tfsdk:"suppress_session_score" json:"suppress_session_score,computed_optional"`
	AIAgents                     customfield.NestedObject[BotManagementAIAgentsModel]               `tfsdk:"ai_agents" json:"ai_agents,computed_optional"`
	UsingLatestModel             types.Bool                                                         `tfsdk:"using_latest_model" json:"using_latest_model,computed"`
	StaleZoneConfiguration       customfield.NestedObject[BotManagementStaleZoneConfigurationModel] `tfsdk:"stale_zone_configuration" json:"stale_zone_configuration,computed"`
}

// Helper functions for ToAPIModel conversion
func setBoolField(field types.Bool, target **bool) {
	if !field.IsNull() && !field.IsUnknown() {
		val := field.ValueBool()
		*target = &val
	}
}

func setStringField(field types.String, target **string) {
	if !field.IsNull() && !field.IsUnknown() {
		val := field.ValueString()
		*target = &val
	}
}

// ToAPIModel converts the Terraform state model to the API model for requests
func (m BotManagementModel) ToAPIModel() BotManagementAPIModel {
	api := BotManagementAPIModel{}

	// Convert boolean fields to pointers
	setBoolField(m.AIBotsMigrationOptOut, &api.AIBotsMigrationOptOut)
	setBoolField(m.AutoUpdateModel, &api.AutoUpdateModel)
	setBoolField(m.BmCookieEnabled, &api.BmCookieEnabled)
	setBoolField(m.BotPreferenceSyncEnabled, &api.BotPreferenceSyncEnabled)
	setBoolField(m.EnableJS, &api.EnableJS)
	setBoolField(m.FightMode, &api.FightMode)
	setBoolField(m.IsRobotsTXTManaged, &api.IsRobotsTXTManaged)
	setBoolField(m.JsdAPIResultsEnabled, &api.JsdAPIResultsEnabled)
	setBoolField(m.OptimizeWordpress, &api.OptimizeWordpress)
	setBoolField(m.SBFMStaticResourceProtection, &api.SBFMStaticResourceProtection)
	setBoolField(m.SuppressSessionScore, &api.SuppressSessionScore)
	setBoolField(m.UsingLatestModel, &api.UsingLatestModel)

	// Convert string fields to pointers
	setStringField(m.AIBotsProtection, &api.AIBotsProtection)
	setStringField(m.AITraining, &api.AITraining)
	setStringField(m.AIUser, &api.AIUser)
	setStringField(m.AISearch, &api.AISearch)
	setStringField(m.CfRobotsVariant, &api.CfRobotsVariant)
	setStringField(m.ContentBotsProtection, &api.ContentBotsProtection)
	setStringField(m.CrawlerProtection, &api.CrawlerProtection)
	setStringField(m.SBFMDefinitelyAutomated, &api.SBFMDefinitelyAutomated)
	setStringField(m.SBFMLikelyAutomated, &api.SBFMLikelyAutomated)
	setStringField(m.SBFMVerifiedBots, &api.SBFMVerifiedBots)

	// Convert nested ai_agents configuration (send path; mirror of updateAIAgents).
	// Without this a configured ai_agents block is never marshaled into the request
	// body, so the API never receives it (APIX-1853).
	if !m.AIAgents.IsNull() && !m.AIAgents.IsUnknown() {
		if aiAgents, diags := m.AIAgents.Value(context.TODO()); !diags.HasError() && aiAgents != nil {
			api.AIAgents = &BotManagementAIAgentsAPIModel{}
			setStringField(aiAgents.AnthropicAgent, &api.AIAgents.AnthropicAgent)
			setStringField(aiAgents.GoogleAgent, &api.AIAgents.GoogleAgent)
			setStringField(aiAgents.Instinct, &api.AIAgents.Instinct)
			setStringField(aiAgents.Muse, &api.AIAgents.Muse)
			setStringField(aiAgents.OpenAIAgent, &api.AIAgents.OpenAIAgent)
		}
	}

	return api
}

// Helper functions to reduce repetition
func updateBoolField(field *types.Bool, apiValue *bool) {
	if apiValue != nil {
		*field = types.BoolValue(*apiValue)
	} else if field.IsUnknown() {
		*field = types.BoolNull()
	}
}

func updateStringField(field *types.String, apiValue *string) {
	if apiValue != nil {
		*field = types.StringValue(*apiValue)
	} else if field.IsUnknown() {
		*field = types.StringNull()
	}
}

// Helper function for boolean-to-string conversion in nested config
func updateBoolToStringField(field *types.String, apiValue *bool) {
	if apiValue != nil {
		*field = types.StringValue(fmt.Sprintf("%t", *apiValue))
	} else if field.IsUnknown() {
		*field = types.StringNull()
	}
}

// Helper function to update nested stale zone configuration
func updateStaleZoneConfig(staleConfig *BotManagementStaleZoneConfigurationModel, api *BotManagementStaleZoneConfigurationAPIModel) {
	if api == nil {
		return
	}

	// Boolean fields
	updateBoolField(&staleConfig.OptimizeWordpress, api.OptimizeWordpress)
	updateBoolField(&staleConfig.SuppressSessionScore, api.SuppressSessionScore)
	updateBoolField(&staleConfig.FightMode, api.FightMode)

	// String fields
	updateStringField(&staleConfig.SBFMDefinitelyAutomated, api.SBFMDefinitelyAutomated)
	updateStringField(&staleConfig.SBFMLikelyAutomated, api.SBFMLikelyAutomated)
	updateStringField(&staleConfig.SBFMVerifiedBots, api.SBFMVerifiedBots)

	// Boolean-to-string conversion for SBFMStaticResourceProtection
	updateBoolToStringField(&staleConfig.SBFMStaticResourceProtection, api.SBFMStaticResourceProtection)
}

func updateAIAgents(aiAgents *BotManagementAIAgentsModel, api *BotManagementAIAgentsAPIModel) {
	if api == nil {
		return
	}

	updateStringField(&aiAgents.AnthropicAgent, api.AnthropicAgent)
	updateStringField(&aiAgents.GoogleAgent, api.GoogleAgent)
	updateStringField(&aiAgents.Instinct, api.Instinct)
	updateStringField(&aiAgents.Muse, api.Muse)
	updateStringField(&aiAgents.OpenAIAgent, api.OpenAIAgent)
}

// UpdateFromAPIModel updates the Terraform state model from API response, preserving existing values for missing fields
func (m *BotManagementModel) UpdateFromAPIModel(api BotManagementAPIModel) {
	// Update boolean fields
	updateBoolField(&m.AIBotsMigrationOptOut, api.AIBotsMigrationOptOut)
	updateBoolField(&m.AutoUpdateModel, api.AutoUpdateModel)
	updateBoolField(&m.BmCookieEnabled, api.BmCookieEnabled)
	updateBoolField(&m.BotPreferenceSyncEnabled, api.BotPreferenceSyncEnabled)
	updateBoolField(&m.EnableJS, api.EnableJS)
	updateBoolField(&m.FightMode, api.FightMode)
	updateBoolField(&m.IsRobotsTXTManaged, api.IsRobotsTXTManaged)
	updateBoolField(&m.JsdAPIResultsEnabled, api.JsdAPIResultsEnabled)
	updateBoolField(&m.OptimizeWordpress, api.OptimizeWordpress)
	updateBoolField(&m.SBFMStaticResourceProtection, api.SBFMStaticResourceProtection)
	updateBoolField(&m.SuppressSessionScore, api.SuppressSessionScore)
	updateBoolField(&m.UsingLatestModel, api.UsingLatestModel)

	// Update string fields
	updateStringField(&m.AIBotsProtection, api.AIBotsProtection)
	updateStringField(&m.AITraining, api.AITraining)
	updateStringField(&m.AIUser, api.AIUser)
	updateStringField(&m.AISearch, api.AISearch)
	updateStringField(&m.CfRobotsVariant, api.CfRobotsVariant)
	updateStringField(&m.ContentBotsProtection, api.ContentBotsProtection)
	updateStringField(&m.CrawlerProtection, api.CrawlerProtection)
	updateStringField(&m.SBFMDefinitelyAutomated, api.SBFMDefinitelyAutomated)
	updateStringField(&m.SBFMLikelyAutomated, api.SBFMLikelyAutomated)
	updateStringField(&m.SBFMVerifiedBots, api.SBFMVerifiedBots)

	// Handle nested stale zone configuration
	if api.StaleZoneConfiguration != nil {
		// Convert nested API model to state model using helper function
		staleConfig := BotManagementStaleZoneConfigurationModel{}
		updateStaleZoneConfig(&staleConfig, api.StaleZoneConfiguration)

		nestedObj, _ := customfield.NewObject[BotManagementStaleZoneConfigurationModel](context.TODO(), &staleConfig)
		m.StaleZoneConfiguration = nestedObj
	} else if m.StaleZoneConfiguration.IsUnknown() {
		m.StaleZoneConfiguration = customfield.NullObject[BotManagementStaleZoneConfigurationModel](context.TODO())
	}

	// Handle nested ai_agents configuration
	if api.AIAgents != nil {
		aiAgents := BotManagementAIAgentsModel{}
		updateAIAgents(&aiAgents, api.AIAgents)

		nestedObj, _ := customfield.NewObject[BotManagementAIAgentsModel](context.TODO(), &aiAgents)
		m.AIAgents = nestedObj
	} else if m.AIAgents.IsUnknown() {
		m.AIAgents = customfield.NullObject[BotManagementAIAgentsModel](context.TODO())
	}
}

type BotManagementAIAgentsModel struct {
	AnthropicAgent types.String `tfsdk:"anthropic_agent" json:"anthropic_agent,computed_optional"`
	GoogleAgent    types.String `tfsdk:"google_agent" json:"google_agent,computed_optional"`
	Instinct       types.String `tfsdk:"instinct" json:"instinct,computed_optional"`
	Muse           types.String `tfsdk:"muse" json:"muse,computed_optional"`
	OpenAIAgent    types.String `tfsdk:"openai_agent" json:"openai_agent,computed_optional"`
}

type BotManagementStaleZoneConfigurationModel struct {
	OptimizeWordpress            types.Bool   `tfsdk:"optimize_wordpress"`
	SBFMDefinitelyAutomated      types.String `tfsdk:"sbfm_definitely_automated"`
	SBFMLikelyAutomated          types.String `tfsdk:"sbfm_likely_automated"`
	SBFMStaticResourceProtection types.String `tfsdk:"sbfm_static_resource_protection"`
	SBFMVerifiedBots             types.String `tfsdk:"sbfm_verified_bots"`
	SuppressSessionScore         types.Bool   `tfsdk:"suppress_session_score"`
	FightMode                    types.Bool   `tfsdk:"fight_mode"`
}
