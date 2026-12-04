package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// planPerfProvider is a minimal provider that only registers the MCP portal
// resource, so PlanResourceChange can be driven directly over the protocol
// without network access or provider configuration.
type planPerfProvider struct{}

func (p *planPerfProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}

func (p *planPerfProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {
}

func (p *planPerfProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (p *planPerfProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewResource}
}

func (p *planPerfProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// buildPortalConfig returns a resource config with a single server carrying
// numTools updated_tools entries. It works for both List and Set shapes of
// servers so it can be used to compare the two.
func buildPortalConfig(t *testing.T, objType tftypes.Object, numTools int) tftypes.Value {
	t.Helper()

	serversType := objType.AttributeTypes["servers"]
	var serverType tftypes.Object
	switch st := serversType.(type) {
	case tftypes.List:
		serverType = st.ElementType.(tftypes.Object)
	case tftypes.Set:
		serverType = st.ElementType.(tftypes.Object)
	default:
		t.Fatalf("unexpected servers type %T", serversType)
	}

	toolsType := serverType.AttributeTypes["updated_tools"].(tftypes.List)
	toolType := toolsType.ElementType.(tftypes.Object)
	promptsType := serverType.AttributeTypes["updated_prompts"].(tftypes.List)

	tools := make([]tftypes.Value, numTools)
	for i := range tools {
		tools[i] = tftypes.NewValue(toolType, map[string]tftypes.Value{
			"name":        tftypes.NewValue(tftypes.String, fmt.Sprintf("get_tool_%05d", i)),
			"alias":       tftypes.NewValue(tftypes.String, nil),
			"description": tftypes.NewValue(tftypes.String, nil),
			"enabled":     tftypes.NewValue(tftypes.Bool, true),
		})
	}

	server := tftypes.NewValue(serverType, map[string]tftypes.Value{
		"server_id":        tftypes.NewValue(tftypes.String, "cloudflare-api"),
		"default_disabled": tftypes.NewValue(tftypes.Bool, nil),
		"on_behalf":        tftypes.NewValue(tftypes.Bool, nil),
		"updated_prompts":  tftypes.NewValue(promptsType, nil),
		"updated_tools":    tftypes.NewValue(toolsType, tools),
	})

	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	attrs["id"] = tftypes.NewValue(tftypes.String, "portal")
	attrs["account_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	attrs["hostname"] = tftypes.NewValue(tftypes.String, "mcp.example.com")
	attrs["name"] = tftypes.NewValue(tftypes.String, "portal")
	attrs["servers"] = tftypes.NewValue(serversType, []tftypes.Value{server})

	return tftypes.NewValue(objType, attrs)
}

// TestMcpPortalPlanScalesLinearlyWithUpdatedTools guards against the O(N^2)
// plan regression seen when servers was a SetNestedAttribute: plan time and
// allocations grew quadratically with the number of updated_tools in a server
// (2,000 tools took minutes and tens of GiB). With servers as a list the same
// plan completes in well under a second.
func TestMcpPortalPlanScalesLinearlyWithUpdatedTools(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping plan performance test in short mode")
	}

	const (
		numTools      = 2000
		maxDuration   = 15 * time.Second
		maxAllocBytes = 2 << 30 // 2 GiB total allocated
	)

	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(&planPerfProvider{})()
	if err != nil {
		t.Fatalf("create provider server: %v", err)
	}

	objType := ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	config := buildPortalConfig(t, objType, numTools)

	configDV, err := tfprotov6.NewDynamicValue(objType, config)
	if err != nil {
		t.Fatalf("encode config: %v", err)
	}
	priorDV, err := tfprotov6.NewDynamicValue(objType, tftypes.NewValue(objType, nil))
	if err != nil {
		t.Fatalf("encode prior state: %v", err)
	}

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()

	resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "cloudflare_zero_trust_access_ai_controls_mcp_portal",
		PriorState:       &priorDV,
		ProposedNewState: &configDV,
		Config:           &configDV,
	})

	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	allocated := after.TotalAlloc - before.TotalAlloc

	if err != nil {
		t.Fatalf("PlanResourceChange: %v", err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("PlanResourceChange diagnostic: %s: %s", d.Summary, d.Detail)
		}
	}

	t.Logf("planned %d updated_tools in %s, %d MiB allocated", numTools, elapsed, allocated>>20)

	if elapsed > maxDuration {
		t.Errorf("plan took %s, want <= %s (possible O(N^2) regression)", elapsed, maxDuration)
	}
	if allocated > maxAllocBytes {
		t.Errorf("plan allocated %d MiB, want <= %d MiB (possible O(N^2) regression)", allocated>>20, maxAllocBytes>>20)
	}
}
