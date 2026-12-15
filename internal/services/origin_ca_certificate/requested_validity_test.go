// This file is intentionally NOT code-generated.

package origin_ca_certificate_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/origin_ca_certificate"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

type originCATestProvider struct{}

type originCATestProviderModel struct {
	BaseURL types.String `tfsdk:"base_url"`
}

func (originCATestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
	resp.Version = "test"
}

func (originCATestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{
		Attributes: map[string]providerschema.Attribute{
			"base_url": providerschema.StringAttribute{Optional: true},
		},
	}
}

func (originCATestProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data originCATestProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := cloudflare.NewClient(
		option.WithBaseURL(data.BaseURL.ValueString()),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (originCATestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{origin_ca_certificate.NewResource}
}

func (originCATestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

type originCAFakeCert struct {
	ID          string   `json:"id"`
	Certificate string   `json:"certificate"`
	Hostnames   []string `json:"hostnames"`
	RequestType string   `json:"request_type"`
	ExpiresOn   string   `json:"expires_on"`
}

// originCAFakeServer behaves like certificateapi: Create echoes csr and
// requested_validity, and GET returns neither because they aren't stored.
type originCAFakeServer struct {
	t     *testing.T
	mu    sync.Mutex
	certs map[string]originCAFakeCert
	next  int
}

func newOriginCAFakeServer(t *testing.T) *originCAFakeServer {
	return &originCAFakeServer{t: t, certs: map[string]originCAFakeCert{}}
}

func (s *originCAFakeServer) issue(hostnames []string, requestType string, days int) originCAFakeCert {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	id := fmt.Sprintf("cert-%d", s.next)
	pemCert, notAfter := issueTestCertificate(s.t, hostnames, days)
	cert := originCAFakeCert{
		ID:          id,
		Certificate: pemCert,
		Hostnames:   hostnames,
		RequestType: requestType,
		ExpiresOn:   notAfter.String(),
	}
	s.certs[id] = cert
	return cert
}

func (s *originCAFakeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	write := func(result any) {
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
	}

	if r.Method == http.MethodPost && r.URL.Path == "/certificates" {
		var body struct {
			Csr               string   `json:"csr"`
			Hostnames         []string `json:"hostnames"`
			RequestType       string   `json:"request_type"`
			RequestedValidity int      `json:"requested_validity"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body.RequestedValidity == 0 {
			body.RequestedValidity = 5475
		}
		cert := s.issue(body.Hostnames, body.RequestType, body.RequestedValidity)
		write(map[string]any{
			"id":                 cert.ID,
			"certificate":        cert.Certificate,
			"hostnames":          cert.Hostnames,
			"request_type":       cert.RequestType,
			"expires_on":         cert.ExpiresOn,
			"csr":                body.Csr,
			"requested_validity": body.RequestedValidity,
		})
		return
	}

	id, ok := strings.CutPrefix(r.URL.Path, "/certificates/")
	if !ok {
		s.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	cert, found := s.certs[id]
	if r.Method == http.MethodDelete {
		delete(s.certs, id)
	}
	s.mu.Unlock()
	if !found {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		write(cert)
	case http.MethodDelete:
		write(map[string]any{"id": id})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func issueTestCertificate(t *testing.T, hostnames []string, days int) (string, time.Time) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	notBefore := time.Now().UTC().Truncate(time.Minute)
	notAfter := notBefore.Add(time.Duration(days) * 24 * time.Hour)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: hostnames[0]},
		DNSNames:     hostnames,
		NotBefore:    notBefore,
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), notAfter
}

func originCAProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"cloudflare": func() (tfprotov6.ProviderServer, error) {
			return providerserver.NewProtocol6(originCATestProvider{})(), nil
		},
	}
}

const originCAResourceName = "cloudflare_origin_ca_certificate.test"

func originCAConfig(baseURL, body string) string {
	return fmt.Sprintf(`provider "cloudflare" {
  base_url = %q
}

resource "cloudflare_origin_ca_certificate" "test" {
  csr          = "unused-csr"
  hostnames    = ["example.com", "*.example.com"]
  request_type = "origin-ecc"
%s
}
`, baseURL, body)
}

// An imported certificate has no requested_validity in the GET response. It
// used to plan the 5475 default (or a replacement) on every plan (APIX-1900).
func TestOriginCACertificateImportHasNoRequestedValidityDiff(t *testing.T) {
	cases := map[string]struct {
		days int
		body string
		want knownvalue.Check
	}{
		"configured and ignored, as in the issue": {
			days: 5475,
			body: `
  requested_validity = 5475
  lifecycle {
    ignore_changes = [hostnames, csr, requested_validity]
  }`,
			want: knownvalue.Float64Exact(5475),
		},
		"not configured, certificate not on the default": {
			days: 365,
			body: `
  lifecycle {
    ignore_changes = [csr]
  }`,
			want: knownvalue.Float64Exact(365),
		},
		"configured to match the certificate": {
			days: 90,
			body: `
  requested_validity = 90
  lifecycle {
    ignore_changes = [csr]
  }`,
			want: knownvalue.Float64Exact(90),
		},
		"not configured, validity not derivable": {
			days: 400,
			body: `
  lifecycle {
    ignore_changes = [csr]
  }`,
			want: knownvalue.Null(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			fake := newOriginCAFakeServer(t)
			server := httptest.NewServer(fake)
			defer server.Close()
			cert := fake.issue([]string{"example.com", "*.example.com"}, "origin-ecc", tc.days)
			config := originCAConfig(server.URL, tc.body)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: originCAProviderFactories(),
				Steps: []resource.TestStep{
					{
						Config:             config,
						ResourceName:       originCAResourceName,
						ImportState:        true,
						ImportStateId:      cert.ID,
						ImportStatePersist: true,
					},
					{
						Config: config,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(originCAResourceName, plancheck.ResourceActionNoop),
							},
						},
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(originCAResourceName, tfjsonpath.New("requested_validity"), tc.want),
							statecheck.ExpectKnownValue(originCAResourceName, tfjsonpath.New("certificate"), knownvalue.StringExact(cert.Certificate)),
						},
					},
				},
			})
		})
	}
}

func TestOriginCACertificateCreateKeepsRequestedValidity(t *testing.T) {
	fake := newOriginCAFakeServer(t)
	server := httptest.NewServer(fake)
	defer server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: originCAProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: originCAConfig(server.URL, "  requested_validity = 30"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(originCAResourceName, tfjsonpath.New("requested_validity"), knownvalue.Float64Exact(30)),
				},
			},
			{
				Config: originCAConfig(server.URL, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(originCAResourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config: originCAConfig(server.URL, "  requested_validity = 365"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(originCAResourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(originCAResourceName, tfjsonpath.New("requested_validity"), knownvalue.Float64Exact(365)),
				},
			},
		},
	})
}

// A hostnames list that is entirely unknown, such as one built from another
// resource's computed output during an update, must not fail the plan.
func TestOriginCACertificateModifyPlanUnknownHostnames(t *testing.T) {
	ctx := context.Background()
	schema := origin_ca_certificate.ResourceSchema(ctx)
	objectType, ok := schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}
	hostnamesType := objectType.AttributeTypes["hostnames"]

	object := func(hostnames tftypes.Value, validity, certificate, expiresOn any) tftypes.Value {
		return tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":                 tftypes.NewValue(tftypes.String, "cert-1"),
			"csr":                tftypes.NewValue(tftypes.String, nil),
			"request_type":       tftypes.NewValue(tftypes.String, "origin-ecc"),
			"hostnames":          hostnames,
			"requested_validity": tftypes.NewValue(tftypes.Number, validity),
			"certificate":        tftypes.NewValue(tftypes.String, certificate),
			"expires_on":         tftypes.NewValue(tftypes.String, expiresOn),
			"revoked_at":         tftypes.NewValue(tftypes.String, nil),
			"zone_id":            tftypes.NewValue(tftypes.String, nil),
		})
	}
	knownHostnames := tftypes.NewValue(hostnamesType, []tftypes.Value{tftypes.NewValue(tftypes.String, "example.com")})
	unknownHostnames := tftypes.NewValue(hostnamesType, tftypes.UnknownValue)

	state := object(knownHostnames, big.NewFloat(365), "PEM", "2027-01-01 00:00:00 +0000 UTC")
	config := object(unknownHostnames, nil, nil, nil)
	plan := object(unknownHostnames, big.NewFloat(5475), tftypes.UnknownValue, tftypes.UnknownValue)

	req := frameworkresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: schema, Raw: config},
		State:  tfsdk.State{Schema: schema, Raw: state},
		Plan:   tfsdk.Plan{Schema: schema, Raw: plan},
	}
	resp := frameworkresource.ModifyPlanResponse{Plan: req.Plan}
	r, ok := origin_ca_certificate.NewResource().(frameworkresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("NewResource does not implement resource.ResourceWithModifyPlan")
	}
	r.ModifyPlan(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", resp.Diagnostics)
	}

	var validity types.Float64
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("requested_validity"), &validity)...)
	var certificate types.String
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("certificate"), &certificate)...)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read plan: %v", resp.Diagnostics)
	}
	if !validity.Equal(types.Float64Value(365)) {
		t.Errorf("requested_validity = %s, want 365 from state", validity)
	}
	if !certificate.IsUnknown() {
		t.Errorf("certificate = %s, want unknown while hostnames change", certificate)
	}
}
