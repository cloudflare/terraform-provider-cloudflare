// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package stream_key

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/stream"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type StreamKeyResultDataSourceEnvelope struct {
	Result StreamKeyDataSourceModel `json:"result,computed"`
}

type StreamKeyDataSourceModel struct {
	ID        types.String      `tfsdk:"id" path:"account_id,computed"`
	AccountID types.String      `tfsdk:"account_id" path:"account_id,optional"`
	Created   timetypes.RFC3339 `tfsdk:"created" json:"created,computed" format:"date-time"`
	KeyID     types.String      `tfsdk:"key_id" json:"key_id,computed_optional"`
}

func (m *StreamKeyDataSourceModel) toReadParams(_ context.Context) (params stream.KeyGetParams, diags diag.Diagnostics) {
	params = stream.KeyGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}
