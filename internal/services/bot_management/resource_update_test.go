package bot_management_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/bot_management"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const testBotManagementZoneID = "023e105f4ecef8ad9ca31a8372d0c353"

func botManagementState(t *testing.T, ctx context.Context, model bot_management.BotManagementModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: bot_management.ResourceSchema(ctx)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags)
	}
	return state
}

// The API can leave a field out of the PUT response. Update must keep the
// value it planned and sent, not revert it to the prior state.
func TestBotManagementUpdateKeepsPlannedValueTheAPIOmits(t *testing.T) {
	ctx := context.Background()

	priorModel := bot_management.BotManagementModel{
		ID:                       types.StringValue(testBotManagementZoneID),
		ZoneID:                   types.StringValue(testBotManagementZoneID),
		AIBotsMigrationOptOut:    types.BoolValue(false),
		BotPreferenceSyncEnabled: types.BoolValue(false),
		CfRobotsVariant:          types.StringNull(),
		IsRobotsTXTManaged:       types.BoolValue(false),
		UsingLatestModel:         types.BoolValue(true),
		StaleZoneConfiguration:   customfield.NullObject[bot_management.BotManagementStaleZoneConfigurationModel](ctx),
	}
	planModel := priorModel
	planModel.BotPreferenceSyncEnabled = types.BoolValue(true)
	planModel.CfRobotsVariant = types.StringValue("policy_only")

	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Errorf("failed to decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
			"result": map[string]any{
				"ai_bots_migration_opt_out":   false,
				"bot_preference_sync_enabled": true,
				"is_robots_txt_managed":       false,
				"using_latest_model":          true,
			},
		}); err != nil {
			t.Errorf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	r, ok := bot_management.NewResource().(*bot_management.BotManagementResource)
	if !ok {
		t.Fatal("NewResource did not return *bot_management.BotManagementResource")
	}
	configureResp := &resource.ConfigureResponse{}
	r.Configure(ctx, resource.ConfigureRequest{
		ProviderData: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token")),
	}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatal(configureResp.Diagnostics)
	}

	state := botManagementState(t, ctx, priorModel)
	planState := botManagementState(t, ctx, planModel)
	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{
		Config: tfsdk.Config{Schema: planState.Schema, Raw: planState.Raw},
		Plan:   tfsdk.Plan{Schema: planState.Schema, Raw: planState.Raw},
		State:  state,
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	if body["cf_robots_variant"] != "policy_only" || body["bot_preference_sync_enabled"] != true {
		t.Errorf("request body = %v, want cf_robots_variant and bot_preference_sync_enabled", body)
	}

	var got bot_management.BotManagementModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if !got.CfRobotsVariant.Equal(types.StringValue("policy_only")) {
		t.Errorf("cf_robots_variant = %v, want the planned policy_only", got.CfRobotsVariant)
	}
	if !got.BotPreferenceSyncEnabled.Equal(types.BoolValue(true)) {
		t.Errorf("bot_preference_sync_enabled = %v, want true", got.BotPreferenceSyncEnabled)
	}
}
