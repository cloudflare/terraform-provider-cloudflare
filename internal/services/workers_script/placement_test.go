package workers_script_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/workers_script"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type placementTestProvider struct {
	client *cloudflare.Client
}

func (p *placementTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}

func (p *placementTestProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {
}

func (p *placementTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.client
}

func (p *placementTestProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{workers_script.NewResource}
}

func (p *placementTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// placementTestAPI serves the endpoints hit by Create and Read. It records the
// placement sent in the upload metadata and answers reads the way the live API
// does (see apiPlacement).
type placementTestAPI struct {
	t *testing.T

	mu       sync.Mutex
	uploaded json.RawMessage
}

// placementTargetID is the ID the API assigns to a stored placement target.
const placementTargetID = 410

// apiPlacement returns the placement the API reports after an upload, from
// the services GET (and the upload response) and from the settings GET. The
// API stores every targeted shape, legacy or not, as mode "targeted" with one
// target ID. The services GET hydrates that ID into a full target object; the
// settings GET returns the bare ID. For smart placement both return mode
// "smart", and only the services GET adds status and last_analyzed_at. With no
// placement, the settings GET returns {} and script metadata omits it.
func apiPlacement(uploaded json.RawMessage) (services, settings string, err error) {
	if len(uploaded) == 0 {
		return "{}", "{}", nil
	}
	var p struct {
		Mode     string              `json:"mode"`
		Region   string              `json:"region"`
		Hostname string              `json:"hostname"`
		Host     string              `json:"host"`
		Target   []map[string]string `json:"target"`
	}
	if err := json.Unmarshal(uploaded, &p); err != nil {
		return "", "", err
	}
	target := make(map[string]string)
	switch {
	case p.Region != "":
		target["region"] = p.Region
	case p.Hostname != "":
		target["hostname"] = p.Hostname
	case p.Host != "":
		target["host"] = p.Host
	case len(p.Target) == 1:
		target = p.Target[0]
	case p.Mode == "smart":
		return `{"mode":"smart","status":"INSUFFICIENT_INVOCATIONS","last_analyzed_at":"2026-11-04T00:00:00Z"}`, `{"mode":"smart"}`, nil
	default:
		return "{}", "{}", nil
	}
	hydrated := map[string]any{"id": placementTargetID}
	for _, typ := range []struct{ field, name string }{{"region", "region"}, {"hostname", "http"}, {"host", "tcp"}} {
		if v, ok := target[typ.field]; ok {
			hydrated["type"] = typ.name
			hydrated[typ.field] = v
		}
	}
	b, err := json.Marshal(map[string]any{"mode": "targeted", "target": []any{hydrated}})
	if err != nil {
		return "", "", err
	}
	return string(b), fmt.Sprintf(`{"mode":"targeted","target":[%d]}`, placementTargetID), nil
}

func (a *placementTestAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	scriptPath := fmt.Sprintf("/accounts/%s/workers/scripts/%s", readTestAccountID, readTestScriptName)
	w.Header().Set("Content-Type", "application/json")
	a.mu.Lock()
	services, settings, err := apiPlacement(a.uploaded)
	a.mu.Unlock()
	if err != nil {
		a.t.Errorf("reading uploaded placement: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	switch {
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, scriptPath):
		placement, err := uploadedPlacement(r)
		if err != nil {
			a.t.Errorf("reading upload: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		a.uploaded = placement
		a.mu.Unlock()
		services, _, err = apiPlacement(placement)
		if err != nil {
			a.t.Errorf("reading uploaded placement: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q%s}}`, readTestScriptName, placementFields(a.t, services))
	case strings.HasSuffix(r.URL.Path, fmt.Sprintf("/accounts/%s/workers/services/%s", readTestAccountID, readTestScriptName)):
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q,"default_environment":{"environment":"production","script":{"id":%q%s}}}}`, readTestScriptName, readTestScriptName, placementFields(a.t, services))
	case strings.HasSuffix(r.URL.Path, scriptPath+"/settings"):
		fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"compatibility_date":"2024-01-01","placement":%s}}`, settings)
	case strings.HasSuffix(r.URL.Path, scriptPath+"/content/v2"):
		w.Header().Set("CF-Entrypoint", "index.js")
		w.Header().Set("Content-Type", "application/javascript+module")
		io.WriteString(w, readTestIndexJS)
	default:
		a.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}
}

// placementFields renders the placement keys of script metadata, as the
// upload response and the services GET return them: placement plus the
// deprecated placement_mode and placement_status. All are omitted when there
// is no placement.
func placementFields(t *testing.T, placement string) string {
	t.Helper()
	if placement == "{}" {
		return ""
	}
	var p struct {
		Mode   string `json:"mode"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(placement), &p); err != nil {
		t.Errorf("decoding mock placement: %v", err)
		return ""
	}
	fields := fmt.Sprintf(`,"placement_mode":%q`, p.Mode)
	if p.Status != "" {
		fields += fmt.Sprintf(`,"placement_status":%q`, p.Status)
	}
	return fields + `,"placement":` + placement
}

func (a *placementTestAPI) placementOr(fallback string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.uploaded) == 0 {
		return fallback
	}
	return string(a.uploaded)
}

func uploadedPlacement(r *http.Request) (json.RawMessage, error) {
	_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return nil, err
	}
	mr := multipart.NewReader(r.Body, params["boundary"])
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			return nil, fmt.Errorf("no metadata part")
		}
		if err != nil {
			return nil, err
		}
		if part.FormName() != "metadata" {
			continue
		}
		var metadata struct {
			Placement json.RawMessage `json:"placement"`
		}
		if err := json.NewDecoder(part).Decode(&metadata); err != nil {
			return nil, err
		}
		return metadata.Placement, nil
	}
}

// placementConfig builds a module Worker config whose placement sets the
// given attributes.
func placementConfig(t *testing.T, ctx context.Context, placement map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	objType, placementType := placementTypes(t, ctx)
	placementAttrs := make(map[string]tftypes.Value, len(placementType.AttributeTypes))
	for name, typ := range placementType.AttributeTypes {
		placementAttrs[name] = tftypes.NewValue(typ, nil)
	}
	for name, v := range placement {
		placementAttrs[name] = v
	}
	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	attrs["account_id"] = tftypes.NewValue(tftypes.String, readTestAccountID)
	attrs["script_name"] = tftypes.NewValue(tftypes.String, readTestScriptName)
	attrs["main_module"] = tftypes.NewValue(tftypes.String, "index.js")
	attrs["content"] = tftypes.NewValue(tftypes.String, readTestIndexJS)
	attrs["compatibility_date"] = tftypes.NewValue(tftypes.String, "2024-01-01")
	attrs["placement"] = tftypes.NewValue(placementType, placementAttrs)
	return tftypes.NewValue(objType, attrs)
}

func placementTypes(t *testing.T, ctx context.Context) (resourceType, placementType tftypes.Object) {
	t.Helper()
	resourceType, ok := workers_script.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("resource type is not an object")
	}
	placementType, ok = resourceType.AttributeTypes["placement"].(tftypes.Object)
	if !ok {
		t.Fatal("placement type is not an object")
	}
	return resourceType, placementType
}

func placementTarget(t *testing.T, ctx context.Context, attr, value string) tftypes.Value {
	t.Helper()
	_, placementType := placementTypes(t, ctx)
	listType, ok := placementType.AttributeTypes["target"].(tftypes.List)
	if !ok {
		t.Fatal("placement.target type is not a list")
	}
	targetType, ok := listType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatal("placement.target element type is not an object")
	}
	targetAttrs := make(map[string]tftypes.Value, len(targetType.AttributeTypes))
	for name, typ := range targetType.AttributeTypes {
		targetAttrs[name] = tftypes.NewValue(typ, nil)
	}
	targetAttrs[attr] = tftypes.NewValue(tftypes.String, value)
	return tftypes.NewValue(listType, []tftypes.Value{tftypes.NewValue(targetType, targetAttrs)})
}

// assertConfigurable fails like Terraform's "Invalid Configuration for
// Read-Only Attribute" when config sets a Computed-only attribute.
func assertConfigurable(t *testing.T, attrs map[string]schema.Attribute, config tftypes.Value, at string) {
	t.Helper()
	var values map[string]tftypes.Value
	if err := config.As(&values); err != nil {
		t.Fatalf("decoding %s: %v", at, err)
	}
	for name, a := range attrs {
		v := values[name]
		if v.IsNull() {
			continue
		}
		if a.IsComputed() && !a.IsOptional() && !a.IsRequired() {
			t.Fatalf("Invalid Configuration for Read-Only Attribute: %s%s", at, name)
		}
		switch n := a.(type) {
		case schema.SingleNestedAttribute:
			assertConfigurable(t, n.Attributes, v, at+name+".")
		case schema.ListNestedAttribute:
			var elems []tftypes.Value
			if err := v.As(&elems); err != nil {
				t.Fatalf("decoding %s%s: %v", at, name, err)
			}
			for i, elem := range elems {
				assertConfigurable(t, n.NestedObject.Attributes, elem, fmt.Sprintf("%s%s[%d].", at, name, i))
			}
		}
	}
}

// proposedNewState follows Terraform's proposed new state rules for a
// refresh-then-plan: configurable attributes take the config value, and
// computed ones keep the prior value unless the config sets them.
func proposedNewState(t *testing.T, attrs map[string]schema.Attribute, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	var p, c map[string]tftypes.Value
	if err := prior.As(&p); err != nil {
		t.Fatalf("decoding prior: %v", err)
	}
	if err := config.As(&c); err != nil {
		t.Fatalf("decoding config: %v", err)
	}
	out := make(map[string]tftypes.Value, len(attrs))
	for name, a := range attrs {
		switch {
		case !a.IsComputed():
			out[name] = c[name]
		case a.IsOptional() && !c[name].IsNull():
			if n, ok := a.(schema.SingleNestedAttribute); ok && !p[name].IsNull() {
				out[name] = proposedNewState(t, n.Attributes, p[name], c[name])
			} else {
				out[name] = c[name]
			}
		default:
			out[name] = p[name]
		}
	}
	return tftypes.NewValue(prior.Type(), out)
}

func dynamicValue(t *testing.T, v tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(v.Type(), v)
	if err != nil {
		t.Fatalf("encoding value: %v", err)
	}
	return &dv
}

func unmarshalDynamic(t *testing.T, dv *tfprotov6.DynamicValue, typ tftypes.Type) tftypes.Value {
	t.Helper()
	v, err := dv.Unmarshal(typ)
	if err != nil {
		t.Fatalf("decoding value: %v", err)
	}
	return v
}

func requireNoDiagnostics(t *testing.T, step string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", step, d.Summary, d.Detail)
		}
	}
}

func newPlacementTestServer(t *testing.T, ctx context.Context, api *placementTestAPI) tfprotov6.ProviderServer {
	t.Helper()
	ts := httptest.NewServer(api)
	t.Cleanup(ts.Close)

	client := cloudflare.NewClient(
		option.WithBaseURL(ts.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)
	server := providerserver.NewProtocol6(&placementTestProvider{client: client})()
	configureResp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: dynamicValue(t, tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})),
	})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiagnostics(t, "configure", configureResp.Diagnostics)
	return server
}

// TestWorkersScriptPlacementLifecycle runs each placement shape through the
// provider protocol: validate, plan, create, refresh, and a second plan that
// must be empty. The mock API answers like the live one: the settings GET
// returns targets as integer IDs, and only the services GET returns them as
// objects.
func TestWorkersScriptPlacementLifecycle(t *testing.T) {
	tests := []struct {
		name         string
		placement    func(t *testing.T, ctx context.Context) map[string]tftypes.Value
		wantUploaded string
	}{
		{
			name: "targeted region target",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				return map[string]tftypes.Value{
					"mode":   tftypes.NewValue(tftypes.String, "targeted"),
					"target": placementTarget(t, ctx, "region", "aws:us-east-1"),
				}
			},
			wantUploaded: `{"mode":"targeted","target":[{"region":"aws:us-east-1"}]}`,
		},
		{
			name: "targeted hostname target",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				return map[string]tftypes.Value{
					"mode":   tftypes.NewValue(tftypes.String, "targeted"),
					"target": placementTarget(t, ctx, "hostname", "api.example.com"),
				}
			},
			wantUploaded: `{"mode":"targeted","target":[{"hostname":"api.example.com"}]}`,
		},
		{
			name: "targeted host target",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				return map[string]tftypes.Value{
					"mode":   tftypes.NewValue(tftypes.String, "targeted"),
					"target": placementTarget(t, ctx, "host", "db.example.com:5432"),
				}
			},
			wantUploaded: `{"mode":"targeted","target":[{"host":"db.example.com:5432"}]}`,
		},
		{
			name: "smart",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				return map[string]tftypes.Value{
					"mode": tftypes.NewValue(tftypes.String, "smart"),
				}
			},
			wantUploaded: `{"mode":"smart"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			api := &placementTestAPI{t: t}
			server := newPlacementTestServer(t, ctx, api)

			s := workers_script.ResourceSchema(ctx)
			objType := s.Type().TerraformType(ctx)
			config := placementConfig(t, ctx, tt.placement(t, ctx))
			assertConfigurable(t, s.Attributes, config, "")
			null := tftypes.NewValue(objType, nil)

			validateResp, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "cloudflare_workers_script",
				Config:   dynamicValue(t, config),
			})
			if err != nil {
				t.Fatal(err)
			}
			requireNoDiagnostics(t, "validate", validateResp.Diagnostics)

			planResp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
				TypeName:         "cloudflare_workers_script",
				PriorState:       dynamicValue(t, null),
				ProposedNewState: dynamicValue(t, config),
				Config:           dynamicValue(t, config),
			})
			if err != nil {
				t.Fatal(err)
			}
			requireNoDiagnostics(t, "plan", planResp.Diagnostics)

			applyResp, err := server.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
				TypeName:     "cloudflare_workers_script",
				PriorState:   dynamicValue(t, null),
				PlannedState: planResp.PlannedState,
				Config:       dynamicValue(t, config),
			})
			if err != nil {
				t.Fatal(err)
			}
			requireNoDiagnostics(t, "apply", applyResp.Diagnostics)
			planned := unmarshalDynamic(t, planResp.PlannedState, objType)
			applied := unmarshalDynamic(t, applyResp.NewState, objType)
			diffs, _ := planned.Diff(applied)
			for _, d := range diffs {
				// Terraform rejects an apply that changes a known planned value.
				if d.Value1 != nil && d.Value1.IsFullyKnown() {
					t.Errorf("apply changed planned %s: %v -> %v", d.Path, d.Value1, d.Value2)
				}
			}
			var appliedAttrs map[string]tftypes.Value
			if err := applied.As(&appliedAttrs); err != nil {
				t.Fatal(err)
			}
			if !appliedAttrs["placement"].IsFullyKnown() {
				t.Errorf("apply left unknown values in placement: %v", appliedAttrs["placement"])
			}
			if got := api.placementOr(""); got != tt.wantUploaded {
				t.Errorf("uploaded placement = %s, want %s", got, tt.wantUploaded)
			}

			readResp, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
				TypeName:     "cloudflare_workers_script",
				CurrentState: applyResp.NewState,
			})
			if err != nil {
				t.Fatal(err)
			}
			requireNoDiagnostics(t, "read", readResp.Diagnostics)

			prior := unmarshalDynamic(t, readResp.NewState, objType)
			proposed := proposedNewState(t, s.Attributes, prior, config)
			replanResp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
				TypeName:         "cloudflare_workers_script",
				PriorState:       readResp.NewState,
				ProposedNewState: dynamicValue(t, proposed),
				Config:           dynamicValue(t, config),
			})
			if err != nil {
				t.Fatal(err)
			}
			requireNoDiagnostics(t, "second plan", replanResp.Diagnostics)
			replanned := unmarshalDynamic(t, replanResp.PlannedState, objType)
			if !replanned.Equal(prior) {
				t.Error("second plan is not empty")
				diffs, _ := prior.Diff(replanned)
				for _, d := range diffs {
					// Computed values marked unknown follow from another change.
					if d.Value2 != nil && !d.Value2.IsKnown() {
						continue
					}
					t.Errorf("second plan changes %s: %v -> %v", d.Path, d.Value1, d.Value2)
				}
			}
		})
	}
}

// TestWorkersScriptPlacementLegacyFieldsRejected checks that the top-level
// region, hostname and host fail validation and point to target. The API
// rewrites them to mode "targeted" with a target, so they never converge.
func TestWorkersScriptPlacementLegacyFieldsRejected(t *testing.T) {
	tests := []struct {
		name      string
		placement map[string]tftypes.Value
		field     string
	}{
		{
			name:      "region",
			placement: map[string]tftypes.Value{"region": tftypes.NewValue(tftypes.String, "aws:us-east-1")},
			field:     "region",
		},
		{
			name: "targeted region",
			placement: map[string]tftypes.Value{
				"mode":   tftypes.NewValue(tftypes.String, "targeted"),
				"region": tftypes.NewValue(tftypes.String, "aws:us-east-1"),
			},
			field: "region",
		},
		{
			name: "targeted hostname",
			placement: map[string]tftypes.Value{
				"mode":     tftypes.NewValue(tftypes.String, "targeted"),
				"hostname": tftypes.NewValue(tftypes.String, "api.example.com"),
			},
			field: "hostname",
		},
		{
			name:      "host",
			placement: map[string]tftypes.Value{"host": tftypes.NewValue(tftypes.String, "db.example.com:5432")},
			field:     "host",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requirePlacementError(t, tt.placement, tt.field, `mode = "targeted"`, "target = [")
		})
	}
}

// requirePlacementError validates a config with the given placement and
// requires exactly one error, at placement.<field>, whose detail contains
// each of wantDetail.
func requirePlacementError(t *testing.T, placement map[string]tftypes.Value, field string, wantDetail ...string) {
	t.Helper()
	ctx := context.Background()
	server := newPlacementTestServer(t, ctx, &placementTestAPI{t: t})
	resp, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
		TypeName: "cloudflare_workers_script",
		Config:   dynamicValue(t, placementConfig(t, ctx, placement)),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := tftypes.NewAttributePath().WithAttributeName("placement").WithAttributeName(field)
	var found bool
	for _, d := range resp.Diagnostics {
		if d.Severity != tfprotov6.DiagnosticSeverityError {
			continue
		}
		if !d.Attribute.Equal(want) {
			t.Errorf("unexpected error at %v: %s: %s", d.Attribute, d.Summary, d.Detail)
			continue
		}
		found = true
		for _, w := range wantDetail {
			if !strings.Contains(d.Detail, w) {
				t.Errorf("error detail doesn't contain %q: %s", w, d.Detail)
			}
		}
	}
	if !found {
		t.Errorf("validate accepted the config, want an error at placement.%s", field)
	}
}

// TestWorkersScriptPlacementModeTargetMismatchRejected checks that target
// is only accepted with mode "targeted", and that mode "targeted" needs a
// target. The API ignores a target for any other mode and doesn't return it,
// so the plan never converges, and it rejects targeted mode with no target.
func TestWorkersScriptPlacementModeTargetMismatchRejected(t *testing.T) {
	tests := []struct {
		name       string
		placement  func(t *testing.T, ctx context.Context) map[string]tftypes.Value
		field      string
		wantDetail []string
	}{
		{
			name: "smart with target",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				return map[string]tftypes.Value{
					"mode":   tftypes.NewValue(tftypes.String, "smart"),
					"target": placementTarget(t, ctx, "region", "aws:us-east-1"),
				}
			},
			field:      "target",
			wantDetail: []string{`mode = "targeted"`, "remove target"},
		},
		{
			name: "target without mode",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				return map[string]tftypes.Value{
					"target": placementTarget(t, ctx, "hostname", "api.example.com"),
				}
			},
			field:      "target",
			wantDetail: []string{`mode = "targeted"`},
		},
		{
			name: "targeted without target",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				return map[string]tftypes.Value{
					"mode": tftypes.NewValue(tftypes.String, "targeted"),
				}
			},
			field:      "mode",
			wantDetail: []string{"target = [{ region = ", `mode = "smart"`},
		},
		{
			name: "targeted with empty target",
			placement: func(t *testing.T, ctx context.Context) map[string]tftypes.Value {
				_, placementType := placementTypes(t, ctx)
				return map[string]tftypes.Value{
					"mode":   tftypes.NewValue(tftypes.String, "targeted"),
					"target": tftypes.NewValue(placementType.AttributeTypes["target"], []tftypes.Value{}),
				}
			},
			field:      "mode",
			wantDetail: []string{"target = [{ region = "},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requirePlacementError(t, tt.placement(t, context.Background()), tt.field, tt.wantDetail...)
		})
	}
}
