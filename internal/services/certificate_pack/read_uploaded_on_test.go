package certificate_pack_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/certificate_pack"
)

const (
	testCertECDSA = "bc1a5a4b-4b1c-4fa2-8a43-3b4f2f7e5a01"
	testCertRSA   = "d6f0e9c2-9a6e-4c7e-8f5d-2a1b3c4d5e02"
	testCertNew   = "f1e2d3c4-b5a6-4978-8a9b-0c1d2e3f4a03"
)

// certificatePackGetResponseWithCertificates mirrors GET
// /zones/{zone_id}/ssl/certificate_packs/{id} for an active advanced pack.
// For managed packs the API stamps every certificate's uploaded_on with the
// time of the request, so uploadedOn is the time of this mock request.
func certificatePackGetResponseWithCertificates(uploadedOn string, ids ...string) string {
	certs := ""
	for i, id := range ids {
		if i > 0 {
			certs += ","
		}
		certs += fmt.Sprintf(`{
			"id": %q,
			"hosts": ["example.com", "*.example.com"],
			"issuer": "LetsEncrypt",
			"signature": "ECDSAWithSHA384",
			"status": "active",
			"bundle_method": "ubiquitous",
			"zone_id": %q,
			"uploaded_on": %s,
			"modified_on": "2026-05-15T09:21:01Z",
			"expires_on": "2026-08-13T08:21:00Z",
			"priority": 0
		}`, id, testZoneID, uploadedOn)
	}
	return fmt.Sprintf(`{
		"success": true,
		"errors": [],
		"messages": [],
		"result": {
			"id": %q,
			"type": "advanced",
			"hosts": ["example.com", "*.example.com"],
			"primary_certificate": %q,
			"status": "active",
			"certificates": [%s],
			"created_on": "2026-05-15T09:19:44Z",
			"validity_days": 90,
			"validation_method": "txt",
			"certificate_authority": "lets_encrypt"
		}
	}`, testPackID, testCertECDSA, certs)
}

func certificatePackStateWithCertificates(t *testing.T, ctx context.Context, uploadedOn string, ids ...string) tfsdk.State {
	t.Helper()
	state := activeCertificatePackState(t, ctx)
	var model certificate_pack.CertificatePackModel
	if diags := state.Get(ctx, &model); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	certs := make([]certificate_pack.CertificatePackCertificatesModel, 0, len(ids))
	for _, id := range ids {
		certs = append(certs, certificate_pack.CertificatePackCertificatesModel{
			ID:              types.StringValue(id),
			Hosts:           customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("example.com"), types.StringValue("*.example.com")}),
			Status:          types.StringValue("active"),
			BundleMethod:    types.StringValue("ubiquitous"),
			ExpiresOn:       timetypes.NewRFC3339ValueMust("2026-08-13T08:21:00Z"),
			GeoRestrictions: customfield.NullObject[certificate_pack.CertificatePackCertificatesGeoRestrictionsModel](ctx),
			Issuer:          types.StringValue("LetsEncrypt"),
			ModifiedOn:      timetypes.NewRFC3339ValueMust("2026-05-15T09:21:01Z"),
			Priority:        types.Float64Value(0),
			Signature:       types.StringValue("ECDSAWithSHA384"),
			UploadedOn:      timetypes.NewRFC3339ValueMust(uploadedOn),
			ZoneID:          types.StringValue(testZoneID),
		})
	}
	model.Certificates = customfield.NewObjectListMust(ctx, certs)
	model.PrimaryCertificate = types.StringValue(testCertECDSA)
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	return state
}

func readCertificatePackUploadedOn(t *testing.T, ctx context.Context, state tfsdk.State, body string) map[string]timetypes.RFC3339 {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/zones/"+testZoneID+"/ssl/certificate_packs/"+testPackID {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	defer srv.Close()

	r := newCertificatePackResource(t, srv.URL)
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %v", resp.Diagnostics)
	}

	var got certificate_pack.CertificatePackModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	certs, diags := got.Certificates.AsStructSliceT(ctx)
	if diags.HasError() {
		t.Fatalf("certificates: %v", diags)
	}
	out := make(map[string]timetypes.RFC3339, len(certs))
	for _, c := range certs {
		out[c.ID.ValueString()] = c.UploadedOn
	}
	return out
}

// GitHub issue #7117: a refresh must not change certificates[*].uploaded_on.
func TestCertificatePackReadKeepsUploadedOn(t *testing.T) {
	ctx := context.Background()
	const stored = "2026-05-15T09:21:22Z"

	state := certificatePackStateWithCertificates(t, ctx, stored, testCertECDSA, testCertRSA)
	got := readCertificatePackUploadedOn(t, ctx, state,
		certificatePackGetResponseWithCertificates(`"2026-05-15T09:33:37Z"`, testCertRSA, testCertECDSA))

	for _, id := range []string{testCertECDSA, testCertRSA} {
		if v := got[id]; v.ValueString() != stored {
			t.Errorf("certificate %s uploaded_on = %q, want %q kept from state", id, v.ValueString(), stored)
		}
	}
}

func TestCertificatePackReadUploadedOnForNewCertificate(t *testing.T) {
	ctx := context.Background()
	const stored = "2026-05-15T09:21:22Z"
	const now = "2026-08-01T10:00:00Z"

	state := certificatePackStateWithCertificates(t, ctx, stored, testCertECDSA)
	got := readCertificatePackUploadedOn(t, ctx, state,
		certificatePackGetResponseWithCertificates(`"`+now+`"`, testCertECDSA, testCertNew))

	if v := got[testCertECDSA]; v.ValueString() != stored {
		t.Errorf("certificate in state: uploaded_on = %q, want %q", v.ValueString(), stored)
	}
	if v := got[testCertNew]; v.ValueString() != now {
		t.Errorf("new certificate: uploaded_on = %q, want %q from the API", v.ValueString(), now)
	}
}

func TestCertificatePackReadTakesNullUploadedOn(t *testing.T) {
	ctx := context.Background()

	state := certificatePackStateWithCertificates(t, ctx, "2026-05-15T09:21:22Z", testCertECDSA)
	got := readCertificatePackUploadedOn(t, ctx, state,
		certificatePackGetResponseWithCertificates(`null`, testCertECDSA))

	if v := got[testCertECDSA]; !v.IsNull() {
		t.Errorf("uploaded_on = %q, want null as the API returned", v.ValueString())
	}
}
