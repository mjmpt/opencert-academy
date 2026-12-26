---
id: vault-l-3e
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-3e
lang: en
title: Orphan tokens and parent revocation
summary: Understand when a token survives its creator and how to manage that lifecycle
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/tokens
  title: Tokens | Vault
  checked: '2026-12-12'
  expect:
  - orphan tokens
  - parent token
  - token accessor
- url: https://developer.hashicorp.com/vault/docs/commands/token/create
  title: token create | Vault CLI
  checked: '2026-12-12'
  expect:
  - creates a new token
  - orphan
  - -ttl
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
A platform team issues a child token to a deployment controller during a migration. The controller token is revoked at the end of the change, but a separate service still needs a short observation window. The operator must know whether the child token disappears with its parent or was created as an orphan, then decide what to revoke and how to prove the result.
:::

## What you need to know

### Parent-child relationship

Vault creates a child token beneath the token used to authenticate the creation request. The parent-child link is part of token lifecycle management. If the parent is revoked, Vault revokes its descendants as well. This gives an administrator a practical containment boundary: revoke the credential that launched a task and the tokens it delegated are taken out of service. The descendant relationship is separate from policy inheritance. Policies determine allowed actions; parentage determines lifecycle effects. A child can receive explicitly chosen policies while still being a child.

An orphan token has no parent. Revoking the token that requested its creation therefore does not revoke it through a parent relationship. Orphaning is useful when the new token must outlive a bootstrap credential, but it removes that automatic cleanup chain. The token still has its own TTL, policy set, and revocation path. Treat orphaning as a lifecycle choice, not as a way to grant more access.

### Creation methods and authority

A token can be orphaned when it is created with the appropriate privileged request. The CLI exposes `-orphan`; the API create-token endpoint exposes `no_parent`. The caller must be authorized to create the requested token. Ordinary users should not receive a capability to mint arbitrary orphan credentials. A role can constrain parameters such as TTL and policies for a controlled issuance workflow. A token role is often preferable to repeating fragile flags in a deployment script.

The root token is not a routine token factory. Secure operations use a limited administrative token with only the required token-management capabilities, or a token role whose constraints match the use case. Record the token accessor and the intended owner in the change record. Never place the token secret in a ticket, source file, or shell history. An accessor supports management operations without revealing the bearer token itself.

### Revocation trees and operational consequences

When an administrator revokes a parent, descendants are revoked as part of the tree. A broad action may therefore interrupt workloads that did not create the original parent but received descendant credentials. Before revocation, identify the creator, review accessors and audit events, and map dependent services. If the parent is compromised, containment may outweigh availability. If the event is planned, replacement credentials should be available before the old branch is removed.

Orphan tokens have no parent to clean them up. They must be revoked explicitly, allowed to expire, or handled by an applicable administrative revocation mechanism. A vault operator should maintain an ownership record that ties token metadata and accessor to a workload, ticket, and expiration expectation. That record is especially useful when a service owner leaves or a token is created during an incident. The lifecycle question is not only whether the token works today. It is also who can end its authority tomorrow.

### Interpreting status carefully

A successful creation response gives metadata such as policies, TTL, and accessor, but it does not prove that the target workload can use every intended path. Likewise, successful parent revocation proves the parent is revoked; the operator should verify known child accessors or test a harmless authorized request through a controlled client. Avoid printing token values in shared terminals. Prefer metadata lookups and audit records that identify the token without exposing its secret.

The CLI command to create an orphan token is not interchangeable with ordinary child token creation. The key distinction is the parent relationship, not whether the token was created by a human, script, or API client. A machine identity can create a child. A human administrator can request an orphan if authorized. Authentication method and parentage answer different questions.

### Change planning

For a migration, list the bootstrap token, each delegated token, their accessors, policies, and expected end times. Decide which credentials should be children so that parent revocation cleans them up. Isolate credentials that intentionally have a longer lifetime and document why they are orphaned. During closeout, revoke the parent only after confirming the intended descendants are no longer needed. For an incident, identify whether revoking a parent will terminate multiple services and weigh that impact against continued exposure. These steps make the lifecycle decision explicit instead of relying on an operator's memory.

## How it works in practice

The on-call engineer first identifies the currently authenticated creator and the intended lifetime. For a child token, the ordinary create command preserves the parent link. For an orphan, use the authorized orphan option and a narrow policy and TTL. A representative CLI workflow is:

```sh
vault token create -orphan -policy=deploy-read -ttl=30m -display-name=release-observer
```

The command returns a token secret and an accessor. Capture the accessor in the controlled change record, and deliver the token secret only through the approved secret channel. Do not copy terminal output into a chat. Next, check the token metadata using the accessor with a token-management operation allowed to the operator. During a test, authenticate a temporary client and read only the intended path.

For a parented token, omit `-orphan` and keep the parent alive for the delegated work. At closeout, revoke the parent and verify that the child no longer authenticates. For an orphan, parent revocation is irrelevant; revoke its own accessor or let its bounded TTL expire. When automating, a token role can constrain policy, period, and TTL so the job cannot request an arbitrary credential. The same decision is available through the API using `no_parent`, but the caller's authorization still governs the request.

A safe verification sequence avoids exposing secrets: inspect the creation response in a restricted terminal, save only the accessor and metadata, perform a narrowly scoped test, then confirm revocation with an expected authentication failure. If the test returns a policy denial instead, the token may still be valid but lack the tested capability. Distinguish invalid authentication from an authenticated request denied by policy.

| Choice | Use it when | Operational effect |
|---|---|---|
| Child token | Parent should control delegated lifetime | Parent revocation cascades to descendants |
| Orphan token | Credential must outlive its creator | No parent cascade; explicit cleanup is needed |
| Token role | Issuance must follow reusable constraints | Role limits requested token parameters |


### Diagnostic review

### Worked diagnostic: parent revocation would interrupt an active child

The release controller’s parent token is scheduled for retirement tonight. Its lifecycle inventory shows two child accessors: one for a completed deployment and one for a monitoring task that remains active until the next business morning. The monitoring token is not marked orphaned. Revoking the parent would cascade to both descendants, regardless of whether the monitoring owner expected that credential to continue. The decision must account for the relationship and the dependency, not just the parent’s age.

Confirm the accessor-to-owner mapping, child status, policies, and expected end time using authorized metadata and audit evidence. Keep bearer token values out of the inventory. For the completed deployment child, document whether it can be revoked with the parent. For monitoring, coordinate a replacement or a planned stop with its owner before the scheduled parent revocation. If the parent is suspected compromised, incident containment may require immediate revocation; escalate the availability impact and execute the approved response rather than delaying informally. An orphan token, if deliberately created, would need its own explicit cleanup owner and would not be covered by this parent cascade.

After the lifecycle action, verify the expected child credentials are invalid or replaced and check the monitoring task’s service-level result. Update the inventory and run record with accessor, owner, action, and audit reference. Policies and parentage remain separate: a child may have a narrow policy and still inherit the parent’s lifecycle. Review both before choosing a cleanup time.
:::predict Evidence: a parent token has two child accessors; one belongs to a completed job and one to an active monitor. What should the operator establish before planned parent revocation?
Confirm each child owner and dependency, then coordinate a replacement or stop for the active monitor. Parent revocation cascades to its children; if compromise is suspected, use the approved incident-containment path.
:::

:::warning Common pitfalls
- **Assuming policy inheritance and parentage are the same.** They are separate properties. Check both authorization and lifecycle requirements.
- **Orphaning every automation token.** That discards useful cascading cleanup. Keep child relationships when the parent should own the workload lifetime.
- **Revoking a parent without dependency review.** Descendants may serve active jobs. Map accessors and owners first unless incident containment requires immediate action.
- **Treating an orphan as permanent.** It still needs an expiry or a documented revocation owner.
- **Recording the token secret in a ticket.** Store an accessor and metadata, never a bearer credential.
:::

:::exam-lens Exam focus
- Explain how parent revocation affects descendants.
- Identify when orphaning is appropriate and what cleanup it removes.
- Distinguish token policy from token parentage.
- Recognize CLI and API orphan creation controls.
:::

## Summary

- Parent tokens form a revocation tree.
- Orphan tokens have no parent cascade.
- Orphaning changes lifecycle, not authorization.
- Use bounded TTLs, narrow policies, accessors, and explicit ownership.
- Verify lifecycle without exposing token secrets.
