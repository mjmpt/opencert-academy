---
id: vault-l-4b
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-4b
lang: en
title: Renew leases when continued use is authorized
summary: Renew a lease only when the consumer still needs the credential and Vault
  permits renewal
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/lease
  title: Lease, renew, and revoke | Vault
  checked: '2026-12-12'
  expect:
  - lease ID
  - renew the lease
  - revoked
- url: https://developer.hashicorp.com/vault/docs/commands/lease/renew
  title: lease renew | Vault CLI
  checked: '2026-12-12'
  expect:
  - renews the lease
  - -increment
  - lease_renewable
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A reporting service is running longer than planned during quarter close. Its database credential remains valid for 12 minutes, and the lease response marks it renewable. The operator must decide whether to renew the existing lease, replace the credential, or let it expire based on the workload and policy.

## What you need to know

### Renewal extends a lease, not its contents

A lease renewal asks Vault to extend the time during which a leased secret can be used before Vault revokes it. Renewal does not change the secret contents. If a service needs a different username or password, renewal is not rotation; it needs a replacement issuance and a controlled transition. This distinction helps prevent an outage caused by expecting a password to change when only its lease duration changed.

Renewal is conditional. The lease must be renewable, the caller must be authorized, and Vault or the relevant secrets engine must accept the request. The `renewable` value in the response is an important decision input, but it does not promise that a future renewal will succeed under every condition. The role configuration, maximum TTL, token capabilities, and engine state can affect the outcome. Read the renewal response and handle denial explicitly.

### Schedule with margin

A consumer should renew before the lease reaches expiry, with enough margin for network delay, Vault availability, retry backoff, and application failover. Waiting until the last seconds makes a transient outage indistinguishable from credential expiry. The correct margin depends on the system's latency and recovery objectives. Avoid a tight polling loop that repeatedly renews without regard to the returned duration. Schedule from the current lease metadata and update the schedule after a successful renewal.

The CLI `vault lease renew <lease_id>` renews a specific lease. The `-increment` option requests a duration, but Vault is not required to honor the requested increment. The returned `lease_duration` is authoritative for the next scheduling decision. Never assume that the requested duration became the granted duration. For an API client, the corresponding system lease endpoint accepts the lease identifier and optional increment. Authentication and policy must permit the operation.

### Renewal versus replacement

Renew the existing lease when the same secret is still appropriate and the lease permits renewal. Request a replacement when the old credential should rotate, when renewal is not allowed, or when policy requires a fresh credential. A replacement can overlap with the old lease briefly so the application can switch safely. After proving the new credential works, revoke the old lease. That sequence avoids both an unnecessary outage and an indefinite overlap.

A static KV value is not made dynamic by attempting to renew it. Lease commands operate on leased data. Some secrets may show lease metadata but be nonrenewable. The correct action follows the response and engine behavior. If the service no longer needs the credential, revoke it rather than renew it merely to avoid deciding. Renewal extends exposure and should have a business reason.

### Token lease and secret lease

Vault tokens also have lifecycle properties, but token renewal and secret lease renewal are different operations. A token's TTL concerns the authentication credential used to call Vault. A secret lease concerns the issued secret such as a database account. If the token expires first, the application may be unable to renew its database lease. Applications need both lifecycles to be compatible. Use the token renewal workflow for authentication credentials and the lease operation for leased secrets.

A robust service tracks both expiration windows, owner, and retry status. It should alert when renewal is denied or repeatedly unavailable, then move to an approved fallback. Do not suppress errors and continue using credentials beyond their known valid interval. If Vault is unavailable, the application must follow its risk policy: keep an existing connection only if the service's rules permit, stop new operations, or fail closed. Vault's lease does not decide the application's availability policy.

### Evidence and audit

A renewal response includes the lease ID, updated duration, and renewable status. Confirm that the response corresponds to the intended identifier and use its duration to schedule the next operation. The audit trail can show renewal activity for review. Avoid recording secret values in logs. Monitoring should distinguish “renewal succeeded,” “renewal denied,” and “Vault unreachable”; they imply different corrective actions.

During an incident, do not blindly renew every lease under a role. Identify which running workload requires continued access and whether the secret should remain valid. Broadly extending credentials can prolong exposure after a compromise. Renewal is an operational choice that preserves a specific lease; it is not a general repair action.

## How it works in practice

First inspect the lease metadata held by the service. Confirm the ID, owner, renewable flag, current duration, and whether the same database credential remains appropriate. A targeted CLI renewal is:

```sh
vault lease renew -increment=30m 'database/creds/reporting/opaque-id'
```

The requested increment is a request, not a guarantee. Inspect the returned duration and renewable status. Update the service's next renewal time from the response rather than from the command-line request. If the command reports the lease is nonrenewable or the caller lacks permission, do not retry indefinitely. Determine whether to issue a replacement credential or stop the workload.

In an application, use an authenticated request to the lease renewal endpoint and retain the response metadata. Keep the token used for the API call valid long enough to complete the operation. A renewal failure because the Vault token expired is different from a secret lease that cannot be renewed. Logs should record the result category, lease ID or safe correlation value, and timing, but omit the database password and token secret.

If the reporting job completes early, revoke the lease rather than renewing it to satisfy a timer. If it runs beyond the planned window, renew only while the workload remains authorized. For a rotation requirement, request a new credential, test it, switch clients, and revoke the old lease. That procedure changes credentials; renewal does not.

| Choice | Use it when | Operational effect |
|---|---|---|
| Action | Appropriate condition | What changes |
|---|---|---|
| Renew | Same secret remains needed and renewable | Lease time is extended; secret contents remain |
| Replace | Fresh credential or nonrenewable lease required | New secret instance is issued |
| Revoke | Consumer no longer needs the secret | Lease is invalidated and cleanup is requested |

## Common pitfalls

- **Assuming the increment is guaranteed.** Use the duration returned by Vault.
- **Waiting until expiry.** Schedule with recovery margin and bounded retries.
- **Using renewal as rotation.** Renewal does not change the secret contents.
- **Renewing a completed job's credential.** Revoke it when use ends.
- **Ignoring token expiry.** The caller must still authenticate to Vault to renew the secret lease.
- **Retrying a permanent denial.** Decide on replacement or shutdown instead of looping.

## Exam focus

- Determine whether continued use justifies renewal.
- Interpret the renewable flag and response duration.
- Distinguish secret lease renewal from token renewal.
- Know that requested increments may not be granted.
- Select replacement or revocation when renewal is unsuitable.

## Summary

- Renewal extends the lease, not the secret contents.
- Renew only when continued use is authorized.
- Schedule before expiry and use returned metadata.
- Handle denial, expiry, and connectivity failures distinctly.
- Replace to rotate, revoke when finished.
