// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package worker_version

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/workers"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/importpath"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*WorkerVersionResource)(nil)
var _ resource.ResourceWithModifyPlan = (*WorkerVersionResource)(nil)
var _ resource.ResourceWithImportState = (*WorkerVersionResource)(nil)

func NewResource() resource.Resource {
	return &WorkerVersionResource{}
}

// WorkerVersionResource defines the resource implementation.
type WorkerVersionResource struct {
	client *cloudflare.Client
}

func (r *WorkerVersionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_worker_version"
}

func (r *WorkerVersionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *WorkerVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *WorkerVersionModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := workers.BetaWorkerVersionNewParams{
		AccountID: cloudflare.F(data.AccountID.ValueString()),
	}

	if !data.Deploy.IsNull() && !data.Deploy.IsUnknown() {
		params.Deploy = cloudflare.F(data.Deploy.ValueBool())
	}
	var assets *WorkerVersionAssetsModel
	if !data.Assets.IsNull() && !data.Assets.IsUnknown() {
		planAssets, diags := data.Assets.Value(ctx)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if planAssets != nil {
			assets = &WorkerVersionAssetsModel{
				Config:              planAssets.Config,
				JWT:                 planAssets.JWT,
				Directory:           planAssets.Directory,
				AssetManifestSHA256: planAssets.AssetManifestSHA256,
			}
		}
	}
	err := handleAssets(ctx, r.client, data)
	if err != nil {
		resp.Diagnostics.AddError("failed to upload assets", err.Error())
		return
	}

	var planModules *[]*WorkerVersionModulesModel
	if data.Modules != nil {
		planModules = data.Modules

		copied := make([]*WorkerVersionModulesModel, len(*data.Modules))
		for i, mod := range *data.Modules {
			modCopy := *mod
			copied[i] = &modCopy

			if !mod.ContentFile.IsNull() {
				content, err := readFile(mod.ContentFile.ValueString())
				if err != nil {
					resp.Diagnostics.AddError("Error reading file", err.Error())
					return
				}
				copied[i].ContentBase64 = types.StringValue(base64.StdEncoding.EncodeToString([]byte(content)))
			}
		}
		data.Modules = &copied
	}

	// Bindings as ordered in the plan. Terraform expects bindings written to
	// state to appear in the same order as the plan.
	planBindings := data.Bindings

	var diags diag.Diagnostics
	// Keep request serialization deterministic. API response bindings are matched
	// to these planned bindings by name before computed fields are unmarshaled.
	data.Bindings, diags = SortBindingsByName(ctx, planBindings)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	env := WorkerVersionResultEnvelope{*data}
	_, err = r.client.Workers.Beta.Workers.Versions.New(
		ctx,
		data.WorkerID.ValueString(),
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
	bytes, err = ReorderResponseBindingsToMatchPlan(bytes, data.Bindings)
	if err != nil {
		resp.Diagnostics.AddError("failed to reorder response bindings", err.Error())
		return
	}
	err = apijson.UnmarshalComputed(bytes, &env)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data = &env.Result

	// The version creation response does not reliably include
	// author_email/author_id (a known API inconsistency vs. the GET
	// response). If either is missing, do a follow-up GET to backfill them so
	// state matches what a subsequent Read()/ImportState() would produce.
	if data.AuthorEmail.IsNull() || data.AuthorID.IsNull() {
		getRes := new(http.Response)
		getEnv := WorkerVersionResultEnvelope{*data}
		_, getErr := r.client.Workers.Beta.Workers.Versions.Get(
			ctx,
			data.WorkerID.ValueString(),
			data.ID.ValueString(),
			workers.BetaWorkerVersionGetParams{
				AccountID: cloudflare.F(data.AccountID.ValueString()),
			},
			option.WithResponseBodyInto(&getRes),
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		if getErr == nil {
			getBytes, _ := io.ReadAll(getRes.Body)
			if unmarshalErr := apijson.Unmarshal(getBytes, &getEnv); unmarshalErr == nil {
				data.AuthorEmail = getEnv.Result.AuthorEmail
				data.AuthorID = getEnv.Result.AuthorID
			}
		}
		// If the GET fails or is also missing the fields, fall back to what we have.
	}

	// The API returns database_id for D1 bindings but not for other types.
	// Null out unknown database_id values to prevent "unknown after apply" errors.
	if !data.Bindings.IsNull() && !data.Bindings.IsUnknown() {
		var bindingsList []WorkerVersionBindingsModel
		diags = data.Bindings.ElementsAs(ctx, &bindingsList, true)
		resp.Diagnostics.Append(diags...)
		for i := range bindingsList {
			if bindingsList[i].DatabaseID.IsUnknown() {
				bindingsList[i].DatabaseID = types.StringNull()
			}
			if bindingsList[i].Environment.IsUnknown() {
				bindingsList[i].Environment = types.StringNull()
			}
		}
		data.Bindings, diags = customfield.NewObjectList(ctx, bindingsList)
		resp.Diagnostics.Append(diags...)
	}
	data.Bindings, diags = RestoreInheritBindings(ctx, data.Bindings, planBindings)
	resp.Diagnostics.Append(diags...)

	if data.Modules != nil && planModules != nil {
		apiModuleNameMap := make(map[string]*WorkerVersionModulesModel)
		for _, mod := range *data.Modules {
			apiModuleNameMap[mod.Name.ValueString()] = mod
		}

		for _, planMod := range *planModules {
			if apiMod, ok := apiModuleNameMap[planMod.Name.ValueString()]; ok {
				contentBase64 := apiMod.ContentBase64.ValueString()
				content, err := base64.StdEncoding.DecodeString(contentBase64)
				if err != nil {
					resp.Diagnostics.AddError("Create Error", err.Error())
					return
				}
				contentSHA256, err := calculateStringHash(string(content))
				if err != nil {
					resp.Diagnostics.AddError("Create Error", err.Error())
					return
				}
				planMod.ContentSHA256 = types.StringValue(contentSHA256)
			}
		}
	}
	data.Modules = planModules

	if assets != nil && !data.Assets.IsNull() && !data.Assets.IsUnknown() {
		refreshedAssets, d := data.Assets.Value(ctx)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		if refreshedAssets != nil {
			assets.Config = refreshedAssets.Config
		}
	}

	if assets != nil {
		obj, d := customfield.NewObject(ctx, assets)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.Assets = obj
	} else {
		data.Assets = customfield.NullObject[WorkerVersionAssetsModel](ctx)
	}
	// Finally, reorder refreshed bindings to match the plan, now that computed
	// properties have been filled in.
	data.Bindings, diags = SortRefreshedBindingsToMatchPrevious(
		ctx,
		data.Bindings,
		planBindings,
	)
	resp.Diagnostics.Append(diags...)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// This resource is immutable at the API level, but can be updated "in-place" if
// the only changes are to provider-only attributes (namely the content_file
// module attribute) or between equivalent placement forms (such as the short
// form an import reads and the long form in config). Allowing "in-place"
// updates to these attributes makes it possible to import this resource
// without destroying and re-creating it in the process.
func (r *WorkerVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan *WorkerVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Computed properties are marked as unknown in the plan and can't be copied
	// to state. Only modules and an equivalent placement (see
	// RequiresReplaceIfPlacementChanged) can be updated in-place, so we only
	// copy those attributes to state.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("modules"), plan.Modules)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("placement"), plan.Placement)...)
}

func (r *WorkerVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *WorkerVersionModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	assets := data.Assets
	var stateModules *[]*WorkerVersionModulesModel
	if data.Modules != nil {
		copied := make([]*WorkerVersionModulesModel, len(*data.Modules))
		for i, mod := range *data.Modules {
			modCopy := *mod
			copied[i] = &modCopy
		}
		stateModules = &copied
	}

	res := new(http.Response)
	env := WorkerVersionResultEnvelope{*data}
	_, err := r.client.Workers.Beta.Workers.Versions.Get(
		ctx,
		data.WorkerID.ValueString(),
		data.ID.ValueString(),
		workers.BetaWorkerVersionGetParams{
			AccountID: cloudflare.F(data.AccountID.ValueString()),
			Include:   cloudflare.F(workers.BetaWorkerVersionGetParamsIncludeModules),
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
	bytes, err = ReorderResponseBindingsToMatchState(bytes, data.Bindings)
	if err != nil {
		resp.Diagnostics.AddError("failed to reorder response bindings", err.Error())
		return
	}
	err = apijson.Unmarshal(bytes, &env)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data = &env.Result
	data.Assets = assets

	// The API returns database_id for D1 bindings but not for other types.
	// Null out unknown database_id values to prevent drift.
	if !data.Bindings.IsNull() && !data.Bindings.IsUnknown() {
		var readBindingsList []WorkerVersionBindingsModel
		readDiags := data.Bindings.ElementsAs(ctx, &readBindingsList, true)
		resp.Diagnostics.Append(readDiags...)
		for i := range readBindingsList {
			if readBindingsList[i].DatabaseID.IsUnknown() {
				readBindingsList[i].DatabaseID = types.StringNull()
			}
		}
		data.Bindings, readDiags = customfield.NewObjectList(ctx, readBindingsList)
		resp.Diagnostics.Append(readDiags...)
	}

	apiModuleNameMap := make(map[string]*WorkerVersionModulesModel)
	if data.Modules != nil {
		for _, mod := range *data.Modules {
			apiModuleNameMap[mod.Name.ValueString()] = mod
		}
	}

	if stateModules != nil {
		for _, stateMod := range *stateModules {
			if apiMod, ok := apiModuleNameMap[stateMod.Name.ValueString()]; ok {
				contentBase64 := apiMod.ContentBase64.ValueString()
				content, err := base64.StdEncoding.DecodeString(contentBase64)
				if err != nil {
					resp.Diagnostics.AddError("Refresh Error", err.Error())
					return
				}
				contentSHA256, err := calculateStringHash(string(content))
				if err != nil {
					resp.Diagnostics.AddError("Refresh Error", err.Error())
					return
				}
				stateMod.ContentSHA256 = types.StringValue(contentSHA256)

				if stateMod.ContentBase64.IsNull() || stateMod.ContentBase64.IsUnknown() {
					// content_file was used, keep it as is
				} else {
					// content_base64 was used, update it from API
					stateMod.ContentBase64 = apiMod.ContentBase64
				}
			}
		}
		data.Modules = stateModules
	}

	// restore any secret_text `text` values from state since they aren't returned by the API
	var state *WorkerVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	var diags diag.Diagnostics
	data.Bindings, diags = UpdateSecretTextsFromState(
		ctx,
		data.Bindings,
		state.Bindings,
	)
	resp.Diagnostics.Append(diags...)
	data.Bindings, diags = RestoreInheritBindings(ctx, data.Bindings, state.Bindings)
	resp.Diagnostics.Append(diags...)
	data.Bindings, diags = SortRefreshedBindingsToMatchPrevious(
		ctx,
		data.Bindings,
		state.Bindings,
	)
	resp.Diagnostics.Append(diags...)
	data.Placement = KeepEquivalentPlacement(state.Placement, data.Placement)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkerVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

}

func (r *WorkerVersionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(WorkerVersionModel)

	path_account_id := ""
	path_worker_id := ""
	path_version_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<account_id>/<worker_id>/<version_id>",
		&path_account_id,
		&path_worker_id,
		&path_version_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.AccountID = types.StringValue(path_account_id)
	data.WorkerID = types.StringValue(path_worker_id)
	data.ID = types.StringValue(path_version_id)

	res := new(http.Response)
	env := WorkerVersionResultEnvelope{*data}
	_, err := r.client.Workers.Beta.Workers.Versions.Get(
		ctx,
		path_worker_id,
		path_version_id,
		workers.BetaWorkerVersionGetParams{
			AccountID: cloudflare.F(path_account_id),
			Include:   cloudflare.F(workers.BetaWorkerVersionGetParamsIncludeModules),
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

	if data.Modules != nil {
		for _, mod := range *data.Modules {
			contentBase64 := mod.ContentBase64.ValueString()
			content, err := base64.StdEncoding.DecodeString(contentBase64)
			if err != nil {
				resp.Diagnostics.AddError("Import Error", err.Error())
				return
			}
			contentSHA256, err := calculateStringHash(string(content))
			if err != nil {
				resp.Diagnostics.AddError("Import Error", err.Error())
				return
			}
			mod.ContentSHA256 = types.StringValue(contentSHA256)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkerVersionResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}
