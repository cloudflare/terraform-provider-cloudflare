package clientpolicy

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
)

func TestRetryDelay(t *testing.T) {
	for _, tc := range []struct {
		min, max time.Duration
		attempt  int
		want     time.Duration
	}{
		{min: 2 * time.Second, max: 30 * time.Second, attempt: 0, want: 2 * time.Second},
		{min: 2 * time.Second, max: 30 * time.Second, attempt: 3, want: 16 * time.Second},
		{min: 2 * time.Second, max: 30 * time.Second, attempt: 4, want: 30 * time.Second},
		{min: 0, max: time.Second, attempt: math.MaxInt, want: 0},
		{min: time.Second, max: time.Duration(math.MaxInt64), attempt: math.MaxInt, want: time.Duration(math.MaxInt64)},
	} {
		if got := retryDelay(tc.min, tc.max, tc.attempt); got != tc.want {
			t.Errorf("retryDelay(%v, %v, %d) = %v, want %v", tc.min, tc.max, tc.attempt, got, tc.want)
		}
	}
}

func noJitter(int64) int64 { return 0 }

// Exercise the real SDK, pinning the middleware-per-attempt and retry-header
// contracts. Without a server delay, the configured backoff applies.
func TestSDKBackoffContract(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var attempts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts = append(attempts, r.Header.Get("X-Stainless-Retry-Count"))
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	client := cloudflare.NewClient(option.WithBaseURL(srv.URL), option.WithMaxRetries(2), option.WithMiddleware(newBackoff(5*time.Millisecond, 10*time.Millisecond, noJitter)))
	var out any
	started := time.Now()
	err := client.Get(ctx, "test", nil, &out)
	if err == nil || ctx.Err() != nil {
		t.Fatalf("expected exhausted HTTP retries, got %v (context %v)", err, ctx.Err())
	}
	if !reflect.DeepEqual(attempts, []string{"0", "1", "2"}) {
		t.Fatalf("unexpected attempt headers: %v", attempts)
	}
	if time.Since(started) < 15*time.Millisecond {
		t.Fatal("SDK did not apply the custom retry delays")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// Virtual time exercises the actual SDK sleep without waiting minutes. The Go
// SDK accepts Retry-After-Ms values >= 60 seconds, unlike some other SDKs.
// The response carries no server delay, so the configured backoff applies.
func TestSDKBackoffLongDelays(t *testing.T) {
	for _, delay := range []time.Duration{60 * time.Second, 90 * time.Second} {
		t.Run(delay.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				attempts := 0
				transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
					attempts++
					status := http.StatusOK
					if attempts == 1 {
						status = http.StatusTooManyRequests
					}
					return &http.Response{
						StatusCode: status,
						Header:     http.Header{"Content-Type": {"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`{}`)),
						Request:    req,
					}, nil
				})
				client := cloudflare.NewClient(option.WithHTTPClient(&http.Client{Transport: transport}), option.WithMaxRetries(1), option.WithMiddleware(newBackoff(delay, delay, noJitter)))
				started := time.Now()
				var out any
				if err := client.Get(context.Background(), "test", nil, &out); err != nil {
					t.Fatal(err)
				}
				if elapsed := time.Since(started); elapsed != delay || attempts != 2 {
					t.Fatalf("SDK delay=%v want=%v attempts=%d want=2", elapsed, delay, attempts)
				}
			})
		})
	}
}

func TestSDKBackoffCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	responseReady := make(chan struct{}, 1)
	backoff := Backoff(30*time.Second, 30*time.Second)
	client := cloudflare.NewClient(option.WithBaseURL(srv.URL), option.WithMaxRetries(2), option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		res, err := backoff(req, next)
		select {
		case responseReady <- struct{}{}:
		default:
		}
		return res, err
	}))
	done := make(chan error, 1)
	go func() {
		var out any
		done <- client.Get(ctx, "test", nil, &out)
	}()
	select {
	case <-responseReady:
	case <-ctx.Done():
		t.Fatal("request did not reach the backoff middleware")
	}
	select {
	case err := <-done:
		t.Fatalf("request returned before cancellation during backoff: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || attempts.Load() != 1 {
			t.Fatalf("expected canceled backoff without another attempt, got %v, attempts=%d", err, attempts.Load())
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation did not interrupt configured backoff")
	}
}

func TestSDKBackoffInvalidRetryCountKeepsSDKDelay(t *testing.T) {
	for _, header := range []string{"", "not-a-number", "-1"} {
		t.Run("header="+header, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			var attempts atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempts.Add(1)
				w.WriteHeader(http.StatusTooManyRequests)
			}))
			defer srv.Close()
			backoff := Backoff(30*time.Second, 30*time.Second)
			headerOption := option.WithHeader("X-Stainless-Retry-Count", header)
			if header == "" {
				headerOption = option.WithHeaderDel("X-Stainless-Retry-Count")
			}
			client := cloudflare.NewClient(option.WithBaseURL(srv.URL), option.WithMaxRetries(1), headerOption, option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
				if req.Header.Get("X-Stainless-Retry-Count") != header {
					t.Error("SDK replaced custom retry-count header")
				}
				res, err := backoff(req, next)
				if res != nil && res.Header.Get("Retry-After-Ms") != "" {
					t.Error("adapter set a delay despite an invalid retry-count header")
				}
				return res, err
			}))
			var out any
			err := client.Get(ctx, "test", nil, &out)
			if err == nil || ctx.Err() != nil || attempts.Load() != 2 {
				t.Fatalf("expected the SDK delay and two attempts: err=%v context=%v attempts=%d", err, ctx.Err(), attempts.Load())
			}
		})
	}
}

func TestBackoffPreservesRetryEligibilityAndTransportErrors(t *testing.T) {
	transportErr := errors.New("connection failed")
	for _, tc := range []struct {
		status       int
		header, want string
	}{
		{status: 429, header: "false", want: ""},
		{status: 400, header: "", want: ""},
		{status: 400, header: "true", want: "2000"},
		{status: 408, header: "", want: "2000"},
		{status: 409, header: "", want: "2000"},
		{status: 429, header: "", want: "2000"},
		{status: 500, header: "", want: "2000"},
		{status: 503, header: "", want: "2000"},
	} {
		req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
		req.Header.Set("X-Stainless-Retry-Count", "0")
		res, err := newBackoff(2*time.Second, 30*time.Second, noJitter)(req, func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: tc.status, Header: http.Header{"X-Should-Retry": {tc.header}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		})
		if err != nil || res.Header.Get("Retry-After-Ms") != tc.want || res.Header.Get("x-should-retry") != tc.header {
			t.Fatalf("status %d, retry header %q: response %v, error %v", tc.status, tc.header, res, err)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
	res, err := Backoff(time.Second, time.Second)(req, func(*http.Request) (*http.Response, error) { return nil, transportErr })
	if res != nil || !errors.Is(err, transportErr) {
		t.Fatalf("transport error changed: %v %v", res, err)
	}
}

func TestBackoffKeepsServerRetryDelay(t *testing.T) {
	date := time.Now().Add(time.Minute).UTC().Format(http.TimeFormat)
	pastDate := time.Now().Add(-time.Minute).UTC().Format(http.TimeFormat)
	for _, tc := range []struct {
		name                 string
		header               http.Header
		wantMs, wantRetryAft string
	}{
		{name: "retry-after seconds", header: http.Header{"Retry-After": {"7"}}, wantMs: "", wantRetryAft: "7"},
		{name: "retry-after date", header: http.Header{"Retry-After": {date}}, wantMs: "", wantRetryAft: date},
		{name: "retry-after-ms", header: http.Header{"Retry-After-Ms": {"60000"}}, wantMs: "60000"},
		{name: "unparseable retry-after", header: http.Header{"Retry-After": {"soon"}}, wantMs: "2000", wantRetryAft: "soon"},
		{name: "unparseable retry-after-ms falls back to retry-after", header: http.Header{"Retry-After-Ms": {"x"}, "Retry-After": {"3"}}, wantMs: "x", wantRetryAft: "3"},
		{name: "zero retry-after", header: http.Header{"Retry-After": {"0"}}, wantMs: "2000", wantRetryAft: "0"},
		{name: "negative retry-after-ms", header: http.Header{"Retry-After-Ms": {"-5"}}, wantMs: "2000"},
		{name: "past retry-after date", header: http.Header{"Retry-After": {pastDate}}, wantMs: "2000", wantRetryAft: pastDate},
		{name: "out-of-range retry-after", header: http.Header{"Retry-After": {"1e300"}}, wantMs: "2000", wantRetryAft: "1e300"},
		{name: "out-of-range retry-after-ms", header: http.Header{"Retry-After-Ms": {"1e300"}}, wantMs: "2000"},
		{name: "infinite retry-after", header: http.Header{"Retry-After": {"+Inf"}}, wantMs: "2000", wantRetryAft: "+Inf"},
		{name: "NaN retry-after-ms", header: http.Header{"Retry-After-Ms": {"NaN"}}, wantMs: "2000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
			req.Header.Set("X-Stainless-Retry-Count", "0")
			res, err := newBackoff(2*time.Second, 30*time.Second, noJitter)(req, func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusTooManyRequests, Header: tc.header.Clone(), Body: io.NopCloser(strings.NewReader(""))}, nil
			})
			if err != nil || res.Header.Get("Retry-After-Ms") != tc.wantMs || res.Header.Get("Retry-After") != tc.wantRetryAft {
				t.Fatalf("headers %v, error %v", res.Header, err)
			}
		})
	}
}

func TestBackoffJitter(t *testing.T) {
	for _, tc := range []struct {
		attempt int
		jitter  func(int64) int64
		want    string
	}{
		{attempt: 0, jitter: noJitter, want: "1000"},
		{attempt: 2, jitter: noJitter, want: "4000"},
		{attempt: 2, jitter: func(n int64) int64 { return n - 1 }, want: "3000.000001"},
		{attempt: 10, jitter: func(n int64) int64 { return n / 2 }, want: "26250"},
	} {
		var spread int64
		jitter := func(n int64) int64 { spread = n; return tc.jitter(n) }
		req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
		req.Header.Set("X-Stainless-Retry-Count", strconv.Itoa(tc.attempt))
		res, _ := newBackoff(time.Second, 30*time.Second, jitter)(req, func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		})
		if got := res.Header.Get("Retry-After-Ms"); got != tc.want {
			t.Fatalf("attempt %d: Retry-After-Ms=%s want %s", tc.attempt, got, tc.want)
		}
		if want := int64(retryDelay(time.Second, 30*time.Second, tc.attempt) / 4); spread != want {
			t.Fatalf("attempt %d: jitter spread=%d want %d", tc.attempt, spread, want)
		}
	}
	// Real jitter stays within a quarter of the delay.
	for range 100 {
		req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
		req.Header.Set("X-Stainless-Retry-Count", "0")
		res, _ := Backoff(time.Second, time.Second)(req, func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		})
		ms, err := strconv.ParseFloat(res.Header.Get("Retry-After-Ms"), 64)
		if err != nil || ms <= 750 || ms > 1000 {
			t.Fatalf("jittered delay %v ms outside (750, 1000]: %v", ms, err)
		}
	}
}

// A 429 with Retry-After waits as long as the server asked, even with an
// immediate configured backoff, and the retry succeeds.
func TestSDKHonoursRetryAfter(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	client := cloudflare.NewClient(option.WithBaseURL(srv.URL), option.WithMaxRetries(4), option.WithMiddleware(Backoff(0, 0)))
	var out map[string]any
	started := time.Now()
	if err := client.Get(ctx, "test", nil, &out); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed < time.Second || attempts.Load() != 2 || out["ok"] != true {
		t.Fatalf("elapsed=%v attempts=%d out=%v; want >= 1s, 2 attempts and the success body", elapsed, attempts.Load(), out)
	}
}

// The pinned SDK waits for a server delay of any length, so a long
// Retry-After is honoured in full rather than cut short by max_backoff.
func TestSDKHonoursLongRetryAfter(t *testing.T) {
	for _, header := range []http.Header{{"Retry-After": {"120"}}, {"Retry-After-Ms": {"300000"}}} {
		synctest.Test(t, func(t *testing.T) {
			attempts := 0
			transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				attempts++
				res := &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{}`)), Request: req}
				if attempts == 1 {
					res.StatusCode = http.StatusTooManyRequests
					for k, v := range header {
						res.Header[k] = v
					}
				}
				return res, nil
			})
			client := cloudflare.NewClient(option.WithHTTPClient(&http.Client{Transport: transport}), option.WithMaxRetries(1), option.WithMiddleware(Backoff(time.Second, 30*time.Second)))
			started := time.Now()
			var out any
			if err := client.Get(context.Background(), "test", nil, &out); err != nil {
				t.Fatal(err)
			}
			want := 120 * time.Second
			if header.Get("Retry-After-Ms") != "" {
				want = 300 * time.Second
			}
			if elapsed := time.Since(started); elapsed != want || attempts != 2 {
				t.Fatalf("%v: waited %v over %d attempts, want %v over 2", header, elapsed, attempts, want)
			}
		})
	}
}

// Repeated 5xx responses stop after the configured retries and surface the
// last error.
func TestSDKGivesUpAfterRetries(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"success":false,"errors":[],"messages":[],"result":null}`))
	}))
	defer srv.Close()
	client := cloudflare.NewClient(option.WithBaseURL(srv.URL), option.WithMaxRetries(3), option.WithMiddleware(Backoff(0, 0)))
	var out any
	err := client.Get(ctx, "test", nil, &out)
	var apiErr *cloudflare.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusServiceUnavailable || attempts.Load() != 4 {
		t.Fatalf("err=%v attempts=%d; want a 503 error after 4 attempts", err, attempts.Load())
	}
}

func TestRateLimitSharedAcrossConcurrentRequests(t *testing.T) {
	middleware := RateLimit(20)
	var mu sync.Mutex
	var times []time.Time
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
			_, err := middleware(req, func(*http.Request) (*http.Response, error) {
				mu.Lock()
				defer mu.Unlock()
				times = append(times, time.Now())
				return nil, nil
			})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	// Goroutines can record their times out of order after leaving the limiter.
	slices.SortFunc(times, func(a, b time.Time) int { return a.Compare(b) })
	if len(times) != 4 || times[3].Sub(times[0]) < 130*time.Millisecond {
		t.Fatalf("requests were not paced: %v", times)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "http://example.com", nil).WithContext(ctx)
	_, err := middleware(req, func(*http.Request) (*http.Response, error) { t.Error("sent canceled request"); return nil, nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
