package zone_setting

import (
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const testPoolID = "0123456789abcdef0123456789abcdef"

func object(t *testing.T, attrs map[string]attr.Value) types.Object {
	t.Helper()
	attrTypes := make(map[string]attr.Type, len(attrs))
	for k, v := range attrs {
		attrTypes[k] = v.Type(t.Context())
	}
	obj, diags := types.ObjectValue(attrTypes, attrs)
	if diags.HasError() {
		t.Fatalf("building object value: %v", diags)
	}
	return obj
}

func objectValue(t *testing.T, attrs map[string]attr.Value) customfield.NormalizedDynamicValue {
	t.Helper()
	return customfield.RawNormalizedDynamicValueFrom(object(t, attrs))
}

func stringValue(s string) customfield.NormalizedDynamicValue {
	return customfield.RawNormalizedDynamicValueFrom(types.StringValue(s))
}

func settingModel(settingID string, value customfield.NormalizedDynamicValue) ZoneSettingModel {
	return ZoneSettingModel{
		ID:        types.StringValue(settingID),
		SettingID: types.StringValue(settingID),
		ZoneID:    types.StringValue("0da42c8d2132a9ddaf714f9e7c920711"),
		Value:     value,
		Enabled:   types.BoolUnknown(),
	}
}

func assertUpdateBody(t *testing.T, plan, state ZoneSettingModel, want string) {
	t.Helper()
	got, err := plan.MarshalJSONForUpdate(state)
	if err != nil {
		t.Fatalf("MarshalJSONForUpdate: %v", err)
	}
	if string(got) != want {
		t.Errorf("MarshalJSONForUpdate() = %s, want %s", got, want)
	}
}

// The API omits pool_id from aegis once it is disabled, so a config that still
// sets pool_id plans a change to pool_id only. The update must still send
// enabled=false: cache-rule-api treats a value without enabled as "turn aegis
// on" (see custom.go).
func TestMarshalJSONForUpdate_AegisSendsUnchangedKeys(t *testing.T) {
	plan := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"enabled": types.BoolValue(false),
		"pool_id": types.StringValue(testPoolID),
	}))
	state := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"enabled": types.BoolValue(false),
	}))

	assertUpdateBody(t, plan, state, `{"value":{"enabled":false,"pool_id":"`+testPoolID+`"}}`)
}

func TestMarshalJSONForUpdate_AegisDisable(t *testing.T) {
	plan := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"enabled": types.BoolValue(false),
		"pool_id": types.StringValue(testPoolID),
	}))
	state := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"enabled": types.BoolValue(true),
		"pool_id": types.StringValue(testPoolID),
	}))

	assertUpdateBody(t, plan, state, `{"value":{"enabled":false,"pool_id":"`+testPoolID+`"}}`)
}

// A config without enabled sends only pool_id. A merge patch sends
// "enabled":null for the key that only state has, which cache-rule-api
// rejects with "the pool_id can not be empty".
func TestMarshalJSONForUpdate_AegisWithoutEnabled(t *testing.T) {
	plan := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"pool_id": types.StringValue(testPoolID),
	}))
	state := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"enabled": types.BoolValue(true),
		"pool_id": types.StringValue(testPoolID),
	}))

	assertUpdateBody(t, plan, state, `{"value":{"pool_id":"`+testPoolID+`"}}`)
}

// Turning aegis on from off. The API's state for a disabled aegis has no
// pool_id key.
func TestMarshalJSONForUpdate_AegisEnable(t *testing.T) {
	plan := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"enabled": types.BoolValue(true),
		"pool_id": types.StringValue(testPoolID),
	}))
	state := settingModel("aegis", objectValue(t, map[string]attr.Value{
		"enabled": types.BoolValue(false),
	}))

	assertUpdateBody(t, plan, state, `{"value":{"enabled":true,"pool_id":"`+testPoolID+`"}}`)
}

func TestMarshalJSONForUpdate_ScalarValue(t *testing.T) {
	plan := settingModel("always_use_https", stringValue("on"))
	state := settingModel("always_use_https", stringValue("off"))

	assertUpdateBody(t, plan, state, `{"value":"on"}`)
}

// ssl_recommender is the setting that takes the top-level enabled field. It
// keeps the merge patch, so only the changed field is sent.
func TestMarshalJSONForUpdate_EnabledField(t *testing.T) {
	plan := settingModel("ssl_recommender", stringValue("on"))
	plan.Enabled = types.BoolValue(true)
	state := settingModel("ssl_recommender", stringValue("on"))
	state.Enabled = types.BoolValue(false)

	assertUpdateBody(t, plan, state, `{"enabled":true}`)
}

// An unconfigured enabled is unknown in the plan and is left out, as on create.
func TestMarshalJSONForUpdate_UnknownEnabledOmitted(t *testing.T) {
	plan := settingModel("ssl_recommender", stringValue("on"))
	state := settingModel("ssl_recommender", stringValue("off"))
	state.Enabled = types.BoolValue(true)

	assertUpdateBody(t, plan, state, `{"value":"on"}`)
}

// automatic_platform_optimization keeps stored keys left out of value
// (speed-worker-config !896), so a change to hostnames alone sends only
// hostnames.
func TestMarshalJSONForUpdate_APOMergePatch(t *testing.T) {
	apo := func(hostname string) customfield.NormalizedDynamicValue {
		hostnames, diags := types.ListValue(types.StringType, []attr.Value{types.StringValue(hostname)})
		if diags.HasError() {
			t.Fatalf("building hostnames: %v", diags)
		}
		return objectValue(t, map[string]attr.Value{
			"cache_by_device_type": types.BoolValue(false),
			"cf":                   types.BoolValue(true),
			"enabled":              types.BoolValue(true),
			"hostnames":            hostnames,
			"wordpress":            types.BoolValue(true),
			"wp_plugin":            types.BoolValue(true),
		})
	}
	plan := settingModel("automatic_platform_optimization", apo("www.example.com"))
	state := settingModel("automatic_platform_optimization", apo("example.com"))

	assertUpdateBody(t, plan, state, `{"value":{"hostnames":["www.example.com"]}}`)
}

// security_header merges value key by key on the API side, so it keeps the
// merge patch and sends only what changed.
func TestMarshalJSONForUpdate_MergePatchForOtherObjectSettings(t *testing.T) {
	hsts := func(maxAge int64) customfield.NormalizedDynamicValue {
		return objectValue(t, map[string]attr.Value{
			"strict_transport_security": object(t, map[string]attr.Value{
				"enabled":            types.BoolValue(true),
				"include_subdomains": types.BoolValue(true),
				"max_age":            types.Int64Value(maxAge),
				"nosniff":            types.BoolValue(true),
				"preload":            types.BoolValue(false),
			}),
		})
	}
	plan := settingModel("security_header", hsts(31536000))
	state := settingModel("security_header", hsts(86400))

	assertUpdateBody(t, plan, state, `{"value":{"strict_transport_security":{"max_age":31536000}}}`)
}
