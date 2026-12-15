package stream_key

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newStreamKeyResource(t *testing.T, body string) *StreamKeyResource {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/accounts/account-under-test/stream/keys" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(ts.Close)

	r := NewResource().(*StreamKeyResource)
	client := cloudflare.NewClient(option.WithBaseURL(ts.URL), option.WithAPIToken("test-token"))
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", resp.Diagnostics)
	}
	return r
}

func readStreamKey(t *testing.T, r *StreamKeyResource, model *StreamKeyModel) *resource.ReadResponse {
	t.Helper()
	ctx := context.Background()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("failed to set state: %v", diags)
	}
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	return resp
}

func stateAfterRead(t *testing.T, resp *resource.ReadResponse) StreamKeyModel {
	t.Helper()
	var got StreamKeyModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read state: %v", diags)
	}
	return got
}

func TestRead_KeepsIDAndCreatedFromKeyList(t *testing.T) {
	r := newStreamKeyResource(t, listResponse)
	model := stateFor(t, secondKeyID)
	model.Created = timetypes.NewRFC3339Null()
	model.KeyID = types.StringValue("key-id-from-create")

	got := stateAfterRead(t, readStreamKey(t, r, model))

	if got.ID.ValueString() != secondKeyID {
		t.Errorf("id = %v, want %q", got.ID, secondKeyID)
	}
	assertCreated(t, got.Created, "2026-01-01T00:01:00.000000Z")
	if got.KeyID.ValueString() != "key-id-from-create" {
		t.Errorf("key_id = %v, want it preserved from state", got.KeyID)
	}
	if got.Jwk != model.Jwk || got.Pem != model.Pem {
		t.Error("jwk or pem changed on refresh")
	}
}

// State written by the previous Read has a null id but still holds the jwk.
func TestRead_HealsNullIDFromJWK(t *testing.T) {
	r := newStreamKeyResource(t, listResponse)
	model := stateFor(t, firstKeyID)
	model.ID = types.StringNull()
	model.Created = timetypes.NewRFC3339Null()

	got := stateAfterRead(t, readStreamKey(t, r, model))

	if got.ID.ValueString() != firstKeyID {
		t.Errorf("id = %v, want %q", got.ID, firstKeyID)
	}
	assertCreated(t, got.Created, "2026-01-01T00:00:00.000000Z")
}

// importedByEarlierVersion is the state an import with an earlier version
// wrote: the list was decoded as a single key, so only account_id is set.
func importedByEarlierVersion() *StreamKeyModel {
	return &StreamKeyModel{
		ID:        types.StringValue(""),
		AccountID: types.StringValue("account-under-test"),
		Created:   timetypes.NewRFC3339Null(),
		Jwk:       types.StringNull(),
		KeyID:     types.StringNull(),
		Pem:       types.StringNull(),
	}
}

func warningDetails(resp *resource.ReadResponse) string {
	var b strings.Builder
	for _, d := range resp.Diagnostics.Warnings() {
		b.WriteString(d.Summary() + ": " + d.Detail() + "\n")
	}
	return b.String()
}

func TestRead_RecoversOnlyKeyWhenStateHasNoID(t *testing.T) {
	r := newStreamKeyResource(t, oneKeyResponse)

	resp := readStreamKey(t, r, importedByEarlierVersion())
	got := stateAfterRead(t, resp)

	if got.ID.ValueString() != secondKeyID {
		t.Errorf("id = %v, want %q", got.ID, secondKeyID)
	}
	assertCreated(t, got.Created, "2026-03-01T00:00:00.000000Z")
	if resp.Diagnostics.WarningsCount() != 1 {
		t.Fatalf("expected one warning, got %v", resp.Diagnostics)
	}
	if details := warningDetails(resp); !strings.Contains(details, "account-under-test/"+secondKeyID) {
		t.Errorf("warning does not give the re-import ID: %s", details)
	}
}

func TestRead_KeepsStateWhenStateHasNoIDAndSeveralKeys(t *testing.T) {
	r := newStreamKeyResource(t, threeKeysResponse)
	model := importedByEarlierVersion()

	resp := readStreamKey(t, r, model)
	got := stateAfterRead(t, resp)

	if got != *model {
		t.Errorf("state changed on refresh: got %+v, want %+v", got, *model)
	}
	if resp.Diagnostics.WarningsCount() != 1 {
		t.Fatalf("expected one warning, got %v", resp.Diagnostics)
	}
	details := warningDetails(resp)
	for _, want := range []string{streamKeyImportFormat, "account-under-test/<key_id>", firstKeyID, secondKeyID, thirdKeyID} {
		if !strings.Contains(details, want) {
			t.Errorf("warning does not mention %q: %s", want, details)
		}
	}
}

func TestRead_RemovesResourceWhenStateHasNoIDAndNoKeys(t *testing.T) {
	r := newStreamKeyResource(t, `{"success": true, "errors": [], "messages": [], "result": []}`)

	resp := readStreamKey(t, r, importedByEarlierVersion())

	if !resp.State.Raw.IsNull() {
		t.Error("expected the resource to be removed from state")
	}
}

func TestRead_RemovesResourceWhenKeyIsGone(t *testing.T) {
	r := newStreamKeyResource(t, listResponse)
	model := stateFor(t, "cccccccccccccccccccccccccccccccc")

	resp := readStreamKey(t, r, model)

	if !resp.State.Raw.IsNull() {
		t.Error("expected the resource to be removed from state")
	}
}
