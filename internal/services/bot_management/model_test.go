package bot_management_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/bot_management"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const botManagementResponseFixture = `{
	"success": true,
	"errors": [],
	"messages": [],
	"result": {
		"ai_bots_protection": "disabled",
		"bot_preference_sync_enabled": true,
		"cf_robots_variant": "policy_only",
		"content_bots_protection": "block",
		"enable_js": true,
		"fight_mode": false,
		"is_robots_txt_managed": false,
		"using_latest_model": true
	}
}`

func TestBotManagementToAPIModelBotPreferenceFields(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		model bot_management.BotManagementModel
		want  map[string]any
	}{
		"set": {
			model: bot_management.BotManagementModel{
				BotPreferenceSyncEnabled: types.BoolValue(true),
				CfRobotsVariant:          types.StringValue("policy_only"),
				ContentBotsProtection:    types.StringValue("block"),
			},
			want: map[string]any{
				"bot_preference_sync_enabled": true,
				"cf_robots_variant":           "policy_only",
				"content_bots_protection":     "block",
			},
		},
		"false is sent": {
			model: bot_management.BotManagementModel{
				BotPreferenceSyncEnabled: types.BoolValue(false),
				CfRobotsVariant:          types.StringNull(),
				ContentBotsProtection:    types.StringNull(),
			},
			want: map[string]any{"bot_preference_sync_enabled": false},
		},
		"null": {
			model: bot_management.BotManagementModel{
				BotPreferenceSyncEnabled: types.BoolNull(),
				CfRobotsVariant:          types.StringNull(),
				ContentBotsProtection:    types.StringNull(),
			},
			want: map[string]any{},
		},
		"unknown": {
			model: bot_management.BotManagementModel{
				BotPreferenceSyncEnabled: types.BoolUnknown(),
				CfRobotsVariant:          types.StringUnknown(),
				ContentBotsProtection:    types.StringUnknown(),
			},
			want: map[string]any{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			bytes, err := json.Marshal(tc.model.ToAPIModel())
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]any
			if err := json.Unmarshal(bytes, &body); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"bot_preference_sync_enabled", "cf_robots_variant", "content_bots_protection"} {
				want, wantPresent := tc.want[key]
				got, present := body[key]
				if present != wantPresent || got != want {
					t.Errorf("%s = %v (present %t), want %v (present %t); body %s", key, got, present, want, wantPresent, bytes)
				}
			}
		})
	}
}

func TestBotManagementUpdateFromAPIModelBotPreferenceFields(t *testing.T) {
	t.Parallel()

	var env bot_management.BotManagementResultEnvelope
	if err := json.Unmarshal([]byte(botManagementResponseFixture), &env); err != nil {
		t.Fatal(err)
	}

	model := bot_management.BotManagementModel{
		BotPreferenceSyncEnabled: types.BoolUnknown(),
		CfRobotsVariant:          types.StringUnknown(),
		ContentBotsProtection:    types.StringUnknown(),
	}
	model.UpdateFromAPIModel(env.Result)

	if got := model.BotPreferenceSyncEnabled; !got.Equal(types.BoolValue(true)) {
		t.Errorf("bot_preference_sync_enabled = %v, want true", got)
	}
	if got := model.CfRobotsVariant; !got.Equal(types.StringValue("policy_only")) {
		t.Errorf("cf_robots_variant = %v, want policy_only", got)
	}
	if got := model.ContentBotsProtection; !got.Equal(types.StringValue("block")) {
		t.Errorf("content_bots_protection = %v, want block", got)
	}
}

// Read fills bot_preference_sync_enabled from the API, so it must be Computed
// or leaving it unset would plan a change back to null on every run.
func TestBotManagementBotPreferenceSyncEnabledIsComputedOptional(t *testing.T) {
	t.Parallel()

	attr, ok := bot_management.ResourceSchema(context.Background()).Attributes["bot_preference_sync_enabled"].(schema.BoolAttribute)
	if !ok {
		t.Fatal("bot_preference_sync_enabled is not a BoolAttribute")
	}
	if !attr.Optional || !attr.Computed {
		t.Errorf("bot_preference_sync_enabled Optional = %t, Computed = %t, want both", attr.Optional, attr.Computed)
	}
	if len(attr.PlanModifiers) == 0 {
		t.Error("bot_preference_sync_enabled has no plan modifier to keep state for unknown")
	}
}
