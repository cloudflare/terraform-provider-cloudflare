package dns_record_test

import (
	"context"
	"fmt"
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
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testZoneID   = "ecd1bc6c434a949d2c5300d2fefa8dfe"
	testRecordID = "a59729541df27d6726090603bd4f25c1"
)

// What the API returns for each case. The gateway answers record
// requests for a zone that isn't active with 403 10000. GET /zones/{zone_id}
// returns 400 1001 for a deleted or purged zone, 403 9109 "Invalid zone
// identifier" for an ID that never existed, and 403 9109 "Unauthorized to
// access requested resource" when the token can't access the zone.
const (
	recordAuthError   = `{"success":false,"errors":[{"code":10000,"message":"Authentication error"}],"messages":[],"result":null}`
	zoneDeleted       = `{"success":false,"errors":[{"code":1001,"message":"Invalid zone identifier"}],"messages":[],"result":null}`
	zoneInvalid       = `{"success":false,"errors":[{"code":9109,"message":"Invalid zone identifier"}],"messages":[],"result":null}`
	zoneUnauthorized  = `{"success":false,"errors":[{"code":9109,"message":"Unauthorized to access requested resource"}],"messages":[],"result":null}`
	zoneExists        = `{"success":true,"errors":[],"messages":[],"result":{"id":"` + testZoneID + `","name":"example.com"}}`
	recordNotFound404 = `{"success":false,"errors":[{"code":81044,"message":"Record does not exist."}],"messages":[],"result":null}`
)

type reply struct {
	status int
	body   string
}

// newServer answers record requests with rec and GET /zones/{id} with zone.
func newServer(t *testing.T, rec, zone reply) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/zones/" + testZoneID + "/dns_records/" + testRecordID:
			w.WriteHeader(rec.status)
			fmt.Fprint(w, rec.body)
		case "/zones/" + testZoneID:
			w.WriteHeader(zone.status)
			fmt.Fprint(w, zone.body)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(ts.Close)
	return ts
}

func newDNSRecordResource(t *testing.T, baseURL string) resource.Resource {
	t.Helper()
	r, ok := dns_record.NewResource().(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("dns_record resource does not implement ResourceWithConfigure")
	}
	client := cloudflare.NewClient(option.WithBaseURL(baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Configure: %v", resp.Diagnostics)
	}
	return r
}

func recordState(t *testing.T, ctx context.Context) tfsdk.State {
	t.Helper()
	model := dns_record.DNSRecordModel{
		ID:                types.StringValue(testRecordID),
		ZoneID:            types.StringValue(testZoneID),
		Name:              types.StringValue("mail.example.com"),
		Type:              types.StringValue("MX"),
		Content:           types.StringValue("mx.example.com"),
		TTL:               types.Float64Value(1),
		Tags:              customfield.NullSet[types.String](ctx),
		Settings:          customfield.NullObject[dns_record.DNSRecordSettingsModel](ctx),
		CommentModifiedOn: timetypes.NewRFC3339Null(),
		CreatedOn:         timetypes.NewRFC3339Null(),
		ModifiedOn:        timetypes.NewRFC3339Null(),
		TagsModifiedOn:    timetypes.NewRFC3339Null(),
		Meta:              jsontypes.NewNormalizedNull(),
	}
	state := tfsdk.State{Schema: dns_record.ResourceSchema(ctx)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("state.Set: %v", diags)
	}
	return state
}

func TestReadDeletedZone(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		zone        reply
		wantRemoved bool
	}{
		{name: "zone deleted (400 1001): record removed from state", zone: reply{status: 400, body: zoneDeleted}, wantRemoved: true},
		{name: "zone never existed (403 9109): record removed from state", zone: reply{status: 403, body: zoneInvalid}, wantRemoved: true},
		{name: "zone not found (404): record removed from state", zone: reply{status: 404, body: zoneInvalid}, wantRemoved: true},
		{name: "token can't see zone: error kept", zone: reply{status: 403, body: zoneUnauthorized}, wantRemoved: false},
		{name: "zone still exists: error kept", zone: reply{status: 200, body: zoneExists}, wantRemoved: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			r := newDNSRecordResource(t, newServer(t, reply{status: 403, body: recordAuthError}, tc.zone).URL)
			state := recordState(t, ctx)
			resp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)

			removed := resp.State.Raw.IsNull()
			if removed != tc.wantRemoved {
				t.Fatalf("removed from state = %v, want %v (diags: %v)", removed, tc.wantRemoved, resp.Diagnostics)
			}
			if resp.Diagnostics.HasError() == tc.wantRemoved {
				t.Fatalf("HasError = %v, want %v: %v", resp.Diagnostics.HasError(), !tc.wantRemoved, resp.Diagnostics)
			}
			if tc.wantRemoved {
				assertDeletedZoneWarning(t, resp.Diagnostics)
			}
		})
	}
}

func TestDeleteDeletedZone(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		rec         reply
		zone        reply
		wantErr     bool
		wantWarning bool
	}{
		{name: "zone deleted (400 1001): delete succeeds", rec: reply{status: 403, body: recordAuthError}, zone: reply{status: 400, body: zoneDeleted}, wantErr: false, wantWarning: true},
		{name: "zone never existed (403 9109): delete succeeds", rec: reply{status: 403, body: recordAuthError}, zone: reply{status: 403, body: zoneInvalid}, wantErr: false, wantWarning: true},
		{name: "record already gone (404): delete succeeds", rec: reply{status: 404, body: recordNotFound404}, zone: reply{status: 200, body: zoneExists}, wantErr: false, wantWarning: false},
		{name: "token can't see zone: delete fails", rec: reply{status: 403, body: recordAuthError}, zone: reply{status: 403, body: zoneUnauthorized}, wantErr: true, wantWarning: false},
		{name: "zone still exists: delete fails", rec: reply{status: 403, body: recordAuthError}, zone: reply{status: 200, body: zoneExists}, wantErr: true, wantWarning: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			r := newDNSRecordResource(t, newServer(t, tc.rec, tc.zone).URL)
			state := recordState(t, ctx)
			resp := &resource.DeleteResponse{State: state}
			r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("HasError = %v, want %v: %v", resp.Diagnostics.HasError(), tc.wantErr, resp.Diagnostics)
			}
			if tc.wantWarning {
				assertDeletedZoneWarning(t, resp.Diagnostics)
			} else if !tc.wantErr && resp.Diagnostics.WarningsCount() != 0 {
				t.Fatalf("unexpected warnings: %v", resp.Diagnostics)
			}
		})
	}
}

func assertDeletedZoneWarning(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	warnings := diags.Warnings()
	if len(warnings) != 1 {
		t.Fatalf("got %d warnings, want 1: %v", len(warnings), diags)
	}
	detail := warnings[0].Detail()
	for _, want := range []string{testZoneID, "removed from Terraform state", "about 7 days", "terraform import"} {
		if !strings.Contains(detail, want) {
			t.Errorf("warning detail %q does not mention %q", detail, want)
		}
	}
}
