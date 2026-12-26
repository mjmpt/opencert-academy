---
id: vaultadv-l-040
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-8b
lang: en
title: Render and maintain secrets with Vault Agent templates
summary: Configure templates to retrieve Vault data, render protected files, handle missing keys, and
  refresh output according to secret lifecycle.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/agent-and-proxy/agent/template
  title: Use Vault Agent templates
  checked: '2026-12-13'
  expect:
  - Use Vault Agent templates
- url: https://developer.hashicorp.com/vault/docs/agent-and-proxy/agent
  title: What is Vault Agent?
  checked: '2026-12-13'
  expect:
  - templating
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional logistics company has a service that reads a database password from a Vault KV v2 path at startup. The password is rotated by the security team, but the service keeps using the old value until an operator restarts the host. The platform team needs Agent to render the approved key into a service-readable file and refresh it safely.
:::

## What you need to know

### A template is a secret retrieval and rendering rule

Vault Agent templating uses Consul Template syntax to retrieve secrets and render output. A `template` stanza identifies either inline `contents` or a source template file, and a destination file. Multiple stanzas can render different outputs. The `secret` function retrieves a secret path; `pkiCert` is designed for certificates issued by the PKI secrets engine and has certificate-specific refresh behavior. These functions are not interchangeable in every use case.

Templating requires Agent to obtain a token, commonly through auto-auth. Agent retrieves the data with that token and renders on the host. The resulting file is a local copy of secret material. Protect its parent directory and permissions, and ensure the service can read only what it needs. A successful Vault policy check does not control local readers after the value has been rendered.

### Match the template to the secret engine response

KV v2 responses nest user values under `Data.data`. A template that reads the wrong response field can produce empty output or a missing-value marker. Review the engine's API shape and use the exact mount and path. For example, `secret/payments` is an API path convention often used by KV v2, while template examples may use the logical path configured for the `secret` function. Confirm the path against the mount and Agent's documented template behavior for the deployed version. Avoid assuming that a KV v1 and KV v2 response have the same nesting.

Set `error_on_missing_key = true` when a required field must never render as an empty placeholder. By default, a missing key can be ignored or rendered as `<no value>`. A missing secret path itself errors. If the required response key is absent, configuring `template_config.exit_on_retry_failure = true` as well tells Agent to exit after retries fail. Plan how the service manager detects the failure and alerts an operator. This strict behavior is useful when stale or incomplete configuration would be unsafe, but should be paired with a recovery path.

### Refresh behavior depends on the secret type

A renewable secret or token is renewed after two thirds of its lease duration has elapsed. A non-renewable or unleased value is fetched periodically, five minutes by default, configurable through `static_secret_render_interval`. A non-renewable leased secret is refreshed near the configured fraction of its TTL, with jitter. The default threshold is 0.9. These behaviors mean a template is not necessarily re-rendered immediately when an administrator edits a static secret. Set expectations around the refresh interval and do not claim that a file update is instantaneous.

For certificates, use `pkiCert` when practical. It avoids unnecessarily requesting a new certificate after Agent restarts or reauthenticates while the current rendered certificate remains valid. The `secret` function can fetch a certificate too, but its startup and reauthentication behavior may cause extra issuance. The certificate's expiry is important in the refresh decision. Store private keys with permissions appropriate to the service and keep certificates and keys in separate files where the application expects them.

### Destination behavior is part of the security design

The template destination is required. Agent can create parent directories by default, but directory creation does not establish your intended owner, group, mount policy, or service lifecycle. If no file exists, the documented default file mode is 0644. For credentials, specify restrictive permissions such as 0600 or a deliberate group-readable mode and verify actual ownership after rendering. Consider backups: the default behavior keeps one previous version when backup is enabled. That copy also contains secret data and must be included in retention and access reviews.

If a command should reload a service after output changes, use the documented exec facility where appropriate. It runs only when rendered content changes and has a timeout. Prefer an argument array to reduce command parsing ambiguity. Agent is not a process monitor or init system, so systemd or the container orchestrator should own Agent and application process supervision.

## How it works in practice

Assume the KV v2 mount is `secret`, and the service expects one database password in a protected file. A source template can be:

```gotemplate
{{ with secret "secret/payments" }}
{{ .Data.data.password }}
{{ end }}
```

A corresponding Agent configuration can set an explicit destination and strict key handling:

```hcl
template {
  source              = "/etc/vault/templates/db-password.ctmpl"
  destination         = "/run/logistics/db-password"
  perms               = "0600"
  error_on_missing_key = true
}

template_config {
  static_secret_render_interval = "2m"
  exit_on_retry_failure = true
}
```

The interval is an operational choice, not a guarantee of immediate rotation. Use an interval that matches the organization's load and rotation requirements. The workload policy should allow only the required read path. Before enabling the service, run Agent in a controlled environment and verify the resulting file contains the expected field, has the expected owner and mode, and is readable by the target service account only.

For a rotation test, update the KV value using the approved operator workflow, then observe Agent's sanitized log and the destination modification time. Confirm the application reload mechanism actually consumes the new value. If the service reads credentials only at process start, a rendered update alone is insufficient. A template `exec` hook or service-specific reload integration can bridge that gap, but should not restart a production service on every Agent poll. Test failure behavior by temporarily using an invalid key name in a nonproduction copy. Confirm Agent reports an error and follows the configured retry and exit policy without writing a misleading credential.

## Comparison

| Secret or template case | Refresh pattern | Design implication |
|---|---|---|
| Renewable leased value | Renew after two thirds of lease duration | Agent can maintain a renewable lease while keeping output current |
| Static, non-leased KV value | Periodic fetch, five minutes by default | Configure interval to balance update delay and Vault request load |
| Non-renewable leased credential | Refresh near TTL threshold with jitter | Validate the threshold against the service's credential expiry needs |
| PKI certificate with `pkiCert` | Fetch when absent or expired | Avoids unnecessary certificate generation on ordinary Agent restart |
| Missing required field | Configurable strict key error | Combine strict key validation with an explicit alert and recovery path |

## Worked case: A rotation is absent from the application

A KV v2 password is changed through the approved operator workflow. Agent logs show a later successful render, and the destination file modification time advances. The file contains the new expected field and has the configured restrictive mode, but the running application continues to authenticate with the old password until its process is restarted. The team considers a wrong KV response path, a failed Agent refresh, or an application that reads the file only at startup. The successful render and changed file evidence argue against the first two explanations. Confirm the application's documented reload behavior and arrange a controlled reload mechanism if needed. Avoid repeatedly lowering the render interval, because that would increase reads without causing a process that caches credentials to reload. Test the complete sequence in a nonproduction environment: rotate, observe render, verify file ownership and content safely, trigger the supported reload, then confirm the application uses the new credential. Keep secret values out of logs and record timestamps and status instead.

:::predict Agent successfully rendered the rotated value and updated the protected file, but the running process keeps using the old credential until restart. What failed?
The render succeeded; the application is not reloading or rereading the file. Add or use a controlled application reload integration and validate the full rotation sequence. A shorter Vault polling interval alone cannot update a cached process value.
:::

:::warning Common pitfalls
- Using the wrong KV response nesting. Check the engine version and returned data shape before writing the field expression.
- Leaving `error_on_missing_key` disabled for a required credential. A placeholder can look like a successful render to a downstream process.
- Expecting static KV changes to appear instantly. Account for the configured periodic render interval.
- Leaving credential file permissions at 0644. Specify and verify a restrictive mode and directory access.
- Forgetting that backups preserve previous secret values. Protect or disable backups according to the rollback policy.
- Assuming that a file update reloads the application. Confirm the application watches the file or arrange a controlled reload hook.
:::

:::exam-lens Exam focus
- Select `secret` or `pkiCert` based on the data type and renewal needs.
- Configure source or contents, destination, permissions, and missing-key behavior coherently.
- Distinguish refresh behavior for renewable, static, and non-renewable leased data.
- Explain how strict template errors interact with Agent retry and exit behavior.
- Include local file access and application reload behavior in the design.
:::

## Summary

- Templates retrieve Vault values and render them to local files or supported environment templates.
- The response shape determines the correct template field path.
- Secret lifecycle controls refresh timing, while static values use a periodic interval.
- Missing-key policy, destination permissions, and backups affect reliability and exposure.
- Validate that the application consumes updated output and that failures are visible.
