package ruleset_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/ruleset"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	includeRulesZoneID    = "9f1839b6152d298aca64c4e906b6d074"
	includeRulesRulesetID = "efb7b8c949ac4650a09736fc376e9aee"
	includeRulesRuleCount = 1000
)

// managedRulesetResponse mirrors the API's response for a managed ruleset.
// Managed rules have no action parameters, and the API omits the field.
func managedRulesetResponse(ruleCount int) string {
	rules := make([]string, ruleCount)
	for i := range ruleCount {
		rules[i] = fmt.Sprintf(`{
			"id":"%032x",
			"version":"1",
			"action":"log",
			"categories":["wordpress","xss"],
			"description":"WordPress - XSS - CVE:CVE-2026-%04d",
			"last_updated":"2026-10-28T13:02:41.234529Z",
			"ref":"%032x",
			"enabled":false
		}`, i, i, i)
	}
	return fmt.Sprintf(`{
		"result":{
			"id":"%s",
			"name":"Cloudflare Managed Ruleset",
			"description":"Created by the Cloudflare security team, this ruleset is designed to provide fast and effective protection for all your applications.",
			"kind":"managed",
			"version":"183",
			"rules":[%s],
			"last_updated":"2026-10-28T13:02:41.234529Z",
			"phase":"http_request_firewall_managed"
		},
		"success":true,
		"errors":[],
		"messages":[]
	}`, includeRulesRulesetID, strings.Join(rules, ","))
}

func readRulesetDataSource(t *testing.T, includeRules types.Bool) (ruleset.RulesetDataSourceModel, int) {
	t.Helper()
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "/zones/" + includeRulesZoneID + "/rulesets/" + includeRulesRulesetID
		if r.Method != http.MethodGet || r.URL.Path != want {
			t.Errorf("unexpected request %s %s, want GET %s", r.Method, r.URL.Path, want)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(managedRulesetResponse(includeRulesRuleCount)))
	}))
	t.Cleanup(server.Close)

	d := ruleset.NewRulesetDataSource().(*ruleset.RulesetDataSource)
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(ctx, datasource.ConfigureRequest{
		ProviderData: cloudflare.NewClient(
			option.WithBaseURL(server.URL),
			option.WithAPIToken("test-token"),
		),
	}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", configureResp.Diagnostics)
	}

	schema := ruleset.DataSourceSchema(ctx)
	configState := tfsdk.State{Schema: schema}
	if diags := configState.Set(ctx, &ruleset.RulesetDataSourceModel{
		ID:           types.StringValue(includeRulesRulesetID),
		ZoneID:       types.StringValue(includeRulesZoneID),
		IncludeRules: includeRules,
		Rules:        customfield.NullObjectList[ruleset.RulesetRulesDataSourceModel](ctx),
		LastUpdated:  timetypes.NewRFC3339Null(),
	}); diags.HasError() {
		t.Fatalf("set config: %v", diags)
	}

	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	start := time.Now()
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: configState.Raw}}, resp)
	t.Logf("read with include_rules = %s took %s", includeRules, time.Since(start))
	if resp.Diagnostics.HasError() {
		t.Fatalf("read data source: %v", resp.Diagnostics)
	}

	var got ruleset.RulesetDataSourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}

	//nolint:staticcheck // MarshalMsgPack is how Terraform encodes state over the wire.
	encoded, err := resp.State.Raw.MarshalMsgPack(schema.Type().TerraformType(ctx))
	if err != nil {
		t.Fatalf("encode state: %v", err)
	}
	return got, len(encoded)
}

func assertRulesetAttributes(t *testing.T, got ruleset.RulesetDataSourceModel) {
	t.Helper()
	if got.ID.ValueString() != includeRulesRulesetID {
		t.Errorf("id = %s, want %s", got.ID, includeRulesRulesetID)
	}
	if got.Name.ValueString() != "Cloudflare Managed Ruleset" {
		t.Errorf("name = %s", got.Name)
	}
	if got.Kind.ValueString() != "managed" {
		t.Errorf("kind = %s", got.Kind)
	}
	if got.Phase.ValueString() != "http_request_firewall_managed" {
		t.Errorf("phase = %s", got.Phase)
	}
	if got.Version.ValueString() != "183" {
		t.Errorf("version = %s", got.Version)
	}
}

func TestRulesetDataSourceIncludeRules(t *testing.T) {
	ctx := context.Background()

	excluded, excludedSize := readRulesetDataSource(t, types.BoolValue(false))
	assertRulesetAttributes(t, excluded)
	if !excluded.Rules.IsNull() {
		t.Fatalf("include_rules = false: rules = %d elements, want null", len(excluded.Rules.Elements()))
	}
	if excluded.IncludeRules != types.BoolValue(false) {
		t.Errorf("include_rules = %s, want false", excluded.IncludeRules)
	}

	for name, includeRules := range map[string]types.Bool{
		"unset": types.BoolNull(),
		"true":  types.BoolValue(true),
	} {
		t.Run(name, func(t *testing.T) {
			got, size := readRulesetDataSource(t, includeRules)
			assertRulesetAttributes(t, got)
			if got.IncludeRules != includeRules {
				t.Errorf("include_rules = %s, want %s", got.IncludeRules, includeRules)
			}
			rules, diags := got.Rules.AsStructSliceT(ctx)
			if diags.HasError() {
				t.Fatalf("rules: %v", diags)
			}
			if len(rules) != includeRulesRuleCount {
				t.Fatalf("rules = %d, want %d", len(rules), includeRulesRuleCount)
			}
			// decode_null_to_zero still turns a missing action_parameters into
			// an object of null attributes.
			if rules[0].ActionParameters.IsNull() {
				t.Errorf("rules[0].action_parameters is null, want an object")
			}
			t.Logf("state: %d bytes with include_rules = %s, %d bytes with false", size, includeRules, excludedSize)
			if excludedSize*100 > size {
				t.Errorf("state with include_rules = false is %d bytes, want under 1%% of %d", excludedSize, size)
			}
		})
	}
}
