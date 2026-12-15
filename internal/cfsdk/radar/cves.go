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

// CVEsService contains methods and other services that help with interacting with
// the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCVEsService] method instead.
type CVEsService struct {
	Options []option.RequestOption
	CWEs    *CVEsCWEsService
	CAPECs  *CVEsCAPECsService
}

// NewCVEsService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewCVEsService(opts ...option.RequestOption) (r *CVEsService) {
	r = &CVEsService{}
	r.Options = opts
	r.CWEs = NewCVEsCWEsService(opts...)
	r.CAPECs = NewCVEsCAPECsService(opts...)
	return
}

// Retrieves CVEs, newest first by default, from the CVE List and NVD, with CISA
// KEV entries. Filters work as in the CVE stats, plus a lead CVSS score range and
// a published date range. `totalCount` is how many CVEs match.
func (r *CVEsService) List(ctx context.Context, query CVEsListParams, opts ...option.RequestOption) (res *CVEsListResponse, err error) {
	var env CVEsListResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	path := "radar/cves"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves FIRST's EPSS score and percentile for a CVE over time, since FIRST's
// history starts (2021-04-14), updated daily. Rather than a point per day,
// `scores` has the points where the score or percentile changed: each holds until
// the next one. `events` marks days FIRST changed every score at once, with a new
// model or a broad shift.
func (r *CVEsService) EPSS(ctx context.Context, cveID string, query CVEsEPSSParams, opts ...option.RequestOption) (res *CVEsEPSSResponse, err error) {
	var env CVEsEPSSResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if cveID == "" {
		err = errors.New("missing required cve_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("radar/cves/%s/epss", cveID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves a CVE from the CVE List and NVD, with its CVSS scores, CWE weaknesses
// and their CAPEC attack patterns, affected products, references, CISA's KEV entry
// and SSVC decision, and FIRST's EPSS score. A CVE that isn't published here yet
// is a 404, whose `errors[0].state` is the CVE Program's state for the ID when
// known: `RESERVED` until its CNA publishes it, `PUBLISHED` until it is ingested,
// or `REJECTED`.
func (r *CVEsService) Get(ctx context.Context, cveID string, query CVEsGetParams, opts ...option.RequestOption) (res *CVEsGetResponse, err error) {
	var env CVEsGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if cveID == "" {
		err = errors.New("missing required cve_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("radar/cves/%s", cveID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves the distribution of CVEs published in the date range by the specified
// dimension. Single-valued dimensions group the rest under `other`. `meta.totals`
// has the CVEs each series counts, what percentages divide by. A CVE counts once
// in each of its `cwe`, `vendor` and `cvss_version` values, so with
// `normalization=PERCENTAGE` their percentages can add up to more than 100%, and
// `meta.normalization` is `OVERLAPPED_PERCENTAGE`. They only accept the `severity`
// and `kev` filters.
func (r *CVEsService) Summary(ctx context.Context, dimension CVEsSummaryParamsDimension, query CVEsSummaryParams, opts ...option.RequestOption) (res *CVEsSummaryResponse, err error) {
	var env CVEsSummaryResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	path := fmt.Sprintf("radar/cves/summary/%v", dimension)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves the number of CVEs published over time, by publication date (UTC).
// Counts published CVEs unless filtered by state. `1h` intervals cover up to the
// last 7 days.
func (r *CVEsService) Timeseries(ctx context.Context, query CVEsTimeseriesParams, opts ...option.RequestOption) (res *CVEsTimeseriesResponse, err error) {
	var env CVEsTimeseriesResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	path := "radar/cves/timeseries"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves the distribution of CVEs published over time by the specified
// dimension, for the dimension’s top items in the date range. Single-valued
// dimensions group the rest under `other`; percentages divide by the CVEs
// published in each interval. A CVE counts once in each of its `cwe`, `vendor` and
// `cvss_version` values, so with `normalization=PERCENTAGE` their percentages can
// add up to more than 100%, and `meta.normalization` is `OVERLAPPED_PERCENTAGE`.
// They only accept the `severity` and `kev` filters.
func (r *CVEsService) TimeseriesGroups(ctx context.Context, dimension CVEsTimeseriesGroupsParamsDimension, query CVEsTimeseriesGroupsParams, opts ...option.RequestOption) (res *CVEsTimeseriesGroupsResponse, err error) {
	var env CVEsTimeseriesGroupsResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	path := fmt.Sprintf("radar/cves/timeseries_groups/%v", dimension)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type CVEsListResponse struct {
	// A page of CVEs, sorted as requested.
	CVEs []CVEsListResponseCVEs `json:"cves" api:"required"`
	// CVEs matching the query and filters, read with the page in one snapshot. With
	// the same filters and dates, it matches the CVE stats.
	TotalCount int64                `json:"totalCount" api:"required"`
	JSON       cvesListResponseJSON `json:"-"`
}

// cvesListResponseJSON contains the JSON metadata for the struct
// [CVEsListResponse]
type cvesListResponseJSON struct {
	CVEs        apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesListResponseJSON) RawJSON() string {
	return r.raw
}

type CVEsListResponseCVEs struct {
	// The CVE ID.
	ID string `json:"id" api:"required"`
	// The CNA's description, in English.
	Description string `json:"description" api:"required"`
	// When the CVE was published.
	Published time.Time `json:"published" api:"required" format:"date-time"`
	// CVE state.
	State CVEsListResponseCVEsState `json:"state" api:"required"`
	// When the CVE was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// The lead score's CVSS version.
	CvssVersion CVEsListResponseCVEsCvssVersion `json:"cvssVersion"`
	// `true` when NVD's analysis shows a fix: a reference tagged `Patch`, or a
	// vulnerable range ending before a fixed version. Left out otherwise.
	FixAvailable CVEsListResponseCVEsFixAvailable `json:"fixAvailable"`
	// CISA's Known Exploited Vulnerabilities entry, when it lists the CVE: the details
	// have the rest.
	Kev CVEsListResponseCVEsKev `json:"kev"`
	// The lead CVSS score.
	Score float64 `json:"score"`
	// Severity of the CVE's lead CVSS score: the best Primary score, else the best.
	// Left out when unscored.
	Severity CVEsListResponseCVEsSeverity `json:"severity"`
	// The CNA's title; many CVEs have none.
	Title string                   `json:"title"`
	JSON  cvesListResponseCVEsJSON `json:"-"`
}

// cvesListResponseCVEsJSON contains the JSON metadata for the struct
// [CVEsListResponseCVEs]
type cvesListResponseCVEsJSON struct {
	ID           apijson.Field
	Description  apijson.Field
	Published    apijson.Field
	State        apijson.Field
	Updated      apijson.Field
	CvssVersion  apijson.Field
	FixAvailable apijson.Field
	Kev          apijson.Field
	Score        apijson.Field
	Severity     apijson.Field
	Title        apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *CVEsListResponseCVEs) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesListResponseCVEsJSON) RawJSON() string {
	return r.raw
}

// CVE state.
type CVEsListResponseCVEsState string

const (
	CVEsListResponseCVEsStatePublished CVEsListResponseCVEsState = "PUBLISHED"
	CVEsListResponseCVEsStateRejected  CVEsListResponseCVEsState = "REJECTED"
)

func (r CVEsListResponseCVEsState) IsKnown() bool {
	switch r {
	case CVEsListResponseCVEsStatePublished, CVEsListResponseCVEsStateRejected:
		return true
	}
	return false
}

// The lead score's CVSS version.
type CVEsListResponseCVEsCvssVersion string

const (
	CVEsListResponseCVEsCvssVersion4_0 CVEsListResponseCVEsCvssVersion = "4.0"
	CVEsListResponseCVEsCvssVersion3_1 CVEsListResponseCVEsCvssVersion = "3.1"
	CVEsListResponseCVEsCvssVersion3_0 CVEsListResponseCVEsCvssVersion = "3.0"
	CVEsListResponseCVEsCvssVersion2_0 CVEsListResponseCVEsCvssVersion = "2.0"
)

func (r CVEsListResponseCVEsCvssVersion) IsKnown() bool {
	switch r {
	case CVEsListResponseCVEsCvssVersion4_0, CVEsListResponseCVEsCvssVersion3_1, CVEsListResponseCVEsCvssVersion3_0, CVEsListResponseCVEsCvssVersion2_0:
		return true
	}
	return false
}

// `true` when NVD's analysis shows a fix: a reference tagged `Patch`, or a
// vulnerable range ending before a fixed version. Left out otherwise.
type CVEsListResponseCVEsFixAvailable bool

const (
	CVEsListResponseCVEsFixAvailableTrue CVEsListResponseCVEsFixAvailable = true
)

func (r CVEsListResponseCVEsFixAvailable) IsKnown() bool {
	switch r {
	case CVEsListResponseCVEsFixAvailableTrue:
		return true
	}
	return false
}

// CISA's Known Exploited Vulnerabilities entry, when it lists the CVE: the details
// have the rest.
type CVEsListResponseCVEsKev struct {
	// When CISA added it to the catalog.
	DateAdded time.Time                   `json:"dateAdded" api:"required" format:"date"`
	JSON      cvesListResponseCVEsKevJSON `json:"-"`
}

// cvesListResponseCVEsKevJSON contains the JSON metadata for the struct
// [CVEsListResponseCVEsKev]
type cvesListResponseCVEsKevJSON struct {
	DateAdded   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsListResponseCVEsKev) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesListResponseCVEsKevJSON) RawJSON() string {
	return r.raw
}

// Severity of the CVE's lead CVSS score: the best Primary score, else the best.
// Left out when unscored.
type CVEsListResponseCVEsSeverity string

const (
	CVEsListResponseCVEsSeverityNone     CVEsListResponseCVEsSeverity = "NONE"
	CVEsListResponseCVEsSeverityLow      CVEsListResponseCVEsSeverity = "LOW"
	CVEsListResponseCVEsSeverityMedium   CVEsListResponseCVEsSeverity = "MEDIUM"
	CVEsListResponseCVEsSeverityHigh     CVEsListResponseCVEsSeverity = "HIGH"
	CVEsListResponseCVEsSeverityCritical CVEsListResponseCVEsSeverity = "CRITICAL"
)

func (r CVEsListResponseCVEsSeverity) IsKnown() bool {
	switch r {
	case CVEsListResponseCVEsSeverityNone, CVEsListResponseCVEsSeverityLow, CVEsListResponseCVEsSeverityMedium, CVEsListResponseCVEsSeverityHigh, CVEsListResponseCVEsSeverityCritical:
		return true
	}
	return false
}

type CVEsEPSSResponse struct {
	// The CVE ID.
	CveID string `json:"cveId" api:"required"`
	// Days in the range when FIRST changed all scores at once, oldest first.
	Events []CVEsEPSSResponseEvent `json:"events" api:"required"`
	// Points where the score or percentile changed, oldest first. Each holds from its
	// `date` until the next point, or `until` for the last, so draw them as steps. The
	// first is the one in effect at `dateStart`, dated `dateStart`. Empty for CVEs
	// FIRST never scored.
	Scores []CVEsEPSSResponseScore `json:"scores" api:"required"`
	// The last day the history covers, `YYYY-MM-DD`: FIRST's latest file applied in
	// the range. `null` before the history starts.
	Until string               `json:"until" api:"required,nullable"`
	JSON  cvesEPSSResponseJSON `json:"-"`
}

// cvesEPSSResponseJSON contains the JSON metadata for the struct
// [CVEsEPSSResponse]
type cvesEPSSResponseJSON struct {
	CveID       apijson.Field
	Events      apijson.Field
	Scores      apijson.Field
	Until       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsEPSSResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesEPSSResponseJSON) RawJSON() string {
	return r.raw
}

// A day FIRST's scores moved for every CVE, not for this one: a jump that day
// isn't news about the CVE.
type CVEsEPSSResponseEvent struct {
	// The day, `YYYY-MM-DD`.
	Date string `json:"date" api:"required"`
	// `MODEL`: FIRST released a new model. `SHIFT`: at least a quarter of all scores
	// changed that day.
	Type CVEsEPSSResponseEventsType `json:"type" api:"required"`
	// The share of scored CVEs whose score changed from the day before, 0 to 1;
	// `SHIFT` only.
	Changed float64 `json:"changed"`
	// The new model's version, as FIRST names it; `MODEL` only.
	Model string                    `json:"model"`
	JSON  cvesEPSSResponseEventJSON `json:"-"`
}

// cvesEPSSResponseEventJSON contains the JSON metadata for the struct
// [CVEsEPSSResponseEvent]
type cvesEPSSResponseEventJSON struct {
	Date        apijson.Field
	Type        apijson.Field
	Changed     apijson.Field
	Model       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsEPSSResponseEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesEPSSResponseEventJSON) RawJSON() string {
	return r.raw
}

// `MODEL`: FIRST released a new model. `SHIFT`: at least a quarter of all scores
// changed that day.
type CVEsEPSSResponseEventsType string

const (
	CVEsEPSSResponseEventsTypeModel CVEsEPSSResponseEventsType = "MODEL"
	CVEsEPSSResponseEventsTypeShift CVEsEPSSResponseEventsType = "SHIFT"
)

func (r CVEsEPSSResponseEventsType) IsKnown() bool {
	switch r {
	case CVEsEPSSResponseEventsTypeModel, CVEsEPSSResponseEventsTypeShift:
		return true
	}
	return false
}

type CVEsEPSSResponseScore struct {
	// The day the score and percentile took effect, `YYYY-MM-DD`.
	Date string `json:"date" api:"required"`
	// Share of scored CVEs with the same score or lower, 0 to 1, within 0.01 until the
	// next point. `null` before FIRST published percentiles, or with a `null` score.
	Percentile float64 `json:"percentile" api:"required,nullable"`
	// Probability of exploitation in the next 30 days, 0 to 1. `null` from a day FIRST
	// stopped scoring the CVE.
	Score float64                   `json:"score" api:"required,nullable"`
	JSON  cvesEPSSResponseScoreJSON `json:"-"`
}

// cvesEPSSResponseScoreJSON contains the JSON metadata for the struct
// [CVEsEPSSResponseScore]
type cvesEPSSResponseScoreJSON struct {
	Date        apijson.Field
	Percentile  apijson.Field
	Score       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsEPSSResponseScore) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesEPSSResponseScoreJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponse struct {
	// The CVE.
	Cve  CVEsGetResponseCve  `json:"cve" api:"required"`
	JSON cvesGetResponseJSON `json:"-"`
}

// cvesGetResponseJSON contains the JSON metadata for the struct [CVEsGetResponse]
type cvesGetResponseJSON struct {
	Cve         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseJSON) RawJSON() string {
	return r.raw
}

// The CVE.
type CVEsGetResponseCve struct {
	// The CVE ID.
	ID string `json:"id" api:"required"`
	// Products the CNA lists as affected.
	Affected []CVEsGetResponseCveAffected `json:"affected" api:"required"`
	// Vulnerable CPE matches from NVD's analysis; empty until NVD analyzes it.
	Cpes []CVEsGetResponseCveCpe `json:"cpes" api:"required"`
	// CVSS scores, best first: newest version, then primary before secondary.
	Cvss []CVEsGetResponseCveCvss `json:"cvss" api:"required"`
	// The CNA's description, in English.
	Description string `json:"description" api:"required"`
	// When the CVE was published.
	Published time.Time `json:"published" api:"required" format:"date-time"`
	// Advisories, patches and other links about the CVE.
	References []CVEsGetResponseCveReference `json:"references" api:"required"`
	// The record's sources: NVD and the CVE List.
	Sources CVEsGetResponseCveSources `json:"sources" api:"required"`
	// CVE state.
	State CVEsGetResponseCveState `json:"state" api:"required"`
	// When the CVE was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// The CWEs the CVE cites, in NVD's order.
	Weaknesses []CVEsGetResponseCveWeakness `json:"weaknesses" api:"required"`
	// Who assigned the ID; left out when NVD doesn't say.
	Assigner CVEsGetResponseCveAssigner `json:"assigner"`
	// Short name of the CNA that assigned the ID.
	Cna string `json:"cna"`
	// The lead score's CVSS version.
	CvssVersion CVEsGetResponseCveCvssVersion `json:"cvssVersion"`
	// FIRST's EPSS score, updated daily.
	EPSS CVEsGetResponseCveEPSS `json:"epss"`
	// `true` when NVD's analysis shows a fix: a reference tagged `Patch`, or a
	// vulnerable range ending before a fixed version. Left out otherwise.
	FixAvailable CVEsGetResponseCveFixAvailable `json:"fixAvailable"`
	// CISA's Known Exploited Vulnerabilities entry.
	Kev CVEsGetResponseCveKev `json:"kev"`
	// The lead CVSS score.
	Score float64 `json:"score"`
	// Severity of the CVE's lead CVSS score: the best Primary score, else the best.
	// Left out when unscored.
	Severity CVEsGetResponseCveSeverity `json:"severity"`
	// The CNA's fixes.
	Solutions []string `json:"solutions"`
	// CISA's Stakeholder-Specific Vulnerability Categorization, from its Vulnrichment.
	Ssvc CVEsGetResponseCveSsvc `json:"ssvc"`
	// The CNA's title; many CVEs have none.
	Title string `json:"title"`
	// The CNA's workarounds.
	Workarounds []string               `json:"workarounds"`
	JSON        cvesGetResponseCveJSON `json:"-"`
}

// cvesGetResponseCveJSON contains the JSON metadata for the struct
// [CVEsGetResponseCve]
type cvesGetResponseCveJSON struct {
	ID           apijson.Field
	Affected     apijson.Field
	Cpes         apijson.Field
	Cvss         apijson.Field
	Description  apijson.Field
	Published    apijson.Field
	References   apijson.Field
	Sources      apijson.Field
	State        apijson.Field
	Updated      apijson.Field
	Weaknesses   apijson.Field
	Assigner     apijson.Field
	Cna          apijson.Field
	CvssVersion  apijson.Field
	EPSS         apijson.Field
	FixAvailable apijson.Field
	Kev          apijson.Field
	Score        apijson.Field
	Severity     apijson.Field
	Solutions    apijson.Field
	Ssvc         apijson.Field
	Title        apijson.Field
	Workarounds  apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *CVEsGetResponseCve) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveAffected struct {
	// The product, or the package name for ecosystem packages.
	Product string `json:"product" api:"required"`
	// Versions and ranges the CNA lists, with their status.
	Versions []CVEsGetResponseCveAffectedVersion `json:"versions" api:"required"`
	// The package registry, for ecosystem packages, e.g. `https://pypi.org`.
	CollectionURL string `json:"collectionURL"`
	// Missing for ecosystem packages, which have `collectionURL` instead.
	Vendor string                         `json:"vendor"`
	JSON   cvesGetResponseCveAffectedJSON `json:"-"`
}

// cvesGetResponseCveAffectedJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveAffected]
type cvesGetResponseCveAffectedJSON struct {
	Product       apijson.Field
	Versions      apijson.Field
	CollectionURL apijson.Field
	Vendor        apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *CVEsGetResponseCveAffected) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveAffectedJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveAffectedVersion struct {
	// As in the CVE record format.
	Status CVEsGetResponseCveAffectedVersionsStatus `json:"status" api:"required"`
	// A version, or the first of a range.
	Version string `json:"version" api:"required"`
	// The end of the range, exclusive.
	LessThan string `json:"lessThan"`
	// The end of the range, inclusive.
	LessThanOrEqual string                                `json:"lessThanOrEqual"`
	JSON            cvesGetResponseCveAffectedVersionJSON `json:"-"`
}

// cvesGetResponseCveAffectedVersionJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveAffectedVersion]
type cvesGetResponseCveAffectedVersionJSON struct {
	Status          apijson.Field
	Version         apijson.Field
	LessThan        apijson.Field
	LessThanOrEqual apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *CVEsGetResponseCveAffectedVersion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveAffectedVersionJSON) RawJSON() string {
	return r.raw
}

// As in the CVE record format.
type CVEsGetResponseCveAffectedVersionsStatus string

const (
	CVEsGetResponseCveAffectedVersionsStatusAffected   CVEsGetResponseCveAffectedVersionsStatus = "affected"
	CVEsGetResponseCveAffectedVersionsStatusUnaffected CVEsGetResponseCveAffectedVersionsStatus = "unaffected"
	CVEsGetResponseCveAffectedVersionsStatusUnknown    CVEsGetResponseCveAffectedVersionsStatus = "unknown"
)

func (r CVEsGetResponseCveAffectedVersionsStatus) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveAffectedVersionsStatusAffected, CVEsGetResponseCveAffectedVersionsStatusUnaffected, CVEsGetResponseCveAffectedVersionsStatusUnknown:
		return true
	}
	return false
}

type CVEsGetResponseCveCpe struct {
	// The CPE 2.3 name matched.
	Criteria string `json:"criteria" api:"required"`
	// The first version not vulnerable: usually the fix.
	VersionEndExcluding string `json:"versionEndExcluding"`
	// The last vulnerable version, inclusive.
	VersionEndIncluding string `json:"versionEndIncluding"`
	// The version vulnerable ones come after, exclusive.
	VersionStartExcluding string `json:"versionStartExcluding"`
	// The first vulnerable version, inclusive.
	VersionStartIncluding string                    `json:"versionStartIncluding"`
	JSON                  cvesGetResponseCveCpeJSON `json:"-"`
}

// cvesGetResponseCveCpeJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveCpe]
type cvesGetResponseCveCpeJSON struct {
	Criteria              apijson.Field
	VersionEndExcluding   apijson.Field
	VersionEndIncluding   apijson.Field
	VersionStartExcluding apijson.Field
	VersionStartIncluding apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *CVEsGetResponseCveCpe) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveCpeJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveCvss struct {
	// The CVSS base score, 0 to 10.
	Score float64 `json:"score" api:"required"`
	// The score's severity.
	Severity CVEsGetResponseCveCvssSeverity `json:"severity" api:"required"`
	// Who scored it.
	Source CVEsGetResponseCveCvssSource `json:"source" api:"required"`
	// `PRIMARY` is the scorer of record.
	Type CVEsGetResponseCveCvssType `json:"type" api:"required"`
	// The CVSS vector string.
	Vector string `json:"vector" api:"required"`
	// The CVSS version.
	Version CVEsGetResponseCveCvssVersion `json:"version" api:"required"`
	JSON    cvesGetResponseCveCvssJSON    `json:"-"`
}

// cvesGetResponseCveCvssJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveCvss]
type cvesGetResponseCveCvssJSON struct {
	Score       apijson.Field
	Severity    apijson.Field
	Source      apijson.Field
	Type        apijson.Field
	Vector      apijson.Field
	Version     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveCvss) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveCvssJSON) RawJSON() string {
	return r.raw
}

// The score's severity.
type CVEsGetResponseCveCvssSeverity string

const (
	CVEsGetResponseCveCvssSeverityNone     CVEsGetResponseCveCvssSeverity = "NONE"
	CVEsGetResponseCveCvssSeverityLow      CVEsGetResponseCveCvssSeverity = "LOW"
	CVEsGetResponseCveCvssSeverityMedium   CVEsGetResponseCveCvssSeverity = "MEDIUM"
	CVEsGetResponseCveCvssSeverityHigh     CVEsGetResponseCveCvssSeverity = "HIGH"
	CVEsGetResponseCveCvssSeverityCritical CVEsGetResponseCveCvssSeverity = "CRITICAL"
)

func (r CVEsGetResponseCveCvssSeverity) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveCvssSeverityNone, CVEsGetResponseCveCvssSeverityLow, CVEsGetResponseCveCvssSeverityMedium, CVEsGetResponseCveCvssSeverityHigh, CVEsGetResponseCveCvssSeverityCritical:
		return true
	}
	return false
}

// Who scored it.
type CVEsGetResponseCveCvssSource struct {
	// An email or UUID, as NVD cites it.
	ID string `json:"id" api:"required"`
	// NVD's name for it.
	Name string                           `json:"name"`
	JSON cvesGetResponseCveCvssSourceJSON `json:"-"`
}

// cvesGetResponseCveCvssSourceJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveCvssSource]
type cvesGetResponseCveCvssSourceJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveCvssSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveCvssSourceJSON) RawJSON() string {
	return r.raw
}

// `PRIMARY` is the scorer of record.
type CVEsGetResponseCveCvssType string

const (
	CVEsGetResponseCveCvssTypePrimary   CVEsGetResponseCveCvssType = "PRIMARY"
	CVEsGetResponseCveCvssTypeSecondary CVEsGetResponseCveCvssType = "SECONDARY"
)

func (r CVEsGetResponseCveCvssType) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveCvssTypePrimary, CVEsGetResponseCveCvssTypeSecondary:
		return true
	}
	return false
}

// The CVSS version.
type CVEsGetResponseCveCvssVersion string

const (
	CVEsGetResponseCveCvssVersion4_0 CVEsGetResponseCveCvssVersion = "4.0"
	CVEsGetResponseCveCvssVersion3_1 CVEsGetResponseCveCvssVersion = "3.1"
	CVEsGetResponseCveCvssVersion3_0 CVEsGetResponseCveCvssVersion = "3.0"
	CVEsGetResponseCveCvssVersion2_0 CVEsGetResponseCveCvssVersion = "2.0"
)

func (r CVEsGetResponseCveCvssVersion) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveCvssVersion4_0, CVEsGetResponseCveCvssVersion3_1, CVEsGetResponseCveCvssVersion3_0, CVEsGetResponseCveCvssVersion2_0:
		return true
	}
	return false
}

type CVEsGetResponseCveReference struct {
	// The reference URL.
	URL string `json:"url" api:"required"`
	// NVD's tags, e.g. `Patch`, `Vendor Advisory`; the CNA's, lowercase, until NVD
	// analyzes it.
	Tags []string                        `json:"tags"`
	JSON cvesGetResponseCveReferenceJSON `json:"-"`
}

// cvesGetResponseCveReferenceJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveReference]
type cvesGetResponseCveReferenceJSON struct {
	URL         apijson.Field
	Tags        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveReference) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveReferenceJSON) RawJSON() string {
	return r.raw
}

// The record's sources: NVD and the CVE List.
type CVEsGetResponseCveSources struct {
	// The CVE List's record; left out when it wasn't read.
	Cvelist CVEsGetResponseCveSourcesCvelist `json:"cvelist"`
	// NVD's entry; left out until NVD has it.
	Nvd  CVEsGetResponseCveSourcesNvd  `json:"nvd"`
	JSON cvesGetResponseCveSourcesJSON `json:"-"`
}

// cvesGetResponseCveSourcesJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveSources]
type cvesGetResponseCveSourcesJSON struct {
	Cvelist     apijson.Field
	Nvd         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveSources) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveSourcesJSON) RawJSON() string {
	return r.raw
}

// The CVE List's record; left out when it wasn't read.
type CVEsGetResponseCveSourcesCvelist struct {
	// When its CNA last updated it in the CVE List.
	DateUpdated string                               `json:"dateUpdated" api:"required"`
	JSON        cvesGetResponseCveSourcesCvelistJSON `json:"-"`
}

// cvesGetResponseCveSourcesCvelistJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveSourcesCvelist]
type cvesGetResponseCveSourcesCvelistJSON struct {
	DateUpdated apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveSourcesCvelist) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveSourcesCvelistJSON) RawJSON() string {
	return r.raw
}

// NVD's entry; left out until NVD has it.
type CVEsGetResponseCveSourcesNvd struct {
	// When NVD last changed it.
	LastModified string `json:"lastModified" api:"required"`
	// NVD's analysis status, e.g. `Analyzed` or `Awaiting Analysis`.
	Status string                           `json:"status" api:"required"`
	JSON   cvesGetResponseCveSourcesNvdJSON `json:"-"`
}

// cvesGetResponseCveSourcesNvdJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveSourcesNvd]
type cvesGetResponseCveSourcesNvdJSON struct {
	LastModified apijson.Field
	Status       apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *CVEsGetResponseCveSourcesNvd) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveSourcesNvdJSON) RawJSON() string {
	return r.raw
}

// CVE state.
type CVEsGetResponseCveState string

const (
	CVEsGetResponseCveStatePublished CVEsGetResponseCveState = "PUBLISHED"
	CVEsGetResponseCveStateRejected  CVEsGetResponseCveState = "REJECTED"
)

func (r CVEsGetResponseCveState) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveStatePublished, CVEsGetResponseCveStateRejected:
		return true
	}
	return false
}

// A CWE the CVE cites, with MITRE's details. IDs MITRE doesn't list, such as
// `NVD-CWE-noinfo`, have only `id`. Up to 10 observed examples;
// `/cves/cwes/{cwe_id}` adds background details, technical nuance, notes,
// references and every example.
type CVEsGetResponseCveWeakness struct {
	// The CWE ID, or NVD's `NVD-CWE-noinfo` and `NVD-CWE-Other`.
	ID string `json:"id" api:"required"`
	// MITRE's value, e.g. `Pillar`, `Class`, `Base`, `Variant`, `Compound`.
	Abstraction string `json:"abstraction"`
	// Resources it affects, e.g. `Memory`.
	AffectedResources []string `json:"affectedResources"`
	// Other names for it.
	AlternateTerms []CVEsGetResponseCveWeaknessesAlternateTerm `json:"alternateTerms"`
	// CAPEC attack patterns that exploit it, most severe first (unknown severity
	// last), then by ID.
	AttackPatterns []CVEsGetResponseCveWeaknessesAttackPattern `json:"attackPatterns"`
	// What exploiting it can lead to.
	Consequences []CVEsGetResponseCveWeaknessesConsequence `json:"consequences"`
	// MITRE's description.
	Description string `json:"description"`
	// Ways to detect it.
	DetectionMethods []CVEsGetResponseCveWeaknessesDetectionMethod `json:"detectionMethods"`
	// MITRE's longer description.
	ExtendedDescription string `json:"extendedDescription"`
	// Functional areas it shows up in, e.g. `Authentication`.
	FunctionalAreas []string `json:"functionalAreas"`
	// When in the lifecycle it gets introduced.
	Introduction []CVEsGetResponseCveWeaknessesIntroduction `json:"introduction"`
	// MITRE's value, e.g. `High`, `Medium`, `Low`.
	LikelihoodOfExploit string `json:"likelihoodOfExploit"`
	// Whether CVEs should cite it.
	MappingUsage string `json:"mappingUsage"`
	// Ways to prevent it or limit its impact.
	Mitigations []CVEsGetResponseCveWeaknessesMitigation `json:"mitigations"`
	// When MITRE last changed it, `YYYY-MM-DD`.
	Modified string `json:"modified"`
	// MITRE's name; left out for IDs its catalog doesn't list.
	Name string `json:"name"`
	// Real vulnerabilities that show it.
	ObservedExamples []CVEsGetResponseCveWeaknessesObservedExample `json:"observedExamples"`
	// Whether it occurs on its own or results from another weakness.
	Ordinalities []CVEsGetResponseCveWeaknessesOrdinality `json:"ordinalities"`
	// The CWEs it's a child of in the Research Concepts view (CWE-1000), else in any
	// view, primary first.
	Parents []CVEsGetResponseCveWeaknessesParent `json:"parents"`
	// Where it shows up, and how often.
	Platforms CVEsGetResponseCveWeaknessesPlatforms `json:"platforms"`
	// How it relates to other CWEs.
	RelatedWeaknesses []CVEsGetResponseCveWeaknessesRelatedWeakness `json:"relatedWeaknesses"`
	// When MITRE added it, `YYYY-MM-DD`.
	Submitted string `json:"submitted"`
	// Entries in other taxonomies it maps to.
	TaxonomyMappings []CVEsGetResponseCveWeaknessesTaxonomyMapping `json:"taxonomyMappings"`
	JSON             cvesGetResponseCveWeaknessJSON                `json:"-"`
}

// cvesGetResponseCveWeaknessJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveWeakness]
type cvesGetResponseCveWeaknessJSON struct {
	ID                  apijson.Field
	Abstraction         apijson.Field
	AffectedResources   apijson.Field
	AlternateTerms      apijson.Field
	AttackPatterns      apijson.Field
	Consequences        apijson.Field
	Description         apijson.Field
	DetectionMethods    apijson.Field
	ExtendedDescription apijson.Field
	FunctionalAreas     apijson.Field
	Introduction        apijson.Field
	LikelihoodOfExploit apijson.Field
	MappingUsage        apijson.Field
	Mitigations         apijson.Field
	Modified            apijson.Field
	Name                apijson.Field
	ObservedExamples    apijson.Field
	Ordinalities        apijson.Field
	Parents             apijson.Field
	Platforms           apijson.Field
	RelatedWeaknesses   apijson.Field
	Submitted           apijson.Field
	TaxonomyMappings    apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeakness) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesAlternateTerm struct {
	// Another name for it.
	Term string `json:"term" api:"required"`
	// Where the name is used.
	Description string                                        `json:"description"`
	JSON        cvesGetResponseCveWeaknessesAlternateTermJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesAlternateTermJSON contains the JSON metadata for the
// struct [CVEsGetResponseCveWeaknessesAlternateTerm]
type cvesGetResponseCveWeaknessesAlternateTermJSON struct {
	Term        apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesAlternateTerm) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesAlternateTermJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesAttackPattern struct {
	// The CAPEC ID.
	ID string `json:"id" api:"required"`
	// Likelihood of attack.
	Likelihood string `json:"likelihood"`
	// MITRE's name; left out for IDs its catalog doesn't list.
	Name string `json:"name"`
	// Typical severity.
	Severity string                                        `json:"severity"`
	JSON     cvesGetResponseCveWeaknessesAttackPatternJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesAttackPatternJSON contains the JSON metadata for the
// struct [CVEsGetResponseCveWeaknessesAttackPattern]
type cvesGetResponseCveWeaknessesAttackPatternJSON struct {
	ID          apijson.Field
	Likelihood  apijson.Field
	Name        apijson.Field
	Severity    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesAttackPattern) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesAttackPatternJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesConsequence struct {
	// How, e.g. `Read Memory`.
	Impacts []string `json:"impacts" api:"required"`
	// What it hits, e.g. `Confidentiality`.
	Scopes []string `json:"scopes" api:"required"`
	// MITRE's value, e.g. `High`, `Medium`, `Low`.
	Likelihood string `json:"likelihood"`
	// More about the consequence.
	Note string                                      `json:"note"`
	JSON cvesGetResponseCveWeaknessesConsequenceJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesConsequenceJSON contains the JSON metadata for the
// struct [CVEsGetResponseCveWeaknessesConsequence]
type cvesGetResponseCveWeaknessesConsequenceJSON struct {
	Impacts     apijson.Field
	Scopes      apijson.Field
	Likelihood  apijson.Field
	Note        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesConsequence) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesConsequenceJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesDetectionMethod struct {
	// The method, e.g. `Automated Static Analysis`.
	Method string `json:"method" api:"required"`
	// How it detects the weakness.
	Description string `json:"description"`
	// MITRE's rating, e.g. `High`.
	Effectiveness string `json:"effectiveness"`
	// More about how effective it is.
	EffectivenessNotes string                                          `json:"effectivenessNotes"`
	JSON               cvesGetResponseCveWeaknessesDetectionMethodJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesDetectionMethodJSON contains the JSON metadata for
// the struct [CVEsGetResponseCveWeaknessesDetectionMethod]
type cvesGetResponseCveWeaknessesDetectionMethodJSON struct {
	Method             apijson.Field
	Description        apijson.Field
	Effectiveness      apijson.Field
	EffectivenessNotes apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesDetectionMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesDetectionMethodJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesIntroduction struct {
	// The phase, e.g. `Implementation`.
	Phase string `json:"phase" api:"required"`
	// How it gets introduced then.
	Note string                                       `json:"note"`
	JSON cvesGetResponseCveWeaknessesIntroductionJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesIntroductionJSON contains the JSON metadata for the
// struct [CVEsGetResponseCveWeaknessesIntroduction]
type cvesGetResponseCveWeaknessesIntroductionJSON struct {
	Phase       apijson.Field
	Note        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesIntroduction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesIntroductionJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesMitigation struct {
	// What to do.
	Description string `json:"description" api:"required"`
	// When to apply it, e.g. `Implementation`.
	Phases []string `json:"phases" api:"required"`
	// MITRE's rating, e.g. `High`.
	Effectiveness string `json:"effectiveness"`
	// More about how effective it is.
	EffectivenessNotes string `json:"effectivenessNotes"`
	// The strategy, e.g. `Input Validation`.
	Strategy string                                     `json:"strategy"`
	JSON     cvesGetResponseCveWeaknessesMitigationJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesMitigationJSON contains the JSON metadata for the
// struct [CVEsGetResponseCveWeaknessesMitigation]
type cvesGetResponseCveWeaknessesMitigationJSON struct {
	Description        apijson.Field
	Phases             apijson.Field
	Effectiveness      apijson.Field
	EffectivenessNotes apijson.Field
	Strategy           apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesMitigation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesMitigationJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesObservedExample struct {
	// How it shows the weakness.
	Description string `json:"description" api:"required"`
	// The example, usually a CVE ID.
	Reference string                                          `json:"reference" api:"required"`
	JSON      cvesGetResponseCveWeaknessesObservedExampleJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesObservedExampleJSON contains the JSON metadata for
// the struct [CVEsGetResponseCveWeaknessesObservedExample]
type cvesGetResponseCveWeaknessesObservedExampleJSON struct {
	Description apijson.Field
	Reference   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesObservedExample) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesObservedExampleJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesOrdinality struct {
	// `Primary`, `Resultant` or `Indirect`.
	Ordinality string `json:"ordinality" api:"required"`
	// When it applies.
	Description string                                     `json:"description"`
	JSON        cvesGetResponseCveWeaknessesOrdinalityJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesOrdinalityJSON contains the JSON metadata for the
// struct [CVEsGetResponseCveWeaknessesOrdinality]
type cvesGetResponseCveWeaknessesOrdinalityJSON struct {
	Ordinality  apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesOrdinality) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesOrdinalityJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesParent struct {
	// The parent's CWE ID.
	ID string `json:"id" api:"required"`
	// The parent's name.
	Name string                                 `json:"name"`
	JSON cvesGetResponseCveWeaknessesParentJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesParentJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveWeaknessesParent]
type cvesGetResponseCveWeaknessesParentJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesParent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesParentJSON) RawJSON() string {
	return r.raw
}

// Where it shows up, and how often.
type CVEsGetResponseCveWeaknessesPlatforms struct {
	// Hardware architectures.
	Architectures []CVEsGetResponseCveWeaknessesPlatformsArchitecture `json:"architectures"`
	// Programming languages.
	Languages []CVEsGetResponseCveWeaknessesPlatformsLanguage `json:"languages"`
	// Operating systems.
	OperatingSystems []CVEsGetResponseCveWeaknessesPlatformsOperatingSystem `json:"operatingSystems"`
	// Technologies, e.g. `Web Server`.
	Technologies []CVEsGetResponseCveWeaknessesPlatformsTechnology `json:"technologies"`
	JSON         cvesGetResponseCveWeaknessesPlatformsJSON         `json:"-"`
}

// cvesGetResponseCveWeaknessesPlatformsJSON contains the JSON metadata for the
// struct [CVEsGetResponseCveWeaknessesPlatforms]
type cvesGetResponseCveWeaknessesPlatformsJSON struct {
	Architectures    apijson.Field
	Languages        apijson.Field
	OperatingSystems apijson.Field
	Technologies     apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesPlatforms) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesPlatformsJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesPlatformsArchitecture struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                                `json:"prevalence"`
	JSON       cvesGetResponseCveWeaknessesPlatformsArchitectureJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesPlatformsArchitectureJSON contains the JSON metadata
// for the struct [CVEsGetResponseCveWeaknessesPlatformsArchitecture]
type cvesGetResponseCveWeaknessesPlatformsArchitectureJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesPlatformsArchitecture) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesPlatformsArchitectureJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesPlatformsLanguage struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                            `json:"prevalence"`
	JSON       cvesGetResponseCveWeaknessesPlatformsLanguageJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesPlatformsLanguageJSON contains the JSON metadata for
// the struct [CVEsGetResponseCveWeaknessesPlatformsLanguage]
type cvesGetResponseCveWeaknessesPlatformsLanguageJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesPlatformsLanguage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesPlatformsLanguageJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesPlatformsOperatingSystem struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                                   `json:"prevalence"`
	JSON       cvesGetResponseCveWeaknessesPlatformsOperatingSystemJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesPlatformsOperatingSystemJSON contains the JSON
// metadata for the struct [CVEsGetResponseCveWeaknessesPlatformsOperatingSystem]
type cvesGetResponseCveWeaknessesPlatformsOperatingSystemJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesPlatformsOperatingSystem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesPlatformsOperatingSystemJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesPlatformsTechnology struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                              `json:"prevalence"`
	JSON       cvesGetResponseCveWeaknessesPlatformsTechnologyJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesPlatformsTechnologyJSON contains the JSON metadata
// for the struct [CVEsGetResponseCveWeaknessesPlatformsTechnology]
type cvesGetResponseCveWeaknessesPlatformsTechnologyJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesPlatformsTechnology) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesPlatformsTechnologyJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesRelatedWeakness struct {
	// The related CWE's ID.
	ID string `json:"id" api:"required"`
	// e.g. `ChildOf`, `CanPrecede`.
	Nature string `json:"nature" api:"required"`
	// The view the relationship is in, e.g. `1000`.
	View string                                          `json:"view"`
	JSON cvesGetResponseCveWeaknessesRelatedWeaknessJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesRelatedWeaknessJSON contains the JSON metadata for
// the struct [CVEsGetResponseCveWeaknessesRelatedWeakness]
type cvesGetResponseCveWeaknessesRelatedWeaknessJSON struct {
	ID          apijson.Field
	Nature      apijson.Field
	View        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesRelatedWeakness) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesRelatedWeaknessJSON) RawJSON() string {
	return r.raw
}

type CVEsGetResponseCveWeaknessesTaxonomyMapping struct {
	// The taxonomy.
	Taxonomy string `json:"taxonomy" api:"required"`
	// The entry's ID in it.
	ID string `json:"id"`
	// How well it fits, e.g. `Exact`, `CWE More Specific`.
	Fit string `json:"fit"`
	// The entry's name in it.
	Name string                                          `json:"name"`
	JSON cvesGetResponseCveWeaknessesTaxonomyMappingJSON `json:"-"`
}

// cvesGetResponseCveWeaknessesTaxonomyMappingJSON contains the JSON metadata for
// the struct [CVEsGetResponseCveWeaknessesTaxonomyMapping]
type cvesGetResponseCveWeaknessesTaxonomyMappingJSON struct {
	Taxonomy    apijson.Field
	ID          apijson.Field
	Fit         apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveWeaknessesTaxonomyMapping) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveWeaknessesTaxonomyMappingJSON) RawJSON() string {
	return r.raw
}

// Who assigned the ID; left out when NVD doesn't say.
type CVEsGetResponseCveAssigner struct {
	// An email or UUID, as NVD cites it.
	ID string `json:"id" api:"required"`
	// NVD's name for it.
	Name string                         `json:"name"`
	JSON cvesGetResponseCveAssignerJSON `json:"-"`
}

// cvesGetResponseCveAssignerJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveAssigner]
type cvesGetResponseCveAssignerJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveAssigner) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveAssignerJSON) RawJSON() string {
	return r.raw
}

// FIRST's EPSS score, updated daily.
type CVEsGetResponseCveEPSS struct {
	// The score date.
	Date time.Time `json:"date" api:"required" format:"date"`
	// Share of scored CVEs with a lower score.
	Percentile float64 `json:"percentile" api:"required"`
	// Probability of exploitation in the next 30 days.
	Score float64                    `json:"score" api:"required"`
	JSON  cvesGetResponseCveEPSSJSON `json:"-"`
}

// cvesGetResponseCveEPSSJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveEPSS]
type cvesGetResponseCveEPSSJSON struct {
	Date        apijson.Field
	Percentile  apijson.Field
	Score       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseCveEPSS) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveEPSSJSON) RawJSON() string {
	return r.raw
}

// `true` when NVD's analysis shows a fix: a reference tagged `Patch`, or a
// vulnerable range ending before a fixed version. Left out otherwise.
type CVEsGetResponseCveFixAvailable bool

const (
	CVEsGetResponseCveFixAvailableTrue CVEsGetResponseCveFixAvailable = true
)

func (r CVEsGetResponseCveFixAvailable) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveFixAvailableTrue:
		return true
	}
	return false
}

// CISA's Known Exploited Vulnerabilities entry.
type CVEsGetResponseCveKev struct {
	// When CISA added it to the catalog.
	DateAdded time.Time `json:"dateAdded" api:"required" format:"date"`
	// CISA's name for the vulnerability.
	Name string `json:"name" api:"required"`
	// When US federal agencies must have acted on it.
	DueDate time.Time `json:"dueDate" format:"date"`
	// Whether CISA asks agencies to check for compromise, not only patch.
	ForensicTriage bool `json:"forensicTriage"`
	// Whether CISA knows of ransomware campaigns using it.
	Ransomware bool `json:"ransomware"`
	// What CISA requires agencies to do.
	RequiredAction string                    `json:"requiredAction"`
	JSON           cvesGetResponseCveKevJSON `json:"-"`
}

// cvesGetResponseCveKevJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveKev]
type cvesGetResponseCveKevJSON struct {
	DateAdded      apijson.Field
	Name           apijson.Field
	DueDate        apijson.Field
	ForensicTriage apijson.Field
	Ransomware     apijson.Field
	RequiredAction apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CVEsGetResponseCveKev) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveKevJSON) RawJSON() string {
	return r.raw
}

// Severity of the CVE's lead CVSS score: the best Primary score, else the best.
// Left out when unscored.
type CVEsGetResponseCveSeverity string

const (
	CVEsGetResponseCveSeverityNone     CVEsGetResponseCveSeverity = "NONE"
	CVEsGetResponseCveSeverityLow      CVEsGetResponseCveSeverity = "LOW"
	CVEsGetResponseCveSeverityMedium   CVEsGetResponseCveSeverity = "MEDIUM"
	CVEsGetResponseCveSeverityHigh     CVEsGetResponseCveSeverity = "HIGH"
	CVEsGetResponseCveSeverityCritical CVEsGetResponseCveSeverity = "CRITICAL"
)

func (r CVEsGetResponseCveSeverity) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveSeverityNone, CVEsGetResponseCveSeverityLow, CVEsGetResponseCveSeverityMedium, CVEsGetResponseCveSeverityHigh, CVEsGetResponseCveSeverityCritical:
		return true
	}
	return false
}

// CISA's Stakeholder-Specific Vulnerability Categorization, from its Vulnrichment.
type CVEsGetResponseCveSsvc struct {
	// Whether an attacker can automate exploiting it.
	Automatable bool `json:"automatable" api:"required"`
	// `POC`: a public proof of concept exists; `ACTIVE`: exploited in the wild.
	Exploitation CVEsGetResponseCveSsvcExploitation `json:"exploitation" api:"required"`
	// `TOTAL`: the attacker gets full control of the affected system.
	TechnicalImpact CVEsGetResponseCveSsvcTechnicalImpact `json:"technicalImpact" api:"required"`
	// When CISA assessed it.
	Assessed string                     `json:"assessed"`
	JSON     cvesGetResponseCveSsvcJSON `json:"-"`
}

// cvesGetResponseCveSsvcJSON contains the JSON metadata for the struct
// [CVEsGetResponseCveSsvc]
type cvesGetResponseCveSsvcJSON struct {
	Automatable     apijson.Field
	Exploitation    apijson.Field
	TechnicalImpact apijson.Field
	Assessed        apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *CVEsGetResponseCveSsvc) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseCveSsvcJSON) RawJSON() string {
	return r.raw
}

// `POC`: a public proof of concept exists; `ACTIVE`: exploited in the wild.
type CVEsGetResponseCveSsvcExploitation string

const (
	CVEsGetResponseCveSsvcExploitationNone   CVEsGetResponseCveSsvcExploitation = "NONE"
	CVEsGetResponseCveSsvcExploitationPoc    CVEsGetResponseCveSsvcExploitation = "POC"
	CVEsGetResponseCveSsvcExploitationActive CVEsGetResponseCveSsvcExploitation = "ACTIVE"
)

func (r CVEsGetResponseCveSsvcExploitation) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveSsvcExploitationNone, CVEsGetResponseCveSsvcExploitationPoc, CVEsGetResponseCveSsvcExploitationActive:
		return true
	}
	return false
}

// `TOTAL`: the attacker gets full control of the affected system.
type CVEsGetResponseCveSsvcTechnicalImpact string

const (
	CVEsGetResponseCveSsvcTechnicalImpactPartial CVEsGetResponseCveSsvcTechnicalImpact = "PARTIAL"
	CVEsGetResponseCveSsvcTechnicalImpactTotal   CVEsGetResponseCveSsvcTechnicalImpact = "TOTAL"
)

func (r CVEsGetResponseCveSsvcTechnicalImpact) IsKnown() bool {
	switch r {
	case CVEsGetResponseCveSsvcTechnicalImpactPartial, CVEsGetResponseCveSsvcTechnicalImpactTotal:
		return true
	}
	return false
}

type CVEsSummaryResponse struct {
	Meta        CVEsSummaryResponseMeta      `json:"meta" api:"required"`
	ExtraFields map[string]map[string]string `json:"-" api:"extrafields"`
	JSON        cvesSummaryResponseJSON      `json:"-"`
}

// cvesSummaryResponseJSON contains the JSON metadata for the struct
// [CVEsSummaryResponse]
type cvesSummaryResponseJSON struct {
	Meta        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsSummaryResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesSummaryResponseJSON) RawJSON() string {
	return r.raw
}

type CVEsSummaryResponseMeta struct {
	ConfidenceInfo CVEsSummaryResponseMetaConfidenceInfo `json:"confidenceInfo" api:"required"`
	DateRange      []CVEsSummaryResponseMetaDateRange    `json:"dateRange" api:"required"`
	// Timestamp of the last dataset update.
	LastUpdated time.Time `json:"lastUpdated" api:"required,nullable" format:"date-time"`
	// Normalization method applied to the results. Refer to
	// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
	Normalization CVEsSummaryResponseMetaNormalization `json:"normalization" api:"required"`
	// CVEs matching the filters, by series.
	Totals map[string]string `json:"totals" api:"required"`
	// Measurement units for the results.
	Units []CVEsSummaryResponseMetaUnit `json:"units" api:"required"`
	// Names of the series' keys, for dimensions keyed by ID: MITRE's CWE names, and
	// vendors' names.
	Labels map[string]string           `json:"labels"`
	JSON   cvesSummaryResponseMetaJSON `json:"-"`
}

// cvesSummaryResponseMetaJSON contains the JSON metadata for the struct
// [CVEsSummaryResponseMeta]
type cvesSummaryResponseMetaJSON struct {
	ConfidenceInfo apijson.Field
	DateRange      apijson.Field
	LastUpdated    apijson.Field
	Normalization  apijson.Field
	Totals         apijson.Field
	Units          apijson.Field
	Labels         apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CVEsSummaryResponseMeta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesSummaryResponseMetaJSON) RawJSON() string {
	return r.raw
}

type CVEsSummaryResponseMetaConfidenceInfo struct {
	Annotations []CVEsSummaryResponseMetaConfidenceInfoAnnotation `json:"annotations" api:"required"`
	// Provides an indication of how much confidence Cloudflare has in the data.
	Level int64                                     `json:"level" api:"required"`
	JSON  cvesSummaryResponseMetaConfidenceInfoJSON `json:"-"`
}

// cvesSummaryResponseMetaConfidenceInfoJSON contains the JSON metadata for the
// struct [CVEsSummaryResponseMetaConfidenceInfo]
type cvesSummaryResponseMetaConfidenceInfoJSON struct {
	Annotations apijson.Field
	Level       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsSummaryResponseMetaConfidenceInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesSummaryResponseMetaConfidenceInfoJSON) RawJSON() string {
	return r.raw
}

// Annotation associated with the result (e.g. outage or other type of event).
type CVEsSummaryResponseMetaConfidenceInfoAnnotation struct {
	// Data source for annotations.
	DataSource  CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource `json:"dataSource" api:"required"`
	Description string                                                     `json:"description" api:"required"`
	EndDate     time.Time                                                  `json:"endDate" api:"required" format:"date-time"`
	// Event type for annotations.
	EventType CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType `json:"eventType" api:"required"`
	// Whether event is a single point in time or a time range.
	IsInstantaneous bool                                                `json:"isInstantaneous" api:"required"`
	LinkedURL       string                                              `json:"linkedUrl" api:"required" format:"uri"`
	StartDate       time.Time                                           `json:"startDate" api:"required" format:"date-time"`
	Tags            []string                                            `json:"tags"`
	JSON            cvesSummaryResponseMetaConfidenceInfoAnnotationJSON `json:"-"`
}

// cvesSummaryResponseMetaConfidenceInfoAnnotationJSON contains the JSON metadata
// for the struct [CVEsSummaryResponseMetaConfidenceInfoAnnotation]
type cvesSummaryResponseMetaConfidenceInfoAnnotationJSON struct {
	DataSource      apijson.Field
	Description     apijson.Field
	EndDate         apijson.Field
	EventType       apijson.Field
	IsInstantaneous apijson.Field
	LinkedURL       apijson.Field
	StartDate       apijson.Field
	Tags            apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *CVEsSummaryResponseMetaConfidenceInfoAnnotation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesSummaryResponseMetaConfidenceInfoAnnotationJSON) RawJSON() string {
	return r.raw
}

// Data source for annotations.
type CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource string

const (
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceAll                CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "ALL"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceAIBots             CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "AI_BOTS"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceAIGateway          CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "AI_GATEWAY"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceBGP                CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "BGP"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceBots               CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "BOTS"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceConnectionAnomaly  CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "CONNECTION_ANOMALY"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceCT                 CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "CT"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDNS                CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "DNS"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDNSMagnitude       CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "DNS_MAGNITUDE"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDNSAS112           CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "DNS_AS112"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDos                CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "DOS"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceEmailRouting       CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "EMAIL_ROUTING"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceEmailSecurity      CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "EMAIL_SECURITY"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceFw                 CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "FW"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceFwPg               CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "FW_PG"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTP               CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTPControl        CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_CONTROL"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTPCrawlerReferer CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_CRAWLER_REFERER"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTPOrigins        CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_ORIGINS"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceIQI                CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "IQI"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceLeakedCredentials  CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "LEAKED_CREDENTIALS"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceNet                CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "NET"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceRobotsTXT          CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "ROBOTS_TXT"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceSpeed              CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "SPEED"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceWorkersAI          CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource = "WORKERS_AI"
)

func (r CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSource) IsKnown() bool {
	switch r {
	case CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceAll, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceAIBots, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceAIGateway, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceBGP, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceBots, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceConnectionAnomaly, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceCT, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDNS, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDNSMagnitude, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDNSAS112, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceDos, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceEmailRouting, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceEmailSecurity, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceFw, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceFwPg, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTP, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTPControl, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTPCrawlerReferer, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceHTTPOrigins, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceIQI, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceLeakedCredentials, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceNet, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceRobotsTXT, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceSpeed, CVEsSummaryResponseMetaConfidenceInfoAnnotationsDataSourceWorkersAI:
		return true
	}
	return false
}

// Event type for annotations.
type CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType string

const (
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypeGeneral           CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType = "GENERAL"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypeOutage            CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType = "OUTAGE"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypePartialProjection CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType = "PARTIAL_PROJECTION"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypePipeline          CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType = "PIPELINE"
	CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypeTrafficAnomaly    CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType = "TRAFFIC_ANOMALY"
)

func (r CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventType) IsKnown() bool {
	switch r {
	case CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypeGeneral, CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypeOutage, CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypePartialProjection, CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypePipeline, CVEsSummaryResponseMetaConfidenceInfoAnnotationsEventTypeTrafficAnomaly:
		return true
	}
	return false
}

type CVEsSummaryResponseMetaDateRange struct {
	// Adjusted end of date range.
	EndTime time.Time `json:"endTime" api:"required" format:"date-time"`
	// Adjusted start of date range.
	StartTime time.Time                            `json:"startTime" api:"required" format:"date-time"`
	JSON      cvesSummaryResponseMetaDateRangeJSON `json:"-"`
}

// cvesSummaryResponseMetaDateRangeJSON contains the JSON metadata for the struct
// [CVEsSummaryResponseMetaDateRange]
type cvesSummaryResponseMetaDateRangeJSON struct {
	EndTime     apijson.Field
	StartTime   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsSummaryResponseMetaDateRange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesSummaryResponseMetaDateRangeJSON) RawJSON() string {
	return r.raw
}

// Normalization method applied to the results. Refer to
// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
type CVEsSummaryResponseMetaNormalization string

const (
	CVEsSummaryResponseMetaNormalizationPercentage           CVEsSummaryResponseMetaNormalization = "PERCENTAGE"
	CVEsSummaryResponseMetaNormalizationMin0Max              CVEsSummaryResponseMetaNormalization = "MIN0_MAX"
	CVEsSummaryResponseMetaNormalizationMinMax               CVEsSummaryResponseMetaNormalization = "MIN_MAX"
	CVEsSummaryResponseMetaNormalizationRawValues            CVEsSummaryResponseMetaNormalization = "RAW_VALUES"
	CVEsSummaryResponseMetaNormalizationPercentageChange     CVEsSummaryResponseMetaNormalization = "PERCENTAGE_CHANGE"
	CVEsSummaryResponseMetaNormalizationRollingAverage       CVEsSummaryResponseMetaNormalization = "ROLLING_AVERAGE"
	CVEsSummaryResponseMetaNormalizationOverlappedPercentage CVEsSummaryResponseMetaNormalization = "OVERLAPPED_PERCENTAGE"
	CVEsSummaryResponseMetaNormalizationRatio                CVEsSummaryResponseMetaNormalization = "RATIO"
)

func (r CVEsSummaryResponseMetaNormalization) IsKnown() bool {
	switch r {
	case CVEsSummaryResponseMetaNormalizationPercentage, CVEsSummaryResponseMetaNormalizationMin0Max, CVEsSummaryResponseMetaNormalizationMinMax, CVEsSummaryResponseMetaNormalizationRawValues, CVEsSummaryResponseMetaNormalizationPercentageChange, CVEsSummaryResponseMetaNormalizationRollingAverage, CVEsSummaryResponseMetaNormalizationOverlappedPercentage, CVEsSummaryResponseMetaNormalizationRatio:
		return true
	}
	return false
}

type CVEsSummaryResponseMetaUnit struct {
	Name  string                          `json:"name" api:"required"`
	Value string                          `json:"value" api:"required"`
	JSON  cvesSummaryResponseMetaUnitJSON `json:"-"`
}

// cvesSummaryResponseMetaUnitJSON contains the JSON metadata for the struct
// [CVEsSummaryResponseMetaUnit]
type cvesSummaryResponseMetaUnitJSON struct {
	Name        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsSummaryResponseMetaUnit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesSummaryResponseMetaUnitJSON) RawJSON() string {
	return r.raw
}

type CVEsTimeseriesResponse struct {
	Meta        CVEsTimeseriesResponseMeta        `json:"meta" api:"required"`
	ExtraFields map[string]CVEsTimeseriesResponse `json:"-" api:"extrafields"`
	JSON        cvesTimeseriesResponseJSON        `json:"-"`
}

// cvesTimeseriesResponseJSON contains the JSON metadata for the struct
// [CVEsTimeseriesResponse]
type cvesTimeseriesResponseJSON struct {
	Meta        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesResponseJSON) RawJSON() string {
	return r.raw
}

type CVEsTimeseriesResponseMeta struct {
	// Aggregation interval of the results.
	AggInterval    CVEsTimeseriesResponseMetaAggInterval    `json:"aggInterval" api:"required"`
	ConfidenceInfo CVEsTimeseriesResponseMetaConfidenceInfo `json:"confidenceInfo" api:"required"`
	DateRange      []CVEsTimeseriesResponseMetaDateRange    `json:"dateRange" api:"required"`
	// Timestamp of the last dataset update.
	LastUpdated time.Time `json:"lastUpdated" api:"required,nullable" format:"date-time"`
	// Normalization method applied to the results. Refer to
	// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
	Normalization CVEsTimeseriesResponseMetaNormalization `json:"normalization" api:"required"`
	// Measurement units for the results.
	Units []CVEsTimeseriesResponseMetaUnit `json:"units" api:"required"`
	JSON  cvesTimeseriesResponseMetaJSON   `json:"-"`
}

// cvesTimeseriesResponseMetaJSON contains the JSON metadata for the struct
// [CVEsTimeseriesResponseMeta]
type cvesTimeseriesResponseMetaJSON struct {
	AggInterval    apijson.Field
	ConfidenceInfo apijson.Field
	DateRange      apijson.Field
	LastUpdated    apijson.Field
	Normalization  apijson.Field
	Units          apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CVEsTimeseriesResponseMeta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesResponseMetaJSON) RawJSON() string {
	return r.raw
}

// Aggregation interval of the results.
type CVEsTimeseriesResponseMetaAggInterval string

const (
	CVEsTimeseriesResponseMetaAggIntervalOneHour  CVEsTimeseriesResponseMetaAggInterval = "ONE_HOUR"
	CVEsTimeseriesResponseMetaAggIntervalOneDay   CVEsTimeseriesResponseMetaAggInterval = "ONE_DAY"
	CVEsTimeseriesResponseMetaAggIntervalOneWeek  CVEsTimeseriesResponseMetaAggInterval = "ONE_WEEK"
	CVEsTimeseriesResponseMetaAggIntervalOneMonth CVEsTimeseriesResponseMetaAggInterval = "ONE_MONTH"
	CVEsTimeseriesResponseMetaAggIntervalOneYear  CVEsTimeseriesResponseMetaAggInterval = "ONE_YEAR"
)

func (r CVEsTimeseriesResponseMetaAggInterval) IsKnown() bool {
	switch r {
	case CVEsTimeseriesResponseMetaAggIntervalOneHour, CVEsTimeseriesResponseMetaAggIntervalOneDay, CVEsTimeseriesResponseMetaAggIntervalOneWeek, CVEsTimeseriesResponseMetaAggIntervalOneMonth, CVEsTimeseriesResponseMetaAggIntervalOneYear:
		return true
	}
	return false
}

type CVEsTimeseriesResponseMetaConfidenceInfo struct {
	Annotations []CVEsTimeseriesResponseMetaConfidenceInfoAnnotation `json:"annotations" api:"required"`
	// Provides an indication of how much confidence Cloudflare has in the data.
	Level int64                                        `json:"level" api:"required"`
	JSON  cvesTimeseriesResponseMetaConfidenceInfoJSON `json:"-"`
}

// cvesTimeseriesResponseMetaConfidenceInfoJSON contains the JSON metadata for the
// struct [CVEsTimeseriesResponseMetaConfidenceInfo]
type cvesTimeseriesResponseMetaConfidenceInfoJSON struct {
	Annotations apijson.Field
	Level       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesResponseMetaConfidenceInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesResponseMetaConfidenceInfoJSON) RawJSON() string {
	return r.raw
}

// Annotation associated with the result (e.g. outage or other type of event).
type CVEsTimeseriesResponseMetaConfidenceInfoAnnotation struct {
	// Data source for annotations.
	DataSource  CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource `json:"dataSource" api:"required"`
	Description string                                                        `json:"description" api:"required"`
	EndDate     time.Time                                                     `json:"endDate" api:"required" format:"date-time"`
	// Event type for annotations.
	EventType CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType `json:"eventType" api:"required"`
	// Whether event is a single point in time or a time range.
	IsInstantaneous bool                                                   `json:"isInstantaneous" api:"required"`
	LinkedURL       string                                                 `json:"linkedUrl" api:"required" format:"uri"`
	StartDate       time.Time                                              `json:"startDate" api:"required" format:"date-time"`
	Tags            []string                                               `json:"tags"`
	JSON            cvesTimeseriesResponseMetaConfidenceInfoAnnotationJSON `json:"-"`
}

// cvesTimeseriesResponseMetaConfidenceInfoAnnotationJSON contains the JSON
// metadata for the struct [CVEsTimeseriesResponseMetaConfidenceInfoAnnotation]
type cvesTimeseriesResponseMetaConfidenceInfoAnnotationJSON struct {
	DataSource      apijson.Field
	Description     apijson.Field
	EndDate         apijson.Field
	EventType       apijson.Field
	IsInstantaneous apijson.Field
	LinkedURL       apijson.Field
	StartDate       apijson.Field
	Tags            apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *CVEsTimeseriesResponseMetaConfidenceInfoAnnotation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesResponseMetaConfidenceInfoAnnotationJSON) RawJSON() string {
	return r.raw
}

// Data source for annotations.
type CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource string

const (
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceAll                CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "ALL"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceAIBots             CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "AI_BOTS"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceAIGateway          CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "AI_GATEWAY"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceBGP                CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "BGP"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceBots               CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "BOTS"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceConnectionAnomaly  CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "CONNECTION_ANOMALY"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceCT                 CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "CT"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDNS                CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "DNS"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDNSMagnitude       CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "DNS_MAGNITUDE"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDNSAS112           CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "DNS_AS112"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDos                CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "DOS"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceEmailRouting       CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "EMAIL_ROUTING"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceEmailSecurity      CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "EMAIL_SECURITY"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceFw                 CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "FW"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceFwPg               CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "FW_PG"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTP               CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTPControl        CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_CONTROL"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTPCrawlerReferer CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_CRAWLER_REFERER"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTPOrigins        CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_ORIGINS"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceIQI                CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "IQI"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceLeakedCredentials  CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "LEAKED_CREDENTIALS"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceNet                CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "NET"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceRobotsTXT          CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "ROBOTS_TXT"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceSpeed              CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "SPEED"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceWorkersAI          CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource = "WORKERS_AI"
)

func (r CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSource) IsKnown() bool {
	switch r {
	case CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceAll, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceAIBots, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceAIGateway, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceBGP, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceBots, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceConnectionAnomaly, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceCT, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDNS, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDNSMagnitude, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDNSAS112, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceDos, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceEmailRouting, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceEmailSecurity, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceFw, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceFwPg, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTP, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTPControl, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTPCrawlerReferer, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceHTTPOrigins, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceIQI, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceLeakedCredentials, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceNet, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceRobotsTXT, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceSpeed, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsDataSourceWorkersAI:
		return true
	}
	return false
}

// Event type for annotations.
type CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType string

const (
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypeGeneral           CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType = "GENERAL"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypeOutage            CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType = "OUTAGE"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypePartialProjection CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType = "PARTIAL_PROJECTION"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypePipeline          CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType = "PIPELINE"
	CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypeTrafficAnomaly    CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType = "TRAFFIC_ANOMALY"
)

func (r CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventType) IsKnown() bool {
	switch r {
	case CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypeGeneral, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypeOutage, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypePartialProjection, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypePipeline, CVEsTimeseriesResponseMetaConfidenceInfoAnnotationsEventTypeTrafficAnomaly:
		return true
	}
	return false
}

type CVEsTimeseriesResponseMetaDateRange struct {
	// Adjusted end of date range.
	EndTime time.Time `json:"endTime" api:"required" format:"date-time"`
	// Adjusted start of date range.
	StartTime time.Time                               `json:"startTime" api:"required" format:"date-time"`
	JSON      cvesTimeseriesResponseMetaDateRangeJSON `json:"-"`
}

// cvesTimeseriesResponseMetaDateRangeJSON contains the JSON metadata for the
// struct [CVEsTimeseriesResponseMetaDateRange]
type cvesTimeseriesResponseMetaDateRangeJSON struct {
	EndTime     apijson.Field
	StartTime   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesResponseMetaDateRange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesResponseMetaDateRangeJSON) RawJSON() string {
	return r.raw
}

// Normalization method applied to the results. Refer to
// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
type CVEsTimeseriesResponseMetaNormalization string

const (
	CVEsTimeseriesResponseMetaNormalizationPercentage           CVEsTimeseriesResponseMetaNormalization = "PERCENTAGE"
	CVEsTimeseriesResponseMetaNormalizationMin0Max              CVEsTimeseriesResponseMetaNormalization = "MIN0_MAX"
	CVEsTimeseriesResponseMetaNormalizationMinMax               CVEsTimeseriesResponseMetaNormalization = "MIN_MAX"
	CVEsTimeseriesResponseMetaNormalizationRawValues            CVEsTimeseriesResponseMetaNormalization = "RAW_VALUES"
	CVEsTimeseriesResponseMetaNormalizationPercentageChange     CVEsTimeseriesResponseMetaNormalization = "PERCENTAGE_CHANGE"
	CVEsTimeseriesResponseMetaNormalizationRollingAverage       CVEsTimeseriesResponseMetaNormalization = "ROLLING_AVERAGE"
	CVEsTimeseriesResponseMetaNormalizationOverlappedPercentage CVEsTimeseriesResponseMetaNormalization = "OVERLAPPED_PERCENTAGE"
	CVEsTimeseriesResponseMetaNormalizationRatio                CVEsTimeseriesResponseMetaNormalization = "RATIO"
)

func (r CVEsTimeseriesResponseMetaNormalization) IsKnown() bool {
	switch r {
	case CVEsTimeseriesResponseMetaNormalizationPercentage, CVEsTimeseriesResponseMetaNormalizationMin0Max, CVEsTimeseriesResponseMetaNormalizationMinMax, CVEsTimeseriesResponseMetaNormalizationRawValues, CVEsTimeseriesResponseMetaNormalizationPercentageChange, CVEsTimeseriesResponseMetaNormalizationRollingAverage, CVEsTimeseriesResponseMetaNormalizationOverlappedPercentage, CVEsTimeseriesResponseMetaNormalizationRatio:
		return true
	}
	return false
}

type CVEsTimeseriesResponseMetaUnit struct {
	Name  string                             `json:"name" api:"required"`
	Value string                             `json:"value" api:"required"`
	JSON  cvesTimeseriesResponseMetaUnitJSON `json:"-"`
}

// cvesTimeseriesResponseMetaUnitJSON contains the JSON metadata for the struct
// [CVEsTimeseriesResponseMetaUnit]
type cvesTimeseriesResponseMetaUnitJSON struct {
	Name        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesResponseMetaUnit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesResponseMetaUnitJSON) RawJSON() string {
	return r.raw
}

type CVEsTimeseriesGroupsResponse struct {
	Meta        CVEsTimeseriesGroupsResponseMeta        `json:"meta" api:"required"`
	ExtraFields map[string]CVEsTimeseriesGroupsResponse `json:"-" api:"extrafields"`
	JSON        cvesTimeseriesGroupsResponseJSON        `json:"-"`
}

// cvesTimeseriesGroupsResponseJSON contains the JSON metadata for the struct
// [CVEsTimeseriesGroupsResponse]
type cvesTimeseriesGroupsResponseJSON struct {
	Meta        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesGroupsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesGroupsResponseJSON) RawJSON() string {
	return r.raw
}

type CVEsTimeseriesGroupsResponseMeta struct {
	// Aggregation interval of the results.
	AggInterval    CVEsTimeseriesGroupsResponseMetaAggInterval    `json:"aggInterval" api:"required"`
	ConfidenceInfo CVEsTimeseriesGroupsResponseMetaConfidenceInfo `json:"confidenceInfo" api:"required"`
	DateRange      []CVEsTimeseriesGroupsResponseMetaDateRange    `json:"dateRange" api:"required"`
	// Timestamp of the last dataset update.
	LastUpdated time.Time `json:"lastUpdated" api:"required,nullable" format:"date-time"`
	// Normalization method applied to the results. Refer to
	// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
	Normalization CVEsTimeseriesGroupsResponseMetaNormalization `json:"normalization" api:"required"`
	// Measurement units for the results.
	Units []CVEsTimeseriesGroupsResponseMetaUnit `json:"units" api:"required"`
	// Names of the series' keys, for dimensions keyed by ID: MITRE's CWE names, and
	// vendors' names.
	Labels map[string]string                    `json:"labels"`
	JSON   cvesTimeseriesGroupsResponseMetaJSON `json:"-"`
}

// cvesTimeseriesGroupsResponseMetaJSON contains the JSON metadata for the struct
// [CVEsTimeseriesGroupsResponseMeta]
type cvesTimeseriesGroupsResponseMetaJSON struct {
	AggInterval    apijson.Field
	ConfidenceInfo apijson.Field
	DateRange      apijson.Field
	LastUpdated    apijson.Field
	Normalization  apijson.Field
	Units          apijson.Field
	Labels         apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CVEsTimeseriesGroupsResponseMeta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesGroupsResponseMetaJSON) RawJSON() string {
	return r.raw
}

// Aggregation interval of the results.
type CVEsTimeseriesGroupsResponseMetaAggInterval string

const (
	CVEsTimeseriesGroupsResponseMetaAggIntervalOneHour  CVEsTimeseriesGroupsResponseMetaAggInterval = "ONE_HOUR"
	CVEsTimeseriesGroupsResponseMetaAggIntervalOneDay   CVEsTimeseriesGroupsResponseMetaAggInterval = "ONE_DAY"
	CVEsTimeseriesGroupsResponseMetaAggIntervalOneWeek  CVEsTimeseriesGroupsResponseMetaAggInterval = "ONE_WEEK"
	CVEsTimeseriesGroupsResponseMetaAggIntervalOneMonth CVEsTimeseriesGroupsResponseMetaAggInterval = "ONE_MONTH"
	CVEsTimeseriesGroupsResponseMetaAggIntervalOneYear  CVEsTimeseriesGroupsResponseMetaAggInterval = "ONE_YEAR"
)

func (r CVEsTimeseriesGroupsResponseMetaAggInterval) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsResponseMetaAggIntervalOneHour, CVEsTimeseriesGroupsResponseMetaAggIntervalOneDay, CVEsTimeseriesGroupsResponseMetaAggIntervalOneWeek, CVEsTimeseriesGroupsResponseMetaAggIntervalOneMonth, CVEsTimeseriesGroupsResponseMetaAggIntervalOneYear:
		return true
	}
	return false
}

type CVEsTimeseriesGroupsResponseMetaConfidenceInfo struct {
	Annotations []CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotation `json:"annotations" api:"required"`
	// Provides an indication of how much confidence Cloudflare has in the data.
	Level int64                                              `json:"level" api:"required"`
	JSON  cvesTimeseriesGroupsResponseMetaConfidenceInfoJSON `json:"-"`
}

// cvesTimeseriesGroupsResponseMetaConfidenceInfoJSON contains the JSON metadata
// for the struct [CVEsTimeseriesGroupsResponseMetaConfidenceInfo]
type cvesTimeseriesGroupsResponseMetaConfidenceInfoJSON struct {
	Annotations apijson.Field
	Level       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesGroupsResponseMetaConfidenceInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesGroupsResponseMetaConfidenceInfoJSON) RawJSON() string {
	return r.raw
}

// Annotation associated with the result (e.g. outage or other type of event).
type CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotation struct {
	// Data source for annotations.
	DataSource  CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource `json:"dataSource" api:"required"`
	Description string                                                              `json:"description" api:"required"`
	EndDate     time.Time                                                           `json:"endDate" api:"required" format:"date-time"`
	// Event type for annotations.
	EventType CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType `json:"eventType" api:"required"`
	// Whether event is a single point in time or a time range.
	IsInstantaneous bool                                                         `json:"isInstantaneous" api:"required"`
	LinkedURL       string                                                       `json:"linkedUrl" api:"required" format:"uri"`
	StartDate       time.Time                                                    `json:"startDate" api:"required" format:"date-time"`
	Tags            []string                                                     `json:"tags"`
	JSON            cvesTimeseriesGroupsResponseMetaConfidenceInfoAnnotationJSON `json:"-"`
}

// cvesTimeseriesGroupsResponseMetaConfidenceInfoAnnotationJSON contains the JSON
// metadata for the struct
// [CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotation]
type cvesTimeseriesGroupsResponseMetaConfidenceInfoAnnotationJSON struct {
	DataSource      apijson.Field
	Description     apijson.Field
	EndDate         apijson.Field
	EventType       apijson.Field
	IsInstantaneous apijson.Field
	LinkedURL       apijson.Field
	StartDate       apijson.Field
	Tags            apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesGroupsResponseMetaConfidenceInfoAnnotationJSON) RawJSON() string {
	return r.raw
}

// Data source for annotations.
type CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource string

const (
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceAll                CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "ALL"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceAIBots             CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "AI_BOTS"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceAIGateway          CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "AI_GATEWAY"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceBGP                CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "BGP"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceBots               CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "BOTS"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceConnectionAnomaly  CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "CONNECTION_ANOMALY"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceCT                 CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "CT"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDNS                CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "DNS"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDNSMagnitude       CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "DNS_MAGNITUDE"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDNSAS112           CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "DNS_AS112"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDos                CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "DOS"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceEmailRouting       CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "EMAIL_ROUTING"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceEmailSecurity      CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "EMAIL_SECURITY"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceFw                 CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "FW"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceFwPg               CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "FW_PG"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTP               CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTPControl        CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_CONTROL"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTPCrawlerReferer CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_CRAWLER_REFERER"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTPOrigins        CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "HTTP_ORIGINS"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceIQI                CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "IQI"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceLeakedCredentials  CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "LEAKED_CREDENTIALS"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceNet                CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "NET"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceRobotsTXT          CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "ROBOTS_TXT"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceSpeed              CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "SPEED"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceWorkersAI          CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource = "WORKERS_AI"
)

func (r CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSource) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceAll, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceAIBots, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceAIGateway, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceBGP, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceBots, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceConnectionAnomaly, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceCT, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDNS, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDNSMagnitude, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDNSAS112, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceDos, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceEmailRouting, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceEmailSecurity, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceFw, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceFwPg, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTP, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTPControl, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTPCrawlerReferer, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceHTTPOrigins, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceIQI, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceLeakedCredentials, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceNet, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceRobotsTXT, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceSpeed, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsDataSourceWorkersAI:
		return true
	}
	return false
}

// Event type for annotations.
type CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType string

const (
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypeGeneral           CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType = "GENERAL"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypeOutage            CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType = "OUTAGE"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypePartialProjection CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType = "PARTIAL_PROJECTION"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypePipeline          CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType = "PIPELINE"
	CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypeTrafficAnomaly    CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType = "TRAFFIC_ANOMALY"
)

func (r CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventType) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypeGeneral, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypeOutage, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypePartialProjection, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypePipeline, CVEsTimeseriesGroupsResponseMetaConfidenceInfoAnnotationsEventTypeTrafficAnomaly:
		return true
	}
	return false
}

type CVEsTimeseriesGroupsResponseMetaDateRange struct {
	// Adjusted end of date range.
	EndTime time.Time `json:"endTime" api:"required" format:"date-time"`
	// Adjusted start of date range.
	StartTime time.Time                                     `json:"startTime" api:"required" format:"date-time"`
	JSON      cvesTimeseriesGroupsResponseMetaDateRangeJSON `json:"-"`
}

// cvesTimeseriesGroupsResponseMetaDateRangeJSON contains the JSON metadata for the
// struct [CVEsTimeseriesGroupsResponseMetaDateRange]
type cvesTimeseriesGroupsResponseMetaDateRangeJSON struct {
	EndTime     apijson.Field
	StartTime   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesGroupsResponseMetaDateRange) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesGroupsResponseMetaDateRangeJSON) RawJSON() string {
	return r.raw
}

// Normalization method applied to the results. Refer to
// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
type CVEsTimeseriesGroupsResponseMetaNormalization string

const (
	CVEsTimeseriesGroupsResponseMetaNormalizationPercentage           CVEsTimeseriesGroupsResponseMetaNormalization = "PERCENTAGE"
	CVEsTimeseriesGroupsResponseMetaNormalizationMin0Max              CVEsTimeseriesGroupsResponseMetaNormalization = "MIN0_MAX"
	CVEsTimeseriesGroupsResponseMetaNormalizationMinMax               CVEsTimeseriesGroupsResponseMetaNormalization = "MIN_MAX"
	CVEsTimeseriesGroupsResponseMetaNormalizationRawValues            CVEsTimeseriesGroupsResponseMetaNormalization = "RAW_VALUES"
	CVEsTimeseriesGroupsResponseMetaNormalizationPercentageChange     CVEsTimeseriesGroupsResponseMetaNormalization = "PERCENTAGE_CHANGE"
	CVEsTimeseriesGroupsResponseMetaNormalizationRollingAverage       CVEsTimeseriesGroupsResponseMetaNormalization = "ROLLING_AVERAGE"
	CVEsTimeseriesGroupsResponseMetaNormalizationOverlappedPercentage CVEsTimeseriesGroupsResponseMetaNormalization = "OVERLAPPED_PERCENTAGE"
	CVEsTimeseriesGroupsResponseMetaNormalizationRatio                CVEsTimeseriesGroupsResponseMetaNormalization = "RATIO"
)

func (r CVEsTimeseriesGroupsResponseMetaNormalization) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsResponseMetaNormalizationPercentage, CVEsTimeseriesGroupsResponseMetaNormalizationMin0Max, CVEsTimeseriesGroupsResponseMetaNormalizationMinMax, CVEsTimeseriesGroupsResponseMetaNormalizationRawValues, CVEsTimeseriesGroupsResponseMetaNormalizationPercentageChange, CVEsTimeseriesGroupsResponseMetaNormalizationRollingAverage, CVEsTimeseriesGroupsResponseMetaNormalizationOverlappedPercentage, CVEsTimeseriesGroupsResponseMetaNormalizationRatio:
		return true
	}
	return false
}

type CVEsTimeseriesGroupsResponseMetaUnit struct {
	Name  string                                   `json:"name" api:"required"`
	Value string                                   `json:"value" api:"required"`
	JSON  cvesTimeseriesGroupsResponseMetaUnitJSON `json:"-"`
}

// cvesTimeseriesGroupsResponseMetaUnitJSON contains the JSON metadata for the
// struct [CVEsTimeseriesGroupsResponseMetaUnit]
type cvesTimeseriesGroupsResponseMetaUnitJSON struct {
	Name        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesGroupsResponseMetaUnit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesGroupsResponseMetaUnitJSON) RawJSON() string {
	return r.raw
}

type CVEsListParams struct {
	// Filters results by the name of the CVE Numbering Authority (CNA) that assigned
	// the CVE ID, as in the `assigner` dimension. `UNKNOWN` is CVEs whose CNA NVD
	// doesn't name.
	Assigner param.Field[[]string] `query:"assigner"`
	// Filters results by the name of the organization that gave the CVE's lead CVSS
	// score, as in the `cvss_source` dimension. `UNSCORED` is CVEs with no score yet.
	CvssSource param.Field[[]string] `query:"cvssSource"`
	// Filters CVEs published before this time.
	DateEnd param.Field[time.Time] `query:"dateEnd" format:"date-time"`
	// Filters CVEs published in a relative date range ending at the current time:
	// `<n>d` for days (up to `364d`) or `<n>w` for weeks (up to `52w`). Mutually
	// exclusive with `dateStart`/`dateEnd`.
	DateRange param.Field[string] `query:"dateRange"`
	// Filters CVEs published at or after this time.
	DateStart param.Field[time.Time] `query:"dateStart" format:"date-time"`
	// Format in which results will be returned.
	Format param.Field[CVEsListParamsFormat] `query:"format"`
	// Filters results by whether the CVE is in CISA's Known Exploited Vulnerabilities
	// (KEV) catalog.
	Kev param.Field[bool] `query:"kev"`
	// Limits the number of CVEs returned, up to 100.
	Limit param.Field[int64] `query:"limit"`
	// Skips the specified number of CVEs, up to 1,000,000.
	Offset param.Field[int64] `query:"offset"`
	// Searches CVEs. An ID, its start or its number (`CVE-2021-44228`, `2021-442`,
	// `44228`) match by ID, and a year (`2021`) matches its IDs; other text matches
	// the title, description, products and weaknesses, up to the 50 best matches,
	// before the filters and sort apply.
	Query param.Field[string] `query:"query"`
	// Filters CVEs whose lead CVSS score is at most this, from 0 to 10. Leaves out
	// unscored CVEs.
	ScoreMax param.Field[float64] `query:"scoreMax"`
	// Filters CVEs whose lead CVSS score is at least this, from 0 to 10. Leaves out
	// unscored CVEs.
	ScoreMin param.Field[float64] `query:"scoreMin"`
	// Filters results by the severity of the CVE's lead CVSS score. `UNSCORED` is CVEs
	// with no score yet.
	Severity param.Field[[]CVEsListParamsSeverity] `query:"severity"`
	// Sorts CVEs by when they were published or by their lead CVSS score. Sorting by
	// score leaves out unscored CVEs.
	SortBy param.Field[CVEsListParamsSortBy] `query:"sortBy"`
	// Sort order.
	SortOrder param.Field[CVEsListParamsSortOrder] `query:"sortOrder"`
	// Filters results by CVE state. Defaults to `PUBLISHED`, except when grouping by
	// state.
	State param.Field[[]CVEsListParamsState] `query:"state"`
}

// URLQuery serializes [CVEsListParams]'s query parameters as `url.Values`.
func (r CVEsListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Format in which results will be returned.
type CVEsListParamsFormat string

const (
	CVEsListParamsFormatJson CVEsListParamsFormat = "JSON"
	CVEsListParamsFormatCsv  CVEsListParamsFormat = "CSV"
)

func (r CVEsListParamsFormat) IsKnown() bool {
	switch r {
	case CVEsListParamsFormatJson, CVEsListParamsFormatCsv:
		return true
	}
	return false
}

type CVEsListParamsSeverity string

const (
	CVEsListParamsSeverityCritical CVEsListParamsSeverity = "CRITICAL"
	CVEsListParamsSeverityHigh     CVEsListParamsSeverity = "HIGH"
	CVEsListParamsSeverityMedium   CVEsListParamsSeverity = "MEDIUM"
	CVEsListParamsSeverityLow      CVEsListParamsSeverity = "LOW"
	CVEsListParamsSeverityNone     CVEsListParamsSeverity = "NONE"
	CVEsListParamsSeverityUnscored CVEsListParamsSeverity = "UNSCORED"
)

func (r CVEsListParamsSeverity) IsKnown() bool {
	switch r {
	case CVEsListParamsSeverityCritical, CVEsListParamsSeverityHigh, CVEsListParamsSeverityMedium, CVEsListParamsSeverityLow, CVEsListParamsSeverityNone, CVEsListParamsSeverityUnscored:
		return true
	}
	return false
}

// Sorts CVEs by when they were published or by their lead CVSS score. Sorting by
// score leaves out unscored CVEs.
type CVEsListParamsSortBy string

const (
	CVEsListParamsSortByPublished CVEsListParamsSortBy = "PUBLISHED"
	CVEsListParamsSortByScore     CVEsListParamsSortBy = "SCORE"
)

func (r CVEsListParamsSortBy) IsKnown() bool {
	switch r {
	case CVEsListParamsSortByPublished, CVEsListParamsSortByScore:
		return true
	}
	return false
}

// Sort order.
type CVEsListParamsSortOrder string

const (
	CVEsListParamsSortOrderAsc  CVEsListParamsSortOrder = "ASC"
	CVEsListParamsSortOrderDesc CVEsListParamsSortOrder = "DESC"
)

func (r CVEsListParamsSortOrder) IsKnown() bool {
	switch r {
	case CVEsListParamsSortOrderAsc, CVEsListParamsSortOrderDesc:
		return true
	}
	return false
}

type CVEsListParamsState string

const (
	CVEsListParamsStatePublished CVEsListParamsState = "PUBLISHED"
	CVEsListParamsStateRejected  CVEsListParamsState = "REJECTED"
)

func (r CVEsListParamsState) IsKnown() bool {
	switch r {
	case CVEsListParamsStatePublished, CVEsListParamsStateRejected:
		return true
	}
	return false
}

type CVEsListResponseEnvelope struct {
	Result  CVEsListResponse             `json:"result" api:"required"`
	Success bool                         `json:"success" api:"required"`
	JSON    cvesListResponseEnvelopeJSON `json:"-"`
}

// cvesListResponseEnvelopeJSON contains the JSON metadata for the struct
// [CVEsListResponseEnvelope]
type cvesListResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsListResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesListResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CVEsEPSSParams struct {
	// The last day of the history, inclusive, as `YYYY-MM-DD` in UTC. Defaults to the
	// latest day.
	DateEnd param.Field[time.Time] `query:"dateEnd" format:"date"`
	// Filters the history by a relative range of whole UTC days ending today: `<n>d`
	// for the last n days, today included (up to `364d`; today has no score until
	// FIRST publishes it, see `until`), or `<n>w` for weeks (up to `52w`). Append
	// `control` for the previous period, as in other `dateRange` parameters. Mutually
	// exclusive with `dateStart`/`dateEnd`; without any of them, the whole history is
	// returned.
	DateRange param.Field[string] `query:"dateRange"`
	// The first day of the history, inclusive, as `YYYY-MM-DD` in UTC. Defaults to the
	// start of the history.
	DateStart param.Field[time.Time] `query:"dateStart" format:"date"`
	// Format in which results will be returned.
	Format param.Field[CVEsEPSSParamsFormat] `query:"format"`
}

// URLQuery serializes [CVEsEPSSParams]'s query parameters as `url.Values`.
func (r CVEsEPSSParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Format in which results will be returned.
type CVEsEPSSParamsFormat string

const (
	CVEsEPSSParamsFormatJson CVEsEPSSParamsFormat = "JSON"
	CVEsEPSSParamsFormatCsv  CVEsEPSSParamsFormat = "CSV"
)

func (r CVEsEPSSParamsFormat) IsKnown() bool {
	switch r {
	case CVEsEPSSParamsFormatJson, CVEsEPSSParamsFormatCsv:
		return true
	}
	return false
}

type CVEsEPSSResponseEnvelope struct {
	Result  CVEsEPSSResponse             `json:"result" api:"required"`
	Success bool                         `json:"success" api:"required"`
	JSON    cvesEPSSResponseEnvelopeJSON `json:"-"`
}

// cvesEPSSResponseEnvelopeJSON contains the JSON metadata for the struct
// [CVEsEPSSResponseEnvelope]
type cvesEPSSResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsEPSSResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesEPSSResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CVEsGetParams struct {
	// Format in which results will be returned.
	Format param.Field[CVEsGetParamsFormat] `query:"format"`
}

// URLQuery serializes [CVEsGetParams]'s query parameters as `url.Values`.
func (r CVEsGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Format in which results will be returned.
type CVEsGetParamsFormat string

const (
	CVEsGetParamsFormatJson CVEsGetParamsFormat = "JSON"
	CVEsGetParamsFormatCsv  CVEsGetParamsFormat = "CSV"
)

func (r CVEsGetParamsFormat) IsKnown() bool {
	switch r {
	case CVEsGetParamsFormatJson, CVEsGetParamsFormatCsv:
		return true
	}
	return false
}

type CVEsGetResponseEnvelope struct {
	Result  CVEsGetResponse             `json:"result" api:"required"`
	Success bool                        `json:"success" api:"required"`
	JSON    cvesGetResponseEnvelopeJSON `json:"-"`
}

// cvesGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [CVEsGetResponseEnvelope]
type cvesGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CVEsSummaryParams struct {
	// Filters results by the name of the CVE Numbering Authority (CNA) that assigned
	// the CVE ID, as in the `assigner` dimension. `UNKNOWN` is CVEs whose CNA NVD
	// doesn't name.
	Assigner param.Field[[]string] `query:"assigner"`
	// Filters results by the name of the organization that gave the CVE's lead CVSS
	// score, as in the `cvss_source` dimension. `UNSCORED` is CVEs with no score yet.
	CvssSource param.Field[[]string] `query:"cvssSource"`
	// End of the date range (inclusive). Alternative to `dateRange`; provide together
	// with `dateStart`. When requesting comparison series, every series must resolve
	// to the same duration as the main series. Each `dateStart`/`dateEnd` is floored
	// to the nearest 15 minutes before evaluation, so windows whose durations match
	// only before alignment may be rejected.
	DateEnd param.Field[[]time.Time] `query:"dateEnd" format:"date-time"`
	// Filters results by relative date range ending at the current time, with each
	// value producing a separate series. Use `<n>d` for days (up to `364d`) or `<n>w`
	// for weeks (up to `52w`). Append `control` to request the equivalent previous
	// period for comparison: the comparison window is shifted back by the current
	// window's length rounded up to a whole number of weeks, so it keeps the same
	// weekday alignment and does not overlap the current window (e.g. `7dcontrol`
	// covers days -14 to -7, `10dcontrol` covers days -24 to -14). For example, pass
	// `7d` and `7dcontrol` to compare this week with the previous week. All series
	// must resolve to the same duration as the main series; relative ranges (including
	// `control`) satisfy this automatically. Use this parameter or set specific start
	// and end dates (`dateStart` and `dateEnd` parameters).
	DateRange param.Field[[]string] `query:"dateRange"`
	// Start of the date range. Alternative to `dateRange`; provide together with
	// `dateEnd`. When requesting comparison series, every series must resolve to the
	// same duration as the main series. Each `dateStart`/`dateEnd` is floored to the
	// nearest 15 minutes before evaluation, so windows whose durations match only
	// before alignment may be rejected.
	DateStart param.Field[[]time.Time] `query:"dateStart" format:"date-time"`
	// Format in which results will be returned.
	Format param.Field[CVEsSummaryParamsFormat] `query:"format"`
	// Filters results by whether the CVE is in CISA's Known Exploited Vulnerabilities
	// (KEV) catalog.
	Kev param.Field[bool] `query:"kev"`
	// Limits the number of items to the top ones within the date range, 10 by default.
	// Single-valued dimensions group the rest under `other`; `cwe`, `vendor` and
	// `cvss_version` leave them out. Minimum value is 2.
	LimitPerGroup param.Field[int64] `query:"limitPerGroup"`
	// Array of names used to label the series in the response.
	Name param.Field[[]string] `query:"name"`
	// Normalization method applied to the results. Refer to
	// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
	Normalization param.Field[CVEsSummaryParamsNormalization] `query:"normalization"`
	// Filters results by the severity of the CVE's lead CVSS score. `UNSCORED` is CVEs
	// with no score yet.
	Severity param.Field[[]CVEsSummaryParamsSeverity] `query:"severity"`
	// Filters results by CVE state. Defaults to `PUBLISHED`, except when grouping by
	// state.
	State param.Field[[]CVEsSummaryParamsState] `query:"state"`
}

// URLQuery serializes [CVEsSummaryParams]'s query parameters as `url.Values`.
func (r CVEsSummaryParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Specifies the CVE attribute by which to group the results. `cwe`, `vendor` and
// `cvss_version` count published CVEs, and a CVE counts once in each of its CWEs,
// vendors and CVSS versions, so their shares can add up to more than 100%.
type CVEsSummaryParamsDimension string

const (
	CVEsSummaryParamsDimensionSeverity    CVEsSummaryParamsDimension = "severity"
	CVEsSummaryParamsDimensionState       CVEsSummaryParamsDimension = "state"
	CVEsSummaryParamsDimensionAssigner    CVEsSummaryParamsDimension = "assigner"
	CVEsSummaryParamsDimensionKev         CVEsSummaryParamsDimension = "kev"
	CVEsSummaryParamsDimensionCvssSource  CVEsSummaryParamsDimension = "cvss_source"
	CVEsSummaryParamsDimensionCwe         CVEsSummaryParamsDimension = "cwe"
	CVEsSummaryParamsDimensionVendor      CVEsSummaryParamsDimension = "vendor"
	CVEsSummaryParamsDimensionCvssVersion CVEsSummaryParamsDimension = "cvss_version"
)

func (r CVEsSummaryParamsDimension) IsKnown() bool {
	switch r {
	case CVEsSummaryParamsDimensionSeverity, CVEsSummaryParamsDimensionState, CVEsSummaryParamsDimensionAssigner, CVEsSummaryParamsDimensionKev, CVEsSummaryParamsDimensionCvssSource, CVEsSummaryParamsDimensionCwe, CVEsSummaryParamsDimensionVendor, CVEsSummaryParamsDimensionCvssVersion:
		return true
	}
	return false
}

// Format in which results will be returned.
type CVEsSummaryParamsFormat string

const (
	CVEsSummaryParamsFormatJson CVEsSummaryParamsFormat = "JSON"
	CVEsSummaryParamsFormatCsv  CVEsSummaryParamsFormat = "CSV"
)

func (r CVEsSummaryParamsFormat) IsKnown() bool {
	switch r {
	case CVEsSummaryParamsFormatJson, CVEsSummaryParamsFormatCsv:
		return true
	}
	return false
}

// Normalization method applied to the results. Refer to
// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
type CVEsSummaryParamsNormalization string

const (
	CVEsSummaryParamsNormalizationRawValues  CVEsSummaryParamsNormalization = "RAW_VALUES"
	CVEsSummaryParamsNormalizationPercentage CVEsSummaryParamsNormalization = "PERCENTAGE"
)

func (r CVEsSummaryParamsNormalization) IsKnown() bool {
	switch r {
	case CVEsSummaryParamsNormalizationRawValues, CVEsSummaryParamsNormalizationPercentage:
		return true
	}
	return false
}

type CVEsSummaryParamsSeverity string

const (
	CVEsSummaryParamsSeverityCritical CVEsSummaryParamsSeverity = "CRITICAL"
	CVEsSummaryParamsSeverityHigh     CVEsSummaryParamsSeverity = "HIGH"
	CVEsSummaryParamsSeverityMedium   CVEsSummaryParamsSeverity = "MEDIUM"
	CVEsSummaryParamsSeverityLow      CVEsSummaryParamsSeverity = "LOW"
	CVEsSummaryParamsSeverityNone     CVEsSummaryParamsSeverity = "NONE"
	CVEsSummaryParamsSeverityUnscored CVEsSummaryParamsSeverity = "UNSCORED"
)

func (r CVEsSummaryParamsSeverity) IsKnown() bool {
	switch r {
	case CVEsSummaryParamsSeverityCritical, CVEsSummaryParamsSeverityHigh, CVEsSummaryParamsSeverityMedium, CVEsSummaryParamsSeverityLow, CVEsSummaryParamsSeverityNone, CVEsSummaryParamsSeverityUnscored:
		return true
	}
	return false
}

type CVEsSummaryParamsState string

const (
	CVEsSummaryParamsStatePublished CVEsSummaryParamsState = "PUBLISHED"
	CVEsSummaryParamsStateRejected  CVEsSummaryParamsState = "REJECTED"
)

func (r CVEsSummaryParamsState) IsKnown() bool {
	switch r {
	case CVEsSummaryParamsStatePublished, CVEsSummaryParamsStateRejected:
		return true
	}
	return false
}

type CVEsSummaryResponseEnvelope struct {
	Result  CVEsSummaryResponse             `json:"result" api:"required"`
	Success bool                            `json:"success" api:"required"`
	JSON    cvesSummaryResponseEnvelopeJSON `json:"-"`
}

// cvesSummaryResponseEnvelopeJSON contains the JSON metadata for the struct
// [CVEsSummaryResponseEnvelope]
type cvesSummaryResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsSummaryResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesSummaryResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CVEsTimeseriesParams struct {
	// Aggregation interval of the results, in UTC. Weeks start on Monday. `1h` is only
	// available for time series of up to 7 days. When omitted, it is selected from the
	// date range.
	AggInterval param.Field[CVEsTimeseriesParamsAggInterval] `query:"aggInterval"`
	// Filters results by the name of the CVE Numbering Authority (CNA) that assigned
	// the CVE ID, as in the `assigner` dimension. `UNKNOWN` is CVEs whose CNA NVD
	// doesn't name.
	Assigner param.Field[[]string] `query:"assigner"`
	// Filters results by the name of the organization that gave the CVE's lead CVSS
	// score, as in the `cvss_source` dimension. `UNSCORED` is CVEs with no score yet.
	CvssSource param.Field[[]string] `query:"cvssSource"`
	// End of the date range (inclusive). Alternative to `dateRange`; provide together
	// with `dateStart`. When requesting comparison series, every series must resolve
	// to the same duration as the main series. Each `dateStart`/`dateEnd` is floored
	// to the nearest 15 minutes before evaluation, so windows whose durations match
	// only before alignment may be rejected.
	DateEnd param.Field[[]time.Time] `query:"dateEnd" format:"date-time"`
	// Filters results by relative date range ending at the current time, with each
	// value producing a separate series. Use `<n>d` for days (up to `364d`) or `<n>w`
	// for weeks (up to `52w`). Append `control` to request the equivalent previous
	// period for comparison: the comparison window is shifted back by the current
	// window's length rounded up to a whole number of weeks, so it keeps the same
	// weekday alignment and does not overlap the current window (e.g. `7dcontrol`
	// covers days -14 to -7, `10dcontrol` covers days -24 to -14). For example, pass
	// `7d` and `7dcontrol` to compare this week with the previous week. All series
	// must resolve to the same duration as the main series; relative ranges (including
	// `control`) satisfy this automatically. Use this parameter or set specific start
	// and end dates (`dateStart` and `dateEnd` parameters).
	DateRange param.Field[[]string] `query:"dateRange"`
	// Start of the date range. Alternative to `dateRange`; provide together with
	// `dateEnd`. When requesting comparison series, every series must resolve to the
	// same duration as the main series. Each `dateStart`/`dateEnd` is floored to the
	// nearest 15 minutes before evaluation, so windows whose durations match only
	// before alignment may be rejected.
	DateStart param.Field[[]time.Time] `query:"dateStart" format:"date-time"`
	// Format in which results will be returned.
	Format param.Field[CVEsTimeseriesParamsFormat] `query:"format"`
	// Filters results by whether the CVE is in CISA's Known Exploited Vulnerabilities
	// (KEV) catalog.
	Kev param.Field[bool] `query:"kev"`
	// Array of names used to label the series in the response.
	Name param.Field[[]string] `query:"name"`
	// Filters results by the severity of the CVE's lead CVSS score. `UNSCORED` is CVEs
	// with no score yet.
	Severity param.Field[[]CVEsTimeseriesParamsSeverity] `query:"severity"`
	// Filters results by CVE state. Defaults to `PUBLISHED`, except when grouping by
	// state.
	State param.Field[[]CVEsTimeseriesParamsState] `query:"state"`
}

// URLQuery serializes [CVEsTimeseriesParams]'s query parameters as `url.Values`.
func (r CVEsTimeseriesParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Aggregation interval of the results, in UTC. Weeks start on Monday. `1h` is only
// available for time series of up to 7 days. When omitted, it is selected from the
// date range.
type CVEsTimeseriesParamsAggInterval string

const (
	CVEsTimeseriesParamsAggInterval1h CVEsTimeseriesParamsAggInterval = "1h"
	CVEsTimeseriesParamsAggInterval1d CVEsTimeseriesParamsAggInterval = "1d"
	CVEsTimeseriesParamsAggInterval1w CVEsTimeseriesParamsAggInterval = "1w"
	CVEsTimeseriesParamsAggInterval1M CVEsTimeseriesParamsAggInterval = "1M"
	CVEsTimeseriesParamsAggInterval1y CVEsTimeseriesParamsAggInterval = "1y"
)

func (r CVEsTimeseriesParamsAggInterval) IsKnown() bool {
	switch r {
	case CVEsTimeseriesParamsAggInterval1h, CVEsTimeseriesParamsAggInterval1d, CVEsTimeseriesParamsAggInterval1w, CVEsTimeseriesParamsAggInterval1M, CVEsTimeseriesParamsAggInterval1y:
		return true
	}
	return false
}

// Format in which results will be returned.
type CVEsTimeseriesParamsFormat string

const (
	CVEsTimeseriesParamsFormatJson CVEsTimeseriesParamsFormat = "JSON"
	CVEsTimeseriesParamsFormatCsv  CVEsTimeseriesParamsFormat = "CSV"
)

func (r CVEsTimeseriesParamsFormat) IsKnown() bool {
	switch r {
	case CVEsTimeseriesParamsFormatJson, CVEsTimeseriesParamsFormatCsv:
		return true
	}
	return false
}

type CVEsTimeseriesParamsSeverity string

const (
	CVEsTimeseriesParamsSeverityCritical CVEsTimeseriesParamsSeverity = "CRITICAL"
	CVEsTimeseriesParamsSeverityHigh     CVEsTimeseriesParamsSeverity = "HIGH"
	CVEsTimeseriesParamsSeverityMedium   CVEsTimeseriesParamsSeverity = "MEDIUM"
	CVEsTimeseriesParamsSeverityLow      CVEsTimeseriesParamsSeverity = "LOW"
	CVEsTimeseriesParamsSeverityNone     CVEsTimeseriesParamsSeverity = "NONE"
	CVEsTimeseriesParamsSeverityUnscored CVEsTimeseriesParamsSeverity = "UNSCORED"
)

func (r CVEsTimeseriesParamsSeverity) IsKnown() bool {
	switch r {
	case CVEsTimeseriesParamsSeverityCritical, CVEsTimeseriesParamsSeverityHigh, CVEsTimeseriesParamsSeverityMedium, CVEsTimeseriesParamsSeverityLow, CVEsTimeseriesParamsSeverityNone, CVEsTimeseriesParamsSeverityUnscored:
		return true
	}
	return false
}

type CVEsTimeseriesParamsState string

const (
	CVEsTimeseriesParamsStatePublished CVEsTimeseriesParamsState = "PUBLISHED"
	CVEsTimeseriesParamsStateRejected  CVEsTimeseriesParamsState = "REJECTED"
)

func (r CVEsTimeseriesParamsState) IsKnown() bool {
	switch r {
	case CVEsTimeseriesParamsStatePublished, CVEsTimeseriesParamsStateRejected:
		return true
	}
	return false
}

type CVEsTimeseriesResponseEnvelope struct {
	Result  CVEsTimeseriesResponse             `json:"result" api:"required"`
	Success bool                               `json:"success" api:"required"`
	JSON    cvesTimeseriesResponseEnvelopeJSON `json:"-"`
}

// cvesTimeseriesResponseEnvelopeJSON contains the JSON metadata for the struct
// [CVEsTimeseriesResponseEnvelope]
type cvesTimeseriesResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CVEsTimeseriesGroupsParams struct {
	// Aggregation interval of the results, in UTC. Weeks start on Monday. When
	// omitted, it is selected from the date range.
	AggInterval param.Field[CVEsTimeseriesGroupsParamsAggInterval] `query:"aggInterval"`
	// Filters results by the name of the CVE Numbering Authority (CNA) that assigned
	// the CVE ID, as in the `assigner` dimension. `UNKNOWN` is CVEs whose CNA NVD
	// doesn't name.
	Assigner param.Field[[]string] `query:"assigner"`
	// Filters results by the name of the organization that gave the CVE's lead CVSS
	// score, as in the `cvss_source` dimension. `UNSCORED` is CVEs with no score yet.
	CvssSource param.Field[[]string] `query:"cvssSource"`
	// End of the date range (inclusive). Alternative to `dateRange`; provide together
	// with `dateStart`. When requesting comparison series, every series must resolve
	// to the same duration as the main series. Each `dateStart`/`dateEnd` is floored
	// to the nearest 15 minutes before evaluation, so windows whose durations match
	// only before alignment may be rejected.
	DateEnd param.Field[[]time.Time] `query:"dateEnd" format:"date-time"`
	// Filters results by relative date range ending at the current time, with each
	// value producing a separate series. Use `<n>d` for days (up to `364d`) or `<n>w`
	// for weeks (up to `52w`). Append `control` to request the equivalent previous
	// period for comparison: the comparison window is shifted back by the current
	// window's length rounded up to a whole number of weeks, so it keeps the same
	// weekday alignment and does not overlap the current window (e.g. `7dcontrol`
	// covers days -14 to -7, `10dcontrol` covers days -24 to -14). For example, pass
	// `7d` and `7dcontrol` to compare this week with the previous week. All series
	// must resolve to the same duration as the main series; relative ranges (including
	// `control`) satisfy this automatically. Use this parameter or set specific start
	// and end dates (`dateStart` and `dateEnd` parameters).
	DateRange param.Field[[]string] `query:"dateRange"`
	// Start of the date range. Alternative to `dateRange`; provide together with
	// `dateEnd`. When requesting comparison series, every series must resolve to the
	// same duration as the main series. Each `dateStart`/`dateEnd` is floored to the
	// nearest 15 minutes before evaluation, so windows whose durations match only
	// before alignment may be rejected.
	DateStart param.Field[[]time.Time] `query:"dateStart" format:"date-time"`
	// Format in which results will be returned.
	Format param.Field[CVEsTimeseriesGroupsParamsFormat] `query:"format"`
	// Filters results by whether the CVE is in CISA's Known Exploited Vulnerabilities
	// (KEV) catalog.
	Kev param.Field[bool] `query:"kev"`
	// Limits the number of items to the top ones within the date range, 10 by default.
	// Single-valued dimensions group the rest under `other`; `cwe`, `vendor` and
	// `cvss_version` leave them out. Minimum value is 2.
	LimitPerGroup param.Field[int64] `query:"limitPerGroup"`
	// Array of names used to label the series in the response.
	Name param.Field[[]string] `query:"name"`
	// Normalization method applied to the results. Refer to
	// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
	Normalization param.Field[CVEsTimeseriesGroupsParamsNormalization] `query:"normalization"`
	// Filters results by the severity of the CVE's lead CVSS score. `UNSCORED` is CVEs
	// with no score yet.
	Severity param.Field[[]CVEsTimeseriesGroupsParamsSeverity] `query:"severity"`
	// Filters results by CVE state. Defaults to `PUBLISHED`, except when grouping by
	// state.
	State param.Field[[]CVEsTimeseriesGroupsParamsState] `query:"state"`
}

// URLQuery serializes [CVEsTimeseriesGroupsParams]'s query parameters as
// `url.Values`.
func (r CVEsTimeseriesGroupsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Specifies the CVE attribute by which to group the results. `cwe`, `vendor` and
// `cvss_version` count published CVEs, and a CVE counts once in each of its CWEs,
// vendors and CVSS versions, so their shares can add up to more than 100%.
type CVEsTimeseriesGroupsParamsDimension string

const (
	CVEsTimeseriesGroupsParamsDimensionSeverity    CVEsTimeseriesGroupsParamsDimension = "severity"
	CVEsTimeseriesGroupsParamsDimensionState       CVEsTimeseriesGroupsParamsDimension = "state"
	CVEsTimeseriesGroupsParamsDimensionAssigner    CVEsTimeseriesGroupsParamsDimension = "assigner"
	CVEsTimeseriesGroupsParamsDimensionKev         CVEsTimeseriesGroupsParamsDimension = "kev"
	CVEsTimeseriesGroupsParamsDimensionCvssSource  CVEsTimeseriesGroupsParamsDimension = "cvss_source"
	CVEsTimeseriesGroupsParamsDimensionCwe         CVEsTimeseriesGroupsParamsDimension = "cwe"
	CVEsTimeseriesGroupsParamsDimensionVendor      CVEsTimeseriesGroupsParamsDimension = "vendor"
	CVEsTimeseriesGroupsParamsDimensionCvssVersion CVEsTimeseriesGroupsParamsDimension = "cvss_version"
)

func (r CVEsTimeseriesGroupsParamsDimension) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsParamsDimensionSeverity, CVEsTimeseriesGroupsParamsDimensionState, CVEsTimeseriesGroupsParamsDimensionAssigner, CVEsTimeseriesGroupsParamsDimensionKev, CVEsTimeseriesGroupsParamsDimensionCvssSource, CVEsTimeseriesGroupsParamsDimensionCwe, CVEsTimeseriesGroupsParamsDimensionVendor, CVEsTimeseriesGroupsParamsDimensionCvssVersion:
		return true
	}
	return false
}

// Aggregation interval of the results, in UTC. Weeks start on Monday. When
// omitted, it is selected from the date range.
type CVEsTimeseriesGroupsParamsAggInterval string

const (
	CVEsTimeseriesGroupsParamsAggInterval1d CVEsTimeseriesGroupsParamsAggInterval = "1d"
	CVEsTimeseriesGroupsParamsAggInterval1w CVEsTimeseriesGroupsParamsAggInterval = "1w"
	CVEsTimeseriesGroupsParamsAggInterval1M CVEsTimeseriesGroupsParamsAggInterval = "1M"
	CVEsTimeseriesGroupsParamsAggInterval1y CVEsTimeseriesGroupsParamsAggInterval = "1y"
)

func (r CVEsTimeseriesGroupsParamsAggInterval) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsParamsAggInterval1d, CVEsTimeseriesGroupsParamsAggInterval1w, CVEsTimeseriesGroupsParamsAggInterval1M, CVEsTimeseriesGroupsParamsAggInterval1y:
		return true
	}
	return false
}

// Format in which results will be returned.
type CVEsTimeseriesGroupsParamsFormat string

const (
	CVEsTimeseriesGroupsParamsFormatJson CVEsTimeseriesGroupsParamsFormat = "JSON"
	CVEsTimeseriesGroupsParamsFormatCsv  CVEsTimeseriesGroupsParamsFormat = "CSV"
)

func (r CVEsTimeseriesGroupsParamsFormat) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsParamsFormatJson, CVEsTimeseriesGroupsParamsFormatCsv:
		return true
	}
	return false
}

// Normalization method applied to the results. Refer to
// [Normalization methods](https://developers.cloudflare.com/radar/concepts/normalization/).
type CVEsTimeseriesGroupsParamsNormalization string

const (
	CVEsTimeseriesGroupsParamsNormalizationRawValues  CVEsTimeseriesGroupsParamsNormalization = "RAW_VALUES"
	CVEsTimeseriesGroupsParamsNormalizationPercentage CVEsTimeseriesGroupsParamsNormalization = "PERCENTAGE"
)

func (r CVEsTimeseriesGroupsParamsNormalization) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsParamsNormalizationRawValues, CVEsTimeseriesGroupsParamsNormalizationPercentage:
		return true
	}
	return false
}

type CVEsTimeseriesGroupsParamsSeverity string

const (
	CVEsTimeseriesGroupsParamsSeverityCritical CVEsTimeseriesGroupsParamsSeverity = "CRITICAL"
	CVEsTimeseriesGroupsParamsSeverityHigh     CVEsTimeseriesGroupsParamsSeverity = "HIGH"
	CVEsTimeseriesGroupsParamsSeverityMedium   CVEsTimeseriesGroupsParamsSeverity = "MEDIUM"
	CVEsTimeseriesGroupsParamsSeverityLow      CVEsTimeseriesGroupsParamsSeverity = "LOW"
	CVEsTimeseriesGroupsParamsSeverityNone     CVEsTimeseriesGroupsParamsSeverity = "NONE"
	CVEsTimeseriesGroupsParamsSeverityUnscored CVEsTimeseriesGroupsParamsSeverity = "UNSCORED"
)

func (r CVEsTimeseriesGroupsParamsSeverity) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsParamsSeverityCritical, CVEsTimeseriesGroupsParamsSeverityHigh, CVEsTimeseriesGroupsParamsSeverityMedium, CVEsTimeseriesGroupsParamsSeverityLow, CVEsTimeseriesGroupsParamsSeverityNone, CVEsTimeseriesGroupsParamsSeverityUnscored:
		return true
	}
	return false
}

type CVEsTimeseriesGroupsParamsState string

const (
	CVEsTimeseriesGroupsParamsStatePublished CVEsTimeseriesGroupsParamsState = "PUBLISHED"
	CVEsTimeseriesGroupsParamsStateRejected  CVEsTimeseriesGroupsParamsState = "REJECTED"
)

func (r CVEsTimeseriesGroupsParamsState) IsKnown() bool {
	switch r {
	case CVEsTimeseriesGroupsParamsStatePublished, CVEsTimeseriesGroupsParamsStateRejected:
		return true
	}
	return false
}

type CVEsTimeseriesGroupsResponseEnvelope struct {
	Result  CVEsTimeseriesGroupsResponse             `json:"result" api:"required"`
	Success bool                                     `json:"success" api:"required"`
	JSON    cvesTimeseriesGroupsResponseEnvelopeJSON `json:"-"`
}

// cvesTimeseriesGroupsResponseEnvelopeJSON contains the JSON metadata for the
// struct [CVEsTimeseriesGroupsResponseEnvelope]
type cvesTimeseriesGroupsResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsTimeseriesGroupsResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesTimeseriesGroupsResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}
