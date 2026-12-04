package access_rule

import (
	"net"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// configurationValue returns the rule's configuration value, or null when it
// has none.
func configurationValue(data *AccessRuleModel) types.String {
	if data == nil || data.Configuration == nil {
		return types.StringNull()
	}
	return data.Configuration.Value
}

// keepEquivalentConfigurationValue keeps the prior configuration value when
// the API returns the same IP address or CIDR written another way. The API
// stores IPv6 in long form and a CIDR as its network address, so
// "2001:db8::/32" reads back as "2001:0db8:0000:0000:0000:0000:0000:0000/32"
// and "198.51.100.7/24" as "198.51.100.0/24".
func keepEquivalentConfigurationValue(data *AccessRuleModel, prior types.String) {
	if data == nil || data.Configuration == nil || prior.IsNull() || prior.IsUnknown() {
		return
	}
	current := data.Configuration.Value
	if current.IsNull() || current.IsUnknown() {
		return
	}
	if equivalentIPOrCIDR(prior.ValueString(), current.ValueString()) {
		data.Configuration.Value = prior
	}
}

func equivalentIPOrCIDR(a, b string) bool {
	if a == b {
		return true
	}
	if ipA := net.ParseIP(a); ipA != nil {
		ipB := net.ParseIP(b)
		return ipB != nil && ipA.Equal(ipB)
	}
	_, netA, errA := net.ParseCIDR(a)
	_, netB, errB := net.ParseCIDR(b)
	if errA != nil || errB != nil {
		return false
	}
	return netA.String() == netB.String()
}
