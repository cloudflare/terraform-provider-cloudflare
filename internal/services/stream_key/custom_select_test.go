// Tests for import and the data source, which have to select one signing key
// from the account's key list because the API exposes no per-key GET endpoint.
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
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const thirdKeyID = "cccccccccccccccccccccccccccccccc"

// threeKeysResponse lists three keys, as an account with several signing keys
// returns them.
const threeKeysResponse = `{
  "success": true,
  "errors": [],
  "messages": [],
  "result": [
    { "id": "` + firstKeyID + `", "created": "2026-01-01T00:00:00.000000Z" },
    { "id": "` + secondKeyID + `", "created": "2026-03-01T00:00:00.000000Z" },
    { "id": "` + thirdKeyID + `", "created": "2026-02-01T00:00:00.000000Z" }
  ]
}`

const oneKeyResponse = `{
  "success": true,
  "errors": [],
  "messages": [],
  "result": [
    { "id": "` + secondKeyID + `", "created": "2026-03-01T00:00:00.000000Z" }
  ]
}`

func importStreamKey(t *testing.T, body string, id string) *resource.ImportStateResponse {
	t.Helper()
	ctx := context.Background()
	r := newStreamKeyResource(t, body)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
	return resp
}

func importedState(t *testing.T, resp *resource.ImportStateResponse) StreamKeyModel {
	t.Helper()
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics)
	}
	var got StreamKeyModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read state: %v", diags)
	}
	return got
}

func errorDetails(diags diag.Diagnostics) string {
	var b strings.Builder
	for _, d := range diags.Errors() {
		b.WriteString(d.Summary() + ": " + d.Detail() + "\n")
	}
	return b.String()
}

func TestImportState_SelectsKeyByID(t *testing.T) {
	got := importedState(t, importStreamKey(t, threeKeysResponse, "account-under-test/"+thirdKeyID))

	if got.ID.ValueString() != thirdKeyID {
		t.Errorf("id = %v, want %q", got.ID, thirdKeyID)
	}
	if got.AccountID.ValueString() != "account-under-test" {
		t.Errorf("account_id = %v, want %q", got.AccountID, "account-under-test")
	}
	assertCreated(t, got.Created, "2026-02-01T00:00:00.000000Z")
}

func TestImportState_UnknownKeyIsAnError(t *testing.T) {
	resp := importStreamKey(t, threeKeysResponse, "account-under-test/dddddddddddddddddddddddddddddddd")

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error for a key the account does not have")
	}
	if details := errorDetails(resp.Diagnostics); !strings.Contains(details, "dddddddddddddddddddddddddddddddd") {
		t.Errorf("error does not name the missing key: %s", details)
	}
}

const noKeysResponse = `{"success": true, "errors": [], "messages": [], "result": []}`

func assertErrorMentions(t *testing.T, diags diag.Diagnostics, wants ...string) {
	t.Helper()
	if !diags.HasError() {
		t.Fatalf("expected an error, got %v", diags)
	}
	details := errorDetails(diags)
	for _, want := range wants {
		if !strings.Contains(details, want) {
			t.Errorf("error does not mention %q: %s", want, details)
		}
	}
}

// A bare <account_id> import ID is refused even when the account has one key:
// every key is equally valid, so the ID has to name one.
func TestImportState_AccountOnlyWithOneKeyIsAnError(t *testing.T) {
	resp := importStreamKey(t, oneKeyResponse, "account-under-test")

	assertErrorMentions(t, resp.Diagnostics, streamKeyImportFormat, "account-under-test/<key_id>", secondKeyID)
	if !resp.State.Raw.IsNull() {
		t.Error("expected no state after a failed import")
	}
}

func TestImportState_AccountOnlyWithSeveralKeysIsAnError(t *testing.T) {
	resp := importStreamKey(t, threeKeysResponse, "account-under-test")

	assertErrorMentions(t, resp.Diagnostics, streamKeyImportFormat, firstKeyID, secondKeyID, thirdKeyID)
}

func TestImportState_AccountOnlyWithNoKeysIsAnError(t *testing.T) {
	resp := importStreamKey(t, noKeysResponse, "account-under-test")

	assertErrorMentions(t, resp.Diagnostics, streamKeyImportFormat, "has no Stream signing keys")
}

// When the key list cannot be fetched, a bare <account_id> still gets the
// import format error, with the reason the keys are not listed.
func TestImportState_AccountOnlyWhenListFailsIsAnError(t *testing.T) {
	ctx := context.Background()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"success": false, "errors": [{"code": 10000, "message": "Authentication error"}], "messages": [], "result": null}`)
	}))
	t.Cleanup(ts.Close)

	r := NewResource().(*StreamKeyResource)
	client := cloudflare.NewClient(option.WithBaseURL(ts.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: client}, &resource.ConfigureResponse{})
	resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "account-under-test"}, resp)

	assertErrorMentions(t, resp.Diagnostics, streamKeyImportFormat, "could not be listed")
}

func TestImportStreamKeyFromList(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		keyID   string
		wantID  string
		wantErr []string
	}{
		{name: "key among several", body: threeKeysResponse, keyID: thirdKeyID, wantID: thirdKeyID},
		{name: "only key named", body: oneKeyResponse, keyID: secondKeyID, wantID: secondKeyID},
		{name: "unknown key", body: threeKeysResponse, keyID: "dddddddddddddddddddddddddddddddd", wantErr: []string{"dddddddddddddddddddddddddddddddd"}},
		{name: "no key id, one key", body: oneKeyResponse, wantErr: []string{streamKeyImportFormat, secondKeyID}},
		{name: "no key id, several keys", body: threeKeysResponse, wantErr: []string{streamKeyImportFormat, firstKeyID, secondKeyID, thirdKeyID}},
		{name: "no key id, no keys", body: noKeysResponse, wantErr: []string{streamKeyImportFormat, "has no Stream signing keys"}},
		{name: "no key id, unreadable body", body: `{"result": `, wantErr: []string{streamKeyImportFormat, "could not be listed"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &StreamKeyModel{AccountID: types.StringValue("acc")}
			diags := importStreamKeyFromList(data, tt.keyID, []byte(tt.body))
			if tt.wantErr != nil {
				assertErrorMentions(t, diags, tt.wantErr...)
				return
			}
			if diags.HasError() || diags.WarningsCount() != 0 {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if data.ID.ValueString() != tt.wantID {
				t.Errorf("id = %v, want %q", data.ID, tt.wantID)
			}
		})
	}
}

func TestParseStreamKeyImportID(t *testing.T) {
	tests := []struct {
		id        string
		accountID string
		keyID     string
		wantErr   bool
	}{
		{id: "acc/key", accountID: "acc", keyID: "key"},
		// A bare account id parses so that ImportState can list the keys in
		// its error.
		{id: "acc", accountID: "acc"},
		{id: "acc/key/extra", wantErr: true},
		{id: "acc/", wantErr: true},
		{id: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			accountID, keyID, diags := parseStreamKeyImportID(tt.id)
			if diags.HasError() != tt.wantErr {
				t.Fatalf("error = %v, want error %v", diags, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if accountID != tt.accountID || keyID != tt.keyID {
				t.Errorf("got (%q, %q), want (%q, %q)", accountID, keyID, tt.accountID, tt.keyID)
			}
		})
	}
}

func readStreamKeyDataSource(t *testing.T, body string, keyID types.String) (StreamKeyDataSourceModel, *datasource.ReadResponse) {
	t.Helper()
	ctx := context.Background()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/accounts/account-under-test/stream/keys" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(ts.Close)

	d := NewStreamKeyDataSource().(*StreamKeyDataSource)
	client := cloudflare.NewClient(option.WithBaseURL(ts.URL), option.WithAPIToken("test-token"))
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", configureResp.Diagnostics)
	}

	schema := DataSourceSchema(ctx)
	config := tfsdk.State{Schema: schema}
	model := &StreamKeyDataSourceModel{
		ID:        types.StringNull(),
		AccountID: types.StringValue("account-under-test"),
		Created:   timetypes.NewRFC3339Null(),
		KeyID:     keyID,
	}
	if diags := config.Set(ctx, model); diags.HasError() {
		t.Fatalf("failed to build config: %v", diags)
	}

	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: config.Raw}}, resp)

	var got StreamKeyDataSourceModel
	if !resp.Diagnostics.HasError() {
		if diags := resp.State.Get(ctx, &got); diags.HasError() {
			t.Fatalf("failed to read state: %v", diags)
		}
	}
	return got, resp
}

func TestDataSource_SelectsKeyByKeyID(t *testing.T) {
	got, resp := readStreamKeyDataSource(t, threeKeysResponse, types.StringValue(firstKeyID))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}

	if got.KeyID.ValueString() != firstKeyID {
		t.Errorf("key_id = %v, want %q", got.KeyID, firstKeyID)
	}
	assertCreated(t, got.Created, "2026-01-01T00:00:00.000000Z")
	if got.ID.ValueString() != "account-under-test" {
		t.Errorf("id = %v, want the account id as before", got.ID)
	}
}

func TestDataSource_UnknownKeyIDIsAnError(t *testing.T) {
	_, resp := readStreamKeyDataSource(t, threeKeysResponse, types.StringValue("dddddddddddddddddddddddddddddddd"))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error for a key the account does not have")
	}
}

func TestDataSource_OnlyKeyWithoutKeyID(t *testing.T) {
	got, resp := readStreamKeyDataSource(t, oneKeyResponse, types.StringNull())
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}

	if got.KeyID.ValueString() != secondKeyID {
		t.Errorf("key_id = %v, want %q", got.KeyID, secondKeyID)
	}
	assertCreated(t, got.Created, "2026-03-01T00:00:00.000000Z")
}

func TestDataSource_SeveralKeysWithoutKeyIDIsAnError(t *testing.T) {
	_, resp := readStreamKeyDataSource(t, threeKeysResponse, types.StringNull())

	assertErrorMentions(t, resp.Diagnostics, "key_id", firstKeyID, secondKeyID, thirdKeyID)
}

// Earlier versions returned nulls for an account with no keys, so this stays
// a warning rather than an error.
func TestDataSource_NoKeysWithoutKeyID(t *testing.T) {
	got, resp := readStreamKeyDataSource(t, noKeysResponse, types.StringNull())
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	if resp.Diagnostics.WarningsCount() != 1 {
		t.Errorf("expected one warning, got %v", resp.Diagnostics)
	}

	if !got.KeyID.IsNull() || !got.Created.IsNull() {
		t.Errorf("key_id = %v, created = %v, want both null", got.KeyID, got.Created)
	}
}

func TestDataSource_KeyIDWithNoKeysIsAnError(t *testing.T) {
	_, resp := readStreamKeyDataSource(t, noKeysResponse, types.StringValue(firstKeyID))

	assertErrorMentions(t, resp.Diagnostics, firstKeyID)
}

func TestSelectStreamKeyForDataSource(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		keyID       types.String
		wantKeyID   string
		wantCreated string
		wantNull    bool
		wantWarning bool
		wantErr     []string
	}{
		{name: "key_id among several", body: threeKeysResponse, keyID: types.StringValue(thirdKeyID), wantKeyID: thirdKeyID, wantCreated: "2026-02-01T00:00:00.000000Z"},
		{name: "key_id of the only key", body: oneKeyResponse, keyID: types.StringValue(secondKeyID), wantKeyID: secondKeyID, wantCreated: "2026-03-01T00:00:00.000000Z"},
		{name: "unknown key_id", body: threeKeysResponse, keyID: types.StringValue("dddddddddddddddddddddddddddddddd"), wantErr: []string{"dddddddddddddddddddddddddddddddd"}},
		{name: "no key_id, one key", body: oneKeyResponse, keyID: types.StringNull(), wantKeyID: secondKeyID, wantCreated: "2026-03-01T00:00:00.000000Z"},
		{name: "no key_id, several keys", body: threeKeysResponse, keyID: types.StringNull(), wantErr: []string{"key_id", firstKeyID, secondKeyID, thirdKeyID}},
		{name: "no key_id, no keys", body: noKeysResponse, keyID: types.StringNull(), wantNull: true, wantWarning: true},
		{name: "key_id, no keys", body: noKeysResponse, keyID: types.StringValue(firstKeyID), wantErr: []string{firstKeyID}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &StreamKeyDataSourceModel{
				AccountID: types.StringValue("acc"),
				Created:   timetypes.NewRFC3339Null(),
				KeyID:     tt.keyID,
			}
			diags := selectStreamKeyForDataSource(data, []byte(tt.body))
			if tt.wantErr != nil {
				assertErrorMentions(t, diags, tt.wantErr...)
				return
			}
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if got := diags.WarningsCount() == 1; got != tt.wantWarning {
				t.Errorf("warning = %v, want %v: %v", got, tt.wantWarning, diags)
			}
			if tt.wantNull {
				if !data.KeyID.IsNull() || !data.Created.IsNull() {
					t.Errorf("key_id = %v, created = %v, want both null", data.KeyID, data.Created)
				}
				return
			}
			if data.KeyID.ValueString() != tt.wantKeyID {
				t.Errorf("key_id = %v, want %q", data.KeyID, tt.wantKeyID)
			}
			assertCreated(t, data.Created, tt.wantCreated)
		})
	}
}
