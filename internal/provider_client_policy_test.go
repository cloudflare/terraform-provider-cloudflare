package internal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func nullClientPolicy() CloudflareProviderModel {
	return CloudflareProviderModel{RPS: types.Int64Null(), Retries: types.Int64Null(), MinBackoffSeconds: types.Int64Null(), MaxBackoffSeconds: types.Int64Null()}
}

func clearClientPolicyEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"CLOUDFLARE_V5_RPS", "CLOUDFLARE_V5_RETRIES", "CLOUDFLARE_V5_MIN_BACKOFF", "CLOUDFLARE_V5_MAX_BACKOFF"} {
		// Tests use t.Setenv so restoring an existing environment is automatic.
		t.Setenv(key, "")
		// An empty variable is invalid when present; remove it after saving it.
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestClientPolicyDefaults(t *testing.T) {
	clearClientPolicyEnv(t)
	policy, diags := resolveClientPolicy(nullClientPolicy())
	if diags.HasError() || policy != defaultClientPolicy {
		t.Fatalf("unset policy = %+v, %v; want %+v", policy, diags, defaultClientPolicy)
	}
	if want := (clientPolicy{rps: 4, retries: 4, minBackoff: time.Second, maxBackoff: 30 * time.Second}); defaultClientPolicy != want {
		t.Fatalf("defaultClientPolicy = %+v, want %+v", defaultClientPolicy, want)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(req *http.Request, status int, header http.Header) *http.Response {
	header = header.Clone()
	if header == nil {
		header = http.Header{}
	}
	header.Set("Content-Type", "application/json")
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(`{"success":true,"errors":[],"messages":[],"result":null}`)), Request: req}
}

// Repeated 5xx responses without a server delay retry four times with the
// default 1, 2, 4 and 8 second backoff, less up to a quarter as jitter.
func TestClientPolicyDefaultRetriesGiveUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		attempts := 0
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			attempts++
			return jsonResponse(req, http.StatusServiceUnavailable, nil), nil
		})
		client := cloudflare.NewClient(append(defaultClientPolicy.options(), option.WithBaseURL("http://api.test"), option.WithHTTPClient(&http.Client{Transport: transport}))...)
		started := time.Now()
		var out any
		err := client.Get(context.Background(), "test", nil, &out)
		elapsed := time.Since(started)
		var apiErr *cloudflare.Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusServiceUnavailable || attempts != 5 {
			t.Fatalf("err=%v attempts=%d; want a 503 after 5 attempts", err, attempts)
		}
		if elapsed <= 11250*time.Millisecond || elapsed > 15*time.Second {
			t.Fatalf("total backoff %v outside (11.25s, 15s]", elapsed)
		}
	})
}

// The default limiter spaces concurrent requests 250ms apart with a burst of
// one, so nine requests span exactly two seconds.
func TestClientPolicyDefaultLimiterSpacesRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var sent []time.Duration
		started := time.Now()
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			sent = append(sent, time.Since(started))
			mu.Unlock()
			return jsonResponse(req, http.StatusOK, nil), nil
		})
		client := cloudflare.NewClient(append(defaultClientPolicy.options(), option.WithBaseURL("http://api.test"), option.WithHTTPClient(&http.Client{Transport: transport}))...)
		var wg sync.WaitGroup
		for range 9 {
			wg.Go(func() {
				var out any
				if err := client.Get(context.Background(), "test", nil, &out); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		slices.Sort(sent)
		for i, at := range sent {
			if want := time.Duration(i) * 250 * time.Millisecond; at != want {
				t.Fatalf("request %d sent at %v, want %v (all: %v)", i, at, want, sent)
			}
		}
	})
}

// rps = 0 turns pacing off.
func TestClientPolicyZeroRPSDisablesPacing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		count := 0
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			count++
			return jsonResponse(req, http.StatusOK, nil), nil
		})
		policy := defaultClientPolicy
		policy.rps = 0
		client := cloudflare.NewClient(append(policy.options(), option.WithBaseURL("http://api.test"), option.WithHTTPClient(&http.Client{Transport: transport}))...)
		started := time.Now()
		for range 20 {
			var out any
			if err := client.Get(context.Background(), "test", nil, &out); err != nil {
				t.Fatal(err)
			}
		}
		if elapsed := time.Since(started); elapsed != 0 || count != 20 {
			t.Fatalf("20 unpaced requests took %v (%d sent), want 0", elapsed, count)
		}
	})
}

func TestClientPolicyOverrides(t *testing.T) {
	clearClientPolicyEnv(t)
	t.Setenv("CLOUDFLARE_V5_RPS", "10")
	t.Setenv("CLOUDFLARE_V5_MAX_BACKOFF", "60")
	data := nullClientPolicy()
	data.Retries = types.Int64Value(7)
	data.MinBackoffSeconds = types.Int64Value(2)
	data.MaxBackoffSeconds = types.Int64Value(9)
	policy, diags := resolveClientPolicy(data)
	want := clientPolicy{rps: 10, retries: 7, minBackoff: 2 * time.Second, maxBackoff: 9 * time.Second}
	if diags.HasError() || policy != want {
		t.Fatalf("policy = %+v, %v; want %+v", policy, diags, want)
	}
	data = nullClientPolicy()
	data.RPS = types.Int64Value(0)
	data.Retries = types.Int64Value(0)
	policy, diags = resolveClientPolicy(data)
	want = clientPolicy{rps: 0, retries: 0, minBackoff: time.Second, maxBackoff: 60 * time.Second}
	if diags.HasError() || policy != want {
		t.Fatalf("zero overrides: policy = %+v, %v; want %+v", policy, diags, want)
	}
}

func TestClientPolicyValidationAndPrecedence(t *testing.T) {
	clearClientPolicyEnv(t)
	for _, tc := range []struct {
		name, env string
		value     types.Int64
		bad       bool
	}{
		{name: "retries", env: "10", value: types.Int64Null()},
		{name: "retries", env: "bad", value: types.Int64Value(0)},
		{name: "retries", value: types.Int64Value(35)},
		{name: "retries", value: types.Int64Value(36), bad: true},
		{name: "retries", value: types.Int64Value(-1), bad: true},
		{name: "retries", env: "bad", value: types.Int64Null(), bad: true},
		{name: "rps", env: "0", value: types.Int64Null()},
		{name: "rps", env: "-1", value: types.Int64Null(), bad: true},
		{name: "rps", value: types.Int64Value(-1), bad: true},
		{name: "rps", env: "4", value: types.Int64Unknown(), bad: true},
		{name: "min_backoff", env: "31", value: types.Int64Null(), bad: true},
		{name: "max_backoff", env: "0", value: types.Int64Null(), bad: true},
		{name: "max_backoff", env: strconv.FormatInt(math.MaxInt64, 10), value: types.Int64Null(), bad: true},
	} {
		t.Run(fmt.Sprintf("%s/%s/%s", tc.name, tc.env, tc.value.String()), func(t *testing.T) {
			data := nullClientPolicy()
			key := "CLOUDFLARE_V5_RETRIES"
			switch tc.name {
			case "rps":
				data.RPS = tc.value
				key = "CLOUDFLARE_V5_RPS"
			case "retries":
				data.Retries = tc.value
			case "min_backoff":
				data.MinBackoffSeconds = tc.value
				key = "CLOUDFLARE_V5_MIN_BACKOFF"
			case "max_backoff":
				data.MaxBackoffSeconds = tc.value
				key = "CLOUDFLARE_V5_MAX_BACKOFF"
			}
			if tc.env != "" {
				t.Setenv(key, tc.env)
			}
			_, diags := providerClientOptions(data)
			if diags.HasError() != tc.bad {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
		})
	}
}

func TestClientPolicyFallbackDiagnostics(t *testing.T) {
	clearClientPolicyEnv(t)
	for _, tc := range []struct {
		data CloudflareProviderModel
		want string
	}{
		{data: CloudflareProviderModel{MaxBackoffSeconds: types.Int64Value(0)}, want: "also set min_backoff = 0"},
		{data: CloudflareProviderModel{MinBackoffSeconds: types.Int64Value(31)}, want: "omitted max_backoff defaults to 30"},
	} {
		_, diags := providerClientOptions(tc.data)
		if len(diags) != 1 || !strings.Contains(diags[0].Detail(), tc.want) {
			t.Fatalf("expected actionable fallback diagnostic containing %q, got %v", tc.want, diags)
		}
	}
}

func TestClientPolicyIgnoresLegacyEnvironment(t *testing.T) {
	clearClientPolicyEnv(t)
	for _, value := range []string{"4", "", "invalid"} {
		t.Run("legacy="+value, func(t *testing.T) {
			for _, key := range []string{"CLOUDFLARE_RPS", "CLOUDFLARE_RETRIES", "CLOUDFLARE_MIN_BACKOFF", "CLOUDFLARE_MAX_BACKOFF"} {
				t.Setenv(key, value)
			}
			policy, diags := resolveClientPolicy(nullClientPolicy())
			if diags.HasError() || policy != defaultClientPolicy {
				t.Fatalf("legacy environment changed v5 defaults: policy=%+v diagnostics=%v", policy, diags)
			}
			t.Setenv("CLOUDFLARE_V5_RETRIES", "0")
			policy, diags = resolveClientPolicy(nullClientPolicy())
			if want := (clientPolicy{rps: 4, retries: 0, minBackoff: time.Second, maxBackoff: 30 * time.Second}); diags.HasError() || policy != want {
				t.Fatalf("legacy environment interfered with v5 setting: policy=%+v diagnostics=%v", policy, diags)
			}
		})
	}
}
