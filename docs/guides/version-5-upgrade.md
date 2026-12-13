---
layout: "cloudflare"
page_title: "Upgrading to version 5 (from 4.x)"
description: Terraform Cloudflare Provider Version 5 Upgrade Guide
---

# Terraform Cloudflare Provider Version 5 Upgrade Guide

Version 5 of the Cloudflare Terraform Provider is a ground-up rewrite of the
provider, using code generation from our OpenAPI spec. While this introduces
attribute and resource changes, it moves the provider to align more closely
with the service endpoints. This allows automation the steps to get changes
into the provider lowering the delay between new features and complete
coverage.

## Provider Version Configuration

If you are not ready to make a move to version 5 of the Cloudflare provider,
you may keep the 4.x branch active for your Terraform project by specifying:

```hcl
provider "cloudflare" {
  version = "~> 4"
  # ... any other configuration
}
```

We highly recommend reviewing this guide, make necessary changes and move to
5.x branch, as further 4.x releases are unlikely to happen outside of critical
security fixes.

~> Before attempting to upgrade to version 5, you should first upgrade to the
latest version of 4.x to ensure any transitional updates are applied to your
existing configuration.

~> If your Terraform state was originally created with Terraform 0.11 or earlier,
it may use the legacy `attributes_flat` storage format. The v5 provider's state
migration cannot read this format and will return an error. To check, inspect
your `.tfstate` file for `"attributes_flat"` keys. If present, run
`terraform apply -refresh-only` with the v4 provider to normalize the state
before upgrading to v5.

Once ready, make the following change to use the latest 5.x release:

```hcl
provider "cloudflare" {
  version = "~> 5"
  # ... any other configuration
}
```

## Provider request-policy settings

v5 paces and retries API requests by default, with the v4 provider's defaults:
4 requests per second, 4 retries and a backoff of 1 to 30 seconds. The `rps`,
`retries`, `min_backoff` and `max_backoff` attributes override them, as do the
`CLOUDFLARE_V5_RPS`, `CLOUDFLARE_V5_RETRIES`, `CLOUDFLARE_V5_MIN_BACKOFF` and
`CLOUDFLARE_V5_MAX_BACKOFF` environment variables. The v4 variables
(`CLOUDFLARE_RPS` and the rest) are ignored, so set the `CLOUDFLARE_V5_*` names
instead. Unlike v4, a `Retry-After` from the API sets the wait, and `rps = 0`
turns pacing off. See the [provider documentation](../index.md#request-pacing-and-retries)
for details. The v4 framework provider could mistakenly read `min_backoff` from
`max_backoff`; this assignment bug is not reproduced.

## Approach

At a high level, there are two parts to the migration. The first is the migration of the
configuration (HCL) and the second is the migration of the state. Within each of those
sections, there is the need to migrate attributes and potentially the resource rename.

### Automatic (tf-migrate)

-> For the recommended migration approach using built-in state upgraders, see the
[version 5 migration guide](version-5-migration.md).

For automatic configuration (HCL) migrations, use [tf-migrate], the official
Cloudflare Terraform Provider migration tool. It handles resource renames,
attribute changes, block restructuring, `moved {}` blocks, and `import {}`
blocks for new v5 resources — across 80+ resource types.

**Installation:**

Download the latest release from the [tf-migrate releases] page, or build from source:

```bash
go install github.com/cloudflare/tf-migrate/cmd/tf-migrate@latest
```

**Migrate your configuration:**

```bash
# Preview changes without modifying files (dry run)
tf-migrate migrate --dry-run --source-version v4 --target-version v5

# Apply the migration in-place
tf-migrate migrate --source-version v4 --target-version v5

# Apply the migration, specifying an explicit provider version
tf-migrate migrate \
  --source-version v4 \
  --target-version v5 \
  --target-provider-version 5.x.y
```

**Migrate specific resources only:**

```bash
tf-migrate migrate \
  --resources dns_record,zero_trust_list \
  --source-version v4 \
  --target-version v5
```

After migration, tf-migrate prints a summary of actionable warnings (manual
steps required) and informational notices (changes applied automatically). Use
`--verbose` to see all notices, or `--quiet` to suppress everything except errors.

#### Phased migration for `cloudflare_zone_settings_override`

`cloudflare_zone_settings_override` has no equivalent in v5 — each setting
becomes an independent `cloudflare_zone_setting` resource. Because v4 state
entries for `cloudflare_zone_settings_override` must be removed **before**
switching to the v5 provider (to avoid schema conflicts), tf-migrate handles
this automatically in two phases when it detects these resources:

**Phase 1 (first run):**

tf-migrate comments out each `cloudflare_zone_settings_override` block and
replaces it with a `removed { lifecycle { destroy = false } }` block:

```hcl
# tf-migrate: resource "cloudflare_zone_settings_override" "example" {
# tf-migrate:   zone_id = var.zone_id
# tf-migrate:   settings {
# tf-migrate:     always_online = "on"
# tf-migrate:   }
# tf-migrate: }

removed {
  from = cloudflare_zone_settings_override.example
  lifecycle {
    destroy = false
  }
}
```

Commit and push these files. Your CI/CD pipeline (e.g. Atlantis) will apply
using the **current v4 provider**, which processes the `removed {}` blocks and
drops the state entries without affecting infrastructure.

**Phase 2 (second run, after v4 apply succeeds):**

Re-run `tf-migrate migrate` in the same directory. It detects the commented-out
blocks and prompts:

```
It looks like phase 1 has already run (resource blocks are commented out).
Did you apply the v4 config and remove the resources from state? [y/N]:
```

On confirmation, tf-migrate uncomments the resource blocks, removes the
`removed {}` blocks, and runs the full v4→v5 migration — splitting each
`cloudflare_zone_settings_override` into individual `cloudflare_zone_setting`
resources.

If your workspace does not use `cloudflare_zone_settings_override`, tf-migrate
completes the migration in a single pass.

~> `tf-migrate` handles configuration (HCL) transformations only. State migration
is handled automatically by the v5 provider's built-in state upgraders when you
run `terraform plan` or `terraform apply`. See the
[version 5 migration guide](version-5-migration.md) for details.

~> While all efforts have been made to ease the transition, some resources require
manual steps after migration. tf-migrate prints actionable warnings with exact
file paths and commands when manual intervention is needed. Search migrated files
for `MIGRATION WARNING` to find all locations requiring attention:

```bash
grep -rn "MIGRATION WARNING" ./terraform
```

### Manual

1. Update the resource attributes in your configuration using the migration notes.
2. Choose the appropriate method from [migrating renamed resources] that best suits
   your situation and use case to migrate the attribute changes.
3. Perform the resource renames using the migration notes.
4. Choose the appropriate method from [migrating renamed resources] that best suits
   your situation and use case to migrate the resource renames.

## Changelog

## cloudflare_access_application

- Renamed to `cloudflare_zero_trust_access_application`

~> Depending on your configuration, Terraform may still plan a replacement for
an Access application during migration. If replacement occurs, the application's
`aud` changes. If your services validate Access JWT audiences, plan to update
those allow-lists during the migration window.

## cloudflare_access_ca_certificate

- Renamed to `cloudflare_zero_trust_access_short_lived_certificate`

## cloudflare_access_custom_page

- Renamed to `cloudflare_zero_trust_access_custom_page`

## cloudflare_access_group

- Renamed to `cloudflare_zero_trust_access_group`

## cloudflare_access_identity_provider

- Renamed to `cloudflare_zero_trust_access_identity_provider`

## cloudflare_access_keys_configuration

- Renamed to `cloudflare_zero_trust_access_key_configuration`

## cloudflare_access_mutual_tls_certificate

- Renamed to `cloudflare_zero_trust_access_mtls_certificate`

## cloudflare_access_mutual_tls_hostname_settings

- Renamed to `cloudflare_zero_trust_access_mtls_hostname_settings`

## cloudflare_access_organization

- Renamed to `cloudflare_zero_trust_organization`

## cloudflare_access_policy

- Renamed to `cloudflare_zero_trust_access_policy`

~> **Application-scoped policies require manual config migration.** If your
`cloudflare_access_policy` resource has an `application_id` attribute, it
cannot be converted automatically into v5 inline application policies by
`tf-migrate` or state upgraders. These policies use a different API endpoint
(`/access/apps/{app_id}/policies/`) than account-level policies
(`/access/policies/`).

In v5, application-scoped policies are managed as inline `policies` attributes
within the `cloudflare_zero_trust_access_application` resource. To migrate:

Do not add a `moved` block for this case. The old standalone policy resource
must be removed from state, then rewritten inline on the application.

1. Run `tf-migrate` and keep the generated `removed` block for the old
   `cloudflare_access_policy` resource (this drops state tracking without
   deleting the remote policy).
2. Add the policy configuration inline in your
   `cloudflare_zero_trust_access_application` resource's `policies` attribute.
3. Run `terraform plan` and verify no unexpected policy detachments.
4. Run `terraform apply`.

!> **Do not apply tf-migrate output without adding inline policies first.**
`tf-migrate` removes the standalone `cloudflare_access_policy` resource and
generates a `removed` block, but does **not** add `policies` to the parent
`cloudflare_zero_trust_access_application` resource. If you run
`terraform apply` in this intermediate state, Terraform sends an empty
`policies` value to the API, which detaches all policies from the application.
Cloudflare then garbage-collects the orphaned app-scoped policies. You **must**
add the `policies = [...]` attribute to the parent application resource before
applying.

On the first plan/apply, Terraform may show that the old policy
"will no longer be managed by Terraform". This is expected when using a
`removed` block with `destroy = false`.

If you are not using `tf-migrate`, you can do the equivalent state removal
manually with `terraform state rm cloudflare_access_policy.example` before
applying the inline policy configuration.

See the [migration guide](version-5-migration.md#application-scoped-access-policies)
for detailed instructions.

~> **`session_duration` must be set explicitly.** In v4, the API applied an
implicit default of `24h` for `session_duration`. In v5, the provider schema
defaults to `24h`, but some Cloudflare account-level security policies enforce
a maximum of `18h`. If your policies relied on the implicit default and your
account enforces a shorter maximum, add `session_duration = "18h"` (or your
organization's required value) to every `cloudflare_zero_trust_access_policy`
resource. Without this, `terraform apply` may fail at the API level even though
`terraform plan` succeeds.

~> **Zone-scoped policies require `account_id`.** In v4,
`cloudflare_access_policy` could be scoped to a zone using `zone_id`. In v5,
all access policies are account-level only and `zone_id` is not a valid
attribute on `cloudflare_zero_trust_access_policy`. If your v4 configuration
used `zone_id` without `account_id`, you must add `account_id` after migration.
`tf-migrate` removes `zone_id` and emits a warning when `account_id` is
missing.

```hcl
# v4 (zone-scoped):
resource "cloudflare_access_policy" "example" {
  zone_id  = var.zone_id
  name     = "My Policy"
  decision = "allow"
  # ...
}

# v5 (account_id required — add manually after migration):
resource "cloudflare_zero_trust_access_policy" "example" {
  account_id = var.cloudflare_account_id  # REQUIRED — zone_id is no longer valid
  name       = "My Policy"
  decision   = "allow"
  # ...
}
```

## cloudflare_access_rule

- `configuration` is now a single nested attribute (`configuration = { ... }`) instead of a block (`configuration { ... }`).

  Before

  ```hcl
  resource "cloudflare_access_rule" "example" {
    mode = "block"
    configuration {
      target = "ip"
      value  = "1.2.3.4"
    }
  }
  ```

  After

  ```hcl
  resource "cloudflare_access_rule" "example" {
    mode = "block"
    configuration = {
      target = "ip"
      value  = "1.2.3.4"
    }
  }
  ```

## cloudflare_access_service_token

- Renamed to `cloudflare_zero_trust_access_service_token`

## cloudflare_access_tag

- Renamed to `cloudflare_zero_trust_access_tag`

## cloudflare_device_dex_test

- Renamed to `cloudflare_zero_trust_dex_test`

## cloudflare_device_managed_networks

- Renamed to `cloudflare_zero_trust_device_managed_networks`

## cloudflare_device_policy_certificates

- Renamed to `cloudflare_zero_trust_device_default_profile_certificates`

## cloudflare_device_posture_integration

- Renamed to `cloudflare_zero_trust_device_posture_integration`

## cloudflare_device_posture_rule

- Renamed to `cloudflare_zero_trust_device_posture_rule`

## cloudflare_device_settings_policy

- Renamed to `cloudflare_zero_trust_device_custom_profile` or `cloudflare_zero_trust_device_custom_profile` depending on your intended usage.

## cloudflare_dlp_custom_profile

- Renamed to `cloudflare_zero_trust_dlp_custom_profile`

## cloudflare_dlp_predefined_profile

- Renamed to `cloudflare_zero_trust_dlp_predefined_profile`

## cloudflare_dlp_profile

- Renamed to `cloudflare_zero_trust_custom_dlp_profile` or `cloudflare_zero_trust_predefined_dlp_profile` depending on which you are targeting.

## cloudflare_fallback_domain / cloudflare_zero_trust_local_fallback_domain

- Renamed to `cloudflare_zero_trust_device_custom_profile_local_domain_fallback` or `cloudflare_zero_trust_device_default_profile_local_domain_fallback` depending on which you are targeting.

## cloudflare_gateway_app_types

- Data source, not a resource. Renamed to `cloudflare_zero_trust_gateway_app_types_list`.
- The `app_types` attribute is now `result`.

## cloudflare_gre_tunnel

- Renamed to `cloudflare_magic_wan_gre_tunnel`

## cloudflare_ipsec_tunnel

- Renamed to `cloudflare_magic_wan_ipsec_tunnel`

## cloudflare_record

- Renamed to `cloudflare_dns_record`

## cloudflare_risk_behavior

- Renamed to `cloudflare_zero_trust_risk_behavior`

## cloudflare_split_tunnel

- Renamed to `cloudflare_zero_trust_device_default_profile` and `cloudflare_zero_trust_device_custom_profile` depending on which you are targeting.

## cloudflare_static_route

- Renamed to `cloudflare_magic_wan_static_route`

## cloudflare_teams_account

- Renamed to `cloudflare_zero_trust_gateway_settings`

## cloudflare_teams_list

- Renamed to `cloudflare_zero_trust_list`

## cloudflare_teams_location

- Renamed to `cloudflare_zero_trust_dns_location`

## cloudflare_teams_proxy_endpoint

- Renamed to `cloudflare_zero_trust_gateway_proxy_endpoint`

## cloudflare_teams_rule

- Renamed to `cloudflare_zero_trust_gateway_policy`

## cloudflare_tunnel

- Renamed to `cloudflare_zero_trust_tunnel_cloudflared`

## cloudflare_tunnel_config

- Renamed to `cloudflare_zero_trust_tunnel_cloudflared_config`

## cloudflare_tunnel_route

- Renamed to `cloudflare_zero_trust_tunnel_cloudflared_route`

## cloudflare_tunnel_virtual_network

- Renamed to `cloudflare_zero_trust_tunnel_cloudflared_virtual_network`

## cloudflare_worker_cron_trigger

- Renamed to `cloudflare_workers_cron_trigger`

## cloudflare_worker_domain

- Renamed to `cloudflare_workers_custom_domain`

## cloudflare_worker_script

!> While this resource is the direct migration path, it is no longer recommended. Please use the `cloudflare_worker`, `cloudflare_worker_version`, and `cloudflare_workers_deployment` resources instead. See how to use them in the [developer documentation](https://developers.cloudflare.com/workers/platform/infrastructure-as-code/).

- Renamed to `cloudflare_workers_script`

## cloudflare_worker_secret

This has been removed. `tf-migrate` automatically merges each secret into the
parent `cloudflare_workers_script` resource's `bindings` list as a
`secret_text` binding and generates a `removed` block for state cleanup. See
the [migration guide](version-5-migration#cloudflare_workers_secret) for
details.

If migrating manually, use one of:

- [Secrets Store](https://developers.cloudflare.com/secrets-store/) with the `secrets_store_secret` binding on the [cloudflare_workers_script resource](https://registry.terraform.io/providers/cloudflare/cloudflare/latest/docs/resources/workers_script)
- `secret_text` binding
- [Workers Secrets API](https://developers.cloudflare.com/api/resources/workers/subresources/scripts/subresources/secrets/)

## cloudflare_workers_for_platforms_namespace

- Renamed to `cloudflare_workers_for_platforms_dispatch_namespace`

## cloudflare_managed_headers

- Renamed to `cloudflare_managed_transforms`

## cloudflare_account_member

- `email_address` is now `email`.
- `role_ids` is now `roles`.

  Before

  ```hcl
  resource "cloudflare_account_member" "example" {
    email_address = "me@example.com"
    role_ids = ["a", "b", "c"]
  }
  ```

  After

  ```hcl
  resource "cloudflare_account_member" "example" {
    email = "me@example.com"
    roles = ["a", "b", "c"]
  }
  ```

## cloudflare_account

- `enforce_twofactor` is now `settings.enforce_twofactor`.

  Before

  ```hcl
  resource "cloudflare_account" "example" {
    enforce_twofactor = true
  }
  ```

  After

  ```hcl
  resource "cloudflare_account" "example" {
    settings = {
      enforce_twofactor = true
    }
  }
  ```

## cloudflare_byo_ip_prefix

- `advertisement` is now `advertised`.

  Before

  ```hcl
  resource "cloudflare_byo_ip_prefix" "example" {
    advertisement = true
  }
  ```

  After

  ```hcl
  resource "cloudflare_byo_ip_prefix" "example" {
    advertised = true
  }
  ```

## cloudflare_healthcheck

- `allow_insecure` is now nested under `http_config`
- `expected_body` is now nested under `http_config`.
- `expected_codes` is now nested under `http_config`.
- `follow_redirects` is now nested under `http_config`.
- `method` is now nested under `http_config`.
- `path` is now nested under `http_config`.
- `port` is now nested under `http_config`.

## cloudflare_zone_cache_reserve

- `enabled` is now `value`.

  Before

  ```hcl
  resource "cloudflare_zone_cache_reserve" "example" {
    enabled = true
  }

  resource "cloudflare_zone_cache_reserve" "example" {
    enabled = false
  }
  ```

  After

  ```hcl
  resource "cloudflare_zone_cache_reserve" "example" {
    value = "on"
  }

  resource "cloudflare_zone_cache_reserve" "example" {
    value = "off"
  }
  ```

## cloudflare_api_token

- `condition` is now a single nested attribute (`condition = { ... }`) instead of a block (`condition { ... }`).
- `request_ip` is now a single nested attribute (`request_ip = { ... }`) instead of a block (`request_ip { ... }`).
- `policy` is now `policies`.

Before

```hcl
resource "cloudflare_api_token" "example" {
  name = "example"
  policy = [{
    effect            = "allow"
    permission_groups = ["%[2]s"]
    resources         = { "com.cloudflare.api.account.zone.*" = "*" }
  }]
  condition {
    request_ip {
      in     = ["192.0.2.1/32"]
      not_in = ["198.51.100.1/32"]
    }
  }
}
```

After

```hcl
resource "cloudflare_api_token" "example" {
  name = "example"
  policies = [{
    effect            = "allow"
    permission_groups = ["%[2]s"]
    resources         = { "com.cloudflare.api.account.zone.*" = "*" }
  }]
  condition = {
    request_ip = {
      in     = ["192.0.2.1/32"]
      not_in = ["198.51.100.1/32"]
    }
  }
}
```

## cloudflare_authenticated_origin_pulls

In version 4, `cloudflare_authenticated_origin_pulls` was a single polymorphic resource that handled three different modes of Authenticated Origin Pulls (AOP) based on which optional attributes were set. In version 5, this has been split into separate resources that map to distinct API endpoints.

**Migration Note:** After importing resources, you may see computed fields (like `id`, `status`, `expires_on`) refresh on the first `terraform plan`. This is expected behavior as Terraform populates these values from the API. Additionally, on provider versions before the release that includes the import fix for `private_key`, certificate resources require a temporary `lifecycle { ignore_changes = [private_key] }` block after import, since the API doesn't return private keys for security reasons. Later versions don't need the block. The first `terraform apply` after import shows `private_key` as an in-place update and stores the configured key in state without an API call, and later plans show no changes. The examples below keep the block for those older versions. On a version with the fix, remove the block and run `terraform apply` once to store the configured key. While the block is kept, the configured key is never stored in state, and Terraform ignores later changes to it, including the replacement a key change would plan for `cloudflare_authenticated_origin_pulls_hostname_certificate`.

**Migration paths by mode:**

### Global AOP (zone-level toggle only)

If your v4 resource only had `zone_id` and `enabled` (no certificate or hostname), migrate to `cloudflare_authenticated_origin_pulls_settings`.

Before

```hcl
resource "cloudflare_authenticated_origin_pulls" "example" {
  zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
  enabled = true
}
```

After

```hcl
resource "cloudflare_authenticated_origin_pulls_settings" "example" {
  zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
  enabled = true
}
```

State migration:

```sh
terraform state rm cloudflare_authenticated_origin_pulls.example
terraform import cloudflare_authenticated_origin_pulls_settings.example 0da42c8d2132a9ddaf714f9e7c920711
```

### Per-Zone AOP (zone-level with custom certificate)

If your v4 resource had `zone_id`, `enabled`, and `authenticated_origin_pulls_certificate` (but no `hostname`), the association resource changes name in v5. **Important:** Per-zone AOP requires TWO resources in both v4 and v5 - one for the certificate and one for the settings.

Before

```hcl
# V4: Certificate resource
resource "cloudflare_authenticated_origin_pulls_certificate" "my_cert" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  type        = "per-zone"
  certificate = file("cert.pem")
  private_key = file("key.pem")
}

# V4: Association/settings resource
resource "cloudflare_authenticated_origin_pulls" "my_zone" {
  zone_id                               = "0da42c8d2132a9ddaf714f9e7c920711"
  authenticated_origin_pulls_certificate = cloudflare_authenticated_origin_pulls_certificate.my_cert.id
  enabled                               = true
}
```

After

```hcl
# V5: Certificate resource (same name, drop 'type' attribute)
resource "cloudflare_authenticated_origin_pulls_certificate" "my_cert" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  certificate = file("cert.pem")
  private_key = file("key.pem")

  # Temporary: required during migration to prevent unnecessary replacement
  # due to private_key not being returned by the API after import.
  # Remove this block after migration is complete and run terraform apply.
  lifecycle {
    ignore_changes = [private_key]
  }
}

# V5: Settings resource (RENAMED from cloudflare_authenticated_origin_pulls)
resource "cloudflare_authenticated_origin_pulls_settings" "my_zone" {
  zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
  enabled = true
}
```

Key changes:
- Certificate resource: Remove the `type` attribute (see `cloudflare_authenticated_origin_pulls_certificate` section below for details)
- Association resource: Rename to `cloudflare_authenticated_origin_pulls_settings` and remove the `authenticated_origin_pulls_certificate` reference (the certificate is now implicitly used when uploaded)

State migration:

```sh
# Remove the v4 association resource
terraform state rm cloudflare_authenticated_origin_pulls.my_zone

# Import into v5 settings resource
terraform import cloudflare_authenticated_origin_pulls_settings.my_zone 0da42c8d2132a9ddaf714f9e7c920711

# Certificate resource state migration is covered in the cloudflare_authenticated_origin_pulls_certificate section below

# Verify no drift remains
terraform plan

# Once the plan is clean, remove the lifecycle block from the certificate resource and run terraform apply to store the private_key in state
terraform apply
# Expected: "No changes. Your infrastructure matches the configuration."
```

### Per-Hostname AOP (hostname-specific configuration)

If your v4 resource had all four attributes (`zone_id`, `enabled`, `authenticated_origin_pulls_certificate`, and `hostname`), **both the certificate and association resources change** in v5. Per-hostname AOP requires TWO resources in both v4 and v5.

Before

```hcl
# V4: Certificate resource with type="per-hostname"
resource "cloudflare_authenticated_origin_pulls_certificate" "my_cert" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  type        = "per-hostname"
  certificate = file("cert.pem")
  private_key = file("key.pem")
}

# V4: Hostname association resource
resource "cloudflare_authenticated_origin_pulls" "my_hostname" {
  zone_id                               = "0da42c8d2132a9ddaf714f9e7c920711"
  authenticated_origin_pulls_certificate = cloudflare_authenticated_origin_pulls_certificate.my_cert.id
  hostname                              = "app.example.com"
  enabled                               = true
}
```

After

```hcl
# V5: Certificate resource (RENAMED and type removed)
resource "cloudflare_authenticated_origin_pulls_hostname_certificate" "my_cert" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  certificate = file("cert.pem")
  private_key = file("key.pem")

  # Temporary: Add this lifecycle block during migration to prevent unnecessary
  # diff on private_key after import (the API does not return the private key).
  # You can safely remove this block after migration is complete.
  lifecycle {
    ignore_changes = [private_key]
  }
}

# V5: Hostname association resource (RESTRUCTURED schema)
resource "cloudflare_authenticated_origin_pulls" "my_hostname" {
  zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
  config = [{
    hostname = "app.example.com"
    cert_id  = cloudflare_authenticated_origin_pulls_hostname_certificate.my_cert.id
    enabled  = true
  }]
}
```

Key changes:
- Certificate resource: Rename to `cloudflare_authenticated_origin_pulls_hostname_certificate` and remove `type` attribute (see certificate section below)
- Association resource: Restructure flat attributes into a nested `config` list; rename `authenticated_origin_pulls_certificate` to `cert_id`
- The `config` list must contain exactly one item per resource instance

State migration:

```sh
# Certificate resource - see cloudflare_authenticated_origin_pulls_certificate section below for detailed steps
terraform state rm cloudflare_authenticated_origin_pulls_certificate.my_cert
terraform import cloudflare_authenticated_origin_pulls_hostname_certificate.my_cert 0da42c8d2132a9ddaf714f9e7c920711/<certificate_id>

# Association resource
terraform state rm cloudflare_authenticated_origin_pulls.my_hostname
terraform import cloudflare_authenticated_origin_pulls.my_hostname 0da42c8d2132a9ddaf714f9e7c920711/app.example.com

# Verify no drift remains
terraform plan
# Expected: "No changes. Your infrastructure matches the configuration."

# After verifying a clean plan, remove the lifecycle { ignore_changes = [private_key] }
# block from your configuration and run terraform apply to store private_key in state.
# This ensures future key rotations are detected by Terraform.
```

**Troubleshooting Import Issues**

If you encounter `Error: Attempt to index null value` during import:

**Cause:** Outputs or other resource references try to access nested attributes (`config[0].enabled`) before the resource is fully populated from the API.

**Solution A - Use defensive output syntax (Recommended):**
```hcl
output "hostname_aop_enabled" {
  value       = try(cloudflare_authenticated_origin_pulls.my_hostname.config[0].enabled, null)
  description = "Whether hostname-level AOP is enabled (null during import, populated after plan/apply)"
}
```
The `try()` function returns `null` if `config` is null during import, then populates with the actual value after `terraform plan` or `terraform apply`.

**Solution B - Comment out outputs temporarily:**
Comment out nested attribute references during import, then uncomment after running `terraform plan`.

**Solution C - Remove outputs during migration:**
Delete outputs entirely during migration, add them back after verification is complete.

## cloudflare_authenticated_origin_pulls_certificate

In version 4, this resource had a `type` attribute with values `"per-zone"` or `"per-hostname"` to differentiate between zone-level and hostname-level certificates. In version 5, these are now separate resources.

### Per-Zone Certificate

If your v4 certificate had `type = "per-zone"`, the resource name stays the same but the `type` attribute is removed. **Note:** You must also use `cloudflare_authenticated_origin_pulls_settings` to enable zone-level AOP (see the `cloudflare_authenticated_origin_pulls` section above).

Before

```hcl
resource "cloudflare_authenticated_origin_pulls_certificate" "example" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  type        = "per-zone"
  certificate = <<EOT
-----BEGIN CERTIFICATE-----
MIIGAjCCA+qgAwIBAgIJAI7kymlF7CWT...
-----END CERTIFICATE-----
EOT
  private_key = <<EOT
-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASC...
-----END PRIVATE KEY-----
EOT
}
```

After

```hcl
resource "cloudflare_authenticated_origin_pulls_certificate" "example" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  certificate = <<EOT
-----BEGIN CERTIFICATE-----
MIIGAjCCA+qgAwIBAgIJAI7kymlF7CWT...
-----END CERTIFICATE-----
EOT
  private_key = <<EOT
-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASC...
-----END PRIVATE KEY-----
EOT

  # Temporary: required during migration to prevent unnecessary replacement
  # due to private_key not being returned by the API after import.
  # Remove this block after migration is complete and run terraform apply.
  lifecycle {
    ignore_changes = [private_key]
  }
}
```

State migration is not required for per-zone certificates; simply remove the `type` attribute from your configuration. If you are re-importing the certificate, add the temporary `lifecycle` block shown above, verify with `terraform plan`, then remove it and run `terraform apply`.

### Per-Hostname Certificate

If your v4 certificate had `type = "per-hostname"`, migrate to the new `cloudflare_authenticated_origin_pulls_hostname_certificate` resource and remove the `type` attribute. **Note:** You must also update your hostname association resources (see the per-hostname section in `cloudflare_authenticated_origin_pulls` above).

Before

```hcl
resource "cloudflare_authenticated_origin_pulls_certificate" "example" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  type        = "per-hostname"
  certificate = <<EOT
-----BEGIN CERTIFICATE-----
MIIGAjCCA+qgAwIBAgIJAI7kymlF7CWT...
-----END CERTIFICATE-----
EOT
  private_key = <<EOT
-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASC...
-----END PRIVATE KEY-----
EOT
}
```

After

```hcl
resource "cloudflare_authenticated_origin_pulls_hostname_certificate" "example" {
  zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
  certificate = <<EOT
-----BEGIN CERTIFICATE-----
MIIGAjCCA+qgAwIBAgIJAI7kymlF7CWT...
-----END CERTIFICATE-----
EOT
  private_key = <<EOT
-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASC...
-----END PRIVATE KEY-----
EOT

  # Temporary: required during migration to prevent unnecessary replacement
  # due to private_key not being returned by the API after import.
  # Remove this block after migration is complete and run terraform apply.
  lifecycle {
    ignore_changes = [private_key]
  }
}
```

State migration:

```sh
terraform state rm cloudflare_authenticated_origin_pulls_certificate.example
terraform import cloudflare_authenticated_origin_pulls_hostname_certificate.example 0da42c8d2132a9ddaf714f9e7c920711/<certificate_id>

# Verify no drift
terraform plan
# Expected: "No changes. Your infrastructure matches the configuration."

# After verifying a clean plan, remove the lifecycle block and run terraform apply
```

## cloudflare_hostname_tls_setting

- `setting` is now `setting_id`.

  Before

  ```hcl
  resource "cloudflare_hostname_tls_setting" "example" {
    setting = "min_tls_version"
  }
  ```

  After

  ```hcl
  resource "cloudflare_hostname_tls_setting" "example" {
    setting_id = "min_tls_version"
  }
  ```

## cloudflare_logpull_retention

- `enabled` is now `flag`.

  Before

  ```hcl
  resource "cloudflare_logpull_retention" "example" {
    enabled = true
  }
  ```

  After

  ```hcl
  resource "cloudflare_logpull_retention" "example" {
    flag = true
  }
  ```

## cloudflare_logpush_ownership_challenge

- `ownership_challenge_filename` is now `filename`.

  Before

  ```hcl
  resource "cloudflare_logpush_ownership_challenge" "example" {
    ownership_challenge_filename = "example"
  }
  ```

  After

  ```hcl
  resource "cloudflare_logpush_ownership_challenge" "example" {
    filename = "example"
  }
  ```

## cloudflare_magic_wan_gre_tunnel

- `health_check_enabled` is now `health_check.enabled`.
- `health_check_type` is now `health_check.type`.

  Before

  ```hcl
  resource "cloudflare_magic_wan_gre_tunnel" "example" {
    health_check_enabled = true
    health_check_type = "reply"
  }
  ```

  After

  ```hcl
  resource "cloudflare_magic_wan_gre_tunnel" "example" {
    health_check = {
      enabled = true
      type = "reply"
    }
  }
  ```

## cloudflare_magic_wan_ipsec_tunnel

- `health_check_direction` is now `health_check.direction`.
- `health_check_enabled` is now `health_check.enabled`.
- `health_check_rate` is now `health_check.rate`.
- `health_check_target` is now `health_check.target` with further nested attributes.
- `health_check_type` is now `health_check.type`.

  Before

  ```hcl
  resource "cloudflare_magic_wan_ipsec_tunnel" "example" {
    health_check_direction = "unidirectional"
    health_check_type = "reply"
    health_check_enabled = true
    health_check_rate = "low"
  }
  ```

  After

  ```hcl
  resource "cloudflare_magic_wan_ipsec_tunnel" "example" {
    health_check = {
      direction = "unidirectional"
      type = "reply"
      enabled = true
      rate = "low"
    }
  }
  ```

## cloudflare_zero_trust_tunnel_cloudflared

- `secret` is now `tunnel_secret`.

  Before

  ```hcl
  resource "cloudflare_zero_trust_tunnel_cloudflared" "example" {
    secret = "my_s3cr3t!"
  }
  ```

  After

  ```hcl
  resource "cloudflare_zero_trust_tunnel_cloudflared" "example" {
    tunnel_secret = "my_s3cr3t!"
  }
  ```

## cloudflare_zero_trust_access_short_lived_certificate

- `application_id` is now `app_id`.

  Before

  ```hcl
  resource "cloudflare_zero_trust_access_short_lived_certificate" "example" {
    application_id = "21d2f241bab5a0af65be098a0ba3d6c1"
  }
  ```

  After

  ```hcl
  resource "cloudflare_zero_trust_access_short_lived_certificate" "example" {
    app_id = "21d2f241bab5a0af65be098a0ba3d6c1"
  }
  ```

## cloudflare_workers_secret

This has been removed. `tf-migrate` automatically merges each secret into the
parent `cloudflare_workers_script` resource's `bindings` list as a
`secret_text` binding and generates a `removed` block for state cleanup. See
the [migration guide](version-5-migration#cloudflare_workers_secret) for
details.

If migrating manually, use one of:

- [Secrets Store](https://developers.cloudflare.com/secrets-store/) with the `secrets_store_secret` binding on the [cloudflare_workers_script resource](https://registry.terraform.io/providers/cloudflare/cloudflare/latest/docs/resources/workers_script)
- `secret_text` binding
- [Workers Secrets API](https://developers.cloudflare.com/api/resources/workers/subresources/scripts/subresources/secrets/)

## cloudflare_workers_kv

- `key` is now `key_name`.

  Before

  ```hcl
  resource "cloudflare_workers_kv" "example" {
    key = "my_key"
  }
  ```

  After

  ```hcl
  resource "cloudflare_workers_kv" "example" {
    key_name = "my_key"
  }
  ```

## cloudflare_tiered_cache

- `cache_type` is now `value`.

  Before

  ```hcl
  resource "cloudflare_tiered_cache" "example" {
    cache_type = "on"
  }
  ```

  After

  ```hcl
  resource "cloudflare_tiered_cache" "example" {
    value = "on"
  }
  ```

## cloudflare_web_analytics_site

- `ruleset_id` is now `ruleset.id`.

  Before

  ```hcl
  resource "cloudflare_web_analytics_site" "example" {
    ruleset_id = "deadbeef"
  }
  ```

  After

  ```hcl
  resource "cloudflare_web_analytics_site" "example" {
    ruleset = {
      id = "deadbeef"
    }
  }
  ```

## cloudflare_zero_trust_gateway_settings

- `activity_log_enabled` is now `settings.activity_log.enabled`.
- `non_identity_browser_isolation_enabled` is now `settings.browser_isolation.non_identity_enabled`.
- `protocol_detection_enabled` is now `settings.protocol_detection.enabled`.
- `tls_decrypt_enabled` is now `settings.tls_decrypt.enabled`.
- `url_browser_isolation_enabled` is now `settings.browser_isolation.url_browser_isolation_enabled`.

## cloudflare_load_balancer

- `adaptive_routing` is now a single nested attribute (`adaptive_routing = { ... }`) instead of a block (`adaptive_routing { ... }`).
- `country_pools` is now a list of objects (`country_pools = [{ ... }]`) instead of multiple block attribute (`country_pools { ... }`).
- `fixed_response` is now a single nested attribute (`fixed_response = { ... }`) instead of a block (`fixed_response { ... }`).
- `location_strategy` is now a single nested attribute (`location_strategy = { ... }`) instead of a block (`location_strategy { ... }`).
- `overrides` is now a single nested attribute (`overrides = { ... }`) instead of a block (`overrides { ... }`).
- `pop_pools` is now a list of objects (`pop_pools = [{ ... }]`) instead of multiple block attribute (`pop_pools { ... }`).
- `random_steering` is now a single nested attribute (`random_steering = { ... }`) instead of a block (`random_steering { ... }`).
- `region_pools` is now a list of objects (`region_pools = [{ ... }]`) instead of multiple block attribute (`region_pools { ... }`).
- `rules` is now a list of objects (`rules = [{ ... }]`) instead of multiple block attribute (`rules { ... }`).
- `session_affinity_attributes` is now a single nested attribute (`session_affinity_attributes = { ... }`) instead of a block (`session_affinity_attributes { ... }`).
- `fallback_pool_id` is now `fallback_pool`.

  Before

  ```hcl
  resource "cloudflare_load_balancer" "example" {
    fallback_pool_id = "520636c63a13852db69ca56570b0abf4"
  }
  ```

  After

  ```hcl
  resource "cloudflare_load_balancer" "example" {
    fallback_pool = "520636c63a13852db69ca56570b0abf4"
  }
  ```

- `default_pool_ids` is now `default_pools`.

  Before

  ```hcl
  resource "cloudflare_load_balancer" "example" {
    default_pool_ids = ["520636c63a13852db69ca56570b0abf4", "4cc60288984088b5188246199f87daa7"]
  }
  ```

  After

  ```hcl
  resource "cloudflare_load_balancer" "example" {
    default_pools = ["520636c63a13852db69ca56570b0abf4", "4cc60288984088b5188246199f87daa7"]
  }
  ```

## cloudflare_r2_bucket

- `location_hint` is now `location`.

  Before

  ```hcl
  resource "cloudflare_r2_bucket" "example" {
    location_hint = "APAC"
  }
  ```

  After

  ```hcl
  resource "cloudflare_r2_bucket" "example" {
    location   = "APAC"
  }
  ```

## cloudflare_teams_list

- `items` is now a list of objects (`[{ value = $item }]`) instead of `items = [$item1, $item2]`

  Before

  ```hcl
  resource "cloudflare_teams_list" "example" {
    items = ["item-1234", "item-5678"	]
  }
  ```

  After

  ```hcl
  resource "cloudflare_teams_list" "example" {
    items = [{ value = "item-1234" }, { value = "item-5678" }]
  }
  ```

## cloudflare_workers_kv

- `key` is now `key_name`.

  Before

  ```hcl
  resource "cloudflare_workers_kv" "example" {
    key = "my-simple-key"
  }
  ```

  After

  ```hcl
  resource "cloudflare_workers_kv" "example" {
    key_name= "my-simple-key"
  }
  ```

## cloudflare_zero_trust_tunnel_cloudflared

- `secret` is now `tunnel_secret`.
- `cname` is no longer available. The CNAME was previously computed by the provider as `<tunnel-id>.cfargotunnel.com`. To reference the tunnel CNAME in v5, construct it manually using the tunnel ID:

  Before (v4)

  ```hcl
  resource "cloudflare_tunnel" "example" {
    account_id = "0da42c8d2132a9ddaf714f9e7c920711"
    name       = "my-tunnel"
    secret     = "example-secret"
  }

  resource "cloudflare_record" "tunnel_dns" {
    zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
    name    = "tunnel"
    type    = "CNAME"
    value   = cloudflare_tunnel.example.cname
  }
  ```

  After (v5)

  ```hcl
  resource "cloudflare_zero_trust_tunnel_cloudflared" "example" {
    account_id    = "0da42c8d2132a9ddaf714f9e7c920711"
    name          = "my-tunnel"
    tunnel_secret = "example-secret"
  }

  resource "cloudflare_dns_record" "tunnel_dns" {
    zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
    name    = "tunnel"
    type    = "CNAME"
    content = "${cloudflare_zero_trust_tunnel_cloudflared.example.id}.cfargotunnel.com"
  }
  ```


## cloudflare_zone_cache_variants

- file extensions are now nested under the `value` object.

  Before

  ```hcl
  resource "cloudflare_zone_cache_variants" "example" {
    zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
    avif    = ["image/avif", "image/webp"]
    bmp     = ["image/bmp", "image/webp"]
    gif     = ["image/gif", "image/webp"]
    jpeg    = ["image/jpeg", "image/webp"]
    jpg     = ["image/jpg", "image/webp"]
    jp2     = ["image/jp2", "image/webp"]
    jpg2    = ["image/jpg2", "image/webp"]
    png     = ["image/png"]
    tif     = ["image/tif", "image/webp"]
    tiff    = ["image/tiff", "image/webp"]
    webp    = ["image/webp"]
  }
  ```

  After

  ```hcl
  resource "cloudflare_zone_cache_variants" "example" {
    zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
    value = {
      avif = ["image/avif", "image/webp"]
      bmp  = ["image/bmp", "image/webp"]
      gif  = ["image/gif", "image/webp"]
      jpeg = ["image/jpeg", "image/webp"]
      jpg  = ["image/jpg", "image/webp"]
      jp2  = ["image/jp2", "image/webp"]
      jpg2 = ["image/jpg2", "image/webp"]
      png  = ["image/png"]
      tif  = ["image/tif", "image/webp"]
      tiff = ["image/tiff", "image/webp"]
      webp = ["image/webp"]
    }
  }
  ```

## cloudflare_custom_page

- `cloudflare_custom_page` has been removed.

## cloudflare_zone_settings_override

- `cloudflare_zone_settings_override` has been removed. Use `cloudflare_zone_setting` instead on a per setting basis.

## cloudflare_zone

- Zone subscriptions are now controlled independently using `cloudflare_zone_subscription` resource.
- `zone` is now an `name`.

  Before

  ```hcl
  resource "cloudflare_zone" "example" {
    zone = "example.com"
  }
  ```

  After

  ```hcl
  resource "cloudflare_zone" "example" {
    name = "example.com"
  }
  ```

- `account_id` is now an `account` object with the `id` attribute inside.

  Before

  ```hcl
  resource "cloudflare_zone" "example" {
    account_id = "f037e56e89293a057740de681ac9abbe"
    zone       = "example.com"
  }
  ```

  After

  ```hcl
  resource "cloudflare_zone" "example" {
    account = {
      id = "f037e56e89293a057740de681ac9abbe"
    }
    name   = "example.com"
  }
  ```

  - `jump_start` is no longer an attribute.

    Before

    ```hcl
    resource "cloudflare_zone" "example" {
      account = {
        id = "f037e56e89293a057740de681ac9abbe"
      }
      zone       = "example.com"
      jump_start = false
    }
    ```

    After

    ```hcl
    resource "cloudflare_zone" "example" {
      account = {
        id = "f037e56e89293a057740de681ac9abbe"
      }
      name   = "example.com"
    }
    ```

## cloudflare_zero_trust_access_group

- `auth_context` is now a list of objects (`auth_context = [{ ... }]`) instead of multiple block attribute (`auth_context { ... }`).
- `azure` is now a single nested attribute (`azure = { ... }`) instead of a block (`azure { ... }`).
- `exclude` is now a list of objects (`exclude = [{ ... }]`) instead of multiple block attribute (`exclude { ... }`).
- `external_evaluation` is now a single nested attribute (`external_evaluation = { ... }`) instead of a block (`external_evaluation { ... }`).
- `github` is now a list of objects (`github = [{ ... }]`) instead of multiple block attribute (`github { ... }`).
- `gsuite` is now a single nested attribute (`gsuite = { ... }`) instead of a block (`gsuite { ... }`).
- `include` is now a list of objects (`include = [{ ... }]`) instead of multiple block attribute (`include { ... }`).
- `okta` is now a single nested attribute (`okta = { ... }`) instead of a block (`okta { ... }`).
- `require` is now a list of objects (`require = [{ ... }]`) instead of multiple block attribute (`require { ... }`).
- `saml` is now a single nested attribute (`saml = { ... }`) instead of a block (`saml { ... }`).
- `application_id` and `precedence` no longer used.

  Before

  ```hcl
  resource "cloudflare_zero_trust_access_group" "example" {
    account_id      = "f037e56e89293a057740de681ac9abbe"
    application_id  = "foo"
    name            = "example"
    precedence      = 3
  }
  ```

  After

  ```hcl
  resource "cloudflare_zero_trust_access_group" "example" {
    account_id = "f037e56e89293a057740de681ac9abbe"
    name       = "example"
  }
  ```

## cloudflare_zero_trust_access_service_token

- `min_days_for_renewal` is no longer used. If you would like similar functionality, you can use `duration = "forever"` instead.

  Before

  ```hcl
  resource "cloudflare_zero_trust_access_service_token" "example" {
    account_id           = "f037e56e89293a057740de681ac9abbe"
    name                 = "CI/CD app renewed"
    min_days_for_renewal = 30
  }
  ```

  After

  ```hcl
  resource "cloudflare_zero_trust_access_service_token" "example" {
    account_id = "f037e56e89293a057740de681ac9abbe"
    name       = "CI/CD app renewed"
  }
  ```

## cloudflare_zero_trust_access_application

- `authentication` is now a single nested attribute (`authentication = { ... }`) instead of a block (`authentication { ... }`).
- `cors_headers` is now a single nested attribute (`cors_headers = { ... }`) instead of a block (`cors_headers { ... }`).
- `custom_attribute` is now a list of objects (`custom_attribute = [{ ... }]`) instead of multiple block attribute (`custom_attribute { ... }`).
- `custom_claim` is now a list of objects (`custom_claim = [{ ... }]`) instead of multiple block attribute (`custom_claim { ... }`).
- `footer_links` is now a list of objects (`footer_links = [{ ... }]`) instead of multiple block attribute (`footer_links { ... }`).
- `hybrid_and_implicit_options` is now a single nested attribute (`hybrid_and_implicit_options = { ... }`) instead of a block (`hybrid_and_implicit_options { ... }`).
- `landing_page_design` is now a list of objects (`landing_page_design = [{ ... }]`) instead of multiple block attribute (`landing_page_design { ... }`).
- `mappings` is now a list of objects (`mappings = [{ ... }]`) instead of multiple block attribute (`mappings { ... }`).
- `operations` is now a single nested attribute (`operations = { ... }`) instead of a block (`operations { ... }`).
- `refresh_token_options` is now a single nested attribute (`refresh_token_options = { ... }`) instead of a block (`refresh_token_options { ... }`).
- `saas_app` is now a single nested attribute (`saas_app = { ... }`) instead of a block (`saas_app { ... }`).
- `scim_config` is now a single nested attribute (`scim_config = { ... }`) instead of a block (`scim_config { ... }`).
- `source` is now a list of objects (`source = [{ ... }]`) instead of multiple block attribute (`source { ... }`).

## cloudflare_zero_trust_access_mtls_hostname_settings

- `settings` is now a list of objects (`settings = [{ ... }]`) instead of multiple block attribute (`settings { ... }`).

## cloudflare_zero_trust_access_policy

- `application_id` has been removed. The relationship is now inverted: each
  `cloudflare_zero_trust_access_application` carries its policies in its
  `policies` attribute, either inline or as a list of policy IDs. See the
  migration guide's
  [Application-Scoped Access Policies](version-5-migration.md#application-scoped-access-policies)
  section, including
  [Keeping existing policies attached (in-place migration)](version-5-migration.md#keeping-existing-policies-attached-in-place-migration)
  if your applications reference policy UUIDs.
- `session_duration` now defaults to `24h` in the provider schema. In v4, this
  value was set implicitly by the API and did not need to appear in HCL. If
  your account enforces a maximum session duration shorter than `24h` (for
  example, `18h`), you must set `session_duration` explicitly on every policy
  resource to avoid API-level failures at apply time.
- `approval_group` is now a list of objects (`approval_group = [{ ... }]`) instead of multiple block attribute (`approval_group { ... }`).
- `auth_context` is now a list of objects (`auth_context = [{ ... }]`) instead of multiple block attribute (`auth_context { ... }`).
- `azure` is now a single nested attribute (`azure = { ... }`) instead of a block (`azure { ... }`).
- `exclude` is now a list of objects (`exclude = [{ ... }]`) instead of multiple block attribute (`exclude { ... }`).
- `external_evaluation` is now a single nested attribute (`external_evaluation = { ... }`) instead of a block (`external_evaluation { ... }`).
- `github` is now a list of objects (`github = [{ ... }]`) instead of multiple block attribute (`github { ... }`).
- `gsuite` is now a single nested attribute (`gsuite = { ... }`) instead of a block (`gsuite { ... }`).
- `include` is now a list of objects (`include = [{ ... }]`) instead of multiple block attribute (`include { ... }`).
- `okta` is now a single nested attribute (`okta = { ... }`) instead of a block (`okta { ... }`).
- `require` is now a list of objects (`require = [{ ... }]`) instead of multiple block attribute (`require { ... }`).
- `saml` is now a single nested attribute (`saml = { ... }`) instead of a block (`saml { ... }`).

## cloudflare_zero_trust_access_identity_provider

- `config` is now a single nested attribute (`config = { ... }`) instead of a block (`config { ... }`).
- `scim_config` is now a single nested attribute (`scim_config = { ... }`) instead of a block (`scim_config { ... }`).

## cloudflare_zero_trust_organization

- `custom_pages` is now a single nested attribute (`custom_pages = { ... }`) instead of a block (`custom_pages { ... }`).
- `login_design` is now a single nested attribute (`login_design = { ... }`) instead of a block (`login_design { ... }`).
- Before the first v5 apply, restore `deny_unmatched_requests`, `deny_unmatched_requests_exempted_zone_names`, `mfa_config`, `mfa_piv_key_requirements`, and `mfa_required_for_all_apps` into explicit HCL from a pre-migration API snapshot. These settings are absent from v4's schema and state. Use `tf-migrate preserve-zero-trust-settings --snapshot zero-trust-settings.json` after migrating HCL; see [the snapshot workflow](https://github.com/cloudflare/tf-migrate/blob/main/docs/zero-trust-settings.md). This migration-only step does not change the provider's ongoing omission/default behavior.

## cloudflare_address_map

- `ips` is now a list of objects (`ips = [{ ... }]`) instead of multiple block attribute (`ips { ... }`).
- `memberships` is now a list of objects (`memberships = [{ ... }]`) instead of multiple block attribute (`memberships { ... }`).

## cloudflare_api_shield

- `auth_id_characteristics` is now a list of objects (`auth_id_characteristics = [{ ... }]`) instead of multiple block attribute (`auth_id_characteristics { ... }`).

## cloudflare_certificate_pack

- `validation_errors` is now a list of objects (`validation_errors = [{ ... }]`) instead of multiple block attribute (`validation_errors { ... }`).
- `validation_records` is now a list of objects (`validation_records = [{ ... }]`) instead of multiple block attribute (`validation_records { ... }`).

## cloudflare_custom_hostname

- `settings` is now a single nested attribute (`settings = { ... }`) instead of a block (`settings { ... }`).
- `ssl` is now a single nested attribute (`ssl = { ... }`) instead of a block (`ssl { ... }`).
- `wait_for_ssl_pending_validation` was an abstratction in v4 that no longer exists in v5. There are no plans to provide support for this attribute in later versions. If you need this feature, you can watch for the value in a data source, then refresh the state after validation is confirmed.

## cloudflare_custom_ssl

- `custom_ssl_options` is now a list of objects (`custom_ssl_options = [{ ... }]`) instead of multiple block attribute (`custom_ssl_options { ... }`).
- `custom_ssl_priority` is now a list of objects (`custom_ssl_priority = [{ ... }]`) instead of multiple block attribute (`custom_ssl_priority { ... }`).

## cloudflare_zero_trust_dex_test

- `data` is now a single nested attribute (`data = { ... }`) instead of a block (`data { ... }`).

## cloudflare_zero_trust_device_managed_networks

- `config` is now a single nested attribute (`config = { ... }`) instead of a block (`config { ... }`).

## cloudflare_zero_trust_device_posture_integration

- `config` is now a single nested attribute (`config = { ... }`) instead of a block (`config { ... }`).

## cloudflare_zero_trust_device_posture_rule

- `input` is now a single nested attribute (`input = { ... }`) instead of a block (`input { ... }`).
- `match` is now a list of objects (`match = [{ ... }]`) instead of multiple block attribute (`match { ... }`).

## cloudflare_zero_trust_custom_dlp_profile / cloudflare_zero_trust_predefined_dlp_profile

- `context_awareness` is now a list of objects (`context_awareness = [{ ... }]`) instead of multiple block attribute (`context_awareness { ... }`).
- `entry` is now a list of objects (`entry = [{ ... }]`) instead of multiple block attribute (`entry { ... }`).
- `pattern` is now a list of objects (`pattern = [{ ... }]`) instead of multiple block attribute (`pattern { ... }`).
- `skip` is now a list of objects (`skip = [{ ... }]`) instead of multiple block attribute (`skip { ... }`).

## cloudflare_email_routing_catch_all

- `action` is now a list of objects (`action = [{ ... }]`) instead of multiple block attribute (`action { ... }`).
- `matcher` is now a list of objects (`matcher = [{ ... }]`) instead of multiple block attribute (`matcher { ... }`).

## cloudflare_email_routing_rule

- `action` is now a list of objects (`action = [{ ... }]`) instead of multiple block attribute (`action { ... }`).
- `matcher` is now a list of objects (`matcher = [{ ... }]`) instead of multiple block attribute (`matcher { ... }`).

## cloudflare_healthcheck

- `header` is now a list of objects (`header = [{ ... }]`) instead of multiple block attribute (`header { ... }`).

## cloudflare_list

- Items are no longer attached on the `cloudflare_list` resource. Instead, they should live in their own resources.

Before

```hcl
resource "cloudflare_list" "example" {
  account_id = "f037e56e89293a057740de681ac9abbe"
  item {
    ip = "198.51.100.1"
  }
}
```

After

```hcl
resource "cloudflare_list" "example" {
  account_id = "f037e56e89293a057740de681ac9abbe"
}

resource "cloudflare_list_item" "example" {
  account_id = "f037e56e89293a057740de681ac9abbe"
  list_id = cloudflare_list.example.id
  ip = "198.51.100.1"
}
```

## cloudflare_list_item

- `hostname` is now a single nested attribute (`hostname = { ... }`) instead of a block (`hostname { ... }`).
- `redirect` is now a single nested attribute (`redirect = { ... }`) instead of a block (`redirect { ... }`).

## cloudflare_load_balancer_monitor

- `header` is now a list of objects (`header = [{ ... }]`) instead of multiple block attribute (`header { ... }`).

## cloudflare_load_balancer_pool

- `header` is now a single nested attribute (`header = { ... }`) instead of a block (`header { ... }`).
- `load_shedding` is now a single nested attribute (`load_shedding = { ... }`) instead of a block (`load_shedding { ... }`).
- `origin_steering` is now a single nested attribute (`origin_steering = { ... }`) instead of a block (`origin_steering { ... }`).
- `origins` is now a list of objects (`origins = [{ ... }]`) instead of multiple block attribute (`origins { ... }`).

## cloudflare_logpush_job

- `output_options` is now a single nested attribute (`output_options = { ... }`) instead of a block (`output_options { ... }`).

## cloudflare_managed_transforms

- `managed_request_headers` is now a list of objects (`managed_request_headers = [{ ... }]`) instead of multiple block attribute (`managed_request_headers { ... }`).
- `managed_response_headers` is now a list of objects (`managed_response_headers = [{ ... }]`) instead of multiple block attribute (`managed_response_headers { ... }`).

## cloudflare_notification_policy

- `email_integration` is now a list of objects (`email_integration = [{ ... }]`) instead of multiple block attribute (`email_integration { ... }`).
- `filters` is now a single nested attribute (`filters = { ... }`) instead of a block (`filters { ... }`).
- `pagerduty_integration` is now a list of objects (`pagerduty_integration = [{ ... }]`) instead of multiple block attribute (`pagerduty_integration { ... }`).
- `webhooks_integration` is now a list of objects (`webhooks_integration = [{ ... }]`) instead of multiple block attribute (`webhooks_integration { ... }`).

## cloudflare_origin_ca_certificate

- `min_days_for_renewal` has been removed. Certificate renewal should be managed through external automation or lifecycle rules.

## cloudflare_pages_domain

- `domain` is now `name`.

  Before

  ```hcl
  resource "cloudflare_pages_domain" "example" {
    account_id   = "f037e56e89293a057740de681ac9abbe"
    project_name = "my-project"
    domain       = "example.com"
  }
  ```

  After

  ```hcl
  resource "cloudflare_pages_domain" "example" {
    account_id   = "f037e56e89293a057740de681ac9abbe"
    project_name = "my-project"
    name         = "example.com"
  }
  ```

## cloudflare_pages_project

- `build_config` is now a single nested attribute (`build_config = { ... }`) instead of a block (`build_config { ... }`).
- `config` is now a list of objects (`config = [{ ... }]`) instead of multiple block attribute (`config { ... }`).
- `deployment_configs` is now a single nested attribute (`deployment_configs = { ... }`) instead of a block (`deployment_configs { ... }`).
- `placement` is now a single nested attribute (`placement = { ... }`) instead of a block (`placement { ... }`).
- `preview` is now a single nested attribute (`preview = { ... }`) instead of a block (`preview { ... }`).
- `production` is now a single nested attribute (`production = { ... }`) instead of a block (`production { ... }`).
- `service_binding` is now a list of objects (`service_binding = [{ ... }]`) instead of multiple block attribute (`service_binding { ... }`).
- `source` is now a list of objects (`source = [{ ... }]`) instead of multiple block attribute (`source { ... }`).

## cloudflare_regional_hostname

- `timeouts` block has been removed.

## cloudflare_snippet

- `name` is now `snippet_name`.
- `main_module` is now `metadata.main_module`.
- `files` is now a list of objects (`files = [{ ... }]`) instead of multiple blocks (`files { ... }`).

  Before

  ```hcl
  resource "cloudflare_snippet" "example" {
    zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
    name        = "my-snippet"
    main_module = "main.js"

    files {
      name    = "main.js"
      content = "export default { async fetch(request) { return new Response('hello') } }"
    }
  }
  ```

  After

  ```hcl
  resource "cloudflare_snippet" "example" {
    zone_id      = "0da42c8d2132a9ddaf714f9e7c920711"
    snippet_name = "my-snippet"

    metadata = {
      main_module = "main.js"
    }

    files = [
      {
        name    = "main.js"
        content = "export default { async fetch(request) { return new Response('hello') } }"
      }
    ]
  }
  ```

## cloudflare_dns_record

- `name` now requires the full FQDN to match the API response instead of allowing a subdomain or `@` alias.
- `data` is now a single nested attribute (`data = { ... }`) instead of a block (`data { ... }`).
- `data.flag` is now a number (`flag = 0`) instead of a string (`flag = "0"`).
- `hostname` has been removed.
- `allow_overwrite` has been removed.

## cloudflare_zero_trust_risk_behavior

- `behavior` is now a list of objects (`behavior = [{ ... }]`) instead of multiple block attribute (`behavior { ... }`).

## cloudflare_ruleset

- `action_parameters` is now a single nested attribute (`action_parameters = { ... }`) instead of a block (`action_parameters { ... }`).
- `algorithms` is now a list of objects (`algorithms = [{ ... }]`) instead of multiple block attribute (`algorithms { ... }`).
- `autominify` is now a list of objects (`autominify = [{ ... }]`) instead of multiple block attribute (`autominify { ... }`).
- `browser_ttl` is now a list of objects (`browser_ttl = [{ ... }]`) instead of multiple block attribute (`browser_ttl { ... }`).
- `cache_key` is now a list of objects (`cache_key = [{ ... }]`) instead of multiple block attribute (`cache_key { ... }`).
- `categories` is now a list of objects (`categories = [{ ... }]`) instead of multiple block attribute (`categories { ... }`).
- `cookie` is now a list of objects (`cookie = [{ ... }]`) instead of multiple block attribute (`cookie { ... }`).
- `custom_key` is now a list of objects (`custom_key = [{ ... }]`) instead of multiple block attribute (`custom_key { ... }`).
- `edge_ttl` is now a list of objects (`edge_ttl = [{ ... }]`) instead of multiple block attribute (`edge_ttl { ... }`).
- `exposed_credential_check` is now a list of objects (`exposed_credential_check = [{ ... }]`) instead of multiple block attribute (`exposed_credential_check { ... }`).
- `from_list` is now a list of objects (`from_list = [{ ... }]`) instead of multiple block attribute (`from_list { ... }`).
- `from_value` is now a list of objects (`from_value = [{ ... }]`) instead of multiple block attribute (`from_value { ... }`).
- `header` is now a list of objects (`header = [{ ... }]`) instead of multiple block attribute (`header { ... }`).
- `headers` is now a map of attributes keyed by the name instead of multiple block attribute (`headers { ... }`).
- `host` is now a list of objects (`host = [{ ... }]`) instead of multiple block attribute (`host { ... }`).
- `logging` is now a single nested attribute (`logging = { ... }`) instead of a block (`logging { ... }`).
- `matched_data` is now a list of objects (`matched_data = [{ ... }]`) instead of multiple block attribute (`matched_data { ... }`).
- `origin` is now a list of objects (`origin = [{ ... }]`) instead of multiple block attribute (`origin { ... }`).
- `overrides` is now a list of objects (`overrides = [{ ... }]`) instead of multiple block attribute (`overrides { ... }`).
- `path` is now a list of objects (`path = [{ ... }]`) instead of multiple block attribute (`path { ... }`).
- `query_string` is now a list of objects (`query_string = [{ ... }]`) instead of multiple block attribute (`query_string { ... }`).
- `query` is now a list of objects (`query = [{ ... }]`) instead of multiple block attribute (`query { ... }`).
- `ratelimit` is now a list of objects (`ratelimit = [{ ... }]`) instead of multiple block attribute (`ratelimit { ... }`).
- `response` is now a single nested attribute (`response = { ... }`) instead of a block (`response { ... }`).
- `rules` is now a list of objects (`rules = [{ ... }]`) instead of multiple block attribute (`rules { ... }`).
- `serve_stale` is now a list of objects (`serve_stale = [{ ... }]`) instead of multiple block attribute (`serve_stale { ... }`).
- `sni` is now a list of objects (`sni = [{ ... }]`) instead of multiple block attribute (`sni { ... }`).
- `status_code_range` is now a list of objects (`status_code_range = [{ ... }]`) instead of multiple block attribute (`status_code_range { ... }`).
- `status_code_ttl` is now a list of objects (`status_code_ttl = [{ ... }]`) instead of multiple block attribute (`status_code_ttl { ... }`).
- `target_url` is now a list of objects (`target_url = [{ ... }]`) instead of multiple block attribute (`target_url { ... }`).
- `uri` is now a list of objects (`uri = [{ ... }]`) instead of multiple block attribute (`uri { ... }`).
- `user` is now a list of objects (`user = [{ ... }]`) instead of multiple block attribute (`user { ... }`).

## cloudflare_spectrum_application

- `dns` is now a single nested attribute (`dns = { ... }`) instead of a block (`dns { ... }`).
- `edge_ips` is now a single nested attribute (`edge_ips = { ... }`) instead of a block (`edge_ips { ... }`).
- `origin_dns` is now a single nested attribute (`origin_dns = { ... }`) instead of a block (`origin_dns { ... }`).
- `origin_port_range` is now a list of objects (`origin_port_range = [{ ... }]`) instead of multiple block attribute (`origin_port_range { ... }`).

## cloudflare_zero_trust_split_tunnels

- `tunnels` is now a list of objects (`tunnels = [{ ... }]`) instead of multiple block attribute (`tunnels { ... }`).

## cloudflare_zero_trust_gateway_settings

- `antivirus` is now a list of objects (`antivirus = [{ ... }]`) instead of multiple block attribute (`antivirus { ... }`).
- `block_page` is now a list of objects (`block_page = [{ ... }]`) instead of multiple block attribute (`block_page { ... }`).
- `body_scanning` is now a list of objects (`body_scanning = [{ ... }]`) instead of multiple block attribute (`body_scanning { ... }`).
- `custom_certificate` is now a list of objects (`custom_certificate = [{ ... }]`) instead of multiple block attribute (`custom_certificate { ... }`).
- `dns` is now a list of objects (`dns = [{ ... }]`) instead of multiple block attribute (`dns { ... }`).
- `extended_email_matching` is now a list of objects (`extended_email_matching = [{ ... }]`) instead of multiple block attribute (`extended_email_matching { ... }`).
- `fips` is now a list of objects (`fips = [{ ... }]`) instead of multiple block attribute (`fips { ... }`).
- `http` is now a list of objects (`http = [{ ... }]`) instead of multiple block attribute (`http { ... }`).
- `l4` is now a list of objects (`l4 = [{ ... }]`) instead of multiple block attribute (`l4 { ... }`).
- `logging` is now a list of objects (`logging = [{ ... }]`) instead of multiple block attribute (`logging { ... }`).
- `notification_settings` is now a list of objects (`notification_settings = [{ ... }]`) instead of multiple block attribute (`notification_settings { ... }`).
- `payload_log` is now a list of objects (`payload_log = [{ ... }]`) instead of multiple block attribute (`payload_log { ... }`).
- `proxy` is now a list of objects (`proxy = [{ ... }]`) instead of multiple block attribute (`proxy { ... }`).
- `settings_by_rule_type` is now a list of objects (`settings_by_rule_type = [{ ... }]`) instead of multiple block attribute (`settings_by_rule_type { ... }`).
- `ssh_session_log` is now a list of objects (`ssh_session_log = [{ ... }]`) instead of multiple block attribute (`ssh_session_log { ... }`).

## cloudflare_zero_trust_dns_location

- `networks` is now a list of objects (`networks = [{ ... }]`) instead of multiple block attribute (`networks { ... }`).

## cloudflare_zero_trust_gateway_policy

- **Review precedence before applying.** The v4 provider applied a name-based hash
  calculation, so live precedence can differ from configuration. The state
  upgrader preserves source precedence and tf-migrate preserves configured
  values; neither infers policy order by dividing large values. Assign unique
  v5 precedences while preserving the live order of all relevant policies,
  including allow exceptions and catch-all block policies. Do not mix API-scale
  values for some policies with configured-scale values for others. A planned
  precedence update changes actual policy ordering on apply. See
  [Gateway policy precedence review](https://registry.terraform.io/providers/cloudflare/cloudflare/latest/docs/guides/version-5-migration#gateway-policy-precedence-review).
- `biso_admin_controls` is now a single nested attribute (`biso_admin_controls = { ... }`) instead of a block (`biso_admin_controls { ... }`).
- `check_session` is now a single nested attribute (`check_session = { ... }`) instead of a block (`check_session { ... }`).
- `dns_resolvers` is now a single nested attribute (`dns_resolvers = { ... }`) instead of a block (`dns_resolvers { ... }`).
- `egress` is now a single nested attribute (`egress = { ... }`) instead of a block (`egress { ... }`).
- `ipv4` is now a list of objects (`ipv4 = [{ ... }]`) instead of multiple block attribute (`ipv4 { ... }`).
- `ipv6` is now a list of objects (`ipv6 = [{ ... }]`) instead of multiple block attribute (`ipv6 { ... }`).
- `l4override` is now a single nested attribute (`l4override = { ... }`) instead of a block (`l4override { ... }`).
- `notification_settings` is now a single nested attribute (`notification_settings = { ... }`) instead of a block (`notification_settings { ... }`).
- `payload_log` is now a single nested attribute (`payload_log = { ... }`) instead of a block (`payload_log { ... }`).
- `rule_settings` is now a single nested attribute (`rule_settings = { ... }`) instead of a block (`rule_settings { ... }`).
- `untrusted_cert` is now a single nested attribute (`untrusted_cert = { ... }`) instead of a block (`untrusted_cert { ... }`).

## cloudflare_zero_trust_tunnel_cloudflared_config

- `access` is now a list of objects (`access = [{ ... }]`) instead of multiple block attribute (`access { ... }`).
- `access` is now a single nested attribute (`access = { ... }`) instead of a block (`access { ... }`).
- `config` is now a single nested attribute (`config = { ... }`) instead of a block (`config { ... }`).
- `ingress_rule` is now a list of objects (`ingress_rule = [{ ... }]`) instead of multiple block attribute (`ingress_rule { ... }`).
- `ip_rules` is now a list of objects (`ip_rules = [{ ... }]`) instead of multiple block attribute (`ip_rules { ... }`).
- `origin_request` is now a list of objects (`origin_request = [{ ... }]`) instead of multiple block attribute (`origin_request { ... }`).
- `origin_request` is now a single nested attribute (`origin_request = { ... }`) instead of a block (`origin_request { ... }`).

## cloudflare_waiting_room

- `additional_routes` is now a list of objects (`additional_routes = [{ ... }]`) instead of multiple block attribute (`additional_routes { ... }`).

## cloudflare_waiting_room_rules

- `rules` is now a list of objects (`rules = [{ ... }]`) instead of multiple block attribute (`rules { ... }`).

## cloudflare_workers_script

!> While this resource is the direct migration path, it is no longer recommended. Please use the `cloudflare_worker`, `cloudflare_worker_version`, and `cloudflare_workers_deployment` resources instead. See how to use them in the [developer documentation](https://developers.cloudflare.com/workers/platform/infrastructure-as-code/).

- `name` is now `script_name`.
- `analytics_engine_binding` is now a list of objects (`analytics_engine_binding = [{ ... }]`) instead of multiple block attribute (`analytics_engine_binding { ... }`).
- `d1_database_binding` is now a list of objects (`d1_database_binding = [{ ... }]`) instead of multiple block attribute (`d1_database_binding { ... }`).
- `kv_namespace_binding` is now a list of objects (`kv_namespace_binding = [{ ... }]`) instead of multiple block attribute (`kv_namespace_binding { ... }`).
- `placement` is now a list of objects (`placement = [{ ... }]`) instead of multiple block attribute (`placement { ... }`).
- `plain_text_binding` is now a list of objects (`plain_text_binding = [{ ... }]`) instead of multiple block attribute (`plain_text_binding { ... }`).
- `queue_binding` is now a list of objects (`queue_binding = [{ ... }]`) instead of multiple block attribute (`queue_binding { ... }`).
- `r2_bucket_binding` is now a list of objects (`r2_bucket_binding = [{ ... }]`) instead of multiple block attribute (`r2_bucket_binding { ... }`).
- `secret_text_binding` is now a list of objects (`secret_text_binding = [{ ... }]`) instead of multiple block attribute (`secret_text_binding { ... }`).
- `service_binding` is now a list of objects (`service_binding = [{ ... }]`) instead of multiple block attribute (`service_binding { ... }`).
- `webassembly_binding` is now a list of objects (`webassembly_binding = [{ ... }]`) instead of multiple block attribute (`webassembly_binding { ... }`).

## cloudflare_turnstile_widget

- `domains` is now a list (`domains = [...]`) instead of a set (`domains = toset([...])`). Domains must be listed in alphabetical order to prevent drift.

  Before

  ```hcl
  resource "cloudflare_turnstile_widget" "example" {
    account_id = "f037e56e89293a057740de681ac9abbe"
    name       = "my-widget"
    domains    = toset(["test.example.com", "example.com"])
    mode       = "managed"
  }
  ```

  After

  ```hcl
  resource "cloudflare_turnstile_widget" "example" {
    account_id = "f037e56e89293a057740de681ac9abbe"
    name       = "my-widget"
    domains    = ["example.com", "test.example.com"]
    mode       = "managed"
  }
  ```

## cloudflare_worker_route / cloudflare_workers_route

- Renamed from `cloudflare_worker_route` to `cloudflare_workers_route`.
- `script_name` is now `script`.
- References to `cloudflare_workers_script.<name>.name` must be updated to `cloudflare_workers_script.<name>.id`.

  Before

  ```hcl
  resource "cloudflare_worker_route" "example" {
    zone_id     = "0da42c8d2132a9ddaf714f9e7c920711"
    pattern     = "example.com/*"
    script_name = cloudflare_workers_script.my_script.name
  }
  ```

  After

  ```hcl
  resource "cloudflare_workers_route" "example" {
    zone_id = "0da42c8d2132a9ddaf714f9e7c920711"
    pattern = "example.com/*"
    script  = cloudflare_workers_script.my_script.id
  }
  ```

## cloudflare_magic_wan_static_route

- `colo_names` is now `scope.colo_names`
- `colo_regions` is now `scope.colo_regions`

## cloudflare_page_rule

- `actions`is now a single nested attribute instead of a block.
- `ignore = true` is now `exclude = ["*"]`
- `ignore = false` is now `include = ["*"]`
- `cache_ttl_by_status` is now a map (`cache_ttl_by_status = { ... }`) instead of a list of objects (`cache_ttl_by_status = [{ ... }]`)

`ignore` was removed in v5. It is replaced by the `["*"]` wildcard, meaning
"every query string parameter". `["*"]` is only meaningful on its own: a mixed
list such as `["*", "session"]` is rejected, because the API cannot express
"all parameters, plus one named parameter".

`include` and `exclude` are alternatives — set one or the other, not both.

Before

```
resource "cloudflare_page_rule" "example" {
  target = "example.com"
  actions {
    cache_key_fields = {
      query_string = {
        ignore = true
      }
    }
  }
}
```

After

```
resource "cloudflare_page_rule" "example" {
  target = "example.com"
  actions = {
    cache_key_fields = {
      query_string = {
        exclude = ["*"]
      }
    }
  }
}
```

To include every query string parameter instead, `ignore = false` becomes
`include = ["*"]`.

~> Early v5 releases sent `["*"]` to the API as a one-element list naming a
parameter literally called `*`, which matches nothing. Rules migrated with one
of those releases silently drop every query string parameter from the cache
key. Upgrading the provider does not repair them on its own: `actions` is not
refreshed from the API, so config and state still agree and the plan is empty.
Force an update with `terraform apply -replace=ADDRESS`, or make a temporary
no-op change such as toggling `priority`.

[tf-migrate]: https://github.com/cloudflare/tf-migrate
[tf-migrate releases]: https://github.com/cloudflare/tf-migrate/releases
