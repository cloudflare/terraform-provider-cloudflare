// This file is intentionally NOT code-generated.

package zero_trust_dlp_predefined_profile

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The config GET returns a null confidence_threshold for a predefined profile the
// account has never configured, and DLP scans those profiles at "low".
func normalizeConfidenceThreshold(data *ZeroTrustDLPPredefinedProfileModel) {
	if data.ConfidenceThreshold.IsNull() || data.ConfidenceThreshold.IsUnknown() || data.ConfidenceThreshold.ValueString() == "" {
		data.ConfidenceThreshold = types.StringValue("low")
	}
}
