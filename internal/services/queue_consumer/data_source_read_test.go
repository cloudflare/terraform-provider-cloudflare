// This file is intentionally NOT code-generated.

package queue_consumer_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/queue_consumer"
)

const consumerGetResponse = `{"result":{"consumer_id":"e5a2b4b9f8a14e0e9c1b0a7d2c3f4e5a","created_on":"2026-07-01T12:00:00.000000Z","dead_letter_queue":"","queue_name":"example-queue","script":"example-worker","settings":{"batch_size":10,"max_retries":3,"max_wait_time_ms":5000},"type":"worker"}}`

// Mirrors QueueConsumerDataSource.Read: Config.Get, decode the API response,
// State.Set.
func TestQueueConsumerDataSourceReadRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := queue_consumer.DataSourceSchema(ctx)
	if !s.Attributes["consumer_id"].IsRequired() {
		t.Error("consumer_id must be required: it is the path parameter of the GET")
	}
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not a tftypes.Object")
	}

	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	vals["account_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	vals["queue_id"] = tftypes.NewValue(tftypes.String, "023e105f4ecef8ad9ca31a8372d0c353")
	vals["consumer_id"] = tftypes.NewValue(tftypes.String, "e5a2b4b9f8a14e0e9c1b0a7d2c3f4e5a")

	config := tfsdk.Config{Schema: s, Raw: tftypes.NewValue(objType, vals)}
	var data *queue_consumer.QueueConsumerDataSourceModel
	if diags := config.Get(ctx, &data); diags.HasError() {
		t.Fatalf("Config.Get failed: %v", diags)
	}

	env := queue_consumer.QueueConsumerResultDataSourceEnvelope{Result: *data}
	if err := apijson.UnmarshalComputed([]byte(consumerGetResponse), &env); err != nil {
		t.Fatal(err)
	}
	data = &env.Result

	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, nil)}
	if diags := state.Set(ctx, &data); diags.HasError() {
		t.Fatalf("State.Set failed: %v", diags)
	}

	var got *queue_consumer.QueueConsumerDataSourceModel
	if diags := state.Get(ctx, &got); diags.HasError() {
		t.Fatalf("State.Get failed: %v", diags)
	}
	if got.QueueName.ValueString() != "example-queue" {
		t.Errorf("queue_name = %q, want example-queue", got.QueueName.ValueString())
	}
	if got.CreatedOn.IsNull() {
		t.Error("created_on is null")
	}
}
