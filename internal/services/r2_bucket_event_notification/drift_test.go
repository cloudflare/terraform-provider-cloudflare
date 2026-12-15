// This file is intentionally NOT code-generated.

package r2_bucket_event_notification_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/r2_bucket_event_notification"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

type eventNotificationTestProvider struct{ baseURL string }

func (p *eventNotificationTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudflare"
}
func (p *eventNotificationTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}
func (p *eventNotificationTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = cloudflare.NewClient(option.WithBaseURL(p.baseURL), option.WithAPIToken("test-token"), option.WithMaxRetries(0))
}
func (p *eventNotificationTestProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{r2_bucket_event_notification.NewResource}
}
func (p *eventNotificationTestProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

const (
	testAccountID   = "0da42c8d2132a9ddaf714f9e7c920711"
	testBucket      = "test-bucket"
	testQueueID     = "11297bdef57f4a4abf6c6c4cb90cfc81"
	testQueueUUID   = "11297bde-f57f-4a4a-bf6c-6c4cb90cfc81"
	testQueueName   = "test-queue"
	configPath      = "/accounts/" + testAccountID + "/event_notifications/r2/" + testBucket + "/configuration"
	queueConfigPath = configPath + "/queues/" + testQueueID
)

// fakeEventNotificationAPI mirrors edgeworker-config-service. PUT and DELETE
// return a null result. The single-queue GET renders r2client.EventNotificationConfig:
// the queue UUID under "queue", no queue name, and every rule's prefix and suffix
// even when empty. Only the bucket list carries queueId and queueName.
func fakeEventNotificationAPI(t *testing.T) *httptest.Server {
	var mu sync.Mutex
	var rules []map[string]any
	created := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		respond := func(result any) {
			if err := json.NewEncoder(w).Encode(map[string]any{"result": result, "success": true, "errors": []any{}, "messages": []any{}}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		}
		notFound := func() {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"result":null,"success":false,"errors":[{"code":11015,"message":"workers.api.error.no_configs_found_for_bucket"}],"messages":[]}`)
		}
		switch {
		case r.Method == http.MethodPut && r.URL.Path == queueConfigPath:
			var body struct {
				Rules []struct {
					Prefix      string   `json:"prefix"`
					Suffix      string   `json:"suffix"`
					Actions     []string `json:"actions"`
					Description string   `json:"description"`
				} `json:"rules"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for _, in := range body.Rules {
				created++
				rule := map[string]any{
					"prefix":    in.Prefix,
					"suffix":    in.Suffix,
					"actions":   in.Actions,
					"ruleId":    fmt.Sprintf("00d1b3d8-2b8a-468e-bd16-50ae4562%04d", created),
					"createdAt": "2026-07-20T16:05:32.320Z",
				}
				if in.Description != "" {
					rule["description"] = in.Description
				}
				rules = append(rules, rule)
			}
			respond(nil)
		case r.Method == http.MethodGet && r.URL.Path == queueConfigPath:
			if len(rules) == 0 {
				notFound()
				return
			}
			respond(map[string]any{"queue": testQueueUUID, "rules": rules})
		case r.Method == http.MethodGet && r.URL.Path == configPath:
			if len(rules) == 0 {
				notFound()
				return
			}
			respond(map[string]any{
				"bucketName": testBucket,
				"queues":     []any{map[string]any{"queueId": testQueueUUID, "queueName": testQueueName, "rules": rules}},
			})
		case r.Method == http.MethodDelete && r.URL.Path == queueConfigPath:
			rules = nil
			respond(nil)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func eventNotificationConfig(rule string) string {
	return fmt.Sprintf(`
resource "cloudflare_r2_bucket_event_notification" "test" {
  account_id  = %q
  bucket_name = %q
  queue_id    = %q
  rules = [%s]
}
`, testAccountID, testBucket, testQueueID, rule)
}

// The API returns "" for an omitted prefix or suffix and no queue name, so
// every refresh used to diff the rules and plan queue_name as unknown (#7263).
func TestR2BucketEventNotificationNoDriftAfterApply(t *testing.T) {
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("Terraform CLI is required for the local protocol regression test")
	}
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "cloudflare")

	server := fakeEventNotificationAPI(t)
	defer server.Close()

	const address = "cloudflare_r2_bucket_event_notification.test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"cloudflare": providerserver.NewProtocol6WithError(&eventNotificationTestProvider{baseURL: server.URL}),
		},
		Steps: []resource.TestStep{
			{
				Config: eventNotificationConfig(`{
    actions     = ["PutObject"]
    prefix      = "test/"
    description = "test notification"
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "queue_name", testQueueName),
					resource.TestCheckResourceAttr(address, "rules.0.prefix", "test/"),
					resource.TestCheckNoResourceAttr(address, "rules.0.suffix"),
				),
			},
			{
				Config: eventNotificationConfig(`{
    actions     = ["PutObject"]
    prefix      = "test/"
    description = "test notification"
  }`),
				PlanOnly: true,
			},
			{
				Config: eventNotificationConfig(`{
    actions = ["PutObject", "DeleteObject"]
    suffix  = ".jpg"
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "queue_name", testQueueName),
					resource.TestCheckNoResourceAttr(address, "rules.0.prefix"),
					resource.TestCheckNoResourceAttr(address, "rules.0.description"),
					resource.TestCheckResourceAttr(address, "rules.0.suffix", ".jpg"),
				),
			},
			{
				// An explicit empty string is kept as configured.
				Config: eventNotificationConfig(`{
    actions = ["PutObject"]
    prefix  = ""
  }`),
				Check: resource.TestCheckResourceAttr(address, "rules.0.prefix", ""),
			},
		},
	})
}
