package dns_record_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/dns_record"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const proxiableTimestamp = "2026-11-20T10:00:00Z"

func proxiableModel(ctx context.Context) dns_record.DNSRecordModel {
	return dns_record.DNSRecordModel{
		ID:         types.StringValue("record-id"),
		ZoneID:     types.StringValue("zone-id"),
		Name:       types.StringValue("proxiable-test.example.com"),
		Type:       types.StringValue("A"),
		Content:    types.StringValue("100.64.0.10"),
		Proxied:    types.BoolValue(false),
		TTL:        types.Float64Value(1),
		Tags:       customfield.NewSetMust[types.String](ctx, nil),
		Settings:   customfield.NullObject[dns_record.DNSRecordSettingsModel](ctx),
		CreatedOn:  timetypes.NewRFC3339ValueMust(proxiableTimestamp),
		ModifiedOn: timetypes.NewRFC3339ValueMust(proxiableTimestamp),
		Proxiable:  types.BoolValue(false),
		Meta:       jsontypes.NewNormalizedValue("{}"),
	}
}

// The API derives proxiable from name, type and content. Copying it from state
// when one of them changes plans the old value, and the apply then fails with
// "Provider produced inconsistent result after apply" (GH-7483).
func TestDNSRecordModifyPlan_ProxiableUnknownWhenNameTypeOrContentChanges(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name        string
		state       func(*dns_record.DNSRecordModel)
		plan        func(*dns_record.DNSRecordModel)
		wantUnknown bool
	}{
		{
			name: "content_cgnat_to_public",
			plan: func(m *dns_record.DNSRecordModel) {
				m.Content = types.StringValue("203.0.113.10")
				m.Proxied = types.BoolValue(true)
			},
			wantUnknown: true,
		},
		{
			name: "content_public_to_cgnat",
			state: func(m *dns_record.DNSRecordModel) {
				m.Content = types.StringValue("203.0.113.10")
				m.Proxied = types.BoolValue(true)
				m.Proxiable = types.BoolValue(true)
			},
			plan: func(m *dns_record.DNSRecordModel) {
				m.Content = types.StringValue("100.64.0.10")
				m.Proxied = types.BoolValue(false)
			},
			wantUnknown: true,
		},
		{
			name:        "content_unknown",
			plan:        func(m *dns_record.DNSRecordModel) { m.Content = types.StringUnknown() },
			wantUnknown: true,
		},
		{
			name:        "type_change",
			plan:        func(m *dns_record.DNSRecordModel) { m.Type = types.StringValue("TXT") },
			wantUnknown: true,
		},
		{
			name:        "name_change",
			plan:        func(m *dns_record.DNSRecordModel) { m.Name = types.StringValue("other.example.com") },
			wantUnknown: true,
		},
		{
			name:        "ttl_only",
			plan:        func(m *dns_record.DNSRecordModel) { m.TTL = types.Float64Value(600) },
			wantUnknown: false,
		},
		{
			name: "cname_case_only",
			state: func(m *dns_record.DNSRecordModel) {
				m.Type = types.StringValue("CNAME")
				m.Content = types.StringValue("target.example.net")
				m.Proxiable = types.BoolValue(true)
			},
			plan: func(m *dns_record.DNSRecordModel) {
				m.Content = types.StringValue("Target.Example.net.")
				m.TTL = types.Float64Value(600)
			},
			wantUnknown: false,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			stateModel := proxiableModel(ctx)
			if tt.state != nil {
				tt.state(&stateModel)
			}
			state := tfsdk.State{Schema: dns_record.ResourceSchema(ctx)}
			if diags := state.Set(ctx, &stateModel); diags.HasError() {
				t.Fatalf("set state: %v", diags)
			}

			planModel := stateModel
			tt.plan(&planModel)
			planModel.ModifiedOn = timetypes.NewRFC3339Unknown()
			planModel.Proxiable = types.BoolUnknown()
			plan := tfsdk.Plan{Schema: dns_record.ResourceSchema(ctx)}
			if diags := plan.Set(ctx, &planModel); diags.HasError() {
				t.Fatalf("set plan: %v", diags)
			}

			resp := &resource.ModifyPlanResponse{Plan: plan}
			dns_record.NewResource().(*dns_record.DNSRecordResource).ModifyPlan(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("modify plan: %v", resp.Diagnostics)
			}

			var got dns_record.DNSRecordModel
			if diags := resp.Plan.Get(ctx, &got); diags.HasError() {
				t.Fatalf("get plan: %v", diags)
			}
			if tt.wantUnknown {
				if !got.Proxiable.IsUnknown() {
					t.Errorf("proxiable = %s, want unknown", got.Proxiable)
				}
				return
			}
			if !got.Proxiable.Equal(stateModel.Proxiable) {
				t.Errorf("proxiable = %s, want %s from state", got.Proxiable, stateModel.Proxiable)
			}
		})
	}
}
