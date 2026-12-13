// This file is intentionally NOT code-generated.

package ruleset

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/sjson"
)

// The API always returns every rule, and a managed ruleset can have thousands
// of them. When include_rules is false, the data source skips decoding them
// and stores rules as null.

func (m *RulesetDataSourceModel) excludesRules() bool {
	return !m.IncludeRules.IsNull() && !m.IncludeRules.IsUnknown() && !m.IncludeRules.ValueBool()
}

func (m *RulesetDataSourceModel) dropRulesUnlessIncluded(ctx context.Context, bytes []byte) []byte {
	if !m.excludesRules() {
		return bytes
	}
	stripped, err := sjson.DeleteBytes(bytes, "result.rules")
	if err != nil {
		tflog.Warn(ctx, "could not strip rules from the ruleset response, decoding them anyway", map[string]interface{}{
			"error": err.Error(),
		})
		return bytes
	}
	return stripped
}

func (m *RulesetDataSourceModel) nullRulesUnlessIncluded(ctx context.Context) {
	if m.excludesRules() {
		m.Rules = customfield.NullObjectList[RulesetRulesDataSourceModel](ctx)
	}
}
