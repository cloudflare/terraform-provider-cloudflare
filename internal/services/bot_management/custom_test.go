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

// botManagementAPI stands in for PUT /zones/{zone_id}/bot_management. zone
// holds the stored settings. Like the real API, any ai_training in the body
// switches the zone to per-category AI crawler policies and resets
// ai_bots_protection to "disabled", and a stored ai_training of "disabled" is
// reported as "disallow" while ai_bots_protection is "block" or
// "only_on_ad_pages".
func botManagementAPI(t *testing.T, zone map[string]any, body *map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPut || req.URL.Path != "/zones/"+testBotManagementZoneID+"/bot_management" {
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
		}
		*body = map[string]any{}
		if err := json.NewDecoder(req.Body).Decode(body); err != nil {
			t.Errorf("failed to decode request: %v", err)
		}
		for key, value := range *body {
			zone[key] = value
		}
		if _, ok := (*body)["ai_training"]; ok {
			zone["ai_bots_protection"] = "disabled"
		}
		result := map[string]any{}
		for key, value := range zone {
			result[key] = value
		}
		if zone["ai_training"] == "disabled" && (zone["ai_bots_protection"] == "block" || zone["ai_bots_protection"] == "only_on_ad_pages") {
			result["ai_training"] = "disallow"
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
			"result":   result,
		}); err != nil {
			t.Errorf("failed to encode response: %v", err)
		}
	}))
}

func TestBotManagementUpdateSendsAICrawlerPoliciesOnlyWhenConfigured(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		configure func(*bot_management.BotManagementModel)
		wantSent  map[string]string
		wantAIBP  string
	}{
		"none configured": {
			configure: func(*bot_management.BotManagementModel) {},
			wantSent:  map[string]string{},
			wantAIBP:  "block",
		},
		"ai_user and aisearch configured": {
			configure: func(m *bot_management.BotManagementModel) {
				m.AIUser = types.StringValue("block")
				m.AISearch = types.StringValue("disabled")
			},
			wantSent: map[string]string{"ai_user": "block", "ai_search": "disabled"},
			wantAIBP: "block",
		},
		"unknown in config": {
			configure: func(m *bot_management.BotManagementModel) {
				m.AITraining = types.StringUnknown()
				m.AIUser = types.StringUnknown()
				m.AISearch = types.StringUnknown()
			},
			wantSent: map[string]string{},
			wantAIBP: "block",
		},
		"all configured": {
			configure: func(m *bot_management.BotManagementModel) {
				m.AIBotsProtection = types.StringValue("disabled")
				m.AITraining = types.StringValue("block")
				m.AIUser = types.StringValue("block")
				m.AISearch = types.StringValue("only_on_ad_pages")
			},
			wantSent: map[string]string{"ai_training": "block", "ai_user": "block", "ai_search": "only_on_ad_pages"},
			wantAIBP: "disabled",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			// What the last response stored for a zone with ai_bots_protection = "block"
			// and the three per-category policies left unset in config.
			priorModel := bot_management.BotManagementModel{
				ID:                     types.StringValue(testBotManagementZoneID),
				ZoneID:                 types.StringValue(testBotManagementZoneID),
				AIBotsMigrationOptOut:  types.BoolValue(false),
				AIBotsProtection:       types.StringValue("block"),
				AITraining:             types.StringValue("disallow"),
				AIUser:                 types.StringValue("disabled"),
				AISearch:               types.StringValue("disabled"),
				EnableJS:               types.BoolValue(true),
				UsingLatestModel:       types.BoolValue(true),
				StaleZoneConfiguration: customfield.NullObject[bot_management.BotManagementStaleZoneConfigurationModel](ctx),
				AIAgents:               customfield.NullObject[bot_management.BotManagementAIAgentsModel](ctx),
			}

			configModel := bot_management.BotManagementModel{
				ZoneID:                 types.StringValue(testBotManagementZoneID),
				AIBotsProtection:       types.StringValue("block"),
				EnableJS:               types.BoolValue(false),
				StaleZoneConfiguration: customfield.NullObject[bot_management.BotManagementStaleZoneConfigurationModel](ctx),
				AIAgents:               customfield.NullObject[bot_management.BotManagementAIAgentsModel](ctx),
			}
			tc.configure(&configModel)

			// The plan keeps prior state for Optional+Computed attributes the config
			// leaves null or unknown.
			planModel := priorModel
			planModel.EnableJS = configModel.EnableJS
			planModel.AIBotsProtection = configModel.AIBotsProtection
			for _, field := range []struct{ config, plan *types.String }{
				{&configModel.AITraining, &planModel.AITraining},
				{&configModel.AIUser, &planModel.AIUser},
				{&configModel.AISearch, &planModel.AISearch},
			} {
				if !field.config.IsNull() && !field.config.IsUnknown() {
					*field.plan = *field.config
				}
			}

			zone := map[string]any{
				"ai_bots_migration_opt_out": false,
				"ai_bots_protection":        "block",
				"ai_training":               "disabled",
				"ai_user":                   "disabled",
				"ai_search":                 "disabled",
				"enable_js":                 true,
				"using_latest_model":        true,
			}
			var body map[string]any
			server := botManagementAPI(t, zone, &body)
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
			plan := botManagementState(t, ctx, planModel)
			config := botManagementState(t, ctx, configModel)
			resp := &resource.UpdateResponse{State: state}
			r.Update(ctx, resource.UpdateRequest{
				Config: tfsdk.Config{Schema: config.Schema, Raw: config.Raw},
				Plan:   tfsdk.Plan{Schema: plan.Schema, Raw: plan.Raw},
				State:  state,
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}

			for _, key := range []string{"ai_training", "ai_user", "ai_search"} {
				got, sent := body[key]
				want, wantSent := tc.wantSent[key]
				if sent != wantSent || (wantSent && got != want) {
					t.Errorf("request body %s = %v (sent %t), want %q (sent %t)", key, got, sent, want, wantSent)
				}
			}
			if body["ai_bots_protection"] != configModel.AIBotsProtection.ValueString() || body["enable_js"] != false {
				t.Errorf("request body = %v, want the configured ai_bots_protection and enable_js", body)
			}

			var got bot_management.BotManagementModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatal(diags)
			}
			if !got.AIBotsProtection.Equal(types.StringValue(tc.wantAIBP)) {
				t.Errorf("ai_bots_protection = %v, want %q", got.AIBotsProtection, tc.wantAIBP)
			}
			if !got.AIBotsProtection.Equal(planModel.AIBotsProtection) {
				t.Errorf("ai_bots_protection = %v, planned %v: Terraform would report an inconsistent result", got.AIBotsProtection, planModel.AIBotsProtection)
			}
		})
	}
}

// Runs a plan and an apply the way Terraform does: the plan keeps prior state
// for Optional+Computed attributes the config leaves null, ModifyPlan adjusts
// it, Update writes it, and every value the plan knows must match the result.
func TestBotManagementChangingAIBotsProtectionKeepsAITrainingConsistent(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		priorAIBP      string
		storedAIT      string
		configAIBP     string
		configAIT      string
		wantUnknown    bool
		wantAITraining string
	}{
		"disabled to block": {
			priorAIBP: "disabled", storedAIT: "disabled", configAIBP: "block",
			wantUnknown: true, wantAITraining: "disallow",
		},
		"disabled to only_on_ad_pages": {
			priorAIBP: "disabled", storedAIT: "disabled", configAIBP: "only_on_ad_pages",
			wantUnknown: true, wantAITraining: "disallow",
		},
		"block to disabled": {
			priorAIBP: "block", storedAIT: "disabled", configAIBP: "disabled",
			wantUnknown: true, wantAITraining: "disabled",
		},
		"block unchanged": {
			priorAIBP: "block", storedAIT: "disabled", configAIBP: "block",
			wantUnknown: false, wantAITraining: "disallow",
		},
		"ai_bots_protection unset": {
			priorAIBP: "block", storedAIT: "disabled",
			wantUnknown: false, wantAITraining: "disallow",
		},
		"ai_training configured": {
			priorAIBP: "disabled", storedAIT: "block", configAIBP: "disabled", configAIT: "disallow",
			wantUnknown: false, wantAITraining: "disallow",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			reported := func(aibp, stored string) string {
				if stored == "disabled" && (aibp == "block" || aibp == "only_on_ad_pages") {
					return "disallow"
				}
				return stored
			}
			optional := func(v string) types.String {
				if v == "" {
					return types.StringNull()
				}
				return types.StringValue(v)
			}

			priorModel := bot_management.BotManagementModel{
				ID:                     types.StringValue(testBotManagementZoneID),
				ZoneID:                 types.StringValue(testBotManagementZoneID),
				AIBotsMigrationOptOut:  types.BoolValue(false),
				AIBotsProtection:       types.StringValue(tc.priorAIBP),
				AITraining:             types.StringValue(reported(tc.priorAIBP, tc.storedAIT)),
				AIUser:                 types.StringValue("disabled"),
				AISearch:               types.StringValue("disabled"),
				EnableJS:               types.BoolValue(true),
				UsingLatestModel:       types.BoolValue(true),
				StaleZoneConfiguration: customfield.NullObject[bot_management.BotManagementStaleZoneConfigurationModel](ctx),
				AIAgents:               customfield.NullObject[bot_management.BotManagementAIAgentsModel](ctx),
			}
			configModel := bot_management.BotManagementModel{
				ZoneID:                 types.StringValue(testBotManagementZoneID),
				AIBotsProtection:       optional(tc.configAIBP),
				AITraining:             optional(tc.configAIT),
				EnableJS:               types.BoolValue(false),
				StaleZoneConfiguration: customfield.NullObject[bot_management.BotManagementStaleZoneConfigurationModel](ctx),
				AIAgents:               customfield.NullObject[bot_management.BotManagementAIAgentsModel](ctx),
			}
			planModel := priorModel
			planModel.EnableJS = configModel.EnableJS
			if tc.configAIBP != "" {
				planModel.AIBotsProtection = configModel.AIBotsProtection
			}
			if tc.configAIT != "" {
				planModel.AITraining = configModel.AITraining
			}

			zone := map[string]any{
				"ai_bots_migration_opt_out": false,
				"ai_bots_protection":        tc.priorAIBP,
				"ai_training":               tc.storedAIT,
				"ai_user":                   "disabled",
				"ai_search":                 "disabled",
				"enable_js":                 true,
				"using_latest_model":        true,
			}
			var body map[string]any
			server := botManagementAPI(t, zone, &body)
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
			proposed := botManagementState(t, ctx, planModel)
			configState := botManagementState(t, ctx, configModel)
			config := tfsdk.Config{Schema: configState.Schema, Raw: configState.Raw}

			planResp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: proposed.Schema, Raw: proposed.Raw}}
			r.ModifyPlan(ctx, resource.ModifyPlanRequest{
				Config: config,
				Plan:   tfsdk.Plan{Schema: proposed.Schema, Raw: proposed.Raw},
				State:  state,
			}, planResp)
			if planResp.Diagnostics.HasError() {
				t.Fatal(planResp.Diagnostics)
			}
			var planned bot_management.BotManagementModel
			if diags := planResp.Plan.Get(ctx, &planned); diags.HasError() {
				t.Fatal(diags)
			}
			if planned.AITraining.IsUnknown() != tc.wantUnknown {
				t.Errorf("planned ai_training = %v, want unknown %t", planned.AITraining, tc.wantUnknown)
			}

			resp := &resource.UpdateResponse{State: state}
			r.Update(ctx, resource.UpdateRequest{Config: config, Plan: planResp.Plan, State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if _, sent := body["ai_training"]; sent != (tc.configAIT != "") {
				t.Errorf("request body ai_training sent = %t, want %t", sent, tc.configAIT != "")
			}

			var got bot_management.BotManagementModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatal(diags)
			}
			if !got.AITraining.Equal(types.StringValue(tc.wantAITraining)) {
				t.Errorf("ai_training = %v, want %q", got.AITraining, tc.wantAITraining)
			}
			for attr, values := range map[string][2]types.String{
				"ai_bots_protection": {planned.AIBotsProtection, got.AIBotsProtection},
				"ai_training":        {planned.AITraining, got.AITraining},
				"ai_user":            {planned.AIUser, got.AIUser},
				"aisearch":           {planned.AISearch, got.AISearch},
			} {
				if !values[0].IsUnknown() && !values[0].Equal(values[1]) {
					t.Errorf("%s = %v, planned %v: Terraform would report an inconsistent result", attr, values[1], values[0])
				}
			}
		})
	}
}
