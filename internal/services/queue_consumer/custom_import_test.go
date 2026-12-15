package queue_consumer_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/queue_consumer"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	testImportAccountID  = "023e105f4ecef8ad9ca31a8372d0c353"
	testImportQueueID    = "6f1e6f8a3b0c4c4c9d2b7e1a5c3d9f00"
	testImportConsumerID = "e5a2b4b9f8a14e0e9c1b0a7d2c3f4e5a"
)

// Consumer GET responses in the shape the Queues API returns. A worker
// consumer names its script as "script".
const (
	workerConsumerResponse = `{"success":true,"errors":[],"messages":[],"result":{"consumer_id":"e5a2b4b9f8a14e0e9c1b0a7d2c3f4e5a","created_on":"2026-07-01T12:00:00.000000Z","dead_letter_queue":"example-dlq","queue_name":"example-queue","script":"example-worker","settings":{"batch_size":10,"max_concurrency":5,"max_retries":3,"max_wait_time_ms":5000,"retry_delay":30},"type":"worker"}}`
	httpConsumerResponse   = `{"success":true,"errors":[],"messages":[],"result":{"consumer_id":"e5a2b4b9f8a14e0e9c1b0a7d2c3f4e5a","created_on":"2026-07-01T12:00:00.000000Z","dead_letter_queue":"","queue_name":"example-queue","settings":{"batch_size":10,"max_retries":3,"retry_delay":30,"visibility_timeout_ms":6000},"type":"http_pull"}}`
)

// consumerAPI stands in for GET /accounts/{account_id}/queues/{queue_id}/consumers/{consumer_id}.
func consumerAPI(t *testing.T, body string, requests *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		want := "/accounts/" + testImportAccountID + "/queues/" + testImportQueueID + "/consumers/" + testImportConsumerID
		if req.Method != http.MethodGet || req.URL.Path != want {
			t.Errorf("unexpected request %s %s, want GET %s", req.Method, req.URL.Path, want)
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
}

func importConsumer(t *testing.T, serverURL, id string) (resource.ResourceWithImportState, *resource.ImportStateResponse) {
	t.Helper()
	ctx := context.Background()

	r, ok := queue_consumer.NewResource().(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("cloudflare_queue_consumer does not implement resource.ResourceWithImportState")
	}
	configurable, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("cloudflare_queue_consumer does not implement resource.ResourceWithConfigure")
	}
	configureResp := &resource.ConfigureResponse{}
	configurable.Configure(ctx, resource.ConfigureRequest{
		ProviderData: cloudflare.NewClient(option.WithBaseURL(serverURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0)),
	}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatal(configureResp.Diagnostics)
	}

	schema := queue_consumer.ResourceSchema(ctx)
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)},
	}
	r.ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
	return r, resp
}

func TestQueueConsumerImportState(t *testing.T) {
	t.Parallel()
	id := testImportAccountID + "/" + testImportQueueID + "/" + testImportConsumerID

	testCases := map[string]struct {
		body       string
		wantType   string
		wantScript string
		wantDLQ    string
		wantNull   []string
		settings   map[string]float64
	}{
		"worker with a dead letter queue": {
			body:       workerConsumerResponse,
			wantType:   "worker",
			wantScript: "example-worker",
			wantDLQ:    "example-dlq",
			settings:   map[string]float64{"batch_size": 10, "max_concurrency": 5, "max_retries": 3, "max_wait_time_ms": 5000, "retry_delay": 30},
		},
		"http_pull without a dead letter queue": {
			body:     httpConsumerResponse,
			wantType: "http_pull",
			wantNull: []string{"dead_letter_queue", "script_name"},
			settings: map[string]float64{"batch_size": 10, "max_retries": 3, "retry_delay": 30, "visibility_timeout_ms": 6000},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			var requests atomic.Int32
			server := consumerAPI(t, tc.body, &requests)
			defer server.Close()

			r, resp := importConsumer(t, server.URL, id)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if n := requests.Load(); n != 1 {
				t.Fatalf("got %d requests, want 1", n)
			}

			var got queue_consumer.QueueConsumerModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatal(diags)
			}
			for attribute, pair := range map[string][2]string{
				"account_id":        {got.AccountID.ValueString(), testImportAccountID},
				"queue_id":          {got.QueueID.ValueString(), testImportQueueID},
				"consumer_id":       {got.ConsumerID.ValueString(), testImportConsumerID},
				"type":              {got.Type.ValueString(), tc.wantType},
				"queue_name":        {got.QueueName.ValueString(), "example-queue"},
				"script_name":       {got.ScriptName.ValueString(), tc.wantScript},
				"dead_letter_queue": {got.DeadLetterQueue.ValueString(), tc.wantDLQ},
			} {
				if pair[0] != pair[1] {
					t.Errorf("%s = %q, want %q", attribute, pair[0], pair[1])
				}
			}
			for _, attribute := range tc.wantNull {
				null := map[string]bool{
					"dead_letter_queue": got.DeadLetterQueue.IsNull(),
					"script_name":       got.ScriptName.IsNull(),
				}[attribute]
				if !null {
					t.Errorf("%s is not null", attribute)
				}
			}
			if got.CreatedOn.IsNull() {
				t.Error("created_on is null")
			}
			settings, diags := got.Settings.Value(ctx)
			if diags.HasError() || settings == nil {
				t.Fatalf("settings = %v: %v", got.Settings, diags)
			}
			for attribute, pair := range map[string]struct {
				got  float64
				null bool
			}{
				"batch_size":            {settings.BatchSize.ValueFloat64(), settings.BatchSize.IsNull()},
				"max_concurrency":       {settings.MaxConcurrency.ValueFloat64(), settings.MaxConcurrency.IsNull()},
				"max_retries":           {settings.MaxRetries.ValueFloat64(), settings.MaxRetries.IsNull()},
				"max_wait_time_ms":      {settings.MaxWaitTimeMs.ValueFloat64(), settings.MaxWaitTimeMs.IsNull()},
				"retry_delay":           {settings.RetryDelay.ValueFloat64(), settings.RetryDelay.IsNull()},
				"visibility_timeout_ms": {settings.VisibilityTimeoutMs.ValueFloat64(), settings.VisibilityTimeoutMs.IsNull()},
			} {
				want, ok := tc.settings[attribute]
				if !ok {
					if !pair.null {
						t.Errorf("settings.%s = %v, want null", attribute, pair.got)
					}
					continue
				}
				if pair.null || pair.got != want {
					t.Errorf("settings.%s = %v (null %v), want %v", attribute, pair.got, pair.null, want)
				}
			}

			// Terraform reads the resource right after import. That refresh must
			// change nothing, dead_letter_queue included.
			readResp := &resource.ReadResponse{State: resp.State}
			r.Read(ctx, resource.ReadRequest{State: resp.State}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatal(readResp.Diagnostics)
			}
			if n := requests.Load(); n != 2 {
				t.Fatalf("got %d requests after the refresh, want 2", n)
			}
			if !readResp.State.Raw.Equal(resp.State.Raw) {
				t.Errorf("refresh after import changed state:\nimported %v\nrefreshed %v", resp.State.Raw, readResp.State.Raw)
			}
		})
	}
}

func TestQueueConsumerImportStateRejectsBadID(t *testing.T) {
	t.Parallel()

	for name, id := range map[string]string{
		"too few segments":  testImportAccountID + "/" + testImportQueueID,
		"too many segments": testImportAccountID + "/" + testImportQueueID + "/" + testImportConsumerID + "/extra",
		"empty":             "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var requests atomic.Int32
			server := consumerAPI(t, workerConsumerResponse, &requests)
			defer server.Close()

			_, resp := importConsumer(t, server.URL, id)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("import of %q succeeded, want an invalid ID error", id)
			}
			if summary := resp.Diagnostics.Errors()[0].Summary(); summary != "invalid ID" {
				t.Errorf("error summary = %q, want %q", summary, "invalid ID")
			}
			if n := requests.Load(); n != 0 {
				t.Errorf("got %d requests for a bad ID, want 0", n)
			}
		})
	}
}

// The registry docs come from the generated docs page and the example it
// embeds. Both must keep saying import is supported.
func TestQueueConsumerImportDocs(t *testing.T) {
	t.Parallel()

	doc, err := os.ReadFile("../../../docs/resources/queue_consumer.md")
	if err != nil {
		t.Fatal(err)
	}
	example, err := os.ReadFile("../../../examples/resources/cloudflare_queue_consumer/import.sh")
	if err != nil {
		t.Fatal(err)
	}
	const want = "terraform import cloudflare_queue_consumer.example '<account_id>/<queue_id>/<consumer_id>'"
	for file, content := range map[string]string{"docs": string(doc), "import.sh": string(example)} {
		if !strings.Contains(content, want) {
			t.Errorf("%s does not show the import ID", file)
		}
	}
	if strings.Contains(string(doc), "does not currently support `terraform import`") {
		t.Error("docs still say the resource does not support terraform import")
	}
}

// A config with dead_letter_queue = "" must keep "" through create, update and
// refresh. The API returns "" for it, which import maps to null.
func TestQueueConsumerEmptyDeadLetterQueue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(httpConsumerResponse))
	}))
	defer server.Close()

	r, imported := importConsumer(t, server.URL, testImportAccountID+"/"+testImportQueueID+"/"+testImportConsumerID)
	if imported.Diagnostics.HasError() {
		t.Fatal(imported.Diagnostics)
	}
	state := imported.State
	if diags := state.SetAttribute(ctx, path.Root("dead_letter_queue"), ""); diags.HasError() {
		t.Fatal(diags)
	}
	plan := tfsdk.Plan{Schema: state.Schema, Raw: state.Raw}
	empty := func() tfsdk.State {
		return tfsdk.State{Schema: state.Schema, Raw: tftypes.NewValue(state.Schema.Type().TerraformType(ctx), nil)}
	}
	check := func(op string, got tfsdk.State) {
		t.Helper()
		var dlq types.String
		if diags := got.GetAttribute(ctx, path.Root("dead_letter_queue"), &dlq); diags.HasError() {
			t.Fatal(diags)
		}
		if dlq.IsNull() || dlq.ValueString() != "" {
			t.Errorf("%s: dead_letter_queue = %v, want \"\"", op, dlq)
		}
	}

	createResp := &resource.CreateResponse{State: empty()}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatal(createResp.Diagnostics)
	}
	check("create", createResp.State)

	updateResp := &resource.UpdateResponse{State: empty()}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	check("update", updateResp.State)

	readResp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatal(readResp.Diagnostics)
	}
	check("read", readResp.State)
}
