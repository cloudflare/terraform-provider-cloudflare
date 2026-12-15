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

// CVEsCAPECsService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCVEsCAPECsService] method instead.
type CVEsCAPECsService struct {
	Options []option.RequestOption
}

// NewCVEsCAPECsService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCVEsCAPECsService(opts ...option.RequestOption) (r *CVEsCAPECsService) {
	r = &CVEsCAPECsService{}
	r.Options = opts
	return
}

// Retrieves everything MITRE's CAPEC catalog says about an attack pattern, synced
// weekly. Fields MITRE gives nothing for are left out.
func (r *CVEsCAPECsService) Get(ctx context.Context, capecID string, query CVEsCAPECsGetParams, opts ...option.RequestOption) (res *CVEsCAPECsGetResponse, err error) {
	var env CVEsCAPECsGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if capecID == "" {
		err = errors.New("missing required capec_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("radar/cves/capecs/%s", capecID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type CVEsCAPECsGetResponse struct {
	// MITRE's CAPEC entry.
	Capec CVEsCAPECsGetResponseCapec `json:"capec" api:"required"`
	JSON  cvesCAPECsGetResponseJSON  `json:"-"`
}

// cvesCAPECsGetResponseJSON contains the JSON metadata for the struct
// [CVEsCAPECsGetResponse]
type cvesCAPECsGetResponseJSON struct {
	Capec       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseJSON) RawJSON() string {
	return r.raw
}

// MITRE's CAPEC entry.
type CVEsCAPECsGetResponseCapec struct {
	// The CAPEC ID.
	ID string `json:"id" api:"required"`
	// MITRE's name.
	Name string `json:"name" api:"required"`
	// MITRE's status, e.g. `Draft`.
	Status string `json:"status" api:"required"`
	// Other names for it.
	AlternateTerms []CVEsCAPECsGetResponseCapecAlternateTerm `json:"alternateTerms"`
	// MITRE ATT&CK techniques it maps to.
	AttackTechniques []CVEsCAPECsGetResponseCapecAttackTechnique `json:"attackTechniques"`
	// What a successful attack leads to.
	Consequences []CVEsCAPECsGetResponseCapecConsequence `json:"consequences"`
	// MITRE's description.
	Description string `json:"description"`
	// Example attacks.
	Examples []string `json:"examples"`
	// The steps of the attack, in order.
	ExecutionFlow []CVEsCAPECsGetResponseCapecExecutionFlow `json:"executionFlow"`
	// MITRE's longer description.
	ExtendedDescription string `json:"extendedDescription"`
	// Signs an attack is under way.
	Indicators []string `json:"indicators"`
	// Likelihood of attack.
	Likelihood string `json:"likelihood"`
	// Ways to prevent it.
	Mitigations []string `json:"mitigations"`
	// When MITRE last changed it, `YYYY-MM-DD`.
	Modified string `json:"modified"`
	// MITRE's notes.
	Notes []CVEsCAPECsGetResponseCapecNote `json:"notes"`
	// What must be true for the attack to work.
	Prerequisites []string `json:"prerequisites"`
	// Sources MITRE cites.
	References []CVEsCAPECsGetResponseCapecReference `json:"references"`
	// How it relates to other attack patterns.
	RelatedPatterns []CVEsCAPECsGetResponseCapecRelatedPattern `json:"relatedPatterns"`
	// CWEs it exploits.
	RelatedWeaknesses []string `json:"relatedWeaknesses"`
	// What an attacker needs to have.
	Resources []string `json:"resources"`
	// Typical severity.
	Severity string `json:"severity"`
	// What an attacker needs to know, and how well.
	Skills []CVEsCAPECsGetResponseCapecSkill `json:"skills"`
	// When MITRE added it, `YYYY-MM-DD`.
	Submitted string `json:"submitted"`
	// Entries in other taxonomies it maps to.
	TaxonomyMappings []CVEsCAPECsGetResponseCapecTaxonomyMapping `json:"taxonomyMappings"`
	JSON             cvesCAPECsGetResponseCapecJSON              `json:"-"`
}

// cvesCAPECsGetResponseCapecJSON contains the JSON metadata for the struct
// [CVEsCAPECsGetResponseCapec]
type cvesCAPECsGetResponseCapecJSON struct {
	ID                  apijson.Field
	Name                apijson.Field
	Status              apijson.Field
	AlternateTerms      apijson.Field
	AttackTechniques    apijson.Field
	Consequences        apijson.Field
	Description         apijson.Field
	Examples            apijson.Field
	ExecutionFlow       apijson.Field
	ExtendedDescription apijson.Field
	Indicators          apijson.Field
	Likelihood          apijson.Field
	Mitigations         apijson.Field
	Modified            apijson.Field
	Notes               apijson.Field
	Prerequisites       apijson.Field
	References          apijson.Field
	RelatedPatterns     apijson.Field
	RelatedWeaknesses   apijson.Field
	Resources           apijson.Field
	Severity            apijson.Field
	Skills              apijson.Field
	Submitted           apijson.Field
	TaxonomyMappings    apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapec) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecAlternateTerm struct {
	// Another name for it.
	Term string `json:"term" api:"required"`
	// Where the name is used.
	Description string                                      `json:"description"`
	JSON        cvesCAPECsGetResponseCapecAlternateTermJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecAlternateTermJSON contains the JSON metadata for the
// struct [CVEsCAPECsGetResponseCapecAlternateTerm]
type cvesCAPECsGetResponseCapecAlternateTermJSON struct {
	Term        apijson.Field
	Description apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecAlternateTerm) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecAlternateTermJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecAttackTechnique struct {
	// The ATT&CK technique ID.
	ID string `json:"id" api:"required"`
	// The technique's name.
	Name string                                        `json:"name"`
	JSON cvesCAPECsGetResponseCapecAttackTechniqueJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecAttackTechniqueJSON contains the JSON metadata for the
// struct [CVEsCAPECsGetResponseCapecAttackTechnique]
type cvesCAPECsGetResponseCapecAttackTechniqueJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecAttackTechnique) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecAttackTechniqueJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecConsequence struct {
	// How, e.g. `Modify Data`.
	Impacts []string `json:"impacts" api:"required"`
	// What it hits, e.g. `Confidentiality`.
	Scopes []string `json:"scopes" api:"required"`
	// MITRE's likelihood, e.g. `High`.
	Likelihood string `json:"likelihood"`
	// More about the consequence.
	Note string                                    `json:"note"`
	JSON cvesCAPECsGetResponseCapecConsequenceJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecConsequenceJSON contains the JSON metadata for the
// struct [CVEsCAPECsGetResponseCapecConsequence]
type cvesCAPECsGetResponseCapecConsequenceJSON struct {
	Impacts     apijson.Field
	Scopes      apijson.Field
	Likelihood  apijson.Field
	Note        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecConsequence) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecConsequenceJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecExecutionFlow struct {
	// What the attacker does.
	Description string `json:"description"`
	// `Explore`, `Experiment` or `Exploit`.
	Phase string `json:"phase"`
	// The step number.
	Step int64 `json:"step"`
	// Ways to do it.
	Techniques []string                                    `json:"techniques"`
	JSON       cvesCAPECsGetResponseCapecExecutionFlowJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecExecutionFlowJSON contains the JSON metadata for the
// struct [CVEsCAPECsGetResponseCapecExecutionFlow]
type cvesCAPECsGetResponseCapecExecutionFlowJSON struct {
	Description apijson.Field
	Phase       apijson.Field
	Step        apijson.Field
	Techniques  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecExecutionFlow) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecExecutionFlowJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecNote struct {
	// The note.
	Text string `json:"text" api:"required"`
	// e.g. `Relationship`, `Terminology`.
	Type string                             `json:"type"`
	JSON cvesCAPECsGetResponseCapecNoteJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecNoteJSON contains the JSON metadata for the struct
// [CVEsCAPECsGetResponseCapecNote]
type cvesCAPECsGetResponseCapecNoteJSON struct {
	Text        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecNote) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecNoteJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecReference struct {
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
	Year string                                  `json:"year"`
	JSON cvesCAPECsGetResponseCapecReferenceJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecReferenceJSON contains the JSON metadata for the
// struct [CVEsCAPECsGetResponseCapecReference]
type cvesCAPECsGetResponseCapecReferenceJSON struct {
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

func (r *CVEsCAPECsGetResponseCapecReference) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecReferenceJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecRelatedPattern struct {
	// The related pattern's CAPEC ID.
	ID string `json:"id" api:"required"`
	// e.g. `ChildOf`.
	Nature string                                       `json:"nature" api:"required"`
	JSON   cvesCAPECsGetResponseCapecRelatedPatternJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecRelatedPatternJSON contains the JSON metadata for the
// struct [CVEsCAPECsGetResponseCapecRelatedPattern]
type cvesCAPECsGetResponseCapecRelatedPatternJSON struct {
	ID          apijson.Field
	Nature      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecRelatedPattern) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecRelatedPatternJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecSkill struct {
	// The skill.
	Description string `json:"description"`
	// MITRE's level, e.g. `High`, `Medium`, `Low`.
	Level string                              `json:"level"`
	JSON  cvesCAPECsGetResponseCapecSkillJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecSkillJSON contains the JSON metadata for the struct
// [CVEsCAPECsGetResponseCapecSkill]
type cvesCAPECsGetResponseCapecSkillJSON struct {
	Description apijson.Field
	Level       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecSkill) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecSkillJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetResponseCapecTaxonomyMapping struct {
	// The taxonomy.
	Taxonomy string `json:"taxonomy" api:"required"`
	// The entry's ID in it.
	ID string `json:"id"`
	// How well it fits, e.g. `Exact`, `CWE More Specific`.
	Fit string `json:"fit"`
	// The entry's name in it.
	Name string                                        `json:"name"`
	JSON cvesCAPECsGetResponseCapecTaxonomyMappingJSON `json:"-"`
}

// cvesCAPECsGetResponseCapecTaxonomyMappingJSON contains the JSON metadata for the
// struct [CVEsCAPECsGetResponseCapecTaxonomyMapping]
type cvesCAPECsGetResponseCapecTaxonomyMappingJSON struct {
	Taxonomy    apijson.Field
	ID          apijson.Field
	Fit         apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseCapecTaxonomyMapping) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseCapecTaxonomyMappingJSON) RawJSON() string {
	return r.raw
}

type CVEsCAPECsGetParams struct {
	// Format in which results will be returned.
	Format param.Field[CVEsCAPECsGetParamsFormat] `query:"format"`
}

// URLQuery serializes [CVEsCAPECsGetParams]'s query parameters as `url.Values`.
func (r CVEsCAPECsGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Format in which results will be returned.
type CVEsCAPECsGetParamsFormat string

const (
	CVEsCAPECsGetParamsFormatJson CVEsCAPECsGetParamsFormat = "JSON"
	CVEsCAPECsGetParamsFormatCsv  CVEsCAPECsGetParamsFormat = "CSV"
)

func (r CVEsCAPECsGetParamsFormat) IsKnown() bool {
	switch r {
	case CVEsCAPECsGetParamsFormatJson, CVEsCAPECsGetParamsFormatCsv:
		return true
	}
	return false
}

type CVEsCAPECsGetResponseEnvelope struct {
	Result  CVEsCAPECsGetResponse             `json:"result" api:"required"`
	Success bool                              `json:"success" api:"required"`
	JSON    cvesCAPECsGetResponseEnvelopeJSON `json:"-"`
}

// cvesCAPECsGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [CVEsCAPECsGetResponseEnvelope]
type cvesCAPECsGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CVEsCAPECsGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cvesCAPECsGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}
