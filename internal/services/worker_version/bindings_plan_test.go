package worker_version_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/worker_version"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	mockAccountID = "f037e56e89293a057740de681ac9abbe"
	mockWorkerID  = "0a6d0dbf1c1a4ab3b9b1d8e2a8e6f8a1"
)

// collatedName approximates the Postgres collation the API sorts bindings by
// (ORDER BY name), which ignores punctuation and case at the first level.
func collatedName(binding any) string {
	obj, _ := binding.(map[string]any)
	name, _ := obj["name"].(string)
	return strings.ToLower(strings.ReplaceAll(name, "_", ""))
}

// targetEnvironments lists the environments of each Worker a service binding
// can target. The first one is the Worker's default.
var targetEnvironments = map[string][]string{
	"target-worker": {"production", "staging"},
	"other-worker":  {"production"},
	"staged-worker": {"main"},
}

// checkServiceEnvironment rejects a service binding to an environment its
// target doesn't have, as the API does.
func checkServiceEnvironment(binding map[string]any) error {
	if binding["type"] != "service" {
		return nil
	}
	service, _ := binding["service"].(string)
	environment, _ := binding["environment"].(string)
	if environment != "" && !slices.Contains(targetEnvironments[service], environment) {
		return fmt.Errorf("binding %v: environment %q not found for service %q", binding["name"], environment, service)
	}
	return nil
}

// defaultServiceEnvironment fills in an omitted service binding environment
// with the target Worker's default environment.
func defaultServiceEnvironment(binding map[string]any) map[string]any {
	if binding["type"] == "service" {
		if _, ok := binding["environment"]; !ok {
			service, _ := binding["service"].(string)
			if environments := targetEnvironments[service]; len(environments) > 0 {
				binding["environment"] = environments[0]
			}
		}
	}
	return binding
}

// workerVersionsServer stands in for the Workers versions API. It stores each
// created version and returns it from GET, rendering bindings with render and
// ordering them by name the way the API does.
func workerVersionsServer(t *testing.T, render func(binding map[string]any) map[string]any) *httptest.Server {
	t.Helper()

	var mu sync.Mutex
	versions := map[string]map[string]any{}
	versionsPath := fmt.Sprintf("/accounts/%s/workers/workers/%s/versions", mockAccountID, mockWorkerID)

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		writeResult := func(result any) {
			if err := json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == versionsPath:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			id := fmt.Sprintf("8c7c9b8e-4b8b-4f0e-9d3c-%012d", len(versions)+1)
			bindings := []any{}
			if requested, ok := body["bindings"].([]any); ok {
				for _, b := range requested {
					binding, ok := b.(map[string]any)
					if !ok {
						t.Errorf("binding is not an object: %v", b)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					rendered := render(binding)
					if err := checkServiceEnvironment(rendered); err != nil {
						w.WriteHeader(http.StatusBadRequest)
						fmt.Fprintf(w, `{"success":false,"errors":[{"code":10021,"message":%q}],"messages":[],"result":null}`, err.Error())
						return
					}
					bindings = append(bindings, rendered)
				}
			}
			slices.SortStableFunc(bindings, func(a, b any) int {
				return strings.Compare(collatedName(a), collatedName(b))
			})
			version := map[string]any{
				"id":                 id,
				"number":             len(versions) + 1,
				"created_on":         "2026-11-06T18:00:00Z",
				"source":             "terraform",
				"author_email":       "user@example.com",
				"author_id":          "6d2b6fbb7cbc4f5b9e5e2c6f6d9c5a11",
				"startup_time_ms":    0,
				"urls":               []any{},
				"usage_model":        "standard",
				"compatibility_date": body["compatibility_date"],
				"main_module":        body["main_module"],
				"modules":            body["modules"],
				"annotations":        map[string]any{"workers/triggered_by": "create_version_api"},
				"bindings":           bindings,
			}
			versions[id] = version
			writeResult(version)

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, versionsPath+"/"):
			version, ok := versions[strings.TrimPrefix(r.URL.Path, versionsPath+"/")]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"success":false,"errors":[{"code":10007,"message":"version not found"}],"messages":[],"result":null}`)
				return
			}
			writeResult(version)

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func useMockAPI(t *testing.T, server *httptest.Server) {
	t.Helper()
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
}

func workerVersionConfig(bindings string) string {
	return fmt.Sprintf(`
resource "cloudflare_worker_version" "test" {
  account_id         = %[1]q
  worker_id          = %[2]q
  compatibility_date = "2026-09-01"
  main_module        = "index.js"
  modules = [{
    name           = "index.js"
    content_type   = "application/javascript+module"
    content_base64 = base64encode("export default { fetch() { return new Response('ok') } }")
  }]
  bindings = [
%[3]s
  ]
}
`, mockAccountID, mockWorkerID, bindings)
}

// The API fills in a service binding's environment with the target Worker's
// environment, "production" unless the target uses environments.
// Regression test for
// https://github.com/cloudflare/terraform-provider-cloudflare/issues/7281.
func TestWorkerVersionServiceBindingDefaultEnvironment(t *testing.T) {
	server := workerVersionsServer(t, defaultServiceEnvironment)
	defer server.Close()
	useMockAPI(t, server)

	name := "cloudflare_worker_version.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: workerVersionConfig(`
    { type = "plain_text", name = "CODE_REV", text = "1" },
    { type = "service", name = "TARGET", service = "target-worker" },
    { type = "service", name = "STAGING", service = "target-worker", environment = "staging" },`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(0).AtMapKey("environment"), knownvalue.Null()),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(2).AtMapKey("environment"), knownvalue.StringExact("staging")),
				},
			},
			{
				// Adding a binding replaces the version. The replacement's service
				// binding environments are unknown until the API fills them in,
				// and other bindings keep a null environment.
				Config: workerVersionConfig(`
    { type = "plain_text", name = "CODE_REV", text = "1" },
    { type = "service", name = "TARGET", service = "target-worker" },
    { type = "service", name = "STAGING", service = "target-worker", environment = "staging" },
    { type = "service", name = "OTHER", service = "other-worker" },`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(0).AtMapKey("environment"), knownvalue.Null()),
						plancheck.ExpectUnknownValue(name, tfjsonpath.New("bindings").AtSliceIndex(1).AtMapKey("environment")),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(2).AtMapKey("environment"), knownvalue.StringExact("staging")),
						plancheck.ExpectUnknownValue(name, tfjsonpath.New("bindings").AtSliceIndex(3).AtMapKey("environment")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(1).AtMapKey("environment"), knownvalue.StringExact("production")),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(3).AtMapKey("environment"), knownvalue.StringExact("production")),
				},
			},
		},
	})
}

// The API resolves an inherit binding when it creates the version, and GET
// returns the inherited binding's own type.
// Regression test for
// https://github.com/cloudflare/terraform-provider-cloudflare/issues/7414.
func TestWorkerVersionInheritBinding(t *testing.T) {
	server := workerVersionsServer(t, func(binding map[string]any) map[string]any {
		if binding["type"] == "inherit" {
			return map[string]any{"name": binding["name"], "type": "secret_text"}
		}
		if binding["type"] == "secret_text" {
			delete(binding, "text")
		}
		return binding
	})
	defer server.Close()
	useMockAPI(t, server)

	name := "cloudflare_worker_version.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: workerVersionConfig(`
    { type = "plain_text", name = "CODE_REV", text = "1" },
    { type = "version_metadata", name = "VERSION" },
    { type = "secret_text", name = "SECRET_A", text = "s3cret" },`),
			},
			{
				Config: workerVersionConfig(`
    { type = "plain_text", name = "CODE_REV", text = "1" },
    { type = "version_metadata", name = "VERSION" },
    { type = "inherit", name = "SECRET_A" },`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(2).AtMapKey("type"), knownvalue.StringExact("inherit")),
				},
			},
		},
	})
}

// Regression test for
// https://github.com/cloudflare/terraform-provider-cloudflare/issues/7309.
func TestWorkerVersionWorkerLoaderBinding(t *testing.T) {
	server := workerVersionsServer(t, func(binding map[string]any) map[string]any { return binding })
	defer server.Close()
	useMockAPI(t, server)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: workerVersionConfig(`
    { type = "worker_loader", name = "LOADER" },`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("cloudflare_worker_version.test", tfjsonpath.New("bindings").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("worker_loader")),
				},
			},
		},
	})
}

// The API returns bindings sorted by the database's collation, which puts
// CAPTURE_RATE_LIMITER before CAPTURES. Read must merge each binding into its
// own prior value, not the one at the same index.
// Regression test for
// https://github.com/cloudflare/terraform-provider-cloudflare/issues/7363.
func TestWorkerVersionBindingsInAPIOrder(t *testing.T) {
	server := workerVersionsServer(t, func(binding map[string]any) map[string]any { return binding })
	defer server.Close()
	useMockAPI(t, server)

	name := "cloudflare_worker_version.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: workerVersionConfig(`
    { type = "r2_bucket", name = "CAPTURES", bucket_name = "captures" },
    { type = "ratelimit", name = "CAPTURE_RATE_LIMITER", namespace_id = "1001", simple = { limit = 30, period = 60 } },`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(0).AtMapKey("simple"), knownvalue.Null()),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(1).AtMapKey("namespace_id"), knownvalue.StringExact("1001")),
				},
			},
		},
	})
}

// Retargeting a service binding under the same name must let the API pick the
// new target's environment, not send the old target's.
func TestWorkerVersionServiceBindingRetarget(t *testing.T) {
	server := workerVersionsServer(t, defaultServiceEnvironment)
	defer server.Close()
	useMockAPI(t, server)

	name := "cloudflare_worker_version.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: workerVersionConfig(`
    { type = "service", name = "TARGET", service = "target-worker" },`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(0).AtMapKey("environment"), knownvalue.StringExact("production")),
				},
			},
			{
				Config: workerVersionConfig(`
    { type = "service", name = "TARGET", service = "staged-worker" },`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionReplace),
						plancheck.ExpectUnknownValue(name, tfjsonpath.New("bindings").AtSliceIndex(0).AtMapKey("environment")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("bindings").AtSliceIndex(0).AtMapKey("environment"), knownvalue.StringExact("main")),
				},
			},
		},
	})
}

// The bindings plan modifier keeps the environment in state only for a
// binding that is otherwise unchanged. Terraform proposes the prior value for
// an unset computed attribute, so a retargeted binding arrives with the old
// target's environment.
func TestBindingsPlanModifierEnvironment(t *testing.T) {
	ctx := context.Background()

	service := func(target, environment types.String) worker_version.WorkerVersionBindingsModel {
		return worker_version.WorkerVersionBindingsModel{
			Name:        types.StringValue("TARGET"),
			Type:        types.StringValue("service"),
			Service:     target,
			Environment: environment,
		}
	}
	durableObject := func(scriptName, className, environment types.String) worker_version.WorkerVersionBindingsModel {
		return worker_version.WorkerVersionBindingsModel{
			Name:        types.StringValue("DO"),
			Type:        types.StringValue("durable_object_namespace"),
			ScriptName:  scriptName,
			ClassName:   className,
			NamespaceID: types.StringNull(),
			Environment: environment,
		}
	}
	production := types.StringValue("production")
	null := types.StringNull()

	cases := []struct {
		name        string
		state       worker_version.WorkerVersionBindingsModel
		config      worker_version.WorkerVersionBindingsModel
		proposed    worker_version.WorkerVersionBindingsModel
		wantEnv     types.String
		wantReplace bool
	}{
		{
			name:     "unchanged service keeps state",
			state:    service(types.StringValue("target-worker"), production),
			config:   service(types.StringValue("target-worker"), null),
			proposed: service(types.StringValue("target-worker"), production),
			wantEnv:  production,
		},
		{
			name:        "retargeted service is unknown",
			state:       service(types.StringValue("target-worker"), production),
			config:      service(types.StringValue("staged-worker"), null),
			proposed:    service(types.StringValue("staged-worker"), production),
			wantEnv:     types.StringUnknown(),
			wantReplace: true,
		},
		{
			name:        "durable object with new script_name is unknown",
			state:       durableObject(types.StringValue("worker-a"), types.StringValue("Counter"), production),
			config:      durableObject(types.StringValue("worker-b"), types.StringValue("Counter"), null),
			proposed:    durableObject(types.StringValue("worker-b"), types.StringValue("Counter"), production),
			wantEnv:     types.StringUnknown(),
			wantReplace: true,
		},
		{
			name:        "durable object with new class_name is unknown",
			state:       durableObject(types.StringValue("worker-a"), types.StringValue("Counter"), production),
			config:      durableObject(types.StringValue("worker-a"), types.StringValue("Ledger"), null),
			proposed:    durableObject(types.StringValue("worker-a"), types.StringValue("Ledger"), production),
			wantEnv:     types.StringUnknown(),
			wantReplace: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list := func(binding worker_version.WorkerVersionBindingsModel) types.List {
				value, diags := customfield.NewObjectList(ctx, []worker_version.WorkerVersionBindingsModel{binding})
				if diags.HasError() {
					t.Fatalf("build bindings: %v", diags)
				}
				return value.ListValue
			}

			req := planmodifier.ListRequest{
				ConfigValue: list(tc.config),
				PlanValue:   list(tc.proposed),
				StateValue:  list(tc.state),
			}
			resp := &planmodifier.ListResponse{PlanValue: req.PlanValue}
			worker_version.RequiresReplaceIfConfiguredIgnoringSensitiveTextDiff().PlanModifyList(ctx, req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("plan bindings: %v", resp.Diagnostics)
			}

			planned := resp.PlanValue.Elements()
			if len(planned) != 1 {
				t.Fatalf("planned %d bindings, want 1", len(planned))
			}
			obj, ok := planned[0].(basetypes.ObjectValue)
			if !ok {
				t.Fatalf("planned binding has type %T", planned[0])
			}
			if got := obj.Attributes()["environment"]; !got.Equal(tc.wantEnv) {
				t.Errorf("environment = %v, want %v", got, tc.wantEnv)
			}
			if resp.RequiresReplace != tc.wantReplace {
				t.Errorf("RequiresReplace = %v, want %v", resp.RequiresReplace, tc.wantReplace)
			}
		})
	}
}
