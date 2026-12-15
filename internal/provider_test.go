package internal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const testProviderVersion = "1.0"
const testTerraformVersion = "1.9.0"

// providerConfig builds a tfsdk.Config from the provider schema, with every
// attribute null unless overridden in attrs.
func providerConfig(t *testing.T, ctx context.Context, attrs map[string]tftypes.Value) tfsdk.Config {
	t.Helper()

	schema := internal.ProviderSchema(ctx)
	objType, ok := schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("provider schema type is %T, expected tftypes.Object", schema.Type().TerraformType(ctx))
	}

	values := map[string]tftypes.Value{}
	for name, attrType := range objType.AttributeTypes {
		if v, ok := attrs[name]; ok {
			values[name] = v
			continue
		}
		values[name] = tftypes.NewValue(attrType, nil)
	}

	for name := range attrs {
		if _, ok := objType.AttributeTypes[name]; !ok {
			t.Fatalf("provider schema has no attribute %q", name)
		}
	}

	return tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, values)}
}

// configureAndCaptureUserAgent configures the provider against a local test
// server and returns the User-Agent header the resulting client sends.
func configureAndCaptureUserAgent(t *testing.T, attrs map[string]tftypes.Value) string {
	t.Helper()
	ctx := context.Background()

	var userAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userAgent = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"errors":[],"messages":[],"result":[]}`))
	}))
	defer srv.Close()

	if _, ok := attrs[consts.BaseURLSchemaKey]; !ok {
		if attrs == nil {
			attrs = map[string]tftypes.Value{}
		}
		attrs[consts.BaseURLSchemaKey] = tftypes.NewValue(tftypes.String, srv.URL)
	}

	resp := provider.ConfigureResponse{}
	internal.NewProvider(testProviderVersion)().Configure(ctx, provider.ConfigureRequest{
		TerraformVersion: testTerraformVersion,
		Config:           providerConfig(t, ctx, attrs),
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", resp.Diagnostics)
	}

	client, ok := resp.ResourceData.(*cloudflare.Client)
	if !ok {
		t.Fatalf("ResourceData is %T, expected *cloudflare.Client", resp.ResourceData)
	}

	// The response body is irrelevant; we only care about what went out on the
	// wire, so any decoding error is ignored.
	var out interface{}
	_ = client.Get(ctx, "zones", nil, &out)

	if userAgent == "" {
		t.Fatal("no request reached the test server")
	}
	return userAgent
}

// unsetEnv removes a variable for the duration of the test.
func unsetEnv(t *testing.T, key string) {
	t.Helper()
	if original, ok := os.LookupEnv(key); ok {
		t.Cleanup(func() { os.Setenv(key, original) })
		os.Unsetenv(key)
	}
}

func TestProviderUserAgentOperatorSuffix(t *testing.T) {
	suffixKey := consts.UserAgentOperatorSuffixSchemaKey

	tests := []struct {
		name       string
		attrs      map[string]tftypes.Value
		env        *string
		expectTail string
	}{
		{
			// Regression: the suffix used to be formatted with
			// StringValue.String(), which wraps the value in literal quotes.
			name:       "configured suffix is sent verbatim",
			attrs:      map[string]tftypes.Value{suffixKey: tftypes.NewValue(tftypes.String, "mycorp/1.0")},
			expectTail: " mycorp/1.0",
		},
		{
			// Regression: IsNull() alone let unknown values through as the
			// literal string "<unknown>".
			name:       "unknown suffix falls back to the Terraform version",
			attrs:      map[string]tftypes.Value{suffixKey: tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
			expectTail: " terraform/" + testTerraformVersion,
		},
		{
			name:       "suffix can come from the environment",
			env:        stringPtr("mycorp/1.0"),
			expectTail: " mycorp/1.0",
		},
		{
			name:       "configuration takes precedence over the environment",
			attrs:      map[string]tftypes.Value{suffixKey: tftypes.NewValue(tftypes.String, "config/1.0")},
			env:        stringPtr("env/1.0"),
			expectTail: " config/1.0",
		},
		{
			name:       "no suffix falls back to the Terraform version",
			expectTail: " terraform/" + testTerraformVersion,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.env != nil {
				t.Setenv(consts.UserAgentOperatorSuffixEnvVarKey, *tc.env)
			} else {
				unsetEnv(t, consts.UserAgentOperatorSuffixEnvVarKey)
			}

			got := configureAndCaptureUserAgent(t, tc.attrs)

			if !strings.HasPrefix(got, "terraform-provider-cloudflare/"+testProviderVersion+" terraform-plugin-framework") {
				t.Errorf("unexpected user agent prefix: %q", got)
			}
			if !strings.HasSuffix(got, tc.expectTail) {
				t.Errorf("expected user agent %q to end with %q", got, tc.expectTail)
			}
		})
	}
}

func stringPtr(s string) *string {
	return &s
}

// Actions get their client from ActionData. Codegen rewrites Configure in
// provider.go, so this fails if a regeneration drops that line.
func TestProviderConfigureSetsActionData(t *testing.T) {
	ctx := context.Background()
	resp := provider.ConfigureResponse{}
	internal.NewProvider(testProviderVersion)().Configure(ctx, provider.ConfigureRequest{
		TerraformVersion: testTerraformVersion,
		Config: providerConfig(t, ctx, map[string]tftypes.Value{
			consts.APITokenSchemaKey: tftypes.NewValue(tftypes.String, "test-token"),
		}),
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", resp.Diagnostics)
	}
	if _, ok := resp.ActionData.(*cloudflare.Client); !ok {
		t.Fatalf("ActionData is %T, expected *cloudflare.Client", resp.ActionData)
	}
}

func TestProviderServesActionSchemas(t *testing.T) {
	server := providerserver.NewProtocol6(internal.NewProvider(testProviderVersion)())()
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema: %v", err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("GetProviderSchema diagnostic: %s: %s", d.Summary, d.Detail)
		}
	}
	if _, ok := resp.ActionSchemas["cloudflare_zero_trust_access_service_token_refresh"]; !ok {
		t.Fatalf("action cloudflare_zero_trust_access_service_token_refresh is not served; got %d action schemas", len(resp.ActionSchemas))
	}
}

// Configure wires the request policy into the client it hands to resources.
// This fails if a regeneration of provider.go drops the providerClientOptions
// call or the schema attributes.
func TestProviderClientPolicy(t *testing.T) {
	zero := tftypes.NewValue(tftypes.Number, 0)
	for _, tc := range []struct {
		name         string
		attrs        map[string]tftypes.Value
		env          map[string]string
		wantAttempts int
		serverDelay  string
		minElapsed   time.Duration
	}{
		// Five attempts at the default 4 rps take at least a second.
		{name: "defaults retry four times and pace", wantAttempts: 5, serverDelay: "1", minElapsed: 990 * time.Millisecond},
		{name: "explicit zero overrides environment", attrs: map[string]tftypes.Value{"retries": zero}, env: map[string]string{"CLOUDFLARE_V5_RETRIES": "10"}, wantAttempts: 1, serverDelay: "1"},
		{name: "v5 environment overrides", env: map[string]string{"CLOUDFLARE_V5_RPS": "0", "CLOUDFLARE_V5_RETRIES": "3", "CLOUDFLARE_V5_MIN_BACKOFF": "0", "CLOUDFLARE_V5_MAX_BACKOFF": "0"}, wantAttempts: 4, serverDelay: "1"},
		{name: "legacy environment ignored", env: map[string]string{"CLOUDFLARE_RPS": "invalid", "CLOUDFLARE_RETRIES": "0", "CLOUDFLARE_MIN_BACKOFF": "31", "CLOUDFLARE_MAX_BACKOFF": "0"}, wantAttempts: 5, serverDelay: "1"},
		{name: "rate limit includes retry attempts", env: map[string]string{"CLOUDFLARE_V5_RPS": "20"}, wantAttempts: 5, serverDelay: "1", minElapsed: 190 * time.Millisecond},
		{name: "server retry delay overrides configured backoff", attrs: map[string]tftypes.Value{"rps": zero, "retries": tftypes.NewValue(tftypes.Number, 1), "min_backoff": zero, "max_backoff": zero}, wantAttempts: 2, serverDelay: "300", minElapsed: 300 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, name := range []string{"CLOUDFLARE_V5_RPS", "CLOUDFLARE_V5_RETRIES", "CLOUDFLARE_V5_MIN_BACKOFF", "CLOUDFLARE_V5_MAX_BACKOFF"} {
				unsetEnv(t, name)
			}
			for name, value := range tc.env {
				t.Setenv(name, value)
			}
			attempts := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempts++
				w.Header().Set("Retry-After-Ms", tc.serverDelay)
				w.WriteHeader(http.StatusTooManyRequests)
			}))
			defer srv.Close()
			attrs := map[string]tftypes.Value{"base_url": tftypes.NewValue(tftypes.String, srv.URL)}
			for key, value := range tc.attrs {
				attrs[key] = value
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			resp := provider.ConfigureResponse{}
			internal.NewProvider(testProviderVersion)().Configure(ctx, provider.ConfigureRequest{Config: providerConfig(t, ctx, attrs)}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Configure failed: %v", resp.Diagnostics)
			}
			client, ok := resp.ResourceData.(*cloudflare.Client)
			if !ok {
				t.Fatalf("ResourceData is %T, expected *cloudflare.Client", resp.ResourceData)
			}
			var out any
			started := time.Now()
			if err := client.Get(ctx, "test", nil, &out); err == nil || ctx.Err() != nil || attempts != tc.wantAttempts {
				t.Fatalf("attempts=%d want=%d error=%v context=%v", attempts, tc.wantAttempts, err, ctx.Err())
			}
			if elapsed := time.Since(started); elapsed < tc.minElapsed {
				t.Fatalf("elapsed %v, want at least %v", elapsed, tc.minElapsed)
			}
		})
	}
}

func TestProviderSchemaClientPolicyAttributes(t *testing.T) {
	attrs := internal.ProviderSchema(context.Background()).Attributes
	for _, name := range []string{"rps", "retries", "min_backoff", "max_backoff"} {
		attr, ok := attrs[name]
		if !ok || !attr.IsOptional() || !strings.Contains(attr.GetMarkdownDescription(), "CLOUDFLARE_V5_"+strings.ToUpper(name)) {
			t.Errorf("provider schema attribute %q missing or not optional with its environment variable", name)
		}
	}
}

func TestProviderClientPolicyUnknownValues(t *testing.T) {
	for _, name := range []string{"rps", "retries", "min_backoff", "max_backoff"} {
		for _, withEnv := range []bool{false, true} {
			t.Run(name+"/environment="+strconv.FormatBool(withEnv), func(t *testing.T) {
				for _, key := range []string{"CLOUDFLARE_V5_RPS", "CLOUDFLARE_V5_RETRIES", "CLOUDFLARE_V5_MIN_BACKOFF", "CLOUDFLARE_V5_MAX_BACKOFF"} {
					unsetEnv(t, key)
				}
				if withEnv {
					t.Setenv("CLOUDFLARE_V5_"+strings.ToUpper(name), "4")
				}
				attrs := map[string]tftypes.Value{name: tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)}
				// These known counterparts would fail against the fallback. The
				// unresolved explicit bound must be diagnosed instead.
				if name == "min_backoff" {
					attrs["max_backoff"] = tftypes.NewValue(tftypes.Number, 0)
				} else if name == "max_backoff" {
					attrs["min_backoff"] = tftypes.NewValue(tftypes.Number, 31)
				}
				ctx := context.Background()
				resp := provider.ConfigureResponse{}
				internal.NewProvider(testProviderVersion)().Configure(ctx, provider.ConfigureRequest{Config: providerConfig(t, ctx, attrs)}, &resp)
				if len(resp.Diagnostics) != 1 || !resp.Diagnostics.HasError() || resp.Diagnostics[0].Summary() != "Unknown client policy configuration" {
					t.Fatalf("expected unknown-value error, got %v", resp.Diagnostics)
				}
				attributeDiag, ok := resp.Diagnostics[0].(diag.DiagnosticWithPath)
				if !ok || !attributeDiag.Path().Equal(path.Root(name)) {
					t.Fatalf("expected diagnostic for %s, got %v", name, resp.Diagnostics)
				}
				if resp.ResourceData != nil || resp.DataSourceData != nil {
					t.Fatal("configured client despite an unknown policy value")
				}
			})
		}
	}
}
