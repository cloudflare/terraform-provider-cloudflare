// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package radar

import (
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
)

// ZeroWireService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZeroWireService] method instead.
type ZeroWireService struct {
	Options   []option.RequestOption
	Briefings *ZeroWireBriefingService
}

// NewZeroWireService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewZeroWireService(opts ...option.RequestOption) (r *ZeroWireService) {
	r = &ZeroWireService{}
	r.Options = opts
	r.Briefings = NewZeroWireBriefingService(opts...)
	return
}
