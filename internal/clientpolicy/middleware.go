// This file is intentionally NOT code-generated.

// Package clientpolicy provides request pacing and response retry delays for
// the provider's API client. Retry eligibility, body replay, cancellation, and
// retry counts remain SDK-owned.
package clientpolicy

import (
	"math"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"golang.org/x/time/rate"
)

// RateLimit creates one limiter, with a burst of one, shared by every request
// and retry attempt made through a provider client. Callers disable pacing by
// not installing the middleware.
func RateLimit(rps int64) option.Middleware {
	limiter := rate.NewLimiter(rate.Limit(rps), 1)
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if err := limiter.Wait(req.Context()); err != nil {
			return nil, err
		}
		return next(req)
	}
}

// Backoff sets the SDK's retry delay for retryable HTTP responses that carry
// no usable server delay. The delay is min(maxDelay, minDelay*2^attempt) less
// up to a quarter of it as jitter. A positive Retry-After-Ms or Retry-After
// from the server is left in place, so the SDK waits as the server asked. A
// transport failure without a response keeps the SDK's own backoff.
func Backoff(minDelay, maxDelay time.Duration) option.Middleware {
	return newBackoff(minDelay, maxDelay, rand.Int64N)
}

// newBackoff takes the jitter source so tests can pin delays. jitter(n)
// returns a value in [0, n).
func newBackoff(minDelay, maxDelay time.Duration, jitter func(int64) int64) option.Middleware {
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		res, err := next(req)
		if res == nil || !retryableResponse(res) {
			return res, err
		}
		// The SDK waits for any server delay, however long, and retries at
		// once on a zero, negative or past one. Those give no real guidance,
		// so they get the configured backoff instead.
		if delay, ok := serverRetryDelay(res.Header); ok && delay > 0 {
			return res, err
		}
		// The SDK numbers each attempt in this header. Custom headers can
		// suppress or replace it, so keep the SDK's delay rather than guess.
		attempt, parseErr := strconv.Atoi(req.Header.Get("X-Stainless-Retry-Count"))
		if parseErr != nil || attempt < 0 {
			return res, err
		}
		delay := retryDelay(minDelay, maxDelay, attempt)
		if spread := int64(delay / 4); spread > 0 {
			delay -= time.Duration(jitter(spread))
		}
		if res.Header == nil {
			res.Header = make(http.Header)
		}
		res.Header.Set("Retry-After-Ms", strconv.FormatFloat(float64(delay)/float64(time.Millisecond), 'f', -1, 64))
		return res, err
	}
}

// retryableResponse mirrors the SDK's status-based retry eligibility.
func retryableResponse(res *http.Response) bool {
	switch res.Header.Get("x-should-retry") {
	case "true":
		return true
	case "false":
		return false
	}
	return res.StatusCode == http.StatusRequestTimeout ||
		res.StatusCode == http.StatusConflict ||
		res.StatusCode == http.StatusTooManyRequests ||
		res.StatusCode >= http.StatusInternalServerError
}

// serverRetryDelay reports a delay the SDK would accept from the response
// headers: Retry-After-Ms in milliseconds, then Retry-After in seconds or as
// an HTTP date.
func serverRetryDelay(header http.Header) (time.Duration, bool) {
	if v := header.Get("Retry-After-Ms"); v != "" {
		if ms, err := strconv.ParseFloat(v, 64); err == nil {
			return floatDuration(ms, time.Millisecond), true
		}
	}
	if v := header.Get("Retry-After"); v != "" {
		if seconds, err := strconv.ParseFloat(v, 64); err == nil {
			return floatDuration(seconds, time.Second), true
		}
		if at, err := time.Parse(time.RFC1123, v); err == nil {
			return time.Until(at), true
		}
	}
	return 0, false
}

// floatDuration converts a header value to a duration. Go leaves the result
// of converting NaN, an infinity or an out-of-range float to an integer up to
// the platform: amd64 gives a negative duration and arm64 saturates. Those
// values report zero instead, so they get the configured backoff everywhere.
func floatDuration(value float64, unit time.Duration) time.Duration {
	d := value * float64(unit)
	if math.IsNaN(d) || d >= math.MaxInt64 || d <= math.MinInt64 {
		return 0
	}
	return time.Duration(d)
}

func retryDelay(minDelay, maxDelay time.Duration, attempt int) time.Duration {
	if minDelay == 0 {
		return 0
	}
	delay := minDelay
	for i := 0; i < attempt && delay < maxDelay; i++ {
		if delay > maxDelay/2 {
			return maxDelay
		}
		delay *= 2
	}
	return min(delay, maxDelay)
}
