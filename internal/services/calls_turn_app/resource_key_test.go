package calls_turn_app_test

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

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/calls_turn_app"
)

const (
	testAccountID = "023e105f4ecef8ad9ca31a8372d0c353"
	testKeyUID    = "2a95132c15732412d22c1476fa83f27a"
	testSecret    = "66bcf64aa8907b9f9d90ac17746a77ce394c393b92b3916633dc02846e608ad4"
)

// turnKeyResponse mirrors TURNKeyRESTResponse in cffs handlers/calls/turn_keys.go.
// Only POST /calls/turn_keys sets the secret. GET, PUT and DELETE omit it.
func turnKeyResponse(name string, withSecret bool) string {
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
	}`, testKeyUID, name, secret)
}

func newTURNAppResource(t *testing.T, baseURL string) *calls_turn_app.CallsTURNAppResource {
	t.Helper()
	r := calls_turn_app.NewResource().(*calls_turn_app.CallsTURNAppResource)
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

func turnAppServer(t *testing.T) *httptest.Server {
	t.Helper()
	base := "/accounts/" + testAccountID + "/calls/turn_keys"
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == base:
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, turnKeyResponse("my-turn-key", true))
		case r.Method == http.MethodGet && r.URL.Path == base+"/"+testKeyUID:
			fmt.Fprint(w, turnKeyResponse("my-turn-key", false))
		case r.Method == http.MethodPut && r.URL.Path == base+"/"+testKeyUID:
			fmt.Fprint(w, turnKeyResponse("renamed", false))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
}

func turnAppState(t *testing.T, ctx context.Context) tfsdk.State {
	t.Helper()
	model := calls_turn_app.CallsTURNAppModel{
		AccountID: types.StringValue(testAccountID),
		KeyID:     types.StringValue(testKeyUID),
		Name:      types.StringValue("my-turn-key"),
		Created:   timetypes.NewRFC3339ValueMust("2026-11-06T15:04:05.123456Z"),
		Key:       types.StringValue(testSecret),
		Modified:  timetypes.NewRFC3339ValueMust("2026-11-06T15:04:05.123456Z"),
		UID:       types.StringValue(testKeyUID),
	}
	state := tfsdk.State{Schema: calls_turn_app.ResourceSchema(ctx)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	return state
}

func turnAppModel(t *testing.T, ctx context.Context, state tfsdk.State) calls_turn_app.CallsTURNAppModel {
	t.Helper()
	var model calls_turn_app.CallsTURNAppModel
	if diags := state.Get(ctx, &model); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	return model
}

// The create response carries the credential as "secret", not "key" (GH-7412).
func TestCallsTURNAppCreateStoresKeyFromSecret(t *testing.T) {
	ctx := context.Background()
	srv := turnAppServer(t)
	defer srv.Close()

	s := calls_turn_app.ResourceSchema(ctx)
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, testAccountID),
		"key_id":     tftypes.NewValue(tftypes.String, nil),
		"name":       tftypes.NewValue(tftypes.String, "my-turn-key"),
		"created":    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"key":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"modified":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"uid":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})}

	r := newTURNAppResource(t, srv.URL)
	resp := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create: %v", resp.Diagnostics)
	}

	if got := turnAppModel(t, ctx, resp.State).Key; got.ValueString() != testSecret {
		t.Errorf("key = %s, want the secret from the create response", got)
	}
}

// GET never returns the secret, so a refresh must keep the key from state.
func TestCallsTURNAppReadKeepsKey(t *testing.T) {
	ctx := context.Background()
	srv := turnAppServer(t)
	defer srv.Close()

	state := turnAppState(t, ctx)
	r := newTURNAppResource(t, srv.URL)
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read: %v", resp.Diagnostics)
	}

	if got := turnAppModel(t, ctx, resp.State).Key; got.ValueString() != testSecret {
		t.Errorf("key = %s, want it kept from state", got)
	}
}

// PUT never returns the secret. Renaming the key must not drop it from state.
func TestCallsTURNAppUpdateKeepsKey(t *testing.T) {
	ctx := context.Background()
	srv := turnAppServer(t)
	defer srv.Close()

	state := turnAppState(t, ctx)
	s := calls_turn_app.ResourceSchema(ctx)
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, testAccountID),
		"key_id":     tftypes.NewValue(tftypes.String, testKeyUID),
		"name":       tftypes.NewValue(tftypes.String, "renamed"),
		"created":    tftypes.NewValue(tftypes.String, "2026-11-06T15:04:05.123456Z"),
		"key":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"modified":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"uid":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})}

	r := newTURNAppResource(t, srv.URL)
	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update: %v", resp.Diagnostics)
	}

	if got := turnAppModel(t, ctx, resp.State).Name; got.ValueString() != "renamed" {
		t.Errorf("name = %s, want renamed", got)
	}
	if got := turnAppModel(t, ctx, resp.State).Key; got.ValueString() != testSecret {
		t.Errorf("key = %s, want it kept from state", got)
	}
}
