// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_bucket_event_notification

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type R2BucketEventNotificationResultDataSourceEnvelope struct {
	Result R2BucketEventNotificationDataSourceModel `json:"result,computed"`
}

type R2BucketEventNotificationDataSourceModel struct {
	AccountID    types.String                                                                `tfsdk:"account_id" path:"account_id,required"`
	BucketName   types.String                                                                `tfsdk:"bucket_name" path:"bucket_name,required"`
	QueueID      types.String                                                                `tfsdk:"queue_id" path:"queue_id,required"`
	Jurisdiction types.String                                                                `tfsdk:"jurisdiction" header:"cf-r2-jurisdiction,computed_optional"`
	QueueName    types.String                                                                `tfsdk:"queue_name" json:"queueName,computed"`
	Rules        customfield.NestedObjectList[R2BucketEventNotificationRulesDataSourceModel] `tfsdk:"rules" json:"rules,computed"`
}

func (m *R2BucketEventNotificationDataSourceModel) toReadParams(_ context.Context) (params r2.BucketEventNotificationGetParams, diags diag.Diagnostics) {
	params = r2.BucketEventNotificationGetParams{
		AccountID: cloudflare.F(m.AccountID.ValueString()),
	}

	if !m.Jurisdiction.IsNull() && !m.Jurisdiction.IsUnknown() {
		params.CfR2Jurisdiction = cloudflare.F(r2.BucketEventNotificationGetParamsCfR2Jurisdiction(m.Jurisdiction.ValueString()))
	}

	return
}

type R2BucketEventNotificationRulesDataSourceModel struct {
	Actions     customfield.List[types.String] `tfsdk:"actions" json:"actions,computed"`
	CreatedAt   types.String                   `tfsdk:"created_at" json:"createdAt,computed"`
	Description types.String                   `tfsdk:"description" json:"description,computed"`
	Prefix      types.String                   `tfsdk:"prefix" json:"prefix,computed"`
	RuleID      types.String                   `tfsdk:"rule_id" json:"ruleId,computed"`
	Suffix      types.String                   `tfsdk:"suffix" json:"suffix,computed"`
}
