// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_txt

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*SecurityTXTResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zone Settings Read",
				"Zone Settings Write",
			},
			MarkdownDescription: "Security.txt configuration for a zone, including vulnerability reporting\ncontacts, disclosure policies, and other information published at\n`/.well-known/security.txt` when enabled.",
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"zone_id": schema.StringAttribute{
				Description:   "Identifier.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"expires": schema.StringAttribute{
				Description: "RFC3339-formatted date and time string indicating the time that, after which, the contents of the security.txt file should be considered stale. It is recommended that this value is less than a year into the future.",
				Required:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"contact": schema.ListAttribute{
				Description: "Methods that researchers should use for reporting vulnerabilities. Can be a URI for an email address, phone number, or URL.",
				Required:    true,
				ElementType: types.StringType,
			},
			"acknowledgments": schema.ListAttribute{
				Description: "Link(s) to a page where security researchers are recognised for their reports.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"canonical": schema.ListAttribute{
				Description: "Canonical URI where the security.txt file is located.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"encryption": schema.ListAttribute{
				Description: "URI(s) pointing to a location where an encryption key that researchers should use for encrypted communications can be retrieved. The key itself must not appear in this field.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"hiring": schema.ListAttribute{
				Description: "Link(s) to any security-related job positions.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"policy": schema.ListAttribute{
				Description: "Link(s) to where a vulnerability disclosure policy is located.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether or not to serve the security.txt file in this zone. If false, security.txt requests will pass through to the origin server.",
				Required:    true,
			},
			"preferred_languages": schema.StringAttribute{
				Description: "Comma-separated list of natural languages that are preferred when submitting security reports. Language codes should be as defined in RFC5646.",
				Computed:    true,
				Optional:    true,
				Default:     stringdefault.StaticString(""),
			},
		},
	}
}

func (r *SecurityTXTResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *SecurityTXTResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
