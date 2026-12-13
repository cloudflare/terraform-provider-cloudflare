package zero_trust_tunnel_warp_connector

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Optional time filters must be converted only when set: ValueRFC3339Time
// fails on a null value (APIX-1966).
func TestTimeFiltersToListParams(t *testing.T) {
	timeFilters := []string{"was_active_at", "was_inactive_at"}
	cases := map[string]func(timetypes.RFC3339) (url.Values, diag.Diagnostics){
		"list": func(v timetypes.RFC3339) (url.Values, diag.Diagnostics) {
			m := ZeroTrustTunnelWARPConnectorsDataSourceModel{
				AccountID:     types.StringValue("023e105f4ecef8ad9ca31a8372d0c353"),
				WasActiveAt:   v,
				WasInactiveAt: v,
			}
			params, diags := m.toListParams(context.Background())
			return params.URLQuery(), diags
		},
		"filter": func(v timetypes.RFC3339) (url.Values, diag.Diagnostics) {
			m := ZeroTrustTunnelWARPConnectorDataSourceModel{
				AccountID: types.StringValue("023e105f4ecef8ad9ca31a8372d0c353"),
				Filter: &ZeroTrustTunnelWARPConnectorFindOneByDataSourceModel{
					WasActiveAt:   v,
					WasInactiveAt: v,
				},
			}
			params, diags := m.toListParams(context.Background())
			return params.URLQuery(), diags
		},
	}

	for name, toQuery := range cases {
		t.Run(name+"/null", func(t *testing.T) {
			query, diags := toQuery(timetypes.NewRFC3339Null())
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			for _, filter := range timeFilters {
				if query.Has(filter) {
					t.Errorf("%s = %q, want unset", filter, query.Get(filter))
				}
			}
		})
		t.Run(name+"/set", func(t *testing.T) {
			query, diags := toQuery(timetypes.NewRFC3339TimeValue(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)))
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			for _, filter := range timeFilters {
				if got := query.Get(filter); got != "2026-01-02T03:04:05Z" {
					t.Errorf("%s = %q, want %q", filter, got, "2026-01-02T03:04:05Z")
				}
			}
		})
	}
}
