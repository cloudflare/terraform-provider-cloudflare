package calls_turn_app

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// normalizeCallsTURNKeyID copies uid → key_id when key_id is not set.
//
// The Calls TURN API returns the resource identifier as uid in the JSON
// response body (e.g. POST /calls/turn_keys response). The provider uses
// key_id as the URL path parameter for Get/Update/Delete:
//
//	GET  /accounts/{account_id}/calls/turn_keys/{key_id}
//	PUT  /accounts/{account_id}/calls/turn_keys/{key_id}
//	DELETE /accounts/{account_id}/calls/turn_keys/{key_id}
//
// Because key_id is a path parameter (not a JSON field), the apijson decoder
// never populates it from the API response. Without this normalization, every
// operation after Create fails with "missing required key_id parameter".
//
// The uid and key_id values are identical — they both represent the same
// Cloudflare-generated identifier. This function bridges the naming gap until
// the upstream OpenAPI spec (cffs.git) exposes key_id as a readable top-level
// JSON field in the POST/GET/PUT response body.
func normalizeCallsTURNKeyID(data *CallsTURNAppModel) {
	if data == nil {
		return
	}
	if !data.KeyID.IsNull() && !data.KeyID.IsUnknown() && data.KeyID.ValueString() != "" {
		return
	}
	if !data.UID.IsNull() && !data.UID.IsUnknown() {
		data.KeyID = data.UID
	}
}

// normalizeCallsTURNKey fills key from the create response's secret field.
//
// POST /calls/turn_keys returns the credential as "secret" (cffs
// handlers/calls/turn_keys.go TURNKeyRESTResponse), but the spec this model
// was generated from names it "key", so the decoder leaves key null. Once a
// regeneration picks up the corrected spec, the decoder sets key itself and
// this is a no-op.
func normalizeCallsTURNKey(data *CallsTURNAppModel, body []byte) {
	if data == nil || (!data.Key.IsNull() && !data.Key.IsUnknown()) {
		return
	}
	if secret := gjson.GetBytes(body, "result.secret"); secret.Type == gjson.String {
		data.Key = types.StringValue(secret.String())
	}
}

// preserveCallsTURNKey keeps key from state. Only create returns the secret,
// so a PUT response always leaves it null.
func preserveCallsTURNKey(data *CallsTURNAppModel, state *CallsTURNAppModel) {
	if data == nil || state == nil || (!data.Key.IsNull() && !data.Key.IsUnknown()) {
		return
	}
	data.Key = state.Key
}
