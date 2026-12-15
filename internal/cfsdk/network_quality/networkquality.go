// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package network_quality

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
)

// NetworkQualityService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewNetworkQualityService] method instead.
type NetworkQualityService struct {
	Options  []option.RequestOption
	Settings *SettingService
	Tokens   *TokenService
}

// NewNetworkQualityService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewNetworkQualityService(opts ...option.RequestOption) (r *NetworkQualityService) {
	r = &NetworkQualityService{}
	r.Options = opts
	r.Settings = NewSettingService(opts...)
	r.Tokens = NewTokenService(opts...)
	return
}
