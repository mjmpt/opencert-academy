---
id: tf-l-4h
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4h
lang: en
title: Sensitive values and Vault-backed credentials
summary: Keep credentials out of configuration artifacts and distinguish display redaction
  from preventing values from entering plans and state.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/manage-sensitive-data
  title: Manage sensitive data in your configuration
  checked: '2026-12-12'
  expect:
  - sensitive argument
  - ephemeral argument
- url: https://developer.hashicorp.com/terraform/tutorials/secrets/secrets-vault
  title: Inject secrets into Terraform using the Vault provider
  checked: '2026-12-12'
  expect:
  - configure AWS Secrets Engine in Vault
  - appropriately scoped & short-lived AWS credentials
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
During a security review, an engineer finds a database password in a saved plan attached to a ticket. The plan is about to be copied into a broad project archive. The team already operates Vault and can issue short-lived credentials for deployments. The change owner must stop distributing the exposed artifact, choose how Terraform receives the credential, and understand which values remain in plan or state so access controls can be set before the next run.
:::

## What you need to know

### Marking a value sensitive controls display

Terraform variables and outputs can be marked `sensitive`. Terraform then redacts their values in normal CLI output. This label is useful for reducing accidental disclosure in terminal recordings and CI logs. It is not encryption, access control, or a promise that the value is absent from state. If a sensitive value is used by a resource argument that Terraform records, the value can still appear in the state and plan data.

This distinction matters during incident response. Redacted plan output does not prove that the underlying plan file is safe to distribute. State access must be protected, backups need equivalent controls, and saved plan files should be treated as sensitive artifacts. Logs, crash files, shell history, and diagnostic bundles also need handling rules appropriate to their contents.

### Ephemeral values and write-only arguments change persistence

Terraform provides ephemeral variables and ephemeral resources for values that should not be persisted in plan or state files. Ephemeral values are available only in supported contexts, so review the language documentation and the receiving resource argument before designing around them. A resource with a write-only argument can accept a secret without Terraform storing that argument value in state. The receiving provider and remote service still handle the value, so this reduces one persistence path rather than eliminating every exposure path.

Use the least-persistent feature that the actual resource supports. If a provider only offers an ordinary password argument, marking an input sensitive hides routine output but does not stop that argument from being stored. A deployment process should explicitly account for that limitation and secure state accordingly.

### Vault centralizes secret lifecycle and access

HashiCorp Vault stores and controls access to secrets. Terraform can use the Vault provider to read a secret or request dynamic credentials for another provider. A Vault operator can configure an engine and policy; a Terraform operator authenticates with an identity that has only the required capabilities. For cloud credentials, a secrets engine can generate scoped, short-lived credentials instead of requiring a long-lived key in the Terraform repository.

Authentication is the first secret-management decision. Do not hard-code a Vault token in a `.tf` file or commit it in a variable file. Use the supported authentication mechanism for the execution environment, such as workload identity or an environment-provided token where configured. Keep the token out of command arguments and logs. Apply least privilege to the Vault policy and separate the ability to configure an engine from the ability to read a specific secret.

### State remains a security boundary

State maps Terraform addresses to real objects and may contain values that providers return or arguments that Terraform must retain. Remote state does not become safe merely because it is remote. Use a backend with authentication, authorization, encryption at rest and in transit, auditability, and locking where available. Restrict who can read state, and consider how state snapshots and plan files are retained and deleted.

A secret fetched from Vault can still become part of a plan or state if Terraform passes it to a persistent resource argument. Vault solves secret storage and issuance. Terraform's handling of the resulting value depends on the argument and language features. The design review should trace the value from authentication, through data source or ephemeral value, into the provider argument, then into logs and state.

### Rotation changes both the source and the consumer

A dynamic credential has a lease or lifetime controlled by its secrets engine. The run must authenticate, request the credential, use it for the intended resource operation, and avoid storing it longer than required. If Terraform needs to converge later, the identity and credential renewal path must still be available. A static secret rotation similarly requires coordination with the service that accepts the old and new values.

Rotation is not just editing a Terraform variable. Revoke or expire the old credential at its issuer, update the consumer safely, and verify that the old value no longer authenticates. Do not print the value to prove rotation. Use authentication success, metadata, or a nonsecret identifier as evidence.

## How it works in practice

The database team uses Vault's AWS secrets engine to obtain temporary AWS credentials for a run. The Vault endpoint and authentication are supplied by the runner environment, while the Terraform configuration declares provider behavior and reads the generated credential. The exact Vault mount, role, policy, and authentication method are environment-specific and must already be configured by the Vault administrator.

```hcl
terraform {
  required_providers {
    vault = {
      source  = "hashicorp/vault"
      version = "~> 4.0"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "vault" {}

data "vault_aws_access_credentials" "deployment" {
  backend = "aws"
  role    = "terraform-deploy"
}

provider "aws" {
  region     = var.aws_region
  access_key = data.vault_aws_access_credentials.deployment.access_key
  secret_key = data.vault_aws_access_credentials.deployment.secret_key
}
```

The provider versions are illustrative constraints and should be selected to match the tested provider set for the organization. The runner must authenticate to Vault before Terraform can read the credentials. Do not add a `token` argument containing a literal secret. This pattern demonstrates credential flow; a production design must review provider behavior and the state implications of the credential data source. If the credential fields persist in Terraform state, protect that state and prefer an integration that can avoid persistence when supported.

Use a saved plan only within the controlled change system. Keep the plan and state in protected storage, limit downloads, and remove temporary copies under the retention policy. The ticket should record the Vault role, run identity, and rotation result, not credential material. When a plan is rejected, do not attach it to a broadly visible issue before checking whether it contains values.

| Technique | What it protects | What it does not guarantee |
|---|---|---|
| `sensitive = true` | Redacts normal Terraform display | Removes values from state or plan files |
| Ephemeral value | Avoids persistence in supported contexts | Works with every resource argument |
| Write-only argument | Avoids retaining the argument value in state | Hides the value from the provider or remote API |
| Vault secret engine | Controls issuance, access, and lifecycle | Prevents Terraform from persisting a fetched value |

### Review the attached plan

The release ticket contains two attachments. One is a screenshot of a redacted proposal. The other is the saved plan that the deployment runner will use. A reviewer argues that the screenshot proves both files are safe. The incident lead asks for a decision before the ticket is copied to a wider support group.

Start with the artifact inventory. Identify which job produced the plan, where that job stored it, and which groups could retrieve a copy. Ask the ticket owner to restrict access under the incident procedure. Preserve the access record without printing a credential or attaching another copy. A reviewer who needs to understand the planned infrastructure changes can use a separate, reviewed summary. Leave the executable plan in the controlled deployment system.

The job used a temporary credential. Check its validity period with the credential owner and follow the response process if exposure is suspected. Expiry limits the lifetime of that credential. It cannot remove other sensitive values already recorded in an artifact. Review the state storage permissions and artifact retention rules independently.

For the next run, trace the input through its destination argument. Confirm whether the selected Terraform and provider versions support a nonpersistent path for that argument. Where persistence is necessary, document who can read the stored artifact and how long it remains available. Test the revised workflow with synthetic data before handling another production plan.

:::predict A screenshot hides the password, but the job also uploaded its saved plan to a shared ticket. Can the support team forward both attachments?
No. Redaction describes what the screenshot shows. The plan can contain the underlying value. Restrict access to the plan, review the exposure with the credential owner and share only a reviewed summary of the relevant changes.
:::

:::warning Common pitfalls
- **Equating redaction with non-persistence.** Sensitive marking primarily controls display. Inspect whether the destination argument is persisted.
- **Committing a Vault token in a variable file.** The token becomes another leaked credential. Use an approved runtime authentication path.
- **Assuming remote state needs no protection.** Remote backends still require tight read permissions and protected backups.
- **Passing long-lived cloud keys to every run.** Prefer scoped, time-limited credentials when the platform supports them.
- **Ignoring provider state behavior.** Trace credentials through data sources and resource arguments before deciding that Vault alone solves exposure.
- **Printing secrets during troubleshooting.** Verify identity and credential metadata without showing the actual value.
:::

:::exam-lens Exam focus
- Distinguish sensitive display redaction from state and plan persistence.
- Recognize the use of ephemeral values and write-only arguments where supported.
- Explain how Vault can supply secrets or dynamic credentials to Terraform.
- Trace the exposure path from authentication to provider argument and state.
:::

## Summary

- Sensitive marking redacts routine output but does not encrypt state.
- Ephemeral values and write-only arguments reduce persistence only in supported contexts.
- Vault can issue scoped, short-lived credentials and enforce access policy.
- A Vault-fetched secret can still enter Terraform state through a persistent argument.
- Protect plans, state, backups, logs, and authentication material.
- Rotate credentials at the issuing service and verify without printing values.
