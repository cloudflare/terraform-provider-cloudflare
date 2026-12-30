package sdkv2provider

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"reflect"

	cloudflare "github.com/cloudflare/cloudflare-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccCloudflareZoneSettingsOverride_Full(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	initialSettings := make(map[string]interface{})
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigEmpty(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccGetInitialZoneSettings(t, zoneID, initialSettings),
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigNormal(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettings(name),
					resource.TestCheckResourceAttr(name, "settings.0.brotli", "on"),
					resource.TestCheckResourceAttr(name, "settings.0.challenge_ttl", "2700"),
					resource.TestCheckResourceAttr(name, "settings.0.security_level", "high"),
					resource.TestCheckResourceAttr(name, "settings.0.early_hints", "on"),
					resource.TestCheckResourceAttr(name, "settings.0.h2_prioritization", "on"),
					resource.TestCheckResourceAttr(name, "settings.0.fonts", "on"),
					resource.TestCheckResourceAttr(name, "settings.0.origin_max_http_version", "2"),
					resource.TestCheckResourceAttr(name, "settings.0.zero_rtt", "off"),
					resource.TestCheckResourceAttr(name, "settings.0.universal_ssl", "off"),
					resource.TestCheckResourceAttr(name, "settings.0.ciphers.#", "2"),
				),
			},
		},
		CheckDestroy: testAccCheckInitialZoneSettings(zoneID, initialSettings),
	})
}

func TestAccCloudflareZoneSettingsOverride_RemoveAttributes(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	initialSettings := make(map[string]interface{})
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigEmpty(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccGetInitialZoneSettings(t, zoneID, initialSettings),
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigNormal(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettings(name),
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigEmpty(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettings(name),
				),
			},
		},
		CheckDestroy: testAccCheckInitialZoneSettings(zoneID, initialSettings),
	})
}

// Removing one setting while changing another runs Update with a smaller configured_settings. Destroy must
// still revert the removed setting.
func TestAccCloudflareZoneSettingsOverride_RemoveOneAttribute(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	initialSettings := make(map[string]interface{})
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigEmpty(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccGetInitialZoneSettings(t, zoneID, initialSettings),
					func(*terraform.State) error {
						if initialSettings["challenge_ttl"] == float64(2700) {
							return fmt.Errorf("challenge_ttl is already 2700, so this test can't tell whether destroy reverts it")
						}
						return nil
					},
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigTwo(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettingAtAPI(name, "challenge_ttl", float64(2700)),
					testAccCheckCloudflareZoneSettingAtAPI(name, "security_level", "high"),
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideConfigOne(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettingAtAPI(name, "security_level", "low"),
					resource.TestCheckResourceAttr(name, "configured_settings.#", "1"),
					resource.TestCheckResourceAttr(name, "settings.0.challenge_ttl", "2700"),
				),
			},
		},
		CheckDestroy: testAccCheckInitialZoneSettings(zoneID, initialSettings),
	})
}

func testAccCheckCloudflareZoneSettingsOverrideConfigTwo(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
	zone_id = "%[2]s"
	settings {
		challenge_ttl = 2700
		security_level = "high"
	}
}`, rnd, zoneID)
}

func testAccCheckCloudflareZoneSettingsOverrideConfigOne(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
	zone_id = "%[2]s"
	settings {
		security_level = "low"
	}
}`, rnd, zoneID)
}

// testAccCheckCloudflareZoneSettingAtAPI reads one setting from the per-setting endpoint and checks its value.
// For object settings, want lists only the fields to check, so fields the API adds later don't fail the test.
func testAccCheckCloudflareZoneSettingAtAPI(n, setting string, want interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		client := testAccProvider.Meta().(*cloudflare.API)
		got, err := client.GetZoneSetting(context.Background(), cloudflare.ZoneIdentifier(rs.Primary.ID),
			cloudflare.GetZoneSettingParams{Name: setting})
		if err != nil {
			return err
		}
		if wantObj, ok := want.(map[string]interface{}); ok {
			gotObj, ok := got.Value.(map[string]interface{})
			if !ok {
				return fmt.Errorf("setting %q at API: got %#v, want an object", setting, got.Value)
			}
			for k, v := range wantObj {
				if !reflect.DeepEqual(gotObj[k], v) {
					return fmt.Errorf("setting %q at API: %s = %#v, want %#v", setting, k, gotObj[k], v)
				}
			}
			return nil
		}
		if !reflect.DeepEqual(got.Value, want) {
			return fmt.Errorf("setting %q at API: got %#v, want %#v", setting, got.Value, want)
		}
		return nil
	}
}

func testAccCheckCloudflareZoneSettings(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No Zone ID is set")
		}

		client := testAccProvider.Meta().(*cloudflare.API)
		keys := []string{"brotli", "challenge_ttl", "security_level"}
		foundZone, err := getZoneSettings(context.Background(), client, rs.Primary.ID, keys, keys)
		if err != nil {
			return err
		}

		if foundZone.Result == nil || len(foundZone.Result) == 0 {
			return fmt.Errorf("Zone settings not found")
		}

		foundSettings := map[string]interface{}{}
		for _, zs := range foundZone.Result {
			if zs.ID == "brotli" && zs.Value == "on" ||
				zs.ID == "challenge_ttl" && zs.Value == float64(2700) ||
				zs.ID == "security_level" && zs.Value == "high" {
				foundSettings[zs.ID] = zs.Value
			} else if zs.ID == "brotli" || zs.ID == "challenge_ttl" || zs.ID == "security_level" {
				return fmt.Errorf("unexpected value for %q at API: %#v", zs.ID, zs.Value)
			}
		}
		if len(foundSettings) != 3 {
			return fmt.Errorf("expected to find 3 attributes matching the expected values but only got %d: %#v", len(foundSettings), foundSettings)
		}

		return nil
	}
}

func testAccGetInitialZoneSettings(t *testing.T, zoneID string, settings map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccProvider.Meta().(*cloudflare.API)

		foundZone, err := getZoneSettings(context.Background(), client, zoneID, sortedZoneSettingKeys(), nil)
		if err != nil {
			t.Fatal(err)
		}

		if foundZone.Result == nil || len(foundZone.Result) == 0 {
			t.Fatalf("Zone settings not found")
		}

		if err = updateZoneSettingsResponseWithUniversalSSLSettings(context.Background(), foundZone, zoneID, client); err != nil {
			return err
		}

		for _, zs := range foundZone.Result {
			settings[zs.ID] = zs.Value
		}
		return nil
	}
}

func testAccCheckInitialZoneSettings(zoneID string, initialSettings map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccProvider.Meta().(*cloudflare.API)

		foundZone, err := getZoneSettings(context.Background(), client, zoneID, sortedZoneSettingKeys(), nil)
		if err != nil {
			return err
		}

		if foundZone.Result == nil || len(foundZone.Result) == 0 {
			return fmt.Errorf("Zone settings not found")
		}

		if err = updateZoneSettingsResponseWithUniversalSSLSettings(context.Background(), foundZone, zoneID, client); err != nil {
			return err
		}

		for _, zs := range foundZone.Result {
			if zs.ID == "universal_ssl" {
				continue
			}
			if !reflect.DeepEqual(zs.Value, initialSettings[zs.ID]) {
				return fmt.Errorf("final setting for %q: %+v not equal to initial setting: %+v", zs.ID, zs.Value, initialSettings[zs.ID])
			}
		}
		return nil
	}
}

func testAccCheckCloudflareZoneSettingsOverrideConfigEmpty(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
	zone_id = "%[2]s"
}`, rnd, zoneID)
}

func testAccCheckCloudflareZoneSettingsOverrideConfigNormal(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
	zone_id = "%[2]s"
	settings {
		brotli = "on"
		challenge_ttl = 2700
		ciphers = ["ECDHE-ECDSA-AES128-GCM-SHA256", "ECDHE-ECDSA-CHACHA20-POLY1305"]
		early_hints = "on"
		security_level = "high"
		opportunistic_encryption = "on"
		automatic_https_rewrites = "on"
		h2_prioritization = "on"
		fonts = "on"
		origin_max_http_version = "2"
		universal_ssl = "off"
		security_header {
			enabled = true
		}
		zero_rtt = "off"
	}
}`, rnd, zoneID)
}

func TestAccCloudflareZoneSettingsOverride_NEL(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		// Toggle the value so the test fails if nel is never written: a single step passes whenever the
		// zone already has the configured value.
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideNEL(rnd, zoneID, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettingAtAPI(name, "nel", map[string]interface{}{"enabled": false}),
					resource.TestCheckResourceAttr(name, "settings.0.nel.0.enabled", "false"),
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideNEL(rnd, zoneID, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettingAtAPI(name, "nel", map[string]interface{}{"enabled": true}),
					resource.TestCheckResourceAttr(name, "settings.0.nel.0.enabled", "true"),
				),
			},
		},
	})
}

func testAccCheckCloudflareZoneSettingsOverrideNEL(rnd, zoneID string, enabled bool) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
  zone_id = "%[2]s"
  settings {
    nel {
      enabled = %[3]t
    }
  }
}`, rnd, zoneID, enabled)
}

func TestAccCloudflareZoneSettingsOverride_Aegis(t *testing.T) {
	skipForDefaultZone(t, "Requires dedicated Aegis setup.")

	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideAegisEnable(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "settings.0.aegis.0.pool_id", "cache-team-trakal-pool"),
					resource.TestCheckResourceAttr(name, "settings.0.aegis.0.enabled", "true"),
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideAegisDisable(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "settings.0.aegis.0.pool_id", ""),
					resource.TestCheckResourceAttr(name, "settings.0.aegis.0.enabled", "false"),
				),
			},
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideAegisEnableNoExplicitEnabled(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "settings.0.aegis.0.pool_id", "cache-team-trakal-pool"),
					resource.TestCheckResourceAttr(name, "settings.0.aegis.0.enabled", "true"),
				),
			},
		},
	})
}

func testAccCheckCloudflareZoneSettingsOverrideAegisEnable(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
  zone_id = "%[2]s"
  settings {
    aegis {
	  enabled = true
      pool_id = "cache-team-trakal-pool"
	}
  }
}`, rnd, zoneID)
}

func testAccCheckCloudflareZoneSettingsOverrideAegisEnableNoExplicitEnabled(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
  zone_id = "%[2]s"
  settings {
    aegis {
      pool_id = "cache-team-trakal-pool"
	}
  }
}`, rnd, zoneID)
}

func testAccCheckCloudflareZoneSettingsOverrideAegisDisable(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
  zone_id = "%[2]s"
  settings {
    aegis {
      enabled = false
	}
  }
}`, rnd, zoneID)
}

func TestAccCloudflareZoneSettingsOverride_SpeedBrain(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideSpeedBrain(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettingAtAPI(name, "speed_brain", "on"),
					resource.TestCheckResourceAttr(name, "settings.0.speed_brain", "on"),
				),
			},
		},
	})
}

func testAccCheckCloudflareZoneSettingsOverrideSpeedBrain(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
  zone_id = "%[2]s"
  settings {
    speed_brain = "on"
  }
}`, rnd, zoneID)
}

func TestAccCloudflareZoneSettingsOverride_ReplaceInsecureJS(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideReplaceInsecureJS(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettingAtAPI(name, "replace_insecure_js", "on"),
					resource.TestCheckResourceAttr(name, "settings.0.replace_insecure_js", "on"),
				),
			},
		},
	})
}

func testAccCheckCloudflareZoneSettingsOverrideReplaceInsecureJS(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
  zone_id = "%[2]s"
  settings {
    replace_insecure_js = "on"
  }
}`, rnd, zoneID)
}

func TestAccCloudflareZoneSettingsOverride_SSLAutomaticMode(t *testing.T) {
	zoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	rnd := generateRandomResourceName()
	name := "cloudflare_zone_settings_override." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareZoneSettingsOverrideSSLAutomaticMode(rnd, zoneID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudflareZoneSettingAtAPI(name, "ssl_automatic_mode", "auto"),
					resource.TestCheckResourceAttr(name, "settings.0.ssl_automatic_mode", "auto"),
				),
			},
		},
	})
}

func testAccCheckCloudflareZoneSettingsOverrideSSLAutomaticMode(rnd, zoneID string) string {
	return fmt.Sprintf(`
resource "cloudflare_zone_settings_override" "%[1]s" {
  zone_id = "%[2]s"
  settings {
    ssl_automatic_mode = "auto"
  }
}`, rnd, zoneID)
}

func TestCloudflareZoneSettingsOverrideStateUpgradeV0(t *testing.T) {
	v0 := map[string]interface{}{
		"settings": []interface{}{map[string]interface{}{
			"mobile_redirect": map[string]interface{}{
				"mobile_subdomain": "",
				"status":           "",
				"strip_uri":        true,
			},
			"other_thing": "foo",
		}},
		"initial_settings": []interface{}{map[string]interface{}{
			"mobile_redirect": map[string]interface{}{
				"mobile_subdomain": "",
				"status":           "",
				"strip_uri":        true,
			},
			"other_thing": "foo",
		}},
	}

	expectedV1 := map[string]interface{}{
		"settings": []interface{}{map[string]interface{}{
			"other_thing": "foo",
		}},
		"initial_settings": []interface{}{map[string]interface{}{
			"other_thing": "foo",
		}},
	}

	actualV1, err := resourceCloudflareZoneSettingsOverrideStateUpgradeV1(context.Background(), v0, nil)
	require.NoError(t, err)

	require.Equal(t, expectedV1, actualV1)
}

func TestCloudflareZoneSettingsOverrideStateUpgradeV1(t *testing.T) {
	v1 := map[string]interface{}{
		"settings": []interface{}{map[string]interface{}{
			"minify": map[string]interface{}{
				"css":  "on",
				"js":   "on",
				"html": "off",
			},
			"other_thing": "foo",
		}},
		"initial_settings": []interface{}{map[string]interface{}{
			"minify": map[string]interface{}{
				"css":  "on",
				"js":   "on",
				"html": "off",
			},
			"other_thing": "foo",
		}},
	}

	expectedV2 := map[string]interface{}{
		"settings": []interface{}{map[string]interface{}{
			"other_thing": "foo",
		}},
		"initial_settings": []interface{}{map[string]interface{}{
			"other_thing": "foo",
		}},
	}

	actualV2, err := resourceCloudflareZoneSettingsOverrideStateUpgradeV2(context.Background(), v1, nil)
	require.NoError(t, err)

	require.Equal(t, expectedV2, actualV2)
}
