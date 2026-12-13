resource "cloudflare_security_txt" "%[1]s" {
  zone_id = "%[2]s"
  enabled = false

  expires = "2027-12-31T00:00:00+01:00"
  contact = [
    "mailto:security@cloudflare.invalid",
    "https://cloudflare.invalid/security-contact.html"
  ]
  encryption = [
    "https://cloudflare.invalid/pgp-key.txt"
  ]
  hiring = [
    "https://cloudflare.invalid/jobs.html"
  ]
  policy = [
    "https://cloudflare.invalid/disclosure-policy.html"
  ]
  preferred_languages = "en, es"
  canonical = [
    "https://cloudflare.invalid/.well-known/security.txt"
  ]
  acknowledgments = [
    "https://cloudflare.invalid/hall-of-fame.html"
  ]
}

data "cloudflare_security_txt" "%[1]s" {
  zone_id   = "%[2]s"
  depends_on = [cloudflare_security_txt.%[1]s]
}
