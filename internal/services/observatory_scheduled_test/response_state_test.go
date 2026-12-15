package observatory_scheduled_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func scheduledTestResponseResource(t *testing.T, queryRegion, responseRegion string) *ObservatoryScheduledTestResource {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		wantRegion := queryRegion
		if requests.Add(1) > 1 {
			wantRegion = responseRegion // Refresh uses the region learned during import.
		}
		if req.Method != http.MethodGet || req.URL.Path != "/zones/zone-id/speed_api/schedule/example.com" || req.URL.Query().Get("region") != wantRegion {
			t.Errorf("unexpected request: %s %s (want GET for example.com with region %q)", req.Method, req.URL, wantRegion)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// schedule-GET.ts returns the schedule fields directly in result, not
		// inside the nested schedule object returned by POST.
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result": map[string]any{
				"url":         "example.com",
				"region":      responseRegion,
				"frequency":   "WEEKLY",
				"testType":    "BROWSER",
				"regionLabel": "Test region",
				"enabled":     true,
				"scheduleId":  123,
			},
		})
	}))
	t.Cleanup(server.Close)
	return &ObservatoryScheduledTestResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
}

func checkScheduledTestResponseState(t *testing.T, ctx context.Context, state tfsdk.State, region string) {
	t.Helper()
	var model ObservatoryScheduledTestModel
	require.False(t, state.Get(ctx, &model).HasError())
	require.Equal(t, types.StringValue("WEEKLY"), model.Frequency, "frequency must be read from result.frequency")
	require.Equal(t, types.StringValue(region), model.Region, "region must be read from result.region")
	require.Equal(t, types.StringValue("zone-id"), model.ZoneID)
	require.Equal(t, types.StringValue("example.com"), model.URL)
	require.Equal(t, model.URL, model.ID)
}

func TestScheduledTestImportResponseState(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		suffix string
		region string
	}{
		{name: "default_region_from_response", region: "us-central1"},
		{name: "explicit_region", suffix: "/europe-west4", region: "europe-west4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			queryRegion := ""
			if tc.suffix != "" {
				queryRegion = tc.region
			}
			r := scheduledTestResponseResource(t, queryRegion, tc.region)
			resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: "zone-id/example.com" + tc.suffix}, resp)
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			checkScheduledTestResponseState(t, ctx, resp.State, tc.region)

			refreshed := &resource.ReadResponse{State: resp.State}
			r.Read(ctx, resource.ReadRequest{State: resp.State}, refreshed)
			require.False(t, refreshed.Diagnostics.HasError(), "%v", refreshed.Diagnostics)
			checkScheduledTestResponseState(t, ctx, refreshed.State, tc.region)
			require.True(t, resp.State.Raw.Equal(refreshed.State.Raw), "post-import refresh must leave state unchanged")
		})
	}
}

func TestScheduledTestReadResponseState(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		frequency   types.String
		region      types.String
		queryRegion string
		regionAfter string
	}{
		{
			name: "repair_previously_imported_state", frequency: types.StringNull(),
			region: types.StringValue("europe-west4"), queryRegion: "europe-west4", regionAfter: "europe-west4",
		},
		{
			name: "refresh_remote_frequency_change", frequency: types.StringValue("DAILY"),
			region: types.StringValue("europe-west4"), queryRegion: "europe-west4", regionAfter: "europe-west4",
		},
		{
			name: "read_default_region_from_response", frequency: types.StringValue("WEEKLY"),
			region: types.StringNull(), regionAfter: "us-central1",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			r := scheduledTestResponseResource(t, tc.queryRegion, tc.regionAfter)
			model := ObservatoryScheduledTestModel{
				ID: types.StringValue("example.com"), URL: types.StringValue("example.com"),
				ZoneID: types.StringValue("zone-id"), Frequency: tc.frequency, Region: tc.region,
			}
			state := tfsdk.State{Schema: ResourceSchema(ctx)}
			require.False(t, state.Set(ctx, &model).HasError())
			resp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			checkScheduledTestResponseState(t, ctx, resp.State, tc.regionAfter)
		})
	}
}
