resource "cloudflare_zero_trust_device_posture_rule" "%[1]s_os_version" {
	account_id  = "%[2]s"
	name        = "%[1]s-os-version"
	description = "macOS devices must be on a recent version."
	type        = "os_version"
	input = {
		operating_system = "mac"
		version          = "14.8.5"
		operator         = ">="
		version_operator = ">="
	}
	match = [{
		platform = "mac"
	}]
}

resource "cloudflare_zero_trust_device_posture_rule" "%[1]s_serial_number" {
	account_id  = "%[2]s"
	name        = "%[1]s-serial-number"
	description = "Serial number posture rule"
	type        = "serial_number"
	input = {
		id = "ABCD1234567890"
	}
}

resource "cloudflare_zero_trust_device_posture_rule" "%[1]s_gateway" {
	account_id  = "%[2]s"
	name        = "%[1]s-gateway"
	description = "Require the Gateway."
	type        = "gateway"
	schedule    = "5m"
}
