package sdkv2provider

import (
	"context"
	"testing"

	cloudflare "github.com/cloudflare/cloudflare-go"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The API can add fields to object-valued settings. Setting a field the schema doesn't define fails
// d.Set (and panics under TF_ACC), so flattenZoneSettings has to drop them.
func TestFlattenZoneSettingsIgnoresUnknownObjectFields(t *testing.T) {
	ctx := context.Background()
	d := schema.TestResourceDataRaw(t, resourceCloudflareZoneSettingsOverride().Schema, map[string]interface{}{
		"zone_id": "023e105f4ecef8ad9ca31a8372d0c353",
	})

	settings := []cloudflare.ZoneSetting{
		{ID: "nel", Value: map[string]interface{}{"enabled": true, "success_fraction": 0.01}},
		{ID: "aegis", Value: map[string]interface{}{"enabled": true, "pool_id": "pool-1", "new_field": "x"}},
		{ID: "security_header", Value: map[string]interface{}{
			"strict_transport_security": map[string]interface{}{
				"enabled":            true,
				"max_age":            float64(86400),
				"include_subdomains": true,
				"preload":            false,
				"nosniff":            true,
				"new_field":          "x",
			},
		}},
	}

	if err := d.Set("initial_settings", flattenZoneSettings(ctx, d, settings, true)); err != nil {
		t.Fatalf("setting initial_settings: %s", err)
	}

	checks := map[string]interface{}{
		"initial_settings.0.nel.0.enabled":                        true,
		"initial_settings.0.aegis.0.enabled":                      true,
		"initial_settings.0.aegis.0.pool_id":                      "pool-1",
		"initial_settings.0.security_header.0.enabled":            true,
		"initial_settings.0.security_header.0.max_age":            86400,
		"initial_settings.0.security_header.0.include_subdomains": true,
		"initial_settings.0.security_header.0.nosniff":            true,
	}
	for key, want := range checks {
		if got := d.Get(key); got != want {
			t.Errorf("%s = %#v, want %#v", key, got, want)
		}
	}
}

func TestFilterZoneSettingObjectPassesThroughNonObjects(t *testing.T) {
	if got := filterZoneSettingObject(context.Background(), "nel", nil); got != nil {
		t.Errorf("nil value = %#v, want nil", got)
	}
}
