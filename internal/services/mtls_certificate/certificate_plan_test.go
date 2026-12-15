package mtls_certificate_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/mtls_certificate"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestMTLSCertificateCertificateNewlineOnlyDiffPlansNoChange(t *testing.T) {
	r, ok := mtls_certificate.NewResource().(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("NewResource does not implement resource.ResourceWithModifyPlan")
	}
	test_helpers.AssertCertificateNewlineOnlyDiffPlansNoChange(t, r, mtls_certificate.ResourceSchema(context.Background()), "certificates")
}

// A certificate created without a key has private_key null in state, like an
// imported one. Adding a key must replace it so the API receives the key.
func TestMTLSCertificateCreatedNullPrivateKeyPlansReplacement(t *testing.T) {
	r, ok := mtls_certificate.NewResource().(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("NewResource does not implement resource.ResourceWithModifyPlan")
	}
	test_helpers.AssertCertificateNullWriteOnlyPlansReplacement(t, r, mtls_certificate.ResourceSchema(context.Background()), "certificates", "private_key")
}

// Import leaves private_key null, since the API never returns it. Runs import,
// refresh, plan and apply through the framework, which carries the private
// state ImportState sets.
func TestMTLSCertificateImportedNullPrivateKeyPlansNoAPIChange(t *testing.T) {
	api := newMTLSCertificateAPI(t)
	p := newMTLSCertificateProtocol(t, api.server.URL)

	imported, importedPrivate := p.importState(mtlsTestAccountID + "/" + mtlsTestCertificateID)
	state, private := p.read(imported, importedPrivate)

	config := p.config("key")
	plan := p.plan(state, private, config)
	if len(plan.RequiresReplace) > 0 {
		t.Fatalf("plan requires replacement: %v", plan.RequiresReplace)
	}
	planned := p.value(plan.PlannedState)
	want := p.with(state, "private_key", "key")
	if !planned.Equal(want) {
		t.Fatalf("unexpected plan:\nplan: %s\nwant: %s", planned, want)
	}

	applied, private := p.apply(state, plan, config)
	if !applied.Equal(planned) {
		t.Errorf("apply result differs from the plan:\nstate: %s\nplan:  %s", applied, planned)
	}
	if writes := api.writes(); len(writes) > 0 {
		t.Errorf("apply sent %v, want no API write", writes)
	}

	plan = p.plan(applied, private, p.config("rotated"))
	if !hasAttributePath(plan.RequiresReplace, "private_key") {
		t.Errorf("changing a stored key must replace the certificate, got replace %v", plan.RequiresReplace)
	}
}

const (
	mtlsTestAccountID     = "0123456789abcdef0123456789abcdef"
	mtlsTestCertificateID = "2458ce5a-0c35-4c7f-82c7-8e9487d3ff60"
	mtlsTestCertificate   = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----"
)

type mtlsCertificateAPI struct {
	server *httptest.Server
	mu     sync.Mutex
	sent   []string
}

func newMTLSCertificateAPI(t *testing.T) *mtlsCertificateAPI {
	t.Helper()
	api := &mtlsCertificateAPI{}
	api.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		const path = "/accounts/" + mtlsTestAccountID + "/mtls_certificates/" + mtlsTestCertificateID
		if req.Method != http.MethodGet || req.URL.Path != path {
			api.mu.Lock()
			api.sent = append(api.sent, req.Method+" "+req.URL.Path)
			api.mu.Unlock()
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// The API returns the certificate with a trailing newline and never
		// returns private_key.
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"errors":   []any{},
			"messages": []any{},
			"result": map[string]any{
				"id":            mtlsTestCertificateID,
				"ca":            true,
				"certificates":  mtlsTestCertificate + "\n",
				"expires_on":    "2122-10-29T16:59:47Z",
				"issuer":        "O=Example Inc.,L=California,ST=San Francisco,C=US",
				"name":          "example_ca_cert",
				"serial_number": "235217144297995885180570755458463043449861756659",
				"signature":     "SHA256WithRSA",
				"uploaded_on":   "2022-11-22T17:32:30.467938Z",
			},
		})
	}))
	t.Cleanup(api.server.Close)
	return api
}

func (a *mtlsCertificateAPI) writes() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.sent...)
}

type mtlsCertificateProtocol struct {
	t      *testing.T
	ctx    context.Context
	server tfprotov6.ProviderServer
	typ    tftypes.Type
}

func newMTLSCertificateProtocol(t *testing.T, baseURL string) *mtlsCertificateProtocol {
	t.Helper()
	ctx := context.Background()
	p := &mtlsCertificateProtocol{
		t:      t,
		ctx:    ctx,
		server: providerserver.NewProtocol6(&mtlsCertificateTestProvider{baseURL: baseURL})(),
		typ:    mtls_certificate.ResourceSchema(ctx).Type().TerraformType(ctx),
	}
	empty := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov6.NewDynamicValue(empty, tftypes.NewValue(empty, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
	p.check(err, resp.Diagnostics)
	return p
}

func (p *mtlsCertificateProtocol) importState(id string) (tftypes.Value, []byte) {
	p.t.Helper()
	resp, err := p.server.ImportResourceState(p.ctx, &tfprotov6.ImportResourceStateRequest{TypeName: "cloudflare_mtls_certificate", ID: id})
	p.check(err, resp.Diagnostics)
	if len(resp.ImportedResources) != 1 {
		p.t.Fatalf("imported %d resources, want 1", len(resp.ImportedResources))
	}
	return p.value(resp.ImportedResources[0].State), resp.ImportedResources[0].Private
}

func (p *mtlsCertificateProtocol) read(state tftypes.Value, private []byte) (tftypes.Value, []byte) {
	p.t.Helper()
	resp, err := p.server.ReadResource(p.ctx, &tfprotov6.ReadResourceRequest{
		TypeName: "cloudflare_mtls_certificate", CurrentState: p.dynamic(state), Private: private,
	})
	p.check(err, resp.Diagnostics)
	return p.value(resp.NewState), resp.Private
}

// plan proposes the new state as Terraform does: configured attributes take
// the config, computed ones keep the prior state.
func (p *mtlsCertificateProtocol) plan(prior tftypes.Value, private []byte, config tftypes.Value) *tfprotov6.PlanResourceChangeResponse {
	p.t.Helper()
	var priorVals, configVals map[string]tftypes.Value
	if err := prior.As(&priorVals); err != nil {
		p.t.Fatal(err)
	}
	if err := config.As(&configVals); err != nil {
		p.t.Fatal(err)
	}
	proposed := map[string]tftypes.Value{}
	for name, a := range mtls_certificate.ResourceSchema(p.ctx).Attributes {
		proposed[name] = configVals[name]
		if !a.IsRequired() && !a.IsOptional() {
			proposed[name] = priorVals[name]
		}
	}
	resp, err := p.server.PlanResourceChange(p.ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "cloudflare_mtls_certificate",
		PriorState:       p.dynamic(prior),
		ProposedNewState: p.dynamic(tftypes.NewValue(p.typ, proposed)),
		Config:           p.dynamic(config),
		PriorPrivate:     private,
	})
	p.check(err, resp.Diagnostics)
	return resp
}

func (p *mtlsCertificateProtocol) apply(prior tftypes.Value, plan *tfprotov6.PlanResourceChangeResponse, config tftypes.Value) (tftypes.Value, []byte) {
	p.t.Helper()
	resp, err := p.server.ApplyResourceChange(p.ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:       "cloudflare_mtls_certificate",
		PriorState:     p.dynamic(prior),
		PlannedState:   plan.PlannedState,
		Config:         p.dynamic(config),
		PlannedPrivate: plan.PlannedPrivate,
	})
	p.check(err, resp.Diagnostics)
	return p.value(resp.NewState), resp.Private
}

func (p *mtlsCertificateProtocol) config(privateKey string) tftypes.Value {
	vals := map[string]tftypes.Value{}
	for name, a := range mtls_certificate.ResourceSchema(p.ctx).Attributes {
		vals[name] = tftypes.NewValue(a.GetType().TerraformType(p.ctx), nil)
	}
	vals["account_id"] = tftypes.NewValue(tftypes.String, mtlsTestAccountID)
	vals["ca"] = tftypes.NewValue(tftypes.Bool, true)
	vals["certificates"] = tftypes.NewValue(tftypes.String, mtlsTestCertificate)
	vals["name"] = tftypes.NewValue(tftypes.String, "example_ca_cert")
	vals["private_key"] = tftypes.NewValue(tftypes.String, privateKey)
	return tftypes.NewValue(p.typ, vals)
}

func (p *mtlsCertificateProtocol) with(obj tftypes.Value, name, value string) tftypes.Value {
	p.t.Helper()
	var vals map[string]tftypes.Value
	if err := obj.As(&vals); err != nil {
		p.t.Fatal(err)
	}
	vals[name] = tftypes.NewValue(tftypes.String, value)
	return tftypes.NewValue(p.typ, vals)
}

func (p *mtlsCertificateProtocol) dynamic(v tftypes.Value) *tfprotov6.DynamicValue {
	p.t.Helper()
	dv, err := tfprotov6.NewDynamicValue(p.typ, v)
	if err != nil {
		p.t.Fatal(err)
	}
	return &dv
}

func (p *mtlsCertificateProtocol) value(dv *tfprotov6.DynamicValue) tftypes.Value {
	p.t.Helper()
	if dv == nil {
		p.t.Fatal("no state returned")
	}
	v, err := dv.Unmarshal(p.typ)
	if err != nil {
		p.t.Fatal(err)
	}
	return v
}

func (p *mtlsCertificateProtocol) check(err error, diags []*tfprotov6.Diagnostic) {
	p.t.Helper()
	if err != nil {
		p.t.Fatal(err)
	}
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			p.t.Fatalf("%s: %s", d.Summary, d.Detail)
		}
	}
}

func hasAttributePath(paths []*tftypes.AttributePath, name string) bool {
	for _, p := range paths {
		if p.Equal(tftypes.NewAttributePath().WithAttributeName(name)) {
			return true
		}
	}
	return false
}

type mtlsCertificateTestProvider struct{ baseURL string }

func (p *mtlsCertificateTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
	resp.Version = "test"
}

func (p *mtlsCertificateTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *mtlsCertificateTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"))
}

func (p *mtlsCertificateTestProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{mtls_certificate.NewResource}
}

func (p *mtlsCertificateTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}
