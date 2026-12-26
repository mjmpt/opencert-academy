---
id: gcd-l-020
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-2.3
lang: en
title: Replace long-lived keys with short-lived workload credentials
summary: Replace long-lived keys with short-lived workload credentials.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/iam/docs/workload-identity-federation
  title: Workload Identity Federation (Google Cloud)
  checked: '2026-12-13'
  expect:
  - instead of service account keys
  - short-lived access token
- url: https://docs.cloud.google.com/iam/docs/service-account-creds
  title: Service account credentials (Google Cloud)
  checked: '2026-12-13'
  expect:
  - expire after 1 hour
  - less risk than long-lived credentials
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
A software company runs its build workers in an external CI platform and stores a downloaded service account key in a protected variable. A security review finds that the key has broad permissions and no reliable expiry. The platform team needs a workload identity flow that can issue temporary access and limit which CI jobs may use it.
:::

## What you need to know

### Why long-lived keys are difficult to contain
A service account key is a credential that can be copied and used outside the environment where it was created. If it leaks into a job log, artifact, or developer machine, the holder may continue authenticating until the key is disabled or deleted. Rotation reduces exposure duration but requires tracking every consumer and replacing the value safely. A key also creates an enduring secret that CI must protect.

Google Cloud supports short-lived service account credentials. These are OAuth access tokens that expire, by default, after one hour. Short-lived credentials reduce the time a stolen token remains useful compared with a long-lived key. They do not remove the need for least privilege, secure identity proof, or audit logging. A token with broad roles can still cause harm while valid.

For workloads running outside Google Cloud, Workload Identity Federation lets an external identity provider establish the workload’s identity without requiring a service account key. The workload exchanges its external identity token through the Security Token Service and can receive a federated token for direct resource access, or impersonate a service account where that pattern is needed. The external provider, pool, provider mapping, attribute conditions, and IAM bindings together determine which identities can enter the trust relationship.

### Constrain the trust boundary
Create a separate workload identity pool or provider configuration appropriate to the external platform and its trust model. Map stable claims from the external identity token to Google attributes. Conditions should constrain the repository, organization, branch, environment, or other claims that distinguish approved jobs. A condition that trusts every identity from a provider is broader than a condition limited to the expected production repository and protected branch.

Grant the federated principal only the resource roles it needs. Direct resource access can avoid service account impersonation when supported by the target API. If an API or operational pattern needs a service account, permit the external principal to impersonate a dedicated service account and give that account the narrow roles needed. Use a distinct identity per application or pipeline where access needs differ. This makes audit logs easier to interpret and reduces cross-project blast radius.

Use short-lived credentials for each job rather than persisting a token between runs. Protect the external CI configuration as part of the security boundary. A malicious change to a trusted workflow or branch can obtain credentials if the trust condition allows it. Require review for changes to identity configuration and pipeline definitions, and monitor IAM and federation changes.

### Compare credentials and access patterns
| Pattern | Credential lifetime | Suitable use | Main risk to manage |
|---|---|---|---|
| Service account key | Until disabled or deleted | Legacy integration that cannot federate | Copyable long-lived secret exposure |
| Federated token | Short-lived | External workload with a trusted identity provider | Incorrect provider claims or trust conditions |
| Impersonated service account token | Short-lived | Workload needing service account roles | Overbroad impersonation or account roles |
| Attached service account | Short-lived credentials obtained by workload | Workload running on supported Google Cloud compute | Excess permissions on the attached identity |

## How it works in practice

The external CI job obtains a signed identity token from its provider. Its subject includes claims that identify the job context. The workload identity provider validates the token and maps claims. An attribute condition allows only the intended repository and protected deployment branch. IAM then grants the resulting principal direct access to a deployment resource, or allows it to impersonate a dedicated deployer service account.

A conceptual access sequence is:

```text
CI job identity token
        -> Workload Identity Federation provider validation
        -> attribute condition for approved repository and branch
        -> short-lived Google access token
        -> narrowly scoped deployment permission
```

The exact provider settings depend on the CI issuer and its documented claims. Do not copy a generic claim expression without checking the issuer’s token. Test both a permitted job and a denied job. A successful authentication test alone does not establish that the identity has only the required permissions; inspect the effective IAM grants and attempt a harmless unauthorized operation in a nonproduction project.

For service account impersonation, separate the permission to impersonate from the permissions held by the service account. The principal that can create short-lived credentials should be narrowly scoped. The service account should not be a shared administrator identity. Review audit logs to confirm the caller, impersonated account, and requested resource are visible enough for incident response.

### Migrate from a stored key
Inventory where the key is used, including scheduled jobs and manual runbooks. Establish the federation configuration in a test environment and deploy one consumer at a time. Compare API calls and permissions with the existing key-based path. After production workloads use federation, disable the old key and monitor for failed requests from forgotten consumers. Delete the key when the migration owner confirms no valid use remains.

Do not revoke the key before a recovery path is ready if the service has no alternate credential flow. Conversely, do not keep an abandoned key enabled indefinitely because it might be needed someday. Give the migration a clear owner, deadline, and evidence of consumer adoption. If the CI provider cannot supply a trustworthy external identity token, evaluate a supported alternative instead of weakening the trust condition to make the integration work.

### Handle token failures safely
Federated access can fail because the external token is expired, a claim changed, the provider mapping no longer matches, the STS exchange is denied, or a downstream IAM permission is missing. Report these as distinct operational stages where possible. Do not dump the full token into logs when troubleshooting. Log nonsecret identifiers such as the workflow run, provider, mapped principal, and request status.

The short token lifetime means long-running processes may need to obtain fresh credentials. Use the supported authentication library or credential configuration so refresh behavior follows the identity flow. Avoid taking a token from one job and passing it to another; the second job should prove its own identity. This preserves the connection between job context and access decision.

:::warning Common pitfalls
- **Replacing a key with an unrestricted federation condition.** Restrict claims to the approved workload context.
- **Giving a federated identity broad project roles.** Grant only the resource permissions required by that pipeline.
- **Treating short lifetime as a complete security control.** Narrow roles, protect identity configuration, and monitor access.
- **Sharing one service account across unrelated pipelines.** Use dedicated identities where access needs differ.
- **Logging external or Google tokens during debugging.** Record nonsecret request context instead.
:::

:::exam-lens Exam focus
- Explain how federation establishes external workload identity without a service account key.
- Distinguish direct resource access from service account impersonation.
- Apply attribute conditions and least-privilege IAM to limit trusted workloads.
- Compare short-lived credentials with copyable long-lived keys and plan migration safely.
:::

### Federation claim mismatch

An external CI job fails to exchange its identity token after a repository migration. Someone proposes removing the provider condition. The identity administrator compares issuer, audience, repository and branch claims, provider mapping, and condition. The repository claim changed; the token is otherwise valid. A competing theory is that a Google resource role was removed, but exchange fails before a Google token is issued, so downstream authorization cannot explain this stage. Update the mapping and condition through review to admit only the intended repository and protected branch. Test an approved job and an untrusted branch; the former receives short-lived credentials and the latter is denied. Federation validation, claim mapping, conditions, token exchange, impersonation, and resource authorization are separate stages. Diagnose the stage before changing permissions. Short-lived tokens reduce exposure time compared with long-lived keys but do not make broad roles safe. A workflow with broad deployment rights can still cause harm while a token is valid. Use narrow roles and dedicated service accounts where impersonation is required. Protect pipeline and identity configuration because changes there can alter who is trusted. During migration, compare effective permissions and audit records, move consumers in a controlled order, disable the old key after adoption evidence, and monitor for forgotten jobs. If the provider cannot supply stable identity claims, choose a supported alternative rather than weakening trust.

:::predict A valid CI token fails federation exchange before any Google access token is issued; its repository claim changed during migration. What should be reviewed first?
Review provider claim mapping and the attribute condition against documented token claims. Update narrowly for the intended repository and branch, then test allowed and denied jobs.
:::

## Summary

- Long-lived keys are portable credentials that remain usable until disabled or deleted.
- Federation exchanges a trusted external identity for short-lived Google credentials.
- Provider mappings and attribute conditions define who can obtain access.
- Direct access or dedicated service account impersonation can be selected by API needs.
- Remove old keys after validating all consumers and preserving a recovery plan.
