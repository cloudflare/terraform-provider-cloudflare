package customplanmodifier_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customplanmodifier"
)

type taggedTestModel struct {
	Tags     customfield.Map[types.String] `tfsdk:"tags"`
	TagsEtag types.String                  `tfsdk:"tags_etag"`
}

func taggedTestSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"tags": schema.MapAttribute{
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"tags_etag": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func makeRaw(t *testing.T, ctx context.Context, s schema.Schema, m taggedTestModel) tftypes.Value {
	t.Helper()
	st := tfsdk.State{Schema: s}
	if diags := st.Set(ctx, &m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags)
	}
	return st.Raw
}

func TestUseStateForUnknownUnlessTagsChange(t *testing.T) {
	ctx := context.Background()
	s := taggedTestSchema(ctx)
	nullObj := tftypes.NewValue(s.Type().TerraformType(ctx), nil)

	tagsA := customfield.NewMapMust(ctx, map[string]types.String{"env": types.StringValue("prod")})
	tagsB := customfield.NewMapMust(ctx, map[string]types.String{"env": types.StringValue("staging")})
	tagsEmpty := customfield.NewMapMust(ctx, map[string]types.String{})
	tagsElemUnknown := customfield.NewMapMust(ctx, map[string]types.String{"env": types.StringUnknown()})
	tagsNull := customfield.NullMap[types.String](ctx)
	tagsUnknown := customfield.UnknownMap[types.String](ctx)

	tests := []struct {
		name      string
		configRaw tftypes.Value
		stateRaw  tftypes.Value
		planRaw   tftypes.Value
		stateVal  types.String
		planVal   types.String
		want      types.String
	}{
		{
			name:      "create leaves tags_etag unknown",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsNull, TagsEtag: types.StringNull()}),
			stateRaw:  nullObj,
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsUnknown, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringNull(),
			planVal:   types.StringUnknown(),
			want:      types.StringUnknown(),
		},
		{
			name:      "destroy leaves plan value alone",
			configRaw: nullObj,
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringValue("etag-1")}),
			planRaw:   nullObj,
			stateVal:  types.StringValue("etag-1"),
			planVal:   types.StringNull(),
			want:      types.StringNull(),
		},
		{
			name:      "untagged update preserves null tags_etag",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsNull, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsNull, TagsEtag: types.StringNull()}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsNull, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringNull(),
			planVal:   types.StringUnknown(),
			want:      types.StringNull(),
		},
		{
			name:      "removing tags from config preserves prior tags_etag",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsNull, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringValue("etag-1")}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringValue("etag-1"),
			planVal:   types.StringUnknown(),
			want:      types.StringValue("etag-1"),
		},
		{
			name:      "unchanged tags preserves prior tags_etag",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringValue("etag-1")}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringValue("etag-1"),
			planVal:   types.StringUnknown(),
			want:      types.StringValue("etag-1"),
		},
		{
			name:      "unchanged empty tags preserves prior tags_etag",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsEmpty, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsEmpty, TagsEtag: types.StringValue("etag-0")}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsEmpty, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringValue("etag-0"),
			planVal:   types.StringUnknown(),
			want:      types.StringValue("etag-0"),
		},
		{
			name:      "changed tags leaves tags_etag unknown",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsB, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringValue("etag-1")}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsB, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringValue("etag-1"),
			planVal:   types.StringUnknown(),
			want:      types.StringUnknown(),
		},
		{
			name:      "adding tags to untagged resource leaves tags_etag unknown",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsNull, TagsEtag: types.StringNull()}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringNull(),
			planVal:   types.StringUnknown(),
			want:      types.StringUnknown(),
		},
		{
			name:      "clearing tags with empty map leaves tags_etag unknown",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsEmpty, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringValue("etag-1")}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsEmpty, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringValue("etag-1"),
			planVal:   types.StringUnknown(),
			want:      types.StringUnknown(),
		},
		{
			name:      "unknown tags map leaves tags_etag unknown",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsUnknown, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringValue("etag-1")}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsUnknown, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringValue("etag-1"),
			planVal:   types.StringUnknown(),
			want:      types.StringUnknown(),
		},
		{
			name:      "map with unknown element leaves tags_etag unknown",
			configRaw: makeRaw(t, ctx, s, taggedTestModel{Tags: tagsElemUnknown, TagsEtag: types.StringNull()}),
			stateRaw:  makeRaw(t, ctx, s, taggedTestModel{Tags: tagsA, TagsEtag: types.StringValue("etag-1")}),
			planRaw:   makeRaw(t, ctx, s, taggedTestModel{Tags: tagsElemUnknown, TagsEtag: types.StringUnknown()}),
			stateVal:  types.StringValue("etag-1"),
			planVal:   types.StringUnknown(),
			want:      types.StringUnknown(),
		},
	}

	mod := customplanmodifier.UseStateForUnknownUnlessTagsChange()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := planmodifier.StringRequest{
				Path:       path.Root("tags_etag"),
				Config:     tfsdk.Config{Schema: s, Raw: tc.configRaw},
				State:      tfsdk.State{Schema: s, Raw: tc.stateRaw},
				Plan:       tfsdk.Plan{Schema: s, Raw: tc.planRaw},
				StateValue: tc.stateVal,
				PlanValue:  tc.planVal,
			}
			resp := &planmodifier.StringResponse{PlanValue: tc.planVal}
			mod.PlanModifyString(ctx, req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(tc.want) {
				t.Errorf("PlanValue = %s, want %s", resp.PlanValue, tc.want)
			}
		})
	}
}
