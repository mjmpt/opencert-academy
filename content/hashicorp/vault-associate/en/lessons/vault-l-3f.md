---
id: vault-l-3f
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-3f
lang: en
title: Create tokens for defined requirements
summary: Choose token parameters that match an owner, policy, lifetime, and renewal
  need
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/commands/token/create
  title: token create | Vault CLI
  checked: '2026-12-12'
  expect:
  - creates a new token
  - -orphan
  - -period
- url: https://developer.hashicorp.com/vault/api-docs/auth/token
  title: Token API | Vault
  checked: '2026-12-12'
  expect:
    - Creates a new token. Certain options are only available when called by a root token.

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
A build platform needs a credential for a single deployment window. The release manager asks for read access to one configuration path, a short lifetime, and a way to audit the owner. The Vault administrator must choose token parameters without creating a reusable credential that outlives the change.
:::

## What you need to know

### Define the requirement before issuing

Token creation is a decision about identity, authorization, and lifecycle. Start with the workload or person that will authenticate, the paths it must use, the policies granting those capabilities, and the time window. A token is a bearer credential. Anyone holding its secret can use its permissions until it expires or is revoked. Therefore, a request such as “make a deployment token” is incomplete until it names the permitted action, operational owner, and cleanup condition.

The `vault token create` command creates a token as a child of the caller by default. In the same namespace, it inherits the caller's policies unless different policies are explicitly assigned. This default is convenient for delegation but risky if the caller is broad. Specify the intended policies when the child should be narrower. A different namespace has different policy assignment behavior, so do not assume same-namespace inheritance applies there.

### TTL, period, and renewal

A TTL bounds how long a token remains usable. A token with a TTL expires unless it is renewed. A token created without an associated TTL cannot be renewed in the same way, so the operator should choose parameters deliberately rather than rely on an assumed default. A periodic token has a renewal model that can continue as it is renewed, subject to its configured period and applicable limits. Periodic credentials suit workloads that need continuing access but must check in. They also require a process that renews reliably and a response plan for renewal failure.

Renewability is not a substitute for an end date in a change request. Use a short TTL for a bounded task. Use a role with controlled period and maximum TTL behavior for a managed service that needs renewal. A one-time job rarely needs a periodic token. Conversely, a long-running agent may fail if issued a short nonrenewable token without a refresh mechanism. The correct choice follows the job's runtime and recovery design.

### Policies, metadata, and roles

Policies express capabilities on paths. A token should have the smallest policy set that supports the task. Avoid using the caller's broad policy set merely because inheritance is automatic. A token role stores constraints and defaults for token creation. Roles reduce drift across scripts and can limit parameters such as allowed policies, TTL, and token type. A role does not eliminate the need to verify its configuration or the creator's permissions.

Metadata can record context such as a deployment identifier or ticket number. Vault writes token metadata to the audit log when the token is used. Do not place secrets or sensitive personal information in metadata. A display name is useful for human inspection, but it is not an authorization control. Use policy for access and metadata for traceability. Capture the accessor for lifecycle management because it can identify a token without redisclosing the secret.

### CLI and API choices

CLI flags map to token creation parameters, while the API exposes corresponding fields. For example, `-policy` specifies policy names, `-ttl` requests a lifetime, `-renewable` controls renewal behavior where applicable, `-display-name` labels the token, and `-metadata` attaches audit context. `-orphan` is a distinct lifecycle choice and should only be used when the token must survive its creator. A role name can apply a reviewed constraint set. Read the resulting response and compare it with the request; role constraints can affect requested parameters.

Root tokens require special handling and are not ordinary application credentials. Do not solve an access problem by issuing a root token. Build a narrow policy, test it with a limited token, and keep administrative credentials separate from workload identity. A failure to access a path should lead to capability analysis, not a reflexive increase in token privilege.

### Delivery and rotation

The token secret should be delivered through an approved protected channel and injected into the workload's runtime environment. Avoid command-line arguments visible in process listings, source control, build logs, or shell history. Set an expiration consistent with the task and ensure the deployment system can request a replacement if needed. Record the owner, policy names, accessor, creation time, and intended cleanup event. This supports rotation and incident response without placing the credential itself in documentation.

For recurring automation, prefer an auth method that lets the workload authenticate using its platform identity and obtain a fresh token. Manually generated tokens can be appropriate for constrained integrations or bootstrap steps, but they add distribution and rotation work. The exam objective asks you to create tokens for requirements. That means selecting the parameters that satisfy the requirement while avoiding unnecessary lifetime and privilege.

## How it works in practice

Translate the request into a small parameter plan before running a command: one policy for the required path, a 20-minute TTL for a bounded deployment, a readable display name, and a ticket reference as metadata. If the caller should control the child lifecycle, leave it parented. A command might be:

```sh
vault token create \
  -policy=release-config-read \
  -ttl=20m \
  -display-name=deploy-8472 \
  -metadata=ticket=CHG-8472
```

Read the returned policies, duration, renewable state, and accessor. If the response includes broader policies than intended, stop and correct the issuance path before delivering the secret. Test the token with a narrowly scoped read and a harmless denied operation that demonstrates the boundary. Never use a production write as a policy test.

For a recurring service, define a token role with approved policies and lifecycle constraints. The job should renew its token when permitted and alert on renewal failure before expiry. For a single deployment, do not add periodic renewal merely because it appears more resilient. If the process must outlive the caller, assess whether an orphan is justified and assign an explicit revocation owner. An API caller uses the same design checklist: request only required policies, an appropriate TTL or period, and carefully selected metadata.

Finally, distribute the token through the organization's secret injection path. Confirm the application starts, check its audit event, and remove temporary credentials from the build environment. The proof of completion includes both functional access and an established cleanup path.

| Choice | Use it when | Operational effect |
|---|---|---|
| Short TTL child | Bounded job under a responsible parent | Expires quickly and follows parent cleanup |
| Periodic token | Long-running workload with renewal support | Requires reliable renewal operations |
| Token role | Repeated issuance with fixed constraints | Centralizes allowed creation parameters |


### Diagnostic review

### Worked diagnostic: the issued token is broader than the request

A deployment request asks for `release-config-read` and a 20-minute TTL. The safe issuance response shows policies `default` and `platform-admin`, a 60-minute effective TTL, and a different display name. The requester is a same-namespace caller whose policies were inherited by the child token. The result does not match the reviewed requirement. Do not deliver the secret or test it against production paths to “see what it can do.”

Preserve the request, issuer identity, token accessor, returned policy names, effective TTL, role or command path, and audit reference. Keep the token value protected and use the authorized lifecycle procedure to revoke the unintended credential if it has already been created. Determine whether the issuance path omitted explicit policies or used a role with broader defaults. Correct the role or issuance configuration through change review so it permits the intended policy and duration, then issue a replacement. Verify nonsecret metadata against the request and perform only a harmless read of the intended path plus an authorized denied-path check in a controlled environment.

Assign an owner and cleanup event, and record only the accessor and required metadata. If the replacement still returns unexpected policy or TTL values, stop and inspect role constraints and auth-method limits before delivery. Token creation is not complete when the command succeeds; it is complete when the returned properties match the approved identity, policy, lifetime, and ownership requirements.
:::predict Evidence: a request specifies `release-config-read` for 20 minutes, but returned metadata shows `default`, `platform-admin`, and a 60-minute TTL. What should happen before delivery?
Do not deliver it. Protect and revoke the unintended token through the authorized lifecycle process, correct the issuance path, and issue a replacement whose safe metadata matches the request.
:::

```oca-lab
{
  "id": "vault-l-3f-issued-token-exceeds-request",
  "type": "branch",
  "title": "Check effective token parameters before delivery",
  "prompt": "Compare the request with safe metadata before a credential reaches its workload.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "The request is for `release-config-read` and 20 minutes, but the response shows `default`, `platform-admin`, and 60 minutes. What is the right response?",
      "choices": [
        {
          "label": "Do not deliver it; protect and revoke the unintended credential through the authorized lifecycle path, then correct issuance.",
          "verdict": "best",
          "outcome": "The broader credential is contained before workload use.",
          "explain": "Returned metadata is the evidence of effective policy and lifetime, not the request alone.",
          "next": "replacement"
        },
        {
          "label": "Deliver it temporarily because the deployment window is short.",
          "verdict": "avoid",
          "outcome": "The token carries broader access and duration than approved.",
          "explain": "A short task does not make excess policy safe."
        },
        {
          "label": "Use root to test every path the token can access.",
          "verdict": "avoid",
          "outcome": "The test expands exposure and uses unrestricted access unnecessarily.",
          "explain": "Use safe metadata and narrowly scoped, non-production authorization checks."
        }
      ]
    },
    "replacement": {
      "prompt": "A reviewed issuance path is corrected. What must be checked before its token is delivered?",
      "choices": [
        {
          "label": "Returned policy names, effective TTL, renewable behavior, owner, and accessor match the approved requirement.",
          "verdict": "best",
          "outcome": "The effective credential properties are verified without exposing the secret.",
          "explain": "Test intended access and a prohibited path safely, then record the cleanup owner."
        },
        {
          "label": "Only that token creation returned success.",
          "verdict": "avoid",
          "outcome": "Success does not show that the result matches the request.",
          "explain": "Compare response metadata with the requested policy and lifecycle."
        },
        {
          "label": "That a token secret appears in the audit ticket for easy support.",
          "verdict": "avoid",
          "outcome": "The record becomes a bearer-credential store.",
          "explain": "Keep only accessor and nonsecret metadata in controlled records."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Leaving inherited policies unchecked.** Compare returned policies with the task requirement before delivering the token.
- **Confusing TTL and period.** A bounded TTL expires; a periodic token depends on renewal. Match this to runtime behavior.
- **Using root for convenience.** Create a narrowly scoped policy and use an authorized limited issuer.
- **Putting credentials in metadata or logs.** Metadata is audit context, not secret storage.
- **Ignoring renewal failure.** Alert before expiry and define replacement behavior.
- **Making a child orphan without a reason.** Preserve parent cleanup when it matches the ownership model.
:::

:::exam-lens Exam focus
- Select policies and lifecycle parameters from an explicit use case.
- Understand default child-token parentage and policy inheritance.
- Distinguish TTL tokens from periodic tokens.
- Use roles to constrain repeated token issuance.
- Protect delivery and retain accessor-based lifecycle records.
:::

## Summary

- Begin with required paths, owner, and end condition.
- Child tokens are the default creation relationship.
- TTL, period, and renewal behavior must match the workload.
- Policies control capability; metadata supports audit context.
- Check the returned token properties before delivery.
