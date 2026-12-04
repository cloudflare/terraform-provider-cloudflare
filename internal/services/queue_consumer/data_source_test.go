package queue_consumer_test

import (
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// The API returns a worker consumer's script as "script"; both data sources
// must expose it as script_name.
func TestAccCloudflareQueueConsumerDataSource_Worker(t *testing.T) {
	t.Parallel()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	rnd := utils.GenerateRandomResourceName()
	queueName := "test-queue-" + rnd
	single := "data.cloudflare_queue_consumer." + rnd
	list := "data.cloudflare_queue_consumers." + rnd

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareQueueConsumerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckCloudflareQueueConsumerWorker(rnd, accountID, queueName) +
					acctest.LoadTestCase("queueconsumer_worker_data_sources.tf", rnd, accountID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(single, tfjsonpath.New("type"), knownvalue.StringExact("worker")),
					statecheck.ExpectKnownValue(single, tfjsonpath.New("script_name"), knownvalue.StringExact("test-worker-"+rnd)),
					statecheck.ExpectKnownValue(list, tfjsonpath.New("result").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("worker")),
					statecheck.ExpectKnownValue(list, tfjsonpath.New("result").AtSliceIndex(0).AtMapKey("script_name"), knownvalue.StringExact("test-worker-"+rnd)),
				},
			},
		},
	})
}
