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
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// newDeleteTestResource returns a resource whose client talks to a server that
// records the path of every request and answers it as a successful delete.
func newDeleteTestResource(t *testing.T) (*StreamKeyResource, *[]string) {
	t.Helper()
	var requests []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success": true, "errors": [], "messages": [], "result": "ok"}`)
	}))
	t.Cleanup(ts.Close)

	r := NewResource().(*StreamKeyResource)
	client := cloudflare.NewClient(option.WithBaseURL(ts.URL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", resp.Diagnostics)
	}
	return r, &requests
}

func deleteStreamKey(t *testing.T, r *StreamKeyResource, model *StreamKeyModel) *resource.DeleteResponse {
	t.Helper()
	ctx := context.Background()
	state := tfsdk.State{Schema: ResourceSchema(ctx)}
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("failed to set state: %v", diags)
	}
	resp := &resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	return resp
}

func TestDelete_RefusesStateWithNoKeyID(t *testing.T) {
	null := importedByEarlierVersion()
	null.ID = types.StringNull()

	for name, model := range map[string]*StreamKeyModel{"empty id": importedByEarlierVersion(), "null id": null} {
		t.Run(name, func(t *testing.T) {
			r, requests := newDeleteTestResource(t)

			resp := deleteStreamKey(t, r, model)

			if len(*requests) != 0 {
				t.Errorf("expected no request, got %v", *requests)
			}
			if resp.Diagnostics.ErrorsCount() != 1 {
				t.Fatalf("expected one error, got %v", resp.Diagnostics)
			}
			d := resp.Diagnostics.Errors()[0]
			if d.Summary() != "signing key not identified" {
				t.Errorf("summary = %q, want %q", d.Summary(), "signing key not identified")
			}
			for _, want := range []string{streamKeyImportFormat, "account-under-test/<key_id>", "terraform state rm"} {
				if !strings.Contains(d.Detail(), want) {
					t.Errorf("error does not mention %q: %s", want, d.Detail())
				}
			}
		})
	}
}

func TestDelete_DeletesTheResourcesKey(t *testing.T) {
	r, requests := newDeleteTestResource(t)

	resp := deleteStreamKey(t, r, stateFor(t, secondKeyID))

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", resp.Diagnostics)
	}
	want := "DELETE /accounts/account-under-test/stream/keys/" + secondKeyID
	if len(*requests) != 1 || (*requests)[0] != want {
		t.Errorf("requests = %v, want [%s]", *requests, want)
	}
}

// State written by refreshes with earlier versions has a null id but still
// holds the jwk, which Read heals from. Delete with -refresh=false sees it.
func TestDelete_UsesKeyIDFromJWKWhenIDIsNull(t *testing.T) {
	r, requests := newDeleteTestResource(t)
	model := stateFor(t, firstKeyID)
	model.ID = types.StringNull()

	resp := deleteStreamKey(t, r, model)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", resp.Diagnostics)
	}
	want := "DELETE /accounts/account-under-test/stream/keys/" + firstKeyID
	if len(*requests) != 1 || (*requests)[0] != want {
		t.Errorf("requests = %v, want [%s]", *requests, want)
	}
}
