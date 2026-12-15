package zone_lockdown

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

type lockdownConfiguration struct {
	Target string `json:"target"`
	Value  string `json:"value"`
}

var (
	ip4       = lockdownConfiguration{Target: "ip", Value: "198.51.100.4"}
	ip5       = lockdownConfiguration{Target: "ip", Value: "198.51.100.5"}
	range24   = lockdownConfiguration{Target: "ip_range", Value: "203.0.113.0/24"}
	repeated  = []lockdownConfiguration{ip4, range24, ip4}
	storedOne = []lockdownConfiguration{ip4, range24}
)

// fakeLockdownAPI stores a rule the way the Zone Lockdown service does: it
// keeps the configurations in the order sent but drops any whose value it has
// already seen, keeping the first. Tests may also set *stored directly, to
// stand for a change made outside Terraform.
func fakeLockdownAPI(t *testing.T, stored *[]lockdownConfiguration) *ZoneLockdownResource {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/zones/zone-id/firewall/lockdowns":
			var body struct {
				Configurations []lockdownConfiguration `json:"configurations"`
			}
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			seen := map[string]bool{}
			*stored = nil
			for _, c := range body.Configurations {
				if !seen[c.Value] {
					seen[c.Value] = true
					*stored = append(*stored, c)
				}
			}
		case req.Method == http.MethodGet && req.URL.Path == "/zones/zone-id/firewall/lockdowns/lockdown-id":
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
			"result": map[string]any{
				"id": "lockdown-id", "paused": false,
				"modified_on": "2026-05-01T00:00:00Z", "created_on": "2026-05-01T00:00:00Z",
				"urls":           []string{"example.org/*"},
				"configurations": *stored,
			},
		})
	}))
	t.Cleanup(server.Close)
	return &ZoneLockdownResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}
}

func zoneLockdownModel(configurations []lockdownConfiguration) *ZoneLockdownModel {
	urls := []types.String{types.StringValue("example.org/*")}
	models := make([]*ZoneLockdownConfigurationsModel, 0, len(configurations))
	for _, c := range configurations {
		models = append(models, &ZoneLockdownConfigurationsModel{Target: types.StringValue(c.Target), Value: types.StringValue(c.Value)})
	}
	return &ZoneLockdownModel{
		ID:             types.StringValue("lockdown-id"),
		ZoneID:         types.StringValue("zone-id"),
		Description:    types.StringNull(),
		Priority:       types.Float64Null(),
		Paused:         types.BoolValue(false),
		URLs:           &urls,
		Configurations: &models,
		CreatedOn:      timetypes.NewRFC3339ValueMust("2026-05-01T00:00:00Z"),
		ModifiedOn:     timetypes.NewRFC3339ValueMust("2026-05-01T00:00:00Z"),
	}
}

func zoneLockdownState(t *testing.T, ctx context.Context, configurations []lockdownConfiguration) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	diags := state.Set(ctx, zoneLockdownModel(configurations))
	require.False(t, diags.HasError(), "%v", diags)
	return state
}

func refreshZoneLockdown(t *testing.T, ctx context.Context, r *ZoneLockdownResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	response := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	return response.State
}

// A configuration listed twice in config is stored once. Create keeps the
// configured list, and the next refresh must not report the repeat as a
// change.
func TestZoneLockdownRepeatedConfigurationDoesNotDrift(t *testing.T) {
	ctx := context.Background()
	var stored []lockdownConfiguration
	r := fakeLockdownAPI(t, &stored)

	planned := zoneLockdownModel(repeated)
	planned.ID = types.StringUnknown()
	planned.CreatedOn = timetypes.NewRFC3339Unknown()
	planned.ModifiedOn = timetypes.NewRFC3339Unknown()
	plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
	diags := plan.Set(ctx, planned)
	require.False(t, diags.HasError(), "%v", diags)

	created := &resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, created)
	require.False(t, created.Diagnostics.HasError(), "%v", created.Diagnostics)
	require.Equal(t, storedOne, stored)
	want := zoneLockdownState(t, ctx, repeated)
	require.True(t, want.Raw.Equal(created.State.Raw), "create changed the planned configurations:\nwant: %s\ngot:  %s", want.Raw, created.State.Raw)

	refreshed := refreshZoneLockdown(t, ctx, r, created.State)
	require.True(t, created.State.Raw.Equal(refreshed.Raw), "refresh changed state:\nbefore: %s\nafter:  %s", created.State.Raw, refreshed.Raw)
}

// Changes made outside Terraform still show, with or without a repeat in the
// prior state.
func TestZoneLockdownRefreshShowsRealChanges(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		prior []lockdownConfiguration
		api   []lockdownConfiguration
	}{
		{name: "configuration removed", prior: repeated, api: []lockdownConfiguration{ip4}},
		{name: "configuration added", prior: repeated, api: []lockdownConfiguration{ip4, range24, ip5}},
		{name: "value changed", prior: repeated, api: []lockdownConfiguration{ip5, range24}},
		{name: "target changed", prior: repeated, api: []lockdownConfiguration{ip4, {Target: "ip", Value: range24.Value}}},
		{name: "order changed", prior: storedOne, api: []lockdownConfiguration{range24, ip4}},
		{name: "configuration removed without a repeat", prior: storedOne, api: []lockdownConfiguration{range24}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored := tt.api
			r := fakeLockdownAPI(t, &stored)
			refreshed := refreshZoneLockdown(t, ctx, r, zoneLockdownState(t, ctx, tt.prior))
			want := zoneLockdownState(t, ctx, tt.api)
			require.True(t, want.Raw.Equal(refreshed.Raw), "refresh hid a change made outside Terraform:\nwant: %s\ngot:  %s", want.Raw, refreshed.Raw)
		})
	}
}

func TestZoneLockdownValidateConfigWarnsAboutRepeatedValues(t *testing.T) {
	ctx := context.Background()
	unknownValue := zoneLockdownModel([]lockdownConfiguration{ip4, ip4})
	(*unknownValue.Configurations)[1].Value = types.StringUnknown()
	tests := []struct {
		name  string
		model *ZoneLockdownModel
		want  []path.Path
	}{
		{
			name:  "repeated value",
			model: zoneLockdownModel(repeated),
			want:  []path.Path{path.Root("configurations").AtListIndex(2)},
		},
		{
			name:  "same value with another target",
			model: zoneLockdownModel([]lockdownConfiguration{ip4, {Target: "ip_range", Value: ip4.Value}}),
			want:  []path.Path{path.Root("configurations").AtListIndex(1)},
		},
		{name: "no repeat", model: zoneLockdownModel(storedOne)},
		{name: "unknown value", model: unknownValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := tfsdk.Plan{Schema: ResourceSchema(ctx)}
			diags := plan.Set(ctx, tt.model)
			require.False(t, diags.HasError(), "%v", diags)

			response := &resource.ValidateConfigResponse{}
			(&ZoneLockdownResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: plan.Schema, Raw: plan.Raw}}, response)
			require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
			var got []path.Path
			for _, d := range response.Diagnostics.Warnings() {
				withPath, ok := d.(interface{ Path() path.Path })
				require.True(t, ok, "warning without a path: %v", d)
				got = append(got, withPath.Path())
			}
			require.Equal(t, tt.want, got)
		})
	}
}
