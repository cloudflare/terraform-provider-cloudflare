package hyperdrive_config_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/hyperdrive_config"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	hyperdriveTestAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	hyperdriveTestID        = "7b14f3b5a6aa4a8c9e0f1d2c3b4a5968"
	hyperdriveTestTypeName  = "cloudflare_hyperdrive_config"
)

type hyperdriveTestProvider struct{ baseURL string }

func (p *hyperdriveTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (p *hyperdriveTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}
func (p *hyperdriveTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}
func (p *hyperdriveTestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{hyperdrive_config.NewResource}
}
func (p *hyperdriveTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// fakeHyperdriveAPI mirrors sqc-config: the response never includes the
// password or access_client_secret, always includes an mtls object (empty
// when no certificates are bound), and every write bumps modified_on.
type fakeHyperdriveAPI struct {
	mu     sync.Mutex
	config map[string]any
	writes int
}

func newFakeHyperdriveAPI(t *testing.T, initial map[string]any) *httptest.Server {
	t.Helper()
	api := &fakeHyperdriveAPI{config: initial}
	if initial != nil {
		api.writes = 1
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		collection := "/accounts/" + hyperdriveTestAccountID + "/hyperdrive/configs"
		switch {
		case r.Method == http.MethodPost && r.URL.Path == collection,
			r.Method == http.MethodPut && r.URL.Path == collection+"/"+hyperdriveTestID:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			api.writes++
			api.config = map[string]any{"name": body["name"], "origin": body["origin"], "caching": body["caching"], "mtls": body["mtls"], "origin_connection_limit": body["origin_connection_limit"]}
		case r.Method == http.MethodGet && r.URL.Path == collection+"/"+hyperdriveTestID:
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if api.config == nil {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"success":false,"errors":[{"code":2001,"message":"not found"}],"messages":[],"result":null}`)
			return
		}
		origin := map[string]any{}
		if in, ok := api.config["origin"].(map[string]any); ok {
			for k, v := range in {
				if k != "password" && k != "access_client_secret" && v != nil {
					origin[k] = v
				}
			}
		}
		caching := map[string]any{"disabled": false}
		if in, ok := api.config["caching"].(map[string]any); ok {
			for k, v := range in {
				if v != nil {
					caching[k] = v
				}
			}
		}
		mtls := map[string]any{}
		if in, ok := api.config["mtls"].(map[string]any); ok {
			for k, v := range in {
				if v != nil {
					mtls[k] = v
				}
			}
		}
		limit := api.config["origin_connection_limit"]
		if limit == nil {
			limit = 60
		}
		result := map[string]any{
			"id":                      hyperdriveTestID,
			"name":                    api.config["name"],
			"origin":                  origin,
			"origin_connection_limit": limit,
			"caching":                 caching,
			"mtls":                    mtls,
			"created_on":              "2026-11-01T10:00:00Z",
			"modified_on":             fmt.Sprintf("2026-11-01T10:00:%02dZ", api.writes),
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// hyperdriveProtocol drives the provider over the plugin protocol, standing in
// for Terraform core: it builds the proposed new state, plans, applies, and
// enforces core's rule that applied values match every known planned value.
type hyperdriveProtocol struct {
	t      *testing.T
	ctx    context.Context
	server tfprotov6.ProviderServer
	typ    tftypes.Type
	empty  tfsdk.State
}

func newHyperdriveProtocol(t *testing.T, baseURL string) *hyperdriveProtocol {
	t.Helper()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(&hyperdriveTestProvider{baseURL: baseURL})()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{}); err != nil {
		t.Fatal(err)
	}
	providerConfig, err := tfprotov6.NewDynamicValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	configured, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{TerraformVersion: "1.15.0", Config: &providerConfig})
	if err != nil || len(configured.Diagnostics) > 0 {
		t.Fatalf("configure provider: %v %v", err, configured.Diagnostics)
	}
	schema := hyperdrive_config.ResourceSchema(ctx)
	typ := schema.Type().TerraformType(ctx)
	return &hyperdriveProtocol{t: t, ctx: ctx, server: server, typ: typ, empty: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(typ, nil)}}
}

func (h *hyperdriveProtocol) config(m *hyperdrive_config.HyperdriveConfigModel) tftypes.Value {
	h.t.Helper()
	s := h.empty
	if diags := s.Set(h.ctx, m); diags.HasError() {
		h.t.Fatalf("build config: %v", diags)
	}
	return s.Raw
}

func (h *hyperdriveProtocol) dynamic(v tftypes.Value) *tfprotov6.DynamicValue {
	h.t.Helper()
	dv, err := tfprotov6.NewDynamicValue(h.typ, v)
	if err != nil {
		h.t.Fatal(err)
	}
	return &dv
}

func (h *hyperdriveProtocol) value(dv *tfprotov6.DynamicValue) tftypes.Value {
	h.t.Helper()
	v, err := dv.Unmarshal(h.typ)
	if err != nil {
		h.t.Fatal(err)
	}
	return v
}

func requireNoDiags(t *testing.T, step string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", step, d.Summary, d.Detail)
		}
	}
}

// proposedNew follows Terraform core's objchange.ProposedNew for this schema:
// every nested attribute is non-computed and takes the config value, and the
// top-level computed-only attributes keep their prior value.
func (h *hyperdriveProtocol) proposedNew(prior, config tftypes.Value) tftypes.Value {
	h.t.Helper()
	var attrs map[string]tftypes.Value
	if err := config.As(&attrs); err != nil {
		h.t.Fatal(err)
	}
	// As shares the config's underlying map, so copy before editing.
	cfg := make(map[string]tftypes.Value, len(attrs))
	for k, v := range attrs {
		cfg[k] = v
	}
	var old map[string]tftypes.Value
	if !prior.IsNull() {
		if err := prior.As(&old); err != nil {
			h.t.Fatal(err)
		}
	}
	for _, name := range []string{"id", "created_on", "modified_on", "restarted_on"} {
		if old != nil {
			cfg[name] = old[name]
		}
	}
	return tftypes.NewValue(h.typ, cfg)
}

func (h *hyperdriveProtocol) plan(prior, config tftypes.Value) tftypes.Value {
	h.t.Helper()
	resp, err := h.server.PlanResourceChange(h.ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         hyperdriveTestTypeName,
		PriorState:       h.dynamic(prior),
		ProposedNewState: h.dynamic(h.proposedNew(prior, config)),
		Config:           h.dynamic(config),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	requireNoDiags(h.t, "plan", resp.Diagnostics)
	return h.value(resp.PlannedState)
}

func (h *hyperdriveProtocol) apply(prior, planned, config tftypes.Value) tftypes.Value {
	h.t.Helper()
	resp, err := h.server.ApplyResourceChange(h.ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     hyperdriveTestTypeName,
		PriorState:   h.dynamic(prior),
		PlannedState: h.dynamic(planned),
		Config:       h.dynamic(config),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	requireNoDiags(h.t, "apply", resp.Diagnostics)
	applied := h.value(resp.NewState)
	if problems := inconsistencies(h.t, planned, applied); len(problems) > 0 {
		h.t.Fatalf("Provider produced inconsistent result after apply:\n%s", strings.Join(problems, "\n"))
	}
	return applied
}

func (h *hyperdriveProtocol) read(state tftypes.Value) tftypes.Value {
	h.t.Helper()
	resp, err := h.server.ReadResource(h.ctx, &tfprotov6.ReadResourceRequest{TypeName: hyperdriveTestTypeName, CurrentState: h.dynamic(state)})
	if err != nil {
		h.t.Fatal(err)
	}
	requireNoDiags(h.t, "read", resp.Diagnostics)
	return h.value(resp.NewState)
}

func (h *hyperdriveProtocol) importAndRead(id string) tftypes.Value {
	h.t.Helper()
	resp, err := h.server.ImportResourceState(h.ctx, &tfprotov6.ImportResourceStateRequest{TypeName: hyperdriveTestTypeName, ID: id})
	if err != nil {
		h.t.Fatal(err)
	}
	requireNoDiags(h.t, "import", resp.Diagnostics)
	if len(resp.ImportedResources) != 1 {
		h.t.Fatalf("imported %d resources, want 1", len(resp.ImportedResources))
	}
	return h.read(h.value(resp.ImportedResources[0].State))
}

// update plans config against the refreshed state, requires a planned
// update, applies it and returns the refreshed result.
func (h *hyperdriveProtocol) update(prior, config tftypes.Value) tftypes.Value {
	h.t.Helper()
	planned := h.plan(prior, config)
	if planned.Equal(prior) {
		h.t.Fatal("want a planned update, got an empty plan")
	}
	return h.read(h.apply(prior, planned, config))
}

func (h *hyperdriveProtocol) create(config tftypes.Value) tftypes.Value {
	h.t.Helper()
	null := tftypes.NewValue(h.typ, nil)
	return h.read(h.apply(null, h.plan(null, config), config))
}

// requireEmptyPlan checks that config against the refreshed state plans no change.
func (h *hyperdriveProtocol) requireEmptyPlan(prior, config tftypes.Value) {
	h.t.Helper()
	planned := h.plan(prior, config)
	if !planned.Equal(prior) {
		h.t.Fatalf("want an empty plan:\n%s", strings.Join(inconsistencies(h.t, planned, prior), "\n"))
	}
}

// inconsistencies lists every known planned value that the applied state does
// not match, the check Terraform core makes after ApplyResourceChange.
func inconsistencies(t *testing.T, planned, applied tftypes.Value) []string {
	t.Helper()
	var problems []string
	_ = tftypes.Walk(planned, func(path *tftypes.AttributePath, want tftypes.Value) (bool, error) {
		if !want.IsKnown() {
			return false, nil
		}
		raw, _, err := tftypes.WalkAttributePath(applied, path)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: was %v, but now absent", path, want))
			return false, nil
		}
		got, ok := raw.(tftypes.Value)
		if !ok {
			t.Fatalf("%s: applied value is %T, want tftypes.Value", path, raw)
		}
		if want.IsNull() || got.IsNull() || want.Type().Is(tftypes.String) || want.Type().Is(tftypes.Number) || want.Type().Is(tftypes.Bool) {
			if !want.Equal(got) {
				problems = append(problems, fmt.Sprintf("%s: was %v, but now %v", path, want, got))
			}
			return false, nil
		}
		return true, nil
	})
	return problems
}

func hostConfig(password string, mtls *hyperdrive_config.HyperdriveConfigMTLSModel) *hyperdrive_config.HyperdriveConfigModel {
	return &hyperdrive_config.HyperdriveConfigModel{
		AccountID: types.StringValue(hyperdriveTestAccountID),
		Name:      types.StringValue("example"),
		Origin: &hyperdrive_config.HyperdriveConfigOriginModel{
			Database: types.StringValue("example"),
			Host:     types.StringValue("db.example.com"),
			Port:     types.Int64Value(5432),
			Password: types.StringValue(password),
			Scheme:   types.StringValue("postgres"),
			User:     types.StringValue("example"),
		},
		Caching: &hyperdrive_config.HyperdriveConfigCachingModel{Disabled: types.BoolValue(false)},
		MTLS:    mtls,
	}
}

// Each change below runs Update, and the API returns a new modified_on, so
// the plan must leave modified_on unknown. A repeat plan must stay empty.
func TestHyperdriveConfigUpdateModifiedOnConsistent(t *testing.T) {
	t.Run("mtls {} to null", func(t *testing.T) {
		h := newHyperdriveProtocol(t, newFakeHyperdriveAPI(t, nil).URL)
		withEmptyMTLS := h.config(hostConfig("password", &hyperdrive_config.HyperdriveConfigMTLSModel{}))
		state := h.create(withEmptyMTLS)
		h.requireEmptyPlan(state, withEmptyMTLS)

		withoutMTLS := h.config(hostConfig("password", nil))
		state = h.update(state, withoutMTLS)
		h.requireEmptyPlan(state, withoutMTLS)
	})

	// The origin cases follow GitHub PR #7290 by @Linear27.
	for name, change := range map[string]func(o *hyperdrive_config.HyperdriveConfigOriginModel){
		"password only": func(o *hyperdrive_config.HyperdriveConfigOriginModel) {
			o.Password = types.StringValue("second-password")
		},
		"access_client_secret only": func(o *hyperdrive_config.HyperdriveConfigOriginModel) {
			o.AccessClientSecret = types.StringValue("second-secret")
		},
		"service_id only": func(o *hyperdrive_config.HyperdriveConfigOriginModel) {
			o.ServiceID = types.StringValue("d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9")
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHyperdriveProtocol(t, newFakeHyperdriveAPI(t, nil).URL)
			initial := hostConfig("first-password", nil)
			initial.Origin.AccessClientID = types.StringValue("client-id.access")
			initial.Origin.AccessClientSecret = types.StringValue("first-secret")
			if name == "service_id only" {
				initial.Origin.Host, initial.Origin.Port = types.StringNull(), types.Int64Null()
				initial.Origin.AccessClientID, initial.Origin.AccessClientSecret = types.StringNull(), types.StringNull()
				initial.Origin.ServiceID = types.StringValue("c3f4e5d6a7b8c9d0e1f2a3b4c5d6e7f8")
			}
			first := h.config(initial)
			state := h.create(first)
			h.requireEmptyPlan(state, first)

			change(initial.Origin)
			second := h.config(initial)
			state = h.update(state, second)
			h.requireEmptyPlan(state, second)
		})
	}
}

// The reported case (GitHub #7258): an imported VPC Service origin has an
// empty mtls object and no password in state.
func TestHyperdriveConfigImportedServiceOriginUpdate(t *testing.T) {
	api := newFakeHyperdriveAPI(t, map[string]any{
		"name":                    "example",
		"origin":                  map[string]any{"database": "example", "scheme": "postgresql", "user": "example", "service_id": "c3f4e5d6a7b8c9d0e1f2a3b4c5d6e7f8"},
		"caching":                 map[string]any{"disabled": false},
		"origin_connection_limit": 20,
	})
	h := newHyperdriveProtocol(t, api.URL)

	config := h.config(&hyperdrive_config.HyperdriveConfigModel{
		AccountID: types.StringValue(hyperdriveTestAccountID),
		Name:      types.StringValue("example"),
		Origin: &hyperdrive_config.HyperdriveConfigOriginModel{
			Database:  types.StringValue("example"),
			Password:  types.StringValue("database-password"),
			Scheme:    types.StringValue("postgresql"),
			User:      types.StringValue("example"),
			ServiceID: types.StringValue("c3f4e5d6a7b8c9d0e1f2a3b4c5d6e7f8"),
		},
		Caching:               &hyperdrive_config.HyperdriveConfigCachingModel{Disabled: types.BoolValue(false)},
		OriginConnectionLimit: types.Int64Value(20),
	})

	state := h.importAndRead(hyperdriveTestAccountID + "/" + hyperdriveTestID)
	state = h.update(state, config)
	h.requireEmptyPlan(state, config)
}
