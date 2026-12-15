// This file is intentionally NOT code-generated.

package internal

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/clientpolicy"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// clientPolicy is the resolved request policy for one provider instance.
type clientPolicy struct {
	// rps is the shared request rate. Zero disables pacing.
	rps        int64
	retries    int64
	minBackoff time.Duration
	maxBackoff time.Duration
}

// defaultClientPolicy applies when neither configuration nor the environment
// sets a value. 4 requests per second with a burst of one matches the API's
// budget of 1200 requests per 5 minutes per user, and these are the defaults
// of the v4 provider.
var defaultClientPolicy = clientPolicy{
	rps:        4,
	retries:    4,
	minBackoff: 1 * time.Second,
	maxBackoff: 30 * time.Second,
}

func clientPolicyAttribute(name string) schema.Int64Attribute {
	descriptions := map[string]string{
		"rps":         "Requests per second, shared by every resource, data source and retry in this provider instance, with a burst of one. Defaults to 4, which matches the API limit of 1200 requests per 5 minutes per user. Set to 0 to turn pacing off.",
		"retries":     "Maximum retries after the initial attempt (0 through 35) for connection errors and 408, 409, 429 and 5xx responses. Defaults to 4. Set to 0 to turn retries off. The upper bound prevents duration overflow in the current SDK's connection-error backoff.",
		"min_backoff": "Initial retry delay in whole seconds. Defaults to 1. The delay doubles on each retry up to max_backoff, less up to a quarter of it as jitter. A `Retry-After` or `Retry-After-Ms` header from the API takes precedence. Set both min_backoff and max_backoff to 0 for immediate retries.",
		"max_backoff": "Maximum retry delay in whole seconds. Defaults to 30. Must be at least min_backoff. A `Retry-After` or `Retry-After-Ms` header from the API takes precedence and is not capped.",
	}
	minimum, maximum := clientPolicyBounds(name)
	return schema.Int64Attribute{
		Optional:            true,
		MarkdownDescription: descriptions[name] + fmt.Sprintf(" Alternatively, can be configured using the `CLOUDFLARE_V5_%s` environment variable. Explicit configuration takes precedence. Legacy v4 request-policy environment variables are ignored.", strings.ToUpper(name)),
		Validators:          []validator.Int64{int64validator.Between(minimum, maximum)},
	}
}

func clientPolicyBounds(name string) (int64, int64) {
	switch name {
	case "rps":
		return 0, math.MaxInt64
	case "retries":
		// Revisit this SDK-specific ceiling when upgrading to an SDK that fixes
		// the overflow; it is not a permanent provider or API restriction.
		// The SDK converts 0.5s * 2^retryCount to time.Duration before the
		// 8s cap. Count 35 overflows; 35 retries only sleeps for counts 0..34.
		// Transport-error backoff cannot be overridden by response middleware.
		return 0, 35
	default:
		return 0, math.MaxInt64 / int64(time.Second)
	}
}

// providerClientOptions resolves the request policy and returns the SDK
// options that apply it.
func providerClientOptions(data CloudflareProviderModel) ([]option.RequestOption, diag.Diagnostics) {
	policy, diagnostics := resolveClientPolicy(data)
	if diagnostics.HasError() {
		return nil, diagnostics
	}
	return policy.options(), diagnostics
}

// resolveClientPolicy reads each setting from configuration, then from its
// CLOUDFLARE_V5_* variable, then from defaultClientPolicy.
func resolveClientPolicy(data CloudflareProviderModel) (clientPolicy, diag.Diagnostics) {
	var diagnostics diag.Diagnostics
	values := make(map[string]*int64)
	for _, setting := range []struct {
		name  string
		value types.Int64
	}{
		{name: "rps", value: data.RPS},
		{name: "retries", value: data.Retries},
		{name: "min_backoff", value: data.MinBackoffSeconds},
		{name: "max_backoff", value: data.MaxBackoffSeconds},
	} {
		var value int64
		if setting.value.IsUnknown() {
			diagnostics.AddAttributeError(path.Root(setting.name), "Unknown client policy configuration", fmt.Sprintf("%s must be known before the provider can configure its client. Use a value available during provider configuration; environment variables and defaults cannot replace an explicitly configured unknown value.", setting.name))
			continue
		}
		if !setting.value.IsNull() {
			value = setting.value.ValueInt64()
		} else if raw, ok := os.LookupEnv("CLOUDFLARE_V5_" + strings.ToUpper(setting.name)); ok {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				diagnostics.AddError("Invalid client policy configuration", fmt.Sprintf("%s environment variable must be a whole number: %s", setting.name, err))
				continue
			}
			value = parsed
		} else {
			continue
		}
		minimum, maximum := clientPolicyBounds(setting.name)
		if value < minimum || value > maximum {
			diagnostics.AddError("Invalid client policy configuration", fmt.Sprintf("%s must be between %d and %d.", setting.name, minimum, maximum))
			continue
		}
		values[setting.name] = &value
	}
	if diagnostics.HasError() {
		return clientPolicy{}, diagnostics
	}
	policy := defaultClientPolicy
	if value := values["rps"]; value != nil {
		policy.rps = *value
	}
	if value := values["retries"]; value != nil {
		policy.retries = *value
	}
	if value := values["min_backoff"]; value != nil {
		policy.minBackoff = time.Duration(*value) * time.Second
	}
	if value := values["max_backoff"]; value != nil {
		policy.maxBackoff = time.Duration(*value) * time.Second
	}
	if policy.minBackoff > policy.maxBackoff {
		attribute := "max_backoff"
		detail := fmt.Sprintf("min_backoff (%d seconds) must be less than or equal to max_backoff (%d seconds).", int64(policy.minBackoff/time.Second), int64(policy.maxBackoff/time.Second))
		if values["min_backoff"] == nil {
			detail += fmt.Sprintf(" The omitted min_backoff defaults to %d second. To configure immediate retries with max_backoff = 0, also set min_backoff = 0.", int64(defaultClientPolicy.minBackoff/time.Second))
		} else if values["max_backoff"] == nil {
			attribute = "min_backoff"
			detail += fmt.Sprintf(" The omitted max_backoff defaults to %d seconds. Set max_backoff to at least min_backoff when using a larger minimum.", int64(defaultClientPolicy.maxBackoff/time.Second))
		}
		diagnostics.AddAttributeError(path.Root(attribute), "Invalid client policy configuration", detail)
		return clientPolicy{}, diagnostics
	}
	return policy, diagnostics
}

// options returns the SDK options for the policy. The rate limiter is created
// here, so each call yields an independent limiter.
func (p clientPolicy) options() []option.RequestOption {
	opts := []option.RequestOption{option.WithMaxRetries(int(p.retries))}
	if p.rps > 0 {
		opts = append(opts, option.WithMiddleware(clientpolicy.RateLimit(p.rps)))
	}
	return append(opts, option.WithMiddleware(clientpolicy.Backoff(p.minBackoff, p.maxBackoff)))
}
