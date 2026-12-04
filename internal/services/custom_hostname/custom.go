// This file is intentionally NOT code-generated.

package custom_hostname

import (
	"reflect"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
)

// sslChanged reports whether the planned ssl object differs from state.
// Computed values the plan left unknown (certificate_authority, wildcard)
// count as unchanged, since the update does not send them.
func sslChanged(plan, state *CustomHostnameSSLModel) bool {
	if plan == nil || state == nil {
		return plan != state
	}
	p := *plan
	if p.BundleMethod.IsUnknown() {
		p.BundleMethod = state.BundleMethod
	}
	if p.CertificateAuthority.IsUnknown() {
		p.CertificateAuthority = state.CertificateAuthority
	}
	if p.Wildcard.IsUnknown() {
		p.Wildcard = state.Wildcard
	}
	return !reflect.DeepEqual(p, *state)
}

// marshalWithoutSSLChange builds a PATCH body that leaves ssl out. MHS only
// touches the certificate pack when the body has an ssl key, so an unchanged
// ssl object must not be sent: sending it uploads the custom certificate again
// and deploys a new certificate pack.
func marshalWithoutSSLChange(plan, state CustomHostnameModel) ([]byte, error) {
	plan.SSL = state.SSL
	return apijson.MarshalForPatch(plan, state)
}
