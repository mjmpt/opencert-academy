---
id: tfadv-l-022
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2f
lang: en
title: Integrate Vault without overstating Terraform secrecy
summary: Retrieve secrets through an authenticated Vault workflow, limit Terraform
  exposure, and recognize when Terraform state becomes another copy of a secret.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/manage-sensitive-data
  title: Manage sensitive data in your configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Terraform stores those secrets in its state and plan files
  - Ephemeral values are available at runtime
- url: https://developer.hashicorp.com/vault/docs/secrets/kv/kv-v2
  title: Key/Value v2 secrets engine (HashiCorp)
  checked: '2026-12-13'
  expect:
  - versioned key value secrets engine
- url: https://developer.hashicorp.com/terraform/tutorials/pro-cert/adv-review
  title: Advanced exam content list (HashiCorp)
  checked: '2026-12-13'
  expect:
  - using Vault for secrets management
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
A payments company stores application credentials in Vault and deploys a managed database with Terraform. A security review finds that the pipeline token is long-lived and the Vault result is passed through a Terraform data source. The team needs a safer authentication path and an honest account of where the retrieved password can persist.
:::

## What you need to know

### Vault centralizes secret ownership

A secret engine defines how a class of secrets is stored or generated. The Key/Value version 2 engine stores versioned key/value data, which can support controlled updates and recovery of prior versions under the configured policy. Terraform can interact with Vault through its provider, but central storage does not make downstream copies disappear.

Terraform may need a secret value while planning or applying a resource. If a data source reads a password and a provider resource consumes it, the value becomes part of Terraform’s evaluation. Depending on the provider schema and Terraform version, it can also appear in plan or state data. Marking the variable or output sensitive controls normal presentation, but it is not a guarantee of non-persistence. Be explicit in the design review: Vault is the source of truth, and Terraform state may still hold a usable copy.

### Authenticate the workload with a bounded identity

The provider needs a way to authenticate to Vault. Prefer a workload identity or short-lived token flow supported by the deployment environment and the provider configuration. Give the identity the minimum policy required to read only the required secret path. Avoid putting a Vault token in a committed provider block or variable default. Avoid printing token values in shell commands, debug logs, or CI diagnostics.

Authentication and authorization are separate decisions. Authentication establishes which workload is making the request. The Vault policy decides what that identity may read. A pipeline that can read every production secret has a broad blast radius even if its token expires quickly. Scope both the identity and the path policy, and make the credential lifecycle part of the CI design.

### Understand the Terraform persistence point

When a provider data source reads a secret, Terraform records dependency and evaluation information for its normal workflow. Sensitive marking can redact the value in CLI output. It does not convert an ordinary data source into a transient channel. If the secret is copied into a managed resource argument that is stored by the provider, state can contain that attribute. A saved plan is also sensitive and should receive storage and access protections.

There are several possible designs. The application can retrieve its runtime secret directly from Vault using its own workload identity, so Terraform provisions identity and policy rather than reading the password. Alternatively, Terraform can read the value when it must configure a resource, with the explicit acceptance that state access is highly sensitive. Newer Terraform versions and compatible resources may provide ephemeral or write-only support, but such support is specific. A Terraform 1.6 workflow should not assume those later language features.

### Keep data paths and secret paths distinct

Vault KV v2 uses a versioned key/value API. The Vault UI path and the API path may differ because the API includes the mount and version prefix. Follow the provider’s documented data source schema for the engine version and mount. A path typo, wrong namespace, or missing policy capability can look like an authentication failure unless logs are read carefully.

Do not put the secret value in a Terraform output just to make it available to a deployment script. If Terraform needs to pass a nonsecret identifier, output that identifier. If an application needs the password at runtime, have the application obtain it under its own identity when practical.

### Compare integration patterns

| Pattern | Terraform handles secret value? | Typical security consideration |
|---|---:|---|
| Application retrieves from Vault at runtime | No, if Terraform only provisions identity and policy | Runtime identity and network access must be secured |
| Terraform data source reads Vault secret | Yes | State and plans can become secret stores too |
| Secret passed as sensitive input variable | Yes | Redaction helps, but inputs can persist in state or plans |
| Supported ephemeral or write-only argument | Potentially avoids persistence for that use | Requires compatible Terraform version and provider schema |

The simplest secure option depends on resource behavior. A database bootstrap password may be needed during provisioning, while a running application may be able to retrieve credentials dynamically. The review should identify which component needs the value, how long it needs it, and whether that component can authenticate directly.

## How it works in practice

The payments team first chooses the preferred design: the application obtains its database credential at runtime. Terraform creates the workload identity and the minimum Vault policy. It does not read the actual password into its own graph. The provider uses the CI workload’s supported authentication mechanism, with endpoint and authentication settings injected by the runner rather than committed to source control.

If the database service requires Terraform to set a bootstrap password, the team documents that Terraform will handle the value and protects state accordingly. The illustrative configuration shows the shape of a KV v2 lookup, but the exact provider arguments must match the pinned Vault provider version and configured mount.

```hcl
data "vault_kv_secret_v2" "database" {
  mount = "kv"
  name  = "payments/database"
}

variable "database_password_override" {
  type      = string
  sensitive = true
  default   = null
}

locals {
  database_password = coalesce(
    var.database_password_override,
    data.vault_kv_secret_v2.database.data["password"]
  )
}
```

The example is intentionally not an instruction to expose the local value. `sensitive` does not automatically make every expression safe to publish, and the Vault data source itself must be treated as secret-bearing. In an actual configuration, confirm type compatibility and whether the chosen provider marks its returned attributes sensitive. Do not rely on provider display behavior as a substitute for state access controls.

The change proceeds in a controlled sequence. First, the Vault administrator creates a policy that permits reading only the required path. Second, the CI identity is bound to that policy using the deployment system’s supported short-lived authentication. Third, the team runs a plan in a restricted environment and checks that no value is echoed by wrappers or diagnostics. Fourth, the team applies during the approved window and verifies that the application can authenticate. Finally, it checks that the state backend and any saved plan are accessible only to the deployment roles that require them.

For troubleshooting, separate failures into categories. A connection error points to DNS, network, or TLS configuration. An authentication error means Vault did not accept the workload identity or token. A permission error means authentication succeeded but the policy did not authorize the path or operation. A missing-key error means the path or key name does not match the stored record. Avoid enabling verbose logs until you know whether the provider or wrapper could print sensitive request data.

If a token or password reaches an unrestricted log, restrict access to the log, rotate the exposed credential, and review retention and downstream copies. Removing a secret from the current configuration does not erase it from prior state versions, saved plans, backups, or build artifacts. Vault versioning can help manage secret updates, but it does not retroactively revoke copies Terraform already recorded.

:::predict A Vault KV v2 path returns the expected database credential during a deployment. The pipeline log contains no password, but the Terraform state review shows the value in an attribute for the managed database. The service owner argues that Vault integration means Terraform never stores the secret. Which evidence should decide the review?
The state attribute is decisive. Vault can centralize secret ownership and provide a controlled retrieval path, but passing a retrieved value into an ordinary managed resource can make it part of Terraform state. A clean pipeline log only proves that this log did not display the password. It does not establish that state, saved plans, or provider responses omit it. The team should identify whether the receiving argument supports an ephemeral value in the configuration and Terraform version in use. If not, restrict state and plan access, use a short-lived authenticated pipeline identity, and document the persistence boundary. Rotate the credential if the reviewed state was available beyond the authorized group. The finding is not evidence that Vault failed; it is evidence that retrieval and downstream persistence are separate controls.
:::

:::warning Common pitfalls
- **Assuming Vault means Terraform never sees the value.** A data source explicitly returns data to Terraform.
- **Using a broad Vault policy for convenience.** Scope access to the narrow path and workload identity.
- **Hard-coding a Vault token in provider configuration.** Use the deployment system’s supported identity or secret injection.
- **Printing the secret as an output.** Return nonsecret identifiers and let the consuming workload retrieve its own runtime credential.
- **Ignoring state history and saved plans.** Include backups and artifacts in the exposure review.
- **Assuming KV v2 paths are interchangeable with UI paths.** Confirm the mount, API path, and provider schema for the pinned version.
:::

:::exam-lens Exam focus
- Explain how Vault can centralize secret access without eliminating Terraform persistence risks.
- Choose workload identities and policies with narrow access to the required secret path.
- Compare Terraform-time retrieval with application-time retrieval.
- Treat data sources, plans, state, logs, and outputs as possible exposure points.
- Check the exact Terraform and provider version before relying on ephemeral behavior.
:::

## Summary

- Vault is a central secret system, but Terraform can create additional copies when it reads values.
- A Vault data source is a Terraform input and must be considered during state and plan risk analysis.
- Prefer runtime retrieval by the workload when Terraform does not need the secret.
- Bound both the identity and its Vault policy to the actual need.
- Sensitive marking affects routine display, while access controls protect stored artifacts.
- Validate KV engine paths and provider schema against the pinned versions.
