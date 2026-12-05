package v500

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// v4 stores an unset description as "". It must migrate to null, or the v5
// Read keeps "" and the first plan after migration sets it to null.
func TestTransformDescription(t *testing.T) {
	tests := []struct {
		name string
		in   types.String
		want types.String
	}{
		{name: "empty", in: types.StringValue(""), want: types.StringNull()},
		{name: "null", in: types.StringNull(), want: types.StringNull()},
		{name: "set", in: types.StringValue("Ops"), want: types.StringValue("Ops")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, diags := Transform(context.Background(), SourceCloudflareNotificationPolicyModel{
				ID:          types.StringValue("p1"),
				AccountID:   types.StringValue("acc"),
				Name:        types.StringValue("policy"),
				AlertType:   types.StringValue("billing_usage_alert"),
				Description: tt.in,
				Enabled:     types.BoolValue(true),
			})
			if diags.HasError() {
				t.Fatal(diags)
			}
			if !got.Description.Equal(tt.want) {
				t.Errorf("description = %v, want %v", got.Description, tt.want)
			}
		})
	}
}
