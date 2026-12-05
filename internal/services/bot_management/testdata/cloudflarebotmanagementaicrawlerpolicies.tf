resource "cloudflare_bot_management" "%[1]s" {
	zone_id = "%[2]s"

	ai_bots_protection = "%[3]s"
	enable_js          = %[4]t
	%[5]s
}
