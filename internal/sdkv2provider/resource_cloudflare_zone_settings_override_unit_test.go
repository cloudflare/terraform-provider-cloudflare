package sdkv2provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	cloudflare "github.com/cloudflare/cloudflare-go"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const testZoneSettingsZoneID = "023e105f4ecef8ad9ca31a8372d0c353"

// fakeZoneSettingsAPI records every request and answers the per-setting endpoint. Any request to
// the Zone Settings Batch endpoint fails the test.
type fakeZoneSettingsAPI struct {
	t        *testing.T
	mu       sync.Mutex
	requests []string
	// forbidden settings answer with a 403, like a setting the token can't read or write.
	forbidden map[string]bool
	// unavailable settings answer GET with a 503, like a transient failure.
	unavailable map[string]bool
	// requires maps a setting to one that must be written first, or its PATCH answers 400.
	requires map[string]string
	written  map[string]bool
	// values overrides the "on" that GET returns for a setting.
	values map[string]interface{}
}

func (f *fakeZoneSettingsAPI) fail(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  false,
		"errors":   []interface{}{map[string]interface{}{"code": 1000, "message": "rejected"}},
		"messages": []interface{}{},
		"result":   nil,
	})
}

func (f *fakeZoneSettingsAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	f.mu.Unlock()

	if r.Method == http.MethodGet && r.URL.Path == "/zones/"+testZoneSettingsZoneID {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"result":  map[string]interface{}{"id": testZoneSettingsZoneID, "status": "active", "type": "full"},
		})
		return
	}

	prefix := "/zones/" + testZoneSettingsZoneID + "/settings/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		f.t.Errorf("unexpected request %s %s (Zone Settings Batch or other endpoint)", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, prefix)
	if r.Method == http.MethodGet && f.unavailable[id] {
		f.fail(w, http.StatusServiceUnavailable)
		return
	}
	if f.forbidden[id] {
		f.fail(w, http.StatusForbidden)
		return
	}
	if r.Method == http.MethodPatch {
		f.mu.Lock()
		dep, ok := f.requires[id]
		blocked := ok && !f.written[dep]
		if !blocked {
			if f.written == nil {
				f.written = map[string]bool{}
			}
			f.written[id] = true
		}
		f.mu.Unlock()
		if blocked {
			f.fail(w, http.StatusBadRequest)
			return
		}
	}
	value := interface{}("on")
	if v, ok := f.values[id]; ok {
		value = v
	}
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

	got, err := getZoneSettings(context.Background(), client, testZoneSettingsZoneID, []string{"brotli", "universal_ssl", "zero_rtt", "nel"}, nil)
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
	got, err := getZoneSettings(context.Background(), client, testZoneSettingsZoneID, keys, keys)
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

func TestGetZoneSettingsSkipsUnreadableUnconfiguredSettings(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)
	fake.forbidden = map[string]bool{"mobile_redirect": true}

	got, err := getZoneSettings(context.Background(), client, testZoneSettingsZoneID, []string{"brotli", "mobile_redirect"}, []string{"brotli"})
	if err != nil {
		t.Fatalf("an unconfigured setting failed the read: %s", err)
	}
	if len(got.Result) != 1 || got.Result[0].ID != "brotli" {
		t.Errorf("got %v, want only brotli", got.Result)
	}

	if _, err := getZoneSettings(context.Background(), client, testZoneSettingsZoneID, []string{"mobile_redirect"}, []string{"mobile_redirect"}); err == nil {
		t.Error("a configured setting that can't be read should fail the read")
	}
}

func TestUpdateSingleZoneSettingsRetriesDependentSettings(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)
	// min_tls_version sorts before tls_1_3 but can't be 1.3 until tls_1_3 is on.
	fake.requires = map[string]string{"min_tls_version": "tls_1_3"}

	err := updateSingleZoneSettings(context.Background(), []cloudflare.ZoneSetting{
		{ID: "min_tls_version", Value: "1.3"},
		{ID: "tls_1_3", Value: "on"},
	}, client, testZoneSettingsZoneID)
	if err != nil {
		t.Fatal(err)
	}

	p := "PATCH /zones/" + testZoneSettingsZoneID + "/settings/"
	want := []string{p + "min_tls_version", p + "tls_1_3", p + "min_tls_version"}
	if !reflect.DeepEqual(fake.requests, want) {
		t.Errorf("requests = %v, want %v", fake.requests, want)
	}
}

func TestUpdateSingleZoneSettingsStopsWhenNothingProgresses(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)
	fake.requires = map[string]string{"min_tls_version": "never_written"}

	err := updateSingleZoneSettings(context.Background(), []cloudflare.ZoneSetting{
		{ID: "brotli", Value: "on"},
		{ID: "min_tls_version", Value: "1.3"},
	}, client, testZoneSettingsZoneID)
	if err == nil || !strings.Contains(err.Error(), "min_tls_version") {
		t.Fatalf("err = %v, want an error naming min_tls_version", err)
	}
	// One pass for both, one retry for the failure, then stop.
	if len(fake.requests) != 3 {
		t.Errorf("made %d requests, want 3: %v", len(fake.requests), fake.requests)
	}
}

func TestGetZoneSettingsFailsOnTransientErrorForUnconfiguredSettings(t *testing.T) {
	fake := &fakeZoneSettingsAPI{t: t, unavailable: map[string]bool{"mobile_redirect": true}}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	// No retries, so the 503 comes straight back instead of after cloudflare-go's backoff.
	client, err := cloudflare.NewWithAPIToken("test-token", cloudflare.BaseURL(srv.URL), cloudflare.UsingRateLimit(1000), cloudflare.UsingRetryPolicy(0, 0, 0))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := getZoneSettings(context.Background(), client, testZoneSettingsZoneID, []string{"brotli", "mobile_redirect"}, []string{"brotli"}); err == nil {
		t.Error("a 503 on an unconfigured setting should fail the read, not leave a gap in initial_settings")
	}
}

func TestUpdateSingleZoneSettingsDoesNotRetryForbiddenAndReportsEveryFailure(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)
	fake.forbidden = map[string]bool{"brotli": true}
	fake.requires = map[string]string{"min_tls_version": "never_written"}

	err := updateSingleZoneSettings(context.Background(), []cloudflare.ZoneSetting{
		{ID: "brotli", Value: "on"},
		{ID: "min_tls_version", Value: "1.3"},
		{ID: "polish", Value: "lossless"},
	}, client, testZoneSettingsZoneID)
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{`"brotli"`, `"min_tls_version"`, "2 of 3", "the other 1 were applied"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q doesn't mention %s", err, want)
		}
	}

	p := "PATCH /zones/" + testZoneSettingsZoneID + "/settings/"
	// brotli's 403 isn't retried; min_tls_version's 400 is, once.
	want := []string{p + "brotli", p + "min_tls_version", p + "polish", p + "min_tls_version"}
	if !reflect.DeepEqual(fake.requests, want) {
		t.Errorf("requests = %v, want %v", fake.requests, want)
	}
}

func TestWithReadOnlyZoneSettingKeys(t *testing.T) {
	got := withReadOnlyZoneSettingKeys([]string{"tls_1_3", "brotli"}, []string{"0rtt", "brotli", "not_in_schema"})
	want := []string{"brotli", "tls_1_3", "zero_rtt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestExpandOverriddenZoneSettingsRewritesZeroRTTWhenTLS13Changes(t *testing.T) {
	ids := func(settings []cloudflare.ZoneSetting) []string {
		out := make([]string, 0, len(settings))
		for _, s := range settings {
			out = append(out, s.ID)
		}
		return out
	}
	for name, tc := range map[string]struct {
		tls13, zeroRTT string
		want           []string
	}{
		"tls_1_3 changed":               {tls13: "on", zeroRTT: "on", want: []string{"tls_1_3", "0rtt"}},
		"tls_1_3 unchanged":             {tls13: "off", zeroRTT: "on", want: []string{}},
		"zero_rtt in state, not config": {tls13: "on", want: []string{"tls_1_3"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := resourceCloudflareZoneSettingsOverride()
			ty := r.CoreConfigSchema().ImpliedType()
			settings := map[string]cty.Value{"tls_1_3": cty.StringVal(tc.tls13)}
			raw := map[string]interface{}{"tls_1_3": tc.tls13}
			if tc.zeroRTT != "" {
				settings["zero_rtt"] = cty.StringVal(tc.zeroRTT)
				raw["zero_rtt"] = tc.zeroRTT
			}
			state := &terraform.InstanceState{ID: testZoneSettingsZoneID, Attributes: map[string]string{
				"id":                  testZoneSettingsZoneID,
				"zone_id":             testZoneSettingsZoneID,
				"settings.#":          "1",
				"settings.0.tls_1_3":  "off",
				"settings.0.zero_rtt": "on",
			}}
			cfg := terraform.NewResourceConfigRaw(map[string]interface{}{
				"zone_id":  testZoneSettingsZoneID,
				"settings": []interface{}{raw},
			})
			diff, err := r.Diff(context.Background(), state, cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil {
				diff = &terraform.InstanceDiff{}
			}
			diff.RawConfig = objectWith(ty, map[string]cty.Value{
				"zone_id":  cty.StringVal(testZoneSettingsZoneID),
				"settings": cty.ListVal([]cty.Value{objectWith(ty.AttributeType("settings").ElementType(), settings)}),
			})
			d, err := schema.InternalMap(r.Schema).Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}
			got, err := expandOverriddenZoneSettings(d, "settings", nil)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(ids(got), tc.want) {
				t.Errorf("wrote %v, want %v", ids(got), tc.want)
			}
		})
	}
}

// objectWith builds a value of an object type with the given attributes, and null (or, for lists
// and sets, empty, the way Terraform sends an absent block) for the rest.
func objectWith(ty cty.Type, vals map[string]cty.Value) cty.Value {
	attrs := make(map[string]cty.Value, len(ty.AttributeTypes()))
	for name, at := range ty.AttributeTypes() {
		switch {
		case vals[name] != cty.NilVal:
			attrs[name] = vals[name]
		case at.IsListType():
			attrs[name] = cty.ListValEmpty(at.ElementType())
		case at.IsSetType():
			attrs[name] = cty.SetValEmpty(at.ElementType())
		default:
			attrs[name] = cty.NullVal(at)
		}
	}
	return cty.ObjectVal(attrs)
}

func TestConfiguredZoneSettingKeysFromConfig(t *testing.T) {
	r := resourceCloudflareZoneSettingsOverride()
	ty := r.CoreConfigSchema().ImpliedType()
	settingsTy := ty.AttributeType("settings").ElementType()

	state := &terraform.InstanceState{ID: testZoneSettingsZoneID, Attributes: map[string]string{"id": testZoneSettingsZoneID, "zone_id": testZoneSettingsZoneID}}
	diff := &terraform.InstanceDiff{RawConfig: objectWith(ty, map[string]cty.Value{
		"zone_id": cty.StringVal(testZoneSettingsZoneID),
		"settings": cty.ListVal([]cty.Value{objectWith(settingsTy, map[string]cty.Value{
			"tls_1_3":  cty.StringVal("on"),
			"zero_rtt": cty.StringVal("on"),
		})}),
	})}
	d, err := schema.InternalMap(r.Schema).Data(state, diff)
	if err != nil {
		t.Fatal(err)
	}
	keys, ok := configuredZoneSettingKeysFromConfig(d)
	if !ok || !reflect.DeepEqual(keys, []string{"tls_1_3", "zero_rtt"}) {
		t.Errorf("got %v, %v; want [tls_1_3 zero_rtt], true (absent blocks like security_header don't count)", keys, ok)
	}

	if _, ok := configuredZoneSettingKeysFromConfig(r.Data(state)); ok {
		t.Error("without a configuration (Read), ok should be false")
	}
}

// zoneSettingsState builds resource data from state alone, the way Read and Delete see it.
func zoneSettingsState(configured []string, settings, initial map[string]string) *schema.ResourceData {
	attrs := map[string]string{
		"id":                    testZoneSettingsZoneID,
		"zone_id":               testZoneSettingsZoneID,
		"settings.#":            "1",
		"initial_settings.#":    "1",
		"configured_settings.#": strconv.Itoa(len(configured)),
	}
	for i, k := range configured {
		attrs["configured_settings."+strconv.Itoa(i)] = k
	}
	for k, v := range settings {
		attrs["settings.0."+k] = v
	}
	for k, v := range initial {
		attrs["initial_settings.0."+k] = v
	}
	return resourceCloudflareZoneSettingsOverride().Data(&terraform.InstanceState{ID: testZoneSettingsZoneID, Attributes: attrs})
}

// Read stores a setting it doesn't fetch as "" or 0, which must not happen to values used later.
func TestZoneSettingsReadKeepsValuesNeededLater(t *testing.T) {
	for name, tc := range map[string]struct {
		configured        []string
		settings, initial map[string]string
		api               map[string]interface{}
		key               string
		want              interface{}
	}{
		"setting removed from config that destroy must revert": {
			configured: []string{"ssl"},
			settings:   map[string]string{"brotli": "on", "ssl": "full"},
			initial:    map[string]string{"brotli": "off", "ssl": "full"},
			api:        map[string]interface{}{"brotli": "on", "ssl": "full"},
			key:        "brotli",
			want:       "on",
		},
		"browser_cache_ttl, so a change to 0 shows a diff": {
			configured: []string{"ssl"},
			settings:   map[string]string{"browser_cache_ttl": "0", "ssl": "full"},
			initial:    map[string]string{"browser_cache_ttl": "14400", "ssl": "full"},
			api:        map[string]interface{}{"browser_cache_ttl": 14400, "ssl": "full"},
			key:        "browser_cache_ttl",
			want:       14400,
		},
		"polish enabled outside Terraform, so webp is written": {
			configured: []string{"webp"},
			settings:   map[string]string{"polish": "", "webp": "on"},
			initial:    map[string]string{"polish": "off", "webp": "on"},
			api:        map[string]interface{}{"browser_cache_ttl": 14400, "polish": "lossless", "webp": "on"},
			key:        "polish",
			want:       "lossless",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, fake := newFakeZoneSettingsClient(t)
			fake.values = tc.api
			d := zoneSettingsState(tc.configured, tc.settings, tc.initial)
			if diags := resourceCloudflareZoneSettingsOverrideRead(context.Background(), d, client); diags.HasError() {
				t.Fatal(diags)
			}
			// Check the state Terraform saves: d itself still falls back to the previous state for omitted keys.
			saved := resourceCloudflareZoneSettingsOverride().Data(d.State())
			if got := saved.Get("settings.0." + tc.key); got != tc.want {
				t.Errorf("%s = %#v after Read, want %#v", tc.key, got, tc.want)
			}
		})
	}
}

// Without configured_settings, state can't say which settings are configured, so none are required.
func TestZoneSettingsReadToleratesUnreadableSettingWithoutConfiguredSettings(t *testing.T) {
	client, fake := newFakeZoneSettingsClient(t)
	fake.forbidden = map[string]bool{"waf": true}
	d := zoneSettingsState(nil, map[string]string{"brotli": "on", "waf": "on"}, nil)
	if diags := resourceCloudflareZoneSettingsOverrideRead(context.Background(), d, client); diags.HasError() {
		t.Errorf("an unreadable setting failed the refresh: %v", diags)
	}
}

func TestExpandRevertibleZoneSettings(t *testing.T) {
	for name, tc := range map[string]struct {
		configured, readOnly, want []string
		settings, initial          map[string]string
	}{
		"restores configured zero_rtt after tls_1_3": {
			configured: []string{"tls_1_3", "zero_rtt"},
			settings:   map[string]string{"tls_1_3": "on", "zero_rtt": "on"},
			initial:    map[string]string{"tls_1_3": "zrt", "zero_rtt": "on"},
			want:       []string{"tls_1_3", "0rtt"},
		},
		"leaves unconfigured zero_rtt alone": {
			configured: []string{"tls_1_3"},
			settings:   map[string]string{"tls_1_3": "on", "zero_rtt": "on"},
			initial:    map[string]string{"tls_1_3": "zrt", "zero_rtt": "on"},
			want:       []string{"tls_1_3"},
		},
		"doesn't rewrite a read-only zero_rtt": {
			configured: []string{"tls_1_3", "zero_rtt"},
			readOnly:   []string{"0rtt"},
			settings:   map[string]string{"tls_1_3": "on", "zero_rtt": "on"},
			initial:    map[string]string{"tls_1_3": "zrt", "zero_rtt": "on"},
			want:       []string{"tls_1_3"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := expandRevertibleZoneSettings(zoneSettingsState(tc.configured, tc.settings, tc.initial), tc.readOnly)
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, s := range got {
				ids = append(ids, s.ID)
			}
			if !reflect.DeepEqual(ids, tc.want) {
				t.Errorf("reverted %v, want %v", ids, tc.want)
			}
		})
	}
}

func TestRefreshZoneSettingKeys(t *testing.T) {
	for name, tc := range map[string]struct {
		configured, wantKeys, wantRequired []string
		settings, initial                  map[string]string
	}{
		"skips unconfigured settings at their initial value": {
			configured:   []string{"tls_1_3"},
			settings:     map[string]string{"brotli": "on", "tls_1_3": "on"},
			initial:      map[string]string{"brotli": "on", "tls_1_3": "on"},
			wantKeys:     []string{"browser_cache_ttl", "tls_1_3"},
			wantRequired: []string{"tls_1_3"},
		},
		"doesn't require a removed setting that still needs reverting": {
			configured:   []string{"ssl"},
			settings:     map[string]string{"brotli": "on", "ssl": "full"},
			initial:      map[string]string{"brotli": "off", "ssl": "full"},
			wantKeys:     []string{"brotli", "browser_cache_ttl", "ssl"},
			wantRequired: []string{"ssl"},
		},
		"reads all of state, requiring none, without configured_settings": {
			settings: map[string]string{"brotli": "on", "tls_1_3": "on"},
			wantKeys: []string{"brotli", "tls_1_3"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			keys, required := refreshZoneSettingKeys(zoneSettingsState(tc.configured, tc.settings, tc.initial))
			if !reflect.DeepEqual(keys, tc.wantKeys) {
				t.Errorf("keys = %v, want %v", keys, tc.wantKeys)
			}
			if !reflect.DeepEqual(required, tc.wantRequired) {
				t.Errorf("required = %v, want %v", required, tc.wantRequired)
			}
		})
	}
}
