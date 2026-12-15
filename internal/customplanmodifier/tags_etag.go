package customplanmodifier

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
)

// UseStateForUnknownUnlessTagsChange copies the prior state value of tags_etag
// into the plan on updates whenever tags will not be written to tag-api (tags
// omitted from config or equal to prior state). When tags are created, unknown,
// or changed, tags_etag remains unknown because tag-api returns a new ETag.
func UseStateForUnknownUnlessTagsChange() planmodifier.String {
	return useStateForUnknownUnlessTagsChangeModifier{}
}

type useStateForUnknownUnlessTagsChangeModifier struct{}

func (m useStateForUnknownUnlessTagsChangeModifier) Description(_ context.Context) string {
	return "Preserves the prior state value unless tags change."
}

func (m useStateForUnknownUnlessTagsChangeModifier) MarkdownDescription(_ context.Context) string {
	return "Preserves the prior state value unless tags change."
}

func (m useStateForUnknownUnlessTagsChangeModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// Do nothing on create or destroy.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	// Do nothing if the planned value is already known.
	if !req.PlanValue.IsUnknown() {
		return
	}

	// Do nothing if config or state schemas are absent (for example in unit tests).
	if req.Config.Schema == nil || req.State.Schema == nil {
		return
	}

	var configTags customfield.Map[types.String]
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("tags"), &configTags)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// When tags is omitted from config, Update skips tag-api and preserves state.TagsEtag.
	if configTags.IsNull() {
		resp.PlanValue = req.StateValue
		return
	}

	// Unknown tags may write to tag-api and return a new ETag.
	if configTags.IsUnknown() {
		return
	}

	var stateTags customfield.Map[types.String]
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("tags"), &stateTags)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// When configured tags match prior state, Update skips tag-api and preserves state.TagsEtag.
	if configTags.Equal(stateTags) {
		resp.PlanValue = req.StateValue
	}
}
