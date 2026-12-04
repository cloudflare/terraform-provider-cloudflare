resource "cloudflare_security_txt" "example_security_txt" {
  zone_id = "023e105f4ecef8ad9ca31a8372d0c353"
  contact = ["mailto:security@example.com", "tel:+1-201-555-0123", "https://example.com/security-contact.html"]
  expires = "2027-12-31T23:59:59Z"
  acknowledgments = ["https://example.com/hall-of-fame.html"]
  canonical = ["https://www.example.com/.well-known/security.txt"]
  enabled = true
  encryption = ["https://example.com/pgp-key.txt", "dns:5d2d37ab76d47d36._openpgpkey.example.com?type=OPENPGPKEY", "openpgp4fpr:5f2de5521c63a801ab59ccb603d49de44b29100f"]
  hiring = ["https://example.com/jobs.html"]
  policy = ["https://example.com/disclosure-policy.html"]
  preferred_languages = "en, es, fr"
}
