package worker_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/worker"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	deployedOnAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	deployedOnWorkerID  = "e8f70fdbc8b1fb0b8ddb1af166186758"
	deployedOnT1        = "2026-09-23T22:07:40Z"
	deployedOnT2        = "2026-09-23T22:32:38Z"
)

type workerTestProvider struct{ baseURL string }

func (p *workerTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (p *workerTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}
func (p *workerTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}
func (p *workerTestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{worker.NewResource}
}
func (p *workerTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// fakeWorkersAPI serves GET and PUT /accounts/{account_id}/workers/workers/{id}.
// deployed_on is the created_on of the Worker's latest deployment, which only
// a deploy (such as wrangler deploy) changes, never a settings update.
type fakeWorkersAPI struct {
	mu         sync.Mutex
	tags       []string
	updatedOn  string
	deployedOn string
	puts       int
}

func (a *fakeWorkersAPI) deploy(at string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.deployedOn = at
}

func (a *fakeWorkersAPI) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if r.URL.Path != "/accounts/"+deployedOnAccountID+"/workers/workers/"+deployedOnWorkerID {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
		case http.MethodPut:
			var body struct {
				Tags []string `json:"tags"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			a.puts++
			a.tags = body.Tags
			a.updatedOn = "2026-09-23T22:40:00Z"
		default:
			t.Errorf("unexpected method %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		tags := a.tags
		if tags == nil {
			tags = []string{}
		}
		result := map[string]any{
			"id":   deployedOnWorkerID,
			"name": "example",
			"tags": tags,
			"subdomain": map[string]any{
				"enabled":            true,
				"previews_enabled":   true,
				"url":                "https://example.my-subdomain.workers.dev",
				"preview_url_suffix": "example.my-subdomain.workers.dev",
			},
			"observability": map[string]any{
				"enabled":             false,
				"head_sampling_rate":  1,
				"issues":              nil,
				"redact_query_string": false,
				"logs": map[string]any{
					"enabled": false, "head_sampling_rate": 1, "invocation_logs": true, "persist": true, "destinations": []string{},
				},
				"traces": map[string]any{
					"enabled": false, "head_sampling_rate": 1, "persist": true, "destinations": []string{}, "propagation_policy": nil,
				},
			},
			"logpush":        false,
			"tail_consumers": []any{},
			"created_on":     "2026-09-01T12:00:00Z",
			"updated_on":     a.updatedOn,
			"deployed_on":    a.deployedOn,
			"references": map[string]any{
				"workers": []any{}, "domains": []any{}, "dispatch_namespace_outbounds": []any{}, "durable_objects": []any{}, "queues": []any{},
			},
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
	})
}

type workerProtocol struct {
	t      *testing.T
	server tfprotov6.ProviderServer
	typ    tftypes.Object
}

func newWorkerProtocol(t *testing.T, baseURL string) *workerProtocol {
	t.Helper()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(&workerTestProvider{baseURL: baseURL})()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{}); err != nil {
		t.Fatal(err)
	}
	providerConfig, err := tfprotov6.NewDynamicValue(tftypes.Object{}, tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	configured, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &providerConfig})
	if err != nil {
		t.Fatal(err)
	}
	checkProtocolDiagnostics(t, "configure", configured.Diagnostics)
	typ, ok := worker.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("worker schema type is %T, want tftypes.Object", worker.ResourceSchema(ctx).Type().TerraformType(ctx))
	}
	return &workerProtocol{t: t, server: server, typ: typ}
}

func checkProtocolDiagnostics(t *testing.T, step string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", step, d.Summary, d.Detail)
		}
	}
}

// object returns a cloudflare_worker value with every attribute null except
// the given ones.
func (p *workerProtocol) object(set map[string]tftypes.Value) tftypes.Value {
	attrs := make(map[string]tftypes.Value, len(p.typ.AttributeTypes))
	for name, typ := range p.typ.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	for name, v := range set {
		attrs[name] = v
	}
	return tftypes.NewValue(p.typ, attrs)
}

func (p *workerProtocol) dynamic(v tftypes.Value) *tfprotov6.DynamicValue {
	p.t.Helper()
	dv, err := tfprotov6.NewDynamicValue(p.typ, v)
	if err != nil {
		p.t.Fatal(err)
	}
	return &dv
}

func (p *workerProtocol) value(dv *tfprotov6.DynamicValue) tftypes.Value {
	p.t.Helper()
	v, err := dv.Unmarshal(p.typ)
	if err != nil {
		p.t.Fatal(err)
	}
	return v
}

func (p *workerProtocol) read(state tftypes.Value) tftypes.Value {
	p.t.Helper()
	resp, err := p.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName: "cloudflare_worker", CurrentState: p.dynamic(state),
	})
	if err != nil {
		p.t.Fatal(err)
	}
	checkProtocolDiagnostics(p.t, "read", resp.Diagnostics)
	return p.value(resp.NewState)
}

func (p *workerProtocol) plan(prior, config tftypes.Value) tftypes.Value {
	p.t.Helper()
	resp, err := p.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: "cloudflare_worker", PriorState: p.dynamic(prior), ProposedNewState: p.dynamic(proposedNewState(prior, config)), Config: p.dynamic(config),
	})
	if err != nil {
		p.t.Fatal(err)
	}
	checkProtocolDiagnostics(p.t, "plan", resp.Diagnostics)
	return p.value(resp.PlannedState)
}

func (p *workerProtocol) apply(prior, config, planned tftypes.Value) tftypes.Value {
	p.t.Helper()
	resp, err := p.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: "cloudflare_worker", PriorState: p.dynamic(prior), PlannedState: p.dynamic(planned), Config: p.dynamic(config),
	})
	if err != nil {
		p.t.Fatal(err)
	}
	checkProtocolDiagnostics(p.t, "apply", resp.Diagnostics)
	return p.value(resp.NewState)
}

// proposedNewState mirrors Terraform core for a top-level attribute: a value
// set in config wins, and a null one keeps the prior state.
func proposedNewState(prior, config tftypes.Value) tftypes.Value {
	var priorAttrs, configAttrs map[string]tftypes.Value
	_ = prior.As(&priorAttrs)
	_ = config.As(&configAttrs)
	proposed := make(map[string]tftypes.Value, len(configAttrs))
	for name, v := range configAttrs {
		if v.IsNull() {
			proposed[name] = priorAttrs[name]
		} else {
			proposed[name] = v
		}
	}
	return tftypes.NewValue(config.Type(), proposed)
}

// assertConsistent applies Terraform core's rule for "Provider produced
// inconsistent result after apply": every known planned value must be what
// apply returns.
func assertConsistent(t *testing.T, planned, applied tftypes.Value) {
	t.Helper()
	err := tftypes.Walk(planned, func(path *tftypes.AttributePath, v tftypes.Value) (bool, error) {
		if !v.IsFullyKnown() {
			return true, nil
		}
		got, _, err := tftypes.WalkAttributePath(applied, path)
		if err != nil {
			t.Errorf("%s: planned %s, missing after apply: %v", path, v, err)
			return false, nil
		}
		if gotValue, ok := got.(tftypes.Value); !ok || !gotValue.Equal(v) {
			t.Errorf("%s: was %s, but now %v", path, v, got)
		}
		return false, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func attr(t *testing.T, v tftypes.Value, name string) tftypes.Value {
	t.Helper()
	var attrs map[string]tftypes.Value
	if err := v.As(&attrs); err != nil {
		t.Fatal(err)
	}
	return attrs[name]
}

func workerConfig(p *workerProtocol, tags ...string) tftypes.Value {
	p.t.Helper()
	subdomainType, ok := p.typ.AttributeTypes["subdomain"].(tftypes.Object)
	if !ok {
		p.t.Fatalf("subdomain type is %T, want tftypes.Object", p.typ.AttributeTypes["subdomain"])
	}
	subdomain := map[string]tftypes.Value{}
	for name, typ := range subdomainType.AttributeTypes {
		subdomain[name] = tftypes.NewValue(typ, nil)
	}
	subdomain["enabled"] = tftypes.NewValue(tftypes.Bool, true)
	subdomain["previews_enabled"] = tftypes.NewValue(tftypes.Bool, true)
	set := map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, deployedOnAccountID),
		"name":       tftypes.NewValue(tftypes.String, "example"),
		"subdomain":  tftypes.NewValue(subdomainType, subdomain),
	}
	if tags != nil {
		elems := make([]tftypes.Value, len(tags))
		for i, tag := range tags {
			elems[i] = tftypes.NewValue(tftypes.String, tag)
		}
		set["tags"] = tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, elems)
	}
	return p.object(set)
}

// A wrangler deploy between plan and apply moves deployed_on. Applying the
// saved plan must accept the newer value instead of failing with
// "Provider produced inconsistent result after apply".
func TestWorkerDeployedOnChangesBetweenPlanAndApply(t *testing.T) {
	api := &fakeWorkersAPI{updatedOn: "2026-09-23T22:00:00Z", deployedOn: deployedOnT1}
	srv := httptest.NewServer(api.handler(t))
	defer srv.Close()
	p := newWorkerProtocol(t, srv.URL)

	prior := p.read(p.object(map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, deployedOnWorkerID),
		"account_id": tftypes.NewValue(tftypes.String, deployedOnAccountID),
		"name":       tftypes.NewValue(tftypes.String, "example"),
	}))
	if got := attr(t, prior, "deployed_on"); !got.Equal(tftypes.NewValue(tftypes.String, deployedOnT1)) {
		t.Fatalf("refreshed deployed_on = %s, want %s", got, deployedOnT1)
	}

	config := workerConfig(p, "ci")
	planned := p.plan(prior, config)
	if attr(t, planned, "deployed_on").IsKnown() {
		t.Errorf("deployed_on is planned as %s; an update must leave it unknown because a deploy can move it before apply", attr(t, planned, "deployed_on"))
	}

	api.deploy(deployedOnT2)
	applied := p.apply(prior, config, planned)
	if api.puts != 1 {
		t.Fatalf("PUT calls = %d, want 1", api.puts)
	}
	assertConsistent(t, planned, applied)
	if got := attr(t, applied, "deployed_on"); !got.Equal(tftypes.NewValue(tftypes.String, deployedOnT2)) {
		t.Errorf("applied deployed_on = %s, want %s", got, deployedOnT2)
	}
}

// With nothing to update, deployed_on keeps its state value, so the plan is
// empty rather than showing it as (known after apply).
func TestWorkerDeployedOnUnchangedPlanIsEmpty(t *testing.T) {
	api := &fakeWorkersAPI{updatedOn: "2026-09-23T22:00:00Z", deployedOn: deployedOnT1}
	srv := httptest.NewServer(api.handler(t))
	defer srv.Close()
	p := newWorkerProtocol(t, srv.URL)

	prior := p.read(p.object(map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, deployedOnWorkerID),
		"account_id": tftypes.NewValue(tftypes.String, deployedOnAccountID),
		"name":       tftypes.NewValue(tftypes.String, "example"),
	}))

	planned := p.plan(prior, workerConfig(p))
	if !planned.Equal(prior) {
		diffs, _ := prior.Diff(planned)
		for _, d := range diffs {
			t.Errorf("unchanged worker plans a change at %s: %v -> %v", d.Path, d.Value1, d.Value2)
		}
	}
}
