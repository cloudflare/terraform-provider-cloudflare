package workers_script

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// State written by v5 releases up to schema version 500, when outbound params
// were a list of strings. run_worker_first is a dynamic attribute, stored with
// its type, and removed_attribute stands in for an attribute a later schema
// dropped.
const outboundParamsStringState = `{
	"id": "dispatcher",
	"script_name": "dispatcher",
	"account_id": "0123456789abcdef0123456789abcdef",
	"content": "export default { fetch() { return new Response('ok') } }",
	"main_module": "worker.js",
	"compatibility_date": "2024-01-01",
	"etag": "etag-1",
	"bindings": [
		{"type": "dispatch_namespace", "name": "SITES", "namespace": "ns", "outbound": {"params": ["site", "script"], "worker": {"service": "out", "environment": "production"}}},
		{"type": "dispatch_namespace", "name": "PLAIN", "namespace": "ns", "outbound": {"params": null, "worker": {"service": "out"}}},
		{"type": "plain_text", "name": "GREETING", "text": "hello"}
	],
	"assets": {"config": {"run_worker_first": {"value": ["/api/*"], "type": ["list", "string"]}}},
	"removed_attribute": "x"
}`

func outboundParamNames(t *testing.T, outbound *WorkersScriptMetadataBindingsOutboundModel) []string {
	t.Helper()
	if outbound == nil || outbound.Params == nil {
		return nil
	}
	names := []string{}
	for _, p := range *outbound.Params {
		if p == nil {
			t.Fatalf("params has a null element")
		}
		names = append(names, p.Name.ValueString())
	}
	return names
}

// runUpgrader calls a state upgrader the way the framework does: when it sets
// a PriorSchema, the raw state is decoded against it first, and a decode
// failure stops the upgrade.
func runUpgrader(t *testing.T, ctx context.Context, upgrader resource.StateUpgrader, rawJSON string) tfsdk.State {
	t.Helper()
	rawState := &tfprotov6.RawState{JSON: []byte(rawJSON)}
	req := resource.UpgradeStateRequest{RawState: rawState}
	if upgrader.PriorSchema != nil {
		value, err := rawState.UnmarshalWithOpts(upgrader.PriorSchema.Type().TerraformType(ctx), tfprotov6.UnmarshalOpts{ValueFromJSONOpts: tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true}})
		if err != nil {
			t.Fatalf("the framework can't decode the prior state: %v", err)
		}
		req.State = &tfsdk.State{Schema: *upgrader.PriorSchema, Raw: value}
	}
	resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	upgrader.StateUpgrader(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}
	return resp.State
}

func TestUpgradeStateConvertsOutboundParamsToObjects(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	if v := ResourceSchema(ctx).Version; v != 501 {
		t.Fatalf("schema version = %d, want 501: state at 500 holds outbound params as strings and needs the upgrader", v)
	}
	upgraders := (&WorkersScriptResource{}).UpgradeState(ctx)

	for _, version := range []int64{1, 2, 500} {
		t.Run(fmt.Sprintf("version %d", version), func(t *testing.T) {
			t.Parallel()

			upgrader, ok := upgraders[version]
			if !ok {
				t.Fatalf("no state upgrader for version %d", version)
			}
			state := runUpgrader(t, ctx, upgrader, outboundParamsStringState)

			var got WorkersScriptModel
			if diags := state.Get(ctx, &got); diags.HasError() {
				t.Fatalf("decode upgraded state: %v", diags)
			}
			bindings, diags := got.Bindings.AsStructSliceT(ctx)
			if diags.HasError() || len(bindings) != 3 {
				t.Fatalf("bindings = %+v (%v), want 3", bindings, diags)
			}

			if names := outboundParamNames(t, bindings[0].Outbound); !reflect.DeepEqual(names, []string{"site", "script"}) {
				t.Errorf("bindings[0].outbound.params names = %v, want [site script]", names)
			}
			worker := bindings[0].Outbound.Worker
			if worker == nil || worker.Service.ValueString() != "out" || worker.Environment.ValueString() != "production" || !worker.Entrypoint.IsNull() {
				t.Errorf("bindings[0].outbound.worker = %+v, want service out, environment production, entrypoint null", worker)
			}
			if bindings[1].Outbound == nil || bindings[1].Outbound.Params != nil {
				t.Errorf("bindings[1].outbound = %+v, want null params", bindings[1].Outbound)
			}
			if bindings[2].Text.ValueString() != "hello" {
				t.Errorf("bindings[2].text = %s, want hello", bindings[2].Text)
			}
			if got.ScriptName.ValueString() != "dispatcher" || got.Etag.ValueString() != "etag-1" || got.MainModule.ValueString() != "worker.js" {
				t.Errorf("script_name, etag, main_module = %s, %s, %s; want them kept", got.ScriptName, got.Etag, got.MainModule)
			}
			if got.Assets == nil || got.Assets.Config == nil || !strings.Contains(got.Assets.Config.RunWorkerFirst.String(), "/api/*") {
				t.Errorf("assets.config.run_worker_first was not kept: %+v", got.Assets)
			}
		})
	}
}

// V5 state at version 0, from before run_worker_first became dynamic, with
// outbound params as strings.
const outboundParamsV5V0State = `{
	"id": "dispatcher",
	"script_name": "dispatcher",
	"account_id": "0123456789abcdef0123456789abcdef",
	"content": "export default { fetch() { return new Response('ok') } }",
	"main_module": "worker.js",
	"bindings": [
		{"type": "dispatch_namespace", "name": "SITES", "namespace": "ns", "outbound": {"params": ["site"], "worker": {"service": "out"}}}
	],
	"assets": {"config": {"run_worker_first": true}},
	"placement": null
}`

func TestUpgradeStateFromV0ConvertsOutboundParams(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	upgrader := (&WorkersScriptResource{}).UpgradeState(ctx)[0]
	state := runUpgrader(t, ctx, upgrader, outboundParamsV5V0State)

	var got WorkersScriptModel
	if diags := state.Get(ctx, &got); diags.HasError() {
		t.Fatalf("decode upgraded state: %v", diags)
	}
	bindings, diags := got.Bindings.AsStructSliceT(ctx)
	if diags.HasError() || len(bindings) != 1 {
		t.Fatalf("bindings = %+v (%v), want 1", bindings, diags)
	}
	if names := outboundParamNames(t, bindings[0].Outbound); !reflect.DeepEqual(names, []string{"site"}) {
		t.Errorf("outbound.params names = %v, want [site]", names)
	}
	if got.Assets == nil || got.Assets.Config == nil || !strings.Contains(got.Assets.Config.RunWorkerFirst.String(), "true") {
		t.Errorf("assets.config.run_worker_first was not carried over: %+v", got.Assets)
	}
}

func TestConvertOutboundParamsJSONIsIdempotent(t *testing.T) {
	t.Parallel()

	once, n, err := convertOutboundParamsJSON([]byte(outboundParamsStringState))
	if err != nil || n != 2 {
		t.Fatalf("first conversion: converted %d, err %v; want 2, nil", n, err)
	}
	twice, n, err := convertOutboundParamsJSON(once)
	if err != nil || n != 0 || !bytes.Equal(once, twice) {
		t.Fatalf("second conversion changed the state: converted %d, err %v", n, err)
	}
}

const (
	outboundTestAccountID  = "0123456789abcdef0123456789abcdef"
	outboundTestScriptName = "dispatcher"
	outboundTestModule     = `export default { fetch() { return new Response("ok"); } };`
)

// The bindings the settings endpoint returns, the way the Workers API does,
// with outbound params as {name} objects. They differ from what the test
// uploads, so a value can only reach state by decoding this response.
const outboundSettingsBindings = `[{"type":"dispatch_namespace","name":"TENANTS","namespace":"tenants","outbound":{"params":[{"name":"tenant"},{"name":"plan"}],"worker":{"service":"outbound-prod","environment":"production","entrypoint":"OutboundEntry"}}}]`

// fakeOutboundScriptsAPI serves the script upload and the reads the resource
// makes.
type fakeOutboundScriptsAPI struct {
	mu      sync.Mutex
	uploads []map[string]any
}

func (a *fakeOutboundScriptsAPI) serveHTTP(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()

		envelope := func(result any) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
		}
		script := "/accounts/" + outboundTestAccountID + "/workers/scripts/" + outboundTestScriptName
		switch {
		case r.Method == http.MethodPut && r.URL.Path == script:
			_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mr := multipart.NewReader(r.Body, params["boundary"])
			var metadata map[string]any
			for {
				p, err := mr.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				if p.FormName() == "metadata" {
					if err := json.NewDecoder(p).Decode(&metadata); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
				}
			}
			// The API rejects outbound params that aren't {name} objects
			// with error 10006.
			for _, b := range asSlice(metadata["bindings"]) {
				outbound, _ := asMap(b)["outbound"].(map[string]any)
				for _, p := range asSlice(outbound["params"]) {
					if _, ok := p.(map[string]any); !ok {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusBadRequest)
						fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":10006,"message":"binding must have outbound specified as type: {worker: {service: string, environment?: string}, params: {name: string}[]}"}],"messages":[]}`)
						return
					}
				}
			}
			a.uploads = append(a.uploads, metadata)
			envelope(map[string]any{
				"id":                 outboundTestScriptName,
				"etag":               fmt.Sprintf("etag-%d", len(a.uploads)),
				"handlers":           []any{"fetch"},
				"named_handlers":     []any{},
				"created_on":         "2026-11-21T12:00:00Z",
				"modified_on":        fmt.Sprintf("2026-11-21T12:%02d:00Z", len(a.uploads)),
				"usage_model":        "standard",
				"compatibility_date": metadata["compatibility_date"],
				"logpush":            false,
				"has_assets":         false,
				"has_modules":        true,
				"startup_time_ms":    3,
				"last_deployed_from": "api",
				"placement":          map[string]any{},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/"+outboundTestAccountID+"/workers/services/"+outboundTestScriptName:
			envelope(map[string]any{
				"id": outboundTestScriptName,
				"default_environment": map[string]any{
					"environment": "production",
					"script":      map[string]any{"id": outboundTestScriptName, "etag": fmt.Sprintf("etag-%d", len(a.uploads)), "handlers": []any{"fetch"}},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == script+"/settings":
			var bindings []any
			if err := json.Unmarshal([]byte(outboundSettingsBindings), &bindings); err != nil {
				t.Errorf("settings fixture: %v", err)
			}
			envelope(map[string]any{
				"compatibility_date":  "2024-01-01",
				"compatibility_flags": []any{},
				"bindings":            bindings,
				"usage_model":         "standard",
				"tags":                []any{},
				"tail_consumers":      []any{},
				"logpush":             false,
				"placement":           map[string]any{},
			})
		case r.Method == http.MethodGet && r.URL.Path == script+"/content/v2":
			var body bytes.Buffer
			mw := multipart.NewWriter(&body)
			pw, _ := mw.CreatePart(map[string][]string{
				"Content-Disposition": {`form-data; name="worker.js"; filename="worker.js"`},
				"Content-Type":        {"application/javascript+module"},
			})
			pw.Write([]byte(outboundTestModule))
			mw.Close()
			w.Header().Set("CF-Entrypoint", "worker.js")
			w.Header().Set("Content-Type", mw.FormDataContentType())
			w.Write(body.Bytes())
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func outboundPlan(t *testing.T, ctx context.Context, params string) tfsdk.Plan {
	t.Helper()
	s := ResourceSchema(ctx)
	raw := fmt.Sprintf(`{
		"account_id": %q,
		"script_name": %q,
		"content": %q,
		"main_module": "worker.js",
		"compatibility_date": "2024-01-01",
		"bindings": [
			{"type": "dispatch_namespace", "name": "SITES", "namespace": "ns", "outbound": {"params": %s, "worker": {"service": "out", "environment": "production", "entrypoint": "Outbound"}}}
		]
	}`, outboundTestAccountID, outboundTestScriptName, outboundTestModule, params)
	value, err := tftypes.ValueFromJSONWithOpts([]byte(raw), s.Type().TerraformType(ctx), tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	return tfsdk.Plan{Schema: s, Raw: value}
}

func lastUploadOutbound(t *testing.T, api *fakeOutboundScriptsAPI) any {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.uploads) == 0 {
		t.Fatalf("no script upload was sent")
	}
	bindings := asSlice(api.uploads[len(api.uploads)-1]["bindings"])
	if len(bindings) != 1 {
		t.Fatalf("upload bindings = %v, want 1", bindings)
	}
	return asMap(bindings[0])["outbound"]
}

func stateOutbound(t *testing.T, ctx context.Context, state tfsdk.State) *WorkersScriptMetadataBindingsOutboundModel {
	t.Helper()
	var got WorkersScriptModel
	if diags := state.Get(ctx, &got); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	bindings, diags := got.Bindings.AsStructSliceT(ctx)
	if diags.HasError() || len(bindings) != 1 {
		t.Fatalf("state bindings = %+v (%v), want 1", bindings, diags)
	}
	return bindings[0].Outbound
}

func TestOutboundParamsAndEntrypointRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	api := &fakeOutboundScriptsAPI{}
	server := httptest.NewServer(api.serveHTTP(t))
	defer server.Close()
	r := &WorkersScriptResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
	s := ResourceSchema(ctx)

	// Create sends params as {name} objects and the worker entrypoint.
	plan := outboundPlan(t, ctx, `[{"name": "site"}, {"name": "script"}]`)
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: plan, Config: tfsdk.Config{Schema: s, Raw: plan.Raw}}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create failed: %v", createResp.Diagnostics)
	}
	wantCreate := map[string]any{
		"params": []any{map[string]any{"name": "site"}, map[string]any{"name": "script"}},
		"worker": map[string]any{"service": "out", "environment": "production", "entrypoint": "Outbound"},
	}
	if got := lastUploadOutbound(t, api); !reflect.DeepEqual(got, wantCreate) {
		t.Errorf("create sent outbound %v, want %v", got, wantCreate)
	}

	// Update sends the changed params as {name} objects.
	plan = outboundPlan(t, ctx, `[{"name": "site"}]`)
	updateResp := resource.UpdateResponse{State: createResp.State}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, Config: tfsdk.Config{Schema: s, Raw: plan.Raw}, State: createResp.State}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("update failed: %v", updateResp.Diagnostics)
	}
	wantUpdate := map[string]any{
		"params": []any{map[string]any{"name": "site"}},
		"worker": map[string]any{"service": "out", "environment": "production", "entrypoint": "Outbound"},
	}
	if got := lastUploadOutbound(t, api); !reflect.DeepEqual(got, wantUpdate) {
		t.Errorf("update sent outbound %v, want %v", got, wantUpdate)
	}
	if names := outboundParamNames(t, stateOutbound(t, ctx, updateResp.State)); !reflect.DeepEqual(names, []string{"site"}) {
		t.Errorf("params after update = %v, want [site]", names)
	}

	// Read decodes the API's {name} objects and entrypoint. It starts from
	// state without bindings, as after an import, so the bindings come only
	// from the settings response.
	readState := updateResp.State
	if diags := readState.SetAttribute(ctx, path.Root("bindings"), customfield.NullObjectList[WorkersScriptMetadataBindingsModel](ctx)); diags.HasError() {
		t.Fatalf("clear bindings: %v", diags)
	}
	readResp := resource.ReadResponse{State: readState}
	r.Read(ctx, resource.ReadRequest{State: readState}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", readResp.Diagnostics)
	}
	var refreshed WorkersScriptModel
	if diags := readResp.State.Get(ctx, &refreshed); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	bindings, diags := refreshed.Bindings.AsStructSliceT(ctx)
	if diags.HasError() || len(bindings) != 1 || bindings[0].Name.ValueString() != "TENANTS" {
		t.Fatalf("bindings after read = %+v (%v), want the API's TENANTS binding", bindings, diags)
	}
	if names := outboundParamNames(t, bindings[0].Outbound); !reflect.DeepEqual(names, []string{"tenant", "plan"}) {
		t.Errorf("params after read = %v, want [tenant plan]", names)
	}
	worker := bindings[0].Outbound.Worker
	if worker == nil || worker.Entrypoint.ValueString() != "OutboundEntry" || worker.Service.ValueString() != "outbound-prod" {
		t.Errorf("worker after read = %+v, want service outbound-prod, entrypoint OutboundEntry", worker)
	}
}
