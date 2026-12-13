// This file is intentionally NOT code-generated.

package origin_ca_certificate

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"math"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var requestedValidityDays = []float64{7, 30, 90, 365, 730, 1095, 5475}

// The API returns requested_validity only from Create. When state has no value,
// as after an import, recover it from the certificate's validity period, which
// certificateapi picks by the requested number of days. Leave it null when the
// period doesn't round to a permitted value.
func requestedValidityFromState(state types.Float64, certificate types.String) types.Float64 {
	if !state.IsNull() && !state.IsUnknown() {
		return state
	}
	block, _ := pem.Decode([]byte(certificate.ValueString()))
	if block == nil {
		return state
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return state
	}
	days := math.Round(cert.NotAfter.Sub(cert.NotBefore).Hours() / 24)
	if !slices.Contains(requestedValidityDays, days) {
		return state
	}
	return types.Float64Value(days)
}

// Every configurable attribute requires replacement, so an existing
// certificate keeps its requested_validity unless the config sets one. Without
// this, the schema default plans 5475 over the state value, as an in-place
// update that Update can't apply.
func modifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	validity := path.Root("requested_validity")
	var configValidity, stateValidity, planValidity types.Float64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, validity, &configValidity)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, validity, &stateValidity)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, validity, &planValidity)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !configValidity.IsNull() || planValidity.Equal(stateValidity) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, validity, stateValidity)...)

	if sameInPlanAndState[types.String](ctx, req, "csr") &&
		sameInPlanAndState[types.String](ctx, req, "request_type") &&
		sameInPlanAndState[types.List](ctx, req, "hostnames") {
		for _, name := range []string{"certificate", "expires_on"} {
			var value types.String
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(name), &value)...)
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(name), value)...)
		}
		var revokedAt timetypes.RFC3339
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("revoked_at"), &revokedAt)...)
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("revoked_at"), revokedAt)...)
	}
}

func sameInPlanAndState[T attr.Value](ctx context.Context, req resource.ModifyPlanRequest, name string) bool {
	var planned, prior T
	if req.Plan.GetAttribute(ctx, path.Root(name), &planned).HasError() ||
		req.State.GetAttribute(ctx, path.Root(name), &prior).HasError() {
		return false
	}
	return planned.Equal(prior)
}
