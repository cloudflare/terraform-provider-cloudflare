package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type planServer struct {
	id       string
	onBehalf *bool
	tools    []string
}

func boolPtr(b bool) *bool { return &b }

// buildPortalValue returns a portal object with the given servers. Attributes
// that the servers do not set are null.
func buildPortalValue(t *testing.T, objType tftypes.Object, servers []planServer) tftypes.Value {
	t.Helper()

	serversType := objType.AttributeTypes["servers"].(tftypes.List)
	serverType := serversType.ElementType.(tftypes.Object)
	toolsType := serverType.AttributeTypes["updated_tools"].(tftypes.List)
	toolType := toolsType.ElementType.(tftypes.Object)
	promptsType := serverType.AttributeTypes["updated_prompts"].(tftypes.List)

	elems := make([]tftypes.Value, len(servers))
	for i, s := range servers {
		var tools []tftypes.Value
		for _, name := range s.tools {
			tools = append(tools, tftypes.NewValue(toolType, map[string]tftypes.Value{
				"name":        tftypes.NewValue(tftypes.String, name),
				"alias":       tftypes.NewValue(tftypes.String, nil),
				"description": tftypes.NewValue(tftypes.String, nil),
				"enabled":     tftypes.NewValue(tftypes.Bool, true),
			}))
		}
		toolsVal := tftypes.NewValue(toolsType, nil)
		if tools != nil {
			toolsVal = tftypes.NewValue(toolsType, tools)
		}
		var onBehalf interface{}
		if s.onBehalf != nil {
			onBehalf = *s.onBehalf
		}
		elems[i] = tftypes.NewValue(serverType, map[string]tftypes.Value{
			"server_id":        tftypes.NewValue(tftypes.String, s.id),
			"default_disabled": tftypes.NewValue(tftypes.Bool, false),
			"on_behalf":        tftypes.NewValue(tftypes.Bool, onBehalf),
			"updated_prompts":  tftypes.NewValue(promptsType, nil),
			"updated_tools":    toolsVal,
		})
	}

	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	attrs["id"] = tftypes.NewValue(tftypes.String, "portal")
	attrs["account_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	attrs["hostname"] = tftypes.NewValue(tftypes.String, "mcp.example.com")
	attrs["name"] = tftypes.NewValue(tftypes.String, "portal")
	attrs["servers"] = tftypes.NewValue(serversType, elems)

	return tftypes.NewValue(objType, attrs)
}

// plannedOnBehalf returns server_id -> planned on_behalf.
func plannedOnBehalf(t *testing.T, objType tftypes.Object, planned *tfprotov6.DynamicValue) map[string]bool {
	t.Helper()

	val, err := planned.Unmarshal(objType)
	if err != nil {
		t.Fatalf("decode planned state: %v", err)
	}
	var attrs map[string]tftypes.Value
	if err := val.As(&attrs); err != nil {
		t.Fatal(err)
	}
	var servers []tftypes.Value
	if err := attrs["servers"].As(&servers); err != nil {
		t.Fatal(err)
	}

	out := make(map[string]bool, len(servers))
	for _, s := range servers {
		var sa map[string]tftypes.Value
		if err := s.As(&sa); err != nil {
			t.Fatal(err)
		}
		var id string
		if err := sa["server_id"].As(&id); err != nil {
			t.Fatal(err)
		}
		if !sa["on_behalf"].IsKnown() || sa["on_behalf"].IsNull() {
			t.Fatalf("server %s: planned on_behalf is unknown or null", id)
		}
		var ob bool
		if err := sa["on_behalf"].As(&ob); err != nil {
			t.Fatal(err)
		}
		out[id] = ob
	}
	return out
}

// TestPlanDoesNotCarryStaleOnBehalf is a regression test for GitHub #7294.
// When servers was a set, elements were matched by whole-object equality.
// The API adds data to updated_tools, so config and state elements never
// matched. A stale on_behalf = true from prior state then landed on an
// arbitrary server in the plan. With servers as a list, the planned
// on_behalf for each server_id must come from configuration.
func TestPlanDoesNotCarryStaleOnBehalf(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	server, err := providerserver.NewProtocol6WithError(&planPerfProvider{})()
	if err != nil {
		t.Fatalf("create provider server: %v", err)
	}
	objType := ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)

	// Prior state from the issue: sentry has a stale on_behalf = true and
	// tools that belong to context7.
	prior := buildPortalValue(t, objType, []planServer{
		{id: "sentry", onBehalf: boolPtr(true), tools: []string{"resolve-library-id", "query-docs"}},
		{id: "context7", onBehalf: boolPtr(false)},
		{id: "cloudflare-obs-ro", onBehalf: boolPtr(true)},
	})

	cases := map[string]struct {
		servers []planServer
		want    map[string]bool
	}{
		"explicit false": {
			servers: []planServer{
				{id: "context7", onBehalf: boolPtr(false), tools: []string{"resolve-library-id", "query-docs"}},
				{id: "sentry", onBehalf: boolPtr(false)},
				{id: "cloudflare-obs-ro", onBehalf: boolPtr(false)},
			},
			want: map[string]bool{"context7": false, "sentry": false, "cloudflare-obs-ro": false},
		},
		"mixed": {
			servers: []planServer{
				{id: "context7", onBehalf: boolPtr(true), tools: []string{"resolve-library-id", "query-docs"}},
				{id: "sentry", onBehalf: boolPtr(false)},
				{id: "cloudflare-obs-ro", onBehalf: boolPtr(false)},
			},
			want: map[string]bool{"context7": true, "sentry": false, "cloudflare-obs-ro": false},
		},
		// on_behalf defaults to true in the API schema. Unset values must use
		// that default for every server, not whatever prior state held.
		"unset uses schema default": {
			servers: []planServer{
				{id: "context7", tools: []string{"resolve-library-id", "query-docs"}},
				{id: "sentry"},
				{id: "cloudflare-obs-ro"},
			},
			want: map[string]bool{"context7": true, "sentry": true, "cloudflare-obs-ro": true},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			config := buildPortalValue(t, objType, tc.servers)

			configDV, err := tfprotov6.NewDynamicValue(objType, config)
			if err != nil {
				t.Fatalf("encode config: %v", err)
			}
			priorDV, err := tfprotov6.NewDynamicValue(objType, prior)
			if err != nil {
				t.Fatalf("encode prior state: %v", err)
			}

			resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
				TypeName:         "cloudflare_zero_trust_access_ai_controls_mcp_portal",
				PriorState:       &priorDV,
				ProposedNewState: &configDV,
				Config:           &configDV,
			})
			if err != nil {
				t.Fatalf("PlanResourceChange: %v", err)
			}
			for _, d := range resp.Diagnostics {
				if d.Severity == tfprotov6.DiagnosticSeverityError {
					t.Fatalf("PlanResourceChange diagnostic: %s: %s", d.Summary, d.Detail)
				}
			}

			got := plannedOnBehalf(t, objType, resp.PlannedState)
			if len(got) != len(tc.want) {
				t.Fatalf("planned %d servers, want %d", len(got), len(tc.want))
			}
			for id, want := range tc.want {
				if ob, ok := got[id]; !ok {
					t.Errorf("server %s missing from plan", id)
				} else if ob != want {
					t.Errorf("server %s: planned on_behalf = %t, want %t", id, ob, want)
				}
			}
		})
	}
}
