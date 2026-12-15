package dns_record_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/dns_record"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The 256-character value from GitHub issue #6238.
const longTXTValue = "e12689b5c7d6041a120711bc0c56c076a479f6f6e1ce80e4e391c03ec9625d118b4267fdd742b031538efcbb648e29d6194241c890febfb9a25cf90b9cbccb008080f2c7342b012fd9b69fe49859bda4ad9d01906780ef08142e4e08e6fa55f2ae749b3f0f18e3cb6b5c8b56bf90827a9e16c7752cafe795fa0de2fda0350501"

func quoted(s string) string { return `"` + s + `"` }

func TestDNSRecordModifyPlan_TXTContentNormalization(t *testing.T) {
	t.Parallel()

	a255 := strings.Repeat("a", 255)
	b300 := strings.Repeat("b", 300)
	for _, tt := range []struct {
		name        string
		state       string
		plan        string
		wantChanged bool
	}{
		{"long_quoted_split_by_api", quoted(longTXTValue[:255]) + " " + quoted(longTXTValue[255:]), quoted(longTXTValue), false},
		{"three_strings", quoted(a255) + " " + quoted(a255) + " " + quoted(b300[:255]) + " " + quoted(b300[255:]), quoted(a255+a255) + " " + quoted(b300), false},
		{"exactly_255", quoted(a255), quoted(a255), false},
		{"256_is_a_change_from_255", quoted(a255), quoted(a255 + "a"), true},
		{"already_split_by_user", quoted(a255) + " " + quoted("b"), quoted(a255) + " " + quoted("b"), false},
		{"split_at_another_boundary", quoted(a255) + " " + quoted("b"), quoted(a255[:200]) + " " + quoted(a255[200:]+"b"), true},
		{"escaped_quote_counts_as_one_byte", quoted(a255[:254]+`\"`) + " " + quoted("b"), quoted(a255[:254] + `\"b`), false},
		{"non_ascii_returned_as_decimal_escapes", quoted(`say \"hi\" \195\169`), quoted(`say \"hi\" é`), false},
		{"tab_between_strings", quoted("v=spf1") + " " + quoted("-all"), quoted("v=spf1") + "\t" + quoted("-all"), false},
		{"unquoted_kept_as_typed", longTXTValue, longTXTValue, false},
		{"quotes_added", "v=spf1 -all", quoted("v=spf1 -all"), true},
		{"real_change", quoted(longTXTValue[:255]) + " " + quoted(longTXTValue[255:]), quoted(longTXTValue[1:] + "0"), true},
		{"unbalanced_quotes", quoted("abc"), `"abc\"`, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			stateModel := privateRoutingModel(ctx, types.BoolNull())
			stateModel.Type = types.StringValue("TXT")
			stateModel.Content = types.StringValue(tt.state)
			state := tfsdk.State{Schema: dns_record.ResourceSchema(ctx)}
			if diags := state.Set(ctx, &stateModel); diags.HasError() {
				t.Fatalf("set state: %v", diags)
			}

			planModel := stateModel
			planModel.Content = types.StringValue(tt.plan)
			planModel.ModifiedOn = timetypes.NewRFC3339Unknown()
			plan := tfsdk.Plan{Schema: dns_record.ResourceSchema(ctx)}
			if diags := plan.Set(ctx, &planModel); diags.HasError() {
				t.Fatalf("set plan: %v", diags)
			}

			response := &resource.ModifyPlanResponse{Plan: plan}
			resourceUnderTest, ok := dns_record.NewResource().(*dns_record.DNSRecordResource)
			if !ok {
				t.Fatal("DNS record resource has unexpected type")
			}
			resourceUnderTest.ModifyPlan(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, response)
			if response.Diagnostics.HasError() {
				t.Fatalf("modify plan: %v", response.Diagnostics)
			}

			var result dns_record.DNSRecordModel
			if diags := response.Plan.Get(ctx, &result); diags.HasError() {
				t.Fatalf("get plan: %v", diags)
			}
			wantContent := tt.state
			if tt.wantChanged {
				wantContent = tt.plan
			}
			if got := result.Content.ValueString(); got != wantContent {
				t.Errorf("content = %q, want %q", got, wantContent)
			}
			if result.ModifiedOn.IsUnknown() != tt.wantChanged {
				t.Errorf("modified_on = %s, want unknown = %v", result.ModifiedOn, tt.wantChanged)
			}
		})
	}
}

// Create a TXT record with one quoted string longer than 255 bytes, refresh
// it, and plan again with the same config. The API returns the content split
// into quoted 255-byte strings, as dns-api does (models/types/TXT.go).
func TestDNSRecordLongTXTContentPlansNoUpdateAfterRefresh(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	configContent := quoted(longTXTValue)
	apiContent := quoted(longTXTValue[:255]) + " " + quoted(longTXTValue[255:])
	record := map[string]any{
		"id": "record-id", "name": "google._domainkey_check.example.com", "type": "TXT",
		"content": apiContent, "ttl": 1, "proxied": false, "proxiable": false,
		"settings": map[string]any{}, "meta": map[string]any{}, "comment": nil,
		"tags": []string{}, "created_on": privateRoutingTimestamp, "modified_on": privateRoutingTimestamp,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/zones/zone-id/dns_records":
			body, _ := io.ReadAll(req.Body)
			var sent map[string]any
			if err := json.Unmarshal(body, &sent); err != nil || sent["content"] != configContent {
				t.Errorf("create sent content %v, want %q", sent["content"], configContent)
			}
		case req.Method == http.MethodGet && req.URL.Path == "/zones/zone-id/dns_records/record-id":
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": record})
	}))
	defer server.Close()

	r, ok := dns_record.NewResource().(*dns_record.DNSRecordResource)
	if !ok {
		t.Fatal("DNS record resource has unexpected type")
	}
	configure := &resource.ConfigureResponse{}
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: cloudflare.NewClient(
		option.WithBaseURL(server.URL), option.WithAPIToken("test-token"),
	)}, configure)
	if configure.Diagnostics.HasError() {
		t.Fatalf("configure: %v", configure.Diagnostics)
	}

	schema := dns_record.ResourceSchema(ctx)
	planned := dns_record.DNSRecordModel{
		ID:                    types.StringUnknown(),
		ZoneID:                types.StringValue("zone-id"),
		IncludeShadowMetadata: types.BoolValue(false),
		Name:                  types.StringValue("google._domainkey_check.example.com"),
		Type:                  types.StringValue("TXT"),
		Content:               types.StringValue(configContent),
		Proxied:               types.BoolUnknown(),
		TTL:                   types.Float64Value(1),
		Tags:                  customfield.UnknownSet[types.String](ctx),
		Settings:              customfield.UnknownObject[dns_record.DNSRecordSettingsModel](ctx),
		CommentModifiedOn:     timetypes.NewRFC3339Null(),
		CreatedOn:             timetypes.NewRFC3339Unknown(),
		ModifiedOn:            timetypes.NewRFC3339Unknown(),
		Proxiable:             types.BoolUnknown(),
		TagsModifiedOn:        timetypes.NewRFC3339Null(),
		Meta:                  jsontypes.NewNormalizedUnknown(),
	}
	createPlan := tfsdk.Plan{Schema: schema}
	if diags := createPlan.Set(ctx, &planned); diags.HasError() {
		t.Fatalf("set create plan: %v", diags)
	}
	created := &resource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)}}
	r.Create(ctx, resource.CreateRequest{Plan: createPlan}, created)
	if created.Diagnostics.HasError() {
		t.Fatalf("create: %v", created.Diagnostics)
	}
	var afterCreate dns_record.DNSRecordModel
	if diags := created.State.Get(ctx, &afterCreate); diags.HasError() {
		t.Fatalf("get created state: %v", diags)
	}
	if got := afterCreate.Content.ValueString(); got != configContent {
		t.Fatalf("content after create = %q, want the planned %q", got, configContent)
	}

	read := &resource.ReadResponse{State: created.State}
	r.Read(ctx, resource.ReadRequest{State: created.State}, read)
	if read.Diagnostics.HasError() {
		t.Fatalf("read: %v", read.Diagnostics)
	}
	var refreshed dns_record.DNSRecordModel
	if diags := read.State.Get(ctx, &refreshed); diags.HasError() {
		t.Fatalf("get refreshed state: %v", diags)
	}
	if got := refreshed.Content.ValueString(); got != apiContent {
		t.Fatalf("content after refresh = %q, want the API's %q", got, apiContent)
	}

	next := refreshed
	next.Content = types.StringValue(configContent)
	next.ModifiedOn = timetypes.NewRFC3339Unknown()
	next.CreatedOn = timetypes.NewRFC3339Unknown()
	next.Proxiable = types.BoolUnknown()
	next.Meta = jsontypes.NewNormalizedUnknown()
	plan := tfsdk.Plan{Schema: schema}
	if diags := plan.Set(ctx, &next); diags.HasError() {
		t.Fatalf("set plan: %v", diags)
	}
	response := &resource.ModifyPlanResponse{Plan: plan}
	r.ModifyPlan(ctx, resource.ModifyPlanRequest{State: read.State, Plan: plan}, response)
	if response.Diagnostics.HasError() {
		t.Fatalf("modify plan: %v", response.Diagnostics)
	}
	if !response.Plan.Raw.Equal(read.State.Raw) {
		t.Errorf("unchanged record still plans an update:\nstate: %s\nplan: %s", read.State.Raw, response.Plan.Raw)
	}
}
