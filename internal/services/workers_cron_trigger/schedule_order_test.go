package workers_cron_trigger_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/workers_cron_trigger"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	testresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// sortedScheduleAPI behaves like the schedules API where it matters here: it
// returns the schedules sorted by cron, not in the order they were sent, keeps
// created_on for a cron that was already there, and gives a new cron a new
// created_on.
type sortedScheduleAPI struct {
	mu        sync.Mutex
	createdOn map[string]string
	inserts   int
}

func newSortedScheduleAPI(t *testing.T, crons ...string) (*sortedScheduleAPI, *httptest.Server) {
	t.Helper()
	api := &sortedScheduleAPI{createdOn: map[string]string{}}
	api.replace(crons)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		if req.URL.Path != "/accounts/account-123/workers/scripts/test-worker/schedules" {
			t.Errorf("unexpected path: %s", req.URL.Path)
		}
		switch req.Method {
		case http.MethodGet:
		case http.MethodPut:
			var body []struct {
				Cron string `json:"cron"`
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			crons := []string{}
			for _, schedule := range body {
				crons = append(crons, schedule.Cron)
			}
			api.replace(crons)
		default:
			t.Errorf("unexpected method: %s", req.Method)
		}
		crons := []string{}
		for cron := range api.createdOn {
			crons = append(crons, cron)
		}
		sort.Strings(crons)
		schedules := []map[string]string{}
		for _, cron := range crons {
			schedules = append(schedules, map[string]string{"cron": cron, "created_on": api.createdOn[cron], "modified_on": api.createdOn[cron]})
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": map[string]any{"schedules": schedules}}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return api, server
}

// replace must be called with mu held, or before the server starts.
func (a *sortedScheduleAPI) replace(crons []string) {
	next := map[string]string{}
	for _, cron := range crons {
		cron = strings.TrimSpace(cron)
		if createdOn, ok := a.createdOn[cron]; ok {
			next[cron] = createdOn
			continue
		}
		a.inserts++
		next[cron] = fmt.Sprintf("2026-11-01T00:00:%02dZ", a.inserts)
	}
	a.createdOn = next
}

func (a *sortedScheduleAPI) createdOnFor(cron string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.createdOn[cron]
}

func configuredCronResource(t *testing.T, server *httptest.Server) *workers_cron_trigger.WorkersCronTriggerResource {
	t.Helper()
	r, ok := workers_cron_trigger.NewResource().(*workers_cron_trigger.WorkersCronTriggerResource)
	if !ok {
		t.Fatal("NewResource did not return a *WorkersCronTriggerResource")
	}
	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	resp := resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return r
}

func cronModel(schedules ...*workers_cron_trigger.WorkersCronTriggerSchedulesModel) workers_cron_trigger.WorkersCronTriggerModel {
	return workers_cron_trigger.WorkersCronTriggerModel{
		ID: types.StringValue("test-worker"), AccountID: types.StringValue("account-123"), ScriptName: types.StringValue("test-worker"), Schedules: &schedules,
	}
}

func assertSchedules(t *testing.T, state tfsdk.State, api *sortedScheduleAPI, want ...string) {
	t.Helper()
	var got workers_cron_trigger.WorkersCronTriggerModel
	if diags := state.Get(context.Background(), &got); diags.HasError() {
		t.Fatal(diags)
	}
	if got.Schedules == nil {
		t.Fatalf("schedules is null, want crons %v", want)
	}
	crons := []string{}
	for _, schedule := range *got.Schedules {
		crons = append(crons, schedule.Cron.ValueString())
	}
	if len(crons) != len(want) {
		t.Fatalf("schedules = %q, want %q", crons, want)
	}
	for i, schedule := range *got.Schedules {
		if schedule.Cron.ValueString() != want[i] {
			t.Errorf("schedules[%d].cron = %s, want %q", i, schedule.Cron, want[i])
		}
		if createdOn := api.createdOnFor(want[i]); schedule.CreatedOn.ValueString() != createdOn {
			t.Errorf("schedules[%d] (%s): created_on = %s, want %q", i, want[i], schedule.CreatedOn, createdOn)
		}
	}
}

func TestWorkersCronTriggerReadKeepsScheduleOrder(t *testing.T) {
	ctx := context.Background()
	api, server := newSortedScheduleAPI(t, "10 7 * * mon-fri", "*/5 * * * *", "0 0 * * *")
	r := configuredCronResource(t, server)

	model := cronModel(
		&workers_cron_trigger.WorkersCronTriggerSchedulesModel{Cron: types.StringValue("10 7 * * mon-fri")},
		&workers_cron_trigger.WorkersCronTriggerSchedulesModel{Cron: types.StringValue("*/5 * * * *")},
	)
	state := tfsdk.State{Schema: workers_cron_trigger.ResourceSchema(ctx)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	// The cron added outside Terraform goes last.
	assertSchedules(t, resp.State, api, "10 7 * * mon-fri", "*/5 * * * *", "0 0 * * *")
}

// The API trims spaces from each cron. A cron configured with spaces around it
// keeps that spelling on refresh, or every plan would change it back.
func TestWorkersCronTriggerReadKeepsConfiguredCronSpelling(t *testing.T) {
	ctx := context.Background()
	api, server := newSortedScheduleAPI(t, "0 0 * * *")
	r := configuredCronResource(t, server)

	model := cronModel(&workers_cron_trigger.WorkersCronTriggerSchedulesModel{Cron: types.StringValue(" 0 0 * * * ")})
	state := tfsdk.State{Schema: workers_cron_trigger.ResourceSchema(ctx)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got workers_cron_trigger.WorkersCronTriggerModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if got.Schedules == nil || len(*got.Schedules) != 1 {
		t.Fatalf("schedules = %+v, want one", got.Schedules)
	}
	schedule := (*got.Schedules)[0]
	if schedule.Cron.ValueString() != " 0 0 * * * " {
		t.Errorf("cron = %s, want the configured spelling", schedule.Cron)
	}
	if schedule.CreatedOn.ValueString() != api.createdOnFor("0 0 * * *") {
		t.Errorf("created_on = %s, want %q", schedule.CreatedOn, api.createdOnFor("0 0 * * *"))
	}
}

func TestWorkersCronTriggerUpdateMatchesTimestampsByCron(t *testing.T) {
	ctx := context.Background()
	api, server := newSortedScheduleAPI(t, "10 7 * * mon-fri")
	r := configuredCronResource(t, server)

	prior := cronModel(&workers_cron_trigger.WorkersCronTriggerSchedulesModel{
		Cron: types.StringValue("10 7 * * mon-fri"), CreatedOn: types.StringValue(api.createdOnFor("10 7 * * mon-fri")), ModifiedOn: types.StringValue(api.createdOnFor("10 7 * * mon-fri")),
	})
	state := tfsdk.State{Schema: workers_cron_trigger.ResourceSchema(ctx)}
	if diags := state.Set(ctx, &prior); diags.HasError() {
		t.Fatal(diags)
	}
	planned := cronModel(
		&workers_cron_trigger.WorkersCronTriggerSchedulesModel{Cron: types.StringValue("10 7 * * mon-fri"), CreatedOn: types.StringUnknown(), ModifiedOn: types.StringUnknown()},
		&workers_cron_trigger.WorkersCronTriggerSchedulesModel{Cron: types.StringValue("*/5 * * * *"), CreatedOn: types.StringUnknown(), ModifiedOn: types.StringUnknown()},
	)
	plan := tfsdk.Plan{Schema: workers_cron_trigger.ResourceSchema(ctx)}
	if diags := plan.Set(ctx, &planned); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	// The API answers "*/5 * * * *" first. Each cron keeps its own created_on.
	assertSchedules(t, resp.State, api, "10 7 * * mon-fri", "*/5 * * * *")
}

// The API gives a cron a new created_on whenever it's added again, so a plan
// that changes schedules must not carry created_on over from state.
func TestWorkersCronTriggerScheduleCreatedOnIsNotPinned(t *testing.T) {
	schedules, ok := workers_cron_trigger.ResourceSchema(context.Background()).Attributes["schedules"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatal("schedules is not a list nested attribute")
	}
	createdOn, ok := schedules.NestedObject.Attributes["created_on"].(schema.StringAttribute)
	if !ok {
		t.Fatal("schedules.created_on is not a string attribute")
	}
	if len(createdOn.PlanModifiers) != 0 {
		t.Fatalf("schedules.created_on has plan modifiers %v, want none", createdOn.PlanModifiers)
	}
}

func TestWorkersCronTriggerTerraformUnsortedSchedulesPlanNoChanges(t *testing.T) {
	requireTerraform(t)
	_, server := newSortedScheduleAPI(t)
	const name = "cloudflare_workers_cron_trigger.test"
	config := func(crons ...string) string {
		schedules := []string{}
		for _, cron := range crons {
			schedules = append(schedules, fmt.Sprintf("{ cron = %q }", cron))
		}
		return fmt.Sprintf(`resource "cloudflare_workers_cron_trigger" "test" {
  account_id  = "account-123"
  script_name = "test-worker"
  schedules   = [%s]
}`, strings.Join(schedules, ", "))
	}
	empty := testresource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	testresource.UnitTest(t, testresource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){"cloudflare": providerserver.NewProtocol6WithError(&cronTestProvider{baseURL: server.URL})},
		Steps: []testresource.TestStep{
			{Config: config("10 7 * * mon-fri", "*/5 * * * *"), Check: testresource.TestCheckResourceAttr(name, "schedules.0.cron", "10 7 * * mon-fri")},
			{Config: config("10 7 * * mon-fri", "*/5 * * * *"), PlanOnly: true, ConfigPlanChecks: empty},
			// Adding a cron that sorts first keeps the configured order too.
			{Config: config("10 7 * * mon-fri", "*/5 * * * *", "*/1 * * * *"), Check: testresource.TestCheckResourceAttr(name, "schedules.2.cron", "*/1 * * * *")},
			{Config: config("10 7 * * mon-fri", "*/5 * * * *", "*/1 * * * *"), PlanOnly: true, ConfigPlanChecks: empty},
			// The API trims spaces; the configured spelling still plans no changes.
			{Config: config("10 7 * * mon-fri", " */5 * * * * "), Check: testresource.TestCheckResourceAttr(name, "schedules.1.cron", " */5 * * * * ")},
			{Config: config("10 7 * * mon-fri", " */5 * * * * "), PlanOnly: true, ConfigPlanChecks: empty},
		},
	})
}
