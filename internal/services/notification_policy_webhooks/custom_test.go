package notification_policy_webhooks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRedactedURL(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"https://hooks.slack.com/services/T0/B0/XXXX", "https://hooks.slack.com/...", true},
		{"https://chat.googleapis.com/v1/spaces/X/messages?key=k&token=t", "https://chat.googleapis.com/...", true},
		{"https://example.com:8443/hook?api_key=secret", "https://example.com:8443/...", true},
		{"https://user:pass@example.com/a/b#frag", "https://example.com/...", true},
		{"https://example.com", "https://example.com/...", true},
		{"http://example.com/hook", "http://example.com/...", true},
		{"", "", false},
		{"/just/a/path", "", false},
		{"not a url", "", false},
	}
	for _, c := range cases {
		got, ok := redactedURL(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("redactedURL(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestKeepConfiguredURL(t *testing.T) {
	const slack = "https://hooks.slack.com/services/T0/B0/XXXX"
	cases := []struct {
		name       string
		prior, api types.String
		want       types.String
	}{
		{"display form keeps prior", types.StringValue(slack), types.StringValue("https://hooks.slack.com/..."), types.StringValue(slack)},
		{"unredacted api value is kept", types.StringValue(slack), types.StringValue(slack), types.StringValue(slack)},
		{"host changed shows drift", types.StringValue(slack), types.StringValue("https://evil.example.com/..."), types.StringValue("https://evil.example.com/...")},
		{"scheme changed shows drift", types.StringValue(slack), types.StringValue("http://hooks.slack.com/..."), types.StringValue("http://hooks.slack.com/...")},
		{"port changed shows drift", types.StringValue("https://example.com:8443/h"), types.StringValue("https://example.com/..."), types.StringValue("https://example.com/...")},
		{"null prior (import)", types.StringNull(), types.StringValue("https://hooks.slack.com/..."), types.StringValue("https://hooks.slack.com/...")},
		{"an empty api url is kept as is", types.StringValue(slack), types.StringValue(""), types.StringValue("")},
		{"unparseable prior", types.StringValue("not a url"), types.StringValue("https://hooks.slack.com/..."), types.StringValue("https://hooks.slack.com/...")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := keepConfiguredURL(c.prior, c.api); !got.Equal(c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// readURL runs Read against an API that returns apiURL and reports the url left in state.
func readURL(t *testing.T, stateURL, apiURL string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":{"id":"wh1","name":"hook","type":"slack","url":"` + apiURL + `","created_at":"2026-01-01T00:00:00Z"}}`))
	}))
	defer srv.Close()

	ctx := context.Background()
	r := &NotificationPolicyWebhooksResource{
		client: cloudflare.NewClient(option.WithBaseURL(srv.URL), option.WithAPIToken("t"), option.WithMaxRetries(0)),
	}
	var sch resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &sch)

	state := tfsdk.State{Schema: sch.Schema}
	diags := state.Set(ctx, &NotificationPolicyWebhooksModel{
		ID:        types.StringValue("wh1"),
		AccountID: types.StringValue("acc"),
		URL:       types.StringValue(stateURL),
		Name:      types.StringValue("hook"),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got NotificationPolicyWebhooksModel
	if d := resp.State.Get(ctx, &got); d.HasError() {
		t.Fatal(d)
	}
	return got.URL.ValueString()
}

func TestReadKeepsConfiguredURLWhenAPIReturnsDisplayForm(t *testing.T) {
	const slack = "https://hooks.slack.com/services/T0/B0/XXXX"
	if got := readURL(t, slack, "https://hooks.slack.com/..."); got != slack {
		t.Errorf("url in state = %q, want the configured url", got)
	}
}

func TestReadShowsDriftWhenHostChanged(t *testing.T) {
	const slack = "https://hooks.slack.com/services/T0/B0/XXXX"
	const other = "https://other.example.com/..."
	if got := readURL(t, slack, other); got != other {
		t.Errorf("url in state = %q, want %q", got, other)
	}
}

func TestRequiresReplaceUnlessDisplayForm(t *testing.T) {
	const slack = "https://hooks.slack.com/services/T0/B0/XXXX"
	present := tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, map[string]tftypes.Value{})
	cases := []struct {
		name   string
		state  types.String
		config types.String
		want   bool
	}{
		{"state holds the display form of the config", types.StringValue("https://hooks.slack.com/..."), types.StringValue(slack), false},
		{"host changed", types.StringValue("https://hooks.slack.com/..."), types.StringValue("https://evil.example.com/hook"), true},
		{"scheme changed", types.StringValue("https://hooks.slack.com/..."), types.StringValue("http://hooks.slack.com/hook"), true},
		{"full url changed", types.StringValue(slack), types.StringValue("https://hooks.slack.com/services/T1/B1/YYYY"), true},
		{"unparseable config", types.StringValue("https://hooks.slack.com/..."), types.StringValue("not a url"), true},
		{"unknown config", types.StringValue("https://hooks.slack.com/..."), types.StringUnknown(), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := planmodifier.StringRequest{
				State:       tfsdk.State{Raw: present},
				Plan:        tfsdk.Plan{Raw: present},
				StateValue:  c.state,
				ConfigValue: c.config,
				PlanValue:   c.config,
			}
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			requiresReplaceUnlessDisplayForm().PlanModifyString(context.Background(), req, resp)
			if resp.RequiresReplace != c.want {
				t.Errorf("RequiresReplace = %v, want %v", resp.RequiresReplace, c.want)
			}
		})
	}
}

func TestURLSchemaUsesDisplayFormReplaceModifier(t *testing.T) {
	ctx := context.Background()
	attr, ok := ResourceSchema(ctx).Attributes["url"].(schema.StringAttribute)
	if !ok {
		t.Fatal("url is not a string attribute")
	}
	want := requiresReplaceUnlessDisplayForm().Description(ctx)
	for _, m := range attr.PlanModifiers {
		if m.Description(ctx) == want {
			return
		}
	}
	t.Fatal("url does not use requiresReplaceUnlessDisplayForm, so a regeneration dropped the patch")
}
