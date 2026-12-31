package zone_crawler_hints_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zone_crawler_hints"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestZoneCrawlerHintsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*zone_crawler_hints.ZoneCrawlerHintsDataSourceModel)(nil)
	schema := zone_crawler_hints.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
