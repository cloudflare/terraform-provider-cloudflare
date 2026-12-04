package zero_trust_gateway_policy

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type fakePrivateState map[string][]byte

func (f fakePrivateState) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return f[key], nil
}

func (f fakePrivateState) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	if len(value) == 0 {
		delete(f, key)
	} else {
		f[key] = value
	}
	return nil
}

func decodeReadResult(t *testing.T, prior ZeroTrustGatewayPolicyModel, private fakePrivateState, body string) *ZeroTrustGatewayPolicyModel {
	t.Helper()
	env := ZeroTrustGatewayPolicyResultEnvelope{prior}
	if err := apijson.Unmarshal([]byte(body), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	data := &env.Result
	if diags := normalizeReadResult(context.Background(), data, private); diags.HasError() {
		t.Fatalf("normalizeReadResult: %v", diags)
	}
	return data
}

func TestNormalizeReadResult(t *testing.T) {
	t.Run("empty rule_settings becomes null", func(t *testing.T) {
		data := decodeReadResult(t, ZeroTrustGatewayPolicyModel{}, fakePrivateState{}, `{"result":{"name":"x","rule_settings":{}}}`)
		if data.RuleSettings != nil {
			t.Fatalf("rule_settings = %+v, want nil", *data.RuleSettings)
		}
	})

	t.Run("empty rule_settings over an empty object in state becomes null without the flag", func(t *testing.T) {
		prior := ZeroTrustGatewayPolicyModel{RuleSettings: &ZeroTrustGatewayPolicyRuleSettingsModel{}}
		data := decodeReadResult(t, prior, fakePrivateState{}, `{"result":{"name":"x","rule_settings":{}}}`)
		if data.RuleSettings != nil {
			t.Fatalf("rule_settings = %+v, want nil", *data.RuleSettings)
		}
	})

	t.Run("empty rule_settings stays empty when the flag is set", func(t *testing.T) {
		private := fakePrivateState{}
		planned := &ZeroTrustGatewayPolicyModel{RuleSettings: &ZeroTrustGatewayPolicyRuleSettingsModel{}}
		if diags := recordEmptyRuleSettings(context.Background(), private, planned); diags.HasError() {
			t.Fatalf("recordEmptyRuleSettings: %v", diags)
		}
		data := decodeReadResult(t, ZeroTrustGatewayPolicyModel{}, private, `{"result":{"name":"x","rule_settings":{}}}`)
		if data.RuleSettings == nil {
			t.Fatal("rule_settings = nil, want an empty object")
		}
		if !allAttributesNull(*data.RuleSettings) {
			t.Errorf("rule_settings = %+v, want every attribute null", *data.RuleSettings)
		}
	})

	t.Run("schedule and expiration left out over prior state become null", func(t *testing.T) {
		prior := ZeroTrustGatewayPolicyModel{
			Schedule:   &ZeroTrustGatewayPolicyScheduleModel{Mon: types.StringValue("08:00-12:00")},
			Expiration: &ZeroTrustGatewayPolicyExpirationModel{Duration: types.Int64Value(10)},
		}
		data := decodeReadResult(t, prior, fakePrivateState{}, `{"result":{"name":"x","rule_settings":{}}}`)
		if data.Schedule != nil {
			t.Errorf("schedule = %+v, want nil", *data.Schedule)
		}
		if data.Expiration != nil {
			t.Errorf("expiration = %+v, want nil", *data.Expiration)
		}
	})

	t.Run("non-empty rule_settings is kept and durations normalized", func(t *testing.T) {
		data := decodeReadResult(t, ZeroTrustGatewayPolicyModel{}, fakePrivateState{}, `{"result":{"name":"x","rule_settings":{"block_reason":"no","check_session":{"enforce":true,"duration":"24h"}}}}`)
		if data.RuleSettings == nil {
			t.Fatal("rule_settings = nil, want the API value")
		}
		if got := data.RuleSettings.BlockReason.ValueString(); got != "no" {
			t.Errorf("block_reason = %q, want %q", got, "no")
		}
		if got := data.RuleSettings.CheckSession.Duration.ValueString(); got != "24h0m0s" {
			t.Errorf("check_session.duration = %q, want %q", got, "24h0m0s")
		}
	})
}

func TestRecordEmptyRuleSettings(t *testing.T) {
	ctx := context.Background()
	private := fakePrivateState{}
	empty := &ZeroTrustGatewayPolicyModel{RuleSettings: &ZeroTrustGatewayPolicyRuleSettingsModel{}}
	set := &ZeroTrustGatewayPolicyModel{RuleSettings: &ZeroTrustGatewayPolicyRuleSettingsModel{BlockReason: types.StringValue("no")}}

	// Any configured rule_settings is recorded: the API leaves out false and
	// default fields, so a set block can read back with every field null.
	for name, planned := range map[string]*ZeroTrustGatewayPolicyModel{"empty": empty, "set": set} {
		delete(private, emptyRuleSettingsKey)
		recordEmptyRuleSettings(ctx, private, planned)
		if string(private[emptyRuleSettingsKey]) != "true" {
			t.Errorf("flag after %s rule_settings: %q, want true", name, private[emptyRuleSettingsKey])
		}
	}
	private[emptyRuleSettingsKey] = []byte("true")
	recordEmptyRuleSettings(ctx, private, &ZeroTrustGatewayPolicyModel{})
	if _, ok := private[emptyRuleSettingsKey]; ok {
		t.Error("flag after omitted rule_settings still set")
	}
}
