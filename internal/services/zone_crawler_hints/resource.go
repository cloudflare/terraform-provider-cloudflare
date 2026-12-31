package zone_crawler_hints

import (
	"context"
	"fmt"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/importpath"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*ZoneCrawlerHintsResource)(nil)
var _ resource.ResourceWithModifyPlan = (*ZoneCrawlerHintsResource)(nil)
var _ resource.ResourceWithImportState = (*ZoneCrawlerHintsResource)(nil)

func NewResource() resource.Resource {
	return &ZoneCrawlerHintsResource{}
}

// ZoneCrawlerHintsResource defines the resource implementation.
type ZoneCrawlerHintsResource struct {
	client *cloudflare.Client
}

func (r *ZoneCrawlerHintsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zone_crawler_hints"
}

func (r *ZoneCrawlerHintsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ZoneCrawlerHintsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *ZoneCrawlerHintsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.write(ctx, data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZoneCrawlerHintsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *ZoneCrawlerHintsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.write(ctx, data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZoneCrawlerHintsResource) write(ctx context.Context, data *ZoneCrawlerHintsModel) (diags diag.Diagnostics) {
	zoneID, enabled := data.ZoneID.ValueString(), data.Enabled.ValueBool()

	if err := setCrawlerHints(ctx, r.client, zoneID, enabled); err != nil {
		diags.AddError("failed to change Crawler Hints", writeErrorDetail(err))
		return
	}
	// The write was accepted, so keep the resource in state. If the change never
	// lands, the next refresh reports it as drift.
	if err := confirmCrawlerHints(ctx, r.client, zoneID, enabled); err != nil {
		diags.AddWarning("could not confirm the Crawler Hints change", err.Error())
	}

	data.ID = data.ZoneID
	return
}

func (r *ZoneCrawlerHintsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *ZoneCrawlerHintsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	enabled, err := getCrawlerHints(ctx, r.client, data.ZoneID.ValueString())
	if isNotFound(err) {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to read Crawler Hints", err.Error())
		return
	}
	data.ID = data.ZoneID
	data.Enabled = types.BoolValue(enabled)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete leaves the setting as it is, like the other zone settings. ModifyPlan
// warns about it.
func (r *ZoneCrawlerHintsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *ZoneCrawlerHintsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	zoneID := ""
	resp.Diagnostics.Append(importpath.ParseImportID(req.ID, "<zone_id>", &zoneID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	enabled, err := getCrawlerHints(ctx, r.client, zoneID)
	if err != nil {
		resp.Diagnostics.AddError("failed to read Crawler Hints", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &ZoneCrawlerHintsModel{
		ID:      types.StringValue(zoneID),
		ZoneID:  types.StringValue(zoneID),
		Enabled: types.BoolValue(enabled),
	})...)
}

func (r *ZoneCrawlerHintsResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		resp.Diagnostics.AddWarning(
			"Resource Destruction Considerations",
			"Destroying this resource removes it from the Terraform state but does not change Crawler Hints on the zone. "+
				"To turn it off, apply `enabled = false` before destroying the resource.",
		)
	}
}
