package queue_consumer

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestFillDataSourceScriptName(t *testing.T) {
	// Worker consumer: the API returns "script".
	data := &QueueConsumerDataSourceModel{ScriptName: types.StringNull()}
	fillDataSourceScriptName([]byte(`{"result":{"type":"worker","script":"example-worker"}}`), data)
	if got := data.ScriptName.ValueString(); got != "example-worker" {
		t.Fatalf("worker: script_name = %q, want example-worker", got)
	}

	// A decoded script_name is kept.
	data = &QueueConsumerDataSourceModel{ScriptName: types.StringValue("from-script-name")}
	fillDataSourceScriptName([]byte(`{"result":{"script":"other"}}`), data)
	if got := data.ScriptName.ValueString(); got != "from-script-name" {
		t.Fatalf("decoded: script_name = %q, want from-script-name", got)
	}

	// http_pull consumer: no script, script_name stays null.
	data = &QueueConsumerDataSourceModel{ScriptName: types.StringNull()}
	fillDataSourceScriptName([]byte(`{"result":{"type":"http_pull"}}`), data)
	if !data.ScriptName.IsNull() {
		t.Fatalf("http_pull: script_name = %v, want null", data.ScriptName)
	}

	// nil model: no panic.
	fillDataSourceScriptName([]byte(`{"result":{"script":"x"}}`), nil)
}

func TestScriptsFromListPage(t *testing.T) {
	got := scriptsFromListPage([]byte(`{"result":[{"type":"worker","script":"a"},{"type":"http_pull"},{"type":"worker","script":"c"}]}`))
	want := []string{"a", "", "c"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("scripts[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if got := scriptsFromListPage([]byte(`{"result":[]}`)); len(got) != 0 {
		t.Fatalf("empty page: got %v", got)
	}
}

func TestFillListScriptNames(t *testing.T) {
	ctx := context.Background()
	item := func(script types.String, typ string) QueueConsumersResultDataSourceModel {
		return QueueConsumersResultDataSourceModel{
			ConsumerID:      types.StringValue("id-" + typ),
			CreatedOn:       timetypes.NewRFC3339Null(),
			DeadLetterQueue: types.StringNull(),
			QueueName:       types.StringValue("q"),
			ScriptName:      script,
			Settings:        customfield.NullObject[QueueConsumersSettingsDataSourceModel](ctx),
			Type:            types.StringValue(typ),
		}
	}
	list, d := customfield.NewObjectList(ctx, []QueueConsumersResultDataSourceModel{
		item(types.StringNull(), "worker"),
		item(types.StringNull(), "http_pull"),
		item(types.StringValue("kept"), "worker"),
	})
	if d.HasError() {
		t.Fatal(d)
	}

	got, d := fillListScriptNames(ctx, list, []string{"a", "", "ignored"})
	if d.HasError() {
		t.Fatal(d)
	}
	items, d := got.AsStructSliceT(ctx)
	if d.HasError() {
		t.Fatal(d)
	}
	if v := items[0].ScriptName.ValueString(); v != "a" {
		t.Fatalf("worker: script_name = %q, want a", v)
	}
	if !items[1].ScriptName.IsNull() {
		t.Fatalf("http_pull: script_name = %v, want null", items[1].ScriptName)
	}
	if v := items[2].ScriptName.ValueString(); v != "kept" {
		t.Fatalf("decoded: script_name = %q, want kept", v)
	}

	// Misaligned input leaves the list unchanged.
	same, d := fillListScriptNames(ctx, list, []string{"a"})
	if d.HasError() || !same.Equal(list) {
		t.Fatalf("misaligned: want list unchanged (diags %v)", d)
	}
}
