---
id: vault-l-4c
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-4c
lang: en
title: Revoke leases for prompt cleanup
summary: Use exact or prefix revocation deliberately, and understand the effect on
  the underlying secret
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/lease
  title: Lease, renew, and revoke | Vault
  checked: '2026-12-12'
  expect:
  - When a lease is revoked
  - automatically revokes
  - sys/leases endpoint
- url: https://developer.hashicorp.com/vault/docs/commands/lease/revoke
  title: lease revoke | Vault CLI
  checked: '2026-12-12'
  expect:
  - invalidating the underlying secret
  - -prefix
  - -force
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
A contractor's migration account is no longer needed after a database cutover. The account was generated dynamically by Vault and still has hours on its lease. The operations lead needs the credential invalidated now, while avoiding a prefix revoke that could disrupt the production reporting service.
:::

## What you need to know

### Revocation ends use before expiry

A lease can be revoked before its natural expiration. Vault invalidates the associated secret and prevents further renewals. For a dynamic database credential, the secrets engine attempts to remove or disable the underlying account. Revocation is therefore a lifecycle and availability action, not merely deletion of a record in Vault. Confirm which consumer uses the credential before revoking it.

Vault automatically revokes a lease when it expires. Manual revocation is appropriate when a workload has finished, a credential is suspected compromised, an owner has been decommissioned, or an incident response plan requires immediate invalidation. If the service still needs access, first arrange a replacement and a controlled cutover unless containment requires immediate shutdown. A prompt revoke reduces exposure but can terminate active database sessions or cause new connections to fail depending on engine behavior.

### Exact IDs and prefixes

`vault lease revoke <lease_id>` targets one exact lease. Use the identifier returned with the secret response or stored by the owning application. The `-prefix` flag treats the supplied value as a prefix and can revoke multiple leases. Prefix revocation is useful for a deliberate bulk cleanup, such as removing leases for a retired role, but the wider scope raises the impact. Review the matching set and communicate with dependent teams before proceeding.

Do not confuse a role path with a single lease ID. Many dynamic credentials may have been issued through one role. A prefix that names the engine or role can affect every matching consumer. When exact scope matters, select the full lease ID. When a group action is intended, state the prefix and expected affected population in the change plan. Use `-sync` when the operation must wait for revocations to finish before the command returns; otherwise revocation work may be queued. Confirm the command's behavior and result for the chosen operation.

### Normal and force revocation

Ordinary revocation asks the secrets engine to invalidate the underlying credential. If the engine cannot complete that operation, Vault may report failure and the lease can become difficult to revoke. The `-force` option is a recovery tool for a specific situation: the external secret was manually removed or the engine revocation has failed, and the operator needs to remove the lease from Vault. It requires prefix mode. Force removal can leave Vault and the external system out of sync. It is not a faster normal revoke.

Before force removal, determine whether the credential remains valid in the target system. If it does, manually disable or rotate it there, verify that action, and only then consider force-removing the Vault lease record. Document the out-of-band cleanup and preserve evidence. Otherwise, removing Vault's record may make future tracking harder while leaving access active. Force operations should be exceptional, scoped, and reviewed.

### Revocation authority and response

Revocation is authenticated and policy controlled. The ability to read a secret does not automatically imply authority to revoke every lease. Use a token with the narrow lifecycle capabilities required for the exact path. A compromised credential may require a responder with broader authority, but that should be a controlled escalation. Keep the requester's identity, lease ID, affected service, and reason in the incident record. Never include the secret value.

After revocation, verify the expected result. The CLI reports a successful targeted revoke, but an operational check should also confirm the target credential no longer authenticates where appropriate. Avoid testing with destructive changes. For database credentials, use a harmless authentication attempt in a controlled client or inspect the account state through an authorized administrative channel. Audit events help establish which identity performed the action.

### Lease revoke versus token revoke

A lease ID addresses a leased secret instance. A token accessor addresses a token. Revoking one does not mean the other is revoked unless their lifecycle relationship or a separate operation causes it. If a service credential was issued by a token that is being revoked, parentage and engine behavior may lead to related cleanup, but the operator should reason about each object and verify results. Use the command family matching the desired object.

A KV secret value typically does not represent a generated account with an expiring lease. Do not expect lease revocation to erase a static value in the same way it invalidates a dynamic credential. The engine's documented lifecycle semantics matter. The exam objective focuses on choosing when revocation is appropriate, so connect the action to the lease, owner, and risk rather than treating every secret read as revocable.

## How it works in practice

Start with the exact ID from the contractor's response and confirm that it belongs to the retired migration account. Then run a targeted revoke:

```sh
vault lease revoke 'database/creds/migration/opaque-id'
```

Record the result and verify through the database's approved administrative path that the generated account is disabled. If the lease belongs to a running service, coordinate a replacement credential first. Keep the old lease active only as long as the cutover requires. Once the new credential is confirmed, revoke the exact old ID.

For a planned retirement of every credential created through one role, use prefix mode only after identifying the intended set:

```sh
vault lease revoke -prefix 'database/creds/legacy-migration'
```

A broad mount prefix would likely include more leases than the retired role. Choose the narrowest prefix that matches the change. If a revocation is queued and completion must be synchronous, assess the `-sync` option. Do not add `-force` to make routine operations pass. Force mode is for recovery and requires prefix mode.

If an external account was manually deleted and the engine cannot revoke it, first verify that the credential is truly invalid in the target system. Repair or disable it out of band if it remains active. Then follow the documented recovery path, including force removal only when necessary. Record the reason because Vault may no longer be able to reconcile that lease with the external system.

Revocation is complete when the appropriate lease is invalidated, dependent service behavior is understood, and the change record identifies the exact scope. A command response is useful evidence, but it does not replace checking the target system for a high-impact credential.

| Choice | Use it when | Operational effect |
|---|---|---|
| Operation | Scope | Risk and use |
|---|---|---|
| Exact revoke | One lease ID | Preferred for one credential |
| Prefix revoke | Matching lease IDs | Bulk cleanup with broader impact |
| Force prefix revoke | Matching records removed despite engine failure | Recovery only; can desynchronize Vault and engine |


### Diagnostic review

### Worked diagnostic: a prefix would include an active service lease

A contractor’s migration lease is confirmed as the cleanup target. A prefix preview assembled for the change also matches leases for the production reporting role because both share the same engine path. The ticket asks to remove only the contractor’s account, and the reporting service is still active. The broader prefix is not an acceptable substitute for a missing exact identifier.

Preserve the requested lease ID, role and mount paths, owner mapping, expected affected count, and any non-mutating inventory evidence. Confirm the full lease ID against the contractor’s issuance record and use the exact-ID operation for an individual cleanup. If the exact ID is unavailable, ask the credential owner to reconcile the response or application record before proceeding. Do not issue a prefix revoke simply because the role path is known. A group cleanup needs a separate request that names the prefix, expected set, dependent owners, and impact approval.

After the targeted action, verify the contractor credential’s status through an authorized administrative channel and confirm the reporting leases remain present. Keep the command result, audit reference, and target-system observation in the retirement record. If a normal revoke fails because the external account was already removed, verify that state before considering the documented recovery path; force removal is not a routine retry. This evidence-based scope check prevents a cleanup for one account from becoming an outage for other consumers.
:::predict Evidence: a prefix for the contractor’s migration credential also matches active reporting leases, but the ticket covers one account. What should the operator do?
Do not use the prefix. Confirm the contractor’s exact returned lease ID and target only that lease; if it is unavailable, pause and reconcile ownership before acting.
:::

:::warning Common pitfalls
- **Using a broad prefix for one credential.** Use the exact lease ID to limit impact.
- **Assuming revoke only removes Vault metadata.** Dynamic engines may disable external accounts and affect active clients.
- **Using force as a retry shortcut.** First establish the external credential state and use force only for recovery.
- **Confusing token revocation with lease revocation.** Identify the object and use its lifecycle command.
- **Revoking before replacement is ready.** Plan a cutover unless immediate containment is required.
- **Trusting a success message without operational verification.** Confirm the target credential's state through an authorized channel.
:::

:::exam-lens Exam focus
- Identify when immediate lease revocation is warranted.
- Select exact ID or prefix scope based on intended impact.
- Explain how revocation affects the underlying dynamic secret.
- Recognize force revocation as a recovery path with consistency risk.
- Distinguish lease revocation from token revocation.
:::

## Summary

- Revoke a lease when the consumer no longer needs it or exposure must end.
- Prefer exact IDs for individual credentials.
- Prefix revocation can affect many leases.
- Force mode is exceptional and can leave systems out of sync.
- Verify external credential state and record scope.
