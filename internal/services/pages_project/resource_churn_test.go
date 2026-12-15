package pages_project_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/pages_project"
)

const (
	churnAccountID   = "023e105f4ecef8ad9ca31a8372d0c353"
	churnProjectName = "example"
)

// fakePagesAPI serves one project the way the Pages API (cloudflare/ew/funfetti)
// does. A PATCH stores each binding it sends as given and deletes each one it
// sends as null, leaving the rest. An env var missing its type defaults to
// plain_text and one missing its value to "" (UpsertDeploymentBindings in
// internal/database/store/project/project.go). Responses blank secret values
// (EnvironmentVariableValue.MarshalJSON in
// internal/application/entity/deployment.go).
// pagesBindingMaps are the deployment config fields the Pages API patches one
// binding at a time (DeploymentConfig in internal/application/entity/deployment.go).
var pagesBindingMaps = map[string]bool{
	"env_vars": true, "kv_namespaces": true, "durable_object_namespaces": true,
	"d1_databases": true, "r2_buckets": true, "services": true,
	"queue_producers": true, "analytics_engine_datasets": true, "ai_bindings": true,
	"mtls_certificates": true, "vectorize_bindings": true, "browsers": true,
	"hyperdrive_bindings": true,
}

type fakePagesAPI struct {
	mu      sync.Mutex
	project map[string]any
	patches []map[string]any
}

func newFakePagesAPI(t *testing.T, project map[string]any) (*fakePagesAPI, *httptest.Server) {
	t.Helper()
	api := &fakePagesAPI{project: project}
	server := httptest.NewServer(http.HandlerFunc(api.serve(t)))
	t.Cleanup(server.Close)
	return api, server
}

func (api *fakePagesAPI) serve(t *testing.T) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()

		if req.URL.Path != "/accounts/"+churnAccountID+"/pages/projects/"+churnProjectName {
			t.Errorf("unexpected path %s", req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch req.Method {
		case http.MethodGet:
		case http.MethodPatch:
			raw, _ := io.ReadAll(req.Body)
			var body map[string]any
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("PATCH body is not JSON: %v", err)
				http.Error(w, "PATCH body is not JSON", http.StatusBadRequest)
				return
			}
			api.patches = append(api.patches, body)
			api.applyPatch(t, body)
		default:
			t.Errorf("unexpected method %s", req.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result":   api.response(),
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
		})
	}
}

func (api *fakePagesAPI) applyPatch(t *testing.T, body map[string]any) {
	t.Helper()
	if branch, ok := body["production_branch"].(string); ok {
		api.project["production_branch"] = branch
	}
	configs, _ := body["deployment_configs"].(map[string]any)
	storedConfigs, ok := api.project["deployment_configs"].(map[string]any)
	if !ok {
		t.Errorf("project deployment_configs is %T, want an object", api.project["deployment_configs"])
		return
	}
	for env, cfg := range configs {
		cfgMap, _ := cfg.(map[string]any)
		stored, ok := storedConfigs[env].(map[string]any)
		if !ok {
			t.Errorf("project deployment_configs.%s is %T, want an object", env, storedConfigs[env])
			continue
		}
		for field, value := range cfgMap {
			if !pagesBindingMaps[field] {
				stored[field] = value
				continue
			}
			sentBindings, ok := value.(map[string]any)
			if !ok {
				t.Errorf("PATCH %s %s is %T, want an object", env, field, value)
				continue
			}
			storedBindings, ok := stored[field].(map[string]any)
			if !ok {
				storedBindings = map[string]any{}
				stored[field] = storedBindings
			}
			for name, v := range sentBindings {
				if v == nil {
					delete(storedBindings, name)
					continue
				}
				sent, ok := v.(map[string]any)
				if !ok {
					t.Errorf("PATCH %s %s.%s is %T, want an object", env, field, name, v)
					continue
				}
				if field == "services" {
					// ServiceBindingValue.Environment is a plain string, so a
					// binding sent without one is stored and returned as "".
					stored := map[string]any{"environment": ""}
					for k, v := range sent {
						stored[k] = v
					}
					sent = stored
				}
				if field != "env_vars" {
					storedBindings[name] = sent
					continue
				}
				typ, _ := sent["type"].(string)
				if typ == "" {
					typ = "plain_text"
				}
				val, _ := sent["value"].(string)
				storedBindings[name] = map[string]any{"type": typ, "value": val}
			}
		}
	}
}

func (api *fakePagesAPI) response() map[string]any {
	raw, _ := json.Marshal(api.project)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	configs, _ := out["deployment_configs"].(map[string]any)
	for _, cfg := range configs {
		cfgMap, _ := cfg.(map[string]any)
		vars, _ := cfgMap["env_vars"].(map[string]any)
		for _, v := range vars {
			if ev, ok := v.(map[string]any); ok && ev["type"] == "secret_text" {
				ev["value"] = ""
			}
		}
	}
	return out
}

func (api *fakePagesAPI) storedEnvVar(env, name string) map[string]any {
	return api.storedBinding(env, "env_vars", name)
}

// storedBinding returns one binding the API stores, or nil when it has none.
func (api *fakePagesAPI) storedBinding(env, field, name string) map[string]any {
	api.mu.Lock()
	defer api.mu.Unlock()
	configs, _ := api.project["deployment_configs"].(map[string]any)
	cfg, _ := configs[env].(map[string]any)
	bindings, _ := cfg[field].(map[string]any)
	v, _ := bindings[name].(map[string]any)
	return v
}

func pagesDeploymentConfig(failOpen bool, envVars map[string]any) map[string]any {
	return map[string]any{
		"env_vars":                             envVars,
		"fail_open":                            failOpen,
		"always_use_latest_compatibility_date": false,
		"compatibility_date":                   "2024-09-23",
		"compatibility_flags":                  []any{},
		"build_image_major_version":            3,
		"usage_model":                          "standard",
	}
}

func pagesProjectJSON(production, preview map[string]any) map[string]any {
	return map[string]any{
		"id":                     "7b162ea7-7367-4d67-bcde-1160995d5ba6",
		"name":                   churnProjectName,
		"subdomain":              churnProjectName + ".pages.dev",
		"domains":                []any{churnProjectName + ".pages.dev"},
		"build_config":           map[string]any{},
		"deployment_configs":     map[string]any{"production": production, "preview": preview},
		"latest_deployment":      nil,
		"canonical_deployment":   nil,
		"created_on":             "2025-01-01T00:00:00Z",
		"production_branch":      "main",
		"production_script_name": "pages-worker--1234-production",
		"preview_script_name":    "pages-worker--1234-preview",
		"uses_functions":         false,
		"framework":              "",
		"framework_version":      "",
	}
}

func pagesDeploymentJSON(id, stage, status, modified string) map[string]any {
	return map[string]any{
		"id":           id,
		"short_id":     id[:8],
		"project_id":   "7b162ea7-7367-4d67-bcde-1160995d5ba6",
		"project_name": churnProjectName,
		"environment":  "production",
		"url":          "https://" + id[:8] + "." + churnProjectName + ".pages.dev",
		"created_on":   "2026-11-01T07:02:00Z",
		"modified_on":  modified,
		"aliases":      []any{},
		"latest_stage": map[string]any{"name": stage, "status": status, "started_on": "2026-11-01T07:02:00Z", "ended_on": nil},
		"env_vars":     map[string]any{},
		"stages":       []any{map[string]any{"name": stage, "status": status, "started_on": "2026-11-01T07:02:00Z", "ended_on": nil}},
		"build_config": map[string]any{"build_command": "npm run build", "destination_dir": "dist"},
		"source":       map[string]any{"type": "github", "config": map[string]any{"owner": "example-org", "repo_name": "example-repo"}},
		"deployment_trigger": map[string]any{
			"type":     "github:push",
			"metadata": map[string]any{"branch": "main", "commit_hash": "cf5a6f74", "commit_message": "deploy", "commit_dirty": false},
		},
		"is_skipped":        false,
		"uses_functions":    false,
		"production_branch": "main",
	}
}

func newPagesProjectResource(t *testing.T, baseURL string) *pages_project.PagesProjectResource {
	t.Helper()
	r, ok := pages_project.NewResource().(*pages_project.PagesProjectResource)
	if !ok {
		t.Fatalf("NewResource returned %T, want *PagesProjectResource", pages_project.NewResource())
	}
	client := cloudflare.NewClient(option.WithBaseURL(baseURL), option.WithAPIToken("test-token"))
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", resp.Diagnostics)
	}
	return r
}

func importPagesProject(t *testing.T, ctx context.Context, r *pages_project.PagesProjectResource) tfsdk.State {
	t.Helper()
	schema := pages_project.ResourceSchema(ctx)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: churnAccountID + "/" + churnProjectName}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics)
	}
	return resp.State
}

// withEnvVar returns state with one env var set in both environments.
func withEnvVar(t *testing.T, ctx context.Context, state tfsdk.State, name, typ, value string) tfsdk.State {
	t.Helper()
	var model pages_project.PagesProjectModel
	if diags := state.Get(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	configs, diags := model.DeploymentConfigs.Value(ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	production, _ := configs.Production.Value(ctx)
	productionVars := map[string]pages_project.PagesProjectDeploymentConfigsProductionEnvVarsModel{}
	if production.EnvVars != nil {
		for k, v := range *production.EnvVars {
			productionVars[k] = v
		}
	}
	productionVars[name] = pages_project.PagesProjectDeploymentConfigsProductionEnvVarsModel{Type: types.StringValue(typ), Value: types.StringValue(value)}
	production.EnvVars = &productionVars
	configs.Production = customfield.NewObjectMust(ctx, production)

	preview, _ := configs.Preview.Value(ctx)
	previewVars := map[string]pages_project.PagesProjectDeploymentConfigsPreviewEnvVarsModel{}
	if preview.EnvVars != nil {
		for k, v := range *preview.EnvVars {
			previewVars[k] = v
		}
	}
	previewVars[name] = pages_project.PagesProjectDeploymentConfigsPreviewEnvVarsModel{Type: types.StringValue(typ), Value: types.StringValue(value)}
	preview.EnvVars = &previewVars
	configs.Preview = customfield.NewObjectMust(ctx, preview)

	model.DeploymentConfigs = customfield.NewObjectMust(ctx, configs)
	out := tfsdk.State{Schema: state.Schema}
	if diags := out.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	return out
}

func updatePagesProject(t *testing.T, ctx context.Context, r *pages_project.PagesProjectResource, state, plan tfsdk.State) tfsdk.State {
	t.Helper()
	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{State: state, Plan: tfsdk.Plan{Schema: plan.Schema, Raw: plan.Raw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", resp.Diagnostics)
	}
	return resp.State
}

// patchedEnvVars returns the env_vars one environment's PATCH sent.
func patchedEnvVars(t *testing.T, body map[string]any, env string) map[string]any {
	t.Helper()
	return patchedBindings(t, body, env, "env_vars")
}

// patchedBindings returns one binding map of one environment's PATCH.
func patchedBindings(t *testing.T, body map[string]any, env, field string) map[string]any {
	t.Helper()
	configs, _ := body["deployment_configs"].(map[string]any)
	cfg, _ := configs[env].(map[string]any)
	bindings, ok := cfg[field].(map[string]any)
	if !ok {
		t.Fatalf("PATCH sent no %s %s: %v", env, field, body)
	}
	return bindings
}

func lastEnvVarPatch(t *testing.T, api *fakePagesAPI, env, name string) map[string]any {
	t.Helper()
	if len(api.patches) == 0 {
		t.Fatal("no PATCH sent")
	}
	v, _ := patchedEnvVars(t, api.patches[len(api.patches)-1], env)[name].(map[string]any)
	return v
}

// Issue #7450: rotating a secret env var sent only the new value, which the API
// stored as plain_text. The next apply sent only the type, which stored an empty
// secret and broke builds.
func TestPagesProjectUpdateSendsWholeEnvVar(t *testing.T) {
	for name, tc := range map[string]struct {
		storedType, storedValue string
		stateType, stateValue   string
	}{
		"rotate secret value":           {"secret_text", "old-token", "secret_text", "old-token"},
		"restore type after rotation":   {"plain_text", "new-token", "plain_text", "new-token"},
		"secret value unknown to state": {"secret_text", "old-token", "secret_text", ""},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			stored := map[string]any{"GITHUB_TOKEN": map[string]any{"type": tc.storedType, "value": tc.storedValue}}
			api, server := newFakePagesAPI(t, pagesProjectJSON(
				pagesDeploymentConfig(true, stored),
				pagesDeploymentConfig(true, map[string]any{"GITHUB_TOKEN": map[string]any{"type": tc.storedType, "value": tc.storedValue}}),
			))
			r := newPagesProjectResource(t, server.URL)

			state := withEnvVar(t, ctx, importPagesProject(t, ctx, r), "GITHUB_TOKEN", tc.stateType, tc.stateValue)
			plan := withEnvVar(t, ctx, state, "GITHUB_TOKEN", "secret_text", "new-token")
			newState := updatePagesProject(t, ctx, r, state, plan)

			for _, env := range []string{"production", "preview"} {
				sent := lastEnvVarPatch(t, api, env, "GITHUB_TOKEN")
				if sent["type"] != "secret_text" || sent["value"] != "new-token" {
					t.Errorf("%s PATCH sent %v, want type secret_text and value new-token", env, sent)
				}
				if got := api.storedEnvVar(env, "GITHUB_TOKEN"); got["type"] != "secret_text" || got["value"] != "new-token" {
					t.Errorf("%s API stored %v, want secret_text new-token", env, got)
				}
			}
			if !newState.Raw.Equal(plan.Raw) {
				t.Errorf("state after apply differs from plan")
			}
		})
	}
}

// Changing one env var must not resend the others.
func TestPagesProjectUpdateOmitsUnchangedEnvVars(t *testing.T) {
	ctx := context.Background()
	vars := func() map[string]any {
		return map[string]any{
			"GITHUB_TOKEN": map[string]any{"type": "secret_text", "value": "old-token"},
			"NODE_ENV":     map[string]any{"type": "plain_text", "value": "production"},
		}
	}
	api, server := newFakePagesAPI(t, pagesProjectJSON(pagesDeploymentConfig(true, vars()), pagesDeploymentConfig(true, vars())))
	r := newPagesProjectResource(t, server.URL)

	state := withEnvVar(t, ctx, importPagesProject(t, ctx, r), "GITHUB_TOKEN", "secret_text", "old-token")
	plan := withEnvVar(t, ctx, state, "GITHUB_TOKEN", "secret_text", "new-token")
	updatePagesProject(t, ctx, r, state, plan)

	if len(api.patches) == 0 {
		t.Fatal("no PATCH sent")
	}
	sentVars := patchedEnvVars(t, api.patches[0], "production")
	if _, ok := sentVars["NODE_ENV"]; ok {
		t.Errorf("PATCH resent unchanged NODE_ENV: %v", sentVars)
	}
	if got := api.storedEnvVar("production", "NODE_ENV"); got["type"] != "plain_text" || got["value"] != "production" {
		t.Errorf("NODE_ENV stored as %v", got)
	}
}

// withProductionConfig returns state with edit applied to the production
// deployment config.
func withProductionConfig(t *testing.T, ctx context.Context, state tfsdk.State, edit func(*pages_project.PagesProjectDeploymentConfigsProductionModel)) tfsdk.State {
	t.Helper()
	var model pages_project.PagesProjectModel
	if diags := state.Get(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	configs, diags := model.DeploymentConfigs.Value(ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	production, diags := configs.Production.Value(ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	edit(production)
	configs.Production = customfield.NewObjectMust(ctx, production)
	model.DeploymentConfigs = customfield.NewObjectMust(ctx, configs)
	out := tfsdk.State{Schema: state.Schema}
	if diags := out.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	return out
}

// A removed binding must be sent as null, and a changed binding of any kind
// must be sent whole. Unchanged bindings beside it are not resent.
func TestPagesProjectUpdateSendsChangedBindings(t *testing.T) {
	const (
		cacheNamespace    = "0f2ac74b498b48028cb68387c421e279"
		newCacheNamespace = "5c1e6f0a9b8d4e2f8a7b6c5d4e3f2a1b"
		otherNamespace    = "9d1b8b4d2f8a4c7e8b3a5e6f7a8b9c0d"
	)
	for name, tc := range map[string]struct {
		field, binding string
		stored         map[string]any
		edit           func(*pages_project.PagesProjectDeploymentConfigsProductionModel)
		// wantSent is the binding the PATCH sends, nil for null.
		wantSent map[string]any
		// wantStored is the binding the API stores after, nil for none.
		wantStored map[string]any
	}{
		"removed env var is sent as null": {
			field:   "env_vars",
			binding: "NODE_ENV",
			stored: map[string]any{
				"NODE_ENV": map[string]any{"type": "plain_text", "value": "production"},
				"API_URL":  map[string]any{"type": "plain_text", "value": "https://api.example.com"},
			},
			edit: func(p *pages_project.PagesProjectDeploymentConfigsProductionModel) {
				vars := map[string]pages_project.PagesProjectDeploymentConfigsProductionEnvVarsModel{}
				for k, v := range *p.EnvVars {
					if k != "NODE_ENV" {
						vars[k] = v
					}
				}
				p.EnvVars = &vars
			},
		},
		"changed kv namespace is sent": {
			field:   "kv_namespaces",
			binding: "CACHE",
			stored: map[string]any{
				"CACHE": map[string]any{"namespace_id": cacheNamespace},
				"OTHER": map[string]any{"namespace_id": otherNamespace},
			},
			edit: func(p *pages_project.PagesProjectDeploymentConfigsProductionModel) {
				kv := map[string]pages_project.PagesProjectDeploymentConfigsProductionKVNamespacesModel{}
				for k, v := range *p.KVNamespaces {
					kv[k] = v
				}
				kv["CACHE"] = pages_project.PagesProjectDeploymentConfigsProductionKVNamespacesModel{NamespaceID: types.StringValue(newCacheNamespace)}
				p.KVNamespaces = &kv
			},
			wantSent:   map[string]any{"namespace_id": newCacheNamespace},
			wantStored: map[string]any{"namespace_id": newCacheNamespace},
		},
		"changed r2 jurisdiction is sent with the bucket name": {
			field:   "r2_buckets",
			binding: "ASSETS",
			stored: map[string]any{
				"ASSETS": map[string]any{"name": "assets"},
				"LOGS":   map[string]any{"name": "logs"},
			},
			edit: func(p *pages_project.PagesProjectDeploymentConfigsProductionModel) {
				r2 := map[string]pages_project.PagesProjectDeploymentConfigsProductionR2BucketsModel{}
				for k, v := range *p.R2Buckets {
					r2[k] = v
				}
				r2["ASSETS"] = pages_project.PagesProjectDeploymentConfigsProductionR2BucketsModel{Name: types.StringValue("assets"), Jurisdiction: types.StringValue("eu")}
				p.R2Buckets = &r2
			},
			wantSent:   map[string]any{"name": "assets", "jurisdiction": "eu"},
			wantStored: map[string]any{"name": "assets", "jurisdiction": "eu"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			production := pagesDeploymentConfig(true, map[string]any{})
			production[tc.field] = tc.stored
			api, server := newFakePagesAPI(t, pagesProjectJSON(production, pagesDeploymentConfig(true, map[string]any{})))
			r := newPagesProjectResource(t, server.URL)

			state := importPagesProject(t, ctx, r)
			plan := withProductionConfig(t, ctx, state, tc.edit)
			newState := updatePagesProject(t, ctx, r, state, plan)

			if len(api.patches) == 0 {
				t.Fatal("no PATCH sent")
			}
			sent := patchedBindings(t, api.patches[len(api.patches)-1], "production", tc.field)
			raw, ok := sent[tc.binding]
			if !ok {
				t.Fatalf("PATCH did not send %s.%s: %v", tc.field, tc.binding, sent)
			}
			if tc.wantSent == nil && raw != nil {
				t.Errorf("PATCH sent %s.%s = %v, want null", tc.field, tc.binding, raw)
			}
			if tc.wantSent != nil {
				got, _ := json.Marshal(raw)
				want, _ := json.Marshal(tc.wantSent)
				if string(got) != string(want) {
					t.Errorf("PATCH sent %s.%s = %s, want %s", tc.field, tc.binding, got, want)
				}
			}
			if len(sent) != 1 {
				t.Errorf("PATCH resent unchanged %s: %v", tc.field, sent)
			}

			got, _ := json.Marshal(api.storedBinding("production", tc.field, tc.binding))
			want, _ := json.Marshal(tc.wantStored)
			if string(got) != string(want) {
				t.Errorf("API stored %s.%s = %s, want %s", tc.field, tc.binding, got, want)
			}
			if !newState.Raw.Equal(plan.Raw) {
				t.Errorf("state after apply differs from plan")
			}
		})
	}
}

type pagesTestProvider struct{}

func (pagesTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (pagesTestProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}
func (pagesTestProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}
func (pagesTestProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{pages_project.NewResource}
}
func (pagesTestProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }

func attrPathString(p *tftypes.AttributePath) string {
	parts := []string{}
	for _, step := range p.Steps() {
		switch s := step.(type) {
		case tftypes.AttributeName:
			parts = append(parts, string(s))
		case tftypes.ElementKeyString:
			parts = append(parts, string(s))
		}
	}
	return strings.Join(parts, ".")
}

// configFrom keeps the configured attribute paths of state and nulls the rest.
func configFrom(t *testing.T, state tftypes.Value, configured ...string) tftypes.Value {
	t.Helper()
	config, err := tftypes.Transform(state, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if len(p.Steps()) == 0 {
			return v, nil
		}
		path := attrPathString(p)
		for _, c := range configured {
			if path == c || strings.HasPrefix(c, path+".") || strings.HasPrefix(path, c+".") {
				return v, nil
			}
		}
		return tftypes.NewValue(v.Type(), nil), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return config
}

// proposedNew stands in for Terraform core: computed attributes the
// configuration leaves null take their prior state value.
func proposedNew(t *testing.T, ctx context.Context, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	schema := pages_project.ResourceSchema(ctx)
	proposed, err := tftypes.Transform(config, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if len(p.Steps()) == 0 || !v.IsNull() {
			return v, nil
		}
		attr, err := schema.AttributeAtTerraformPath(ctx, p)
		if err != nil || !attr.IsComputed() {
			return v, nil
		}
		priorValue, _, err := tftypes.WalkAttributePath(prior, p)
		if err != nil {
			return v, nil
		}
		pv, ok := priorValue.(tftypes.Value)
		if !ok {
			return v, fmt.Errorf("prior state at %s is %T, want tftypes.Value", attrPathString(p), priorValue)
		}
		return pv, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return proposed
}

// planPagesProject runs the framework's real PlanResourceChange, so unknown
// marking, defaults and plan modifiers all apply as in a terraform plan.
func planPagesProject(t *testing.T, ctx context.Context, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	typ := pages_project.ResourceSchema(ctx).Type().TerraformType(ctx)
	dv := func(v tftypes.Value) *tfprotov6.DynamicValue {
		d, err := tfprotov6.NewDynamicValue(typ, v)
		if err != nil {
			t.Fatal(err)
		}
		return &d
	}
	server, err := providerserver.NewProtocol6WithError(pagesTestProvider{})()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "cloudflare_pages_project",
		PriorState:       dv(prior),
		ProposedNewState: dv(proposedNew(t, ctx, prior, config)),
		Config:           dv(config),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("plan failed: %s: %s", d.Summary, d.Detail)
		}
	}
	planned, err := resp.PlannedState.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	return planned
}

func unknownPaths(t *testing.T, v tftypes.Value) []string {
	t.Helper()
	var paths []string
	_ = tftypes.Walk(v, func(p *tftypes.AttributePath, v tftypes.Value) (bool, error) {
		if !v.IsKnown() {
			paths = append(paths, attrPathString(p))
			return false, nil
		}
		return true, nil
	})
	return paths
}

// Issues #7449 and #7288: a deployment_configs the configuration omits got the
// schema's nested defaults, which the framework saw as a change. That marked
// every unset computed value unknown, and an update was planned on every run.
func TestPagesProjectPlanUnchangedConfig(t *testing.T) {
	githubSource := map[string]any{
		"type": "github",
		"config": map[string]any{
			"owner":                          "example-org",
			"owner_id":                       "12345678",
			"repo_name":                      "example-repo",
			"repo_id":                        "87654321",
			"production_branch":              "main",
			"pr_comments_enabled":            true,
			"deployments_enabled":            true,
			"production_deployments_enabled": true,
			"preview_deployment_setting":     "none",
			"preview_branch_includes":        []any{"*"},
			"preview_branch_excludes":        []any{},
			"path_includes":                  []any{"*"},
			"path_excludes":                  []any{},
		},
	}
	for name, tc := range map[string]struct {
		project    func() map[string]any
		configured []string
	}{
		"deployment_configs removed from config (#7449)": {
			project: func() map[string]any {
				return pagesProjectJSON(
					pagesDeploymentConfig(false, map[string]any{"FOO": map[string]any{"type": "plain_text", "value": "bar"}}),
					pagesDeploymentConfig(false, map[string]any{"FOO": map[string]any{"type": "plain_text", "value": "bar"}}),
				)
			},
			configured: []string{"account_id", "name", "production_branch"},
		},
		"partial build_config and source.config (#7288)": {
			project: func() map[string]any {
				p := pagesProjectJSON(pagesDeploymentConfig(false, map[string]any{}), pagesDeploymentConfig(false, map[string]any{}))
				p["build_config"] = map[string]any{
					"build_caching":       false,
					"build_command":       "yarn build",
					"destination_dir":     "dist",
					"root_dir":            "",
					"web_analytics_tag":   nil,
					"web_analytics_token": nil,
				}
				p["source"] = githubSource
				p["canonical_deployment"] = pagesDeploymentJSON("cf5a6f74-0000-4000-8000-000000000001", "deploy", "success", "2026-11-01T07:09:08Z")
				p["latest_deployment"] = p["canonical_deployment"]
				return p
			},
			configured: []string{
				"account_id", "name", "production_branch",
				"build_config.build_command", "build_config.destination_dir",
				"source.type", "source.config.owner", "source.config.repo_name",
				"source.config.production_branch", "source.config.preview_deployment_setting",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			_, server := newFakePagesAPI(t, tc.project())
			prior := importPagesProject(t, ctx, newPagesProjectResource(t, server.URL)).Raw

			planned := planPagesProject(t, ctx, prior, configFrom(t, prior, tc.configured...))

			if !planned.Equal(prior) {
				t.Errorf("planned an update for an unchanged config; unknown: %v", unknownPaths(t, planned))
			}
		})
	}
}

// Issue #7303: an update planned canonical_deployment and latest_deployment from
// state, so a deployment that moved on before apply failed the apply with
// "Provider produced inconsistent result after apply".
func TestPagesProjectPlanUpdateLeavesDeploymentsUnknown(t *testing.T) {
	ctx := context.Background()
	project := pagesProjectJSON(pagesDeploymentConfig(true, map[string]any{}), pagesDeploymentConfig(true, map[string]any{}))
	project["canonical_deployment"] = pagesDeploymentJSON("cf5a6f74-0000-4000-8000-000000000001", "deploy", "success", "2026-11-01T07:01:00Z")
	project["latest_deployment"] = pagesDeploymentJSON("cf5a6f74-0000-4000-8000-000000000002", "build", "active", "2026-11-01T07:02:44Z")
	_, server := newFakePagesAPI(t, project)
	prior := importPagesProject(t, ctx, newPagesProjectResource(t, server.URL)).Raw

	config, err := tftypes.Transform(configFrom(t, prior, "account_id", "name", "production_branch"), func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if attrPathString(p) == "production_branch" {
			return tftypes.NewValue(tftypes.String, "release"), nil
		}
		return v, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	planned := planPagesProject(t, ctx, prior, config)

	unknown := map[string]bool{}
	for _, p := range unknownPaths(t, planned) {
		unknown[p] = true
	}
	for _, attr := range []string{"canonical_deployment", "latest_deployment"} {
		if !unknown[attr] {
			t.Errorf("%s planned as known during an update", attr)
		}
	}
	for _, attr := range []string{"deployment_configs", "subdomain", "created_on"} {
		if unknown[attr] {
			t.Errorf("%s planned as unknown during an update", attr)
		}
	}
}

// Issue #7462: a service binding's environment, which the configuration leaves
// unset, planned unknown on every update. The PATCH sent the unchanged binding,
// and Update kept the planned unknown, so the apply failed with "Provider
// returned invalid result object after apply".
func TestPagesProjectUpdateKeepsServiceBinding(t *testing.T) {
	const environmentPath = "deployment_configs.production.services.API.environment"
	for name, tc := range map[string]struct {
		// stateEnvironment edits the imported state's environment, nil to keep it.
		stateEnvironment *tftypes.Value
		// wantPlanned is the planned environment, nil for unknown.
		wantPlanned *tftypes.Value
		// wantServicesSent is whether the PATCH sends production services.
		wantServicesSent bool
	}{
		"unchanged binding": {
			wantPlanned: ptr(tftypes.NewValue(tftypes.String, "")),
		},
		"environment left null by 5.29.0": {
			stateEnvironment: ptr(tftypes.NewValue(tftypes.String, nil)),
			wantServicesSent: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			production := pagesDeploymentConfig(true, map[string]any{})
			production["services"] = map[string]any{"API": map[string]any{"service": "example-worker", "environment": ""}}
			api, server := newFakePagesAPI(t, pagesProjectJSON(production, pagesDeploymentConfig(true, map[string]any{})))
			r := newPagesProjectResource(t, server.URL)

			prior := importPagesProject(t, ctx, r).Raw
			if tc.stateEnvironment != nil {
				var err error
				prior, err = tftypes.Transform(prior, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
					if attrPathString(p) == environmentPath {
						return *tc.stateEnvironment, nil
					}
					return v, nil
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			config, err := tftypes.Transform(configFrom(t, prior, "account_id", "name", "production_branch", "deployment_configs.production.services.API.service"), func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
				if attrPathString(p) == "production_branch" {
					return tftypes.NewValue(tftypes.String, "release"), nil
				}
				return v, nil
			})
			if err != nil {
				t.Fatal(err)
			}

			planned := planPagesProject(t, ctx, prior, config)

			plannedEnv, _, err := tftypes.WalkAttributePath(planned, tftypes.NewAttributePath().
				WithAttributeName("deployment_configs").WithAttributeName("production").
				WithAttributeName("services").WithElementKeyString("API").WithAttributeName("environment"))
			if err != nil {
				t.Fatal(err)
			}
			if pv, ok := plannedEnv.(tftypes.Value); !ok {
				t.Fatalf("planned environment is %T, want tftypes.Value", plannedEnv)
			} else if tc.wantPlanned == nil && pv.IsKnown() {
				t.Errorf("planned environment = %v, want unknown", pv)
			} else if tc.wantPlanned != nil && !pv.Equal(*tc.wantPlanned) {
				t.Errorf("planned environment = %v, want %v", pv, *tc.wantPlanned)
			}

			schema := pages_project.ResourceSchema(ctx)
			newState := updatePagesProject(t, ctx, r, tfsdk.State{Schema: schema, Raw: prior}, tfsdk.State{Schema: schema, Raw: planned})

			if len(api.patches) == 0 {
				t.Fatal("no PATCH sent")
			}
			body := api.patches[len(api.patches)-1]
			configs, _ := body["deployment_configs"].(map[string]any)
			productionSent, _ := configs["production"].(map[string]any)
			services, sent := productionSent["services"]
			if sent != tc.wantServicesSent {
				t.Errorf("PATCH sent production services = %v, want sent %v: %v", sent, tc.wantServicesSent, body)
			}
			if sent {
				got, _ := json.Marshal(services)
				if string(got) != `{"API":{"service":"example-worker"}}` {
					t.Errorf("PATCH sent production services %s, want the whole binding", got)
				}
			}
			if got, _ := json.Marshal(api.storedBinding("production", "services", "API")); string(got) != `{"environment":"","service":"example-worker"}` {
				t.Errorf("API stored binding %s, want it kept", got)
			}
			if unknown := unknownPaths(t, newState.Raw); len(unknown) > 0 {
				t.Errorf("state after apply has unknown values: %v", unknown)
			}
			resolved, err := tftypes.Transform(planned, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
				if v.IsKnown() {
					return v, nil
				}
				applied, _, err := tftypes.WalkAttributePath(newState.Raw, p)
				if err != nil {
					return v, nil
				}
				if av, ok := applied.(tftypes.Value); ok {
					return av, nil
				}
				return v, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if !resolved.Equal(newState.Raw) {
				t.Errorf("state after apply differs from the known planned values")
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
