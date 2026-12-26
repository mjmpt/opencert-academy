---
id: vault-l-3a
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-3a
lang: en
title: Choose service or batch tokens for a workload
summary: Choose service or batch tokens for a workload.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/tokens
  title: Tokens (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - service tokens
  - batch tokens
  - time-to-live
- url: https://developer.hashicorp.com/vault/docs/commands/token/create
  title: token create command (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - vault token create
  - orphan
  - periodic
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
A retail platform runs two Vault clients. A nightly reconciliation task lasts several minutes and can authenticate again on its next scheduled run. A pricing daemon stays active through deployments and needs a credential that can be renewed under controlled limits. The platform team must select token types from each process's lifecycle and recovery behavior.
:::

## What you need to know

### Service tokens retain lifecycle state

Vault service tokens are the standard token type. Vault stores their lifecycle state, allowing operations such as lookup, renewal, and revocation when the caller has the required authority. A service token can have child tokens, and its accessor supports management workflows that avoid passing the token value itself. These properties make it useful for workloads that need lifecycle operations, but they also create state that operators must manage.

A service token is not automatically renewable forever. Renewal depends on its configuration, TTL, and maximum lifetime rules. A periodic token can be renewed repeatedly according to its period, subject to applicable limits and authorization. A token with a bounded maximum lifetime eventually needs replacement even if it has been renewed along the way. A daemon therefore needs both a renewal process and a plan for obtaining a new token before its allowed lifetime ends.

Persistence increases the consequences of credential exposure. Protect the token value wherever the client stores or caches it, restrict access to its host, and avoid logging it. Retain the accessor where an authorized operations process can use it for lookup or revocation. When the application is retired or a token is suspected compromised, revoke the credential through the established incident process and confirm the workload has stopped relying on it.

### Batch tokens trade lifecycle operations for lightweight issuance

Batch tokens are designed as lightweight tokens and are not persisted in the same manner as service tokens. They cannot be renewed, looked up, or revoked using the normal service-token lifecycle. They cannot create child tokens. Their client must complete its work before expiry or obtain a new token through its authentication method. A batch token can fit a short operation with a reliable fresh-login path, but it does not fit software that assumes renewal will extend its current credential.

The absence of persisted lifecycle state does not make a batch token harmless. While valid, it authorizes the capabilities attached to it. A process, log, or crash dump can expose it. The shorter lifecycle can reduce the time available for reuse after expiry, but the client still needs secure delivery and a recovery plan for failures before expiry.

Token type is distinct from authentication method. AppRole, cloud authentication, or another auth method establishes an identity and issues a token with configured properties. The type must be checked in the resulting token rather than inferred from the login mechanism. Likewise, token type does not determine authorization scope. Policies determine which paths and operations the token can use.

### Match the type to runtime behavior

For the nightly reconciliation job, the operational question is whether it needs to keep the same credential across work intervals. If every run can authenticate at startup and terminate before the assigned TTL, a batch token can be appropriate. If the task may pause for a long retry or must resume after process restart with the same credential, an explicit service-token design may be more suitable. The decision should use the measured maximum runtime and failure behavior, not an informal label such as “batch.”

For the pricing daemon, renewal can reduce needless logins while the service operates continuously. The team must monitor remaining TTL, retry renewal before expiry, and alert on repeated failures. If the token approaches a maximum lifetime, the daemon must acquire a replacement through its normal auth method and switch safely. Renewal and reauthentication are different recovery operations, so test both where the design expects both.

Vault availability also matters. If renewal fails during a brief outage, a service can keep retrying only while the token remains valid. A batch job that cannot authenticate before its TTL ends must fail or reschedule according to its business rules. Neither design should fall back to a root token or a credential copied manually by an operator. Define what the application does at each boundary: continue with a valid token, retry within a limit, obtain a replacement, or stop and alert.

### Establish selection evidence

A useful design record captures the workload's normal and worst-case runtime, restart behavior, renewal requirement, login method, token TTL and maximum lifetime expectations, storage location, and response to exposure. These facts show why the selected lifecycle fits. Also record how the team will test expiry behavior without waiting in production. A non-production role with a short TTL can exercise renewal or fresh login and show whether the application handles the returned token correctly.

Inspect safe token metadata after issuance. Confirm the type, policies, TTL, renewability, and accessor-related behavior that the workflow relies on. Do not copy token values into the ticket. Verify authorization separately with a harmless request to the intended path and a prohibited path. A service token with the right lifecycle can still carry excessive policies; a batch token can still be issued with the wrong identity configuration.

## How it works in practice

Consider a short reconciliation job that reads one secret and exits. Its AppRole is configured to issue the intended token type and a TTL that exceeds the validated runtime with a small operational margin. The job authenticates at startup, reads the required secret, reports completion, and discards its in-memory credential when the process exits. It does not attempt token renewal.

For a service-token example created by an authorized operator, the CLI can request an explicit type and policy. The command output includes a token value, so the example uses an environment variable only as a placeholder and must not be copied into a shared shell history.

```shell
vault token create -type=service -policy=pricing-read -ttl=30m
vault token lookup
```

A production workload should normally receive its token through its configured auth method rather than a human-created token. The daemon stores the token in its protected runtime location, schedules renewal before the current TTL is nearly exhausted, and observes the renewal response. It must replace the in-memory token with the returned value if renewal produces a new token value. If renewal is rejected because a lifetime limit has been reached, it authenticates again through the configured role and validates the replacement before switching traffic.

For the nightly batch job, the test should demonstrate the full recovery path: authenticate, execute a synthetic read, allow expiry in a controlled environment, and authenticate again on the next run. For the daemon, test successful renewal, a renewal denial, and a fresh login after the configured lifetime boundary. Record timestamps and safe metadata, not credentials. The result should demonstrate that each process behaves as its lifecycle design promises.

A short outage drill adds another useful outcome. Delay Vault access while the service token remains valid, then restore connectivity and confirm renewal succeeds. For the batch process, make authentication unavailable before a scheduled run and verify the job fails safely or is retried according to its schedule. Do not let a retry loop outlive the token's useful window without raising an alert. If the application cannot recover without a person, that limitation belongs in the operational design before the token type is approved.

### Lifecycle comparison

| Property | Service token | Batch token |
|---|---|---|
| Vault lifecycle state | Persisted token record | Not persisted in the same manner |
| Renewal | Possible when token configuration and limits allow | Not supported |
| Lookup and revocation | Supported through service-token workflows | Normal lookup and revocation are unavailable |
| Child tokens | Can create children when authorized | Cannot create child tokens |
| Workload fit | Resident client needing lifecycle management | Bounded task that can obtain a fresh token |
| Recovery after expiry | Renew before limits or authenticate for replacement | Authenticate for a new token |


### Diagnostic review

### Worked diagnostic: the job cannot finish within its token window

A reconciliation job's safe metadata shows a batch token with a 20-minute TTL. Recent run records show the job needs about 35 minutes when the downstream report service is slow. The client logs a renewal failure at minute 19 and exits before writing its completion marker. Since batch tokens cannot renew, repeating the renewal call is not a recovery path. The current evidence points to a mismatch between the credential lifecycle and the measured runtime.

Preserve the job duration distribution, token type and effective TTL, renewal response category, auth method, and completion state. Keep the token secret out of logs. Determine whether the job can safely authenticate again on a later run or whether one run must retain a renewable service token. If it is redesigned for a service token, define renewal margin and maximum-lifetime replacement behavior; do not extend policy scope just to solve duration. If it remains a batch job, set its issuance and scheduling policy around a validated maximum runtime and fail or reschedule safely when Vault is unavailable. Test the chosen path in a non-production environment with a simulated slow dependency and controlled expiry.

After the test, verify that a completed job writes its completion marker once and that a failed run does not leave partial work mistaken for success. Record the token type and effective metadata from the test, not only the requested role settings. Recheck authorization separately with a harmless allowed read and a prohibited path. The lifecycle choice should be based on runtime and recovery evidence while policies remain narrow.
:::predict Evidence: the batch token has a 20-minute TTL, the measured job can take 35 minutes, and renewal fails at minute 19. What design decision should be tested?
Do not retry renewal on the batch token. Either make the job finish within its bounded token window and reauthenticate on a later run, or use an appropriately scoped service-token design with tested renewal and replacement behavior.
:::

:::warning Common pitfalls
- **Choosing batch solely because the client has many requests.** Check runtime, renewal, and feature requirements alongside issuance characteristics.
- **Assuming every service token renews indefinitely.** Check TTL, periodic settings, and maximum lifetime behavior.
- **Building renewal into a batch client.** A batch token cannot renew; design fresh authentication instead.
- **Inferring type from AppRole or another login method.** Inspect the issued token metadata and role configuration.
- **Treating a short TTL as a substitute for policy limits.** Keep path grants narrow for either token type.
- **Leaving expiry recovery undefined.** Exercise renewal denial and fresh login in a safe environment.
:::

:::exam-lens Exam focus
- Compare service and batch token persistence and lifecycle capabilities.
- Select a token type from process duration, renewal needs, and reauthentication ability.
- Distinguish token type from the authentication method and attached policies.
- Explain why service-token renewability still depends on configured limits.
- Choose an appropriate recovery path when a token expires or renewal fails.
:::

## Summary

- Service tokens retain lifecycle state and support renewal when configuration permits.
- Batch tokens are lightweight, cannot renew, and need fresh authentication after expiry.
- Authentication method issues tokens, while token type controls lifecycle behavior.
- Policies determine authorization independently of token type.
- Test expiry, renewal, reauthentication, and outage behavior before deployment.
