// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mtls_certificate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/mtls_certificates"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/importpath"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*MTLSCertificateResource)(nil)
var _ resource.ResourceWithModifyPlan = (*MTLSCertificateResource)(nil)
var _ resource.ResourceWithImportState = (*MTLSCertificateResource)(nil)

func NewResource() resource.Resource {
	return &MTLSCertificateResource{}
}

// MTLSCertificateResource defines the resource implementation.
type MTLSCertificateResource struct {
	client *cloudflare.Client
}

func (r *MTLSCertificateResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mtls_certificate"
}

func (r *MTLSCertificateResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *MTLSCertificateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *MTLSCertificateModel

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
	env := MTLSCertificateResultEnvelope{*data}
	_, err = r.client.MTLSCertificates.New(
		ctx,
		mtls_certificates.MTLSCertificateNewParams{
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

	// Get the original config value to preserve its format
	var configData MTLSCertificateModel
	req.Config.Get(ctx, &configData)

	apiNormalized := strings.TrimRight(data.Certificates.ValueString(), "\n")
	configNormalized := strings.TrimRight(configData.Certificates.ValueString(), "\n")

	// If they match, use the config format
	if apiNormalized == configNormalized {
		data.Certificates = configData.Certificates
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MTLSCertificateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	storeImportedPrivateKey(ctx, req, resp)
}

func (r *MTLSCertificateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *MTLSCertificateModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	env := MTLSCertificateResultEnvelope{*data}
	_, err := r.client.MTLSCertificates.Get(
		ctx,
		data.ID.ValueString(),
		mtls_certificates.MTLSCertificateGetParams{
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
	data = &env.Result

	// Keep the original state format if they're semantically equal
	var stateData MTLSCertificateModel
	req.State.Get(ctx, &stateData)

	apiNormalized := strings.TrimRight(data.Certificates.ValueString(), "\n")
	stateNormalized := strings.TrimRight(stateData.Certificates.ValueString(), "\n")

	if apiNormalized == stateNormalized {
		data.Certificates = stateData.Certificates
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MTLSCertificateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *MTLSCertificateModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.MTLSCertificates.Delete(
		ctx,
		data.ID.ValueString(),
		mtls_certificates.MTLSCertificateDeleteParams{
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

func (r *MTLSCertificateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(MTLSCertificateModel)

	path_account_id := ""
	path_mtls_certificate_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<account_id>/<mtls_certificate_id>",
		&path_account_id,
		&path_mtls_certificate_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.AccountID = types.StringValue(path_account_id)
	data.ID = types.StringValue(path_mtls_certificate_id)

	res := new(http.Response)
	env := MTLSCertificateResultEnvelope{*data}
	_, err := r.client.MTLSCertificates.Get(
		ctx,
		path_mtls_certificate_id,
		mtls_certificates.MTLSCertificateGetParams{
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	resp.Diagnostics.Append(markImportedNullPrivateKey(ctx, resp)...)
}

func (r *MTLSCertificateResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	utils.UseStateIfNothingConfigurableChanged(ctx, req, resp, writeOnlyAfterImport(ctx, req)...)
}
