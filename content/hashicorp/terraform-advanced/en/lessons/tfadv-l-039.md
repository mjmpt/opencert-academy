---
id: tfadv-l-039
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-6c
lang: en
title: Use dynamic provider credentials in HCP Terraform
summary: Configure run identity and cloud trust so provider access is temporary, scoped, and tied to the workspace.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cloud-docs/dynamic-provider-credentials
  title: Dynamic provider credentials in HCP Terraform
  checked: '2026-12-13'
  expect:
  - provision new, temporary credentials for each run
  - HCP Terraform generates a workload identity token
- url: https://developer.hashicorp.com/terraform/cloud-docs/variables/managing-variables
  title: Manage variables and variable sets in HCP Terraform
  checked: '2026-12-13'
  expect:
  - Marking a variable as sensitive makes it write-only
  - sensitive variables are included in logs and state files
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
A regional retailer runs Terraform plans and applies from HCP Terraform. The cloud access key is stored as a sensitive workspace variable, but it is long lived and shared by several environments. Security asks the platform team to remove static keys and restrict each run to the resources its workspace owns.
:::

## What you need to know

### Static variables and dynamic identity

A provider needs an identity that the target cloud accepts. A common setup stores a cloud access key in HCP Terraform as an environment variable or Terraform variable. Marking it sensitive makes it write-only in the HCP Terraform interface, but it does not turn a long-lived credential into a short-lived one. A secret may still be exposed through an incorrect provider configuration, logs, state, or an external system. HashiCorp warns that some sensitive variables can appear in logs and state files.

Dynamic provider credentials replace manually maintained keys with credentials issued for a run. HCP Terraform uses a workload identity token conforming to OpenID Connect (OIDC). The token identifies context such as the organization, workspace, and run stage. The cloud platform trusts a configured identity relationship, validates the token, and returns temporary credentials. The provider receives those credentials in the run environment. When the run finishes, that environment is torn down and the temporary credentials are discarded.

This changes credential lifecycle and attribution. A plan or apply can request an identity with permissions tied to a specific workspace or run phase. A role can be read-only for planning and permit changes for apply, if the cloud trust and provider configuration are designed that way. Dynamic credentials do not automatically make permissions least-privilege. The cloud role policy still determines which APIs and resources the issued identity can access.

### Trust has two sides

The cloud platform must trust tokens issued for the intended HCP Terraform organization and workspace. HCP Terraform must also be configured with provider-specific values that tell it how to obtain credentials. The trust policy should constrain issuer, audience, and relevant token claims according to that cloud's documented setup. A broad trust rule can let unintended workspaces assume a role. A narrowly scoped rule limits the impact of a compromised configuration or an accidental workspace selection.

Workspace configuration commonly uses provider-specific environment variable names. They are instructions for obtaining credentials, not the credentials themselves. Names and claim formats vary across AWS, Azure, Google Cloud, Vault, Kubernetes, and other integrations. Follow the exact platform setup page rather than translating variable names from another provider. For self-hosted HCP Terraform agents, check the documented minimum agent version before enabling the feature.

### Scope and operational boundaries

HCP Terraform workspaces define configuration, variables, state, and run context. A dynamic identity configuration is associated with a workspace. The cloud-side role can use token claims to distinguish the workspace and the plan or apply stage. This makes identity an operational boundary, but it is not a substitute for HCP Terraform team permissions. Users who can change workspace configuration, variables, or connected VCS sources may influence what runs under that workspace identity.

Vault can participate in dynamic credential workflows. Vault-backed dynamic credentials use secrets engines to issue temporary cloud credentials. This retains a central secrets service while avoiding a static provider key in the workspace. It adds a trust and availability dependency that must be designed and monitored. The selected architecture should match the organization's existing identity controls and incident response process.

## How it works in practice

The platform team starts with a non-production workspace named `retail-staging`. It creates a cloud role with only the permissions needed for staging resources, then configures the cloud identity provider to trust tokens from the intended HCP Terraform organization and workspace. It separately configures HCP Terraform's provider-specific workspace variables according to the cloud documentation. The sample below illustrates the shape of the trust decision, not a copy-paste cloud policy:

```text
token issuer: configured HCP Terraform OIDC issuer
audience:     value required by the target cloud
workspace:    platform/retail-staging
phase:        plan or apply, according to the role
role policy:  staging network and service resources only
```

The operator verifies each side independently. In the cloud console, the trust relationship names the expected issuer and limits accepted claims. The role policy grants only the staging actions. In HCP Terraform, the workspace's Variables page shows a summary of configured dynamic credential sets. Provider configuration refers to the target cloud in its normal way. It does not contain a pasted access key.

Before a production rollout, the team runs a plan and checks the cloud audit log for the assumed identity. The log should identify the expected role and principal context. The team also verifies a deliberately denied action in a controlled environment. A successful plan alone proves only that the plan's required API calls were allowed. It does not prove that the role has no excess privileges.

If plans and applies need different permissions, configure distinct roles through the provider's documented plan and apply settings. Queries that use dynamic credentials follow the plan credential configuration; when separate roles are configured, queries use the plan role. This distinction matters when a query reads inventory or data sources without applying infrastructure changes. Avoid granting an apply role to a read-only query path just for convenience.

For a migration, first identify every workspace using a static credential and the provider aliases it serves. Establish the cloud trust and test it on a low-risk workspace. Then remove the static value only after a run confirms the new identity works. Rotate or revoke the old key through the cloud's normal process. Removing a variable from HCP Terraform does not revoke a key that was already issued by the cloud provider.

## Comparison

| Concern | Static workspace credential | Dynamic provider credential |
|---|---|---|
| Issuance | Created and rotated by an operator or secret system | Issued for a run after identity trust succeeds |
| Lifetime | Often persists until explicitly rotated or revoked | Temporary for the run, then discarded with its environment |
| Scope | Depends on the stored credential's permissions | Cloud role can use workspace and run claims to scope access |
| Main setup work | Store and protect the secret | Configure trust, role permissions, and workspace variables |
| Failure modes | Expiry, leakage, stale rotation, excessive permissions | Claim mismatch, trust error, role policy error, or issuer reachability |

Dynamic credentials reduce manual secret handling. They do not remove the need to review permissions, protect workspace configuration, or investigate cloud audit events.

### Migrate a workspace without widening trust

The security team moves one staging workspace from a static key to dynamic credentials. After configuration, the plan fails before reading resources. The first theory is that the cloud role lacks read permissions. A second is that the cloud rejected the workload identity token. The run diagnostic indicates that the trust relationship did not accept the workspace claim. The audit system contains no successful role assumption for that run, which supports the trust failure explanation. Granting broader resource permissions would not fix a token rejected before the role is assumed.

The operator compares the HCP Terraform organization and workspace identity with the cloud trust conditions, then checks the configured issuer and audience against the provider's documented setup. They correct only the mismatched condition and rerun the staging plan. The cloud audit event now names the expected role and workspace context. A controlled denied action confirms the role does not have unrelated authority. Only after these checks does the team remove the old static variable from the workspace. It separately revokes the old key at the cloud provider because deleting the HCP Terraform value does not invalidate a credential already issued. The change record tracks the workspace, role, trust claim, run identity, and key revocation status. Production migration follows the same evidence sequence, but its access policy remains independently scoped. If a future run identifies the expected principal and then receives an authorization denial, that is a role policy issue and should be handled separately from token trust.

:::predict A staging run fails before role assumption, and the cloud audit log records no successful assumption. The diagnostic identifies a workspace claim mismatch. Should the team grant the role more resource permissions?
No. The token is rejected before the role policy governs resource access. Compare the actual workspace identity with the cloud trust condition and correct the specific mismatch. Confirm a subsequent audit event shows the intended role and workspace, then test least privilege. Change role permissions only if a later request by the correct principal is denied.
:::

:::warning Common pitfalls
- Treating the HCP Terraform sensitive checkbox as encryption or rotation. It controls how the value is exposed in the UI and API, not its lifetime in the cloud.
- Trusting every workspace from an organization. Constrain claims to the intended workspace and run phase where the cloud supports it.
- Giving a plan role write permissions because apply uses the same provider. Separate roles when the documented provider integration supports that separation.
- Removing a workspace variable before verifying identity trust. A claim or audience mismatch can stop runs from reaching provider operations.
- Assuming variable removal revokes the underlying cloud key. Revoke or rotate that key with the cloud provider.
- Checking only that a plan succeeds. Review the cloud role policy and audit principal to confirm both least privilege and expected identity.
:::

:::exam-lens Exam focus
- Explain why dynamic provider credentials reduce reliance on long-lived static keys.
- Trace the token exchange from HCP Terraform through cloud validation to temporary credentials.
- Identify the trust relationship, cloud role policy, and workspace configuration as separate setup steps.
- Distinguish plan and apply permissions when the provider integration supports separate roles.
- Recognize the limits of marking a workspace variable sensitive.
:::

## Summary

- HCP Terraform can request temporary provider credentials for each run using an OIDC workload identity token.
- The cloud validates token claims and returns credentials for the role it trusts.
- Workspace identity and role policy must both be narrowly scoped.
- Sensitive variables are write-only in the UI, but are not a replacement for dynamic identity.
- Revoke old static keys at the provider after migration.
