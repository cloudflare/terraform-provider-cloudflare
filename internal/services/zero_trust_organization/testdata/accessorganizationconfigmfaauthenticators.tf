resource "cloudflare_zero_trust_organization" "%[1]s" {
  account_id       = "%[2]s"
  auth_domain      = "%[1]s-%[3]s"
  name             = "%[5]s"
  session_duration = "12h"

  mfa_config = {
    allowed_authenticators = [%[4]s]
    session_duration       = "24h"
  }
}

data "cloudflare_zero_trust_organization" "%[1]s" {
  account_id = cloudflare_zero_trust_organization.%[1]s.account_id
}
