// This file is intentionally NOT code-generated.

package custom_hostname

import (
	"reflect"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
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

// marshalForPatch builds a PATCH body where custom_metadata is always sent as
// the full desired map when changed. Cloudflare's PATCH
// /zones/{zone_id}/custom_hostnames/{id} endpoint replaces custom_metadata
// wholesale rather than RFC 7396 merge-patching it, so sending only a null
// tombstone for a removed key wipes all remaining keys and loops forever.
func marshalForPatch(plan, state CustomHostnameModel) ([]byte, error) {
	if plan.CustomMetadata != nil && !reflect.DeepEqual(plan.CustomMetadata, state.CustomMetadata) {
		state.CustomMetadata = nil
	}
	return apijson.MarshalForPatch(plan, state)
}

// marshalWithoutSSLChange builds a PATCH body that leaves ssl out. MHS only
// touches the certificate pack when the body has an ssl key, so an unchanged
// ssl object must not be sent: sending it uploads the custom certificate again
// and deploys a new certificate pack.
func marshalWithoutSSLChange(plan, state CustomHostnameModel) ([]byte, error) {
	plan.SSL = state.SSL
	return marshalForPatch(plan, state)
}

// importSSLType sets ssl.type from a GET response on import. ssl.type is
// no_refresh so refresh keeps the configured value when MHS omits it for an
// uploaded certificate, but import has no configured value to keep.
func importSSLType(body []byte, data *CustomHostnameModel) {
	if data.SSL == nil {
		return
	}
	if t := gjson.GetBytes(body, "result.ssl.type"); t.Type == gjson.String {
		data.SSL.Type = types.StringValue(t.String())
	}
}
