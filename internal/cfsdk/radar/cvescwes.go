// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package radar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apiquery"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/param"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/requestconfig"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
)

// CVEsCWEsService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCVEsCWEsService] method instead.
type CVEsCWEsService struct {
	Options []option.RequestOption
}

// NewCVEsCWEsService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCVEsCWEsService(opts ...option.RequestOption) (r *CVEsCWEsService) {
	r = &CVEsCWEsService{}
	r.Options = opts
	return
}

// Retrieves everything MITRE's CWE catalog keeps about a weakness, category,
// grouping or view, synced weekly: what CVE details show, plus background details,
// technical nuance, notes, references and every observed example. Fields MITRE
// gives nothing for are left out.
func (r *CVEsCWEsService) Get(ctx context.Context, cweID string, query CVEsCWEsGetParams, opts ...option.RequestOption) (res *CVEsCWEsGetResponse, err error) {
	var env CVEsCWEsGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if cweID == "" {
		err = errors.New("missing required cwe_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("radar/cves/cwes/%s", cweID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type CVEsCWEsGetResponse struct {
	// MITRE's CWE entry.
	Cwe  CVEsCWEsGetResponseCwe  `json:"cwe" api:"required"`
	JSON cvesCWEsGetResponseJSON `json:"-"`
}

// cvesCWEsGetResponseJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponse]
type cvesCWEsGetResponseJSON struct {
	Cwe         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseJSON) RawJSON() string {
	return r.raw
}

// MITRE's CWE entry.
type CVEsCWEsGetResponseCwe struct {
	// The CWE ID.
	ID string `json:"id" api:"required"`
	// What the entry is in MITRE's catalog.
	Kind CVEsCWEsGetResponseCweKind `json:"kind" api:"required"`
	// MITRE's name.
	Name string `json:"name" api:"required"`
	// MITRE's status, e.g. `Draft`.
	Status string `json:"status" api:"required"`
	// MITRE's value, e.g. `Pillar`, `Class`, `Base`, `Variant`, `Compound`.
	Abstraction string `json:"abstraction"`
	// Resources it affects, e.g. `Memory`.
	AffectedResources []string `json:"affectedResources"`
	// Other names for it.
	AlternateTerms []CVEsCWEsGetResponseCweAlternateTerm `json:"alternateTerms"`
	// IDs of CAPEC attack patterns that exploit it.
	AttackPatterns []string `json:"attackPatterns"`
	// Background to understand it.
	BackgroundDetails []string `json:"backgroundDetails"`
	// What exploiting it can lead to.
	Consequences []CVEsCWEsGetResponseCweConsequence `json:"consequences"`
	// MITRE's description.
	Description string `json:"description"`
	// Ways to detect it.
	DetectionMethods []CVEsCWEsGetResponseCweDetectionMethod `json:"detectionMethods"`
	// MITRE's longer description.
	ExtendedDescription string `json:"extendedDescription"`
	// Functional areas it shows up in, e.g. `Authentication`.
	FunctionalAreas []string `json:"functionalAreas"`
	// When in the lifecycle it gets introduced.
	Introduction []CVEsCWEsGetResponseCweIntroduction `json:"introduction"`
	// MITRE's value, e.g. `High`, `Medium`, `Low`.
	LikelihoodOfExploit string `json:"likelihoodOfExploit"`
	// Whether CVEs should cite it.
	MappingUsage string `json:"mappingUsage"`
	// Ways to prevent it or limit its impact.
	Mitigations []CVEsCWEsGetResponseCweMitigation `json:"mitigations"`
	// When MITRE last changed it, `YYYY-MM-DD`.
	Modified string `json:"modified"`
	// MITRE's notes.
	Notes []CVEsCWEsGetResponseCweNote `json:"notes"`
	// Real vulnerabilities that show it.
	ObservedExamples []CVEsCWEsGetResponseCweObservedExample `json:"observedExamples"`
	// Whether it occurs on its own or results from another weakness.
	Ordinalities []CVEsCWEsGetResponseCweOrdinality `json:"ordinalities"`
	// The CWEs it's a child of in the Research Concepts view (CWE-1000), else in any
	// view, primary first.
	Parents []CVEsCWEsGetResponseCweParent `json:"parents"`
	// Where it shows up, and how often.
	Platforms CVEsCWEsGetResponseCwePlatforms `json:"platforms"`
	// Sources MITRE cites.
	References []CVEsCWEsGetResponseCweReference `json:"references"`
	// How it relates to other CWEs.
	RelatedWeaknesses []CVEsCWEsGetResponseCweRelatedWeakness `json:"relatedWeaknesses"`
	// When MITRE added it, `YYYY-MM-DD`.
	Submitted string `json:"submitted"`
	// Entries in other taxonomies it maps to.
	TaxonomyMappings []CVEsCWEsGetResponseCweTaxonomyMapping `json:"taxonomyMappings"`
	// Technical subtleties of it.
	TechnicalNuance string                     `json:"technicalNuance"`
	JSON            cvesCWEsGetResponseCweJSON `json:"-"`
}

// cvesCWEsGetResponseCweJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCwe]
type cvesCWEsGetResponseCweJSON struct {
	ID                  apijson.Field
	Kind                apijson.Field
	Name                apijson.Field
	Status              apijson.Field
	Abstraction         apijson.Field
	AffectedResources   apijson.Field
	AlternateTerms      apijson.Field
	AttackPatterns      apijson.Field
	BackgroundDetails   apijson.Field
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
	Notes               apijson.Field
	ObservedExamples    apijson.Field
	Ordinalities        apijson.Field
	Parents             apijson.Field
	Platforms           apijson.Field
	References          apijson.Field
	RelatedWeaknesses   apijson.Field
	Submitted           apijson.Field
	TaxonomyMappings    apijson.Field
	TechnicalNuance     apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCwe) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweJSON) RawJSON() string {
	return r.raw
}

// What the entry is in MITRE's catalog.
type CVEsCWEsGetResponseCweKind string

const (
	CVEsCWEsGetResponseCweKindWeakness CVEsCWEsGetResponseCweKind = "WEAKNESS"
	CVEsCWEsGetResponseCweKindCategory CVEsCWEsGetResponseCweKind = "CATEGORY"
	CVEsCWEsGetResponseCweKindGrouping CVEsCWEsGetResponseCweKind = "GROUPING"
	CVEsCWEsGetResponseCweKindView     CVEsCWEsGetResponseCweKind = "VIEW"
)

func (r CVEsCWEsGetResponseCweKind) IsKnown() bool {
	switch r {
	case CVEsCWEsGetResponseCweKindWeakness, CVEsCWEsGetResponseCweKindCategory, CVEsCWEsGetResponseCweKindGrouping, CVEsCWEsGetResponseCweKindView:
		return true
	}
	return false
}

type CVEsCWEsGetResponseCweAlternateTerm struct {
	// Another name for it.
	Term string `json:"term" api:"required"`
	// Where the name is used.
	Description string                                  `json:"description"`
	JSON        cvesCWEsGetResponseCweAlternateTermJSON `json:"-"`
}

// cvesCWEsGetResponseCweAlternateTermJSON contains the JSON metadata for the
// struct [CVEsCWEsGetResponseCweAlternateTerm]
type cvesCWEsGetResponseCweAlternateTermJSON struct {
	Term        apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweAlternateTerm) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweAlternateTermJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweConsequence struct {
	// How, e.g. `Read Memory`.
	Impacts []string `json:"impacts" api:"required"`
	// What it hits, e.g. `Confidentiality`.
	Scopes []string `json:"scopes" api:"required"`
	// MITRE's value, e.g. `High`, `Medium`, `Low`.
	Likelihood string `json:"likelihood"`
	// More about the consequence.
	Note string                                `json:"note"`
	JSON cvesCWEsGetResponseCweConsequenceJSON `json:"-"`
}

// cvesCWEsGetResponseCweConsequenceJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCweConsequence]
type cvesCWEsGetResponseCweConsequenceJSON struct {
	Impacts     apijson.Field
	Scopes      apijson.Field
	Likelihood  apijson.Field
	Note        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweConsequence) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweConsequenceJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweDetectionMethod struct {
	// The method, e.g. `Automated Static Analysis`.
	Method string `json:"method" api:"required"`
	// How it detects the weakness.
	Description string `json:"description"`
	// MITRE's rating, e.g. `High`.
	Effectiveness string `json:"effectiveness"`
	// More about how effective it is.
	EffectivenessNotes string                                    `json:"effectivenessNotes"`
	JSON               cvesCWEsGetResponseCweDetectionMethodJSON `json:"-"`
}

// cvesCWEsGetResponseCweDetectionMethodJSON contains the JSON metadata for the
// struct [CVEsCWEsGetResponseCweDetectionMethod]
type cvesCWEsGetResponseCweDetectionMethodJSON struct {
	Method             apijson.Field
	Description        apijson.Field
	Effectiveness      apijson.Field
	EffectivenessNotes apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweDetectionMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweDetectionMethodJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweIntroduction struct {
	// The phase, e.g. `Implementation`.
	Phase string `json:"phase" api:"required"`
	// How it gets introduced then.
	Note string                                 `json:"note"`
	JSON cvesCWEsGetResponseCweIntroductionJSON `json:"-"`
}

// cvesCWEsGetResponseCweIntroductionJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCweIntroduction]
type cvesCWEsGetResponseCweIntroductionJSON struct {
	Phase       apijson.Field
	Note        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweIntroduction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweIntroductionJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweMitigation struct {
	// What to do.
	Description string `json:"description" api:"required"`
	// When to apply it, e.g. `Implementation`.
	Phases []string `json:"phases" api:"required"`
	// MITRE's rating, e.g. `High`.
	Effectiveness string `json:"effectiveness"`
	// More about how effective it is.
	EffectivenessNotes string `json:"effectivenessNotes"`
	// The strategy, e.g. `Input Validation`.
	Strategy string                               `json:"strategy"`
	JSON     cvesCWEsGetResponseCweMitigationJSON `json:"-"`
}

// cvesCWEsGetResponseCweMitigationJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCweMitigation]
type cvesCWEsGetResponseCweMitigationJSON struct {
	Description        apijson.Field
	Phases             apijson.Field
	Effectiveness      apijson.Field
	EffectivenessNotes apijson.Field
	Strategy           apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweMitigation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweMitigationJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweNote struct {
	// The note.
	Text string `json:"text" api:"required"`
	// e.g. `Relationship`, `Terminology`.
	Type string                         `json:"type"`
	JSON cvesCWEsGetResponseCweNoteJSON `json:"-"`
}

// cvesCWEsGetResponseCweNoteJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCweNote]
type cvesCWEsGetResponseCweNoteJSON struct {
	Text        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweNote) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweNoteJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweObservedExample struct {
	// How it shows the weakness.
	Description string `json:"description" api:"required"`
	// The example, usually a CVE ID.
	Reference string                                    `json:"reference" api:"required"`
	JSON      cvesCWEsGetResponseCweObservedExampleJSON `json:"-"`
}

// cvesCWEsGetResponseCweObservedExampleJSON contains the JSON metadata for the
// struct [CVEsCWEsGetResponseCweObservedExample]
type cvesCWEsGetResponseCweObservedExampleJSON struct {
	Description apijson.Field
	Reference   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweObservedExample) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweObservedExampleJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweOrdinality struct {
	// `Primary`, `Resultant` or `Indirect`.
	Ordinality string `json:"ordinality" api:"required"`
	// When it applies.
	Description string                               `json:"description"`
	JSON        cvesCWEsGetResponseCweOrdinalityJSON `json:"-"`
}

// cvesCWEsGetResponseCweOrdinalityJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCweOrdinality]
type cvesCWEsGetResponseCweOrdinalityJSON struct {
	Ordinality  apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweOrdinality) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweOrdinalityJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweParent struct {
	// The parent's CWE ID.
	ID string `json:"id" api:"required"`
	// The parent's name.
	Name string                           `json:"name"`
	JSON cvesCWEsGetResponseCweParentJSON `json:"-"`
}

// cvesCWEsGetResponseCweParentJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCweParent]
type cvesCWEsGetResponseCweParentJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweParent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweParentJSON) RawJSON() string {
	return r.raw
}

// Where it shows up, and how often.
type CVEsCWEsGetResponseCwePlatforms struct {
	// Hardware architectures.
	Architectures []CVEsCWEsGetResponseCwePlatformsArchitecture `json:"architectures"`
	// Programming languages.
	Languages []CVEsCWEsGetResponseCwePlatformsLanguage `json:"languages"`
	// Operating systems.
	OperatingSystems []CVEsCWEsGetResponseCwePlatformsOperatingSystem `json:"operatingSystems"`
	// Technologies, e.g. `Web Server`.
	Technologies []CVEsCWEsGetResponseCwePlatformsTechnology `json:"technologies"`
	JSON         cvesCWEsGetResponseCwePlatformsJSON         `json:"-"`
}

// cvesCWEsGetResponseCwePlatformsJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCwePlatforms]
type cvesCWEsGetResponseCwePlatformsJSON struct {
	Architectures    apijson.Field
	Languages        apijson.Field
	OperatingSystems apijson.Field
	Technologies     apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCwePlatforms) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCwePlatformsJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCwePlatformsArchitecture struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                          `json:"prevalence"`
	JSON       cvesCWEsGetResponseCwePlatformsArchitectureJSON `json:"-"`
}

// cvesCWEsGetResponseCwePlatformsArchitectureJSON contains the JSON metadata for
// the struct [CVEsCWEsGetResponseCwePlatformsArchitecture]
type cvesCWEsGetResponseCwePlatformsArchitectureJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCwePlatformsArchitecture) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCwePlatformsArchitectureJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCwePlatformsLanguage struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                      `json:"prevalence"`
	JSON       cvesCWEsGetResponseCwePlatformsLanguageJSON `json:"-"`
}

// cvesCWEsGetResponseCwePlatformsLanguageJSON contains the JSON metadata for the
// struct [CVEsCWEsGetResponseCwePlatformsLanguage]
type cvesCWEsGetResponseCwePlatformsLanguageJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCwePlatformsLanguage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCwePlatformsLanguageJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCwePlatformsOperatingSystem struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                             `json:"prevalence"`
	JSON       cvesCWEsGetResponseCwePlatformsOperatingSystemJSON `json:"-"`
}

// cvesCWEsGetResponseCwePlatformsOperatingSystemJSON contains the JSON metadata
// for the struct [CVEsCWEsGetResponseCwePlatformsOperatingSystem]
type cvesCWEsGetResponseCwePlatformsOperatingSystemJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCwePlatformsOperatingSystem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCwePlatformsOperatingSystemJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCwePlatformsTechnology struct {
	// MITRE's name, e.g. `Java`, or class, e.g. `Not Language-Specific`.
	Name string `json:"name" api:"required"`
	// MITRE's value, e.g. `Often`, `Sometimes`, `Rarely`, `Undetermined`.
	Prevalence string                                        `json:"prevalence"`
	JSON       cvesCWEsGetResponseCwePlatformsTechnologyJSON `json:"-"`
}

// cvesCWEsGetResponseCwePlatformsTechnologyJSON contains the JSON metadata for the
// struct [CVEsCWEsGetResponseCwePlatformsTechnology]
type cvesCWEsGetResponseCwePlatformsTechnologyJSON struct {
	Name        apijson.Field
	Prevalence  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCwePlatformsTechnology) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCwePlatformsTechnologyJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweReference struct {
	// MITRE's reference ID.
	ID string `json:"id" api:"required"`
	// The title.
	Title string `json:"title" api:"required"`
	// The authors.
	Authors []string `json:"authors"`
	// Where it was published.
	Publication string `json:"publication"`
	// The publisher.
	Publisher string `json:"publisher"`
	// Where in the source, e.g. `Chapter 10`.
	Section string `json:"section"`
	// Where to read it.
	URL string `json:"url"`
	// The year it was published.
	Year string                              `json:"year"`
	JSON cvesCWEsGetResponseCweReferenceJSON `json:"-"`
}

// cvesCWEsGetResponseCweReferenceJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseCweReference]
type cvesCWEsGetResponseCweReferenceJSON struct {
	ID          apijson.Field
	Title       apijson.Field
	Authors     apijson.Field
	Publication apijson.Field
	Publisher   apijson.Field
	Section     apijson.Field
	URL         apijson.Field
	Year        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweReference) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweReferenceJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweRelatedWeakness struct {
	// The related CWE's ID.
	ID string `json:"id" api:"required"`
	// e.g. `ChildOf`, `CanPrecede`.
	Nature string `json:"nature" api:"required"`
	// The view the relationship is in, e.g. `1000`.
	View string                                    `json:"view"`
	JSON cvesCWEsGetResponseCweRelatedWeaknessJSON `json:"-"`
}

// cvesCWEsGetResponseCweRelatedWeaknessJSON contains the JSON metadata for the
// struct [CVEsCWEsGetResponseCweRelatedWeakness]
type cvesCWEsGetResponseCweRelatedWeaknessJSON struct {
	ID          apijson.Field
	Nature      apijson.Field
	View        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweRelatedWeakness) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweRelatedWeaknessJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetResponseCweTaxonomyMapping struct {
	// The taxonomy.
	Taxonomy string `json:"taxonomy" api:"required"`
	// The entry's ID in it.
	ID string `json:"id"`
	// How well it fits, e.g. `Exact`, `CWE More Specific`.
	Fit string `json:"fit"`
	// The entry's name in it.
	Name string                                    `json:"name"`
	JSON cvesCWEsGetResponseCweTaxonomyMappingJSON `json:"-"`
}

// cvesCWEsGetResponseCweTaxonomyMappingJSON contains the JSON metadata for the
// struct [CVEsCWEsGetResponseCweTaxonomyMapping]
type cvesCWEsGetResponseCweTaxonomyMappingJSON struct {
	Taxonomy    apijson.Field
	ID          apijson.Field
	Fit         apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseCweTaxonomyMapping) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseCweTaxonomyMappingJSON) RawJSON() string {
	return r.raw
}

type CVEsCWEsGetParams struct {
	// Format in which results will be returned.
	Format param.Field[CVEsCWEsGetParamsFormat] `query:"format"`
}

// URLQuery serializes [CVEsCWEsGetParams]'s query parameters as `url.Values`.
func (r CVEsCWEsGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Format in which results will be returned.
type CVEsCWEsGetParamsFormat string

const (
	CVEsCWEsGetParamsFormatJson CVEsCWEsGetParamsFormat = "JSON"
	CVEsCWEsGetParamsFormatCsv  CVEsCWEsGetParamsFormat = "CSV"
)

func (r CVEsCWEsGetParamsFormat) IsKnown() bool {
	switch r {
	case CVEsCWEsGetParamsFormatJson, CVEsCWEsGetParamsFormatCsv:
		return true
	}
	return false
}

type CVEsCWEsGetResponseEnvelope struct {
	Result  CVEsCWEsGetResponse             `json:"result" api:"required"`
	Success bool                            `json:"success" api:"required"`
	JSON    cvesCWEsGetResponseEnvelopeJSON `json:"-"`
}

// cvesCWEsGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [CVEsCWEsGetResponseEnvelope]
type cvesCWEsGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCWEsGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCWEsGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}
