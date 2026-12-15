// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package managed_transforms

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/managed_transforms"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ManagedTransformsResultDataSourceEnvelope struct {
	Result ManagedTransformsDataSourceModel `json:"result,computed"`
}

type ManagedTransformsDataSourceModel struct {
	ID                     types.String                                                                         `tfsdk:"id" path:"zone_id,computed"`
	ZoneID                 types.String                                                                         `tfsdk:"zone_id" path:"zone_id,optional"`
	ManagedRequestHeaders  customfield.NestedObjectList[ManagedTransformsManagedRequestHeadersDataSourceModel]  `tfsdk:"managed_request_headers" json:"managed_request_headers,computed"`
	ManagedResponseHeaders customfield.NestedObjectList[ManagedTransformsManagedResponseHeadersDataSourceModel] `tfsdk:"managed_response_headers" json:"managed_response_headers,computed"`
}

func (m *ManagedTransformsDataSourceModel) toReadParams(_ context.Context) (params managed_transforms.ManagedTransformListParams, diags diag.Diagnostics) {
	params = managed_transforms.ManagedTransformListParams{
		ZoneID: cloudflare.F(m.ZoneID.ValueString()),
	}

	return
}

type ManagedTransformsManagedRequestHeadersDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Enabled types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
}

type ManagedTransformsManagedResponseHeadersDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Enabled types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
}
