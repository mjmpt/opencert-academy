---
id: vault-l-5h
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-5h]
lang: en
title: "Reading secrets through Vault interfaces"
summary: "Reading secrets through Vault interfaces: concepts, configuration, operational checks, and common access decisions."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/commands/kv/get
    title: KV get command
    checked: '2026-12-12'
    expect:
    - vault kv get -mount=secret
    - Secret Path
  - url: https://developer.hashicorp.com/vault/docs/secrets/transit
    title: Transit secrets engine
    checked: '2026-12-12'
    expect:
      - The transit secrets engine handles cryptographic functions on data in-transit. Vault doesn't store the data sent to the secrets engine.

review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A payroll service needs one database configuration value during startup, while an operator needs to inspect a Transit key's metadata during an incident review. The team wants a repeatable rule for choosing the CLI, UI, or API, and for distinguishing a returned secret from a value that the engine itself stores.
:::

## What you need to know

### The path identifies both mount and operation

Vault requests are routed by path. For KV v2, the user-facing CLI command can hide some API details, but the HTTP API distinguishes data operations from metadata operations. A read of `payroll-kv/data/benefits` retrieves the current version of a value. A read under `payroll-kv/metadata/benefits` addresses metadata such as version history and custom metadata. Policies must match the API paths, including the `data/` segment for KV v2 reads.

This path distinction prevents a common access review error. A policy that grants `read` on `payroll-kv/benefits` does not necessarily grant the KV v2 data endpoint. Use the mount type and version to interpret the route. CLI helpers may construct the correct API path for you, while raw HTTP callers must use the documented endpoint precisely.

### A read is still an authorized operation

Vault checks the caller's token policies before returning data. A read capability permits retrieval at the matching path; it does not grant writes, deletion, mount configuration, or access to every secret. Keep runtime policies narrow and test the actual token. An administrator's successful read under a broad policy says little about what a service identity can retrieve.

The API response is structured data, and CLI output is formatted for terminal use. Both can expose plaintext to shells, command histories, logs, or process capture. Do not paste credentials into tickets. Use safe output handling in scripts, limit retention, and avoid commands that print secret values during routine diagnostics when metadata or status is enough.

### Engine semantics vary

KV returns values that were written to it. KV v2 adds versioning and supports reading earlier versions when the caller has access to the relevant endpoint. A database engine can return generated credentials together with lease information. Transit accepts cryptographic operations and returns ciphertext or plaintext rather than acting as an arbitrary data store. The interface may look similar, but the lifecycle and data meaning come from the selected engine.

For dynamic credentials, a read may create a new lease and account. Repeating the request may issue another credential rather than return the same value. Treat these reads as operational actions with consequences. For KV, repeated reads of the same version are generally retrievals. For Transit, a request to decrypt processes ciphertext without storing the submitted payload.

### The UI is useful for exploration, not a substitute for policy design

The web UI can help a human browse mounts and enter data for supported engines. Its forms provide an accessible path for exploratory work, but applications generally need a programmatic API or client. UI navigation also depends on the user's namespace and token. If an operator sees a mount but cannot read a path, check capabilities and namespace before assuming the value is absent.

Use API paths when building automation and document the expected method, path, and response fields. Use CLI commands for an operator runbook that a person executes under an authenticated session. For either interface, confirm that the token source is appropriate and that output handling protects secret material.

## How it works in practice

A service reads one KV v2 value using the CLI. The example uses a placeholder mount and secret path:

```sh
vault kv get -mount=payroll-kv benefits
```

The CLI helper targets the KV v2 data API. To call the API directly, an authenticated client sends a GET request to `/v1/payroll-kv/data/benefits`. The response places the secret fields inside `data.data`, with version metadata under `data.metadata`. A metadata-only check can use the appropriate metadata endpoint when the client does not need the plaintext value.

For Transit, a client invokes an operation path such as `transit/encrypt/customer-pii` or `transit/decrypt/customer-pii`, with a JSON body containing the base64-encoded input. The output field contains a Vault ciphertext or the decrypted base64 representation. The client must preserve the key name and ciphertext format needed for later decryption; it should not treat Transit ciphertext as a stored Vault secret.

In the UI, the operator selects the mount, chooses the relevant operation or secret, and provides the required values. They should verify the selected mount and path before submitting. A successful UI display is not proof that an application token has the same access. Test with the production identity in a safe environment and inspect only the minimum returned fields.

When a dynamic database credential is requested, capture its lease ID securely along with the intended consumer so it can be renewed or revoked. Do not put the password into ordinary logs. When reading KV, remember that version selection and deletion behavior are specific to KV v2. When using Transit, remember that the engine does not retain the caller's input or output as secret records.

| Need | Typical interface | Important detail |
|---|---|---|
| Human checks a mount or enters a value | UI | Namespace and token still control visibility |
| Operator follows a runbook | CLI | Helper commands may map to engine-specific API paths |
| Service retrieves data repeatedly | HTTP API or Vault client | Handle tokens and response data without logging secrets |
| Application asks for cryptography | Transit API | Send base64 input and retain returned ciphertext externally |

A practical access review should trace the whole request. Identify the authentication method that produced the client token, inspect the token's attached policies, and compare the requested path with the mounted engine. Then decide whether the action needs `read`, `update`, or another capability. A successful login proves only that Vault issued a token. It does not prove that the token can read a particular secret. Similarly, a policy stanza that looks correct can still refer to the wrong mount or namespace. Reproduce the request with the service identity and a harmless test value, then record the request path and result without retaining sensitive response fields. This process keeps troubleshooting focused on routing and authorization rather than widening access speculatively.

### Diagnostic follow-up

The payroll service's CLI helper reads `payroll-kv` successfully, but the raw API client receives 403 on `/v1/payroll-kv/metadata/benefits`. The service only needs the current value at startup. Compare the request method and path with the KV v2 data route, then inspect the service token's effective capability on that route. Do not grant metadata listing or read access merely because a different endpoint failed. If the application does not need version history, keep its policy focused on the data read. Test the exact request with a harmless value and the service identity, and record the path and result without retaining plaintext. The CLI helper and raw API call are different routes even when they refer to the same human-facing secret name.

:::predict The CLI helper reads the current value, but the raw API request to `/v1/payroll-kv/metadata/benefits` gets 403 and the service only needs startup data. What should be checked before changing the policy?
Confirm the raw request's method and path, then check the service token's capability on `/v1/payroll-kv/data/benefits`, the KV v2 data route. If that is the required operation, preserve the narrow data-read policy and correct the client route; do not add metadata access for an unused history operation.
:::

:::warning Common pitfalls
- Omitting `data/` from a raw KV v2 API policy or request. Match the path to the engine version.
- Assuming all engine reads are passive. A database credential read can create a new lease.
- Treating Transit ciphertext as a secret stored in Vault. The application or its storage layer retains the result.
- Using a broad human token to test an application's access. Test with the intended identity.
- Printing returned secret values in CI logs or shell transcripts. Limit output and protect the execution environment.
:::

:::exam-lens Exam focus
- Distinguish CLI convenience paths from raw API paths.
- Recognize that UI, CLI, and API requests are all subject to policy and namespace.
- Compare KV retrieval, dynamic credential issuance, and Transit operations.
- Identify where KV v2 data and metadata endpoints differ.
:::

## Summary

- Vault routes requests by mount path and engine-specific operation.
- KV v2 uses distinct data and metadata API paths.
- A dynamic credential read may create a new lease and remote account.
- Transit processes cryptographic input and does not store the payload.
- Protect returned values regardless of whether they came from CLI, UI, or API.