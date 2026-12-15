package worker_version_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/worker_version"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type placementTarget = worker_version.WorkerVersionPlacementTargetModel
type placementModel = worker_version.WorkerVersionPlacementModel

func targetedPlacement(target placementTarget) *placementModel {
	return &placementModel{Mode: types.StringValue("targeted"), Target: &[]*placementTarget{&target}}
}

func regionTarget(v string) placementTarget {
	return placementTarget{Region: types.StringValue(v)}
}

func describePlacement(p *placementModel) string {
	if p == nil {
		return "<nil>"
	}
	s := fmt.Sprintf("mode=%s region=%s hostname=%s host=%s", p.Mode, p.Region, p.Hostname, p.Host)
	if p.Target == nil {
		return s + " target=<nil>"
	}
	targets := make([]string, 0, len(*p.Target))
	for _, t := range *p.Target {
		targets = append(targets, fmt.Sprintf("{region=%s hostname=%s host=%s}", t.Region, t.Hostname, t.Host))
	}
	return s + " target=[" + strings.Join(targets, " ") + "]"
}

func placementTestModel(ctx context.Context, placement *placementModel) worker_version.WorkerVersionModel {
	return worker_version.WorkerVersionModel{
		ID:                    types.StringValue("v1"),
		AccountID:             types.StringValue("acc"),
		WorkerID:              types.StringValue("w"),
		CompatibilityDate:     types.StringValue("2026-07-23"),
		MainModule:            types.StringValue("index.js"),
		Placement:             placement,
		UsageModel:            types.StringValue("standard"),
		CompatibilityFlags:    customfield.NullSet[types.String](ctx),
		Annotations:           customfield.NullObject[worker_version.WorkerVersionAnnotationsModel](ctx),
		Assets:                customfield.NullObject[worker_version.WorkerVersionAssetsModel](ctx),
		Bindings:              customfield.NullObjectList[worker_version.WorkerVersionBindingsModel](ctx),
		CacheOptions:          customfield.NullObject[worker_version.WorkerVersionCacheOptionsModel](ctx),
		Limits:                customfield.NullObject[worker_version.WorkerVersionLimitsModel](ctx),
		URLs:                  customfield.NullList[types.String](ctx),
		ExportsReconciliation: customfield.NullObject[worker_version.WorkerVersionExportsReconciliationModel](ctx),
	}
}

func placementTestState(t *testing.T, ctx context.Context, placement *placementModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: worker_version.ResourceSchema(ctx)}
	model := placementTestModel(ctx, placement)
	if d := state.Set(ctx, &model); d.HasError() {
		t.Fatalf("set state: %v", d)
	}
	return state
}

func placementTestPlan(t *testing.T, ctx context.Context, placement *placementModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: worker_version.ResourceSchema(ctx)}
	model := placementTestModel(ctx, placement)
	if d := plan.Set(ctx, &model); d.HasError() {
		t.Fatalf("set plan: %v", d)
	}
	return plan
}

// The versions GET renders placement with the service's
// Placement.MarshalJSON (internal/placement/placement.go in
// edgeworker-config-service). It writes targeted placement in short form,
// {"region": ...}, {"hostname": ...} or {"host": ...}, with no mode and no
// target list, and smart placement as {"mode": "smart"}.
func newPlacementServer(t *testing.T, placementJSON string) *cloudflare.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{
			"id":"v1","number":1,"compatibility_date":"2026-07-23","main_module":"index.js",
			"placement":%s,
			"annotations":{"workers/triggered_by":"upload"},
			"modules":[{"name":"index.js","content_type":"application/javascript+module","content_base64":"ZXhwb3J0IGRlZmF1bHQge30="}],
			"usage_model":"standard",
			"urls":[],"source":"terraform","created_on":"2026-11-07T00:00:00Z"}}`, placementJSON)
	}))
	t.Cleanup(srv.Close)
	return cloudflare.NewClient(option.WithBaseURL(srv.URL), option.WithAPIToken("x"), option.WithMaxRetries(0))
}

func TestWorkerVersionReadPlacement(t *testing.T) {
	ctx := context.Background()
	shortRegion := &placementModel{Region: types.StringValue("aws:us-east-1")}

	cases := []struct {
		name  string
		api   string
		state *placementModel
		want  *placementModel
	}{
		{
			name:  "long form region is kept",
			api:   `{"region":"aws:us-east-1"}`,
			state: targetedPlacement(regionTarget("aws:us-east-1")),
			want:  targetedPlacement(regionTarget("aws:us-east-1")),
		},
		{
			name:  "long form hostname is kept",
			api:   `{"hostname":"db.example.com"}`,
			state: targetedPlacement(placementTarget{Hostname: types.StringValue("db.example.com")}),
			want:  targetedPlacement(placementTarget{Hostname: types.StringValue("db.example.com")}),
		},
		{
			name:  "long form host is kept",
			api:   `{"host":"db.example.com:5432"}`,
			state: targetedPlacement(placementTarget{Host: types.StringValue("db.example.com:5432")}),
			want:  targetedPlacement(placementTarget{Host: types.StringValue("db.example.com:5432")}),
		},
		{
			name:  "targeted mode with short form region is kept",
			api:   `{"region":"aws:us-east-1"}`,
			state: &placementModel{Mode: types.StringValue("targeted"), Region: types.StringValue("aws:us-east-1")},
			want:  &placementModel{Mode: types.StringValue("targeted"), Region: types.StringValue("aws:us-east-1")},
		},
		{
			name:  "short form region still works",
			api:   `{"region":"aws:us-east-1"}`,
			state: shortRegion,
			want:  shortRegion,
		},
		{
			name:  "smart mode still works",
			api:   `{"mode":"smart"}`,
			state: &placementModel{Mode: types.StringValue("smart")},
			want:  &placementModel{Mode: types.StringValue("smart")},
		},
		{
			name:  "changed region takes the API value",
			api:   `{"region":"aws:us-east-1"}`,
			state: targetedPlacement(regionTarget("aws:eu-west-1")),
			want:  shortRegion,
		},
		{
			name:  "changed target kind takes the API value",
			api:   `{"region":"aws:us-east-1"}`,
			state: targetedPlacement(placementTarget{Hostname: types.StringValue("aws:us-east-1")}),
			want:  shortRegion,
		},
		{
			name:  "import has no prior placement and takes the API value",
			api:   `{"region":"aws:us-east-1"}`,
			state: nil,
			want:  shortRegion,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, ok := worker_version.NewResource().(resource.ResourceWithConfigure)
			if !ok {
				t.Fatal("resource does not implement ResourceWithConfigure")
			}
			r.Configure(ctx, resource.ConfigureRequest{ProviderData: newPlacementServer(t, tc.api)}, &resource.ConfigureResponse{})

			state := placementTestState(t, ctx, tc.state)
			resp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read: %v", resp.Diagnostics)
			}
			var got worker_version.WorkerVersionModel
			if d := resp.State.Get(ctx, &got); d.HasError() {
				t.Fatalf("get state: %v", d)
			}
			if describePlacement(got.Placement) != describePlacement(tc.want) {
				t.Errorf("placement after read:\n got  %s\n want %s", describePlacement(got.Placement), describePlacement(tc.want))
			}
		})
	}
}

func placementPlanModifiers(t *testing.T, ctx context.Context) []planmodifier.Object {
	t.Helper()
	attr, ok := worker_version.ResourceSchema(ctx).Attributes["placement"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("placement is not a SingleNestedAttribute")
	}
	return attr.PlanModifiers
}

func TestWorkerVersionPlacementRequiresReplace(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name        string
		state       *placementModel
		plan        *placementModel
		wantReplace bool
	}{
		{
			name:        "long form config against short form state",
			state:       &placementModel{Region: types.StringValue("aws:us-east-1")},
			plan:        targetedPlacement(regionTarget("aws:us-east-1")),
			wantReplace: false,
		},
		{
			name:        "short form config against long form state",
			state:       targetedPlacement(regionTarget("aws:us-east-1")),
			plan:        &placementModel{Region: types.StringValue("aws:us-east-1")},
			wantReplace: false,
		},
		{
			name:        "region change",
			state:       targetedPlacement(regionTarget("aws:us-east-1")),
			plan:        targetedPlacement(regionTarget("aws:eu-west-1")),
			wantReplace: true,
		},
		{
			name:        "region change from short form state",
			state:       &placementModel{Region: types.StringValue("aws:us-east-1")},
			plan:        targetedPlacement(regionTarget("aws:eu-west-1")),
			wantReplace: true,
		},
		{
			name:        "target kind change",
			state:       targetedPlacement(regionTarget("aws:us-east-1")),
			plan:        targetedPlacement(placementTarget{Hostname: types.StringValue("aws:us-east-1")}),
			wantReplace: true,
		},
		{
			name:        "smart to targeted",
			state:       &placementModel{Mode: types.StringValue("smart")},
			plan:        targetedPlacement(regionTarget("aws:us-east-1")),
			wantReplace: true,
		},
		{
			name:        "placement removed",
			state:       targetedPlacement(regionTarget("aws:us-east-1")),
			plan:        nil,
			wantReplace: true,
		},
		{
			name:        "placement added",
			state:       nil,
			plan:        targetedPlacement(regionTarget("aws:us-east-1")),
			wantReplace: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := placementTestState(t, ctx, tc.state)
			plan := placementTestPlan(t, ctx, tc.plan)
			if got := placementRequiresReplace(t, ctx, state, plan); got != tc.wantReplace {
				t.Errorf("RequiresReplace = %v, want %v", got, tc.wantReplace)
			}
		})
	}
}

// main's RequiresReplace planned a replacement whenever any part of the
// planned placement was unknown, such as target = module.x.targets. The
// modifier must do the same rather than fail the plan.
func TestWorkerVersionPlacementUnknownRequiresReplace(t *testing.T) {
	ctx := context.Background()
	objectType, ok := worker_version.ResourceSchema(ctx).Attributes["placement"].GetType().(types.ObjectType)
	if !ok {
		t.Fatal("placement is not an object type")
	}
	listType, ok := objectType.AttrTypes["target"].(types.ListType)
	if !ok {
		t.Fatal("placement.target is not a list type")
	}
	targetType, ok := listType.ElemType.(types.ObjectType)
	if !ok {
		t.Fatal("placement.target element is not an object type")
	}

	region := func(v attr.Value) types.Object {
		return types.ObjectValueMust(targetType.AttrTypes, map[string]attr.Value{
			"region":   v,
			"hostname": types.StringNull(),
			"host":     types.StringNull(),
		})
	}
	placement := func(attrs map[string]attr.Value) types.Object {
		values := map[string]attr.Value{
			"mode":     types.StringNull(),
			"region":   types.StringNull(),
			"hostname": types.StringNull(),
			"host":     types.StringNull(),
			"target":   types.ListNull(targetType),
		}
		for k, v := range attrs {
			values[k] = v
		}
		return types.ObjectValueMust(objectType.AttrTypes, values)
	}
	targeted := types.StringValue("targeted")

	cases := []struct {
		name string
		plan types.Object
	}{
		{
			name: "placement object",
			plan: types.ObjectUnknown(objectType.AttrTypes),
		},
		{
			name: "target list",
			plan: placement(map[string]attr.Value{"mode": targeted, "target": types.ListUnknown(targetType)}),
		},
		{
			name: "target element",
			plan: placement(map[string]attr.Value{
				"mode":   targeted,
				"target": types.ListValueMust(targetType, []attr.Value{types.ObjectUnknown(targetType.AttrTypes)}),
			}),
		},
		{
			name: "attribute in target element",
			plan: placement(map[string]attr.Value{
				"mode":   targeted,
				"target": types.ListValueMust(targetType, []attr.Value{region(types.StringUnknown())}),
			}),
		},
		{
			name: "mode",
			plan: placement(map[string]attr.Value{
				"mode":   types.StringUnknown(),
				"target": types.ListValueMust(targetType, []attr.Value{region(types.StringValue("aws:us-east-1"))}),
			}),
		},
		{
			name: "region",
			plan: placement(map[string]attr.Value{"region": types.StringUnknown()}),
		},
		{
			name: "hostname",
			plan: placement(map[string]attr.Value{"hostname": types.StringUnknown()}),
		},
		{
			name: "host",
			plan: placement(map[string]attr.Value{"host": types.StringUnknown()}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := placementTestState(t, ctx, targetedPlacement(regionTarget("aws:us-east-1")))
			plan := placementTestPlan(t, ctx, nil)
			if d := plan.SetAttribute(ctx, path.Root("placement"), tc.plan); d.HasError() {
				t.Fatalf("set plan placement: %v", d)
			}
			if !placementRequiresReplace(t, ctx, state, plan) {
				t.Error("RequiresReplace = false, want true")
			}
		})
	}
}

// placementRequiresReplace runs the schema's placement plan modifiers.
func placementRequiresReplace(t *testing.T, ctx context.Context, state tfsdk.State, plan tfsdk.Plan) bool {
	t.Helper()
	var stateValue, planValue types.Object
	if d := state.GetAttribute(ctx, path.Root("placement"), &stateValue); d.HasError() {
		t.Fatalf("get state placement: %v", d)
	}
	if d := plan.GetAttribute(ctx, path.Root("placement"), &planValue); d.HasError() {
		t.Fatalf("get plan placement: %v", d)
	}

	req := planmodifier.ObjectRequest{
		Path:        path.Root("placement"),
		State:       state,
		StateValue:  stateValue,
		Plan:        plan,
		PlanValue:   planValue,
		Config:      tfsdk.Config{Schema: plan.Schema, Raw: plan.Raw},
		ConfigValue: planValue,
	}
	replace := false
	for _, m := range placementPlanModifiers(t, ctx) {
		resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}
		m.PlanModifyObject(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("plan modifier: %v", resp.Diagnostics)
		}
		replace = replace || resp.RequiresReplace
	}
	return replace
}

// After an import, state holds the short form the API returns. A long form
// config is equivalent, so the plan is an in-place update, and Update must
// write the planned form to state.
func TestWorkerVersionUpdateWritesEquivalentPlacement(t *testing.T) {
	ctx := context.Background()
	r := worker_version.NewResource()

	state := placementTestState(t, ctx, &placementModel{Region: types.StringValue("aws:us-east-1")})
	want := targetedPlacement(regionTarget("aws:us-east-1"))
	plan := placementTestPlan(t, ctx, want)

	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{State: state, Plan: plan, Config: tfsdk.Config{Schema: plan.Schema, Raw: plan.Raw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("update: %v", resp.Diagnostics)
	}
	var got worker_version.WorkerVersionModel
	if d := resp.State.Get(ctx, &got); d.HasError() {
		t.Fatalf("get state: %v", d)
	}
	if describePlacement(got.Placement) != describePlacement(want) {
		t.Errorf("placement after update:\n got  %s\n want %s", describePlacement(got.Placement), describePlacement(want))
	}
}
