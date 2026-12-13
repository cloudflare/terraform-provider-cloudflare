// This file is intentionally NOT code-generated.

package test_helpers

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// ResourceProtocol drives one resource through the provider protocol, the way
// Terraform does for import, plan and apply, without the Terraform CLI. Pair it
// with an httptest server: providerData is usually a *cloudflare.Client
// pointed at that server.
type ResourceProtocol struct {
	t        *testing.T
	server   tfprotov6.ProviderServer
	typeName string
	typ      tftypes.Object
	computed map[string]bool
}

func NewResourceProtocol(t *testing.T, providerData any, newResource func() resource.Resource) *ResourceProtocol {
	t.Helper()
	ctx := context.Background()
	r := newResource()
	meta := &resource.MetadataResponse{}
	r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "cloudflare"}, meta)
	sch := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, sch)
	typ, ok := sch.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("%s: schema type is not an object", meta.TypeName)
	}
	computed := map[string]bool{}
	for name, a := range sch.Schema.Attributes {
		computed[name] = a.IsComputed()
	}

	p := &protocolProvider{data: providerData, newResource: newResource}
	server := providerserver.NewProtocol6(p)()
	empty := tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, map[string]tftypes.Value{})
	resp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: dynamicValue(t, empty)})
	if err != nil {
		t.Fatalf("configure provider: %v", err)
	}
	failOnErrors(t, "configure provider", resp.Diagnostics)
	return &ResourceProtocol{t: t, server: server, typeName: meta.TypeName, typ: typ, computed: computed}
}

// Import runs ImportResourceState, then ReadResource, as `terraform import` does.
func (h *ResourceProtocol) Import(id string) tftypes.Value {
	h.t.Helper()
	ctx := context.Background()
	imported, err := h.server.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: h.typeName, ID: id})
	if err != nil {
		h.t.Fatalf("import: %v", err)
	}
	failOnErrors(h.t, "import", imported.Diagnostics)
	if len(imported.ImportedResources) != 1 {
		h.t.Fatalf("import: got %d resources, want 1", len(imported.ImportedResources))
	}
	return h.read(imported.ImportedResources[0].State)
}

// Read runs ReadResource on the current state, as the refresh before a plan
// does, and returns the refreshed state. It passes no private state, so it
// suits resources that don't keep any.
func (h *ResourceProtocol) Read(current tftypes.Value) tftypes.Value {
	h.t.Helper()
	return h.read(dynamicValue(h.t, current))
}

func (h *ResourceProtocol) read(current *tfprotov6.DynamicValue) tftypes.Value {
	h.t.Helper()
	read, err := h.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: h.typeName, CurrentState: current})
	if err != nil {
		h.t.Fatalf("read: %v", err)
	}
	failOnErrors(h.t, "read", read.Diagnostics)
	return h.value(read.NewState)
}

// Config builds a configuration with the given attributes set and every
// other attribute null.
func (h *ResourceProtocol) Config(set map[string]tftypes.Value) tftypes.Value {
	h.t.Helper()
	attrs := map[string]tftypes.Value{}
	for name, typ := range h.typ.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	for name, v := range set {
		if _, ok := attrs[name]; !ok {
			h.t.Fatalf("config: %s has no attribute %q", h.typeName, name)
		}
		attrs[name] = v
	}
	return tftypes.NewValue(h.typ, attrs)
}

// Null is the prior state of a resource that does not exist yet.
func (h *ResourceProtocol) Null() tftypes.Value {
	return tftypes.NewValue(h.typ, nil)
}

// Plan runs PlanResourceChange from prior to config. Like Terraform, it
// proposes the prior value for each computed attribute that the configuration
// leaves null. Pass Null() as prior to plan a create.
func (h *ResourceProtocol) Plan(prior, config tftypes.Value) (tftypes.Value, []*tftypes.AttributePath) {
	h.t.Helper()
	priorAttrs := map[string]tftypes.Value{}
	configAttrs := map[string]tftypes.Value{}
	if !prior.IsNull() {
		if err := prior.As(&priorAttrs); err != nil {
			h.t.Fatalf("plan: prior state: %v", err)
		}
	}
	if err := config.As(&configAttrs); err != nil {
		h.t.Fatalf("plan: config: %v", err)
	}
	proposed := map[string]tftypes.Value{}
	for name, v := range configAttrs {
		if v.IsNull() && h.computed[name] && !prior.IsNull() {
			v = priorAttrs[name]
		}
		proposed[name] = v
	}
	resp, err := h.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         h.typeName,
		PriorState:       dynamicValue(h.t, prior),
		ProposedNewState: dynamicValue(h.t, tftypes.NewValue(h.typ, proposed)),
		Config:           dynamicValue(h.t, config),
	})
	if err != nil {
		h.t.Fatalf("plan: %v", err)
	}
	failOnErrors(h.t, "plan", resp.Diagnostics)
	return h.value(resp.PlannedState), resp.RequiresReplace
}

// Apply runs ApplyResourceChange and returns the new state and diagnostics.
func (h *ResourceProtocol) Apply(prior, planned, config tftypes.Value) (tftypes.Value, []*tfprotov6.Diagnostic) {
	h.t.Helper()
	resp, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     h.typeName,
		PriorState:   dynamicValue(h.t, prior),
		PlannedState: dynamicValue(h.t, planned),
		Config:       dynamicValue(h.t, config),
	})
	if err != nil {
		h.t.Fatalf("apply: %v", err)
	}
	if resp.NewState == nil {
		return tftypes.Value{}, resp.Diagnostics
	}
	return h.value(resp.NewState), resp.Diagnostics
}

// Attr returns one top-level attribute of an object value.
func Attr(t *testing.T, v tftypes.Value, name string) tftypes.Value {
	t.Helper()
	var attrs map[string]tftypes.Value
	if err := v.As(&attrs); err != nil {
		t.Fatalf("attr %s: %v", name, err)
	}
	a, ok := attrs[name]
	if !ok {
		t.Fatalf("attr %s: not found", name)
	}
	return a
}

func (h *ResourceProtocol) value(dv *tfprotov6.DynamicValue) tftypes.Value {
	h.t.Helper()
	v, err := dv.Unmarshal(h.typ)
	if err != nil {
		h.t.Fatalf("decode state: %v", err)
	}
	return v
}

func dynamicValue(t *testing.T, v tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(v.Type(), v)
	if err != nil {
		t.Fatalf("encode value: %v", err)
	}
	return &dv
}

func failOnErrors(t *testing.T, step string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", step, d.Summary, d.Detail)
		}
	}
}

type protocolProvider struct {
	data        any
	newResource func() resource.Resource
}

func (p *protocolProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}

func (p *protocolProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *protocolProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.data
}

func (p *protocolProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{p.newResource}
}

func (p *protocolProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}
