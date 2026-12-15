package calls_sfu_app_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/calls_sfu_app"
)

const (
	testAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	testAppUID    = "2a95132c15732412d22c1476fa83f27a"
	testSecret    = "66bcf64aa8907b9f9d90ac17746a77ce394c393b92b3916633dc02846e608ad4"
)

// sfuAppResponse mirrors AppRESTResponse in cffs handlers/calls/app.go.
// Only POST /calls/apps sets the secret. GET, PUT and DELETE omit it.
func sfuAppResponse(name string, withSecret bool) string {
	secret := ""
	if withSecret {
		secret = fmt.Sprintf(`"secret": %q,`, testSecret)
	}
	return fmt.Sprintf(`{
		"result": {
			"uid": %q,
			"name": %q,
			%s
			"created": "2026-11-06T15:04:05.123456Z",
			"modified": "2026-11-06T15:04:05.123456Z"
		},
		"success": true,
		"errors": [],
		"messages": []
	}`, testAppUID, name, secret)
}

func newSFUAppResource(t *testing.T, baseURL string) *calls_sfu_app.CallsSFUAppResource {
	t.Helper()
	r := calls_sfu_app.NewResource().(*calls_sfu_app.CallsSFUAppResource)
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure: %v", resp.Diagnostics)
	}
	return r
}

func sfuAppServer(t *testing.T) *httptest.Server {
	t.Helper()
	base := "/accounts/" + testAccountID + "/calls/apps"
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == base:
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, sfuAppResponse("my-app", true))
		case r.Method == http.MethodGet && r.URL.Path == base+"/"+testAppUID:
			fmt.Fprint(w, sfuAppResponse("my-app", false))
		case r.Method == http.MethodPut && r.URL.Path == base+"/"+testAppUID:
			fmt.Fprint(w, sfuAppResponse("renamed", false))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
}

func sfuAppState(t *testing.T, ctx context.Context) tfsdk.State {
	t.Helper()
	model := calls_sfu_app.CallsSFUAppModel{
		AccountID: types.StringValue(testAccountID),
		AppID:     types.StringValue(testAppUID),
		Name:      types.StringValue("my-app"),
		Created:   timetypes.NewRFC3339ValueMust("2026-11-06T15:04:05.123456Z"),
		Modified:  timetypes.NewRFC3339ValueMust("2026-11-06T15:04:05.123456Z"),
		Secret:    types.StringValue(testSecret),
		UID:       types.StringValue(testAppUID),
	}
	state := tfsdk.State{Schema: calls_sfu_app.ResourceSchema(ctx)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	return state
}

func sfuAppModel(t *testing.T, ctx context.Context, state tfsdk.State) calls_sfu_app.CallsSFUAppModel {
	t.Helper()
	var model calls_sfu_app.CallsSFUAppModel
	if diags := state.Get(ctx, &model); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	return model
}

func TestCallsSFUAppCreateStoresSecret(t *testing.T) {
	ctx := context.Background()
	srv := sfuAppServer(t)
	defer srv.Close()

	s := calls_sfu_app.ResourceSchema(ctx)
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, testAccountID),
		"app_id":     tftypes.NewValue(tftypes.String, nil),
		"name":       tftypes.NewValue(tftypes.String, "my-app"),
		"created":    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"modified":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"secret":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"uid":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})}

	r := newSFUAppResource(t, srv.URL)
	resp := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create: %v", resp.Diagnostics)
	}

	if got := sfuAppModel(t, ctx, resp.State).Secret; got.ValueString() != testSecret {
		t.Errorf("secret = %s, want the secret from the create response", got)
	}
}

// PUT never returns the secret. Renaming the app must not drop it from state.
func TestCallsSFUAppUpdateKeepsSecret(t *testing.T) {
	ctx := context.Background()
	srv := sfuAppServer(t)
	defer srv.Close()

	state := sfuAppState(t, ctx)
	s := calls_sfu_app.ResourceSchema(ctx)
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, testAccountID),
		"app_id":     tftypes.NewValue(tftypes.String, testAppUID),
		"name":       tftypes.NewValue(tftypes.String, "renamed"),
		"created":    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"modified":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"secret":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"uid":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})}

	r := newSFUAppResource(t, srv.URL)
	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update: %v", resp.Diagnostics)
	}

	got := sfuAppModel(t, ctx, resp.State)
	if got.Name.ValueString() != "renamed" {
		t.Errorf("name = %s, want renamed", got.Name)
	}
	if got.Secret.ValueString() != testSecret {
		t.Errorf("secret = %s, want it kept from state", got.Secret)
	}
}

// GET never returns the secret, so a refresh must keep it from state.
func TestCallsSFUAppReadKeepsSecret(t *testing.T) {
	ctx := context.Background()
	srv := sfuAppServer(t)
	defer srv.Close()

	state := sfuAppState(t, ctx)
	r := newSFUAppResource(t, srv.URL)
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read: %v", resp.Diagnostics)
	}

	if got := sfuAppModel(t, ctx, resp.State).Secret; got.ValueString() != testSecret {
		t.Errorf("secret = %s, want it kept from state", got)
	}
}
