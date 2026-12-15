// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package d1_database

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/d1"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type D1DatabasesResultListDataSourceEnvelope struct {
	Result customfield.NestedObjectList[D1DatabasesResultDataSourceModel] `json:"result,computed"`
}

type D1DatabasesDataSourceModel struct {
	AccountID types.String                                                   `tfsdk:"account_id" path:"account_id,optional"`
	Name      types.String                                                   `tfsdk:"name" query:"name,optional"`
	Fields    *[]types.String                                                `tfsdk:"fields" query:"fields,optional"`
	MaxItems  types.Int64                                                    `tfsdk:"max_items"`
	Result    customfield.NestedObjectList[D1DatabasesResultDataSourceModel] `tfsdk:"result"`
}

func (m *D1DatabasesDataSourceModel) toListParams(_ context.Context) (params d1.DatabaseListParams, diags diag.Diagnostics) {
	mFields := []d1.DatabaseListParamsField{}
	if m.Fields != nil {
		for _, item := range *m.Fields {
			mFields = append(mFields, d1.DatabaseListParamsField(item.ValueString()))
		}
	}

	params = d1.DatabaseListParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
		Fields:    cloudflare.F(mFields),
	}

	if !m.Name.IsNull() {
		params.Name = cloudflare.F(m.Name.ValueString())
	}

	return
}

type D1DatabasesResultDataSourceModel struct {
	ID                  types.String      `tfsdk:"id" json:"uuid,computed"`
	CreatedAt           timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	FileSize            types.Float64     `tfsdk:"file_size" json:"file_size,computed"`
	Jurisdiction        types.String      `tfsdk:"jurisdiction" json:"jurisdiction,computed"`
	Name                types.String      `tfsdk:"name" json:"name,computed"`
	NumTables           types.Float64     `tfsdk:"num_tables" json:"num_tables,computed"`
	RecommendationCount types.Int64       `tfsdk:"recommendation_count" json:"recommendation_count,computed"`
	UUID                types.String      `tfsdk:"uuid" json:"uuid,computed"`
	Version             types.String      `tfsdk:"version" json:"version,computed"`
}
