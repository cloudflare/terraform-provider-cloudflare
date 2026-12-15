// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package account_subscription

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/accounts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/importpath"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*AccountSubscriptionResource)(nil)
var _ resource.ResourceWithModifyPlan = (*AccountSubscriptionResource)(nil)
var _ resource.ResourceWithImportState = (*AccountSubscriptionResource)(nil)

func NewResource() resource.Resource {
	return &AccountSubscriptionResource{}
}

// AccountSubscriptionResource defines the resource implementation.
type AccountSubscriptionResource struct {
	client *cloudflare.Client
}

func (r *AccountSubscriptionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_account_subscription"
}

func (r *AccountSubscriptionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *AccountSubscriptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *AccountSubscriptionModel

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
	env := AccountSubscriptionResultEnvelope{*data}
	params := accounts.SubscriptionNewParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	_, err = r.client.Accounts.Subscriptions.New(
		ctx,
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

func (r *AccountSubscriptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *AccountSubscriptionModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *AccountSubscriptionModel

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
	env := AccountSubscriptionResultEnvelope{*data}
	_, err = r.client.Accounts.Subscriptions.Update(
		ctx,
		data.ID.ValueString(),
		accounts.SubscriptionUpdateParams{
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
	data = &env.Result

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AccountSubscriptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *AccountSubscriptionModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	subscriptionID := data.ID.ValueString()
	subscription, err := r.findSubscription(ctx, data.AccountID.ValueString(), subscriptionID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read subscription", err.Error())
		return
	}
	if subscription == nil && subscriptionID != "" {
		resp.Diagnostics.AddWarning("Resource not found", "The subscription with ID "+subscriptionID+" was not found and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if subscription != nil {
		data = subscription
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AccountSubscriptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *AccountSubscriptionModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Accounts.Subscriptions.Delete(
		ctx,
		data.ID.ValueString(),
		accounts.SubscriptionDeleteParams{
			AccountID: cloudflare.F(data.AccountID.ValueString()),
		},
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AccountSubscriptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	path_account_id := ""
	path_subscription_id := ""

	diags := importpath.ParseImportID(
		req.ID,
		"<account_id>/<subscription_id>",
		&path_account_id,
		&path_subscription_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := r.findSubscription(ctx, path_account_id, path_subscription_id)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read subscription for import", err.Error())
		return
	}
	if data == nil {
		resp.Diagnostics.AddError(
			"Subscription not found",
			fmt.Sprintf("Subscription with ID %s not found in account %s", path_subscription_id, path_account_id),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// findSubscription returns nil without an error only after exhausting the list.
func (r *AccountSubscriptionResource) findSubscription(ctx context.Context, accountID, subscriptionID string) (*AccountSubscriptionModel, error) {
	const perPage int64 = 50
	var seen int64
	for page := int64(1); ; page++ {
		var res *http.Response
		_, err := r.client.Accounts.Subscriptions.Get(ctx, accounts.SubscriptionGetParams{
			AccountID: cloudflare.F(accountID),
			Page:      cloudflare.F(page),
			PerPage:   cloudflare.F(perPage),
		}, option.WithResponseBodyInto(&res), option.WithMiddleware(logging.Middleware(ctx)))
		if err != nil {
			return nil, fmt.Errorf("fetch subscription page %d: %w", page, err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read subscription page %d: %w", page, err)
		}
		var result struct {
			Result     []AccountSubscriptionModel `json:"result"`
			Success    bool                       `json:"success"`
			ResultInfo struct {
				Page       int64  `json:"page"`
				TotalCount *int64 `json:"total_count"`
			} `json:"result_info"`
		}
		if err := apijson.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("decode subscription page %d: %w", page, err)
		}
		if !result.Success {
			return nil, fmt.Errorf("subscription page %d was unsuccessful", page)
		}
		if result.ResultInfo.Page != 0 && result.ResultInfo.Page != page {
			return nil, fmt.Errorf("requested subscription page %d, received page %d", page, result.ResultInfo.Page)
		}
		for i := range result.Result {
			if result.Result[i].ID.ValueString() == subscriptionID {
				result.Result[i].AccountID = types.StringValue(accountID)
				return &result.Result[i], nil
			}
		}
		seen += int64(len(result.Result))
		total := result.ResultInfo.TotalCount
		if total != nil && *total >= 0 && seen >= *total {
			return nil, nil
		}
		if len(result.Result) == 0 {
			if total != nil && *total > seen {
				return nil, fmt.Errorf("subscription page %d was empty after %d of %d results", page, seen, *total)
			}
			return nil, nil
		}
	}
}

func (r *AccountSubscriptionResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}
