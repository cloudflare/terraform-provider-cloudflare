// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_tunnel_cloudflared_config_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_tunnel_cloudflared_config"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestZeroTrustTunnelCloudflaredConfigDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*zero_trust_tunnel_cloudflared_config.ZeroTrustTunnelCloudflaredConfigDataSourceModel)(nil)
	schema := zero_trust_tunnel_cloudflared_config.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(model, schema)
	// match_sni_to_host is the custom alias of match_sn_ito_host (match_sni_to_host.go).
	errs.Ignore(t,
		".@ZeroTrustTunnelCloudflaredConfigDataSourceModel.config.@ZeroTrustTunnelCloudflaredConfigConfigDataSourceModel.origin_request.@ZeroTrustTunnelCloudflaredConfigConfigOriginRequestDataSourceModel.match_sni_to_host",
		".@ZeroTrustTunnelCloudflaredConfigDataSourceModel.config.@ZeroTrustTunnelCloudflaredConfigConfigDataSourceModel.ingress.[].@ZeroTrustTunnelCloudflaredConfigConfigIngressDataSourceModel.origin_request.@ZeroTrustTunnelCloudflaredConfigConfigIngressOriginRequestDataSourceModel.match_sni_to_host",
	)
	errs.Report(t)
}
