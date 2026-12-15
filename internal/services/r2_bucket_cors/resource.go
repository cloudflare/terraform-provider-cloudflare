// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_bucket_cors

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*R2BucketCORSResource)(nil)
var _ resource.ResourceWithModifyPlan = (*R2BucketCORSResource)(nil)

func NewResource() resource.Resource {
	return &R2BucketCORSResource{}
}

// R2BucketCORSResource defines the resource implementation.
type R2BucketCORSResource struct {
	client *cloudflare.Client
}

func (r *R2BucketCORSResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_r2_bucket_cors"
}

func (r *R2BucketCORSResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = client
}

func (r *R2BucketCORSResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *R2BucketCORSModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketCORSUpdateParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketCORSUpdateParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := R2BucketCORSResultEnvelope{*data}
	_, err = r.client.R2.Buckets.CORS.Update(
		ctx,
		data.BucketName.ValueString(),
		params,
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, _ := io.ReadAll(res.Body)
	err = apijson.UnmarshalComputed(bytes, &env)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data = &env.Result

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketCORSResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *R2BucketCORSModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *R2BucketCORSModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketCORSUpdateParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketCORSUpdateParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := R2BucketCORSResultEnvelope{*data}
	_, err = r.client.R2.Buckets.CORS.Update(
		ctx,
		data.BucketName.ValueString(),
		params,
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, _ := io.ReadAll(res.Body)
	err = apijson.UnmarshalComputed(bytes, &env)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data = &env.Result

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketCORSResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *R2BucketCORSModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketCORSGetParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketCORSGetParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	res := new(http.Response)
	env := R2BucketCORSResultEnvelope{*data}
	_, err := r.client.R2.Buckets.CORS.Get(
		ctx,
		data.BucketName.ValueString(),
		params,
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if res != nil && res.StatusCode == 404 {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, _ := io.ReadAll(res.Body)
	err = apijson.Unmarshal(bytes, &env)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data = &env.Result

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketCORSResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *R2BucketCORSModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketCORSDeleteParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketCORSDeleteParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	_, err := r.client.R2.Buckets.CORS.Delete(
		ctx,
		data.BucketName.ValueString(),
		params,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketCORSResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}
