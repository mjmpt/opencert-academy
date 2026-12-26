---
id: vault-l-1c
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-1c]
lang: en
title: "Human and machine authentication have different lifecycles"
summary: "Human and machine identities have different owners and lifecycle events."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/auth/approle
    title: AppRole authentication (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - The default endpoint is auth/approle/login . If this auth method was enabled at a different path
  - url: https://developer.hashicorp.com/vault/docs/auth/jwt
    title: JWT/OIDC authentication (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Once a JWT has been validated as being properly signed and not expired

review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An internal audit finds that a deployment runner and its operator both use a shared username and password to reach Vault. When the employee changes teams, the service owner cannot tell whether the job still depends on that password. The remediation must preserve user accountability while allowing the workload to run unattended.
:::

## What you need to know

### Model the principal before selecting login

A human principal represents an individual. The organization typically manages that identity through joiner, role-change, and departure processes. A workload principal represents a process, application, or runtime. Its lifecycle follows deployment, scaling, rotation, and retirement. Authentication should preserve this distinction even when both principals need similar secret paths.

If a job borrows an employee credential, two lifecycles become coupled. Password rotation can break automation. Employee departure may remove a dependency nobody remembered. Audit records may attribute a scheduled deployment to a person who did not initiate it. Separate credentials allow the team to disable the person without stopping the service, or retire the service without locking out its operator.

Both human and machine authentication ultimately lead to Vault tokens. The important difference is the evidence used to obtain each token and how that evidence is governed. Human sign-in often uses an identity provider and interactive controls. Workload sign-in should be repeatable without a person typing a password. The token's policies remain a separate authorization decision for either kind of principal.

### Human flows and identity continuity

A human flow commonly delegates sign-in to an enterprise identity provider, often through OIDC or a directory-backed method. The external provider can apply its user lifecycle and authentication controls. Vault still needs a method configuration that trusts the provider and maps the authenticated identity into Vault context.

Vault identity concepts can help correlate a person who authenticates through more than one method. An entity can represent a user, and aliases connect method-specific identities to that entity. Correlation is about recognizing an identity across login paths. It does not merge separate users or grant secret access by itself. Policies still control capabilities. A team should verify what identity information is returned and associated rather than assuming display names are unique.

When an employee changes roles or leaves, the identity provider or directory lifecycle should trigger an access review. Administrators may need to remove or disable the upstream identity and review Vault mappings, aliases, and tokens according to their process. The exact action depends on the configured method and token lifecycle. The key is that the user identity has a named owner and a known offboarding path.

### Workload flows and runtime ownership

A workload can authenticate with evidence from its environment, such as a cloud identity, Kubernetes service account, JWT assertion, or AppRole credential. The best fit depends on what the runtime can present and what Vault can validate. A static secret is not automatically wrong, but it creates distribution and rotation work. A runtime-bound assertion can reduce that distribution while still requiring careful issuer and claim configuration.

The workload owner should know where credentials originate, how they reach the process, and what action disables them. Rebuilding an image does not necessarily revoke a secret embedded in an old image. Removing one runner instance does not necessarily invalidate a shared credential used by other jobs. A retirement procedure should identify the exact role or trust mapping to disable and validate that the old process can no longer log in.

Machine identities also need attribution. Use a stable role or claim that identifies the workload function, not a human's name. If one platform hosts different applications, separate roles or claim constraints can distinguish them. This helps answer which service made a request without exposing raw credential material in logs.

### Compare the lifecycles

| Concern | Human identity | Workload identity |
|---|---|---|
| Typical interaction | Interactive sign-in | Automated login at runtime |
| Lifecycle owner | Identity or HR process | Application or platform owner |
| Common lifecycle events | Hire, transfer, departure | Deploy, rotate, scale, retire |
| Useful evidence | Provider subject and method alias | Runtime claims or provisioned machine credential |
| Failure risk from sharing | Actions cannot be attributed clearly | Job depends on a person's account |

Shared capabilities do not require shared credentials. If an operator and deployment service both need read access to a configuration path, assign each principal a policy that grants the necessary capability. Their policy sets may overlap, but their authentication evidence and audit identity should remain separate. This gives reviewers a clean explanation for both who accessed a resource and why access was permitted.

### Revocation has two layers

Disabling the upstream identity prevents future authentication when the method checks that authority. Existing Vault tokens may have their own lifetime and revocation behavior. Therefore, offboarding a user or retiring a workload should include both the upstream credential action and review of already-issued tokens. Do not assume disabling an identity immediately erases every token already issued; inspect the configured method and token lifecycle.

This matters during an incident. If a runner is compromised, the response may need to stop credential issuance, revoke relevant tokens, and investigate requests made under that principal. If an employee account is compromised, disable the identity through the normal authority and assess Vault tokens and audit events. The response differs because the owners and evidence sources differ, even though both callers used Vault.

## How it works in practice

The audit remediation gives the operator an interactive OIDC login and the release runner a separate workload login. The operator authenticates through the company's identity provider. The runner uses a dedicated method role that accepts its workload evidence and returns a token with only the `release-read` policy. A policy review confirms neither principal receives broader rights simply because the other needs them.

In a test environment, the team performs the two logins separately. It records which method and identity context appear for each caller, then tests the intended read using each token. The administrator verifies that the employee's access can be disabled without changing the runner role. They also verify that disabling the runner role does not prevent the operator's OIDC login. This is a practical test of lifecycle independence, not just a successful authentication test.

For an AppRole-based runner, the command shape is:

```text
vault write auth/approle/role/release \
    token_policies="release-read" \
    token_ttl="15m"
```

The command configures the role, but the team must separately provision its login material and protect it. The human OIDC path is configured with the provider and interactive callback details. Neither principal's credential is copied into the other's runtime. In change evidence, record role and provider names, policy names, owner, disable procedure, and test outcomes. Exclude passwords, JWTs, SecretIDs, and Vault tokens.

The runbook includes a user departure procedure and a workload retirement procedure. The first follows the human identity's owner and checks existing Vault access. The second disables or rotates the workload evidence, checks issued tokens, and confirms the retired job cannot authenticate again. Clear ownership makes an urgent revocation actionable instead of an investigation into who created the credential.

### Diagnostic follow-up

A departing operator is disabled in the identity provider, but an unattended runner continues to authenticate with its own workload role. The two identities should have independent lifecycles. Verify that the operator's OIDC login is denied and that the runner's intended workload login still succeeds with only `release-read`. Then separately test the runner retirement procedure by disabling its role or evidence in a test environment and confirming new login is rejected. Review issued-token handling because disabling a login path and revoking already issued tokens are separate controls. Record the identity owner and revocation boundary without placing passwords, JWTs, SecretIDs, or tokens in the handoff.

:::predict The operator is disabled, but the release runner should continue working independently. What two outcomes verify lifecycle separation?
Confirm the operator's OIDC login is denied while the runner's separate role can still obtain only its intended policy. Separately test runner retirement and review issued-token revocation. Disabling one authentication path does not automatically revoke every token already issued.
:::

:::warning Common pitfalls
- Sharing a token between an employee and a job. Activity and revocation become ambiguous.
- Using a person's password in unattended automation. Human lifecycle events can interrupt the service.
- Assuming a machine identity needs no rotation because no person owns it. A workload credential can be copied or exposed.
- Treating identity aliases as permissions. Authorization still depends on token policies.
- Disabling only the upstream account and ignoring issued tokens. Review the token lifecycle as part of offboarding.
- Using one generic workload identity for unrelated services. Preserve attribution with distinct roles or constraints.
:::

:::exam-lens Exam focus
- Distinguish user sign-in from workload authentication by interaction and evidence.
- Explain how separate identities improve attribution and independent revocation.
- Recognize that both types of login produce Vault tokens.
- Separate identity correlation from authorization policy.
- Include issued-token review in a lifecycle or incident response.
:::

## Summary

- Human and machine identities have different owners and lifecycle events.
- Human flows commonly use an identity provider and interactive sign-in.
- Workloads need runtime evidence or controlled machine credentials.
- Separate identities allow independent attribution, rotation, and revocation.
- Review existing Vault tokens as well as upstream credentials during offboarding.
