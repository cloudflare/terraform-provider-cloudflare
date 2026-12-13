// This file is intentionally NOT code-generated.

package notification_policy_webhooks

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// redactedURL mirrors the Alert Notification Service display form of a webhook
// url, which is the scheme and host (port kept) followed by "/...". The API
// returns this form because the path and query of a webhook url carry
// credentials. ok is false when the server would not produce a display form.
func redactedURL(configured string) (redacted string, ok bool) {
	u, err := url.ParseRequestURI(configured)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", false
	}
	return u.Scheme + "://" + u.Host + "/...", true
}

// keepConfiguredURL returns prior when the API value is the display form of
// prior, so the configured url stays in state and plans converge. Any other
// API value is returned as is so real drift still shows.
func keepConfiguredURL(prior, api types.String) types.String {
	if prior.IsNull() || prior.IsUnknown() || api.IsNull() || api.IsUnknown() {
		return api
	}
	if redacted, ok := redactedURL(prior.ValueString()); ok && redacted == api.ValueString() {
		return prior
	}
	return api
}

// requiresReplaceUnlessDisplayForm replaces the webhook when its url changes,
// except when state holds the API display form of the configured url. That
// state comes from an import or from a refresh before keepConfiguredURL
// existed. The webhook is unchanged, so it updates in place and Update writes
// the configured url back to state.
func requiresReplaceUnlessDisplayForm() planmodifier.String {
	const description = "Replaces the webhook when url changes, unless state holds the display form of the configured url."
	return stringplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.StateValue.IsNull() || req.StateValue.IsUnknown() {
				resp.RequiresReplace = true
				return
			}
			redacted, ok := redactedURL(req.ConfigValue.ValueString())
			resp.RequiresReplace = !ok || redacted != req.StateValue.ValueString()
		},
		description,
		description,
	)
}
