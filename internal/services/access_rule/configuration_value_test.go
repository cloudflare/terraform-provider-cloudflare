package access_rule

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// The API stores IPv6 addresses in long form and a CIDR as its network
// address. Refresh must keep the configured spelling when the API returns the
// same address or range, and take the API's value when it is a different one.
func TestAccessRuleRefreshKeepsEquivalentConfigurationValue(t *testing.T) {
	tests := []struct {
		name   string
		target string
		state  string
		api    string
		want   string
	}{
		{
			name:   "compressed IPv6 range",
			target: "ip_range",
			state:  "2001:db8::/32",
			api:    "2001:0db8:0000:0000:0000:0000:0000:0000/32",
			want:   "2001:db8::/32",
		},
		{
			name:   "IPv6 range with host bits",
			target: "ip_range",
			state:  "2001:db8:abcd:12::1/64",
			api:    "2001:0db8:abcd:0012:0000:0000:0000:0000/64",
			want:   "2001:db8:abcd:12::1/64",
		},
		{
			name:   "IPv4 range with host bits",
			target: "ip_range",
			state:  "198.51.100.7/24",
			api:    "198.51.100.0/24",
			want:   "198.51.100.7/24",
		},
		{
			name:   "IPv6 range changed outside Terraform",
			target: "ip_range",
			state:  "2001:db8::/32",
			api:    "2001:0db9:0000:0000:0000:0000:0000:0000/32",
			want:   "2001:0db9:0000:0000:0000:0000:0000:0000/32",
		},
		{
			name:   "IPv6 prefix changed outside Terraform",
			target: "ip_range",
			state:  "2001:db8::/32",
			api:    "2001:0db8:0000:0000:0000:0000:0000:0000/48",
			want:   "2001:0db8:0000:0000:0000:0000:0000:0000/48",
		},
		{
			name:   "IPv4 address changed outside Terraform",
			target: "ip",
			state:  "198.51.100.7",
			api:    "198.51.100.8",
			want:   "198.51.100.8",
		},
		{
			name:   "country",
			target: "country",
			state:  "us",
			api:    "us",
			want:   "us",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodGet || req.URL.Path != "/accounts/account-id/firewall/access_rules/rules/rule-id" {
					t.Errorf("unexpected request: %s %s", req.Method, req.URL)
					http.Error(w, "unexpected request", http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"success":  true,
					"errors":   []any{},
					"messages": []any{},
					"result": map[string]any{
						"id":            "rule-id",
						"paused":        false,
						"modified_on":   "2026-04-19T20:55:17Z",
						"allowed_modes": []string{"whitelist", "block", "challenge", "js_challenge", "managed_challenge"},
						"mode":          "whitelist",
						"notes":         "ipv6-test",
						"configuration": map[string]any{"target": tt.target, "value": tt.api},
						"scope":         map[string]any{"type": "organization"},
						"created_on":    "2026-04-19T20:54:39Z",
					},
				})
			}))
			defer server.Close()

			r := &AccessRuleResource{client: cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))}
			var model AccessRuleModel
			require.NoError(t, apijson.Unmarshal([]byte(`{"id":"rule-id","mode":"whitelist","notes":"ipv6-test","configuration":{"target":"`+tt.target+`","value":"`+tt.state+`"}}`), &model))
			model.AccountID = types.StringValue("account-id")
			state := tfsdk.State{Schema: ResourceSchema(ctx)}
			diags := state.Set(ctx, &model)
			require.False(t, diags.HasError(), "%v", diags)

			response := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, response)
			require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)

			var got AccessRuleModel
			diags = response.State.Get(ctx, &got)
			require.False(t, diags.HasError(), "%v", diags)
			require.NotNil(t, got.Configuration)
			require.Equal(t, tt.want, got.Configuration.Value.ValueString())
		})
	}
}
