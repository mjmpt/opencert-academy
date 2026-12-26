---
id: vault-l-6a
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-6a]
lang: en
title: "Encrypt and decrypt with Transit"
summary: "Encrypt and decrypt with Transit: concepts, configuration, operational checks, and common access decisions."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/secrets/transit
    title: Transit secrets engine
    checked: '2026-12-12'
    expect:
      - The transit secrets engine handles cryptographic functions on data in-transit. Vault doesn't store the data sent to the secrets engine.
  - url: https://developer.hashicorp.com/vault/api-docs/secret/transit
    title: Transit API operations
    checked: '2026-12-12'
    expect:
    - post /transit/encrypt/:name
    - post /transit/decrypt/:name
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A claims processing service stores encrypted customer identifiers in an external document database. The application team wants Vault to manage the cryptographic key while the database continues to hold the encrypted records. Transit provides an encryption service over the Vault API; the application sends data for cryptographic processing and stores the returned ciphertext itself.
:::

## What you need to know

### Transit separates key custody from application data

Transit is an encryption-as-a-service secrets engine. It exposes cryptographic operations through Vault while leaving submitted plaintext and returned ciphertext outside the engine's persistent secret storage. Vault stores key material and key configuration. This differs from KV, where the engine stores arbitrary secret values and returns them on an authorized read.

This separation can centralize key access policy and cryptographic operations. It does not move application data into Vault, and it does not remove the application's responsibility to store ciphertext safely or associate ciphertext with the correct key name. A later decrypt request must identify the key and supply the ciphertext in the expected format.

### Transit requests use base64 payloads and versioned ciphertext

The API expects the plaintext field to be base64-encoded. The response includes ciphertext with a Vault-specific prefix and version information. Use the documented API operation rather than inventing a format. The ciphertext identifies a key version, enabling Vault to select the corresponding version for decryption as long as that version remains permitted by key configuration.

Base64 is an encoding, not encryption. It makes arbitrary bytes suitable for JSON transport. Do not describe a base64 string as protected data. The security boundary is the cryptographic operation and Vault authorization, while TLS protects the client-server transport in transit.

The application needs policy permission on the relevant key operation paths. Encrypt and decrypt capabilities can be separated. A service that only writes new encrypted records may need encrypt permission without decrypt permission. A recovery or read path can receive decrypt access based on operational need. Access to key configuration and rotation operations should remain restricted to key administrators.

### Choose key behavior to fit data and operations

Transit supports named keys and operations for encryption and decryption. Key type and options affect supported operations and behavior. Pick a documented key type that supports the intended workflow, then test payload size, encoding, and error handling with the client library. Do not assume every cryptographic algorithm provides the same guarantees or supports every operation.

For a typical encrypt/decrypt flow, the caller sends a plaintext payload to the encrypt endpoint and stores the returned ciphertext alongside the record. To retrieve it, the caller sends that ciphertext to decrypt and decodes the returned base64 plaintext. The application should treat both the original and decrypted value as sensitive. Audit access, avoid logging payloads, and handle errors without exposing submitted data.

### Transit does not replace application security

Encryption cannot compensate for a compromised application identity that has decrypt permission. A service with unrestricted access to decrypt all data under a key can read the corresponding records. Use policy boundaries and separate keys where the data ownership boundary warrants them. Keep key-administration permissions apart from runtime encryption permissions.

Transit also does not decide which records are authorized for a user. The application must enforce record-level access before requesting decryption. Ciphertext may be copied, backed up, or replicated by the external data store; its protection depends on key access and the lifetime of the relevant key versions. Include key names and ciphertext version handling in backup and recovery plans.

## How it works in practice

An operator mounts Transit and creates a named key. Then a client encrypts the base64 encoding of a small test string. The shell sample uses `base64` to prepare an input and assumes an authenticated Vault session.

```sh
vault secrets enable transit
vault write -f transit/keys/customer-records
printf 'claim-8472' | base64
vault write transit/encrypt/customer-records plaintext=<BASE64_VALUE>
vault write transit/decrypt/customer-records ciphertext=<VAULT_CIPHERTEXT>
```

The angle-bracketed values are placeholders, not literal shell syntax. In a script, capture the base64 output and parse the ciphertext field from the response without printing plaintext to logs. The key must exist before encryption. The decrypt operation accepts the ciphertext returned by Vault and returns base64 plaintext, which the caller then decodes.

A robust client also checks that the returned ciphertext has the expected prefix, stores the key name with the record, and rejects malformed or unexpected response fields. Test a round trip with non-production data. Verify that encryption and decryption policies are distinct if the application has separate write and read components. Use the Transit API documentation for request fields and response handling in the actual client language.

Key naming is part of the application contract. A database row containing ciphertext should retain enough non-sensitive metadata to choose the correct Transit mount and key name later. Avoid deriving key names directly from untrusted input. If tenants or data classes need separate access boundaries, use a deliberate naming and policy design instead of granting one client wildcard access to all keys. A deployment should also account for Vault availability: encryption requests require an authenticated reachable Vault endpoint, so applications need bounded retries and clear failure handling. Do not silently fall back to writing plaintext when Vault cannot be reached. Buffering and retry behavior should preserve the original operation's intent without duplicating unrelated database writes. During incident response, use a harmless known test value to distinguish an authentication problem, a policy denial, a missing key, and malformed ciphertext. These failures have different remedies, and widening policy to address all of them can grant much more access than intended.

| Design choice | Transit | KV v2 |
|---|---|---|
| Primary operation | Cryptographic transform | Store and retrieve values |
| Plaintext persistence in Vault | No | Yes, as a secret value |
| Returned data | Ciphertext or decrypted payload | Stored field values |
| Application responsibility | Store ciphertext and control decrypt use | Retrieve and protect returned values |

### Diagnostic follow-up

Encryption succeeds for a synthetic claim identifier, but the application stores ciphertext without recording which Transit mount and key name produced it. A later authorized reader cannot reliably select a decrypt endpoint. Verify the ciphertext response, non-sensitive key/mount metadata stored with the record, and the caller's separate encrypt and decrypt capabilities. Test a round trip in memory with synthetic input and compare only a pass/fail result. Do not fall back to plaintext if Vault is unavailable, and do not give the encrypt-only writer decrypt or key-administration access just to simplify the test. Define bounded retries and preserve database write intent without logging payloads.

:::predict Transit encryption succeeds, but the stored record omits the mount and key name. What evidence should be added before relying on future decrypts?
Record non-sensitive mount/key identifiers with the ciphertext and verify the authorized reader can use the corresponding decrypt route. Test a synthetic in-memory round trip and distinct encrypt/decrypt capabilities. Do not store plaintext or grant key administration to the application.
:::

:::warning Common pitfalls
- Sending ordinary text where the API expects base64. Encode bytes before constructing the request.
- Calling base64 encryption. Base64 is transport encoding and provides no confidentiality.
- Expecting Vault to retain the application ciphertext. The client stores the returned value externally.
- Giving every runtime component decrypt access. Separate capabilities according to actual data flows.
- Logging plaintext, ciphertext, or complete request bodies during troubleshooting. Redact payloads and retain only safe metadata.
:::

:::exam-lens Exam focus
- Explain Transit as a service for cryptographic operations with key material held by Vault.
- Trace the base64 input, ciphertext response, and decrypt flow.
- Compare Transit with a storage engine such as KV.
- Identify that Transit does not store the application data it processes.
:::

## Summary

- Transit performs encryption operations without storing submitted data.
- Callers base64-encode plaintext for API transport.
- The ciphertext returned by Vault is stored and managed by the application.
- Key names and ciphertext versions matter for future decryption.
- Policies should separate cryptographic use from key administration.