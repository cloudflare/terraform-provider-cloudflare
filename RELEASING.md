# Releasing

## GitHub (Recommended)

- Merge release PR.

## Manual

> [!NOTE]
> Depending on your local Go build cache, you may hit "out of disk space" issues in $TMP" errors. To workaround this, run the release script multiple times while the cache is rebuilt. The script is idempotent and is fine to be run multiple times to get all the artifacts.

- Merge GitHub release PR.
- Load Terraform GPG key into local keychain.
- Set the GPG fingerprint.
  ```
  export GPG_FINGERPRINT="..."
  ```
- Ensure GoReleaser is installed.
- Locally checkout the release tag.
- Run `script/release`.
- Open GitHub release and edit it.
- Upload all binary archives, `terraform-provider-cloudflare_<version>_SHA256SUMS`, `terraform-provider-cloudflare_<version>_SHA256SUMS.sig` and `terraform-provider-cloudflare_<version>_manifest.json` to the GitHub release.
- Confirm the version is listed on the Terraform Registry (see below).

## Terraform Registry

The Terraform Registry picks up new releases through a GitHub webhook on release
events. Ingestion is asynchronous. The last step of `publish-release.yml`,
"Verify release on Terraform Registry", polls the public Registry API for up to
20 minutes and fails if the version does not appear.

To check a version manually:

```
curl -sS https://registry.terraform.io/v1/providers/cloudflare/cloudflare/versions \
  | jq -e --arg v "<version>" 'any(.versions[]; .version == $v)'
```

If the version does not appear (the webhook is missing or not working):

1. Someone with admin access to the `cloudflare` namespace on the Terraform
   Registry needs to do the next steps.
2. In the GitHub repository settings, remove any existing webhooks for
   `registry.terraform.io`.
3. On registry.terraform.io, open the `cloudflare/cloudflare` provider settings
   and click **Resync**. This re-reads the GitHub releases and creates a new
   webhook.
4. Run the check above again.

See [Publishing providers: Webhooks](https://developer.hashicorp.com/terraform/registry/providers/publishing#webhooks).
There is no supported token-based API for the resync, so it is not automated in
CI.
