// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_bucket

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type R2BucketResultDataSourceEnvelope struct {
	Result R2BucketDataSourceModel `json:"result,computed"`
}

type R2BucketDataSourceModel struct {
	ID           types.String `tfsdk:"id" path:"bucket_name,computed"`
	BucketName   types.String `tfsdk:"bucket_name" path:"bucket_name,required"`
	AccountID    types.String `tfsdk:"account_id" path:"account_id,optional"`
	Jurisdiction types.String `tfsdk:"jurisdiction" header:"cf-r2-jurisdiction,computed_optional"`
	CreationDate types.String `tfsdk:"creation_date" json:"creation_date,computed"`
	Location     types.String `tfsdk:"location" json:"location,computed"`
	Name         types.String `tfsdk:"name" json:"name,computed"`
	StorageClass types.String `tfsdk:"storage_class" json:"storage_class,computed"`
}

func (m *R2BucketDataSourceModel) toReadParams(_ context.Context) (params r2.BucketGetParams, diags diag.Diagnostics) {
	params = r2.BucketGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Jurisdiction.IsNull() && !m.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketGetParamsCfR2Jurisdiction(m.Jurisdiction.ValueString()))
	}

	return
}
