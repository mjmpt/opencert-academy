---
id: vault-l-5b
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-5b
lang: en
title: Compare dynamic and static secrets by lifecycle
summary: Compare dynamic and static secrets by lifecycle. Covers the operational decision,
  lifecycle, and access boundary.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/secrets/databases
  title: Database Secrets Engine | Vault
  checked: '2026-12-12'
  expect:
    - The database secrets engine generates database credentials dynamically based on configured roles.
- url: https://developer.hashicorp.com/vault/docs/secrets/kv/kv-v2
  title: Key/Value v2 secrets engine
  checked: '2026-12-12'
  expect:
    - The key/value ( kv ) secrets engine stores and versions arbitrary static secrets stored in Vault physical storage.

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
A finance application currently reads a shared database password from a KV path. Deployments copy it into several environments, and a rotation requires a coordinated restart. The database supports separate accounts. The team is considering dynamic credentials, but must decide whether its client can handle leases and what the database role should permit.
:::

## What you need to know

### Static values and generated credentials

A static secret has a value established outside the request that reads it. KV can hold that value, but Vault does not learn when an operator changes the corresponding account in a database or SaaS product. If an external password changes first, the stored copy may become invalid. If Vault changes first, consumers may break before the target accepts the replacement. Rotation therefore requires a sequence, an owner, and a rollback plan.

A dynamic database credential is created through a configured database secrets engine connection and role. A client requests the role and receives generated credentials plus lease information. The engine executes database statements to create or manage the account. Lease lifecycle gives Vault a record of the issued secret and a mechanism to revoke it. The exact result depends on the database plugin, role statements, and target behavior.

Dynamic issuance reduces the need to share one long-lived login among workloads. A reporting worker and a billing service can receive distinct identities, improving attribution and allowing separate grants. This benefit exists only if the database role is least privilege. If the role grants database-wide administration, unique passwords do not make the access narrow.

### Understand the two lifetimes

Vault tokens and secret leases answer different questions. A token authorizes a client to call Vault. A database secret lease describes the issued credential and its lifecycle. The token can expire while a database credential is still usable, or the database secret can reach its expiry while the token remains valid. Monitoring only token TTL misses credential cleanup. Monitoring only lease TTL misses whether the caller can request a replacement.

A lease-aware client needs a renewal or reacquisition plan. Renewal is not guaranteed to extend every secret indefinitely. When renewal is unavailable or fails, the application must obtain another credential before it loses access, update its connection pool, and close sessions that use the old identity when appropriate. A retry loop must avoid flooding Vault or the database during an outage.

Static values can be a sound choice when the target cannot create individual identities, the value is a configuration setting rather than a credential, or the client cannot consume leases. In those cases, establish an owner, rotate at the source, update Vault and consumers in a controlled order, and remove obsolete copies. KV versioning can help retrieve a previous stored value, but it does not prove that the external service still accepts it.

### Compare operational consequences

| Concern | Static value in KV | Dynamic database credential |
|---|---|---|
| Value creation | Operator or external system | Database engine role statements |
| Attribution | Often shared unless separate paths and values are maintained | Can issue distinct identities per request |
| Rotation | Coordinated source and consumer update | Lease renewal, replacement, or revocation workflow |
| Main failure risk | Stale copies or missed rotation | Lease mishandling, connection churn, or cleanup failure |
| Target requirement | Readable value is sufficient | Database must support configured account operations |

Assess blast radius alongside availability. A static password copied to multiple jobs remains reusable until all copies and the target account are changed. A dynamic identity can be revoked independently, but the application may lose access if it fails to renew or acquire a replacement. Database account quotas, connection limits, and cleanup policy can become operational constraints during large deployments.

## How it works in practice

Suppose the reporting service needs read access to two schemas. First, the database administrator defines a Vault connection using a dedicated management identity. That identity receives only the database actions required to create users, assign the intended grants, and remove expired users. Next, the Vault operator configures a role whose statements create a user with select access to those schemas and whose cleanup statements remove or disable that user. The exact SQL is database-specific and should come from the plugin documentation and database administrator review.

The operator verifies the mount and role configuration in a controlled environment. A workload with a policy limited to the intended role then requests credentials. The application stores returned lease metadata in its own secret-handling component, opens a connection, and exercises a harmless read. It does not write the password to application logs or deployment output. Before the lease deadline, the client tests renewal if supported. It also tests the failure path by allowing a disposable credential to expire and confirming that cleanup removes the temporary account.

The outcome record should include role name, database identity name, issued lease identifier, expiry time, and cleanup result. It should exclude the generated password. If the client cannot replace a live connection cleanly, test a staged refresh: create new credential, establish a new pool, switch traffic, then close the old pool. This minimizes interruption without assuming the old credential remains valid forever.

For a static fallback, document the target-side change first. During a scheduled window, create or activate the replacement value, update the KV version, roll consumers in batches, verify successful authentication, then retire the previous target credential. If clients cache values, define cache duration and restart behavior. A rollback must specify whether the old target credential remains active and for how long. Merely restoring an older KV version cannot restore an account that the database has already disabled.

Use a small acceptance table in the ticket: issuance succeeds, grants match the intended query, renewal or replacement works, expiry triggers cleanup, and Vault or database outage produces a bounded error rather than an uncontrolled retry storm. These observations distinguish a functioning lifecycle from a credential that was merely returned once.

### Diagnostic follow-up

A reporting service receives a database credential and can run the approved read, but its pool still uses the credential after the lease deadline. The issuance test alone is incomplete. Check lease metadata, client refresh behavior, connection pool replacement, and the database plugin's cleanup result for a disposable credential. Determine whether renewal is supported and whether the client can establish a new pool before closing the old one. Do not print the password to diagnose a stale connection. If the client cannot manage the lease lifecycle reliably, compare a staged refresh design or a reviewed static-credential rotation with explicit target-side activation and retirement steps.

:::predict A read succeeds with a generated credential, but the pool continues using it after lease expiry. What evidence should determine whether dynamic credentials fit this client?
Check lease expiry and renewal metadata, client refresh and pool replacement behavior, and cleanup of a disposable account. Test a new pool before closing the old one. Keep passwords out of logs; compare a controlled static rotation if the client cannot honor leases.
:::

:::warning Common pitfalls
- Equating secret lease duration with the Vault token lifetime. Track both separately.
- Assuming dynamic credentials are automatically safe. Review the grants and generated account naming behavior.
- Forgetting connection pools. A password refresh is useless if all clients keep using connections authenticated with the old identity.
- Treating KV version history as source-system rollback. Validate the external account before restoring a stored version.
- Designing renewal without a replacement path. Handle nonrenewable leases and Vault outages explicitly.
- Ignoring cleanup errors. Alert on database users that survive beyond the expected lease lifecycle.
:::

:::exam-lens Exam focus
- Distinguish operator-maintained values from credentials created by a secrets engine.
- Select dynamic issuance when the target supports distinct identities and the client can manage lease lifecycle.
- Compare lease metadata with token authorization and lifetime.
- Recognize that generated credentials inherit the configured database role's privileges.
- Choose controlled static rotation when the target or application cannot support dynamic behavior.
:::

## Summary

- KV stores a supplied value and does not rotate the external system by itself.
- Database roles can create credentials that Vault tracks with lease information.
- Token lifetime and secret lease lifetime are separate controls.
- Dynamic issuance improves separation only when grants and cleanup are correct.
- Client connection management is part of credential rotation.
- Test replacement, expiry, outage, and cleanup before production use.
