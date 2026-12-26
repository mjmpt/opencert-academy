---
id: vault-l-5e
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-5e
lang: en
title: Use response wrapping for a controlled handoff
summary: Use response wrapping for a controlled handoff. Covers the operational decision,
  lifecycle, and access boundary.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/response-wrapping
  title: Response Wrapping | Vault
  checked: '2026-12-12'
  expect:
  - response wrapping
  - wrapping token
- url: https://developer.hashicorp.com/vault/docs/commands/token/lookup
  title: Token lookup command
  checked: '2026-12-12'
  expect:
    - The token lookup displays information about a token or accessor.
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
A release controller requests a short-lived database credential for a worker that may not start for several minutes. The controller must not put the password in the job queue, because queue readers and diagnostic tools can inspect message bodies. The security engineer proposes response wrapping and needs to define how the worker validates, redeems, and recovers the handoff.
:::

## What you need to know

### The response is replaced by a token

Response wrapping changes what the requesting client receives. Instead of the normal response body, Vault stores that response in the cubbyhole of a single-use token and returns the wrapping token. The recipient presents that token to Vault through an unwrap operation. The sensitive response then comes back from Vault. The queue carries a reference that authorizes one retrieval, not the database password itself.

This mechanism separates the privileges of the component that calls a powerful API from the component that consumes its result. A controller can request credentials or another protected response, then pass the wrapping token to a worker. The worker needs an identity that can reach Vault and unwrap the response. It need not receive the controller's broader token. The wrapping token is still sensitive: anyone who obtains a usable copy may race the intended worker to unwrap it.

### Inspect before consuming

A wrapping response includes metadata such as its token time to live, creation time, and creation path. The holder can look up those properties before unwrap. The creation path gives the worker a way to check that the token came from the expected API operation. The lookup operation does not reveal the wrapped body. Validation is useful for detecting a token from an unexpected path or an already unusable handoff, but it does not prove that the worker is the only party that has seen the token.

The recipient should first confirm the Vault address through its trusted configuration, then inspect metadata, and then unwrap. HashiCorp documents lookup at `sys/wrapping/lookup` and unwrap through the wrapping operations. A token is not self-authenticating evidence about the server that issued it. If an attacker can redirect the worker to a hostile Vault endpoint, the worker needs trusted server discovery and TLS validation to avoid accepting the wrong service.

### Time and single use define the recovery model

The wrapping token has a lifetime distinct from the secret inside the response. A short token lifetime limits how long an intercepted token can be used, but the useful interval must still accommodate queue delay, worker startup, authentication, and temporary Vault unavailability. Set the wrap TTL to the smallest duration that covers the measured handoff path with an operational margin. Do not assume that a wrapped response changes the database credential's own lease or revocation rules.

A successful unwrap consumes the wrapping token. If the worker unwraps successfully and crashes before persisting the result securely, retrying the same message cannot retrieve the response again. If the token expires before use, the worker cannot recover the content by repeatedly asking. The controller must create a replacement through the original credential-generation workflow and handle any credential created by the failed attempt. Idempotency state should track job identifiers and outcomes, never the token or plaintext credential.

### Wrapping versus nearby controls

Wrapping reduces direct secret exposure in relays. It does not replace authentication, policy authorization, transport security, queue access control, or careful logging. Vault audit records and application telemetry should support incident investigation without recording bearer token strings or response bodies. Restrict who can read the queue, who can invoke the unwrap API, and which workload identity the worker uses.

Do not confuse response wrapping with token wrapping during authentication workflows or with a normal Vault token used for subsequent API calls. The wrapping token is narrowly intended to retrieve one wrapped response. Once the worker unwraps a login response, for example, any Vault token inside that response has its own policy and TTL. Those are two separate token lifecycles: the outer handoff token expires or is consumed, while the returned credential follows its own rules.

### Choose wrapping when the delivery path is the problem

Wrapping is useful when one trusted broker must call Vault and hand a result to a later consumer without exposing the result to intermediate systems. It is less useful when the application can safely authenticate directly to Vault and retrieve its own response. The extra protocol adds metadata validation, TTL coordination, one-time consumption, and a recovery path. Use it when that separation addresses a real boundary in the architecture.

A practical design names the creator, intended recipient, allowed delivery channel, expected creation path, token TTL, and response-loss procedure. The worker should fail closed if metadata is unexpected. The controller should be able to issue a fresh result after expiry, and an operator should know how to revoke or clean up a generated database credential when a failed attempt may have left one active.

## How it works in practice

Assume a release controller obtains a database credential for job `deploy-847`. The API request asks Vault to wrap its response for a short interval. In the CLI, the `-wrap-ttl` option requests wrapping for a command response. A controlled demonstration can use a nonproduction mount and synthetic data; never paste a real token into a shared shell or ticket.

```sh
vault read -wrap-ttl=5m database/creds/deploy-role
```

The result presented to the controller is a wrapping token response and its metadata, rather than the credential body. The controller places the token in the protected job message and records only `deploy-847`, the creation time, and the expected path. Queue retention and access are set to match the sensitivity of a bearer token. Logging middleware must redact the token field.

When the worker starts, it authenticates to the configured Vault server using its workload identity. It looks up the wrapping metadata and compares the creation path with `database/creds/deploy-role`. It also checks that the returned TTL leaves enough time to continue. If those checks pass, the worker unwraps the response and sends the credential directly to the database client through a protected in-memory path. It does not print the token or credential, and it does not persist the password in the job record.

The controller marks the handoff consumed only after receiving a nonsecret completion signal from the worker. If the worker reports that the token expired before unwrap, the controller requests a new credential and a new wrapping token. If the worker reports that unwrap succeeded but the connection failed, the runbook checks the credential lease and revokes or allows it to expire according to the engine workflow before creating a replacement. If lookup shows the wrong creation path, the worker rejects the handoff and raises an incident rather than trying to unwrap an unexpected response.

The evidence for the change review is a trace containing the job identifier, request path, identity names, metadata check result, unwrap status, database connection outcome, and cleanup result. It excludes both token and credential values. This record allows the operator to distinguish delivery failure from database authentication failure without turning observability into another secret store.

## Comparison

| Method | What the intermediary carries | Useful property | Main failure case |
|---|---|---|---|
| Direct Vault access | No secret handoff message | Consumer retrieves its own response | Consumer needs direct Vault access and policy |
| Response wrapping | Single-use wrapping token | Broker and consumer can have separate roles | Token expires, is consumed early, or is intercepted |
| Plain queue payload | The original credential or response | Simple consumer implementation | Queue readers, logs, or traces expose the value |
| Encrypted application envelope | Ciphertext plus application key management | Application controls encryption format | Key distribution and envelope lifecycle become application duties |

### Diagnostic follow-up

The worker receives a wrapped response, but lookup metadata reports a creation path different from `database/creds/deploy-role`. Treat the mismatch as an invalid handoff, not a reason to unwrap and inspect the contents. Verify the job identifier, expected path, wrapping TTL, and trusted controller identity using safe metadata. Reject the token and route the event to the owner; do not put the wrapping token or credential in an issue. If the path matches but the TTL is too short, request a fresh credential and wrapping token through the approved flow. If unwrap already succeeded and the database connection failed, handle the resulting lease according to its owner and cleanup procedure.

:::predict The worker's wrapped-response metadata names an unexpected creation path. What should happen before any unwrap attempt?
Reject the handoff and compare safe job, expected path, TTL, and controller identity metadata. Do not inspect payload contents by unwrapping. Escalate the mismatch; request a fresh handoff only through the approved controller flow.
:::

:::warning Common pitfalls
- **Treating the wrapping token as harmless metadata.** It is a bearer capability. Restrict access and redact it from logs.
- **Unwrapping before validating the origin.** Check the trusted Vault endpoint and expected creation path first.
- **Setting an unrealistically short TTL.** Measure queue delay and startup time, then define a replacement process for missed windows.
- **Retrying after a successful unwrap.** Single-use consumption means a lost response needs a new request and cleanup decision.
- **Confusing outer and inner token lifetimes.** The wrap TTL does not set the lifetime of a returned database lease or Vault token.
- **Assuming wrapping replaces identity controls.** The worker still authenticates, and policy still governs allowed operations.
:::

:::exam-lens Exam focus
- State what response wrapping returns and where Vault keeps the original response.
- Explain why the wrapping token must be protected despite the payload being hidden from the queue.
- Use lookup metadata to validate creation time and path before unwrap.
- Distinguish the wrapping token lifecycle from the credential or Vault token inside the response.
- Select a recovery action for expiry, unexpected metadata, replay, or response loss.
:::

## Summary

- Vault can return a single-use token in place of a normal API response.
- The original response remains in the token's cubbyhole until unwrap.
- Lookup metadata helps verify the expected creation path before consumption.
- A short TTL reduces the handoff window but requires measured timing and recovery.
- Wrapping does not replace worker authentication, policy, or queue controls.
- A successful unwrap followed by response loss requires a fresh workflow and cleanup review.
