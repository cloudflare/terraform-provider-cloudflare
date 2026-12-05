package zero_trust_tunnel_warp_connector

import (
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// warpConnectorMetadataHA is a minimal struct used to extract the ha field from
// the opaque metadata JSON object returned by the Cloudflare API.
type warpConnectorMetadataHA struct {
	HA *bool `json:"ha"`
}

// normalizeWARPConnectorHA populates data.Ha from data.Metadata.
//
// The Cloudflare WARP Connector API accepts ha on Create but never returns it
// as a top-level field in Create/Get/Update responses. Instead, ha is embedded
// in the opaque metadata object (e.g. {"ha": true}). The model tag
// `no_refresh` prevents the JSON decoder from trying to read a nonexistent
// top-level ha, so the decoded data.Ha is whatever the state held: null after
// Import, and the last known value on Read.
//
// This function reads metadata.ha and writes it to data.Ha:
//   - If metadata carries a boolean "ha", data.Ha is set to it, even when
//     data.Ha already holds a value. This is how a refresh notices an HA
//     mode that changed outside Terraform.
//   - If metadata is absent, null, unknown, or unparseable, data.Ha is left
//     unchanged, except that an unknown ha (a create that left ha out)
//     becomes false, the API's default.
//   - If metadata is valid JSON without a boolean "ha", a known data.Ha is
//     kept: the Create response answers with an empty metadata object, so a
//     missing key says nothing about the connector. A null or unknown data.Ha
//     is set to false (the default for non-HA connectors).
//
// Create, Read and ImportState all call it. On Create the planned ha stays,
// since the POST response's metadata has no ha key. If a POST response ever
// reported a different ha, Terraform would stop with an inconsistent-result
// error instead of recording an ha that the API contradicts.
func normalizeWARPConnectorHA(data *ZeroTrustTunnelWARPConnectorModel) {
	if data == nil {
		return
	}

	// Metadata absent or not yet known — cannot determine HA status.
	if data.Metadata.IsNull() || data.Metadata.IsUnknown() {
		unknownHAIsFalse(data)
		return
	}

	var meta warpConnectorMetadataHA
	if err := json.Unmarshal([]byte(data.Metadata.ValueString()), &meta); err != nil {
		// Unparseable metadata: keep a known ha, and set an unknown ha to false.
		unknownHAIsFalse(data)
		return
	}

	if meta.HA != nil {
		data.Ha = types.BoolValue(*meta.HA)
		return
	}

	// Metadata present but ha key absent: keep a known ha, and otherwise
	// assume a non-HA connector (default false).
	if data.Ha.IsNull() || data.Ha.IsUnknown() {
		data.Ha = types.BoolValue(false)
	}
}

func unknownHAIsFalse(data *ZeroTrustTunnelWARPConnectorModel) {
	if data.Ha.IsUnknown() {
		data.Ha = types.BoolValue(false)
	}
}
