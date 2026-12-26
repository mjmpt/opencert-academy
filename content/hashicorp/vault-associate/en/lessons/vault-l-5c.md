---
id: vault-l-5c
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-5c
lang: en
title: Use Transit when applications need cryptographic operations
summary: Use Transit when applications need cryptographic operations. Covers the operational
  decision, lifecycle, and access boundary.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/secrets/transit
  title: Transit Secrets Engine | Vault
  checked: '2026-12-12'
  expect:
    - The transit secrets engine handles cryptographic functions on data in-transit. Vault doesn't store the data sent to the secrets engine.
- url: https://developer.hashicorp.com/vault/api-docs/secret/transit
  title: Transit API operations
  checked: '2026-12-12'
  expect:
    - This endpoint encrypts the provided plaintext using the named key.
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
A case-management service stores encrypted customer identifiers in PostgreSQL. The security review rejects key material in container images, but the service must continue storing records in its existing schema. The team considers Transit and must show how encryption, decryption, authorization, rotation, and database recovery fit together.
:::

## What you need to know

### Transit separates key operations from record storage

Transit is a secrets engine that exposes cryptographic operations through Vault. A client submits plaintext for encryption and receives ciphertext. For a later read, an authorized client submits that ciphertext for decryption and receives plaintext. The application stores the ciphertext with its own record. Transit does not act as a database proxy, rewrite columns, or decide which customer field should be protected.

This changes where key operations happen, but does not transfer data ownership. The service remains responsible for record identifiers, database access, serialization, and deciding which caller may see decrypted values. A key that never leaves Vault can still be misused by a compromised service identity allowed to decrypt. Separate policies for encryption and decryption when the architecture supports distinct workloads or trust levels.

Transit keys have names and types. The supported operations depend on the key type and API endpoint. The application must follow the documented request format, encode binary input as required, and retain the returned ciphertext exactly. Transit ciphertext carries information that lets Vault identify the key version used. Treat this representation as an opaque API value. Do not parse it into an application-specific key identifier unless the API explicitly documents that behavior.

### Design the data boundary before the API call

Field encryption affects application behavior. If a service encrypts a value before inserting it, ordinary database comparisons cannot search the original plaintext as though the column were unchanged. Decide whether the application needs exact-match lookup, sorting, reporting, or partial searches. These requirements may call for a different data model or cryptographic design. Transit does not add searchable encryption semantics simply by returning ciphertext.

The service also controls plaintext exposure. During encryption, plaintext exists in the caller and the request to Vault. During decryption, it exists in the response and the consuming process. TLS protects transport, but process memory, crash dumps, tracing, request logging, and support bundles remain relevant. Redact payloads at the application boundary and verify that error reporting records status and correlation data without the body.

### Key versions, rotation, and restore

Transit supports key versioning and rotation operations. A new key version can become the version used for subsequent encryption, while older ciphertext may remain decryptable using retained versions. Rotation changes the key version used for new operations; it does not automatically rewrite records already stored by the application. If policy requires old data to be encrypted under a newer version, the application must perform a controlled re-encryption migration and verify each record.

Key configuration governs which versions remain available for cryptographic operations. Before changing minimum decryption or deletion settings, identify all data that depends on older versions and test the impact in a safe environment. A database backup containing ciphertext is only useful when the Vault key and necessary versions can still decrypt it. Recovery procedures must restore both application data and Vault access, then confirm decryption using synthetic records before returning the service to use.

Transit is different from local cryptographic libraries. With Transit, every cryptographic operation crosses a service boundary and depends on Vault authorization and availability. That can centralize key administration, but it affects latency and resilience. If the application must operate through a prolonged Vault outage, document whether it queues work, fails closed, or has another approved design. Do not silently cache key material as an emergency shortcut.

| Design question | Transit implication | Application responsibility |
|---|---|---|
| Where is ciphertext stored? | Transit returns it to the caller | Persist and associate it with the correct record |
| Who can recover plaintext? | Policy authorizes decrypt operations | Authenticate the right workload and protect its memory |
| What does rotation change? | Future operations can use a newer key version | Decide whether existing records require re-encryption |
| What happens after restore? | Required key versions must remain usable | Restore mapping, access, and test decryption |

## How it works in practice

For a proof of concept, the operator enables a Transit mount and creates a named key using documented CLI commands in a test Vault environment. The service identity receives only the required key path capabilities. A separate operator identity handles key creation and rotation. An application should not receive key-administration permissions merely because it performs encryption requests.

The application serializes a synthetic identifier, encodes it in the format expected by the API, and sends an encrypt request to the key endpoint. The response ciphertext is saved in a test database row alongside a non-sensitive record identifier. To prove the round trip, an authorized read path sends the stored ciphertext to the decrypt endpoint, then compares the result with the original synthetic input in memory. The test output reports pass or fail without printing either value.

The change ticket captures the mount path, key name, caller identity, permitted operations, request correlation identifier, and database row identifier. It excludes payloads. A negative authorization test confirms that a service identity limited to encryption cannot invoke decryption. Another test confirms that a caller with neither capability receives a denial. These checks reveal policy mistakes that a successful round trip alone would miss.

For rotation, create a test value before rotating the key, then create another value afterward. Verify both remain decryptable under the intended policy. Record which key version produced each result using supported metadata, not by inspecting undocumented string details. Then perform a test re-encryption job if the requirement demands migration. The job should read a ciphertext, decrypt it through an authorized path, encrypt the plaintext under the intended current version, and replace the stored value only after validation. Keep counts and error identifiers for auditing, not plaintext copies.

For disaster recovery, restore a test database snapshot and establish its application identity against the recovery Vault cluster. Verify access to the named key and all required versions, then decrypt a canary record. A missing key, missing version, wrong mount path, or denied policy should stop recovery rather than produce empty or corrupted data. Document the order of recovery actions and who can approve any key lifecycle change.

### Diagnostic follow-up

A database restore succeeds, but the service cannot decrypt one canary row in the recovery environment. Compare the row's recorded Transit mount and key name with the recovery cluster, then inspect key metadata and the required historical version availability. Confirm the application identity has the specific decrypt capability and that the client sends the stored ciphertext in the expected API format. Do not replace the row with an empty value or log plaintext as a workaround. Stop recovery when key or policy evidence is missing, and involve the key owner before changing retention or version settings. Record the non-sensitive row identifier and failure class only.

:::predict A restored database canary fails to decrypt in the recovery cluster. Which dependencies should be checked before changing the stored record?
Verify the recorded mount/key name, recovery key metadata and required version, caller's decrypt capability, and request encoding. Missing key/version or denied policy should stop recovery. Preserve the row and avoid logging plaintext or substituting an empty value.
:::

:::warning Common pitfalls
- Treating Transit as encrypted database storage. The application stores ciphertext and maintains the record relationship.
- Assuming centralized keys eliminate plaintext exposure. Plaintext still exists in caller processes and API exchanges.
- Allowing every encrypting service to decrypt. Separate permissions where duties and data sensitivity justify it.
- Expecting rotation to rewrite old ciphertext. Plan and test an application migration when required.
- Removing old key versions before checking backups and retained records. Validate recovery dependencies first.
- Logging request or response bodies to debug an API problem. Keep payloads out of logs, traces, and tickets.
:::

:::exam-lens Exam focus
- Identify when Transit fits an application that needs cryptographic operations while retaining its own data store.
- Distinguish key custody from application data ownership and authorization.
- Explain why rotation does not itself re-encrypt existing records.
- Recognize the dependency on Vault for authorized cryptographic requests.
- Include key versions and policy access in a recovery scenario.
:::

## Summary

- Transit performs cryptographic operations on data supplied by a caller.
- The application stores ciphertext and preserves its mapping to records.
- Policies govern who may encrypt, decrypt, or administer keys.
- Rotation affects future operations; existing data needs a migration when required.
- Plaintext remains exposed to authorized client processes.
- Restore testing must include the key and versions needed for decryption.
