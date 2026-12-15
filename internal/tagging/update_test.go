package tagging_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/tagging"
)

func TestResolvePlanUnknownsFromState(t *testing.T) {
	nestedType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":       tftypes.String,
			"updated_at": tftypes.String,
		},
	}
	objType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"name":        tftypes.String,
			"modified_on": tftypes.String,
			"nested":      nestedType,
			"dynamic":     tftypes.DynamicPseudoType,
			"new_field":   tftypes.String,
		},
	}

	stateRaw := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "id-1"),
		"name":        tftypes.NewValue(tftypes.String, "alpha"),
		"modified_on": tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
		"nested": tftypes.NewValue(nestedType, map[string]tftypes.Value{
			"name":       tftypes.NewValue(tftypes.String, "inner"),
			"updated_at": tftypes.NewValue(tftypes.String, "2026-01-02T00:00:00Z"),
		}),
		"dynamic":   tftypes.NewValue(tftypes.String, "dyn-val"),
		"new_field": tftypes.NewValue(tftypes.String, nil),
	})

	planRaw := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "id-1"),
		"name":        tftypes.NewValue(tftypes.String, "alpha"),
		"modified_on": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"nested": tftypes.NewValue(nestedType, map[string]tftypes.Value{
			"name":       tftypes.NewValue(tftypes.String, "inner"),
			"updated_at": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}),
		"dynamic":   tftypes.NewValue(tftypes.DynamicPseudoType, tftypes.UnknownValue),
		"new_field": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	resolved, err := tagging.ResolvePlanUnknownsFromState(planRaw, stateRaw)
	if err != nil {
		t.Fatalf("ResolvePlanUnknownsFromState failed: %v", err)
	}
	if !resolved.IsFullyKnown() {
		t.Fatalf("expected fully known resolved value, got %s", resolved)
	}
	if !resolved.Equal(stateRaw) {
		t.Fatalf("resolved = %s, want %s", resolved, stateRaw)
	}

	// Null prior state falls back to typed nulls for unknown attributes without failing.
	resolvedFromNull, err := tagging.ResolvePlanUnknownsFromState(planRaw, tftypes.NewValue(objType, nil))
	if err != nil {
		t.Fatalf("ResolvePlanUnknownsFromState with null state failed: %v", err)
	}
	if !resolvedFromNull.IsFullyKnown() {
		t.Fatalf("expected fully known value with null state, got %s", resolvedFromNull)
	}
	var attrs map[string]tftypes.Value
	if err := resolvedFromNull.As(&attrs); err != nil {
		t.Fatalf("As failed: %v", err)
	}
	if !attrs["modified_on"].IsNull() {
		t.Errorf("modified_on = %s, want null", attrs["modified_on"])
	}
	if !attrs["dynamic"].IsNull() {
		t.Errorf("dynamic = %s, want null", attrs["dynamic"])
	}
}

func TestResolveTagOnlyUpdate(t *testing.T) {
	nestedType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"enabled":    tftypes.Bool,
			"updated_at": tftypes.String,
		},
	}
	setElemType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":        tftypes.String,
			"computed_id": tftypes.String,
		},
	}
	resourceType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":             tftypes.String,
			"name":           tftypes.String,
			"modified_on":    tftypes.String,
			"failure_reason": tftypes.String,
			"nested":         nestedType,
			"items":          tftypes.List{ElementType: tftypes.String},
			"rules":          tftypes.Set{ElementType: setElemType},
			"dynamic":        tftypes.DynamicPseudoType,
			"tags":           tftypes.Map{ElementType: tftypes.String},
			"tags_etag":      tftypes.String,
		},
	}

	baseAttrs := func() map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"id":             tftypes.NewValue(tftypes.String, "res-1"),
			"name":           tftypes.NewValue(tftypes.String, "example"),
			"modified_on":    tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
			"failure_reason": tftypes.NewValue(tftypes.String, nil),
			"nested": tftypes.NewValue(nestedType, map[string]tftypes.Value{
				"enabled":    tftypes.NewValue(tftypes.Bool, true),
				"updated_at": tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
			}),
			"items": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, "a"),
				tftypes.NewValue(tftypes.String, "b"),
			}),
			"rules": tftypes.NewValue(tftypes.Set{ElementType: setElemType}, []tftypes.Value{
				tftypes.NewValue(setElemType, map[string]tftypes.Value{
					"name":        tftypes.NewValue(tftypes.String, "r1"),
					"computed_id": tftypes.NewValue(tftypes.String, "cid-1"),
				}),
			}),
			"dynamic": tftypes.NewValue(tftypes.String, "dyn-1"),
			"tags": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
				"env": tftypes.NewValue(tftypes.String, "dev"),
			}),
			"tags_etag": tftypes.NewValue(tftypes.String, "etag-1"),
		}
	}

	stateRaw := tftypes.NewValue(resourceType, baseAttrs())

	t.Run("tag-only change with computed unknowns returns true and carries state", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["modified_on"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
		planAttrs["failure_reason"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
		planAttrs["nested"] = tftypes.NewValue(nestedType, map[string]tftypes.Value{
			"enabled":    tftypes.NewValue(tftypes.Bool, true),
			"updated_at": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		})
		planAttrs["dynamic"] = tftypes.NewValue(tftypes.DynamicPseudoType, tftypes.UnknownValue)
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"env": tftypes.NewValue(tftypes.String, "prod"),
		})
		planAttrs["tags_etag"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)

		planRaw := tftypes.NewValue(resourceType, planAttrs)
		resolved, ok := tagging.ResolveTagOnlyUpdate(planRaw, stateRaw, "tags", "tags_etag")
		if !ok {
			t.Fatalf("expected tag-only update to return true")
		}
		if !resolved.IsFullyKnown() {
			t.Fatalf("expected resolved value to be fully known, got %s", resolved)
		}

		var got map[string]tftypes.Value
		if err := resolved.As(&got); err != nil {
			t.Fatalf("As failed: %v", err)
		}
		if !got["modified_on"].Equal(tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z")) {
			t.Errorf("modified_on = %s, want prior state timestamp", got["modified_on"])
		}
		if !got["failure_reason"].IsNull() {
			t.Errorf("failure_reason = %s, want null", got["failure_reason"])
		}
		if !got["dynamic"].Equal(tftypes.NewValue(tftypes.String, "dyn-1")) {
			t.Errorf("dynamic = %s, want prior state dyn-1", got["dynamic"])
		}
		if !got["tags"].Equal(planAttrs["tags"]) {
			t.Errorf("tags = %s, want planned tags %s", got["tags"], planAttrs["tags"])
		}
	})

	t.Run("clearing tags with empty map is still tag-only", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["modified_on"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{})
		planAttrs["tags_etag"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)

		_, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(resourceType, planAttrs), stateRaw, "tags", "tags_etag")
		if !ok {
			t.Fatalf("expected empty-map tag clear to be treated as tag-only")
		}
	})

	t.Run("native scalar change returns false", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["name"] = tftypes.NewValue(tftypes.String, "renamed")
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"env": tftypes.NewValue(tftypes.String, "prod"),
		})
		planAttrs["tags_etag"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)

		planRaw := tftypes.NewValue(resourceType, planAttrs)
		resolved, ok := tagging.ResolveTagOnlyUpdate(planRaw, stateRaw, "tags", "tags_etag")
		if ok {
			t.Fatalf("expected native scalar change to return false")
		}
		if !resolved.Equal(planRaw) {
			t.Fatalf("expected original planRaw on false return")
		}
	})

	t.Run("native scalar cleared to null returns false", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["name"] = tftypes.NewValue(tftypes.String, nil)
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"env": tftypes.NewValue(tftypes.String, "prod"),
		})

		_, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(resourceType, planAttrs), stateRaw, "tags", "tags_etag")
		if ok {
			t.Fatalf("expected native scalar cleared to null to return false")
		}
	})

	t.Run("nested object field change returns false", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["nested"] = tftypes.NewValue(nestedType, map[string]tftypes.Value{
			"enabled":    tftypes.NewValue(tftypes.Bool, false),
			"updated_at": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		})
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"env": tftypes.NewValue(tftypes.String, "prod"),
		})

		_, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(resourceType, planAttrs), stateRaw, "tags", "tags_etag")
		if ok {
			t.Fatalf("expected nested field change to return false")
		}
	})

	t.Run("list element change returns false", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["items"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "a"),
			tftypes.NewValue(tftypes.String, "c"),
		})
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"env": tftypes.NewValue(tftypes.String, "prod"),
		})

		_, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(resourceType, planAttrs), stateRaw, "tags", "tags_etag")
		if ok {
			t.Fatalf("expected list change to return false")
		}
	})

	t.Run("set element with unknown nested field fails safe to false", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["rules"] = tftypes.NewValue(tftypes.Set{ElementType: setElemType}, []tftypes.Value{
			tftypes.NewValue(setElemType, map[string]tftypes.Value{
				"name":        tftypes.NewValue(tftypes.String, "r1"),
				"computed_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			}),
		})
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"env": tftypes.NewValue(tftypes.String, "prod"),
		})

		_, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(resourceType, planAttrs), stateRaw, "tags", "tags_etag")
		if ok {
			t.Fatalf("expected set element with unresolved nested unknown to fail safe to false")
		}
	})

	t.Run("dynamic attribute type or value change returns false", func(t *testing.T) {
		planAttrs := baseAttrs()
		planAttrs["dynamic"] = tftypes.NewValue(tftypes.Bool, true)
		planAttrs["tags"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"env": tftypes.NewValue(tftypes.String, "prod"),
		})

		_, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(resourceType, planAttrs), stateRaw, "tags", "tags_etag")
		if ok {
			t.Fatalf("expected dynamic type change to return false")
		}
	})

	t.Run("null or non-object raw values fail safe to false", func(t *testing.T) {
		if _, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(resourceType, nil), stateRaw, "tags", "tags_etag"); ok {
			t.Errorf("expected null planRaw to return false")
		}
		if _, ok := tagging.ResolveTagOnlyUpdate(stateRaw, tftypes.NewValue(resourceType, nil), "tags", "tags_etag"); ok {
			t.Errorf("expected null stateRaw to return false")
		}
		if _, ok := tagging.ResolveTagOnlyUpdate(tftypes.NewValue(tftypes.String, "x"), stateRaw, "tags", "tags_etag"); ok {
			t.Errorf("expected non-object planRaw to return false")
		}
		if _, ok := tagging.ResolveTagOnlyUpdate(tftypes.Value{}, stateRaw, "tags", "tags_etag"); ok {
			t.Errorf("expected zero planRaw to return false")
		}
	})
}
