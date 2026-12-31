package zone_crawler_hints_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zone_crawler_hints"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestZoneCrawlerHintsModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*zone_crawler_hints.ZoneCrawlerHintsModel)(nil)
	schema := zone_crawler_hints.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
