// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_tunnel_cloudflared_config_test

import (
	"context"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_tunnel_cloudflared_config"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/test_helpers"
)

func TestZeroTrustTunnelCloudflaredConfigModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*zero_trust_tunnel_cloudflared_config.ZeroTrustTunnelCloudflaredConfigModel)(nil)
	schema := zero_trust_tunnel_cloudflared_config.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
	// match_sni_to_host is the custom alias of match_sn_ito_host (match_sni_to_host.go).
	errs.Ignore(t,
		".@ZeroTrustTunnelCloudflaredConfigModel.config.@ZeroTrustTunnelCloudflaredConfigConfigModel.ingress.[].@ZeroTrustTunnelCloudflaredConfigConfigIngressModel.origin_request.@ZeroTrustTunnelCloudflaredConfigConfigIngressOriginRequestModel.match_sni_to_host",
		".@ZeroTrustTunnelCloudflaredConfigModel.config.@ZeroTrustTunnelCloudflaredConfigConfigModel.origin_request.@ZeroTrustTunnelCloudflaredConfigConfigOriginRequestModel.match_sni_to_host",
	)
	errs.Report(t)
}
