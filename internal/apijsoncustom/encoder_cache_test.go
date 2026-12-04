package apijsoncustom

import (
	"context"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
)

// Compiled encoders are cached for the life of the process, so these tests
// start (and end) with an empty cache. Otherwise test order could warm or
// poison the entries they depend on.
func resetEncoderCache(t *testing.T) {
	reset := func() {
		encoders.Range(func(k, _ any) bool {
			encoders.Delete(k)
			return true
		})
	}
	reset()
	t.Cleanup(reset)
}

type patchCachePreview struct {
	EnvVars *map[string]string `tfsdk:"env_vars" json:"env_vars,optional"`
}

// A distinct map type, so production does not share preview's map encoder.
type patchCacheProductionEnvVars map[string]string

type patchCacheProduction struct {
	EnvVars *patchCacheProductionEnvVars `tfsdk:"env_vars" json:"env_vars,optional"`
}

type patchCacheConfigs struct {
	Preview    customfield.NestedObject[patchCachePreview]    `tfsdk:"preview" json:"preview,optional"`
	Production customfield.NestedObject[patchCacheProduction] `tfsdk:"production" json:"production,optional"`
}

// Maps are always encoded in full, even in a patch. The encoders compiled for
// that must not turn back into patch encoders afterwards and drop the values
// of the next new map.
func TestMarshalForPatch_NewEntriesInTwoNilMaps(t *testing.T) {
	resetEncoderCache(t)
	ctx := context.Background()

	state := patchCacheConfigs{
		Preview:    customfield.NewObjectMust(ctx, &patchCachePreview{}),
		Production: customfield.NewObjectMust(ctx, &patchCacheProduction{}),
	}
	plan := patchCacheConfigs{
		Preview: customfield.NewObjectMust(ctx, &patchCachePreview{
			EnvVars: &map[string]string{"MY_VAR": "value"},
		}),
		Production: customfield.NewObjectMust(ctx, &patchCacheProduction{
			EnvVars: &patchCacheProductionEnvVars{"MY_VAR": "value"},
		}),
	}

	raw, err := MarshalForPatch(plan, state)
	if err != nil {
		t.Fatalf("MarshalForPatch failed: %v", err)
	}
	expected := `{"preview":{"env_vars":{"MY_VAR":"value"}},"production":{"env_vars":{"MY_VAR":"value"}}}`
	if string(raw) != expected {
		t.Fatalf("expected\n%s\nbut got\n%s", expected, raw)
	}
}

type patchCacheTags struct {
	Tags []string `tfsdk:"tags" json:"tags,optional"`
}

type patchCacheUnchanged struct {
	Type types.String `tfsdk:"type" json:"type,required"`
}

// Arrays are always encoded in full, even in a patch. A MarshalForPatch that
// sets one must not leave behind a cached string encoder that omits unchanged
// values in a later MarshalForUpdate of an unrelated type.
func TestMarshalForUpdate_AfterPatchWithArray(t *testing.T) {
	resetEncoderCache(t)

	raw, err := MarshalForPatch(
		patchCacheTags{Tags: []string{"a"}},
		patchCacheTags{},
	)
	if err != nil {
		t.Fatalf("MarshalForPatch failed: %v", err)
	}
	if expected := `{"tags":["a"]}`; string(raw) != expected {
		t.Fatalf("expected MarshalForPatch to produce\n%s\nbut got\n%s", expected, raw)
	}

	raw, err = MarshalForUpdate(
		patchCacheUnchanged{Type: types.StringValue("http_request_firewall_custom")},
		patchCacheUnchanged{Type: types.StringValue("http_request_firewall_custom")},
	)
	if err != nil {
		t.Fatalf("MarshalForUpdate failed: %v", err)
	}
	if expected := `{"type":"http_request_firewall_custom"}`; string(raw) != expected {
		t.Fatalf("expected MarshalForUpdate to produce\n%s\nbut got\n%s", expected, raw)
	}
}

type patchCacheConcurrent struct {
	Tags    []string          `tfsdk:"tags" json:"tags,optional"`
	Headers map[string]string `tfsdk:"headers" json:"headers,optional"`
	Value   types.String      `tfsdk:"value" json:"value,optional"`
}

// Terraform applies resources in parallel, so marshals share the encoder
// cache across goroutines. Run with -race.
func TestMarshal_Concurrent(t *testing.T) {
	resetEncoderCache(t)

	plan := patchCacheConcurrent{
		Tags:    []string{"a"},
		Headers: map[string]string{"k": "v"},
		Value:   types.StringValue("new"),
	}
	expected := `{"headers":{"k":"v"},"tags":["a"],"value":"new"}`

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				for _, state := range []types.String{types.StringNull(), types.StringValue("old")} {
					raw, err := MarshalForPatch(plan, patchCacheConcurrent{Value: state})
					if err != nil || string(raw) != expected {
						t.Errorf("MarshalForPatch: expected %s but got %s (err %v)", expected, raw, err)
						return
					}
				}
				raw, err := MarshalForUpdate(plan, plan)
				if err != nil || string(raw) != expected {
					t.Errorf("MarshalForUpdate: expected %s but got %s (err %v)", expected, raw, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// ruleset and logpush_job only use MarshalRoot and MarshalForUpdate. Those
// must not write to shared encoders either. Run with -race.
func TestMarshalForUpdate_Concurrent(t *testing.T) {
	resetEncoderCache(t)

	plan := patchCacheConcurrent{
		Tags:    []string{"a"},
		Headers: map[string]string{"k": "v"},
		Value:   types.StringValue("new"),
	}
	expected := `{"headers":{"k":"v"},"tags":["a"],"value":"new"}`

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				raw, err := MarshalForUpdate(plan, plan)
				if err == nil && string(raw) == expected {
					raw, err = MarshalRoot(plan)
				}
				if err != nil || string(raw) != expected {
					t.Errorf("expected %s but got %s (err %v)", expected, raw, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}
