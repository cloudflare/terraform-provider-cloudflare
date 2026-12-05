package zero_trust_access_application

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// emptyLandingPageDesignKey is the private state key that records an explicit
// landing_page_design = {} in the last applied plan.
const emptyLandingPageDesignKey = "landing_page_design_empty"

// privateState is the part of the framework's resource private state used
// here. The framework's type lives in an internal package.
type privateState interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

type landingPageDesign = customfield.NestedObject[ZeroTrustAccessApplicationLandingPageDesignModel]

// isEmptyLandingPageDesign reports whether design is a known object with every
// field null, as landing_page_design = {} is in config. An unknown field, such
// as one set from a value known only after apply, doesn't count as null.
func isEmptyLandingPageDesign(design landingPageDesign) bool {
	if design.IsNull() || design.IsUnknown() {
		return false
	}
	for _, value := range design.Attributes() {
		if !value.IsNull() {
			return false
		}
	}
	return true
}

// modifyPlanForEmptyLandingPageDesign stops landing_page_design = {} from
// planning the default title on an application whose design has no title.
//
// The service stores the design as sent and reads an unset design back as {}.
// title defaults to "Welcome!", so after an import, or after adding {} to an
// existing application, {} planned + title = "Welcome!" and wrote a title the
// config didn't set. The default still applies when the application is
// created, and whenever the config sets any design field.
func modifyPlanForEmptyLandingPageDesign(ctx context.Context, planApp, stateApp, configApp *ZeroTrustAccessApplicationModel) {
	if stateApp == nil || configApp == nil || !isEmptyLandingPageDesign(configApp.LandingPageDesign) {
		return
	}
	if !stateApp.LandingPageDesign.IsNull() {
		state, diags := stateApp.LandingPageDesign.Value(ctx)
		if diags.HasError() || state == nil || !state.Title.IsNull() {
			return
		}
	}
	planApp.LandingPageDesign = configApp.LandingPageDesign
}

// keepAppliedEmptyLandingPageDesign keeps a planned landing_page_design = {}
// after an update. The service reads it back with every field null, which
// normalizeReadZeroTrustApplicationAPIData turns into null.
func keepAppliedEmptyLandingPageDesign(data, planned *ZeroTrustAccessApplicationModel) {
	if data.LandingPageDesign.IsNull() && isEmptyLandingPageDesign(planned.LandingPageDesign) {
		data.LandingPageDesign = planned.LandingPageDesign
	}
}

// recordEmptyLandingPageDesign stores whether the applied plan set
// landing_page_design = {}, so Read can tell it apart from a config without
// landing_page_design. The service reads both back as {}. State from imports
// and earlier provider versions holds {} for both too, so the flag can't come
// from state. The key is written only when it changes.
func recordEmptyLandingPageDesign(ctx context.Context, private privateState, planned *ZeroTrustAccessApplicationModel) diag.Diagnostics {
	empty := planned != nil && isEmptyLandingPageDesign(planned.LandingPageDesign)
	recorded, diags := private.GetKey(ctx, emptyLandingPageDesignKey)
	if diags.HasError() || empty == (string(recorded) == "true") {
		return diags
	}
	var value []byte
	if empty {
		value = []byte("true")
	}
	diags.Append(private.SetKey(ctx, emptyLandingPageDesignKey, value)...)
	return diags
}

// keepRecordedEmptyLandingPageDesign restores landing_page_design = {} on
// refresh when the last apply planned it and the service still has no design.
func keepRecordedEmptyLandingPageDesign(ctx context.Context, data *ZeroTrustAccessApplicationModel, private privateState) diag.Diagnostics {
	if !data.LandingPageDesign.IsNull() {
		return nil
	}
	recorded, diags := private.GetKey(ctx, emptyLandingPageDesignKey)
	if diags.HasError() || string(recorded) != "true" {
		return diags
	}
	empty, newDiags := customfield.NewObject(ctx, &ZeroTrustAccessApplicationLandingPageDesignModel{})
	diags.Append(newDiags...)
	if !diags.HasError() {
		data.LandingPageDesign = empty
	}
	return diags
}
