package zero_trust_access_ai_controls_mcp_portal

import (
	"encoding/json"
	"fmt"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// The read response exposes portal-scoped values separately from inherited
// server values. Map only the portal values to the writable request fields.
func unmarshalPortalReadResponse(body []byte, target *ZeroTrustAccessAIControlsMcpPortalResultEnvelope) error {
	for serverIndex, server := range gjson.GetBytes(body, "result.servers").Array() {
		for _, collection := range []string{"updated_tools", "updated_prompts"} {
			var overrides []map[string]json.RawMessage
			for _, capability := range server.Get(collection).Array() {
				override := make(map[string]json.RawMessage)
				for _, field := range []string{"alias", "description", "enabled"} {
					portalValue := capability.Get("portal_" + field)
					if portalValue.Type != gjson.Null {
						override[field] = json.RawMessage(portalValue.Raw)
					}
				}
				if len(override) > 0 {
					override["name"] = json.RawMessage(capability.Get("name").Raw)
					overrides = append(overrides, override)
				}
			}

			path := fmt.Sprintf("result.servers.%d.%s", serverIndex, collection)
			var err error
			if len(overrides) > 0 {
				body, err = sjson.SetBytes(body, path, overrides)
			} else {
				body, err = sjson.DeleteBytes(body, path)
			}
			if err != nil {
				return err
			}
		}
	}
	return apijson.Unmarshal(body, target)
}
