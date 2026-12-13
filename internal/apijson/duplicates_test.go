package apijson

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
)

// Design 04 Part B: an API response with duplicate elements for a set
// attribute must surface as a decode error (a diagnostic at the caller), never
// a panic. These tests intentionally do not use recover(): a panic fails them.

type dupSetItem struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type dupSetModel struct {
	ID      types.String                            `tfsdk:"id" json:"id,computed"`
	Include customfield.NestedObjectSet[dupSetItem] `tfsdk:"include" json:"include,computed"`
}

type dupSetRule struct {
	Include customfield.NestedObjectSet[dupSetItem] `tfsdk:"include" json:"include,computed"`
}

type dupSetNestedModel struct {
	Rules customfield.NestedObjectList[dupSetRule] `tfsdk:"rules" json:"rules,computed"`
}

const dupSetJSON = `{"id":"abc","include":[{"name":"okta"},{"name":"okta"},{"name":"github"}]}`

func TestDecodeDuplicateNestedObjectSetIsError(t *testing.T) {
	for name, unmarshal := range map[string]func([]byte, any) error{
		"Unmarshal":         Unmarshal,
		"UnmarshalComputed": UnmarshalComputed,
	} {
		t.Run(name, func(t *testing.T) {
			var m dupSetModel
			err := unmarshal([]byte(dupSetJSON), &m)
			if err == nil {
				t.Fatalf("expected an error for duplicate set elements, got nil (include=%v)", m.Include)
			}
			msg := err.Error()
			if !strings.Contains(msg, "duplicate") || !strings.Contains(msg, `"include"`) {
				t.Fatalf("error should name the attribute and say the API returned duplicates, got: %s", msg)
			}
			// sibling fields still decode
			if m.ID.ValueString() != "abc" {
				t.Fatalf("expected id to be decoded, got %v", m.ID)
			}
		})
	}
}

func TestDecodeDuplicateNestedObjectSetInsideListIsError(t *testing.T) {
	var m dupSetNestedModel
	err := Unmarshal([]byte(`{"rules":[{"include":[{"name":"a"}]},{"include":[{"name":"okta"},{"name":"okta"}]}]}`), &m)
	if err == nil {
		t.Fatalf("expected an error for duplicate set elements, got nil")
	}
	if !strings.Contains(err.Error(), `"rules[1].include"`) {
		t.Fatalf("error should name the nested attribute path, got: %s", err.Error())
	}
}

func TestDecodeNestedObjectSetWithoutDuplicatesUnchanged(t *testing.T) {
	var m dupSetModel
	if err := Unmarshal([]byte(`{"id":"abc","include":[{"name":"okta"},{"name":"github"}]}`), &m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n := len(m.Include.Elements()); n != 2 {
		t.Fatalf("expected 2 elements, got %d", n)
	}
}

func TestUnmarshalWithDiagnosticsDuplicateSetIsErrorDiagnostic(t *testing.T) {
	var m dupSetModel
	diags := UnmarshalComputedWithDiagnostics([]byte(dupSetJSON), &m)
	if !diags.HasError() || diags.ErrorsCount() != 1 {
		t.Fatalf("expected exactly one error diagnostic, got %v", diags)
	}
	if got := diags.Errors()[0].Summary(); got != "API returned duplicate set elements" {
		t.Fatalf("unexpected summary %q", got)
	}
	if !strings.Contains(diags.Errors()[0].Detail(), `"include"`) {
		t.Fatalf("detail should name the attribute, got %q", diags.Errors()[0].Detail())
	}
}

func TestUnmarshalWithDedupeSetsWarnsAndDedupes(t *testing.T) {
	for name, unmarshal := range map[string]func([]byte, any, ...DecodeOption) diag.Diagnostics{
		"UnmarshalWithDiagnostics":         UnmarshalWithDiagnostics,
		"UnmarshalComputedWithDiagnostics": UnmarshalComputedWithDiagnostics,
	} {
		t.Run(name, func(t *testing.T) {
			var m dupSetModel
			diags := unmarshal([]byte(dupSetJSON), &m, WithDedupeSets())
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if diags.WarningsCount() != 1 {
				t.Fatalf("expected one warning, got %v", diags)
			}
			w := diags.Warnings()[0]
			if w.Summary() != "API returned duplicate set elements" || !strings.Contains(w.Detail(), `"include"`) || !strings.Contains(w.Detail(), "1 duplicate") {
				t.Fatalf("unexpected warning: %s / %s", w.Summary(), w.Detail())
			}
			items, d := m.Include.AsStructSliceT(context.Background())
			if d.HasError() {
				t.Fatalf("unexpected error: %v", d)
			}
			names := map[string]int{}
			for _, it := range items {
				names[it.Name.ValueString()]++
			}
			if len(items) != 2 || names["okta"] != 1 || names["github"] != 1 {
				t.Fatalf("expected deduped set {okta, github}, got %v", names)
			}
			if m.ID.ValueString() != "abc" {
				t.Fatalf("expected id to be decoded, got %v", m.ID)
			}
		})
	}
}

func TestUnmarshalWithDedupeSetsNoDuplicatesNoWarning(t *testing.T) {
	var m dupSetModel
	diags := UnmarshalWithDiagnostics([]byte(`{"include":[{"name":"okta"},{"name":"github"}]}`), &m, WithDedupeSets())
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	if n := len(m.Include.Elements()); n != 2 {
		t.Fatalf("expected 2 elements, got %d", n)
	}
}

func TestUnmarshalWithDedupeSetsNested(t *testing.T) {
	var m dupSetNestedModel
	diags := UnmarshalWithDiagnostics([]byte(`{"rules":[{"include":[{"name":"okta"},{"name":"okta"}]}]}`), &m, WithDedupeSets())
	if diags.HasError() || diags.WarningsCount() != 1 {
		t.Fatalf("expected one warning and no error, got %v", diags)
	}
	if !strings.Contains(diags.Warnings()[0].Detail(), `"rules[0].include"`) {
		t.Fatalf("warning should name the nested path, got %q", diags.Warnings()[0].Detail())
	}
	rules, _ := m.Rules.AsStructSliceT(context.Background())
	if len(rules) != 1 || len(rules[0].Include.Elements()) != 1 {
		t.Fatalf("expected one rule with one include, got %v", rules)
	}
}

func TestUnmarshalWithDiagnosticsPlainErrorPreserved(t *testing.T) {
	// the error-returning entrypoints keep returning the decoder's own error
	var s []string
	err := Unmarshal([]byte(`{"a":1}`), &s)
	if err == nil || err.Error() != "apijson: could not deserialize to an array" {
		t.Fatalf("expected the original decoder error, got %v", err)
	}
}

// Per-attribute WithDedupeSets: attributes are matched by tfsdk name of the
// outermost tfsdk-tagged field, so response envelopes are skipped.

type dupSetTwoModel struct {
	Include customfield.NestedObjectSet[dupSetItem] `tfsdk:"include" json:"include,computed"`
	Exclude customfield.NestedObjectSet[dupSetItem] `tfsdk:"exclude" json:"exclude,computed"`
	// tfsdk name differs from the JSON key
	Renamed customfield.NestedObjectSet[dupSetItem] `tfsdk:"tf_renamed" json:"api_renamed,computed"`
}

type dupSetTwoEnvelope struct {
	Result dupSetTwoModel `json:"result"`
}

type dupSetListEnvelope struct {
	Result customfield.NestedObjectList[dupSetTwoModel] `json:"result,computed"`
}

func TestUnmarshalWithDedupeSetsListedAttribute(t *testing.T) {
	for name, unmarshal := range map[string]func([]byte, any, ...DecodeOption) diag.Diagnostics{
		"UnmarshalWithDiagnostics":         UnmarshalWithDiagnostics,
		"UnmarshalComputedWithDiagnostics": UnmarshalComputedWithDiagnostics,
	} {
		t.Run(name, func(t *testing.T) {
			var env dupSetTwoEnvelope
			diags := unmarshal([]byte(`{"result":{"include":[{"name":"okta"},{"name":"okta"}]}}`), &env, WithDedupeSets("include"))
			if diags.HasError() || diags.WarningsCount() != 1 {
				t.Fatalf("expected one warning and no error, got %v", diags)
			}
			if !strings.Contains(diags.Warnings()[0].Detail(), `"result.include"`) {
				t.Fatalf("warning should name the path, got %q", diags.Warnings()[0].Detail())
			}
			if n := len(env.Result.Include.Elements()); n != 1 {
				t.Fatalf("expected 1 include element, got %d", n)
			}
		})
	}
}

func TestUnmarshalWithDedupeSetsUnlistedAttributeStillErrors(t *testing.T) {
	var env dupSetTwoEnvelope
	diags := UnmarshalComputedWithDiagnostics(
		[]byte(`{"result":{"include":[{"name":"a"},{"name":"a"}],"exclude":[{"name":"b"},{"name":"b"}]}}`),
		&env, WithDedupeSets("include"))
	if diags.ErrorsCount() != 1 || diags.WarningsCount() != 1 {
		t.Fatalf("expected one error (exclude) and one warning (include), got %v", diags)
	}
	if d := diags.Errors()[0]; d.Summary() != "API returned duplicate set elements" || !strings.Contains(d.Detail(), `"result.exclude"`) {
		t.Fatalf("unexpected error: %s / %s", d.Summary(), d.Detail())
	}
	if !strings.Contains(diags.Warnings()[0].Detail(), `"result.include"`) {
		t.Fatalf("unexpected warning: %q", diags.Warnings()[0].Detail())
	}
}

func TestUnmarshalWithDedupeSetsMatchesTfsdkName(t *testing.T) {
	body := []byte(`{"result":{"api_renamed":[{"name":"a"},{"name":"a"}]}}`)

	var env dupSetTwoEnvelope
	if diags := UnmarshalWithDiagnostics(body, &env, WithDedupeSets("tf_renamed")); diags.HasError() || diags.WarningsCount() != 1 {
		t.Fatalf("tfsdk name should be matched, got %v", diags)
	}
	var env2 dupSetTwoEnvelope
	if diags := UnmarshalWithDiagnostics(body, &env2, WithDedupeSets("api_renamed")); !diags.HasError() {
		t.Fatalf("JSON key must not be matched, got %v", diags)
	}
}

func TestUnmarshalWithDedupeSetsNestedUnderListedAttribute(t *testing.T) {
	var m dupSetNestedModel
	diags := UnmarshalWithDiagnostics([]byte(`{"rules":[{"include":[{"name":"okta"},{"name":"okta"}]}]}`), &m, WithDedupeSets("rules"))
	if diags.HasError() || diags.WarningsCount() != 1 {
		t.Fatalf("sets nested under a listed attribute should be deduped, got %v", diags)
	}

	// the nested set's own name is not a top-level attribute
	var m2 dupSetNestedModel
	diags = UnmarshalWithDiagnostics([]byte(`{"rules":[{"include":[{"name":"okta"},{"name":"okta"}]}]}`), &m2, WithDedupeSets("include"))
	if !diags.HasError() {
		t.Fatalf("nested include is not top-level; expected an error, got %v", diags)
	}
}

func TestUnmarshalWithDedupeSetsListDataSourceEnvelope(t *testing.T) {
	var env dupSetListEnvelope
	diags := UnmarshalComputedWithDiagnostics(
		[]byte(`{"result":[{"include":[{"name":"a"}]},{"include":[{"name":"a"},{"name":"a"}]}]}`),
		&env, WithDedupeSets("include"))
	if diags.HasError() || diags.WarningsCount() != 1 {
		t.Fatalf("expected one warning and no error, got %v", diags)
	}
	if !strings.Contains(diags.Warnings()[0].Detail(), `"result[1].include"`) {
		t.Fatalf("unexpected warning: %q", diags.Warnings()[0].Detail())
	}
}

func TestUnmarshalWithDedupeSetsNoArgsDedupesAll(t *testing.T) {
	var env dupSetTwoEnvelope
	diags := UnmarshalComputedWithDiagnostics(
		[]byte(`{"result":{"include":[{"name":"a"},{"name":"a"}],"exclude":[{"name":"b"},{"name":"b"}]}}`),
		&env, WithDedupeSets())
	if diags.HasError() || diags.WarningsCount() != 2 {
		t.Fatalf("expected two warnings and no error, got %v", diags)
	}
	if len(env.Result.Include.Elements()) != 1 || len(env.Result.Exclude.Elements()) != 1 {
		t.Fatalf("expected both sets deduped")
	}
}
