package zero_trust_dlp_predefined_profile

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// omitConfidence is a sentinel for a GET response without confidence_threshold.
const omitConfidence = "omit"

// confidenceThresholdServer serves the predefined profile config GET in the
// shape dolphin's PredefinedProfileConfig serializes. A nil threshold is JSON
// null, which dolphin returns for a profile the account has never configured.
func confidenceThresholdServer(t *testing.T, threshold any) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/accounts/account-id/dlp/profiles/predefined/profile-id/config" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		result := map[string]any{
			"id":                  "profile-id",
			"name":                "Predefined",
			"entries":             []any{},
			"enabled_entries":     []string{},
			"allowed_match_count": 0,
			"ocr_enabled":         false,
			"open_access":         true,
			"ai_context_enabled":  false,
		}
		if threshold != omitConfidence {
			result["confidence_threshold"] = threshold
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
	}))
	t.Cleanup(server.Close)
	return server
}

func confidenceThresholdResource(server *httptest.Server) *ZeroTrustDLPPredefinedProfileResource {
	return &ZeroTrustDLPPredefinedProfileResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
}

func TestConfidenceThresholdRefresh(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		prior     string
		threshold any
		want      string
	}{
		{name: "omitted_prior_low", prior: `{"confidence_threshold":"low"}`, threshold: omitConfidence, want: "low"},
		{name: "null_prior_null", prior: `{}`, threshold: nil, want: "low"},
		{name: "high_prior_low", prior: `{"confidence_threshold":"low"}`, threshold: "high", want: "high"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			r := confidenceThresholdResource(confidenceThresholdServer(t, tc.threshold))

			var model ZeroTrustDLPPredefinedProfileModel
			require.NoError(t, apijson.Unmarshal([]byte(tc.prior), &model))
			model.ID = types.StringValue("profile-id")
			model.AccountID = types.StringValue("account-id")
			model.ProfileID = types.StringValue("profile-id")
			state := tfsdk.State{Schema: ResourceSchema(ctx)}
			require.False(t, state.Set(ctx, &model).HasError())

			response := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, response)
			require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)

			var threshold types.String
			require.False(t, response.State.GetAttribute(ctx, path.Root("confidence_threshold"), &threshold).HasError())
			require.Equal(t, types.StringValue(tc.want), threshold)
		})
	}
}

func TestConfidenceThresholdImportNull(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := confidenceThresholdResource(confidenceThresholdServer(t, nil))

	response := &resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "account-id/profile-id"}, response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)

	var threshold types.String
	require.False(t, response.State.GetAttribute(ctx, path.Root("confidence_threshold"), &threshold).HasError())
	require.Equal(t, types.StringValue("low"), threshold)
}
