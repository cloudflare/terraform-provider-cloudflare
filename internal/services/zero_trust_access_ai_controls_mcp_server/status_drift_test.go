package zero_trust_access_ai_controls_mcp_server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

const (
	mcpServerTestAccountID = "0123456789abcdef0123456789abcdef"
	mcpServerTestID        = "my-server"
	mcpServerTypeName      = "cloudflare_zero_trust_access_ai_controls_mcp_server"
)

// fakeMcpServerAPI mimics agw-config-api's status transitions. Like
// UpdateServer.before(), a PUT that sends auth_credentials to a
// non-bearer server resets status to "waiting" and clears error, and a PUT to
// a bearer server keeps both (MCP-349). The fake skips the manual OAuth
// exception for a server that is already "ready".
//
// UpdateServer.after() then starts a background capability sync. syncedTo is
// what that sync writes, and a GET returns it as if the sync had finished.
// The upstream here fails the same way every time, so the sync writes back
// the status and error the server started with.
type fakeMcpServerAPI struct {
	mu        sync.Mutex
	name      string
	authType  string
	status    string
	errMsg    string
	syncedTo  [2]string
	putBodies []map[string]any

	// modifiedOnPut, when set, is the modified_at and modified_by a PUT
	// writes, as UpdateServer would once it sets them. It doesn't yet: the
	// lines are commented out under "TODO: update modified_at". UpdatePortal
	// already sets both.
	modifiedOnPut *[2]string
	modified      [2]string
}

func newFakeMcpServerAPI(t *testing.T, authType, status, errorMessage string) *fakeMcpServerAPI {
	t.Helper()
	api := &fakeMcpServerAPI{name: "My Server", authType: authType, status: status, errMsg: errorMessage, syncedTo: [2]string{status, errorMessage}, modified: [2]string{"2026-11-01T10:00:00Z", "user@example.com"}}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *fakeMcpServerAPI) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")

	if r.URL.Path != "/accounts/"+mcpServerTestAccountID+"/access/ai-controls/mcp/servers/"+mcpServerTestID {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":7002,"message":"Not Found"}],"messages":[]}`)
		return
	}

	switch r.Method {
	case http.MethodGet:
		a.status, a.errMsg = a.syncedTo[0], a.syncedTo[1]
	case http.MethodPut:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"success":false,"result":null,"errors":[{"code":1000,"message":"invalid body"}],"messages":[]}`)
			return
		}
		a.putBodies = append(a.putBodies, body)
		if name, ok := body["name"].(string); ok {
			a.name = name
		}
		if creds, ok := body["auth_credentials"].(string); ok && creds != "" && a.authType != "bearer" {
			a.status, a.errMsg = "waiting", ""
		}
		if a.modifiedOnPut != nil {
			a.modified = *a.modifiedOnPut
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	result := map[string]any{
		"id":                               mcpServerTestID,
		"name":                             a.name,
		"description":                      "Example MCP server",
		"hostname":                         "https://mcp.example.com/mcp",
		"tools":                            []any{},
		"prompts":                          []any{},
		"auth_type":                        a.authType,
		"authentication_status":            mcpServerAuthenticationStatus[a.authType],
		"secure_web_gateway":               false,
		"status":                           a.status,
		"error":                            a.errMsg,
		"last_synced":                      "2026-11-05T10:00:00Z",
		"last_successful_sync":             nil,
		"registered_at":                    nil,
		"is_shared_oauth_callback_enabled": false,
		"created_at":                       "2026-11-01T10:00:00Z",
		"created_by":                       "user@example.com",
		"modified_at":                      a.modified[0],
		"modified_by":                      a.modified[1],
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

// getAuthenticationStatus for a bearer server with credentials and a manual
// OAuth server.
var mcpServerAuthenticationStatus = map[string]string{"bearer": "connected", "oauth": "manual"}

type mcpServerProvider struct {
	server tfprotov6.ProviderServer
	schema *tfprotov6.Schema
	typ    tftypes.Object
}

func newMcpServerProvider(t *testing.T) mcpServerProvider {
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
	configureResp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{TerraformVersion: "1.10.4", Config: &config})
	require.NoError(t, err)
	require.Empty(t, configureResp.Diagnostics)

	schema := schemaResp.ResourceSchemas[mcpServerTypeName]
	typ, ok := schema.ValueType().(tftypes.Object)
	require.True(t, ok, "resource schema type is %T, want tftypes.Object", schema.ValueType())
	return mcpServerProvider{server: server, schema: schema, typ: typ}
}

// value builds an object of the resource type from JSON-shaped attributes.
// Attributes left out are null.
func (p mcpServerProvider) value(t *testing.T, attrs map[string]any) tftypes.Value {
	t.Helper()
	full := make(map[string]any, len(p.typ.AttributeTypes))
	for name := range p.typ.AttributeTypes {
		full[name] = nil
	}
	for name, v := range attrs {
		_, ok := p.typ.AttributeTypes[name]
		require.True(t, ok, "unknown attribute %q", name)
		full[name] = v
	}
	raw, err := json.Marshal(full)
	require.NoError(t, err)
	v, err := (&tfprotov6.RawState{JSON: raw}).UnmarshalWithOpts(p.typ, tfprotov6.UnmarshalOpts{})
	require.NoError(t, err)
	return v
}

func (p mcpServerProvider) dynamic(t *testing.T, v tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(p.typ, v)
	require.NoError(t, err)
	return &dv
}

func (p mcpServerProvider) attributes(t *testing.T, dv *tfprotov6.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	v, err := dv.Unmarshal(p.typ)
	require.NoError(t, err)
	var attrs map[string]tftypes.Value
	require.NoError(t, v.As(&attrs))
	return attrs
}

// proposedNewState merges config into prior state the way Terraform core does
// for top-level attributes: a null config value keeps the prior value only
// when the attribute is computed.
func (p mcpServerProvider) proposedNewState(t *testing.T, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	var priorAttrs, configAttrs map[string]tftypes.Value
	require.NoError(t, prior.As(&priorAttrs))
	require.NoError(t, config.As(&configAttrs))
	computed := map[string]bool{}
	for _, attr := range p.schema.Block.Attributes {
		computed[attr.Name] = attr.Computed
	}
	proposed := make(map[string]tftypes.Value, len(priorAttrs))
	for name, v := range configAttrs {
		if v.IsNull() && computed[name] {
			proposed[name] = priorAttrs[name]
		} else {
			proposed[name] = v
		}
	}
	return tftypes.NewValue(p.typ, proposed)
}

func (p mcpServerProvider) plan(t *testing.T, prior, config tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	resp, err := p.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         mcpServerTypeName,
		PriorState:       p.dynamic(t, prior),
		ProposedNewState: p.dynamic(t, p.proposedNewState(t, prior, config)),
		Config:           p.dynamic(t, config),
	})
	require.NoError(t, err)
	require.Empty(t, resp.Diagnostics)
	return resp.PlannedState
}

// The configuration from GitHub issue #7238.
func mcpServerConfig(name string) map[string]any {
	return map[string]any{
		"account_id":                       mcpServerTestAccountID,
		"id":                               mcpServerTestID,
		"name":                             name,
		"hostname":                         "https://mcp.example.com/mcp",
		"auth_type":                        "bearer",
		"auth_credentials":                 "sk-abc123",
		"description":                      "Example MCP server",
		"is_shared_oauth_callback_enabled": false,
		"updated_tools":                    []any{},
		"updated_prompts":                  []any{},
	}
}

// A manual OAuth server, configured the way the auth_credentials description
// says.
func mcpServerOAuthConfig(name, clientID string) map[string]any {
	config := mcpServerConfig(name)
	config["auth_type"] = "oauth"
	config["auth_credentials"] = `{"auth_mode":"manual","config":{"authorization_endpoint":"https://auth.example.com/authorize","token_endpoint":"https://auth.example.com/token"},"registration_info":{"client_id":"` + clientID + `","redirect_uris":["https://mcp.example.com/callback"]}}`
	return config
}

func mcpServerState(config map[string]any, status, errorMessage string) map[string]any {
	state := make(map[string]any, len(config))
	for k, v := range config {
		state[k] = v
	}
	authType, _ := config["auth_type"].(string)
	for k, v := range map[string]any{
		"secure_web_gateway":    false,
		"authentication_status": mcpServerAuthenticationStatus[authType],
		"status":                status,
		"error":                 errorMessage,
		"tools":                 []any{},
		"prompts":               []any{},
		"last_synced":           "2026-11-05T10:00:00Z",
		"created_at":            "2026-11-01T10:00:00Z",
		"created_by":            "user@example.com",
		"modified_at":           "2026-11-01T10:00:00Z",
		"modified_by":           "user@example.com",
	} {
		state[k] = v
	}
	return state
}

// GitHub issue #7238: status and error are server-managed. A PUT that sends
// auth_credentials to a non-bearer server resets them, and the background
// sync rewrites them. An update must plan them as unknown, or Terraform
// rejects the PUT response with "Provider produced inconsistent result after
// apply". The issue's bearer server hit this until MCP-349 kept the status of
// bearer servers on PUT. The provider sends auth_credentials only when they
// change.
func TestMcpServerUpdateDoesNotPinServerManagedStatus(t *testing.T) {
	for _, tc := range []struct {
		name       string
		authType   string
		prior      map[string]any
		config     map[string]any
		wantStatus string
	}{
		{
			name:       "oauth credentials change resets status",
			authType:   "oauth",
			prior:      mcpServerOAuthConfig("My Server", "client-123"),
			config:     mcpServerOAuthConfig("Renamed Server", "client-456"),
			wantStatus: "waiting",
		},
		{
			name:       "bearer keeps status",
			authType:   "bearer",
			prior:      mcpServerConfig("My Server"),
			config:     mcpServerConfig("Renamed Server"),
			wantStatus: "error",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeMcpServerAPI(t, tc.authType, "error", "upstream returned 500")
			p := newMcpServerProvider(t)

			prior := p.value(t, mcpServerState(tc.prior, "error", "upstream returned 500"))
			config := p.value(t, tc.config)
			planned := p.plan(t, prior, config)

			resp, err := p.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName:     mcpServerTypeName,
				PriorState:   p.dynamic(t, prior),
				PlannedState: planned,
				Config:       p.dynamic(t, config),
			})
			require.NoError(t, err)
			require.Empty(t, resp.Diagnostics)
			require.Len(t, api.putBodies, 1)

			plannedAttrs := p.attributes(t, planned)
			newAttrs := p.attributes(t, resp.NewState)
			require.True(t, newAttrs["status"].Equal(tftypes.NewValue(tftypes.String, tc.wantStatus)), "status = %s", newAttrs["status"])

			// Terraform core requires every value known at plan time to match the
			// value the provider returns from apply.
			for name, plannedValue := range plannedAttrs {
				if !plannedValue.IsFullyKnown() {
					continue
				}
				require.True(t, plannedValue.Equal(newAttrs[name]),
					"Provider produced inconsistent result after apply: .%s: was %s, but now %s", name, plannedValue, newAttrs[name])
			}
		})
	}
}
