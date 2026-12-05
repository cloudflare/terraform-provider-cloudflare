package zero_trust_dns_location_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_dns_location"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// These tests run the resource through the framework's PlanResourceChange,
// so schema defaults and unknown marking behave as in Terraform. Apply and
// Read repeat what resource.go does with a canned API response.

type locationTestProvider struct{}

func (p *locationTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}

func (p *locationTestProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {
}

func (p *locationTestProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (p *locationTestProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{zero_trust_dns_location.NewResource}
}

func (p *locationTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

type locationHarness struct {
	t        *testing.T
	ctx      context.Context
	schema   schema.Schema
	rootType tftypes.Object
	server   tfprotov6.ProviderServer
}

func newLocationHarness(t *testing.T) *locationHarness {
	ctx := context.Background()
	s := zero_trust_dns_location.ResourceSchema(ctx)
	server, err := providerserver.NewProtocol6WithError(&locationTestProvider{})()
	if err != nil {
		t.Fatal(err)
	}
	return &locationHarness{t: t, ctx: ctx, schema: s, rootType: objectType(t, s.Type().TerraformType(ctx)), server: server}
}

// objectType fails the test unless typ is an object type.
func objectType(t *testing.T, typ tftypes.Type) tftypes.Object {
	t.Helper()
	obj, ok := typ.(tftypes.Object)
	if !ok {
		t.Fatalf("type %s is not an object", typ)
	}
	return obj
}

// objectValue builds a value of typ with every attribute null except the
// ones in attrs.
func objectValue(typ tftypes.Object, attrs map[string]tftypes.Value) tftypes.Value {
	vals := make(map[string]tftypes.Value, len(typ.AttributeTypes))
	for name, attrType := range typ.AttributeTypes {
		if v, ok := attrs[name]; ok {
			vals[name] = v
			continue
		}
		vals[name] = tftypes.NewValue(attrType, nil)
	}
	return tftypes.NewValue(typ, vals)
}

func (h *locationHarness) config(maxTTL *tftypes.Value) tftypes.Value {
	endpointsType := objectType(h.t, h.rootType.AttributeTypes["endpoints"])
	endpoint := func(name string, enabled bool) tftypes.Value {
		return objectValue(objectType(h.t, endpointsType.AttributeTypes[name]), map[string]tftypes.Value{
			"enabled": tftypes.NewValue(tftypes.Bool, enabled),
		})
	}
	attrs := map[string]tftypes.Value{
		"account_id": tftypes.NewValue(tftypes.String, "f037e56e89293a057740de681ac9abbe"),
		"name":       tftypes.NewValue(tftypes.String, "tf-acc-test"),
		"endpoints": objectValue(endpointsType, map[string]tftypes.Value{
			"doh":  endpoint("doh", false),
			"dot":  endpoint("dot", true),
			"ipv4": endpoint("ipv4", false),
			"ipv6": endpoint("ipv6", false),
		}),
	}
	if maxTTL != nil {
		attrs["max_ttl"] = *maxTTL
	}
	return objectValue(h.rootType, attrs)
}

func (h *locationHarness) maxTTL(mode string, ttlSecs any) tftypes.Value {
	return objectValue(objectType(h.t, h.rootType.AttributeTypes["max_ttl"]), map[string]tftypes.Value{
		"mode":     tftypes.NewValue(tftypes.String, mode),
		"ttl_secs": tftypes.NewValue(tftypes.Number, ttlSecs),
	})
}

// proposedNew is a reduced objchange.ProposedNew from Terraform core: a
// computed attribute that is null in config takes its prior value.
func proposedNew(t *testing.T, attrs map[string]schema.Attribute, typ tftypes.Object, prior, config tftypes.Value) tftypes.Value {
	if prior.IsNull() || config.IsNull() {
		return config
	}
	var p, c map[string]tftypes.Value
	_ = prior.As(&p)
	_ = config.As(&c)
	out := make(map[string]tftypes.Value, len(c))
	for name, cv := range c {
		a := attrs[name]
		switch {
		case a.IsComputed() && cv.IsNull():
			out[name] = p[name]
		case !cv.IsNull():
			if nested, ok := a.(schema.SingleNestedAttribute); ok {
				out[name] = proposedNew(t, nested.Attributes, objectType(t, typ.AttributeTypes[name]), p[name], cv)
				continue
			}
			out[name] = cv
		default:
			out[name] = cv
		}
	}
	return tftypes.NewValue(typ, out)
}

func (h *locationHarness) plan(prior, config tftypes.Value) tftypes.Value {
	h.t.Helper()
	dv := func(v tftypes.Value) *tfprotov6.DynamicValue {
		d, err := tfprotov6.NewDynamicValue(h.rootType, v)
		if err != nil {
			h.t.Fatal(err)
		}
		return &d
	}
	resp, err := h.server.PlanResourceChange(h.ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "cloudflare_zero_trust_dns_location",
		PriorState:       dv(prior),
		ProposedNewState: dv(proposedNew(h.t, h.schema.Attributes, h.rootType, prior, config)),
		Config:           dv(config),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			h.t.Fatalf("PlanResourceChange: %s: %s", d.Summary, d.Detail)
		}
	}
	planned, err := resp.PlannedState.Unmarshal(h.rootType)
	if err != nil {
		h.t.Fatal(err)
	}
	return planned
}

func (h *locationHarness) setState(data *zero_trust_dns_location.ZeroTrustDNSLocationModel) tftypes.Value {
	h.t.Helper()
	state := tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.rootType, nil)}
	if diags := state.Set(h.ctx, &data); diags.HasError() {
		h.t.Fatalf("state.Set: %v", diags)
	}
	return state.Raw
}

func (h *locationHarness) getModel(raw tftypes.Value) *zero_trust_dns_location.ZeroTrustDNSLocationModel {
	h.t.Helper()
	var data *zero_trust_dns_location.ZeroTrustDNSLocationModel
	if diags := (tfsdk.Plan{Schema: h.schema, Raw: raw}).Get(h.ctx, &data); diags.HasError() {
		h.t.Fatalf("plan.Get: %v", diags)
	}
	return data
}

// apply runs Create (prior null) or Update and returns the request body and
// the new state.
func (h *locationHarness) apply(planned, prior tftypes.Value, apiResp string) (string, tftypes.Value) {
	h.t.Helper()
	data := h.getModel(planned)
	var body []byte
	var err error
	if prior.IsNull() {
		body, err = data.MarshalJSON()
	} else {
		body, err = data.MarshalJSONForUpdate(*h.getModel(prior))
	}
	if err != nil {
		h.t.Fatalf("marshal: %v", err)
	}
	env := zero_trust_dns_location.ZeroTrustDNSLocationResultEnvelope{Result: *data}
	if err := apijson.UnmarshalComputed([]byte(apiResp), &env); err != nil {
		h.t.Fatalf("UnmarshalComputed: %v", err)
	}
	state := h.setState(&env.Result)
	if !state.IsFullyKnown() {
		h.t.Errorf("state has unknown values after apply: %s", state)
	}
	h.assertConsistent(planned, state)
	return string(body), state
}

func (h *locationHarness) read(state tftypes.Value, apiResp string) tftypes.Value {
	h.t.Helper()
	data := h.getModel(state)
	env := zero_trust_dns_location.ZeroTrustDNSLocationResultEnvelope{Result: *data}
	if err := apijson.Unmarshal([]byte(apiResp), &env); err != nil {
		h.t.Fatalf("Unmarshal: %v", err)
	}
	return h.setState(&env.Result)
}

// assertConsistent is Terraform's check after apply: every known planned
// value must equal the new state.
func (h *locationHarness) assertConsistent(planned, state tftypes.Value) {
	h.t.Helper()
	filled, err := tftypes.Transform(planned, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() {
			return v, nil
		}
		sv, _, err := tftypes.WalkAttributePath(state, p)
		if err != nil {
			return v, err
		}
		stateValue, ok := sv.(tftypes.Value)
		if !ok {
			return v, fmt.Errorf("state at %s is %T, want tftypes.Value", p, sv)
		}
		return stateValue, nil
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.assertEqual("inconsistent result after apply", filled, state)
}

func (h *locationHarness) assertEqual(what string, want, got tftypes.Value) {
	h.t.Helper()
	diffs, err := want.Diff(got)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, d := range diffs {
		if len(d.Path.Steps()) == 0 {
			continue
		}
		h.t.Errorf("%s: %s: want %s, got %s", what, d.Path, d.Value1, d.Value2)
	}
}

// apiLocation is what the Gateway API returns: networks is always a list,
// max_ttl is always an object, dns64_enabled is always present, and
// endpoints omit unset networks.
func apiLocation(maxTTL string) string {
	return fmt.Sprintf(`{"result":{"id":"ed35569b41ce4d1facfe683550f54086","name":"tf-acc-test","client_default":false,"dns64_enabled":false,"ecs_support":false,"dns_destination_ips_id":"0e4a32c6-6fb8-4858-9296-98f51631e8e6","dns_destination_ipv6_block_id":null,"doh_subdomain":"oli3n9zkz5","ip":"2a06:98c1:54::c2","ipv4_destination":"172.64.36.1","ipv4_destination_backup":"172.64.36.2","endpoints":{"doh":{"enabled":false,"require_token":false},"dot":{"enabled":true},"ipv4":{"enabled":false},"ipv6":{"enabled":false}},"max_ttl":%s,"networks":[],"created_at":"2026-11-04T00:00:00Z","updated_at":"2026-11-04T00:00:00Z"}}`, maxTTL)
}

// GitHub issue #7400: a location that sets endpoints but not networks or
// max_ttl must create, refresh and plan again with no diff.
func TestZeroTrustDNSLocationLifecycleWithoutNetworksOrMaxTTL(t *testing.T) {
	h := newLocationHarness(t)
	null := tftypes.NewValue(h.rootType, nil)
	config := h.config(nil)
	resp := apiLocation(`{"mode":"inherit"}`)

	planned := h.plan(null, config)
	body, created := h.apply(planned, null, resp)
	want := `{"client_default":false,"dns64_enabled":false,"ecs_support":false,"endpoints":{"doh":{"enabled":false},"dot":{"enabled":true},"ipv4":{"enabled":false},"ipv6":{"enabled":false}},"max_ttl":{"mode":"inherit"},"name":"tf-acc-test","networks":[]}`
	if body != want {
		t.Errorf("create body:\n got: %s\nwant: %s", body, want)
	}

	refreshed := h.read(created, resp)
	h.assertEqual("refresh changed state", created, refreshed)
	h.assertEqual("plan after refresh is not empty", refreshed, h.plan(refreshed, config))
}

// Removing max_ttl from config resets it to inherit, as the API does when
// max_ttl is omitted on update.
func TestZeroTrustDNSLocationRemovingMaxTTLResetsToInherit(t *testing.T) {
	h := newLocationHarness(t)
	null := tftypes.NewValue(h.rootType, nil)
	override := h.maxTTL("override", 300)
	overrideResp := apiLocation(`{"mode":"override","ttl_secs":300}`)
	inheritResp := apiLocation(`{"mode":"inherit"}`)

	_, created := h.apply(h.plan(null, h.config(&override)), null, overrideResp)
	state := h.read(created, overrideResp)
	h.assertEqual("plan after refresh is not empty", state, h.plan(state, h.config(&override)))

	config := h.config(nil)
	planned := h.plan(state, config)
	gotMaxTTL, _, err := tftypes.WalkAttributePath(planned, tftypes.NewAttributePath().WithAttributeName("max_ttl"))
	if err != nil {
		t.Fatal(err)
	}
	plannedMaxTTL, ok := gotMaxTTL.(tftypes.Value)
	if !ok {
		t.Fatalf("planned max_ttl is %T, want tftypes.Value", gotMaxTTL)
	}
	h.assertEqual("planned max_ttl", h.maxTTL("inherit", nil), plannedMaxTTL)

	body, updated := h.apply(planned, state, inheritResp)
	var sent struct {
		MaxTTL map[string]any `json:"max_ttl"`
	}
	if err := json.Unmarshal([]byte(body), &sent); err != nil {
		t.Fatal(err)
	}
	if sent.MaxTTL["mode"] != "inherit" || sent.MaxTTL["ttl_secs"] != nil {
		t.Errorf("update body does not reset max_ttl to inherit: %s", body)
	}
	refreshed := h.read(updated, inheritResp)
	h.assertEqual("refresh changed state", updated, refreshed)
	h.assertEqual("plan after refresh is not empty", refreshed, h.plan(refreshed, config))
}
