// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package queue_consumer

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/queues"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/importpath"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*QueueConsumerResource)(nil)
var _ resource.ResourceWithModifyPlan = (*QueueConsumerResource)(nil)
var _ resource.ResourceWithImportState = (*QueueConsumerResource)(nil)

func NewResource() resource.Resource {
	return &QueueConsumerResource{}
}

// QueueConsumerResource defines the resource implementation.
type QueueConsumerResource struct {
	client *cloudflare.Client
}

func (r *QueueConsumerResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_queue_consumer"
}

func (r *QueueConsumerResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *QueueConsumerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *QueueConsumerModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := QueueConsumerResultEnvelope{*data}
	_, err = r.client.Queues.Consumers.New(
		ctx,
		data.QueueID.ValueString(),
		queues.ConsumerNewParams{
			AccountID: cloudflare.F(data.AccountID.ValueString()),
		},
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
	prior := data.DeadLetterQueue
	data = &env.Result
	data.ID = data.ConsumerID

	FixInconsistentCRUDResponses(ctx, data)
	keepEmptyDeadLetterQueue(prior, data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *QueueConsumerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *QueueConsumerModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *QueueConsumerModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := QueueConsumerResultEnvelope{*data}
	_, err = r.client.Queues.Consumers.Update(
		ctx,
		data.QueueID.ValueString(),
		data.ConsumerID.ValueString(),
		queues.ConsumerUpdateParams{
			AccountID: cloudflare.F(data.AccountID.ValueString()),
		},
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
	prior := data.DeadLetterQueue
	data = &env.Result
	data.ID = data.ConsumerID

	FixInconsistentCRUDResponses(ctx, data)
	keepEmptyDeadLetterQueue(prior, data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *QueueConsumerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *QueueConsumerModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	env := QueueConsumerResultEnvelope{*data}
	_, err := r.client.Queues.Consumers.Get(
		ctx,
		data.QueueID.ValueString(),
		data.ConsumerID.ValueString(),
		queues.ConsumerGetParams{
			AccountID: cloudflare.F(data.AccountID.ValueString()),
		},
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
	prior := data.DeadLetterQueue
	data = &env.Result
	data.ID = data.ConsumerID

	FixInconsistentCRUDResponses(ctx, data)
	keepEmptyDeadLetterQueue(prior, data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *QueueConsumerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *QueueConsumerModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Queues.Consumers.Delete(
		ctx,
		data.QueueID.ValueString(),
		data.ConsumerID.ValueString(),
		queues.ConsumerDeleteParams{
			AccountID: cloudflare.F(data.AccountID.ValueString()),
		},
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	data.ID = data.ConsumerID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *QueueConsumerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(QueueConsumerModel)

	path_account_id := ""
	path_queue_id := ""
	path_consumer_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<account_id>/<queue_id>/<consumer_id>",
		&path_account_id,
		&path_queue_id,
		&path_consumer_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.AccountID = types.StringValue(path_account_id)
	data.QueueID = types.StringValue(path_queue_id)
	data.ConsumerID = types.StringValue(path_consumer_id)

	res := new(http.Response)
	env := QueueConsumerResultEnvelope{*data}
	_, err := r.client.Queues.Consumers.Get(
		ctx,
		path_queue_id,
		path_consumer_id,
		queues.ConsumerGetParams{
			AccountID: cloudflare.F(path_account_id),
		},
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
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
	data.ID = data.ConsumerID

	FixInconsistentCRUDResponses(ctx, data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *QueueConsumerResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}
