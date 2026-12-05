# Import a domain on a bucket in the default jurisdiction
$ terraform import cloudflare_r2_custom_domain.example '<account_id>/<bucket_name>/<domain>'

# Import a domain on a bucket in another jurisdiction, such as eu or fedramp
$ terraform import cloudflare_r2_custom_domain.example '<account_id>/<bucket_name>/<domain>/<jurisdiction>'
