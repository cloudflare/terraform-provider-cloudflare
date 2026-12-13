// This file is intentionally NOT code-generated.

package account_subscription_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
)

const (
	ratePlanTestAccountID = "0123456789abcdef0123456789abcdef"
	ratePlanTestTypeName  = "cloudflare_account_subscription"
)

// The shape GET /accounts/{account_id}/subscriptions returns. Besides account
// plans, the list has one row per product subscription, whose rate_plan.id is
// a product SKU such as "workers_ent" or "ratelimiting_ipbased_ent".
const ratePlanTestListResponse = `{
  "success": true,
  "errors": [],
  "messages": [],
  "result": [
    {
      "id": "506e3185e9c882d175a2d0cb0093d9f2",
      "rate_plan": {
        "id": "enterprise",
        "public_name": "Enterprise Plan",
        "currency": "USD",
        "scope": "zone",
        "externally_managed": false,
        "sets": [],
        "is_contract": true
      },
      "component_values": [],
      "frequency": "monthly",
      "current_period_start": "2026-10-01T00:00:00Z",
      "current_period_end": "2026-11-01T00:00:00Z",
      "state": "Paid",
      "currency": "USD",
      "price": 0,
      "trial": null,
      "cancel_at_period_end": false,
      "client_secrets": []
    },
    {
      "id": "7a3d2b0f4c6e48e19b1f0c5d2e8a9b10",
      "rate_plan": {
        "id": "workers_ent",
        "public_name": "Workers Enterprise",
        "currency": "USD",
        "scope": "account",
        "externally_managed": false,
        "sets": [],
        "is_contract": true
      },
      "component_values": [],
      "frequency": "monthly",
      "current_period_start": "2026-10-01T00:00:00Z",
      "current_period_end": "2026-11-01T00:00:00Z",
      "state": "Paid",
      "currency": "USD",
      "price": 0,
      "trial": null,
      "cancel_at_period_end": false,
      "client_secrets": []
    }
  ]
}`

func newRatePlanTestAPI(t *testing.T) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet || r.URL.Path != "/accounts/"+ratePlanTestAccountID+"/subscriptions" {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":7003,"message":"No route for the URI"}],"messages":[]}`)
			return
		}
		fmt.Fprint(w, ratePlanTestListResponse)
	}))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
}

func ratePlanTestProvider(t *testing.T) (tfprotov6.ProviderServer, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	server, err := acctest.TestAccProtoV6ProviderFactories["cloudflare"]()
	require.NoError(t, err)

	schemaResp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	require.NoError(t, err)
	require.Empty(t, schemaResp.Diagnostics)
	providerType, ok := schemaResp.Provider.ValueType().(tftypes.Object)
	require.True(t, ok, "provider schema type is %T, want tftypes.Object", schemaResp.Provider.ValueType())
	nulls := make(map[string]tftypes.Value, len(providerType.AttributeTypes))
	for name, attrType := range providerType.AttributeTypes {
		nulls[name] = tftypes.NewValue(attrType, nil)
	}
	config, err := tfprotov6.NewDynamicValue(providerType, tftypes.NewValue(providerType, nulls))
	require.NoError(t, err)
	configureResp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{TerraformVersion: "1.9.0", Config: &config})
	require.NoError(t, err)
	require.Empty(t, configureResp.Diagnostics)

	resourceType, ok := schemaResp.ResourceSchemas[ratePlanTestTypeName].ValueType().(tftypes.Object)
	require.True(t, ok, "%s schema type is %T, want tftypes.Object", ratePlanTestTypeName, schemaResp.ResourceSchemas[ratePlanTestTypeName].ValueType())
	return server, resourceType
}

// ratePlanTestConfig is the configuration cf-terraforming generates for an
// imported subscription: account_id and rate_plan.id, everything else null.
func ratePlanTestConfig(t *testing.T, resourceType tftypes.Object, ratePlanID string) tfprotov6.DynamicValue {
	t.Helper()
	attrs := make(map[string]tftypes.Value, len(resourceType.AttributeTypes))
	for name, attrType := range resourceType.AttributeTypes {
		attrs[name] = tftypes.NewValue(attrType, nil)
	}
	attrs["account_id"] = tftypes.NewValue(tftypes.String, ratePlanTestAccountID)

	ratePlanType, ok := resourceType.AttributeTypes["rate_plan"].(tftypes.Object)
	require.True(t, ok, "rate_plan type is %T, want tftypes.Object", resourceType.AttributeTypes["rate_plan"])
	ratePlan := make(map[string]tftypes.Value, len(ratePlanType.AttributeTypes))
	for name, attrType := range ratePlanType.AttributeTypes {
		ratePlan[name] = tftypes.NewValue(attrType, nil)
	}
	ratePlan["id"] = tftypes.NewValue(tftypes.String, ratePlanID)
	attrs["rate_plan"] = tftypes.NewValue(ratePlanType, ratePlan)

	config, err := tfprotov6.NewDynamicValue(resourceType, tftypes.NewValue(resourceType, attrs))
	require.NoError(t, err)
	return config
}

// A product subscription must import, validate and plan with its own
// rate_plan.id, not only the ten account plan IDs.
func TestAccountSubscriptionAcceptsProductRatePlanID(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		subscriptionID string
		ratePlanID     string
	}{
		"account plan":         {"506e3185e9c882d175a2d0cb0093d9f2", "enterprise"},
		"product subscription": {"7a3d2b0f4c6e48e19b1f0c5d2e8a9b10", "workers_ent"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			newRatePlanTestAPI(t)
			server, resourceType := ratePlanTestProvider(t)

			importResp, err := server.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{
				TypeName: ratePlanTestTypeName,
				ID:       ratePlanTestAccountID + "/" + tc.subscriptionID,
			})
			require.NoError(t, err)
			require.Empty(t, importResp.Diagnostics, diagnosticSummaries(importResp.Diagnostics))
			require.Len(t, importResp.ImportedResources, 1)
			state := importResp.ImportedResources[0].State

			stateValue, err := state.Unmarshal(resourceType)
			require.NoError(t, err)
			var stateAttrs map[string]tftypes.Value
			require.NoError(t, stateValue.As(&stateAttrs))
			var ratePlan map[string]tftypes.Value
			require.NoError(t, stateAttrs["rate_plan"].As(&ratePlan))
			require.True(t, ratePlan["id"].Equal(tftypes.NewValue(tftypes.String, tc.ratePlanID)))

			config := ratePlanTestConfig(t, resourceType, tc.ratePlanID)
			validateResp, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
				TypeName: ratePlanTestTypeName,
				Config:   &config,
			})
			require.NoError(t, err)
			require.Empty(t, validateResp.Diagnostics, diagnosticSummaries(validateResp.Diagnostics))

			planResp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
				TypeName:         ratePlanTestTypeName,
				PriorState:       state,
				ProposedNewState: state,
				Config:           &config,
			})
			require.NoError(t, err)
			require.Empty(t, planResp.Diagnostics, diagnosticSummaries(planResp.Diagnostics))
			require.Empty(t, planResp.RequiresReplace)
		})
	}
}

func diagnosticSummaries(diags []*tfprotov6.Diagnostic) string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Summary+": "+d.Detail)
	}
	return strings.Join(out, "; ")
}
