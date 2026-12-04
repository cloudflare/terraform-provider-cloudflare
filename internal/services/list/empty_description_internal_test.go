package list

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The Lists API leaves an empty description out of its responses (List in
// segmentsapi api/listsv4/serialize.go), and so does protoAPI. A config that
// sets description = "" must plan clean after the apply and a refresh, while a
// description changed outside Terraform still shows as drift (GitHub #7502).
func TestListResourceProtocolEmptyDescription(t *testing.T) {
	ctx := context.Background()

	t.Run("plans clean", func(t *testing.T) {
		h := newProtoHarness(t, ctx)
		config := h.config("", h.noItems())
		applied := h.create(ctx, config)
		protoAssertDescription(t, "applied", applied, "")

		refreshed := h.read(ctx, applied)
		protoAssertDescription(t, "refreshed", refreshed, "")
		protoAssertEqual(t, "follow-up plan", h.value(h.plan(ctx, refreshed, config).PlannedState), refreshed)
	})

	t.Run("description set outside Terraform", func(t *testing.T) {
		h := newProtoHarness(t, ctx)
		config := h.config("", h.noItems())
		applied := h.create(ctx, config)

		h.api.setDescription("set outside Terraform")
		refreshed := h.read(ctx, applied)
		protoAssertDescription(t, "refreshed", refreshed, "set outside Terraform")

		planned := h.value(h.plan(ctx, refreshed, config).PlannedState)
		protoAssertDescription(t, "planned", planned, "")
		updated := h.apply(ctx, refreshed, planned, config)
		if stored := h.api.storedDescription(); stored != "" {
			t.Errorf("stored description = %q, want empty", stored)
		}

		refreshed = h.read(ctx, updated)
		protoAssertDescription(t, "refreshed after update", refreshed, "")
		protoAssertEqual(t, "follow-up plan", h.value(h.plan(ctx, refreshed, config).PlannedState), refreshed)
	})

	t.Run("unset description stays null", func(t *testing.T) {
		h := newProtoHarness(t, ctx)
		config := h.config("", h.noItems())
		config = protoWithDescription(h, config, tftypes.NewValue(tftypes.String, nil))
		refreshed := h.read(ctx, h.create(ctx, config))
		if d := protoAttrs(t, refreshed)["description"]; !d.IsNull() {
			t.Errorf("refreshed description = %s, want null", d)
		}
		protoAssertEqual(t, "follow-up plan", h.value(h.plan(ctx, refreshed, config).PlannedState), refreshed)
	})
}

func (api *protoAPI) setDescription(description string) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.description = description
}

func (api *protoAPI) storedDescription() string {
	api.mu.Lock()
	defer api.mu.Unlock()
	return api.description
}

func (h *protoHarness) noItems() tftypes.Value {
	return tftypes.NewValue(h.obj.AttributeTypes["items"], nil)
}

// create plans and applies config with no prior state.
func (h *protoHarness) create(ctx context.Context, config tftypes.Value) tftypes.Value {
	h.t.Helper()
	none := tftypes.NewValue(h.obj, nil)
	h.validate(ctx, config)
	planned := h.value(h.plan(ctx, none, config).PlannedState)
	return h.apply(ctx, none, planned, config)
}

func protoWithDescription(h *protoHarness, v tftypes.Value, description tftypes.Value) tftypes.Value {
	attrs := protoAttrs(h.t, v)
	attrs["description"] = description
	return tftypes.NewValue(h.obj, attrs)
}

func protoAssertDescription(t testing.TB, what string, v tftypes.Value, want string) {
	t.Helper()
	protoAssertEqual(t, what+" description", protoAttrs(t, v)["description"], tftypes.NewValue(tftypes.String, want))
}
