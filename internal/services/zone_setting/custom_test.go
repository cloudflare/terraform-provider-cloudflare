package zone_setting

import (
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A disabled aegis comes back from GET as {"enabled": false}, with no pool_id.
// A config that keeps pool_id while enabled = false must plan no change.
func TestKeepDisabledAegis(t *testing.T) {
	const otherPoolID = "fedcba9876543210fedcba9876543210"
	off := func() ZoneSettingModel {
		return settingModel("aegis", objectValue(t, map[string]attr.Value{
			"enabled": types.BoolValue(false),
		}))
	}
	aegis := func(enabled *bool, poolID string) ZoneSettingModel {
		attrs := map[string]attr.Value{"pool_id": types.StringValue(poolID)}
		if enabled != nil {
			attrs["enabled"] = types.BoolValue(*enabled)
		}
		return settingModel("aegis", objectValue(t, attrs))
	}
	on, disabled := true, false

	testCases := map[string]struct {
		plan  ZoneSettingModel
		state ZoneSettingModel
		want  bool
	}{
		"off, config off with the same pool_id": {
			plan:  aegis(&disabled, testPoolID),
			state: off(),
			want:  true,
		},
		"off, config off with another pool_id": {
			plan:  aegis(&disabled, otherPoolID),
			state: off(),
			want:  true,
		},
		"on, config off": {
			plan:  aegis(&disabled, testPoolID),
			state: aegis(&on, testPoolID),
			want:  false,
		},
		"off, config on": {
			plan:  aegis(&on, testPoolID),
			state: off(),
			want:  false,
		},
		"off, config without enabled": {
			plan:  aegis(nil, testPoolID),
			state: off(),
			want:  false,
		},
		"off, value unknown at plan time": {
			plan:  settingModel("aegis", customfield.NormalizedDynamicValue{Dynamic: types.DynamicUnknown()}),
			state: off(),
			want:  false,
		},
		"off, top-level enabled configured to differ": {
			plan: func() ZoneSettingModel {
				m := aegis(&disabled, testPoolID)
				m.Enabled = types.BoolValue(true)
				return m
			}(),
			state: func() ZoneSettingModel {
				m := off()
				m.Enabled = types.BoolValue(false)
				return m
			}(),
			want: false,
		},
		"another setting": {
			plan: settingModel("nel", objectValue(t, map[string]attr.Value{
				"enabled": types.BoolValue(false),
			})),
			state: settingModel("nel", objectValue(t, map[string]attr.Value{
				"enabled": types.BoolValue(false),
			})),
			want: false,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			if got := keepDisabledAegis(tc.plan, tc.state); got != tc.want {
				t.Errorf("keepDisabledAegis() = %v, want %v", got, tc.want)
			}
		})
	}
}
