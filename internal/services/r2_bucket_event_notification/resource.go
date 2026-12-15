// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_bucket_event_notification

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
var _ resource.ResourceWithConfigure = (*R2BucketEventNotificationResource)(nil)
var _ resource.ResourceWithModifyPlan = (*R2BucketEventNotificationResource)(nil)

func NewResource() resource.Resource {
	return &R2BucketEventNotificationResource{}
}

// R2BucketEventNotificationResource defines the resource implementation.
type R2BucketEventNotificationResource struct {
	client *cloudflare.Client
}

func (r *R2BucketEventNotificationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_r2_bucket_event_notification"
}

func (r *R2BucketEventNotificationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *R2BucketEventNotificationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *R2BucketEventNotificationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketEventNotificationUpdateParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketEventNotificationUpdateParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := R2BucketEventNotificationResultEnvelope{*data}
	_, err = r.client.R2.Buckets.EventNotifications.Update(
		ctx,
		data.BucketName.ValueString(),
		data.QueueID.ValueString(),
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
	resp.Diagnostics.Append(r.readQueueName(ctx, data, data.QueueName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketEventNotificationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *R2BucketEventNotificationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *R2BucketEventNotificationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketEventNotificationUpdateParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketEventNotificationUpdateParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	if data.AccountID == state.AccountID &&
		data.BucketName == state.BucketName &&
		data.Jurisdiction == state.Jurisdiction &&
		data.QueueID == state.QueueID &&
		RulesEqual(data.Rules, state.Rules) {
		// No changes were detected, preserve planned values (including null for prefix/suffix)
		data.QueueName = state.QueueName
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	// To make this compatible with R2's event notification API, the
	// existing configuration must be deleted first before applying the plan
	deleteParams := r2.BucketEventNotificationDeleteParams{AccountID: cloudflare.F(data.AccountID.ValueString())}
	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		deleteParams.CfR2Jurisdiction = cloudflare.F(r2.BucketEventNotificationDeleteParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}
	_, err := r.client.R2.Buckets.EventNotifications.Delete(
		ctx,
		data.BucketName.ValueString(),
		data.QueueID.ValueString(),
		deleteParams,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}

	// Start Update
	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := R2BucketEventNotificationResultEnvelope{*data}
	_, err = r.client.R2.Buckets.EventNotifications.Update(
		ctx,
		data.BucketName.ValueString(),
		data.QueueID.ValueString(),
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
	resp.Diagnostics.Append(r.readQueueName(ctx, data, state.QueueName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketEventNotificationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *R2BucketEventNotificationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketEventNotificationGetParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketEventNotificationGetParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	res := new(http.Response)
	env := R2BucketEventNotificationResultEnvelope{*data}
	_, err := r.client.R2.Buckets.EventNotifications.Get(
		ctx,
		data.BucketName.ValueString(),
		data.QueueID.ValueString(),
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
	resp.Diagnostics.Append(r.normalizeReadResult(ctx, req.State, data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketEventNotificationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *R2BucketEventNotificationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := r2.BucketEventNotificationDeleteParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Jurisdiction.IsNull() && !data.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketEventNotificationDeleteParamsCfR2Jurisdiction(data.Jurisdiction.ValueString()))
	}

	_, err := r.client.R2.Buckets.EventNotifications.Delete(
		ctx,
		data.BucketName.ValueString(),
		data.QueueID.ValueString(),
		params,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *R2BucketEventNotificationResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}
