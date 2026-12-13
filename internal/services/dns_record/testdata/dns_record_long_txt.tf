resource "cloudflare_dns_record" "%[1]s" {
  zone_id = "%[2]s"
  name    = "%[1]s._domainkey.%[3]s"
  content = "\"e12689b5c7d6041a120711bc0c56c076a479f6f6e1ce80e4e391c03ec9625d118b4267fdd742b031538efcbb648e29d6194241c890febfb9a25cf90b9cbccb008080f2c7342b012fd9b69fe49859bda4ad9d01906780ef08142e4e08e6fa55f2ae749b3f0f18e3cb6b5c8b56bf90827a9e16c7752cafe795fa0de2fda0350501\""
  type    = "TXT"
  ttl     = 1
}
