package workers_script_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/workers_script"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type bindingsList = customfield.NestedObjectList[workers_script.WorkersScriptMetadataBindingsModel]

// bindingsFromJSON decodes bindings the way Read decodes the settings response.
func bindingsFromJSON(t *testing.T, raw string) bindingsList {
	t.Helper()
	var settings workers_script.WorkersScriptMetadataModel
	if err := apijson.Unmarshal([]byte(fmt.Sprintf(`{"bindings":%s}`, raw)), &settings); err != nil {
		t.Fatalf("failed to decode bindings: %v", err)
	}
	return settings.Bindings
}

// summarizeBindings lists each binding's non-null attributes, in order.
func summarizeBindings(t *testing.T, list bindingsList) []map[string]string {
	t.Helper()
	if list.IsNull() {
		return nil
	}
	out := []map[string]string{}
	for _, elem := range list.Elements() {
		obj, ok := elem.(basetypes.ObjectValue)
		if !ok {
			t.Fatalf("binding is %T, want an object", elem)
		}
		out = append(out, summarizeObject("", obj))
	}
	return out
}

func summarizeObject(prefix string, obj basetypes.ObjectValue) map[string]string {
	out := make(map[string]string)
	for name, value := range obj.Attributes() {
		if value.IsNull() {
			continue
		}
		switch v := value.(type) {
		case basetypes.ObjectValue:
			for k, s := range summarizeObject(prefix+name+".", v) {
				out[k] = s
			}
		case types.String:
			out[prefix+name] = v.ValueString()
		default:
			if s, ok := value.(basetypes.StringValuable); ok {
				str, _ := s.ToStringValue(context.Background())
				out[prefix+name] = str.ValueString()
				continue
			}
			out[prefix+name] = value.String()
		}
	}
	return out
}

func TestUpdateSecretTextsFromState(t *testing.T) {
	tests := []struct {
		name    string
		state   string
		refresh string
		want    []map[string]string
	}{
		{
			name:    "binding removed outside Terraform drops out",
			state:   `[{"type":"plain_text","name":"KEEP","text":"a"},{"type":"plain_text","name":"RETIRED","text":"b"}]`,
			refresh: `[{"type":"plain_text","name":"KEEP","text":"a"}]`,
			want:    []map[string]string{{"type": "plain_text", "name": "KEEP", "text": "a"}},
		},
		{
			name:    "every binding removed outside Terraform",
			state:   `[{"type":"kv_namespace","name":"KV","namespace_id":"ns1"}]`,
			refresh: `[]`,
			want:    []map[string]string{},
		},
		{
			name:    "null in the response with bindings in state",
			state:   `[{"type":"kv_namespace","name":"KV","namespace_id":"ns1"}]`,
			refresh: `null`,
			want:    []map[string]string{},
		},
		{
			name:    "no bindings in state, as after import",
			state:   `null`,
			refresh: `[{"type":"plain_text","name":"VAR","text":"a"},{"type":"secret_text","name":"SECRET"}]`,
			want:    []map[string]string{{"type": "plain_text", "name": "VAR", "text": "a"}},
		},
		{
			name:    "value changed outside Terraform takes the API value",
			state:   `[{"type":"plain_text","name":"VAR","text":"old"},{"type":"kv_namespace","name":"KV","namespace_id":"ns1"}]`,
			refresh: `[{"type":"plain_text","name":"VAR","text":"new"},{"type":"kv_namespace","name":"KV","namespace_id":"ns2"}]`,
			want: []map[string]string{
				{"type": "plain_text", "name": "VAR", "text": "new"},
				{"type": "kv_namespace", "name": "KV", "namespace_id": "ns2"},
			},
		},
		{
			name:    "secret_text keeps its text from state",
			state:   `[{"type":"secret_text","name":"SECRET","text":"hunter2"}]`,
			refresh: `[{"type":"secret_text","name":"SECRET"}]`,
			want:    []map[string]string{{"type": "secret_text", "name": "SECRET", "text": "hunter2"}},
		},
		{
			name:    "secret_text removed outside Terraform drops out",
			state:   `[{"type":"secret_text","name":"SECRET","text":"hunter2"},{"type":"plain_text","name":"VAR","text":"a"}]`,
			refresh: `[{"type":"plain_text","name":"VAR","text":"a"}]`,
			want:    []map[string]string{{"type": "plain_text", "name": "VAR", "text": "a"}},
		},
		{
			name:    "unmanaged secret_text is not added",
			state:   `[{"type":"plain_text","name":"VAR","text":"a"}]`,
			refresh: `[{"type":"plain_text","name":"VAR","text":"a"},{"type":"secret_text","name":"UNMANAGED"}]`,
			want:    []map[string]string{{"type": "plain_text", "name": "VAR", "text": "a"}},
		},
		{
			name:    "binding added outside Terraform is appended",
			state:   `[{"type":"plain_text","name":"VAR","text":"a"}]`,
			refresh: `[{"type":"kv_namespace","name":"ADDED","namespace_id":"ns1"},{"type":"plain_text","name":"VAR","text":"a"}]`,
			want: []map[string]string{
				{"type": "plain_text", "name": "VAR", "text": "a"},
				{"type": "kv_namespace", "name": "ADDED", "namespace_id": "ns1"},
			},
		},
		{
			name:    "state order is kept when the API sorts by name",
			state:   `[{"type":"plain_text","name":"ZED","text":"z"},{"type":"secret_text","name":"MID","text":"m"},{"type":"plain_text","name":"ALPHA","text":"a"}]`,
			refresh: `[{"type":"plain_text","name":"ALPHA","text":"a"},{"type":"secret_text","name":"MID"},{"type":"plain_text","name":"ZED","text":"z"}]`,
			want: []map[string]string{
				{"type": "plain_text", "name": "ZED", "text": "z"},
				{"type": "secret_text", "name": "MID", "text": "m"},
				{"type": "plain_text", "name": "ALPHA", "text": "a"},
			},
		},
		{
			name:    "type changed outside Terraform replaces the binding",
			state:   `[{"type":"plain_text","name":"VAR","text":"a"}]`,
			refresh: `[{"type":"kv_namespace","name":"VAR","namespace_id":"ns1"}]`,
			want:    []map[string]string{{"type": "kv_namespace", "name": "VAR", "namespace_id": "ns1"}},
		},
		{
			name:    "secret_key keeps the key material the API doesn't return",
			state:   `[{"type":"secret_key","name":"KEY","format":"raw","usages":["sign"],"algorithm":{"name":"HMAC"},"key_base64":"AAAA"}]`,
			refresh: `[{"type":"secret_key","name":"KEY","format":"raw","usages":["sign"],"algorithm":{"name":"HMAC"}}]`,
			want: []map[string]string{{
				"type": "secret_key", "name": "KEY", "format": "raw", "usages": `["sign"]`,
				"algorithm": `{"name":"HMAC"}`, "key_base64": "AAAA",
			}},
		},
		{
			name:    "a value the API fills in stays null",
			state:   `[{"type":"service","name":"SVC","service":"other"}]`,
			refresh: `[{"type":"service","name":"SVC","service":"other","environment":"production"}]`,
			want:    []map[string]string{{"type": "service", "name": "SVC", "service": "other"}},
		},
		{
			name:    "a configured value changed outside Terraform takes the API value",
			state:   `[{"type":"service","name":"SVC","service":"other","environment":"production"}]`,
			refresh: `[{"type":"service","name":"SVC","service":"renamed","environment":"staging"}]`,
			want:    []map[string]string{{"type": "service", "name": "SVC", "service": "renamed", "environment": "staging"}},
		},
		{
			name:    "secret_key keeps key_jwk",
			state:   `[{"type":"secret_key","name":"KEY","format":"jwk","usages":["verify"],"algorithm":{"name":"ECDSA"},"key_jwk":{"kty":"EC"}}]`,
			refresh: `[{"type":"secret_key","name":"KEY","format":"jwk","usages":["verify"],"algorithm":{"name":"ECDSA"}}]`,
			want: []map[string]string{{
				"type": "secret_key", "name": "KEY", "format": "jwk", "usages": `["verify"]`,
				"algorithm": `{"name":"ECDSA"}`, "key_jwk": `{"kty":"EC"}`,
			}},
		},
		{
			name:    "data_blob keeps its part",
			state:   `[{"type":"data_blob","name":"BLOB","part":"blob.bin"}]`,
			refresh: `[{"type":"data_blob","name":"BLOB"}]`,
			want:    []map[string]string{{"type": "data_blob", "name": "BLOB", "part": "blob.bin"}},
		},
		{
			name:    "a value removed outside Terraform becomes null",
			state:   `[{"type":"service","name":"SVC","service":"other","entrypoint":"Admin"}]`,
			refresh: `[{"type":"service","name":"SVC","service":"other","environment":"production"}]`,
			want:    []map[string]string{{"type": "service", "name": "SVC", "service": "other"}},
		},
		{
			name:    "a nested object removed outside Terraform becomes null",
			state:   `[{"type":"dispatch_namespace","name":"DN","namespace":"ns","outbound":{"worker":{"service":"out"}}}]`,
			refresh: `[{"type":"dispatch_namespace","name":"DN","namespace":"ns"}]`,
			want:    []map[string]string{{"type": "dispatch_namespace", "name": "DN", "namespace": "ns"}},
		},
		{
			name:    "the type matches ignoring case",
			state:   `[{"type":"SECRET_TEXT","name":"SECRET","text":"hunter2"},{"type":"Plain_Text","name":"VAR","text":"old"}]`,
			refresh: `[{"type":"plain_text","name":"VAR","text":"new"},{"type":"secret_text","name":"SECRET"}]`,
			want: []map[string]string{
				{"type": "SECRET_TEXT", "name": "SECRET", "text": "hunter2"},
				{"type": "Plain_Text", "name": "VAR", "text": "new"},
			},
		},
		{
			name:    "an inherit binding stays as configured",
			state:   `[{"type":"inherit","name":"KV"},{"type":"plain_text","name":"VAR","text":"a"}]`,
			refresh: `[{"type":"kv_namespace","name":"KV","namespace_id":"ns1"},{"type":"plain_text","name":"VAR","text":"a"}]`,
			want: []map[string]string{
				{"type": "inherit", "name": "KV"},
				{"type": "plain_text", "name": "VAR", "text": "a"},
			},
		},
		{
			name:    "nested objects merge attribute by attribute",
			state:   `[{"type":"dispatch_namespace","name":"DN","namespace":"ns","outbound":{"worker":{"service":"out"}}}]`,
			refresh: `[{"type":"dispatch_namespace","name":"DN","namespace":"ns","outbound":{"worker":{"service":"out2","environment":"production"}}}]`,
			want:    []map[string]string{{"type": "dispatch_namespace", "name": "DN", "namespace": "ns", "outbound.worker.service": "out2"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			got, diags := workers_script.UpdateSecretTextsFromState(ctx, bindingsFromJSON(t, tt.refresh), bindingsFromJSON(t, tt.state))
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if summary := summarizeBindings(t, got); !reflect.DeepEqual(summary, tt.want) {
				t.Errorf("bindings = %v\nwant       %v", summary, tt.want)
			}
		})
	}
}

// newBindingsReadServer serves the endpoints Read calls, with the given
// bindings JSON in the settings response.
func newBindingsReadServer(t *testing.T, bindings string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, fmt.Sprintf("/accounts/%s/workers/services/%s", readTestAccountID, readTestScriptName)):
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q,"default_environment":{"environment":"production","script":{"id":%q}}}}`, readTestScriptName, readTestScriptName)
		case strings.HasSuffix(r.URL.Path, fmt.Sprintf("/accounts/%s/workers/scripts/%s/settings", readTestAccountID, readTestScriptName)):
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"compatibility_date":"2024-01-01","placement":{},"bindings":%s}}`, bindings)
		case strings.HasSuffix(r.URL.Path, fmt.Sprintf("/accounts/%s/workers/scripts/%s/content/v2", readTestAccountID, readTestScriptName)):
			w.Header().Set("Content-Type", "application/javascript")
			fmt.Fprint(w, readTestServiceWorkerJS)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// stateBindings builds the bindings state value, with every attribute null
// except the given ones.
func stateBindings(t *testing.T, ctx context.Context, bindings ...map[string]string) tftypes.Value {
	t.Helper()
	objType, ok := workers_script.ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("resource type is not an object")
	}
	listType, ok := objType.AttributeTypes["bindings"].(tftypes.List)
	if !ok {
		t.Fatal("bindings type is not a list")
	}
	elemType, ok := listType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatal("binding type is not an object")
	}
	elems := make([]tftypes.Value, 0, len(bindings))
	for _, b := range bindings {
		attrs := make(map[string]tftypes.Value, len(elemType.AttributeTypes))
		for name, typ := range elemType.AttributeTypes {
			attrs[name] = tftypes.NewValue(typ, nil)
		}
		for name, v := range b {
			attrs[name] = tftypes.NewValue(tftypes.String, v)
		}
		elems = append(elems, tftypes.NewValue(elemType, attrs))
	}
	return tftypes.NewValue(listType, elems)
}

// TestReadRefreshesBindings checks that Read reconciles bindings with the
// settings response. It fails if Read stops calling UpdateSecretTextsFromState,
// since secret_text text would then be lost.
func TestReadRefreshesBindings(t *testing.T) {
	tests := []struct {
		name     string
		state    []map[string]string
		response string
		want     []map[string]string
	}{
		{
			name: "removed and changed outside Terraform",
			state: []map[string]string{
				{"type": "plain_text", "name": "KEEP", "text": "old"},
				{"type": "secret_text", "name": "SECRET", "text": "hunter2"},
				{"type": "plain_text", "name": "RETIRED", "text": "gone"},
			},
			response: `[{"type":"plain_text","name":"KEEP","text":"new"},{"type":"secret_text","name":"SECRET"}]`,
			want: []map[string]string{
				{"type": "plain_text", "name": "KEEP", "text": "new"},
				{"type": "secret_text", "name": "SECRET", "text": "hunter2"},
			},
		},
		{
			name: "every binding removed outside Terraform",
			state: []map[string]string{
				{"type": "plain_text", "name": "RETIRED", "text": "gone"},
			},
			response: `[]`,
			want:     []map[string]string{},
		},
		{
			name: "null bindings in the response",
			state: []map[string]string{
				{"type": "plain_text", "name": "RETIRED", "text": "gone"},
			},
			response: `null`,
			want:     []map[string]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			ts := newBindingsReadServer(t, tt.response)
			defer ts.Close()

			state := makeWorkersScriptState(t, ctx, map[string]tftypes.Value{
				"body_part": tftypes.NewValue(tftypes.String, "script"),
				"content":   tftypes.NewValue(tftypes.String, readTestServiceWorkerJS),
				"bindings":  stateBindings(t, ctx, tt.state...),
			})
			r := newWorkersScriptResource(t, ts.URL)
			resp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error: %v", resp.Diagnostics)
			}

			var bindings bindingsList
			if diags := resp.State.GetAttribute(ctx, path.Root("bindings"), &bindings); diags.HasError() {
				t.Fatalf("failed to get bindings: %v", diags)
			}
			if got := summarizeBindings(t, bindings); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("bindings = %v\nwant       %v", got, tt.want)
			}
		})
	}
}
