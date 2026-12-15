// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package radar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apiquery"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/param"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/requestconfig"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
)

// ZeroWireBriefingService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZeroWireBriefingService] method instead.
type ZeroWireBriefingService struct {
	Options []option.RequestOption
}

// NewZeroWireBriefingService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewZeroWireBriefingService(opts ...option.RequestOption) (r *ZeroWireBriefingService) {
	r = &ZeroWireBriefingService{}
	r.Options = opts
	return
}

// Retrieves Cloudforce One's published Zero Wire vulnerability briefings, latest
// update first: what each threat is, why it matters and what to do. `totalCount`
// is how many briefings match the query and filters.
func (r *ZeroWireBriefingService) List(ctx context.Context, query ZeroWireBriefingListParams, opts ...option.RequestOption) (res *ZeroWireBriefingListResponse, err error) {
	var env ZeroWireBriefingListResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	path := "radar/zero_wire/briefings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves a published Zero Wire briefing: its risk, recommended steps,
// Cloudflare product coverage, dated updates and sources.
func (r *ZeroWireBriefingService) Get(ctx context.Context, slug string, opts ...option.RequestOption) (res *ZeroWireBriefingGetResponse, err error) {
	var env ZeroWireBriefingGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if slug == "" {
		err = errors.New("missing required slug parameter")
		return nil, err
	}
	path := fmt.Sprintf("radar/zero_wire/briefings/%s", slug)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type ZeroWireBriefingListResponse struct {
	// A page of briefings, latest update first.
	Briefings []ZeroWireBriefingListResponseBriefing `json:"briefings" api:"required"`
	// Briefings matching the query and filters.
	TotalCount int64                            `json:"totalCount" api:"required"`
	JSON       zeroWireBriefingListResponseJSON `json:"-"`
}

// zeroWireBriefingListResponseJSON contains the JSON metadata for the struct
// [ZeroWireBriefingListResponse]
type zeroWireBriefingListResponseJSON struct {
	Briefings   apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingListResponseJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingListResponseBriefing struct {
	// The CVEs the briefing covers.
	CVEs []string `json:"cves" api:"required"`
	// The latest update, or `lastReviewed` for a briefing without updates. Briefings
	// are sorted by it, newest first.
	DateModified time.Time `json:"dateModified" api:"required" format:"date"`
	// The first update, or `lastReviewed` for a briefing without updates.
	DatePublished time.Time `json:"datePublished" api:"required" format:"date"`
	// When the evidence was last reviewed.
	LastReviewed time.Time `json:"lastReviewed" api:"required" format:"date"`
	// Whether a Cloudflare product mitigates the threat.
	MitigationAvailable bool `json:"mitigationAvailable" api:"required"`
	// The recommended action; the details have its steps. Plain text; paragraphs are
	// separated by a blank line.
	RecommendedAction string `json:"recommendedAction" api:"required"`
	// Why to act. Plain text; paragraphs are separated by a blank line.
	Risk string `json:"risk" api:"required"`
	// The briefing's ID, which never changes once published.
	Slug string `json:"slug" api:"required"`
	// The issue and its direct consequence. Plain text; paragraphs are separated by a
	// blank line.
	Summary string `json:"summary" api:"required"`
	// Topic tags; the CVEs are in `cves`.
	Tags []string `json:"tags" api:"required"`
	// Names the affected product and the issue.
	Title string `json:"title" api:"required"`
	// The reader's main action. Left out when the briefing sets none, or one this API
	// doesn't know yet.
	MainAction ZeroWireBriefingListResponseBriefingsMainAction `json:"mainAction"`
	JSON       zeroWireBriefingListResponseBriefingJSON        `json:"-"`
}

// zeroWireBriefingListResponseBriefingJSON contains the JSON metadata for the
// struct [ZeroWireBriefingListResponseBriefing]
type zeroWireBriefingListResponseBriefingJSON struct {
	CVEs                apijson.Field
	DateModified        apijson.Field
	DatePublished       apijson.Field
	LastReviewed        apijson.Field
	MitigationAvailable apijson.Field
	RecommendedAction   apijson.Field
	Risk                apijson.Field
	Slug                apijson.Field
	Summary             apijson.Field
	Tags                apijson.Field
	Title               apijson.Field
	MainAction          apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *ZeroWireBriefingListResponseBriefing) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingListResponseBriefingJSON) RawJSON() string {
	return r.raw
}

// The reader's main action. Left out when the briefing sets none, or one this API
// doesn't know yet.
type ZeroWireBriefingListResponseBriefingsMainAction string

const (
	ZeroWireBriefingListResponseBriefingsMainActionPatch  ZeroWireBriefingListResponseBriefingsMainAction = "PATCH"
	ZeroWireBriefingListResponseBriefingsMainActionAssess ZeroWireBriefingListResponseBriefingsMainAction = "ASSESS"
	ZeroWireBriefingListResponseBriefingsMainActionUpdate ZeroWireBriefingListResponseBriefingsMainAction = "UPDATE"
	ZeroWireBriefingListResponseBriefingsMainActionReview ZeroWireBriefingListResponseBriefingsMainAction = "REVIEW"
)

func (r ZeroWireBriefingListResponseBriefingsMainAction) IsKnown() bool {
	switch r {
	case ZeroWireBriefingListResponseBriefingsMainActionPatch, ZeroWireBriefingListResponseBriefingsMainActionAssess, ZeroWireBriefingListResponseBriefingsMainActionUpdate, ZeroWireBriefingListResponseBriefingsMainActionReview:
		return true
	}
	return false
}

type ZeroWireBriefingGetResponse struct {
	// The briefing.
	Briefing ZeroWireBriefingGetResponseBriefing `json:"briefing" api:"required"`
	JSON     zeroWireBriefingGetResponseJSON     `json:"-"`
}

// zeroWireBriefingGetResponseJSON contains the JSON metadata for the struct
// [ZeroWireBriefingGetResponse]
type zeroWireBriefingGetResponseJSON struct {
	Briefing    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseJSON) RawJSON() string {
	return r.raw
}

// The briefing.
type ZeroWireBriefingGetResponseBriefing struct {
	// The CVEs the briefing covers.
	CVEs []string `json:"cves" api:"required"`
	// The latest update, or `lastReviewed` for a briefing without updates. Briefings
	// are sorted by it, newest first.
	DateModified time.Time `json:"dateModified" api:"required" format:"date"`
	// The first update, or `lastReviewed` for a briefing without updates.
	DatePublished time.Time `json:"datePublished" api:"required" format:"date"`
	// When the evidence was last reviewed.
	LastReviewed time.Time `json:"lastReviewed" api:"required" format:"date"`
	// Whether a Cloudflare product mitigates the threat.
	MitigationAvailable bool                                                 `json:"mitigationAvailable" api:"required"`
	RecommendedAction   ZeroWireBriefingGetResponseBriefingRecommendedAction `json:"recommendedAction" api:"required"`
	// Why to act. Plain text; paragraphs are separated by a blank line.
	Risk string `json:"risk" api:"required"`
	// The briefing's ID, which never changes once published.
	Slug string `json:"slug" api:"required"`
	// Advisories, CVE records and research behind the briefing.
	Sources []ZeroWireBriefingGetResponseBriefingSource `json:"sources" api:"required"`
	// The issue and its direct consequence. Plain text; paragraphs are separated by a
	// blank line.
	Summary string `json:"summary" api:"required"`
	// Topic tags; the CVEs are in `cves`.
	Tags []string `json:"tags" api:"required"`
	// Names the affected product and the issue.
	Title string `json:"title" api:"required"`
	// Meaningful changes, newest first.
	Updates []ZeroWireBriefingGetResponseBriefingUpdate `json:"updates" api:"required"`
	// The deployments the issue affects. Plain text; paragraphs are separated by a
	// blank line.
	AffectedDeployments string `json:"affectedDeployments"`
	// A related Cloudflare blog post.
	BlogPost ZeroWireBriefingGetResponseBriefingBlogPost `json:"blogPost"`
	// The mechanism and affected scope. Plain text; paragraphs are separated by a
	// blank line.
	Details string `json:"details"`
	// The reader's main action. Left out when the briefing sets none, or one this API
	// doesn't know yet.
	MainAction ZeroWireBriefingGetResponseBriefingMainAction `json:"mainAction"`
	// Left out when the briefing lists no coverage.
	ProductCoverage ZeroWireBriefingGetResponseBriefingProductCoverage `json:"productCoverage"`
	// Cloudflare's approved statement on its own services. Plain text; paragraphs are
	// separated by a blank line.
	ServiceStatus string                                  `json:"serviceStatus"`
	JSON          zeroWireBriefingGetResponseBriefingJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingJSON contains the JSON metadata for the
// struct [ZeroWireBriefingGetResponseBriefing]
type zeroWireBriefingGetResponseBriefingJSON struct {
	CVEs                apijson.Field
	DateModified        apijson.Field
	DatePublished       apijson.Field
	LastReviewed        apijson.Field
	MitigationAvailable apijson.Field
	RecommendedAction   apijson.Field
	Risk                apijson.Field
	Slug                apijson.Field
	Sources             apijson.Field
	Summary             apijson.Field
	Tags                apijson.Field
	Title               apijson.Field
	Updates             apijson.Field
	AffectedDeployments apijson.Field
	BlogPost            apijson.Field
	Details             apijson.Field
	MainAction          apijson.Field
	ProductCoverage     apijson.Field
	ServiceStatus       apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefing) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingRecommendedAction struct {
	// The recommended action. Plain text; paragraphs are separated by a blank line.
	Description string `json:"description" api:"required"`
	// The procedure, in order.
	Steps []ZeroWireBriefingGetResponseBriefingRecommendedActionStep `json:"steps" api:"required"`
	// A read-only assessment task for an AI agent. Plain text; paragraphs are
	// separated by a blank line.
	AssessmentPrompt string                                                   `json:"assessmentPrompt"`
	JSON             zeroWireBriefingGetResponseBriefingRecommendedActionJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingRecommendedActionJSON contains the JSON
// metadata for the struct [ZeroWireBriefingGetResponseBriefingRecommendedAction]
type zeroWireBriefingGetResponseBriefingRecommendedActionJSON struct {
	Description      apijson.Field
	Steps            apijson.Field
	AssessmentPrompt apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingRecommendedAction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingRecommendedActionJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingRecommendedActionStep struct {
	// Sources for the step.
	Links []ZeroWireBriefingGetResponseBriefingRecommendedActionStepsLink `json:"links" api:"required"`
	// One step. Plain text; paragraphs are separated by a blank line.
	Text string                                                       `json:"text" api:"required"`
	JSON zeroWireBriefingGetResponseBriefingRecommendedActionStepJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingRecommendedActionStepJSON contains the JSON
// metadata for the struct
// [ZeroWireBriefingGetResponseBriefingRecommendedActionStep]
type zeroWireBriefingGetResponseBriefingRecommendedActionStepJSON struct {
	Links       apijson.Field
	Text        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingRecommendedActionStep) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingRecommendedActionStepJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingRecommendedActionStepsLink struct {
	// What the link opens.
	Label string `json:"label" api:"required"`
	// The URL.
	URL  string                                                            `json:"url" api:"required"`
	JSON zeroWireBriefingGetResponseBriefingRecommendedActionStepsLinkJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingRecommendedActionStepsLinkJSON contains the
// JSON metadata for the struct
// [ZeroWireBriefingGetResponseBriefingRecommendedActionStepsLink]
type zeroWireBriefingGetResponseBriefingRecommendedActionStepsLinkJSON struct {
	Label       apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingRecommendedActionStepsLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingRecommendedActionStepsLinkJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingSource struct {
	Links []ZeroWireBriefingGetResponseBriefingSourcesLink `json:"links" api:"required"`
	Title string                                           `json:"title" api:"required"`
	// What the source shows. Plain text; paragraphs are separated by a blank line.
	Description string                                        `json:"description"`
	JSON        zeroWireBriefingGetResponseBriefingSourceJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingSourceJSON contains the JSON metadata for the
// struct [ZeroWireBriefingGetResponseBriefingSource]
type zeroWireBriefingGetResponseBriefingSourceJSON struct {
	Links       apijson.Field
	Title       apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingSourceJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingSourcesLink struct {
	// What the link opens.
	Label string `json:"label" api:"required"`
	// The URL.
	URL  string                                             `json:"url" api:"required"`
	JSON zeroWireBriefingGetResponseBriefingSourcesLinkJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingSourcesLinkJSON contains the JSON metadata
// for the struct [ZeroWireBriefingGetResponseBriefingSourcesLink]
type zeroWireBriefingGetResponseBriefingSourcesLinkJSON struct {
	Label       apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingSourcesLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingSourcesLinkJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingUpdate struct {
	// When the change happened.
	Date time.Time `json:"date" api:"required" format:"date"`
	// In text order.
	Links []ZeroWireBriefingGetResponseBriefingUpdatesLink `json:"links" api:"required"`
	// What changed. Plain text; paragraphs are separated by a blank line.
	Text string                                        `json:"text" api:"required"`
	JSON zeroWireBriefingGetResponseBriefingUpdateJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingUpdateJSON contains the JSON metadata for the
// struct [ZeroWireBriefingGetResponseBriefingUpdate]
type zeroWireBriefingGetResponseBriefingUpdateJSON struct {
	Date        apijson.Field
	Links       apijson.Field
	Text        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingUpdate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingUpdateJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingUpdatesLink struct {
	// The exact phrase of the update's `text` the link is on.
	Text string                                             `json:"text" api:"required"`
	URL  string                                             `json:"url" api:"required"`
	JSON zeroWireBriefingGetResponseBriefingUpdatesLinkJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingUpdatesLinkJSON contains the JSON metadata
// for the struct [ZeroWireBriefingGetResponseBriefingUpdatesLink]
type zeroWireBriefingGetResponseBriefingUpdatesLinkJSON struct {
	Text        apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingUpdatesLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingUpdatesLinkJSON) RawJSON() string {
	return r.raw
}

// A related Cloudflare blog post.
type ZeroWireBriefingGetResponseBriefingBlogPost struct {
	// What the link opens.
	Label string `json:"label" api:"required"`
	// The URL.
	URL  string                                          `json:"url" api:"required"`
	JSON zeroWireBriefingGetResponseBriefingBlogPostJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingBlogPostJSON contains the JSON metadata for
// the struct [ZeroWireBriefingGetResponseBriefingBlogPost]
type zeroWireBriefingGetResponseBriefingBlogPostJSON struct {
	Label       apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingBlogPost) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingBlogPostJSON) RawJSON() string {
	return r.raw
}

// The reader's main action. Left out when the briefing sets none, or one this API
// doesn't know yet.
type ZeroWireBriefingGetResponseBriefingMainAction string

const (
	ZeroWireBriefingGetResponseBriefingMainActionPatch  ZeroWireBriefingGetResponseBriefingMainAction = "PATCH"
	ZeroWireBriefingGetResponseBriefingMainActionAssess ZeroWireBriefingGetResponseBriefingMainAction = "ASSESS"
	ZeroWireBriefingGetResponseBriefingMainActionUpdate ZeroWireBriefingGetResponseBriefingMainAction = "UPDATE"
	ZeroWireBriefingGetResponseBriefingMainActionReview ZeroWireBriefingGetResponseBriefingMainAction = "REVIEW"
)

func (r ZeroWireBriefingGetResponseBriefingMainAction) IsKnown() bool {
	switch r {
	case ZeroWireBriefingGetResponseBriefingMainActionPatch, ZeroWireBriefingGetResponseBriefingMainActionAssess, ZeroWireBriefingGetResponseBriefingMainActionUpdate, ZeroWireBriefingGetResponseBriefingMainActionReview:
		return true
	}
	return false
}

// Left out when the briefing lists no coverage.
type ZeroWireBriefingGetResponseBriefingProductCoverage struct {
	// Mitigations keyed by product; a product without any is left out.
	Mitigations  ZeroWireBriefingGetResponseBriefingProductCoverageMitigations  `json:"mitigations" api:"required"`
	CallToAction ZeroWireBriefingGetResponseBriefingProductCoverageCallToAction `json:"callToAction"`
	// How Cloudflare products cover the threat. Plain text; paragraphs are separated
	// by a blank line.
	Text string                                                 `json:"text"`
	JSON zeroWireBriefingGetResponseBriefingProductCoverageJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingProductCoverageJSON contains the JSON
// metadata for the struct [ZeroWireBriefingGetResponseBriefingProductCoverage]
type zeroWireBriefingGetResponseBriefingProductCoverageJSON struct {
	Mitigations  apijson.Field
	CallToAction apijson.Field
	Text         apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingProductCoverage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingProductCoverageJSON) RawJSON() string {
	return r.raw
}

// Mitigations keyed by product; a product without any is left out.
type ZeroWireBriefingGetResponseBriefingProductCoverageMitigations struct {
	WAF  ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAF  `json:"waf"`
	JSON zeroWireBriefingGetResponseBriefingProductCoverageMitigationsJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingProductCoverageMitigationsJSON contains the
// JSON metadata for the struct
// [ZeroWireBriefingGetResponseBriefingProductCoverageMitigations]
type zeroWireBriefingGetResponseBriefingProductCoverageMitigationsJSON struct {
	WAF         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingProductCoverageMitigations) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingProductCoverageMitigationsJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAF struct {
	Rules []ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRule `json:"rules" api:"required"`
	JSON  zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFJSON   `json:"-"`
}

// zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFJSON contains
// the JSON metadata for the struct
// [ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAF]
type zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFJSON struct {
	Rules       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAF) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRule struct {
	// The CVEs the rule covers.
	CVEs []string `json:"cves" api:"required"`
	// As named in the dashboard.
	Name string `json:"name" api:"required"`
	// The plans whose ruleset includes the rule. Empty when unknown.
	Plans []ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlan `json:"plans" api:"required"`
	// The rule's default action, when known.
	DefaultAction ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultAction `json:"defaultAction"`
	JSON          zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRuleJSON           `json:"-"`
}

// zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRuleJSON
// contains the JSON metadata for the struct
// [ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRule]
type zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRuleJSON struct {
	CVEs          apijson.Field
	Name          apijson.Field
	Plans         apijson.Field
	DefaultAction apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRule) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRuleJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlan string

const (
	ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlanFree ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlan = "FREE"
	ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlanPaid ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlan = "PAID"
)

func (r ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlan) IsKnown() bool {
	switch r {
	case ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlanFree, ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesPlanPaid:
		return true
	}
	return false
}

// The rule's default action, when known.
type ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultAction string

const (
	ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultActionBlock ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultAction = "BLOCK"
	ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultActionLog   ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultAction = "LOG"
)

func (r ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultAction) IsKnown() bool {
	switch r {
	case ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultActionBlock, ZeroWireBriefingGetResponseBriefingProductCoverageMitigationsWAFRulesDefaultActionLog:
		return true
	}
	return false
}

type ZeroWireBriefingGetResponseBriefingProductCoverageCallToAction struct {
	// A link per action, such as a dashboard page.
	Links []ZeroWireBriefingGetResponseBriefingProductCoverageCallToActionLink `json:"links" api:"required"`
	// What to check. Plain text; paragraphs are separated by a blank line.
	Description string                                                             `json:"description"`
	JSON        zeroWireBriefingGetResponseBriefingProductCoverageCallToActionJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingProductCoverageCallToActionJSON contains the
// JSON metadata for the struct
// [ZeroWireBriefingGetResponseBriefingProductCoverageCallToAction]
type zeroWireBriefingGetResponseBriefingProductCoverageCallToActionJSON struct {
	Links       apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingProductCoverageCallToAction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingProductCoverageCallToActionJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseBriefingProductCoverageCallToActionLink struct {
	// What the link opens.
	Label string `json:"label" api:"required"`
	// The URL.
	URL  string                                                                 `json:"url" api:"required"`
	JSON zeroWireBriefingGetResponseBriefingProductCoverageCallToActionLinkJSON `json:"-"`
}

// zeroWireBriefingGetResponseBriefingProductCoverageCallToActionLinkJSON contains
// the JSON metadata for the struct
// [ZeroWireBriefingGetResponseBriefingProductCoverageCallToActionLink]
type zeroWireBriefingGetResponseBriefingProductCoverageCallToActionLinkJSON struct {
	Label       apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseBriefingProductCoverageCallToActionLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseBriefingProductCoverageCallToActionLinkJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingListParams struct {
	// Filters briefings covering this CVE.
	Cve param.Field[string] `query:"cve"`
	// Limits the number of briefings returned, up to 100.
	Limit param.Field[int64] `query:"limit"`
	// Filters briefings by the reader's main action.
	MainAction param.Field[[]ZeroWireBriefingListParamsMainAction] `query:"mainAction"`
	// Skips the specified number of objects before fetching the results.
	Offset param.Field[int64] `query:"offset"`
	// Searches briefings' text and tags by meaning and keywords, up to the 50 best
	// matches, before the filters apply. They stay in latest-update order.
	Query param.Field[string] `query:"query"`
	// Filters briefings by topic tag, by name or slug (`Node.js` or `node-js`). Keeps
	// briefings with any of them.
	Tag param.Field[[]string] `query:"tag"`
}

// URLQuery serializes [ZeroWireBriefingListParams]'s query parameters as
// `url.Values`.
func (r ZeroWireBriefingListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type ZeroWireBriefingListParamsMainAction string

const (
	ZeroWireBriefingListParamsMainActionPatch  ZeroWireBriefingListParamsMainAction = "PATCH"
	ZeroWireBriefingListParamsMainActionAssess ZeroWireBriefingListParamsMainAction = "ASSESS"
	ZeroWireBriefingListParamsMainActionUpdate ZeroWireBriefingListParamsMainAction = "UPDATE"
	ZeroWireBriefingListParamsMainActionReview ZeroWireBriefingListParamsMainAction = "REVIEW"
)

func (r ZeroWireBriefingListParamsMainAction) IsKnown() bool {
	switch r {
	case ZeroWireBriefingListParamsMainActionPatch, ZeroWireBriefingListParamsMainActionAssess, ZeroWireBriefingListParamsMainActionUpdate, ZeroWireBriefingListParamsMainActionReview:
		return true
	}
	return false
}

type ZeroWireBriefingListResponseEnvelope struct {
	Result  ZeroWireBriefingListResponse             `json:"result" api:"required"`
	Success bool                                     `json:"success" api:"required"`
	JSON    zeroWireBriefingListResponseEnvelopeJSON `json:"-"`
}

// zeroWireBriefingListResponseEnvelopeJSON contains the JSON metadata for the
// struct [ZeroWireBriefingListResponseEnvelope]
type zeroWireBriefingListResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingListResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingListResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ZeroWireBriefingGetResponseEnvelope struct {
	Result  ZeroWireBriefingGetResponse             `json:"result" api:"required"`
	Success bool                                    `json:"success" api:"required"`
	JSON    zeroWireBriefingGetResponseEnvelopeJSON `json:"-"`
}

// zeroWireBriefingGetResponseEnvelopeJSON contains the JSON metadata for the
// struct [ZeroWireBriefingGetResponseEnvelope]
type zeroWireBriefingGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZeroWireBriefingGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zeroWireBriefingGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}
