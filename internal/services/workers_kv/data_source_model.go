// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package workers_kv

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/kv"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkersKVDataSourceModel struct {
	ID          types.String `tfsdk:"id" path:"key_name,computed"`
	KeyName     types.String `tfsdk:"key_name" path:"key_name,required"`
	AccountID   types.String `tfsdk:"account_id" path:"account_id,required"`
	NamespaceID types.String `tfsdk:"namespace_id" path:"namespace_id,required"`
	Value       types.String `tfsdk:"value" json:"value,computed"`
}

func (m *WorkersKVDataSourceModel) toReadParams(_ context.Context) (params kv.NamespaceValueGetParams, diags diag.Diagnostics) {
	params = kv.NamespaceValueGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}
