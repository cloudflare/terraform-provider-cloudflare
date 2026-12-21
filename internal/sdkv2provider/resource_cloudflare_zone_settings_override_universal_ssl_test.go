package sdkv2provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	cloudflare "github.com/cloudflare/cloudflare-go"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const testUniversalSSLZoneID = "023e105f4ecef8ad9ca31a8372d0c353"

// newFakeUniversalSSLClient answers the Universal SSL settings endpoint with Universal SSL enabled
// and records every request it gets.
func newFakeUniversalSSLClient(t *testing.T) (*cloudflare.API, *[]string) {
	t.Helper()
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if r.URL.Path != "/zones/"+testUniversalSSLZoneID+"/ssl/universal/settings" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":  true,
			"errors":   []interface{}{},
			"messages": []interface{}{},
			"result":   map[string]interface{}{"enabled": true},
		})
	}))
	t.Cleanup(srv.Close)
	client, err := cloudflare.NewWithAPIToken("test-token", cloudflare.BaseURL(srv.URL), cloudflare.UsingRateLimit(1000))
	if err != nil {
		t.Fatal(err)
	}
	return client, &requests
}

func newZoneSettingsOverrideResourceData(t *testing.T, settings map[string]interface{}) *schema.ResourceData {
	t.Helper()
	raw := map[string]interface{}{"zone_id": testUniversalSSLZoneID}
	if settings != nil {
		raw["settings"] = []interface{}{settings}
	}
	d := schema.TestResourceDataRaw(t, resourceCloudflareZoneSettingsOverrideSchema(), raw)
	d.SetId(testUniversalSSLZoneID)
	return d
}

// Adding universal_ssl after create records the zone's current value, so destroy restores it.
func TestRecordInitialUniversalSSLSettingWhenAddedAfterCreate(t *testing.T) {
	client, requests := newFakeUniversalSSLClient(t)
	d := newZoneSettingsOverrideResourceData(t, map[string]interface{}{"universal_ssl": "off"})
	if err := d.Set("initial_settings", []interface{}{map[string]interface{}{"brotli": "off"}}); err != nil {
		t.Fatal(err)
	}

	if err := recordInitialUniversalSSLSetting(context.Background(), d, client); err != nil {
		t.Fatal(err)
	}

	if len(*requests) != 1 {
		t.Errorf("requests = %v, want one GET of the Universal SSL settings", *requests)
	}
	if got := d.Get("initial_settings.0.universal_ssl"); got != "on" {
		t.Errorf("initial_settings.0.universal_ssl = %q, want \"on\"", got)
	}
	if got := d.Get("initial_settings.0.brotli"); got != "off" {
		t.Errorf("initial_settings.0.brotli = %q, want \"off\" (other initial settings must be kept)", got)
	}

	revert, err := expandRevertibleZoneSettings(d, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []cloudflare.ZoneSetting{{ID: "universal_ssl", Value: "on"}}
	if !reflect.DeepEqual(revert, want) {
		t.Errorf("settings reverted on destroy = %#v, want %#v", revert, want)
	}
}

func TestRecordInitialUniversalSSLSettingSkips(t *testing.T) {
	cases := map[string]struct {
		settings map[string]interface{}
		initial  map[string]interface{}
		want     string
	}{
		"universal_ssl not configured": {
			settings: map[string]interface{}{"brotli": "on"},
			want:     "",
		},
		"initial value already recorded at create": {
			settings: map[string]interface{}{"universal_ssl": "off"},
			initial:  map[string]interface{}{"universal_ssl": "off"},
			want:     "off",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client, requests := newFakeUniversalSSLClient(t)
			d := newZoneSettingsOverrideResourceData(t, tc.settings)
			if tc.initial != nil {
				if err := d.Set("initial_settings", []interface{}{tc.initial}); err != nil {
					t.Fatal(err)
				}
			}

			if err := recordInitialUniversalSSLSetting(context.Background(), d, client); err != nil {
				t.Fatal(err)
			}

			if len(*requests) != 0 {
				t.Errorf("requests = %v, want none", *requests)
			}
			if got := d.Get("initial_settings.0.universal_ssl"); got != tc.want {
				t.Errorf("initial_settings.0.universal_ssl = %q, want %q", got, tc.want)
			}
		})
	}
}
