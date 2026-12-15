// This file is intentionally NOT code-generated.

package r2_custom_domain

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/consts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/importpath"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = (*R2CustomDomainResource)(nil)

const (
	importIDFormat                 = "<account_id>/<bucket_name>/<domain>"
	importIDWithJurisdictionFormat = "<account_id>/<bucket_name>/<domain>/<jurisdiction>"
)

// customDomainImportID holds the segments of a cloudflare_r2_custom_domain
// import ID.
type customDomainImportID struct {
	accountID    string
	bucketName   string
	domain       string
	jurisdiction string
}

// parseImportID parses "<account_id>/<bucket_name>/<domain>", or the same
// with a trailing "/<jurisdiction>". Without one, the jurisdiction is
// "default", matching the schema default. The schema accepts any case, so
// the jurisdiction is lowercased to the documented values.
func parseImportID(id string) (customDomainImportID, diag.Diagnostics) {
	parsed := customDomainImportID{jurisdiction: "default"}
	var diags diag.Diagnostics
	switch strings.Count(id, "/") {
	case 2:
		diags = importpath.ParseImportID(id, importIDFormat, &parsed.accountID, &parsed.bucketName, &parsed.domain)
	case 3:
		diags = importpath.ParseImportID(id, importIDWithJurisdictionFormat, &parsed.accountID, &parsed.bucketName, &parsed.domain, &parsed.jurisdiction)
	default:
		diags.AddError("invalid ID", fmt.Sprintf("expected %q or %q, got %q", importIDFormat, importIDWithJurisdictionFormat, id))
		return parsed, diags
	}
	if diags.HasError() {
		return parsed, diags
	}
	if parsed.accountID == "" || parsed.bucketName == "" || parsed.domain == "" || parsed.jurisdiction == "" {
		diags.AddError("invalid ID", fmt.Sprintf("expected %q or %q with no empty segments, got %q", importIDFormat, importIDWithJurisdictionFormat, id))
	}
	parsed.jurisdiction = strings.ToLower(parsed.jurisdiction)
	return parsed, diags
}

// ImportState imports an existing custom domain by account, bucket and
// domain, reading it from the API in the given jurisdiction.
func (r *R2CustomDomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, diags := parseImportID(req.ID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data := new(R2CustomDomainModel)
	data.AccountID = types.StringValue(id.accountID)
	data.BucketName = types.StringValue(id.bucketName)
	data.Domain = types.StringValue(id.domain)
	data.Jurisdiction = types.StringValue(id.jurisdiction)

	res := new(http.Response)
	env := R2CustomDomainResultEnvelope{*data}
	_, err := r.client.R2.Buckets.Domains.Custom.Get(
		ctx,
		id.bucketName,
		id.domain,
		r2.BucketDomainCustomGetParams{
			AccountID: cloudflare.F(id.accountID),
		},
		option.WithHeader(consts.R2JurisdictionHTTPHeaderName, id.jurisdiction),
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		resp.Diagnostics.AddError("failed to read http response", err.Error())
		return
	}
	err = apijson.Unmarshal(bytes, &env)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data = &env.Result

	// A degraded response (see preserveStateOnDegradedResponse) omits
	// zone_name, min_tls and ciphers. Read keeps them from the previous state,
	// but an import has none, so importing it would plan false changes.
	if isDegradedStatusResponse(ctx, data) {
		resp.Diagnostics.AddError(
			"custom domain status is temporarily unavailable",
			fmt.Sprintf("The API returned status \"unknown\" for custom domain %q on R2 bucket %q, which means part of the domain's configuration is temporarily unavailable. Retry the import.", id.domain, id.bucketName),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
