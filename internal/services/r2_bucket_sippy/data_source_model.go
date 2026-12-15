// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_bucket_sippy

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type R2BucketSippyResultDataSourceEnvelope struct {
	Result R2BucketSippyDataSourceModel `json:"result,computed"`
}

type R2BucketSippyDataSourceModel struct {
	AccountID    types.String                                                      `tfsdk:"account_id" path:"account_id,required"`
	BucketName   types.String                                                      `tfsdk:"bucket_name" path:"bucket_name,required"`
	Jurisdiction types.String                                                      `tfsdk:"jurisdiction" header:"cf-r2-jurisdiction,computed_optional"`
	Enabled      types.Bool                                                        `tfsdk:"enabled" json:"enabled,computed"`
	Destination  customfield.NestedObject[R2BucketSippyDestinationDataSourceModel] `tfsdk:"destination" json:"destination,computed"`
	Source       customfield.NestedObject[R2BucketSippySourceDataSourceModel]      `tfsdk:"source" json:"source,computed"`
}

func (m *R2BucketSippyDataSourceModel) toReadParams(_ context.Context) (params r2.BucketSippyGetParams, diags diag.Diagnostics) {
	params = r2.BucketSippyGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Jurisdiction.IsNull() && !m.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketSippyGetParamsCfR2Jurisdiction(m.Jurisdiction.ValueString()))
	}

	return
}

type R2BucketSippyDestinationDataSourceModel struct {
	AccessKeyID           types.String `tfsdk:"access_key_id" json:"accessKeyId,computed"`
	Account               types.String `tfsdk:"account" json:"account,computed"`
	Bucket                types.String `tfsdk:"bucket" json:"bucket,computed"`
	R2BucketSippyProvider types.String `tfsdk:"r2_bucket_sippy_provider" json:"provider,computed"`
}

type R2BucketSippySourceDataSourceModel struct {
	Bucket                types.String `tfsdk:"bucket" json:"bucket,computed"`
	BucketURL             types.String `tfsdk:"bucket_url" json:"bucketUrl,computed"`
	Container             types.String `tfsdk:"container" json:"container,computed"`
	R2BucketSippyProvider types.String `tfsdk:"r2_bucket_sippy_provider" json:"provider,computed"`
	Region                types.String `tfsdk:"region" json:"region,computed"`
}
