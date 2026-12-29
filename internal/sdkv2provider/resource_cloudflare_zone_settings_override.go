package sdkv2provider

import (
	"context"
	stderrors "errors"
	"fmt"
	"log"
	"reflect"
	"sort"
	"time"

	cloudflare "github.com/cloudflare/cloudflare-go"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"
)

func resourceCloudflareZoneSettingsOverride() *schema.Resource {
	return &schema.Resource{
		SchemaVersion: 2,
		Schema:        resourceCloudflareZoneSettingsOverrideSchema(),
		CreateContext: resourceCloudflareZoneSettingsOverrideCreate,
		ReadContext:   resourceCloudflareZoneSettingsOverrideRead,
		UpdateContext: resourceCloudflareZoneSettingsOverrideUpdate,
		DeleteContext: resourceCloudflareZoneSettingsOverrideDelete,
		Description:   "Provides a resource which customizes Cloudflare zone settings.",
		StateUpgraders: []schema.StateUpgrader{
			{
				Version: 0,
				Type:    resourceCloudflareZoneSettingsOverrideV0().CoreConfigSchema().ImpliedType(),
				Upgrade: resourceCloudflareZoneSettingsOverrideStateUpgradeV1,
			},
			{
				Version: 1,
				Type:    resourceCloudflareZoneSettingsOverrideV1().CoreConfigSchema().ImpliedType(),
				Upgrade: resourceCloudflareZoneSettingsOverrideStateUpgradeV2,
			},
		},
	}
}

// sortedZoneSettingKeys returns the schema's setting keys in a fixed order. Per-setting PATCHes run
// one at a time, so a stable order keeps dependent settings (polish before webp) predictable.
func sortedZoneSettingKeys() []string {
	keys := make([]string, 0, len(resourceCloudflareZoneSettingsSchema))
	for k := range resourceCloudflareZoneSettingsSchema {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// configuredZoneSettingKeys returns the setting keys present in config or state, the same test
// flattenZoneSettings uses to decide what goes into state.
func configuredZoneSettingKeys(d *schema.ResourceData) []string {
	keys := make([]string, 0)
	for _, k := range sortedZoneSettingKeys() {
		if _, ok := d.GetOkExists(fmt.Sprintf("settings.0.%s", k)); ok {
			keys = append(keys, k)
		}
	}
	return keys
}

// configuredZoneSettingKeysFromConfig returns the setting keys set in the configuration itself. State
// can't tell these apart: settings is Optional+Computed, and the batch Read stored every setting the
// API returned. Read never sees the configuration, so Update stores these keys in configured_settings.
// ok is false when the configuration isn't available.
func configuredZoneSettingKeysFromConfig(d *schema.ResourceData) (keys []string, ok bool) {
	cfg := d.GetRawConfig()
	if cfg.IsNull() || !cfg.IsKnown() {
		return nil, false
	}
	keys = make([]string, 0)
	settings := cfg.GetAttr("settings")
	if settings.IsNull() || !settings.IsKnown() || settings.LengthInt() == 0 {
		return keys, true
	}
	block := settings.Index(cty.NumberIntVal(0))
	for _, k := range sortedZoneSettingKeys() {
		v := block.GetAttr(k)
		if v.IsNull() {
			continue
		}
		// An absent nested block (security_header, minify) is an empty list, not null.
		if v.IsKnown() && (v.Type().IsListType() || v.Type().IsSetType()) && v.LengthInt() == 0 {
			continue
		}
		keys = append(keys, k)
	}
	return keys, true
}

// refreshZoneSettingKeys returns the keys Read fetches, and the subset that must be readable.
//
// Read stores a setting it doesn't fetch as "" or 0, so besides configured_settings it fetches those
// whose real value is needed later:
//   - settings that still need reverting on destroy, even if they've left the configuration
//   - browser_cache_ttl, where 0 is a valid value and would otherwise hide a change to 0
//   - polish when webp is configured, because webp is only written when polish is on
//
// While configured_settings is empty (no update has stored it, or nothing is configured), Read fetches
// every key in state. None are required then, because state can't say which ones are configured.
func refreshZoneSettingKeys(d *schema.ResourceData) (keys, required []string) {
	configured := expandInterfaceToStringList(d.Get("configured_settings"))
	if len(configured) == 0 {
		return configuredZoneSettingKeys(d), nil
	}
	for _, k := range sortedZoneSettingKeys() {
		if contains(configured, k) ||
			k == "browser_cache_ttl" ||
			(k == "polish" && contains(configured, "webp")) ||
			zoneSettingNeedsRevert(d, k) {
			keys = append(keys, k)
		}
	}
	return keys, configured
}

// zoneSettingNeedsRevert reports whether a setting has a value in state that differs from its initial one.
func zoneSettingNeedsRevert(d *schema.ResourceData, k string) bool {
	current, ok := d.GetOk(fmt.Sprintf("settings.0.%s", k))
	return ok && !schemaValueEquals(d.Get(fmt.Sprintf("initial_settings.0.%s", k)), current)
}

// getZoneSettings reads each setting from GET /zones/{zone_id}/settings/{setting_id}. The Zone
// Settings Batch endpoint (GET /zones/{zone_id}/settings) reaches end of life on 2027-03-31.
// universal_ssl is skipped because it has its own endpoint (updateZoneSettingsResponseWithUniversalSSLSettings).
//
// A failed read is fatal only for keys in required. The batch endpoint returned whatever subset the
// caller could see, so when the API rejects an unconfigured setting (403, 404, or 400 for one the
// token can't read or the API has retired), it's logged and skipped. Timeouts, 5xx, and rate limits
// stay fatal, so a transient failure can't leave a hole in initial_settings.
func getZoneSettings(ctx context.Context, client *cloudflare.API, zoneID string, keys, required []string) (*cloudflare.ZoneSettingResponse, error) {
	zoneSettings := &cloudflare.ZoneSettingResponse{Result: make([]cloudflare.ZoneSetting, 0, len(keys))}
	for _, k := range keys {
		if k == "universal_ssl" {
			continue
		}
		name := k
		if name == "zero_rtt" {
			name = "0rtt"
		}
		setting, err := client.GetZoneSetting(ctx, cloudflare.ZoneIdentifier(zoneID), cloudflare.GetZoneSettingParams{Name: name})
		if err != nil {
			if contains(required, k) || !isZoneSettingRejected(err) {
				return nil, errors.Wrap(err, fmt.Sprintf("Error reading setting %q for zone %q", name, zoneID))
			}
			tflog.Warn(ctx, fmt.Sprintf("skipping unconfigured setting %q for zone %q: %s", name, zoneID, err))
			continue
		}
		zoneSettings.Result = append(zoneSettings.Result, setting)
	}
	return zoneSettings, nil
}

// isZoneSettingRejected reports whether the API refused to return a setting, as opposed to a
// transient failure that a retry could fix.
func isZoneSettingRejected(err error) bool {
	// cloudflare-go returns AuthenticationError for a 403 (and AuthorizationError for a 401).
	var forbidden *cloudflare.AuthenticationError
	var notFound *cloudflare.NotFoundError
	var badRequest *cloudflare.RequestError
	return errors.As(err, &forbidden) || errors.As(err, &notFound) || errors.As(err, &badRequest)
}

func resourceCloudflareZoneSettingsOverrideCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*cloudflare.API)

	zoneID := d.Get(consts.ZoneIDSchemaKey).(string)
	d.SetId(zoneID)

	tflog.Info(ctx, fmt.Sprintf("Creating zone settings resource for zone ID: %s", d.Id()))

	// do extra initial read to get initial_settings before updating
	zoneSettings, err := getZoneSettings(ctx, client, d.Id(), sortedZoneSettingKeys(), configuredZoneSettingKeys(d))
	if err != nil {
		return diag.FromErr(errors.Wrap(err, fmt.Sprintf("Error reading initial settings for zone %q", d.Id())))
	}

	if _, ok := d.GetOk("settings.0.universal_ssl"); ok {
		// pulling USSL status and wrapping it into a cloudflare.ZoneSetting that we can set initial_settings
		if err = updateZoneSettingsResponseWithUniversalSSLSettings(ctx, zoneSettings, d.Id(), client); err != nil {
			return diag.FromErr(err)
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("Read CloudflareZone initial settings: %#v", zoneSettings))

	if err := d.Set("initial_settings", flattenZoneSettings(ctx, d, zoneSettings.Result, true)); err != nil {
		tflog.Warn(ctx, fmt.Sprintf("Error setting initial_settings for zone %q: %s", d.Id(), err))
	}

	d.Set("initial_settings_read_at", time.Now().UTC().Format(time.RFC3339Nano))

	// set readonly setting so that update can behave correctly
	if err := d.Set("readonly_settings", flattenReadOnlyZoneSettings(ctx, zoneSettings.Result)); err != nil {
		tflog.Warn(ctx, fmt.Sprintf("Error setting readonly_settings for zone %q: %s", d.Id(), err))
	}

	tflog.Debug(ctx, fmt.Sprintf("Saved CloudflareZone initial settings: %#v", d.Get("initial_settings")))

	return resourceCloudflareZoneSettingsOverrideUpdate(ctx, d, meta)
}

func updateZoneSettingsResponseWithUniversalSSLSettings(ctx context.Context, zoneSettings *cloudflare.ZoneSettingResponse, zoneId string, client *cloudflare.API) error {
	ussl, err := client.UniversalSSLSettingDetails(ctx, zoneId)
	if err != nil {
		return errors.Wrap(err, fmt.Sprintf("Error reading initial Universal SSL settings for zone %q", zoneId))
	}

	usslToZoneSetting := cloudflare.ZoneSetting{
		ID:       "universal_ssl",
		Value:    stringFromBool(ussl.Enabled),
		Editable: true,
	}

	zoneSettings.Result = append(zoneSettings.Result, usslToZoneSetting)

	return nil
}

func resourceCloudflareZoneSettingsOverrideRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*cloudflare.API)

	zone, err := client.ZoneDetails(ctx, d.Id())
	if err != nil {
		var notFoundError *cloudflare.NotFoundError
		if errors.As(err, &notFoundError) {
			tflog.Info(ctx, fmt.Sprintf("Zone %q not found", d.Id()))
			d.SetId("")
			return nil
		} else {
			return diag.FromErr(errors.Wrap(err, fmt.Sprintf("Error reading zone %q", d.Id())))
		}
	}

	d.Set(consts.ZoneIDSchemaKey, d.Id())

	// Settings that were read-only last time are read too, so one that becomes editable (a plan upgrade)
	// leaves readonly_settings before the user configures it.
	refreshKeys, requiredKeys := refreshZoneSettingKeys(d)
	previousReadOnly := expandInterfaceToStringList(d.Get("readonly_settings"))
	readKeys := withReadOnlyZoneSettingKeys(refreshKeys, previousReadOnly)
	zoneSettings, err := getZoneSettings(ctx, client, d.Id(), readKeys, requiredKeys)
	if err != nil {
		return diag.FromErr(errors.Wrap(err, fmt.Sprintf("Error reading settings for zone %q", d.Id())))
	}

	if _, ok := d.GetOk("settings.0.universal_ssl"); ok {
		if err = updateZoneSettingsResponseWithUniversalSSLSettings(ctx, zoneSettings, d.Id(), client); err != nil {
			return diag.FromErr(err)
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("Read CloudflareZone Settings: %#v", zoneSettings))

	d.Set("zone_status", zone.Status)
	d.Set("zone_type", zone.Type)

	newZoneSettings := flattenZoneSettings(ctx, d, zoneSettings.Result, false)
	// if polish is off (or we don't know) we need to ignore what comes back from the api for webp
	if polish, ok := newZoneSettings[0]["polish"]; !ok || polish.(string) == "" || polish.(string) == "off" {
		newZoneSettings[0]["webp"] = d.Get("settings.0.webp").(string)
	}

	if err := d.Set("settings", newZoneSettings); err != nil {
		log.Printf("[WARN] Error setting settings for zone %q: %s", d.Id(), err)
	}

	readOnly := mergeReadOnlyZoneSettings(previousReadOnly, readKeys, flattenReadOnlyZoneSettings(ctx, zoneSettings.Result))
	if err := d.Set("readonly_settings", readOnly); err != nil {
		log.Printf("[WARN] Error setting readonly_settings for zone %q: %s", d.Id(), err)
	}

	return nil
}

func flattenZoneSettings(ctx context.Context, d *schema.ResourceData, settings []cloudflare.ZoneSetting, flattenAll bool) []map[string]interface{} {
	cfg := map[string]interface{}{}
	for _, s := range settings {
		if s.ID == "0rtt" { // NOTE: 0rtt is an invalid attribute in HCLs grammar.  Remap to `zero_rtt`
			s.ID = "zero_rtt"
		}

		if s.ID == "first_party_fonts" {
			s.ID = "fonts"
		}

		if !settingInSchema(s.ID) {
			log.Printf("[WARN] Value not in schema returned from API zone settings (is it new?) - %q : %#v", s.ID, s.Value)
			continue
		}
		if _, ok := d.GetOkExists(fmt.Sprintf("settings.0.%s", s.ID)); !ok && !flattenAll {
			// don't put settings that were never specified in the update request
			continue
		}

		if s.ID == "nel" || s.ID == "aegis" {
			cfg[s.ID] = []interface{}{filterZoneSettingObject(ctx, s.ID, s.Value)}
		} else if s.ID == "security_header" {
			cfg[s.ID] = []interface{}{filterZoneSettingObject(ctx, s.ID, s.Value.(map[string]interface{})["strict_transport_security"])}
		} else if listValues, ok := s.Value.([]interface{}); ok {
			cfg[s.ID] = listValues
		} else if strValue, ok := s.Value.(string); ok {
			cfg[s.ID] = strValue
		} else if floatValue, ok := s.Value.(float64); ok {
			cfg[s.ID] = int(floatValue)
		} else {
			tflog.Warn(ctx, fmt.Sprintf("Unexpected value type found in API zone settings - %q : %#v", s.ID, s.Value))
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("Flattened Cloudflare Zone Settings: %#v", cfg))

	return []map[string]interface{}{cfg}
}

// filterZoneSettingObject drops fields the API returns for an object-valued setting (nel, aegis,
// security_header) that the setting's nested schema doesn't define. The API can add fields to these
// objects at any time (nel now returns success_fraction), and setting an unknown field fails
// d.Set for the whole settings or initial_settings block.
func filterZoneSettingObject(ctx context.Context, id string, value interface{}) interface{} {
	obj, ok := value.(map[string]interface{})
	if !ok {
		return value
	}
	elem, ok := resourceCloudflareZoneSettingsSchema[id].Elem.(*schema.Resource)
	if !ok {
		return value
	}
	filtered := make(map[string]interface{}, len(obj))
	for k, v := range obj {
		if _, known := elem.Schema[k]; !known {
			tflog.Debug(ctx, fmt.Sprintf("Ignoring field %q of zone setting %q, not in schema", k, id))
			continue
		}
		filtered[k] = v
	}
	return filtered
}

func settingInSchema(val string) bool {
	for k := range resourceCloudflareZoneSettingsSchema {
		if val == k {
			return true
		}
	}
	return false
}

func flattenReadOnlyZoneSettings(ctx context.Context, settings []cloudflare.ZoneSetting) []string {
	ids := make([]string, 0)
	for _, zs := range settings {
		if !zs.Editable {
			ids = append(ids, zs.ID)
		}
	}
	tflog.Debug(ctx, fmt.Sprintf("Flattened Cloudflare Read Only Zone Settings: %#v", ids))

	return ids
}

// readOnlyZoneSettingKey maps a readonly_settings entry (the API's setting ID) to its schema key.
func readOnlyZoneSettingKey(id string) string {
	if id == "0rtt" {
		return "zero_rtt"
	}
	return id
}

// withReadOnlyZoneSettingKeys adds the schema keys of earlier read-only settings to keys, in schema
// key order.
func withReadOnlyZoneSettingKeys(keys, readOnly []string) []string {
	out := make([]string, 0, len(keys)+len(readOnly))
	for _, k := range sortedZoneSettingKeys() {
		if contains(keys, k) {
			out = append(out, k)
			continue
		}
		for _, id := range readOnly {
			if readOnlyZoneSettingKey(id) == k {
				out = append(out, k)
				break
			}
		}
	}
	return out
}

// mergeReadOnlyZoneSettings keeps earlier read-only entries for settings that weren't fetched, so the
// full list Create stores doesn't shrink on every Read, and takes the rest from what was just read.
func mergeReadOnlyZoneSettings(previous, fetchedKeys, fetchedReadOnly []string) []string {
	merged := make([]string, 0, len(previous)+len(fetchedReadOnly))
	for _, id := range previous {
		if !contains(fetchedKeys, readOnlyZoneSettingKey(id)) {
			merged = append(merged, id)
		}
	}
	return append(merged, fetchedReadOnly...)
}

// updateSingleZoneSettings writes each setting with PATCH /zones/{zone_id}/settings/{setting_id}, in
// the order given. universal_ssl must already be removed (updateUniversalSSLSetting).
//
// The batch endpoint validated all changes together; one PATCH at a time exposes every intermediate
// state, so a setting that depends on another (min_tls_version 1.3 needs tls_1_3 on) can be rejected
// if it's written first. A write the API rejects as invalid (cloudflare.RequestError: 400, 409, 422)
// is retried after the rest, for as long as each pass writes something. Other errors aren't retried
// here: cloudflare-go already retries 429 and 5xx, and 401, 403 and 404 won't fix themselves.
//
// Unlike the batch endpoint, the writes aren't all-or-nothing, so the error names every setting that
// failed and says how many others were applied.
func updateSingleZoneSettings(ctx context.Context, zoneSettings []cloudflare.ZoneSetting, client *cloudflare.API, zoneID string) error {
	var failures []error
	pending := zoneSettings
	for len(pending) > 0 {
		var retry []cloudflare.ZoneSetting
		var retryErrs []error
		written := 0
		for _, setting := range pending {
			_, err := client.UpdateZoneSetting(ctx, cloudflare.ZoneIdentifier(zoneID), cloudflare.UpdateZoneSettingParams{
				Name:  setting.ID,
				Value: setting.Value,
			})
			if err == nil {
				written++
				continue
			}
			wrapped := errors.Wrap(err, fmt.Sprintf("Error updating setting %q for zone %q", setting.ID, zoneID))
			var invalid *cloudflare.RequestError
			if errors.As(err, &invalid) {
				retry = append(retry, setting)
				retryErrs = append(retryErrs, wrapped)
			} else {
				failures = append(failures, wrapped)
			}
		}
		if written == 0 {
			failures = append(failures, retryErrs...)
			break
		}
		if len(retry) > 0 {
			tflog.Debug(ctx, fmt.Sprintf("retrying %d zone settings for zone %q after the rest were written", len(retry), zoneID))
		}
		pending = retry
	}
	if len(failures) == 0 {
		return nil
	}
	return fmt.Errorf("%d of %d zone settings failed to update for zone %q, and the other %d were applied: %w",
		len(failures), len(zoneSettings), zoneID, len(zoneSettings)-len(failures), stderrors.Join(failures...))
}

func updateUniversalSSLSetting(ctx context.Context, zoneSettings []cloudflare.ZoneSetting, client *cloudflare.API, zoneID string) ([]cloudflare.ZoneSetting, error) {
	indexToCut := -1
	for i, setting := range zoneSettings {
		// Skipping USSL Update if value is empty, especially when we are reverting to the initial state and we did not had the information
		if setting.ID == "universal_ssl" {
			if setting.Value.(string) != "" {
				_, err := client.EditUniversalSSLSetting(ctx, zoneID, cloudflare.UniversalSSLSetting{Enabled: boolFromString(setting.Value.(string))})
				if err != nil {
					return zoneSettings, err
				}
			}
			indexToCut = i
		}
	}

	if indexToCut != -1 {
		zoneSettings = append(zoneSettings[:indexToCut], zoneSettings[indexToCut+1:]...)
	}

	return zoneSettings, nil
}

func resourceCloudflareZoneSettingsOverrideUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*cloudflare.API)

	if keys, ok := configuredZoneSettingKeysFromConfig(d); ok {
		if err := d.Set("configured_settings", keys); err != nil {
			return diag.FromErr(err)
		}
	}

	if cfg, ok := d.GetOkExists("settings"); ok && cfg != nil && len(cfg.([]interface{})) > 0 {
		readOnlySettings := expandInterfaceToStringList(d.Get("readonly_settings"))
		zoneSettings, err := expandOverriddenZoneSettings(d, "settings", readOnlySettings)
		if err != nil {
			return diag.FromErr(err)
		}

		tflog.Debug(ctx, fmt.Sprintf("Cloudflare Zone Settings update configuration: %#v", zoneSettings))

		if zoneSettings, err = updateUniversalSSLSetting(ctx, zoneSettings, client, d.Id()); err != nil {
			return diag.FromErr(err)
		}

		if err = updateSingleZoneSettings(ctx, zoneSettings, client, d.Id()); err != nil {
			return diag.FromErr(err)
		}
	}

	return resourceCloudflareZoneSettingsOverrideRead(ctx, d, meta)
}

func expandOverriddenZoneSettings(d *schema.ResourceData, settingsKey string, readOnlySettings []string) ([]cloudflare.ZoneSetting, error) {
	zoneSettings := make([]cloudflare.ZoneSetting, 0)

	keyFormat := fmt.Sprintf("%s.0.%%s", settingsKey)

	// Writing tls_1_3 resets 0-RTT, so a configured zero_rtt is written again after it (zero_rtt sorts
	// after tls_1_3) even when only tls_1_3 changed. Otherwise the next plan shows zero_rtt drift.
	// State can't say whether zero_rtt is configured (see configuredZoneSettingKeysFromConfig).
	configured, ok := configuredZoneSettingKeysFromConfig(d)
	rewriteZeroRTT := ok && contains(configured, "zero_rtt") && d.HasChange(fmt.Sprintf(keyFormat, "tls_1_3"))

	for _, k := range sortedZoneSettingKeys() {
		// we only update if the user set the value non-empty before, and its different from the read value
		// note that if user removes an attribute, we don't do anything
		if settingValue, ok := d.GetOkExists(fmt.Sprintf(keyFormat, k)); ok && (d.HasChange(fmt.Sprintf(keyFormat, k)) || (k == "zero_rtt" && rewriteZeroRTT)) {
			zoneSettingValue, err := expandZoneSetting(d, keyFormat, k, settingValue, readOnlySettings)
			if err != nil {
				return zoneSettings, err
			}

			// Remap zero_rtt key back to Cloudflare's setting name, 0rtt
			if k == "zero_rtt" {
				k = "0rtt"
			}

			if zoneSettingValue != nil {
				newZoneSetting := cloudflare.ZoneSetting{
					ID:    k,
					Value: zoneSettingValue,
				}
				zoneSettings = append(zoneSettings, newZoneSetting)
			}
		}
	}
	return zoneSettings, nil
}

func expandZoneSetting(d *schema.ResourceData, keyFormatString, k string, settingValue interface{}, readOnlySettings []string) (interface{}, error) {
	if contains(readOnlySettings, k) {
		return nil, fmt.Errorf("invalid zone setting %q (value: %v) found - cannot be set as it is read only", k, settingValue)
	}

	var zoneSettingValue interface{}
	switch k {
	case "webp":
		{
			// only ever set webp if polish is on
			polishKey := fmt.Sprintf(keyFormatString, "polish")
			polish := d.Get(polishKey).(string)

			if polish != "" && polish != "off" {
				zoneSettingValue = settingValue
			}
		}
	case "nel":
	case "aegis":
		{
			listValue := settingValue.([]interface{})
			if len(listValue) > 0 && listValue != nil {
				zoneSettingValue = listValue[0].(map[string]interface{})
			}
		}
	case "security_header":
		{
			listValue := settingValue.([]interface{})
			if len(listValue) > 0 && listValue != nil {
				zoneSettingValue = map[string]interface{}{
					"strict_transport_security": listValue[0].(map[string]interface{}),
				}
			}
		}
	default:
		{
			zoneSettingValue = settingValue
		}
	}
	return zoneSettingValue, nil
}

func resourceCloudflareZoneSettingsOverrideDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*cloudflare.API)

	if cfg, ok := d.GetOkExists("settings"); ok && cfg != nil && len(cfg.([]interface{})) > 0 {
		readOnlySettings := expandInterfaceToStringList(d.Get("readonly_settings"))

		zoneSettings, err := expandRevertibleZoneSettings(d, readOnlySettings)
		if err != nil {
			return diag.FromErr(err)
		}

		tflog.Debug(ctx, fmt.Sprintf("Reverting Cloudflare Zone Settings to initial settings with update configuration: %#v", zoneSettings))

		if zoneSettings, err = updateUniversalSSLSetting(ctx, zoneSettings, client, d.Id()); err != nil {
			return diag.FromErr(err)
		}

		if err = updateSingleZoneSettings(ctx, zoneSettings, client, d.Id()); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func expandRevertibleZoneSettings(d *schema.ResourceData, readOnlySettings []string) ([]cloudflare.ZoneSetting, error) {
	zoneSettings := make([]cloudflare.ZoneSetting, 0)

	keyFormat := fmt.Sprintf("%s.0.%%s", "initial_settings")

	// Reverting tls_1_3 resets 0-RTT, so turn a configured zero_rtt back on after it if it was on initially.
	configured := expandInterfaceToStringList(d.Get("configured_settings"))
	rewriteZeroRTT := contains(configured, "zero_rtt") &&
		!contains(readOnlySettings, "0rtt") &&
		d.Get("initial_settings.0.zero_rtt") == "on" &&
		zoneSettingNeedsRevert(d, "tls_1_3")

	for _, k := range sortedZoneSettingKeys() {
		initialVal := d.Get(fmt.Sprintf("initial_settings.0.%s", k))
		// if the value was never set we don't need to revert it
		revert := zoneSettingNeedsRevert(d, k) || (k == "zero_rtt" && rewriteZeroRTT)

		if k == "zero_rtt" {
			k = "0rtt"
		}

		if revert {
			zoneSettingValue, err := expandZoneSetting(d, keyFormat, k, initialVal, readOnlySettings)
			if err != nil {
				return zoneSettings, err
			}

			if zoneSettingValue != nil {
				newZoneSetting := cloudflare.ZoneSetting{
					ID:    k,
					Value: zoneSettingValue,
				}
				zoneSettings = append(zoneSettings, newZoneSetting)
			}
		}
	}
	return zoneSettings, nil
}

func schemaValueEquals(a, b interface{}) bool {
	// this is the same equality check used in d.HasChange

	// If the type implements the Equal interface, then call that
	// instead of just doing a reflect.DeepEqual. An example where this is
	// needed is *Set
	if eq, ok := a.(schema.Equal); ok {
		return eq.Equal(b)
	}

	return reflect.DeepEqual(a, b)
}
