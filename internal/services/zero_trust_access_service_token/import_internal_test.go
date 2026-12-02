package zero_trust_access_service_token

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestServiceTokenImportInitializesLocalSecretVersion(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	const scopeID = "00000000000000000000000000000000"
	const tokenID = "11111111-1111-1111-1111-111111111111"
	for _, scope := range []string{"accounts", "zones"} {
		t.Run(scope, func(t *testing.T) {
			t.Parallel()
			path := scope + "/" + scopeID + "/access/service_tokens/" + tokenID
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodGet || req.URL.Path != "/client/v4/"+path {
					t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"success":true,"result":{"id":"`+tokenID+`","name":"Example","duration":"8760h","enabled":true,"client_id":"synthetic.access"}}`)
			}))
			defer server.Close()

			r := &ZeroTrustAccessServiceTokenResource{client: cloudflare.NewClient(
				option.WithAPIToken("synthetic"), option.WithBaseURL(server.URL+"/client/v4/"),
				option.WithHTTPClient(server.Client()), option.WithMaxRetries(0),
			)}
			imported := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: scope + "/" + scopeID + "/" + tokenID}, &imported)
			if imported.Diagnostics.HasError() {
				t.Fatal(imported.Diagnostics)
			}
			refreshed := resource.ReadResponse{State: imported.State}
			r.Read(ctx, resource.ReadRequest{State: imported.State}, &refreshed)
			if refreshed.Diagnostics.HasError() {
				t.Fatal(refreshed.Diagnostics)
			}
			for _, state := range []tfsdk.State{imported.State, refreshed.State} {
				var model ZeroTrustAccessServiceTokenModel
				if diags := state.Get(ctx, &model); diags.HasError() {
					t.Fatal(diags)
				}
				if !model.ClientSecretVersion.Equal(types.Float64Value(1)) {
					t.Fatalf("client_secret_version = %s, want the default local version 1", model.ClientSecretVersion)
				}
				if !model.ClientSecret.IsNull() {
					t.Fatal("read returned a client secret")
				}
			}
		})
	}
}
