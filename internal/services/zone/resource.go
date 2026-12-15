// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zone

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zones"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/importpath"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*ZoneResource)(nil)
var _ resource.ResourceWithModifyPlan = (*ZoneResource)(nil)
var _ resource.ResourceWithImportState = (*ZoneResource)(nil)

func NewResource() resource.Resource {
	return &ZoneResource{}
}

// ZoneResource defines the resource implementation.
type ZoneResource struct {
	client *cloudflare.Client
}

func (r *ZoneResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zone"
}

func (r *ZoneResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ZoneResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *ZoneModel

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
	env := ZoneResultEnvelope{*data}
	_, err = r.client.Zones.New(
		ctx,
		zones.ZoneNewParams{},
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
	env.Result.Permissions = normalizePermissions(ctx, data.Permissions, env.Result.Permissions)
	data = &env.Result

	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Zone API returned empty or null zone ID",
			"The Cloudflare API returned a zone response with an empty or null zone ID. "+
				"This is unexpected and may indicate a transient API error.\n\n"+
				"The provider is halting to prevent writing invalid state that could cause "+
				"dependent zone-scoped resources to be incorrectly replaced or destroyed.\n\n"+
				"Please try running the operation again. If the problem persists, "+
				"contact Cloudflare support.",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZoneResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *ZoneModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *ZoneModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.IsNull() || state.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Invalid zone state: empty or null zone ID",
			"The cloudflare_zone resource has an empty or null ID in its Terraform state. "+
				"This can occur when state becomes corrupted or a zone is removed from state manually.\n\n"+
				"The provider is halting intentionally to avoid unsafe changes to dependent resources.\n\n"+
				"To recover, re-import the zone:\n"+
				"  terraform import cloudflare_zone.<name> <zone_id>\n"+
				"then run terraform plan again.",
		)
		return
	}

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := ZoneResultEnvelope{*data}
	_, err = r.client.Zones.Edit(
		ctx,
		zones.ZoneEditParams{
			ZoneID: cloudflare.F(data.ID.ValueString()),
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
	priorPermissions := data.Permissions
	if priorPermissions.IsUnknown() {
		priorPermissions = state.Permissions
	}
	env.Result.Permissions = normalizePermissions(ctx, priorPermissions, env.Result.Permissions)
	data = &env.Result

	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Zone API returned empty or null zone ID",
			"The Cloudflare API returned a zone response with an empty or null zone ID. "+
				"This is unexpected and may indicate a transient API error.\n\n"+
				"The provider is halting to prevent writing invalid state that could cause "+
				"dependent zone-scoped resources to be incorrectly replaced or destroyed.\n\n"+
				"Please try running the operation again. If the problem persists, "+
				"contact Cloudflare support.",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZoneResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *ZoneModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Invalid zone state: empty or null zone ID",
			"The cloudflare_zone resource has an empty or null ID in its Terraform state. "+
				"This can occur when state becomes corrupted or a zone is removed from state manually.\n\n"+
				"The provider is halting intentionally to avoid unsafe changes to dependent resources.\n\n"+
				"To recover, re-import the zone:\n"+
				"  terraform import cloudflare_zone.<name> <zone_id>\n"+
				"then run terraform plan again.",
		)
		return
	}

	res := new(http.Response)
	env := ZoneResultEnvelope{*data}
	_, err := r.client.Zones.Get(
		ctx,
		zones.ZoneGetParams{
			ZoneID: cloudflare.F(data.ID.ValueString()),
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
	env.Result.Permissions = normalizePermissions(ctx, data.Permissions, env.Result.Permissions)
	data = &env.Result

	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Zone API returned empty or null zone ID",
			"The Cloudflare API returned a zone response with an empty or null zone ID. "+
				"This is unexpected and may indicate a transient API error.\n\n"+
				"The provider is halting to prevent writing invalid state that could cause "+
				"dependent zone-scoped resources to be incorrectly replaced or destroyed.\n\n"+
				"Please try running the operation again. If the problem persists, "+
				"contact Cloudflare support.",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZoneResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *ZoneModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Invalid zone state: empty or null zone ID",
			"The cloudflare_zone resource has an empty or null ID in its Terraform state. "+
				"This can occur when state becomes corrupted or a zone is removed from state manually.\n\n"+
				"The provider is halting intentionally to avoid unsafe changes to dependent resources.\n\n"+
				"To recover, re-import the zone:\n"+
				"  terraform import cloudflare_zone.<name> <zone_id>\n"+
				"then run terraform plan again.",
		)
		return
	}

	_, err := r.client.Zones.Delete(
		ctx,
		zones.ZoneDeleteParams{
			ZoneID: cloudflare.F(data.ID.ValueString()),
		},
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZoneResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(ZoneModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<zone_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)

	res := new(http.Response)
	env := ZoneResultEnvelope{*data}
	_, err := r.client.Zones.Get(
		ctx,
		zones.ZoneGetParams{
			ZoneID: cloudflare.F(path),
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
	env.Result.Permissions = normalizePermissions(ctx, data.Permissions, env.Result.Permissions)
	data = &env.Result

	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Zone API returned empty or null zone ID",
			"The Cloudflare API returned a zone response with an empty or null zone ID. "+
				"This is unexpected and may indicate a transient API error.\n\n"+
				"The provider is halting to prevent writing invalid state that could cause "+
				"dependent zone-scoped resources to be incorrectly replaced or destroyed.\n\n"+
				"Please try running the operation again. If the problem persists, "+
				"contact Cloudflare support.",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZoneResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip during resource creation — prior state is null.
	if req.State.Raw.IsNull() {
		return
	}

	var state ZoneModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.IsNull() || state.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Invalid zone state: empty or null zone ID",
			"The cloudflare_zone resource has an empty or null ID in its Terraform state. "+
				"This can occur when state becomes corrupted or a zone is removed from state manually.\n\n"+
				"Proceeding with an empty or null zone ID could allow dependent zone-scoped resources "+
				"to be incorrectly replaced or destroyed.\n\n"+
				"The provider is halting intentionally to avoid unsafe changes to dependent resources.\n\n"+
				"To recover, re-import the zone:\n"+
				"  terraform import cloudflare_zone.<name> <zone_id>\n"+
				"then run terraform plan again.",
		)
	}
}
