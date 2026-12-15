// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package workers_kv

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkersKVDataSource struct {
	client *cloudflare.Client
}

var _ datasource.DataSourceWithConfigure = (*WorkersKVDataSource)(nil)

func NewWorkersKVDataSource() datasource.DataSource {
	return &WorkersKVDataSource{}
}

func (d *WorkersKVDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workers_kv"
}

func (d *WorkersKVDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*cloudflare.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"unexpected resource configure type",
			fmt.Sprintf("Expected *cloudflare.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *WorkersKVDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *WorkersKVDataSourceModel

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
	_, err := d.client.KV.Namespaces.Values.Get(
		ctx,
		data.NamespaceID.ValueString(),
		url.PathEscape(data.KeyName.ValueString()),
		params,
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		resp.Diagnostics.AddError("failed to read response body", err.Error())
		return
	}
	data.Value = types.StringValue(string(bytes))
	data.ID = data.KeyName

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
