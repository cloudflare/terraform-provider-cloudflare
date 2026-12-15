// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ruleset

import (
	"context"
	"fmt"
	"slices"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type RulesetsDataSource struct {
	client *cloudflare.Client
}

var _ datasource.DataSourceWithConfigure = (*RulesetsDataSource)(nil)

func NewRulesetsDataSource() datasource.DataSource {
	return &RulesetsDataSource{}
}

func (d *RulesetsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rulesets"
}

func (d *RulesetsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*cloudflare.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"unexpected resource configure type",
			fmt.Sprintf("Expected *cloudflare.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *RulesetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *RulesetsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := data.toListParams(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	env := RulesetsResultListDataSourceEnvelope{}
	maxItems := int(data.MaxItems.ValueInt64())
	acc := []attr.Value{}
	if maxItems <= 0 {
		maxItems = 1000
	}
	page, err := d.client.Rulesets.List(ctx, params)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}

	stalledPages := 0
	for page != nil && len(page.Result) > 0 {
		bytes := []byte(page.JSON.RawJSON())
		err = apijson.UnmarshalComputed(bytes, &env)
		if err != nil {
			resp.Diagnostics.AddError("failed to unmarshal http request", err.Error())
			return
		}
		before := len(acc)
		acc = appendUniqueRulesets(acc, env.Result.Elements())
		if len(acc) >= maxItems {
			break
		}
		if stalledPages = nextStalledPages(stalledPages, before, len(acc)); stalledPages >= maxStalledPages {
			resp.Diagnostics.AddWarning(
				"stopped listing rulesets early",
				fmt.Sprintf("The last %d pages from the API added no new rulesets, so listing stopped with %d rulesets. The result may be incomplete.", maxStalledPages, len(acc)),
			)
			break
		}
		page, err = page.GetNextPage()
		if err != nil {
			resp.Diagnostics.AddError("failed to fetch next page", err.Error())
			return
		}
	}

	acc = acc[:min(len(acc), maxItems)]
	result, diags := customfield.NewObjectSetFromAttributes[RulesetsRulesetDataSourceModel](ctx, acc)
	resp.Diagnostics.Append(diags...)
	data.Rulesets = result
	data.Result = result

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// maxStalledPages bounds how many pages in a row may add no new rulesets.
// Duplicates are dropped, so an API that kept repeating a page with a fresh
// cursor would otherwise never reach maxItems.
const maxStalledPages = 3

// nextStalledPages counts consecutive pages that added nothing.
func nextStalledPages(stalled, before, after int) int {
	if after > before {
		return 0
	}
	return stalled + 1
}

// appendUniqueRulesets appends the values not already in acc, so the result
// can always be stored in the rulesets set.
func appendUniqueRulesets(acc []attr.Value, values []attr.Value) []attr.Value {
	for _, v := range values {
		if !slices.ContainsFunc(acc, v.Equal) {
			acc = append(acc, v)
		}
	}
	return acc
}
