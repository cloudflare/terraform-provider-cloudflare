// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloudforce_one_request_priority

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/cloudforce_one"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudforceOneRequestPriorityResultDataSourceEnvelope struct {
	Result CloudforceOneRequestPriorityDataSourceModel `json:"result,computed"`
}

type CloudforceOneRequestPriorityDataSourceModel struct {
	ID            types.String      `tfsdk:"id" path:"priority_id,computed"`
	PriorityID    types.String      `tfsdk:"priority_id" path:"priority_id,required"`
	AccountID     types.String      `tfsdk:"account_id" path:"account_id,optional"`
	Completed     timetypes.RFC3339 `tfsdk:"completed" json:"completed,computed" format:"date-time"`
	Content       types.String      `tfsdk:"content" json:"content,computed"`
	Created       timetypes.RFC3339 `tfsdk:"created" json:"created,computed" format:"date-time"`
	MessageTokens types.Int64       `tfsdk:"message_tokens" json:"message_tokens,computed"`
	Priority      timetypes.RFC3339 `tfsdk:"priority" json:"priority,computed" format:"date-time"`
	ReadableID    types.String      `tfsdk:"readable_id" json:"readable_id,computed"`
	Request       types.String      `tfsdk:"request" json:"request,computed"`
	Status        types.String      `tfsdk:"status" json:"status,computed"`
	Summary       types.String      `tfsdk:"summary" json:"summary,computed"`
	TLP           types.String      `tfsdk:"tlp" json:"tlp,computed"`
	Tokens        types.Int64       `tfsdk:"tokens" json:"tokens,computed"`
	Updated       timetypes.RFC3339 `tfsdk:"updated" json:"updated,computed" format:"date-time"`
}

func (m *CloudforceOneRequestPriorityDataSourceModel) toReadParams(_ context.Context) (params cloudforce_one.RequestPriorityGetParams, diags diag.Diagnostics) {
	params = cloudforce_one.RequestPriorityGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	return
}
