package workers_script

import (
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
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	migrationsTestAccountID  = "0123456789abcdef0123456789abcdef"
	migrationsTestScriptName = "durable"
	migrationsTestModule     = `import { DurableObject } from "cloudflare:workers"; export class A extends DurableObject {} export class B extends DurableObject {} export default { fetch() { return new Response("ok"); } };`
)

// fakeMigrationsAPI serves the services GET and the script upload. The upload
// checks migrations the way the Workers API does (ComputeMigrationTag): with
// migrations present, old_tag must equal the script's current tag, or the
// upload fails with 412 and code 10079. Without migrations the tag is kept.
type fakeMigrationsAPI struct {
	mu         sync.Mutex
	exists     bool
	currentTag string
	uploads    []map[string]any
}

func (a *fakeMigrationsAPI) serveHTTP(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		envelope := func(result any) {
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
		}
		fail := func(status, code int, message string) {
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "result": nil, "messages": []any{}, "errors": []any{map[string]any{"code": code, "message": message}}})
		}
		script := map[string]any{
			"id":            migrationsTestScriptName,
			"etag":          fmt.Sprintf("etag-%d", len(a.uploads)),
			"handlers":      []any{"fetch"},
			"created_on":    "2026-11-30T12:00:00Z",
			"modified_on":   fmt.Sprintf("2026-11-30T12:%02d:00Z", len(a.uploads)),
			"has_modules":   true,
			"migration_tag": a.currentTag,
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/"+migrationsTestAccountID+"/workers/services/"+migrationsTestScriptName:
			if !a.exists {
				fail(http.StatusNotFound, 10092, "This Worker does not exist on your account.")
				return
			}
			envelope(map[string]any{
				"id":                  migrationsTestScriptName,
				"default_environment": map[string]any{"environment": "production", "script": script},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/accounts/"+migrationsTestAccountID+"/workers/scripts/"+migrationsTestScriptName:
			metadata, err := uploadMetadata(r)
			if err != nil {
				fail(http.StatusBadRequest, 10021, err.Error())
				return
			}
			a.uploads = append(a.uploads, metadata)
			if migrations, ok := metadata["migrations"].(map[string]any); ok {
				oldTag, _ := migrations["old_tag"].(string)
				if oldTag != a.currentTag {
					fail(http.StatusPreconditionFailed, 10079, fmt.Sprintf("Actor migration tag precondition failed; expected %q, got %q", a.currentTag, oldTag))
					return
				}
				a.currentTag, _ = migrations["new_tag"].(string)
			}
			a.exists = true
			script["etag"] = fmt.Sprintf("etag-%d", len(a.uploads))
			script["migration_tag"] = a.currentTag
			envelope(script)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			fail(http.StatusNotFound, 10000, "not found")
		}
	}
}

func uploadMetadata(r *http.Request) (map[string]any, error) {
	_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return nil, err
	}
	mr := multipart.NewReader(r.Body, params["boundary"])
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			return nil, fmt.Errorf("no metadata part")
		}
		if err != nil {
			return nil, err
		}
		if p.FormName() == "metadata" {
			var metadata map[string]any
			err := json.NewDecoder(p).Decode(&metadata)
			return metadata, err
		}
	}
}

func migrationsPlan(t *testing.T, ctx context.Context, migrations string) tfsdk.Plan {
	t.Helper()
	s := ResourceSchema(ctx)
	raw := fmt.Sprintf(`{
		"account_id": %q,
		"script_name": %q,
		"content": %q,
		"main_module": "worker.js",
		"compatibility_date": "2024-01-01",
		"migrations": %s
	}`, migrationsTestAccountID, migrationsTestScriptName, migrationsTestModule, migrations)
	value, err := tftypes.ValueFromJSONWithOpts([]byte(raw), s.Type().TerraformType(ctx), tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	return tfsdk.Plan{Schema: s, Raw: value}
}

func decodeJSON(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("decode %s: %v", s, err)
	}
	return v
}

func TestUploadSendsOnlyUnappliedMigrations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		exists     bool
		currentTag string
		migrations string
		// wantUpload is the migrations object the upload sends, or "" for
		// none.
		wantUpload string
		wantTag    string
		wantErr    string
	}{
		{
			name:       "already applied",
			exists:     true,
			currentTag: "v1",
			migrations: `{"new_tag": "v1", "new_sqlite_classes": ["A"]}`,
			wantTag:    "v1",
		},
		{
			name:       "already applied with old_tag",
			exists:     true,
			currentTag: "v2",
			migrations: `{"old_tag": "v1", "new_tag": "v2", "new_sqlite_classes": ["B"]}`,
			wantTag:    "v2",
		},
		{
			name:       "new tag without old_tag",
			exists:     true,
			currentTag: "v1",
			migrations: `{"new_tag": "v2", "new_sqlite_classes": ["B"]}`,
			wantUpload: `{"old_tag": "v1", "new_tag": "v2", "new_sqlite_classes": ["B"]}`,
			wantTag:    "v2",
		},
		{
			name:       "new tag with old_tag",
			exists:     true,
			currentTag: "v1",
			migrations: `{"old_tag": "v1", "new_tag": "v2", "new_sqlite_classes": ["B"]}`,
			wantUpload: `{"old_tag": "v1", "new_tag": "v2", "new_sqlite_classes": ["B"]}`,
			wantTag:    "v2",
		},
		{
			name:       "steps already applied",
			exists:     true,
			currentTag: "v2",
			migrations: `{"new_tag": "v2", "steps": [{"new_sqlite_classes": ["A"]}, {"new_sqlite_classes": ["B"]}]}`,
			wantTag:    "v2",
		},
		{
			name:       "steps with a new tag",
			exists:     true,
			currentTag: "v1",
			migrations: `{"new_tag": "v2", "steps": [{"new_sqlite_classes": ["B"]}]}`,
			wantUpload: `{"old_tag": "v1", "new_tag": "v2", "steps": [{"new_sqlite_classes": ["B"]}]}`,
			wantTag:    "v2",
		},
		{
			name:       "script without a tag",
			exists:     true,
			migrations: `{"new_tag": "v1", "new_sqlite_classes": ["A"]}`,
			wantUpload: `{"new_tag": "v1", "new_sqlite_classes": ["A"]}`,
			wantTag:    "v1",
		},
		{
			name:       "script not found",
			migrations: `{"new_tag": "v1", "new_sqlite_classes": ["A"]}`,
			wantUpload: `{"new_tag": "v1", "new_sqlite_classes": ["A"]}`,
			wantTag:    "v1",
		},
		{
			name:       "configured old_tag that doesn't match",
			exists:     true,
			currentTag: "v1",
			migrations: `{"old_tag": "v0", "new_tag": "v2", "new_sqlite_classes": ["B"]}`,
			wantUpload: `{"old_tag": "v0", "new_tag": "v2", "new_sqlite_classes": ["B"]}`,
			wantErr:    "10079",
		},
	}

	for _, tc := range cases {
		for _, op := range []string{"create", "update"} {
			t.Run(tc.name+"/"+op, func(t *testing.T) {
				t.Parallel()

				ctx := context.Background()
				api := &fakeMigrationsAPI{exists: tc.exists, currentTag: tc.currentTag}
				server := httptest.NewServer(api.serveHTTP(t))
				defer server.Close()
				r := &WorkersScriptResource{client: cloudflare.NewClient(
					option.WithBaseURL(server.URL),
					option.WithAPIToken("test-token"),
					option.WithMaxRetries(0),
				)}
				s := ResourceSchema(ctx)
				plan := migrationsPlan(t, ctx, tc.migrations)
				config := tfsdk.Config{Schema: s, Raw: plan.Raw}

				var state tfsdk.State
				var diags diag.Diagnostics
				if op == "create" {
					resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
					r.Create(ctx, resource.CreateRequest{Plan: plan, Config: config}, &resp)
					state, diags = resp.State, resp.Diagnostics
				} else {
					prior := tfsdk.State{Schema: s, Raw: plan.Raw}
					resp := resource.UpdateResponse{State: prior}
					r.Update(ctx, resource.UpdateRequest{Plan: plan, Config: config, State: prior}, &resp)
					state, diags = resp.State, resp.Diagnostics
				}

				api.mu.Lock()
				defer api.mu.Unlock()
				if len(api.uploads) != 1 {
					t.Fatalf("sent %d uploads, want 1", len(api.uploads))
				}
				sent, sentMigrations := api.uploads[0]["migrations"]
				switch {
				case tc.wantUpload == "" && sentMigrations:
					t.Errorf("upload sent migrations %v, want none: the script's tag is already %q", sent, tc.currentTag)
				case tc.wantUpload != "" && !reflect.DeepEqual(sent, decodeJSON(t, tc.wantUpload)):
					t.Errorf("upload sent migrations %v, want %s", sent, tc.wantUpload)
				}

				if tc.wantErr != "" {
					if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), tc.wantErr) {
						t.Fatalf("diagnostics = %v, want an error with %s", diags, tc.wantErr)
					}
					return
				}
				if diags.HasError() {
					t.Fatalf("%s failed: %v", op, diags)
				}
				var got, want WorkersScriptModel
				if d := state.Get(ctx, &got); d.HasError() {
					t.Fatalf("decode state: %v", d)
				}
				if d := plan.Get(ctx, &want); d.HasError() {
					t.Fatalf("decode plan: %v", d)
				}
				if got.MigrationTag.ValueString() != tc.wantTag {
					t.Errorf("migration_tag = %s, want %s", got.MigrationTag, tc.wantTag)
				}
				// State keeps the configured migrations, so the next plan
				// stays empty.
				if !got.Migrations.Equal(want.Migrations) {
					t.Errorf("state migrations = %s, want the configured %s", got.Migrations, want.Migrations)
				}
			})
		}
	}
}
