package sdkv2provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	cloudflare "github.com/cloudflare/cloudflare-go"
)

const testZoneSettingsZoneID = "023e105f4ecef8ad9ca31a8372d0c353"

// fakeZoneSettingsAPI records every request and answers the per-setting endpoint. Any request to
// the Zone Settings Batch endpoint fails the test.
type fakeZoneSettingsAPI struct {
	t        *testing.T
	mu       sync.Mutex
	requests []string
}

func (f *fakeZoneSettingsAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	f.mu.Unlock()

	prefix := "/zones/" + testZoneSettingsZoneID + "/settings/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		f.t.Errorf("unexpected request %s %s (Zone Settings Batch or other endpoint)", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, prefix)
	value := interface{}("on")
	if r.Method == http.MethodPatch {
		var body struct {
			Value interface{} `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.t.Errorf("decoding PATCH body for %s: %s", id, err)
		}
		value = body.Value
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"errors":   []interface{}{},
		"messages": []interface{}{},
		"result":   map[string]interface{}{"id": id, "value": value, "editable": id != "nel"},
	})
}

func newFakeZoneSettingsClient(t *testing.T) (*cloudflare.API, *fakeZoneSettingsAPI) {
	t.Helper()
	fake := &fakeZoneSettingsAPI{t: t}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	client, err := cloudflare.NewWithAPIToken("test-token", cloudflare.BaseURL(srv.URL), cloudflare.UsingRateLimit(1000))
	if err != nil {
		t.Fatal(err)
	}
	return client, fake
}

func TestGetZoneSettingsUsesPerSettingEndpoint(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)

	got, err := getZoneSettings(context.Background(), client, testZoneSettingsZoneID, []string{"brotli", "universal_ssl", "zero_rtt", "nel"})
	if err != nil {
		t.Fatal(err)
	}

	wantRequests := []string{
		"GET /zones/" + testZoneSettingsZoneID + "/settings/brotli",
		"GET /zones/" + testZoneSettingsZoneID + "/settings/0rtt",
		"GET /zones/" + testZoneSettingsZoneID + "/settings/nel",
	}
	if !reflect.DeepEqual(fake.requests, wantRequests) {
		t.Errorf("requests = %v, want %v", fake.requests, wantRequests)
	}

	var ids []string
	for _, s := range got.Result {
		ids = append(ids, s.ID)
	}
	if want := []string{"brotli", "0rtt", "nel"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("result IDs = %v, want %v", ids, want)
	}
	if ro := flattenReadOnlyZoneSettings(context.Background(), got.Result); !reflect.DeepEqual(ro, []string{"nel"}) {
		t.Errorf("read-only = %v, want [nel]", ro)
	}
}

func TestGetZoneSettingsAllKeysAvoidsBatchEndpoint(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)

	keys := sortedZoneSettingKeys()
	got, err := getZoneSettings(context.Background(), client, testZoneSettingsZoneID, keys)
	if err != nil {
		t.Fatal(err)
	}
	// universal_ssl has its own endpoint, so it's the one key not fetched here.
	if len(got.Result) != len(keys)-1 || len(fake.requests) != len(keys)-1 {
		t.Errorf("got %d settings from %d requests, want %d", len(got.Result), len(fake.requests), len(keys)-1)
	}
}

func TestUpdateSingleZoneSettingsPatchesEachInOrder(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)

	err := updateSingleZoneSettings(context.Background(), []cloudflare.ZoneSetting{
		{ID: "polish", Value: "lossless"},
		{ID: "webp", Value: "on"},
		{ID: "0rtt", Value: "on"},
	}, client, testZoneSettingsZoneID)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"PATCH /zones/" + testZoneSettingsZoneID + "/settings/polish",
		"PATCH /zones/" + testZoneSettingsZoneID + "/settings/webp",
		"PATCH /zones/" + testZoneSettingsZoneID + "/settings/0rtt",
	}
	if !reflect.DeepEqual(fake.requests, want) {
		t.Errorf("requests = %v, want %v", fake.requests, want)
	}
}

// Per-setting writes run in sorted key order, so settings that depend on another must sort after it.
func TestSortedZoneSettingKeysOrdersDependentSettings(t *testing.T) {
	index := map[string]int{}
	for i, k := range sortedZoneSettingKeys() {
		index[k] = i
	}
	pairs := []struct{ first, then, why string }{
		{"polish", "webp", "webp is only sent when polish is on"},
		// Writing tls_1_3 also resets the 0-RTT flag, so 0rtt has to land after it.
		{"tls_1_3", "zero_rtt", "tls_1_3 overwrites 0-RTT"},
	}
	for _, p := range pairs {
		a, okA := index[p.first]
		b, okB := index[p.then]
		if !okA || !okB || a > b {
			t.Errorf("%s at %d, %s at %d: %s, so %s must come first", p.first, a, p.then, b, p.why, p.first)
		}
	}
}

func TestMergeReadOnlyZoneSettings(t *testing.T) {
	tests := map[string]struct {
		previous, fetchedKeys, fetchedReadOnly, want []string
	}{
		"keeps unfetched entries": {
			previous:        []string{"nel", "polish", "http2"},
			fetchedKeys:     []string{"polish"},
			fetchedReadOnly: []string{},
			want:            []string{"nel", "http2"},
		},
		"refreshes fetched entries": {
			previous:        []string{"nel"},
			fetchedKeys:     []string{"nel", "image_resizing"},
			fetchedReadOnly: []string{"image_resizing"},
			want:            []string{"image_resizing"},
		},
		"maps 0rtt to zero_rtt": {
			previous:        []string{"0rtt"},
			fetchedKeys:     []string{"zero_rtt"},
			fetchedReadOnly: []string{"0rtt"},
			want:            []string{"0rtt"},
		},
		"empty state": {
			previous:        nil,
			fetchedKeys:     []string{"brotli"},
			fetchedReadOnly: []string{},
			want:            []string{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mergeReadOnlyZoneSettings(tc.previous, tc.fetchedKeys, tc.fetchedReadOnly); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("merge = %v, want %v", got, tc.want)
			}
		})
	}
}
