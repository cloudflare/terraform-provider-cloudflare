// This file is intentionally NOT code-generated.

package zero_trust_access_application_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_access_application"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	sessionAppZoneID = "0123456789abcdef0123456789abcdef"
	sessionAppID     = "adee7695-0dd3-4431-a2ec-58bc705af744"
	sessionPolicyID  = "1da51942-cec8-466f-91af-095222bd02ce"
)

// accessAppsFake stores the session_duration of an application's one policy
// the way the Access API does: as sent on POST and PUT for an inline policy,
// omitted when empty, with no default. GET answers like the response in
// GitHub #7481.
type accessAppsFake struct {
	mu sync.Mutex
	// reusable makes the policy a reusable one: POST and PUT reference it by
	// id, and GET expands it with its own session_duration.
	reusable bool
	// policySessionDuration is the stored session_duration of the policy; ""
	// means none.
	policySessionDuration string
	// sent is the policy session_duration of each POST or PUT, nil when the
	// request left it out.
	sent []*string
}

func (f *accessAppsFake) setPolicySessionDuration(d string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.policySessionDuration = d
}

func (f *accessAppsFake) lastSent(t *testing.T) *string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		t.Fatal("no POST or PUT was sent")
	}
	return f.sent[len(f.sent)-1]
}

func (f *accessAppsFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	apps := "/zones/" + sessionAppZoneID + "/access/apps"
	switch {
	case r.Method == http.MethodPost && r.URL.Path == apps,
		r.Method == http.MethodPut && r.URL.Path == apps+"/"+sessionAppID:
		var body struct {
			Policies []struct {
				SessionDuration *string `json:"session_duration"`
			} `json:"policies"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Policies) != 1 {
			http.Error(w, "want one policy", http.StatusBadRequest)
			return
		}
		f.sent = append(f.sent, body.Policies[0].SessionDuration)
		if !f.reusable {
			f.policySessionDuration = ""
			if d := body.Policies[0].SessionDuration; d != nil {
				f.policySessionDuration = *d
			}
		}
	case r.Method == http.MethodGet && r.URL.Path == apps+"/"+sessionAppID:
	default:
		http.Error(w, "unexpected request "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		return
	}

	policy := map[string]any{
		"created_at": "2026-11-20T22:19:32Z",
		"decision":   "allow",
		"exclude":    []any{},
		"id":         sessionPolicyID,
		"include":    []any{map[string]any{"email_domain": map[string]any{"domain": "example.com"}}},
		"name":       "allow-corp",
		"require":    []any{},
		"uid":        sessionPolicyID,
		"updated_at": "2026-11-20T22:30:43Z",
		"reusable":   f.reusable,
		"precedence": 1,
	}
	if f.policySessionDuration != "" {
		policy["session_duration"] = f.policySessionDuration
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":  true,
		"errors":   []any{},
		"messages": []any{},
		"result": map[string]any{
			"id":                            sessionAppID,
			"uid":                           sessionAppID,
			"type":                          "self_hosted",
			"name":                          "app.example.com",
			"aud":                           "047c389f3a5e11e94068d14d18c3fa4d80adcdd7214c5fd464ae8d9d7a09d4d1",
			"created_at":                    "2026-11-20T22:19:32Z",
			"updated_at":                    "2026-11-20T22:30:43Z",
			"domain":                        "app.example.com",
			"self_hosted_domains":           []any{"app.example.com"},
			"destinations":                  []any{map[string]any{"type": "public", "uri": "app.example.com"}},
			"app_launcher_visible":          true,
			"allowed_idps":                  []any{},
			"tags":                          []any{},
			"auto_redirect_to_identity":     false,
			"policies":                      []any{policy},
			"session_duration":              "12h",
			"enable_binding_cookie":         false,
			"http_only_cookie_attribute":    true,
			"options_preflight_bypass":      false,
			"eager_redirect_cookie_setting": true,
		},
	})
}

// objectValue builds an object of type typ with the given attributes set and
// every other attribute null.
func objectValue(t *testing.T, typ tftypes.Type, set map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	obj, ok := typ.(tftypes.Object)
	if !ok {
		t.Fatalf("%s is not an object type", typ)
	}
	attrs := make(map[string]tftypes.Value, len(obj.AttributeTypes))
	for name, at := range obj.AttributeTypes {
		attrs[name] = tftypes.NewValue(at, nil)
	}
	for name, v := range set {
		if _, ok := attrs[name]; !ok {
			t.Fatalf("no attribute %q", name)
		}
		attrs[name] = v
	}
	return tftypes.NewValue(obj, attrs)
}

// sessionAppConfig is the configuration from GitHub #7481, with the policy's
// session_duration set to policySessionDuration, or left out when it is nil.
func sessionAppConfig(t *testing.T, h *test_helpers.ResourceProtocol, policySessionDuration *string) tftypes.Value {
	t.Helper()
	sessionDuration := tftypes.NewValue(tftypes.String, nil)
	if policySessionDuration != nil {
		sessionDuration = tftypes.NewValue(tftypes.String, *policySessionDuration)
	}
	return appConfig(t, h, "self_hosted", func(include tftypes.Value) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"name":             tftypes.NewValue(tftypes.String, "allow-corp"),
			"decision":         tftypes.NewValue(tftypes.String, "allow"),
			"precedence":       tftypes.NewValue(tftypes.Number, 1),
			"session_duration": sessionDuration,
			"include":          include,
		}
	})
}

// appConfig builds an application of type appType with one destination and
// one policy. policy returns the policy's attributes, given an include of
// `email_domain = { domain = "example.com" }`.
func appConfig(t *testing.T, h *test_helpers.ResourceProtocol, appType string, policy func(include tftypes.Value) map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	schemaType, ok := zero_trust_access_application.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not an object")
	}
	destinationsType, ok := schemaType.AttributeTypes["destinations"].(tftypes.List)
	if !ok {
		t.Fatal("destinations is not a list")
	}
	policiesType, ok := schemaType.AttributeTypes["policies"].(tftypes.List)
	if !ok {
		t.Fatal("policies is not a list")
	}
	policyType, ok := policiesType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatal("a policy is not an object")
	}
	includeType, ok := policyType.AttributeTypes["include"].(tftypes.Set)
	if !ok {
		t.Fatal("include is not a set")
	}
	includeRuleType, ok := includeType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatal("an include rule is not an object")
	}
	include := tftypes.NewValue(includeType, []tftypes.Value{
		objectValue(t, includeRuleType, map[string]tftypes.Value{
			"email_domain": objectValue(t, includeRuleType.AttributeTypes["email_domain"], map[string]tftypes.Value{
				"domain": tftypes.NewValue(tftypes.String, "example.com"),
			}),
		}),
	})
	return h.Config(map[string]tftypes.Value{
		"zone_id":          tftypes.NewValue(tftypes.String, sessionAppZoneID),
		"name":             tftypes.NewValue(tftypes.String, "app.example.com"),
		"type":             tftypes.NewValue(tftypes.String, appType),
		"session_duration": tftypes.NewValue(tftypes.String, "12h"),
		"destinations": tftypes.NewValue(destinationsType, []tftypes.Value{
			objectValue(t, destinationsType.ElementType, map[string]tftypes.Value{
				"type": tftypes.NewValue(tftypes.String, "public"),
				"uri":  tftypes.NewValue(tftypes.String, "app.example.com"),
			}),
		}),
		"policies": tftypes.NewValue(policiesType, []tftypes.Value{objectValue(t, policyType, policy(include))}),
	})
}

// policySessionDuration returns policies[0].session_duration of a state or a
// plan, or nil when it is null.
func policySessionDuration(t *testing.T, app tftypes.Value) *string {
	t.Helper()
	var policies []tftypes.Value
	if err := test_helpers.Attr(t, app, "policies").As(&policies); err != nil || len(policies) != 1 {
		t.Fatalf("policies = %v (%v), want one policy", policies, err)
	}
	var d *string
	if err := test_helpers.Attr(t, policies[0], "session_duration").As(&d); err != nil {
		t.Fatalf("session_duration: %v", err)
	}
	return d
}

// refresh runs Read on a state, as `terraform plan` does before planning.
// ResourceProtocol has no Read step, so this calls the resource directly.
func refresh(t *testing.T, client *cloudflare.Client, state tftypes.Value) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	r := zero_trust_access_application.NewResource()
	configurable, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("the resource doesn't implement Configure")
	}
	configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: client}, &resource.ConfigureResponse{})
	prior := tfsdk.State{Schema: zero_trust_access_application.ResourceSchema(ctx), Raw: state}
	resp := resource.ReadResponse{State: prior}
	r.Read(ctx, resource.ReadRequest{State: prior}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("refresh: %v", resp.Diagnostics)
	}
	return resp.State.Raw
}

func newSessionApp(t *testing.T) (*accessAppsFake, *cloudflare.Client, *test_helpers.ResourceProtocol) {
	t.Helper()
	fake := &accessAppsFake{}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	return fake, client, test_helpers.NewResourceProtocol(t, client, zero_trust_access_application.NewResource)
}

func create(t *testing.T, h *test_helpers.ResourceProtocol, config tftypes.Value) tftypes.Value {
	t.Helper()
	planned, _ := h.Plan(h.Null(), config)
	state, diags := h.Apply(h.Null(), planned, config)
	for _, d := range diags {
		t.Errorf("create: %s: %s", d.Summary, d.Detail)
	}
	if t.Failed() {
		t.FailNow()
	}
	return state
}

func ptr(s string) *string { return &s }

func stringOrNil(s *string) string {
	if s == nil {
		return "<null>"
	}
	return *s
}

// A policy session_duration set in the configuration is sent on create, and a
// change made outside Terraform shows in the next plan. Before, the attribute
// didn't exist: Terraform dropped it and never saw the policy's session.
func TestAccessApplicationPolicySessionDurationDetectsDrift(t *testing.T) {
	fake, client, h := newSessionApp(t)
	config := sessionAppConfig(t, h, ptr("12h"))

	state := create(t, h, config)
	if got := fake.lastSent(t); got == nil || *got != "12h" {
		t.Fatalf("create sent policy session_duration %s, want 12h", stringOrNil(got))
	}
	if got := policySessionDuration(t, state); got == nil || *got != "12h" {
		t.Fatalf("state after create: policy session_duration %s, want 12h", stringOrNil(got))
	}

	// Lengthened in the dashboard, as in GitHub #7481.
	fake.setPolicySessionDuration("24h")
	state = refresh(t, client, state)
	if got := policySessionDuration(t, state); got == nil || *got != "24h" {
		t.Fatalf("state after refresh: policy session_duration %s, want 24h", stringOrNil(got))
	}
	planned, _ := h.Plan(state, config)
	if planned.Equal(state) {
		t.Fatal("plan shows no change, want policy session_duration 24h -> 12h")
	}
	if got := policySessionDuration(t, planned); got == nil || *got != "12h" {
		t.Fatalf("planned policy session_duration %s, want 12h", stringOrNil(got))
	}

	state, diags := h.Apply(state, planned, config)
	for _, d := range diags {
		t.Fatalf("update: %s: %s", d.Summary, d.Detail)
	}
	if got := fake.lastSent(t); got == nil || *got != "12h" {
		t.Fatalf("update sent policy session_duration %s, want 12h", stringOrNil(got))
	}
	state = refresh(t, client, state)
	if planned, _ := h.Plan(state, config); !planned.Equal(state) {
		t.Fatal("plan after update shows a change, want none")
	}
}

// An inline policy without session_duration in the configuration stays null
// while the API holds none, so the plan stays empty. One set outside Terraform
// shows as drift: the next apply sends the policy without it, which clears it.
func TestAccessApplicationPolicySessionDurationUnset(t *testing.T) {
	fake, client, h := newSessionApp(t)
	config := sessionAppConfig(t, h, nil)

	state := create(t, h, config)
	if got := fake.lastSent(t); got != nil {
		t.Fatalf("create sent policy session_duration %s, want none", *got)
	}
	state = refresh(t, client, state)
	if got := policySessionDuration(t, state); got != nil {
		t.Fatalf("state after refresh: policy session_duration %s, want null", *got)
	}
	if planned, _ := h.Plan(state, config); !planned.Equal(state) {
		t.Fatal("plan shows a change, want none")
	}

	fake.setPolicySessionDuration("24h")
	state = refresh(t, client, state)
	if got := policySessionDuration(t, state); got == nil || *got != "24h" {
		t.Fatalf("state after refresh: policy session_duration %s, want 24h", stringOrNil(got))
	}
	planned, _ := h.Plan(state, config)
	if got := policySessionDuration(t, planned); got != nil {
		t.Fatalf("planned policy session_duration %s, want null", *got)
	}
}

// A reusable policy referenced by id comes back expanded with its own
// session_duration. The application keeps it null, so the plan stays empty,
// after create and after import.
func TestAccessApplicationReusablePolicySessionDurationStaysNull(t *testing.T) {
	fake, client, h := newSessionApp(t)
	fake.reusable = true
	fake.setPolicySessionDuration("24h")
	config := appConfig(t, h, "self_hosted", func(tftypes.Value) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"id":         tftypes.NewValue(tftypes.String, sessionPolicyID),
			"precedence": tftypes.NewValue(tftypes.Number, 1),
		}
	})

	state := create(t, h, config)
	if got := fake.lastSent(t); got != nil {
		t.Fatalf("create sent policy session_duration %s, want none", *got)
	}
	state = refresh(t, client, state)
	if got := policySessionDuration(t, state); got != nil {
		t.Fatalf("state after refresh: policy session_duration %s, want null", *got)
	}
	if planned, _ := h.Plan(state, config); !planned.Equal(state) {
		t.Fatal("plan shows a change, want none")
	}

	imported := h.Import("zones/" + sessionAppZoneID + "/" + sessionAppID)
	if got := policySessionDuration(t, imported); got != nil {
		t.Fatalf("state after import: policy session_duration %s, want null", *got)
	}
}

// Removing session_duration from the configuration plans it away and sends
// the policy without it, which the API stores as no policy session.
func TestAccessApplicationPolicySessionDurationRemoved(t *testing.T) {
	fake, client, h := newSessionApp(t)
	state := create(t, h, sessionAppConfig(t, h, ptr("12h")))

	config := sessionAppConfig(t, h, nil)
	planned, _ := h.Plan(state, config)
	if got := policySessionDuration(t, planned); got != nil {
		t.Fatalf("planned policy session_duration %s, want null", *got)
	}
	state, diags := h.Apply(state, planned, config)
	for _, d := range diags {
		t.Fatalf("update: %s: %s", d.Summary, d.Detail)
	}
	if got := fake.lastSent(t); got != nil {
		t.Fatalf("update sent policy session_duration %s, want none", *got)
	}
	state = refresh(t, client, state)
	if planned, _ := h.Plan(state, config); !planned.Equal(state) {
		t.Fatal("plan after update shows a change, want none")
	}
}

// The API accepts a policy session_duration only on a policy created in the
// application, and refuses it for infrastructure applications.
func TestAccessApplicationPolicySessionDurationValidation(t *testing.T) {
	_, _, h := newSessionApp(t)
	inline := func(d string) func(tftypes.Value) map[string]tftypes.Value {
		return func(include tftypes.Value) map[string]tftypes.Value {
			return map[string]tftypes.Value{
				"decision":         tftypes.NewValue(tftypes.String, "allow"),
				"session_duration": tftypes.NewValue(tftypes.String, d),
				"include":          include,
			}
		}
	}
	for _, tc := range []struct {
		name      string
		appType   string
		policy    func(tftypes.Value) map[string]tftypes.Value
		wantError bool
	}{
		{"inline", "self_hosted", inline("12h"), false},
		{"compound", "self_hosted", inline("2h45m"), false},
		{"invalid unit", "self_hosted", inline("1d"), true},
		{"infrastructure", "infrastructure", inline("12h"), true},
		{"reusable policy", "self_hosted", func(tftypes.Value) map[string]tftypes.Value {
			return map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, sessionPolicyID),
				"session_duration": tftypes.NewValue(tftypes.String, "12h"),
			}
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			resourceSchema := zero_trust_access_application.ResourceSchema(ctx)
			policies, ok := resourceSchema.Attributes["policies"].(schema.ListNestedAttribute)
			if !ok {
				t.Fatal("policies is not a list nested attribute")
			}
			attribute, ok := policies.NestedObject.Attributes["session_duration"].(schema.StringAttribute)
			if !ok {
				t.Fatal("policies has no session_duration string attribute")
			}
			config := tfsdk.Config{Schema: resourceSchema, Raw: appConfig(t, h, tc.appType, tc.policy)}
			p := path.Root("policies").AtListIndex(0).AtName("session_duration")
			var value types.String
			if diags := config.GetAttribute(ctx, p, &value); diags.HasError() {
				t.Fatalf("read session_duration: %v", diags)
			}
			req := validator.StringRequest{Config: config, ConfigValue: value, Path: p, PathExpression: p.Expression()}
			var resp validator.StringResponse
			for _, v := range attribute.Validators {
				v.ValidateString(ctx, req, &resp)
			}
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Errorf("validation errors = %v, want error %v", resp.Diagnostics, tc.wantError)
			}
		})
	}
}
