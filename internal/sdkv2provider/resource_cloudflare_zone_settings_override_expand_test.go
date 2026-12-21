package sdkv2provider

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// nel and aegis are single-element lists in the schema but objects at the API. expandZoneSetting has to
// unwrap them; a nil result means the setting is silently dropped from the update.
func TestExpandZoneSettingUnwrapsObjectSettings(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceCloudflareZoneSettingsOverride().Schema, map[string]interface{}{
		"zone_id": "023e105f4ecef8ad9ca31a8372d0c353",
	})

	cases := map[string]struct {
		value interface{}
		want  interface{}
	}{
		"nel": {
			value: []interface{}{map[string]interface{}{"enabled": false}},
			want:  map[string]interface{}{"enabled": false},
		},
		"aegis": {
			value: []interface{}{map[string]interface{}{"enabled": true, "pool_id": "pool-1"}},
			want:  map[string]interface{}{"enabled": true, "pool_id": "pool-1"},
		},
	}

	for id, tc := range cases {
		t.Run(id, func(t *testing.T) {
			got, err := expandZoneSetting(d, "settings.0.%s", id, tc.value, nil)
			if err != nil {
				t.Fatalf("expandZoneSetting(%q): %s", id, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("expandZoneSetting(%q) = %#v, want %#v", id, got, tc.want)
			}
		})
	}
}
