package zero_trust_tunnel_cloudflared_token_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_tunnel_cloudflared_token"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestZeroTrustTunnelCloudflaredTokenEphemeralResource_MetadataAndSchema(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := zero_trust_tunnel_cloudflared_token.NewZeroTrustTunnelCloudflaredTokenEphemeralResource()

	var metaResp ephemeral.MetadataResponse
	r.Metadata(ctx, ephemeral.MetadataRequest{ProviderTypeName: "cloudflare"}, &metaResp)
	if metaResp.TypeName != "cloudflare_zero_trust_tunnel_cloudflared_token" {
		t.Fatalf("unexpected TypeName: %q", metaResp.TypeName)
	}

	var schemaResp ephemeral.SchemaResponse
	r.Schema(ctx, ephemeral.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
	}
	tokenAttr, ok := schemaResp.Schema.Attributes["token"]
	if !ok {
		t.Fatal("missing token attribute in schema")
	}
	if !tokenAttr.IsSensitive() || !tokenAttr.IsComputed() {
		t.Fatalf("expected token attribute to be computed and sensitive, got computed=%v sensitive=%v", tokenAttr.IsComputed(), tokenAttr.IsSensitive())
	}
}

func TestZeroTrustTunnelCloudflaredTokenEphemeralResource_Open(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	const (
		accountID = "7f8c05744efe8e791ede83b6deace8fa"
		tunnelID  = "22401233-509a-462a-a7ae-e39aa87b5547"
		wantToken = "eyJhIjoiN2Y4YzA1NzQ0ZWZlOGU3OTFlZGU4M2I2ZGVhY2U4ZmEiLCJ0IjoiMjI0MDEyMzMtNTA5YS00NjJhLWE3YWUtZTM5YWE4N2I1NTQ3IiwicyI6InRlc3Qtc2VjcmV0In0="
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wantPath := "/accounts/" + accountID + "/cfd_tunnel/" + tunnelID + "/token"
		if r.Method != http.MethodGet || r.URL.Path != wantPath {
			t.Errorf("unexpected request: %s %s (want GET %s)", r.Method, r.URL.Path, wantPath)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":"` + wantToken + `"}`))
	}))
	defer srv.Close()

	client := cloudflare.NewClient(
		option.WithBaseURL(srv.URL),
		option.WithAPIToken("test-api-token"),
	)

	r := zero_trust_tunnel_cloudflared_token.NewZeroTrustTunnelCloudflaredTokenEphemeralResource().(*zero_trust_tunnel_cloudflared_token.ZeroTrustTunnelCloudflaredTokenEphemeralResource)

	var cfgResp ephemeral.ConfigureResponse
	r.Configure(ctx, ephemeral.ConfigureRequest{ProviderData: client}, &cfgResp)
	if cfgResp.Diagnostics.HasError() {
		t.Fatalf("unexpected configure diagnostics: %v", cfgResp.Diagnostics)
	}

	sch := zero_trust_tunnel_cloudflared_token.EphemeralResourceSchema(ctx)
	rawCfg := tftypes.NewValue(sch.Type().TerraformType(ctx), map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, accountID),
		"tunnel_id":  tftypes.NewValue(tftypes.String, tunnelID),
		"token":      tftypes.NewValue(tftypes.String, nil),
	})

	openResp := ephemeral.OpenResponse{
		Result: tfsdk.EphemeralResultData{
			Schema: sch,
			Raw:    tftypes.NewValue(sch.Type().TerraformType(ctx), nil),
		},
	}
	r.Open(ctx, ephemeral.OpenRequest{
		Config: tfsdk.Config{Schema: sch, Raw: rawCfg},
	}, &openResp)
	if openResp.Diagnostics.HasError() {
		t.Fatalf("unexpected open diagnostics: %v", openResp.Diagnostics)
	}

	var got zero_trust_tunnel_cloudflared_token.ZeroTrustTunnelCloudflaredTokenDataSourceModel
	diags := openResp.Result.Get(ctx, &got)
	if diags.HasError() {
		t.Fatalf("unexpected result get diagnostics: %v", diags)
	}
	if got.Token.ValueString() != wantToken {
		t.Fatalf("got token %q, want %q", got.Token.ValueString(), wantToken)
	}
}
