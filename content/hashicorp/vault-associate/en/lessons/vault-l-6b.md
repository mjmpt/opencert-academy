---
id: vault-l-6b
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-6b]
lang: en
title: "Rotate a Transit key safely"
summary: "Rotate a Transit key safely: concepts, configuration, operational checks, and common access decisions."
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
    - this endpoint rotates the version of the named key
    - post /transit/keys/:name/rotate
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A health analytics team has used one Transit key for a year and has scheduled a rotation as part of its key management policy. Historical ciphertext remains in an archive and must still decrypt, while new records should use the current key version. The operator needs to rotate the key without confusing rotation with re-encrypting every existing record.

## What you need to know

### Rotation creates a new key version

A Transit key can have multiple versions. Rotation advances the key to a new version for subsequent encryption operations. The existing ciphertext remains associated with the version that encrypted it. Decryption can use older versions when the key configuration permits access to those versions.

Rotation therefore changes which key version is used going forward. It does not automatically rewrite every ciphertext held by an application or external database. This distinction is essential for planning storage migration. Some systems can retain old ciphertext indefinitely and allow Transit to decrypt by version. Others require a data rewrap or application-level migration for policy, performance, or retention reasons.

### Rewrapping is different from ordinary decryption

Transit provides rewrap operations to move ciphertext to the latest key version without returning plaintext to the caller. Rewrapping is useful when an application wants to update stored ciphertext after rotation while minimizing plaintext exposure in the application process. It still requires the appropriate policy and a carefully managed data update process.

A rewrap does not change the underlying application data, but the caller must replace the stored ciphertext with the returned ciphertext only after validating the result and transactionally updating the record. If the write fails after rewrap, retain the original value until the new ciphertext is confirmed durable. Test batch size, retries, and concurrent updates for the application's storage system.

### Version retention affects decryptability and storage

Transit key configuration includes minimum decryption and encryption version controls. Restricting decryption below a selected version can make older ciphertext unavailable through normal operations. Deleting or archiving older key versions has operational consequences. Do not increase the minimum decryption version until inventory confirms that no required record depends on an older version, or a tested rewrap process has migrated it.

Key rotation frequency should follow the organization's policy and threat model. Rotation alone does not remediate data already exposed with a compromised key or an attacker who retains decrypt access. Respond to compromise with access revocation, key and token review, and a data-specific recovery plan. Do not confuse Transit data-key rotation with rotating Vault's own storage encryption or unseal configuration. These are different layers.

### Separate key usage from key administration

Runtime clients often need encrypt and sometimes decrypt operations. A key administrator may need permission to rotate or tune the key. These responsibilities should not automatically be combined. Restrict the administrative endpoint paths and record who initiated a rotation, when it occurred, and which applications depend on the key.

Before a scheduled rotation, confirm that clients accept the ciphertext format, that they do not hard-code a particular version, and that backups include the key name and ciphertext. After rotation, encrypt a test value and verify that the response reflects the new current version. Then decrypt both a pre-rotation test ciphertext and a post-rotation test ciphertext while old versions remain allowed.

## How it works in practice

The key administrator rotates a Transit key with the documented API operation. The CLI form corresponds to writing the rotate endpoint:

```sh
vault write -f transit/keys/customer-records/rotate
vault read transit/keys/customer-records
vault write transit/encrypt/customer-records plaintext=<BASE64_VALUE>
```

The force flag submits an operation that does not require a request body. Read the key metadata and confirm the latest version changed. Encrypt a harmless test payload and inspect the returned ciphertext version marker. Do not use the test to infer that stored records were migrated; rotation only changes the version used for new encryption operations.

If policy calls for migrating old ciphertext, use the rewrap operation in a controlled batch and write each returned ciphertext back to its record. Maintain a rollback copy until the update is verified. For a very large archive, schedule batches and monitor Vault and storage performance. The rewrap endpoint avoids sending plaintext back to the client, but the client still handles ciphertext and must protect the token used for the operation.

A planned decryption cutoff is a separate change. First enumerate key version dependencies, complete any rewrap work, validate backups, and only then adjust minimum decryption version if required. The exact risk is data loss of access, not necessarily deletion of the ciphertext itself. Keep key configuration and application records synchronized in recovery documentation.

A rotation runbook should identify the key owner, a change window, a representative test record, and the system of record for ciphertext. Capture the current key metadata before the operation, then compare it with the post-rotation version. This gives the reviewer evidence that the version advanced without implying that an archive was re-encrypted. If several applications share one key, coordinate their release schedules and identify which readers may lag behind. A reader that understands Vault's versioned ciphertext can often continue decrypting older values while older key versions remain available. A client that parses or strips the ciphertext prefix may fail unexpectedly. Include a rollback decision that restores the prior stored ciphertext when an application-side rewrap write fails, while retaining the newly rotated key version. Rolling a key backward is not the same as reversing the rotation; the new version already exists. Treat key version history as an append-only operational fact and plan forward from it.

| Action | Effect | Existing ciphertext |
|---|---|---|
| Rotate key | Creates a newer key version for new encryption | Remains tied to its original version |
| Rewrap ciphertext | Produces ciphertext under the latest version | Caller updates its stored ciphertext |
| Raise minimum decryption version | Prevents decrypting versions below the threshold | Older values may become unreadable |
| Change application record | Stores the new wrapped ciphertext | Requires verified durable update |

## Common pitfalls

- Assuming rotation rewrites archived ciphertext. Plan rewrap or retain old versions for decryption.
- Raising the minimum decryption version before checking old records. Inventory and test migration first.
- Treating rewrap as an application data migration that needs no storage update. Persist the returned ciphertext safely.
- Rotating a Transit key to fix every compromise scenario. Revoke access and assess exposed data as well.
- Granting runtime applications the rotate capability. Keep key administration separate from routine encrypt and decrypt access.

## Exam focus

- Recognize that rotation advances the current key version.
- Distinguish rotation from rewrapping existing ciphertext.
- Explain how minimum decryption version can affect historical data access.
- Identify the need to verify new encryption and historical decryption after rotation.

## Summary

- Transit rotation creates a new version for future encryption.
- Existing ciphertext remains associated with the version that produced it.
- Rewrap updates ciphertext to a newer version without returning plaintext.
- Decryption version limits can make older records unreadable.
- Test clients, backups, policies, and stored ciphertext before tightening version access.