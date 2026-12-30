package zero_trust_tunnel_cloudflared_token

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
)

type ZeroTrustTunnelCloudflaredTokenEphemeralResource struct {
	client *cloudflare.Client
}

var (
	_ ephemeral.EphemeralResource              = (*ZeroTrustTunnelCloudflaredTokenEphemeralResource)(nil)
	_ ephemeral.EphemeralResourceWithConfigure = (*ZeroTrustTunnelCloudflaredTokenEphemeralResource)(nil)
)

func NewZeroTrustTunnelCloudflaredTokenEphemeralResource() ephemeral.EphemeralResource {
	return &ZeroTrustTunnelCloudflaredTokenEphemeralResource{}
}

func EphemeralResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Cloudflare One Connector: cloudflared Write",
				"Cloudflare One Connectors Write",
				"Cloudflare Tunnel Write",
			},
		}.String(),
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{
				Description: "Cloudflare account ID",
				Required:    true,
			},
			"tunnel_id": schema.StringAttribute{
				Description: "UUID of the tunnel.",
				Required:    true,
			},
			"token": schema.StringAttribute{
				Description: "The Tunnel Token is used as a mechanism to authenticate the operation of a tunnel.",
				Computed:    true,
				Sensitive:   true,
			},
		},
	}
}

func (e *ZeroTrustTunnelCloudflaredTokenEphemeralResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zero_trust_tunnel_cloudflared_token"
}

func (e *ZeroTrustTunnelCloudflaredTokenEphemeralResource) Schema(ctx context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = EphemeralResourceSchema(ctx)
}

func (e *ZeroTrustTunnelCloudflaredTokenEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*cloudflare.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"unexpected ephemeral resource configure type",
			fmt.Sprintf("Expected *cloudflare.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	e.client = client
}

func (e *ZeroTrustTunnelCloudflaredTokenEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data *ZeroTrustTunnelCloudflaredTokenDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := data.toReadParams(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	env := ZeroTrustTunnelCloudflaredTokenResultDataSourceEnvelope{}
	_, err := e.client.ZeroTrust.Tunnels.Cloudflared.Token.Get(
		ctx,
		data.TunnelID.ValueString(),
		params,
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	defer res.Body.Close()

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		resp.Diagnostics.AddError("failed to read http response body", err.Error())
		return
	}
	err = apijson.UnmarshalComputed(bytes, &env)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data.Token = env.Result

	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
