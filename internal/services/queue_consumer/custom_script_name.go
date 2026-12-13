package queue_consumer

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// The consumers API returns a worker consumer's script as "script", while the
// schema exposes it as "script_name" (see FixInconsistentCRUDResponses for the
// resource). The data sources decode only "script_name", so fill it from
// "script" when the response has no "script_name".

// fillDataSourceScriptName sets script_name from result.script in a GET
// response.
func fillDataSourceScriptName(body []byte, data *QueueConsumerDataSourceModel) {
	if data == nil || (!data.ScriptName.IsNull() && !data.ScriptName.IsUnknown() && data.ScriptName.ValueString() != "") {
		return
	}
	if s := gjson.GetBytes(body, "result.script"); s.Type == gjson.String && s.String() != "" {
		data.ScriptName = types.StringValue(s.String())
	}
}

// scriptsFromListPage returns result[].script from a list page, one entry per
// result element ("" when an element has none), so it lines up with the
// decoded elements.
func scriptsFromListPage(body []byte) []string {
	items := gjson.GetBytes(body, "result").Array()
	out := make([]string, len(items))
	for i, item := range items {
		if s := item.Get("script"); s.Type == gjson.String {
			out[i] = s.String()
		}
	}
	return out
}

// fillListScriptNames sets script_name from scripts[i] on each element whose
// script_name is null or empty. scripts must line up with the list elements;
// if the lengths differ the list is returned unchanged.
func fillListScriptNames(ctx context.Context, list customfield.NestedObjectList[QueueConsumersResultDataSourceModel], scripts []string) (customfield.NestedObjectList[QueueConsumersResultDataSourceModel], diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return list, nil
	}
	items, diags := list.AsStructSliceT(ctx)
	if diags.HasError() || len(items) != len(scripts) {
		return list, diags
	}
	changed := false
	for i := range items {
		if scripts[i] == "" {
			continue
		}
		if items[i].ScriptName.IsNull() || items[i].ScriptName.IsUnknown() || items[i].ScriptName.ValueString() == "" {
			items[i].ScriptName = types.StringValue(scripts[i])
			changed = true
		}
	}
	if !changed {
		return list, diags
	}
	return customfield.NewObjectList(ctx, items)
}
