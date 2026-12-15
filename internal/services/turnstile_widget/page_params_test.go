// This file is intentionally NOT code-generated.

package turnstile_widget_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/turnstile_widget"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// These tests drive the provider over the Terraform protocol against a local
// API, so they need neither Cloudflare credentials nor a Terraform binary.
// They cover the list-only query params (page, per_page, order, direction,
// filter) that an earlier spec leaked onto the resource (APIX-1970, #7425).

const (
	pageParamsAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	pageParamsSitekey   = "0x4AAF00AAAABn0R22HWm-YUc"
	pageParamsTypeName  = "cloudflare_turnstile_widget"
)

type turnstileTestProvider struct{ baseURL string }

func (p *turnstileTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (p *turnstileTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}
func (p *turnstileTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}
func (p *turnstileTestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{turnstile_widget.NewResource}
}
func (p *turnstileTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// fakeTurnstileAPI serves the challenges-admin widget endpoints with the
// response shape of model.Widget in challenges-admin.
type fakeTurnstileAPI struct {
	mu            sync.Mutex
	widget        map[string]any
	createQueries []url.Values
}

func newFakeTurnstileAPI(t *testing.T, existing bool) (*fakeTurnstileAPI, string) {
	t.Helper()
	api := &fakeTurnstileAPI{}
	if existing {
		api.widget = apiWidget(map[string]any{
			"name":            "example",
			"domains":         []any{"example.com"},
			"mode":            "managed",
			"clearance_level": "no_clearance",
		})
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		collection := "/accounts/" + pageParamsAccountID + "/challenges/widgets"
		switch {
		case r.Method == http.MethodPost && r.URL.Path == collection:
			api.createQueries = append(api.createQueries, r.URL.Query())
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode create body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			api.widget = apiWidget(body)
			writeEnvelope(w, api.widget)
		case r.Method == http.MethodGet && r.URL.Path == collection+"/"+pageParamsSitekey:
			if api.widget == nil {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"success":false,"errors":[{"code":10001,"message":"not found"}],"messages":[],"result":null}`)
				return
			}
			writeEnvelope(w, api.widget)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"success":false,"errors":[{"code":7003,"message":"No route for the URI"}],"messages":[],"result":null}`)
		}
	}))
	t.Cleanup(server.Close)
	return api, server.URL
}

// apiWidget fills the server-side defaults the API applies on create.
func apiWidget(body map[string]any) map[string]any {
	domains := []any{}
	if ds, ok := body["domains"].([]any); ok {
		for _, d := range ds {
			if domain, ok := d.(string); ok {
				domains = append(domains, strings.ToLower(domain))
			}
		}
	}
	w := map[string]any{
		"sitekey":           pageParamsSitekey,
		"secret":            "0x4AAF00AAAABn0R22HWm098HVBjhdsYUc",
		"created_on":        "2026-09-01T10:00:00.123456Z",
		"modified_on":       "2026-09-01T10:00:00.123456Z",
		"name":              body["name"],
		"domains":           domains,
		"mode":              body["mode"],
		"bot_fight_mode":    false,
		"region":            "world",
		"offlabel":          false,
		"ephemeral_id":      false,
		"clearance_level":   "no_clearance",
		"deployed_via":      "api",
		"last_modified_via": "api",
	}
	for _, k := range []string{"bot_fight_mode", "region", "offlabel", "ephemeral_id", "clearance_level"} {
		if v, ok := body[k]; ok && v != nil {
			w[k] = v
		}
	}
	return w
}

func writeEnvelope(w http.ResponseWriter, result any) {
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

func turnstileProviderServer(t *testing.T, baseURL string) (tfprotov6.ProviderServer, *tfprotov6.Schema) {
	t.Helper()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(&turnstileTestProvider{baseURL: baseURL})()
	if err != nil {
		t.Fatal(err)
	}
	schemaResp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "GetProviderSchema", schemaResp.Diagnostics)
	providerType := schemaResp.Provider.ValueType()
	config := dynamicValue(t, providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{}))
	configureResp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{TerraformVersion: "1.16.5", Config: config})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "ConfigureProvider", configureResp.Diagnostics)
	return server, schemaResp.ResourceSchemas[pageParamsTypeName]
}

func requireNoDiags(t *testing.T, step string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		t.Errorf("%s: %s: %s: %s", step, d.Severity, d.Summary, d.Detail)
	}
	if t.Failed() {
		t.FailNow()
	}
}

func dynamicValue(t *testing.T, typ tftypes.Type, v tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(typ, v)
	if err != nil {
		t.Fatal(err)
	}
	return &dv
}

func decode(t *testing.T, typ tftypes.Type, dv *tfprotov6.DynamicValue) tftypes.Value {
	t.Helper()
	v, err := dv.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func attributes(t *testing.T, v tftypes.Value) map[string]tftypes.Value {
	t.Helper()
	var attrs map[string]tftypes.Value
	if err := v.As(&attrs); err != nil {
		t.Fatal(err)
	}
	return attrs
}

func objectType(t *testing.T, s *tfprotov6.Schema) tftypes.Object {
	t.Helper()
	typ, ok := s.ValueType().(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T, want tftypes.Object", s.ValueType())
	}
	return typ
}

// widgetConfig is the configuration from #7425.
func widgetConfig(t *testing.T, s *tfprotov6.Schema) tftypes.Value {
	t.Helper()
	typ := objectType(t, s)
	vals := make(map[string]tftypes.Value, len(typ.AttributeTypes))
	for name, at := range typ.AttributeTypes {
		vals[name] = tftypes.NewValue(at, nil)
	}
	vals["account_id"] = tftypes.NewValue(tftypes.String, pageParamsAccountID)
	vals["name"] = tftypes.NewValue(tftypes.String, "example")
	vals["domains"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "example.com")})
	vals["mode"] = tftypes.NewValue(tftypes.String, "managed")
	vals["clearance_level"] = tftypes.NewValue(tftypes.String, "no_clearance")
	vals["bot_fight_mode"] = tftypes.NewValue(tftypes.Bool, false)
	vals["ephemeral_id"] = tftypes.NewValue(tftypes.Bool, false)
	vals["offlabel"] = tftypes.NewValue(tftypes.Bool, false)
	vals["region"] = tftypes.NewValue(tftypes.String, "world")
	return tftypes.NewValue(typ, vals)
}

// proposedNewState mirrors Terraform core for a flat schema: configured
// values win, and unset computed attributes keep their prior value.
func proposedNewState(t *testing.T, s *tfprotov6.Schema, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	typ := objectType(t, s)
	cfg := attributes(t, config)
	var priorAttrs map[string]tftypes.Value
	if !prior.IsNull() {
		priorAttrs = attributes(t, prior)
	}
	vals := make(map[string]tftypes.Value, len(cfg))
	for _, attr := range s.Block.Attributes {
		v := cfg[attr.Name]
		if attr.Computed && v.IsNull() {
			if priorAttrs != nil {
				v = priorAttrs[attr.Name]
			} else {
				v = tftypes.NewValue(typ.AttributeTypes[attr.Name], nil)
			}
		}
		vals[attr.Name] = v
	}
	return tftypes.NewValue(typ, vals)
}

func planChange(t *testing.T, server tfprotov6.ProviderServer, s *tfprotov6.Schema, prior tftypes.Value) *tfprotov6.PlanResourceChangeResponse {
	t.Helper()
	typ := s.ValueType()
	config := widgetConfig(t, s)
	resp, err := server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         pageParamsTypeName,
		PriorState:       dynamicValue(t, typ, prior),
		ProposedNewState: dynamicValue(t, typ, proposedNewState(t, s, prior, config)),
		Config:           dynamicValue(t, typ, config),
	})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "PlanResourceChange", resp.Diagnostics)
	return resp
}

func requirePlanClean(t *testing.T, s *tfprotov6.Schema, prior tftypes.Value, plan *tfprotov6.PlanResourceChangeResponse) {
	t.Helper()
	planned := decode(t, s.ValueType(), plan.PlannedState)
	if planned.Equal(prior) {
		return
	}
	priorAttrs, plannedAttrs := attributes(t, prior), attributes(t, planned)
	for name, p := range plannedAttrs {
		if !p.Equal(priorAttrs[name]) {
			t.Errorf("plan changes %s: %s => %s", name, priorAttrs[name], p)
		}
	}
	t.FailNow()
}

// The resource schema must not carry the list operation's query params.
func TestTurnstileWidgetSchemaHasNoListParams(t *testing.T) {
	_, s := turnstileProviderServer(t, "http://127.0.0.1:0")
	for _, attr := range s.Block.Attributes {
		switch attr.Name {
		case "page", "per_page", "order", "direction", "filter":
			t.Errorf("resource schema still has list query param %q", attr.Name)
		}
	}
}

// State written before and after v5.26 must refresh and plan with no changes.
// Before v5.26 the state has no page or per_page; v5.26 through v5.28 wrote
// page = 1, per_page = 25 and null order, direction and filter.
func TestTurnstileWidgetPriorStatePlansClean(t *testing.T) {
	base := map[string]any{
		"id":                pageParamsSitekey,
		"sitekey":           pageParamsSitekey,
		"account_id":        pageParamsAccountID,
		"mode":              "managed",
		"name":              "example",
		"domains":           []any{"example.com"},
		"bot_fight_mode":    false,
		"clearance_level":   "no_clearance",
		"ephemeral_id":      false,
		"offlabel":          false,
		"region":            "world",
		"created_on":        "2026-09-01T10:00:00.123456Z",
		"deployed_via":      "api",
		"last_modified_via": "api",
		"modified_on":       "2026-09-01T10:00:00.123456Z",
		"secret":            "0x4AAF00AAAABn0R22HWm098HVBjhdsYUc",
	}
	cases := map[string]map[string]any{
		"pre_5_26_without_list_params": {},
		"5_26_with_list_params": {
			"page":      1,
			"per_page":  25,
			"order":     nil,
			"direction": nil,
			"filter":    nil,
		},
	}
	// Version 500 is the current schema version. Version 1 is v5 state from
	// before the migration framework, upgraded by v500.UpgradeFromV5.
	for name, extra := range cases {
		for _, version := range []int64{500, 1} {
			t.Run(fmt.Sprintf("%s/version_%d", name, version), func(t *testing.T) {
				testPriorStatePlansClean(t, base, extra, version)
			})
		}
	}
}

func testPriorStatePlansClean(t *testing.T, base, extra map[string]any, version int64) {
	_, baseURL := newFakeTurnstileAPI(t, true)
	server, s := turnstileProviderServer(t, baseURL)
	ctx := context.Background()
	typ := s.ValueType()

	attrs := make(map[string]any, len(base)+len(extra))
	for k, v := range base {
		attrs[k] = v
	}
	for k, v := range extra {
		attrs[k] = v
	}
	raw, err := json.Marshal(attrs)
	if err != nil {
		t.Fatal(err)
	}

	upgradeResp, err := server.UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
		TypeName: pageParamsTypeName,
		Version:  version,
		RawState: &tfprotov6.RawState{JSON: raw},
	})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "UpgradeResourceState", upgradeResp.Diagnostics)

	readResp, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName:     pageParamsTypeName,
		CurrentState: upgradeResp.UpgradedState,
	})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "ReadResource", readResp.Diagnostics)
	refreshed := decode(t, typ, readResp.NewState)

	requirePlanClean(t, s, refreshed, planChange(t, server, s, refreshed))
}

// Create must not send the list query params: the API ignores them on POST,
// and they only reached the request because the spec declared them on the path.
func TestTurnstileWidgetCreateSendsNoListParams(t *testing.T) {
	api, baseURL := newFakeTurnstileAPI(t, false)
	server, s := turnstileProviderServer(t, baseURL)
	ctx := context.Background()
	typ := s.ValueType()
	null := tftypes.NewValue(typ, nil)

	plan := planChange(t, server, s, null)
	applyResp, err := server.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     pageParamsTypeName,
		PriorState:   dynamicValue(t, typ, null),
		PlannedState: plan.PlannedState,
		Config:       dynamicValue(t, typ, widgetConfig(t, s)),
	})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "ApplyResourceChange", applyResp.Diagnostics)

	if len(api.createQueries) != 1 {
		t.Fatalf("got %d create requests, want 1", len(api.createQueries))
	}
	if q := api.createQueries[0]; len(q) != 0 {
		t.Errorf("create sent query params %q, want none", q.Encode())
	}

	created := decode(t, typ, applyResp.NewState)
	if got := attributes(t, created)["sitekey"]; !got.Equal(tftypes.NewValue(tftypes.String, pageParamsSitekey)) {
		t.Errorf("sitekey = %s, want %s", got, pageParamsSitekey)
	}
	requirePlanClean(t, s, created, planChange(t, server, s, created))
}

// Import must produce state that plans clean against the configuration.
func TestTurnstileWidgetImportPlansClean(t *testing.T) {
	_, baseURL := newFakeTurnstileAPI(t, true)
	server, s := turnstileProviderServer(t, baseURL)
	ctx := context.Background()
	typ := s.ValueType()

	importResp, err := server.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{
		TypeName: pageParamsTypeName,
		ID:       pageParamsAccountID + "/" + pageParamsSitekey,
	})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "ImportResourceState", importResp.Diagnostics)
	if len(importResp.ImportedResources) != 1 {
		t.Fatalf("got %d imported resources, want 1", len(importResp.ImportedResources))
	}

	readResp, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName:     pageParamsTypeName,
		CurrentState: importResp.ImportedResources[0].State,
	})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiags(t, "ReadResource", readResp.Diagnostics)
	imported := decode(t, typ, readResp.NewState)

	attrs := attributes(t, imported)
	for name, want := range map[string]string{"id": pageParamsSitekey, "sitekey": pageParamsSitekey, "account_id": pageParamsAccountID, "name": "example"} {
		if !attrs[name].Equal(tftypes.NewValue(tftypes.String, want)) {
			t.Errorf("%s = %s, want %q", name, attrs[name], want)
		}
	}
	requirePlanClean(t, s, imported, planChange(t, server, s, imported))
}
