package custom_hostname

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestMarshalJSONForUpdateCustomMetadata(t *testing.T) {
	baseSSL := func() *CustomHostnameSSLModel {
		return &CustomHostnameSSLModel{
			Method:   types.StringValue("txt"),
			Type:     types.StringValue("dv"),
			Wildcard: types.BoolValue(false),
			Settings: &CustomHostnameSSLSettingsModel{
				MinTLSVersion: types.StringValue("1.2"),
			},
		}
	}

	makeMap := func(kv map[string]string) *map[string]types.String {
		m := make(map[string]types.String, len(kv))
		for k, v := range kv {
			m[k] = types.StringValue(v)
		}
		return &m
	}

	tests := []struct {
		name         string
		withSSL      bool
		stateMeta    *map[string]types.String
		planMeta     *map[string]types.String
		wantHasMeta  bool
		wantMetaJSON any // map[string]any or nil (for explicit JSON null)
	}{
		{
			name:        "remove key with unchanged ssl sends full desired map",
			withSSL:     true,
			stateMeta:   makeMap(map[string]string{"_updated_at": "2026-12-05 00:25:42 +0000 UTC", "provisioned_by": "terraform", "target": "app"}),
			planMeta:    makeMap(map[string]string{"provisioned_by": "terraform", "target": "app"}),
			wantHasMeta: true,
			wantMetaJSON: map[string]any{
				"provisioned_by": "terraform",
				"target":         "app",
			},
		},
		{
			name:        "remove key without ssl sends full desired map",
			withSSL:     false,
			stateMeta:   makeMap(map[string]string{"extra_key": "remove-me", "provisioned_by": "terraform", "target": "app"}),
			planMeta:    makeMap(map[string]string{"provisioned_by": "terraform", "target": "app"}),
			wantHasMeta: true,
			wantMetaJSON: map[string]any{
				"provisioned_by": "terraform",
				"target":         "app",
			},
		},
		{
			name:        "add key with unchanged ssl sends full desired map",
			withSSL:     true,
			stateMeta:   makeMap(map[string]string{"provisioned_by": "terraform"}),
			planMeta:    makeMap(map[string]string{"provisioned_by": "terraform", "target": "app"}),
			wantHasMeta: true,
			wantMetaJSON: map[string]any{
				"provisioned_by": "terraform",
				"target":         "app",
			},
		},
		{
			name:        "modify key with unchanged ssl sends full desired map",
			withSSL:     true,
			stateMeta:   makeMap(map[string]string{"provisioned_by": "terraform", "target": "old"}),
			planMeta:    makeMap(map[string]string{"provisioned_by": "terraform", "target": "new"}),
			wantHasMeta: true,
			wantMetaJSON: map[string]any{
				"provisioned_by": "terraform",
				"target":         "new",
			},
		},
		{
			name:        "unchanged metadata is omitted from patch",
			withSSL:     true,
			stateMeta:   makeMap(map[string]string{"provisioned_by": "terraform", "target": "app"}),
			planMeta:    makeMap(map[string]string{"provisioned_by": "terraform", "target": "app"}),
			wantHasMeta: false,
		},
		{
			name:         "clear metadata to empty map sends empty object",
			withSSL:      true,
			stateMeta:    makeMap(map[string]string{"provisioned_by": "terraform"}),
			planMeta:     makeMap(map[string]string{}),
			wantHasMeta:  true,
			wantMetaJSON: map[string]any{},
		},
		{
			name:         "remove metadata attribute sends explicit null",
			withSSL:      true,
			stateMeta:    makeMap(map[string]string{"provisioned_by": "terraform"}),
			planMeta:     nil,
			wantHasMeta:  true,
			wantMetaJSON: nil,
		},
		{
			name:        "both nil omits custom_metadata",
			withSSL:     true,
			stateMeta:   nil,
			planMeta:    nil,
			wantHasMeta: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := CustomHostnameModel{
				ZoneID:         types.StringValue("023e105f4ecef8ad9ca31a8372d0c353"),
				Hostname:       types.StringValue("app.example.com"),
				CustomMetadata: tc.stateMeta,
			}
			plan := CustomHostnameModel{
				ZoneID:         types.StringValue("023e105f4ecef8ad9ca31a8372d0c353"),
				Hostname:       types.StringValue("app.example.com"),
				CustomMetadata: tc.planMeta,
			}
			if tc.withSSL {
				state.SSL = baseSSL()
				plan.SSL = baseSSL()
			}

			raw, err := plan.MarshalJSONForUpdate(state)
			if err != nil {
				t.Fatalf("MarshalJSONForUpdate() error = %v", err)
			}

			var body map[string]any
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatalf("json.Unmarshal(%s) error = %v", raw, err)
			}

			if _, hasSSL := body["ssl"]; hasSSL {
				t.Errorf("PATCH unexpectedly included ssl: %s", raw)
			}

			gotMeta, hasMeta := body["custom_metadata"]
			if hasMeta != tc.wantHasMeta {
				t.Fatalf("has custom_metadata = %v, want %v (raw: %s)", hasMeta, tc.wantHasMeta, raw)
			}
			if tc.wantHasMeta && !reflect.DeepEqual(gotMeta, tc.wantMetaJSON) {
				t.Errorf("custom_metadata = %#v, want %#v (raw: %s)", gotMeta, tc.wantMetaJSON, raw)
			}
		})
	}
}
