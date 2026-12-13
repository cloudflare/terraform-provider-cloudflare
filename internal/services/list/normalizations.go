package list

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// normalizeListItems nullifies empty nested objects on list items returned by the
// API. When a list is of kind "ip", the API returns each item with hostname and
// redirect as empty objects ({}) rather than null. Terraform's Set type uses
// structural equality for element identity, so a known object with all-null
// attributes is not equal to a null object. This causes "Provider produced
// inconsistent result after apply" errors because the planned set element (with
// null hostname/redirect) cannot be correlated with the actual set element (with
// known-but-empty hostname/redirect).
//
// This function normalizes the API response so that empty nested objects are
// stored as null in state, matching what the user wrote in their configuration.
func normalizeListItems(ctx context.Context, items []ListItemModel) {
	for i := range items {
		items[i].Hostname = customfield.NullifyEmptyObject(ctx, items[i].Hostname)
		items[i].Redirect = customfield.NullifyEmptyObject(ctx, items[i].Redirect)
	}
}

// keepEmptyDescription keeps a configured description = "" through a refresh.
// The Lists API leaves an empty description out of its responses, so the
// refresh decodes it as null, and a config of "" would plan an update on every
// run. Only a null is replaced, so a description set outside Terraform still
// shows as drift.
func keepEmptyDescription(description *types.String, prior types.String) {
	if description.IsNull() && !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
		*description = prior
	}
}
