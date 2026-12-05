// This file is intentionally NOT code-generated.

package workers_for_platforms_dispatch_namespace

import (
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// setTrustedWorkersFromResponse reads trusted_workers from a namespace
// response. The API only includes it when it is true, so a missing value
// means false.
func setTrustedWorkersFromResponse(data *WorkersForPlatformsDispatchNamespaceModel, body []byte) error {
	var env struct {
		Result struct {
			TrustedWorkers *bool `json:"trusted_workers"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return err
	}
	data.TrustedWorkers = types.BoolValue(env.Result.TrustedWorkers != nil && *env.Result.TrustedWorkers)
	return nil
}
