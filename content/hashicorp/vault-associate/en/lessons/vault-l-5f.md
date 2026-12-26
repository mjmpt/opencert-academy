---
id: vault-l-5f
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-5f]
lang: en
title: "Short-lived database credentials"
summary: "Short-lived database credentials: concepts, configuration, operational checks, and common access decisions."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/secrets/databases
    title: Database secrets engine
    checked: '2026-12-12'
    expect:
      - The database secrets engine generates database credentials dynamically based on configured roles.
  - url: https://developer.hashicorp.com/vault/docs/secrets/kv/kv-v2
    title: Key/Value v2
    checked: '2026-12-12'
    expect:
      - The key/value ( kv ) secrets engine stores and versions arbitrary static secrets stored in Vault physical storage.

review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A finance reporting service uses a shared database password stored in its deployment variables. An audit finds that the value has not changed in fourteen months, and the same credential appears in two staging jobs. The platform team can replace that static secret with credentials generated for a Vault role, then let each client hold an individual, time-bounded lease.
:::

## What you need to know

### A generated credential has an owner and an expiry

A dynamic secret is created when a client asks Vault for it. For the database engine, Vault uses a configured database connection and a role containing creation and revocation statements. The role describes the database privileges that Vault should grant. A read of the role's credential endpoint returns a username, password, and lease metadata. The username is not a permanent application identity. Vault tracks the issued credential as a lease and can revoke it when the lease expires or a client revokes it early.

The operational benefit is bounded exposure. A credential copied into an old job log does not remain valid indefinitely. Separate reads can receive separate credentials, which improves attribution and reduces sharing. The application still has to protect the credential while it is active. Short duration does not make a plaintext environment dump harmless, and it does not prevent an authorized client from copying data while access is valid.

### Static values and generated values solve different problems

KV is suitable for values whose owner supplies the content, such as a vendor API key or a configuration secret. Vault stores and returns that value. A database dynamic role instead asks Vault to create a database principal under a policy. Dynamic issuance requires a working database connection, sufficient database privileges for the configured statements, and a role that grants only the required application rights.

A database static role has another purpose. It maps one Vault role to an existing database username and can manage password rotation for that identity. It does not create a fresh database username for every client read. Pick the mechanism from the lifecycle requirement: independent temporary principals favor dynamic roles; an existing fixed account needing centrally managed password rotation favors a static role.

### Lease duration is a contract with the application

The response contains a lease ID and duration. The application should consume the credential only while it is valid, renew where the lease is renewable and the workflow needs continuity, or request a new credential when it can reconnect safely. Expiry is not a substitute for application connection management. A pool may retain an already authenticated connection after a password expires, depending on database behavior, while new connections fail. Conversely, revocation can invalidate the user or terminate sessions according to the database plugin and statements.

Set role privileges and lifetime together. A reporting account that only needs SELECT should not receive schema modification rights because it is temporary. A very short lifetime can cause avoidable reconnect churn if the service cannot refresh before expiry. A long lifetime expands the window in which a leaked credential remains useful. Test renewal, rotation, and revocation in a controlled environment with the actual client pool behavior.

### Vault must be able to clean up

Vault uses the database connection to run the configured revocation statement. If the database is unreachable at expiry, cleanup may be delayed until Vault can reach it. If the statement fails or a role is changed incorrectly, an account can remain in the database even though the client no longer has a valid lease. Monitor Vault lease state and database accounts rather than assuming expiration means every remote object was immediately deleted.

The database account used by Vault needs only the rights required by its configured create, renew, and revoke statements. Keep that administrative connection separate from application credentials. Restrict its network access, rotate its own password through a documented process, and avoid giving it broad database-owner privileges unless a specific plugin operation requires them. Review generated SQL with a database administrator before production use.

### Access is mediated by Vault policy

A client needs a Vault token whose policy permits reading the credential endpoint for the intended mount and role. Policy access to `database/creds/report-reader` is distinct from permission to configure `database/config/` or edit roles. Separate runtime access from engine administration. A service identity should not receive broad access to mount, tune, or configure the database engine simply because it needs one role's credentials.

Use a dedicated mount path when the operational boundary calls for it, and include that exact path in policy and monitoring. Mounts are namespace-relative in Enterprise deployments, so operators must check the namespace context as well. A `default` mount name is convenient for examples but can be ambiguous in an organization with several database platforms.

## How it works in practice

A database administrator creates the database connection and a narrow role during a change window. The following illustrates the shape of the workflow; values are placeholders and must be replaced with a supported plugin configuration and reviewed statements.

```sh
vault secrets enable -path=finance-db database
vault write finance-db/config/reporting \
  plugin_name=postgresql-database-plugin \
  connection_url='postgresql://{{username}}:{{password}}@db.example.internal:5432/ledger?sslmode=verify-full' \
  allowed_roles='report-reader' username='vault_admin' password='REDACTED'
vault write finance-db/roles/report-reader \
  db_name=reporting \
  creation_statements='CREATE ROLE "{{name}}" WITH LOGIN PASSWORD ''{{password}}''; GRANT SELECT ON ALL TABLES IN SCHEMA public TO "{{name}}";' \
  default_ttl=15m max_ttl=1h
vault read finance-db/creds/report-reader
```

The sample shows the control flow, not a universal SQL recipe. Database dialects differ. Confirm that the plugin name, connection parameters, TLS mode, SQL quoting, and grants match the selected database and Vault plugin documentation. The `allowed_roles` value constrains which configured roles may use that connection. The role TTL values define defaults and a ceiling for issued leases, subject to mount and system limits.

The response includes the generated data and lease metadata. An application should retrieve it through an authenticated client, keep it in memory only as long as needed, and avoid printing the response into persistent logs. Operators can inspect lease details with Vault lease commands and revoke a known lease by ID during incident response. Revoke a test lease and verify that the database account disappears before declaring the workflow ready.

| Requirement | Dynamic database role | KV value | Database static role |
|---|---|---|---|
| New principal per read | Yes, for dynamic credentials | No | No |
| Vault manages remote account lifecycle | Create and revoke statements | No remote account | Manages password for mapped account |
| Typical use | Short-lived app database access | Supplied API key or config | Existing fixed account rotation |
| Main dependency | Database plugin and privileged connection | KV mount and policy | Database plugin and mapped identity |

### Diagnostic follow-up

A test database credential expires and the Vault lease is revoked, but the database account remains active. Check the dynamic role's configured cleanup statements, the database identity used by the Vault connection, and the cleanup result for the disposable lease. Confirm the plugin can reach the database and has only the reviewed account-management privileges required for the lifecycle. Do not respond by granting broad administrator rights or extending every lease. If cleanup failed, preserve the lease identifier and error metadata without the password, then coordinate a controlled removal of the test account and correct the role before production use.

:::predict A disposable credential lease expires, but its database account remains active. What should be verified before enabling production issuance?
Inspect role cleanup statements, plugin connection identity and reachability, and the recorded cleanup result for the test lease. Ensure the connection identity has only reviewed lifecycle privileges. Preserve safe lease/error metadata, remediate the test account, and repeat the lifecycle test before production.
:::

:::warning Common pitfalls
- Treating a dynamic credential as safe to expose because it expires. It can still be used until revoked or expired, so protect responses and logs.
- Granting broad database privileges because the account is temporary. Put least privilege in the database role's creation statements.
- Choosing a TTL without testing connection pool refresh. Validate how the application acquires new connections before rollout.
- Assuming lease expiry proves the database account was deleted. Check Vault cleanup results and remote account state.
- Giving the application policy access to database configuration paths. Permit only the role credential endpoint it needs.
:::

:::exam-lens Exam focus
- Explain how per-request credentials reduce reuse and bound exposure.
- Distinguish dynamic roles from KV values and database static roles.
- Connect a returned lease to renewal, expiry, and revocation behavior.
- Recognize that engine configuration, database privileges, and Vault policy are separate controls.
:::

## Summary

- Dynamic database secrets are created through a configured database connection and role.
- Vault returns credentials with lease metadata that governs their lifecycle.
- KV stores supplied values; it does not create database identities.
- Static roles manage an existing username rather than issuing a new identity for every read.
- Expiry and revocation depend on successful cleanup at the remote database.
- Least privilege applies to both the Vault token and the database account used by Vault.