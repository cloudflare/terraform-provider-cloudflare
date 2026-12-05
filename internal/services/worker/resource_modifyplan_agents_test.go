package worker_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/worker"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A change to observability.agents alone must reach the plan; ModifyPlan must
// not replace observability with the state value.
func TestWorkerModifyPlanObservabilityAgents(t *testing.T) {
	ctx := context.Background()
	observability := func(agentsEnabled bool) customfield.NestedObject[worker.WorkerObservabilityModel] {
		return customfield.NewObjectMust(ctx, &worker.WorkerObservabilityModel{
			Agents: customfield.NewObjectMust(ctx, &worker.WorkerObservabilityAgentsModel{
				Enabled:          types.BoolValue(agentsEnabled),
				HeadSamplingRate: types.Float64Value(1),
				Persist:          types.BoolValue(true),
			}),
			Enabled:           types.BoolValue(true),
			HeadSamplingRate:  types.Float64Value(1),
			Issues:            customfield.NullObject[worker.WorkerObservabilityIssuesModel](ctx),
			Logs:              customfield.NullObject[worker.WorkerObservabilityLogsModel](ctx),
			RedactQueryString: types.BoolValue(false),
			Traces:            customfield.NullObject[worker.WorkerObservabilityTracesModel](ctx),
		})
	}

	for _, tt := range []struct {
		name       string
		planned    bool
		wantUpdate bool
	}{
		{"agents.enabled changed", true, true},
		{"nothing changed", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			schema := worker.ResourceSchema(ctx)
			model := worker.WorkerModel{
				ID: types.StringValue("worker-id"), AccountID: types.StringValue("account-id"), Name: types.StringValue("worker"),
				Logpush: types.BoolValue(false), Observability: observability(false),
				UpdatedOn:  timetypes.NewRFC3339ValueMust("2026-10-08T10:00:00Z"),
				DeployedOn: timetypes.NewRFC3339ValueMust("2026-10-08T09:00:00Z"),
			}
			state := tfsdk.State{Schema: schema}
			if diags := state.Set(ctx, &model); diags.HasError() {
				t.Fatalf("set state: %v", diags)
			}
			planned := model
			planned.Observability = observability(tt.planned)
			planned.UpdatedOn = timetypes.NewRFC3339Unknown()
			planned.DeployedOn = timetypes.NewRFC3339Unknown()
			plan := tfsdk.Plan{Schema: schema}
			if diags := plan.Set(ctx, &planned); diags.HasError() {
				t.Fatalf("set plan: %v", diags)
			}
			config := tfsdk.State{Schema: schema}
			if diags := config.Set(ctx, &planned); diags.HasError() {
				t.Fatalf("set config: %v", diags)
			}

			response := resource.ModifyPlanResponse{Plan: plan}
			worker.NewResource().(*worker.WorkerResource).ModifyPlan(ctx, resource.ModifyPlanRequest{
				Plan: plan, State: state, Config: tfsdk.Config{Schema: schema, Raw: config.Raw},
			}, &response)
			if response.Diagnostics.HasError() {
				t.Fatalf("modify plan: %v", response.Diagnostics)
			}
			var result worker.WorkerModel
			if diags := response.Plan.Get(ctx, &result); diags.HasError() {
				t.Fatalf("get plan: %v", diags)
			}
			if !result.Observability.Equal(planned.Observability) {
				t.Errorf("observability = %s, want the planned value %s", result.Observability, planned.Observability)
			}
			if result.UpdatedOn.IsUnknown() != tt.wantUpdate {
				t.Errorf("updated_on unknown = %v, want %v", result.UpdatedOn.IsUnknown(), tt.wantUpdate)
			}
		})
	}
}
