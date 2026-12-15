// This file is intentionally NOT code-generated.

package r2_bucket_event_notification

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	queueNameTestAccount = "0da42c8d2132a9ddaf714f9e7c920711"
	queueNameTestQueueID = "11297bdef57f4a4abf6c6c4cb90cfc81"
	queueNameTestConfig  = "/accounts/" + queueNameTestAccount + "/event_notifications/r2/test-bucket/configuration"
	queueNameTestGetBody = `{"success":true,"errors":[],"messages":[],"result":{"queue":"11297bde-f57f-4a4a-bf6c-6c4cb90cfc81","rules":[{"prefix":"test/","suffix":"","actions":["PutObject"],"ruleId":"r1","createdAt":"2026-07-20T16:05:32.320Z"}]}}`
)

// queueNameTestServer answers the single-queue GET and the PUT like the real
// API, and the bucket list with listStatus and listBody.
func queueNameTestServer(t *testing.T, listStatus int, listBody string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == queueNameTestConfig+"/queues/"+queueNameTestQueueID:
			fmt.Fprint(w, queueNameTestGetBody)
		case r.Method == http.MethodPut && r.URL.Path == queueNameTestConfig+"/queues/"+queueNameTestQueueID:
			fmt.Fprint(w, `{"success":true,"errors":[],"messages":[],"result":null}`)
		case r.Method == http.MethodGet && r.URL.Path == queueNameTestConfig:
			w.WriteHeader(listStatus)
			fmt.Fprint(w, listBody)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func queueNameTestModel(queueName types.String) *R2BucketEventNotificationModel {
	return &R2BucketEventNotificationModel{
		AccountID:    types.StringValue(queueNameTestAccount),
		BucketName:   types.StringValue("test-bucket"),
		QueueID:      types.StringValue(queueNameTestQueueID),
		Jurisdiction: types.StringValue("default"),
		QueueName:    queueName,
		Rules: &[]*R2BucketEventNotificationRulesModel{{
			Actions: &[]types.String{types.StringValue("PutObject")},
			Prefix:  types.StringValue("test/"),
		}},
	}
}

func queueNameTestState(t *testing.T, ctx context.Context, model *R2BucketEventNotificationModel) tfsdk.State {
	state := tfsdk.State{Schema: ResourceSchema(ctx), Raw: tftypes.NewValue(ResourceSchema(ctx).Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	return state
}

func queueNameTestResource(baseURL string) *R2BucketEventNotificationResource {
	return &R2BucketEventNotificationResource{client: cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
}

// A failed or incomplete list call must not fail the refresh. queue_name keeps
// its prior value, or stays null when there is none, and a failed call warns.
func TestReadQueueNameDegrades(t *testing.T) {
	t.Parallel()

	otherQueue := `{"success":true,"errors":[],"messages":[],"result":{"bucketName":"test-bucket","queues":[{"queueId":"22222222-2222-2222-2222-222222222222","queueName":"other","rules":[]}]}}`
	failed := `{"success":false,"errors":[{"code":10001,"message":"internal error"}],"messages":[],"result":null}`
	cases := []struct {
		name        string
		listStatus  int
		listBody    string
		prior       types.String
		want        types.String
		wantWarning bool
	}{
		{"missing queue keeps prior", http.StatusOK, otherQueue, types.StringValue("test-queue"), types.StringValue("test-queue"), false},
		{"missing queue without prior stays null", http.StatusOK, otherQueue, types.StringNull(), types.StringNull(), false},
		{"failed list keeps prior", http.StatusInternalServerError, failed, types.StringValue("test-queue"), types.StringValue("test-queue"), true},
		{"failed list without prior stays null", http.StatusInternalServerError, failed, types.StringNull(), types.StringNull(), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server := queueNameTestServer(t, tc.listStatus, tc.listBody)
			defer server.Close()
			ctx := context.Background()
			r := queueNameTestResource(server.URL)

			state := queueNameTestState(t, ctx, queueNameTestModel(tc.prior))
			resp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read failed: %v", resp.Diagnostics)
			}
			if got := resp.Diagnostics.WarningsCount() > 0; got != tc.wantWarning {
				t.Fatalf("warning = %v, want %v: %v", got, tc.wantWarning, resp.Diagnostics)
			}
			var got R2BucketEventNotificationModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatalf("decode state: %v", diags)
			}
			if !got.QueueName.Equal(tc.want) {
				t.Fatalf("queue_name = %v, want %v", got.QueueName, tc.want)
			}
		})
	}
}

// After Create the plan's unknown queue_name must end up known (null) when
// the list call fails, or Terraform rejects the apply.
func TestCreateQueueNameListFailureWarns(t *testing.T) {
	t.Parallel()

	server := queueNameTestServer(t, http.StatusInternalServerError, `{"success":false,"errors":[{"code":10001,"message":"internal error"}],"messages":[],"result":null}`)
	defer server.Close()
	ctx := context.Background()
	r := queueNameTestResource(server.URL)

	plan := queueNameTestState(t, ctx, queueNameTestModel(types.StringUnknown()))
	resp := resource.CreateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: plan.Schema, Raw: plan.Raw}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("create failed: %v", resp.Diagnostics)
	}
	if resp.Diagnostics.WarningsCount() == 0 {
		t.Fatalf("want a warning for the failed list call")
	}
	var got R2BucketEventNotificationModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if !got.QueueName.IsNull() {
		t.Fatalf("queue_name = %v, want null", got.QueueName)
	}
}
