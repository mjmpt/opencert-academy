---
id: vault-l-7a
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-7a
title: How Vault protects data at rest
summary: Trace the encryption barrier, key hierarchy, and storage boundary when Vault
  writes protected data.
sources:
- url: https://developer.hashicorp.com/vault/docs/internals/architecture
  title: Vault Architecture | HashiCorp Developer
  checked: 2026-12-12
  expect:
  - Vault’s encryption layer
  - encrypting and decrypting Vault data
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal/Unseal | HashiCorp Developer
  checked: 2026-12-12
  expect:
  - Unsealing is the process of obtaining the plaintext root key
  - the unseal key
origin: ai-draft
lang: en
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
A healthcare software company is reviewing a storage snapshot after a routine infrastructure audit. The storage team can read the backend files, so the security lead asks whether a copied disk image exposes the secrets. The Vault administrator must explain the encryption boundary, identify which keys protect which layers, and avoid promising that encryption removes every operational risk.
:::

## What you need to know

### The barrier protects data written to storage

Vault uses a security barrier as its encryption layer. Vault encrypts data before sending it to the configured storage backend and decrypts data as it reads it back. The backend is therefore outside the encryption boundary. An operator who can inspect the backend should see encrypted Vault records rather than ordinary secret values, provided the service is configured and operated as designed.

This protection applies to data Vault stores. It does not mean every value that passes through a Vault client or server is invisible everywhere. A client may hold a retrieved secret in memory. An application can log it. A user with authorized access can request plaintext. Transport protection, endpoint security, access policies, audit devices, and application handling remain separate controls. Explain the boundary precisely: backend access alone is not equivalent to a Vault read request, but control of a running Vault process or its authorized interfaces changes the threat model.

The backend’s role is durability and availability. It persists encrypted records and makes them available to Vault nodes. It does not decide which Vault identity may read a secret, and it does not replace Vault policies. Storage permissions still matter because attackers may delete or corrupt records even when they cannot decrypt them. Protect backups and backend credentials as sensitive infrastructure, and test restore procedures against the server’s key configuration.

### Follow the key hierarchy

Vault’s data encryption key, often called the DEK, performs encryption and decryption for barrier data. The root key protects the data encryption key. The unseal mechanism protects access to the root key. This hierarchy separates bulk data encryption from the mechanism operators use to make the barrier available after startup. Do not treat the unseal key as the key that directly encrypts every secret record.

Initialization establishes the key material and seal configuration for a new Vault. With Shamir sealing, initialization splits key material into shares governed by a threshold. The configured threshold must be met to unseal. With an auto-unseal mechanism, an external key management service helps Vault obtain the key material needed to unseal. These are different arrangements for protecting key access. Both still leave Vault responsible for encrypting stored data behind the barrier.

The term “root key” can be confusing because Vault also has a root token. They are unrelated things with different purposes. The root key is cryptographic material used internally to protect encryption keys. A root token is a highly privileged authentication credential that grants broad API authority. Do not hand out unseal shares as a substitute for an access token, and do not use a root token to describe the encryption hierarchy.

### What a backend copy does and does not reveal

Consider a KV value called `payments/api-key`. An authorized application reads the value through Vault’s API and receives plaintext over its authenticated session. Vault writes its persistent representation through the barrier, so copying the backend storage does not provide the application-facing value by itself. A backend administrator still may damage availability, compare changing storage snapshots, or obtain operational metadata. Encryption at rest is not a guarantee of anonymity or tamper-proof storage.

The storage snapshot is useful for disaster recovery only when it is handled with the matching operational configuration. A snapshot is not a substitute for preserving the seal configuration or maintaining access to an external key management service. A recovered cluster must be able to start and unseal before clients can use its encrypted data. Plan key custody, backup protection, restore testing, and access review as one recovery design.

| Item | Role in the hierarchy | What it means for an operator |
|---|---|---|
| Barrier | Encrypts and decrypts Vault data | Backend records are encrypted at rest |
| Data encryption key | Performs barrier data cryptography | Vault uses it internally for stored data |
| Root key | Protects the data encryption key | Must become available for the barrier to operate |
| Unseal shares or auto-unseal mechanism | Protects the unseal process | Controls how Vault obtains the material needed after startup |
| Root token | Authenticates API requests with broad authority | Must be protected as an access credential, not as encryption key material |

## How it works in practice

During a storage review, the administrator writes a simple data-flow sketch rather than claiming that a snapshot is “safe” without qualification:

```text
Client --authenticated API request--> Vault
Vault --encrypt with barrier--> storage backend
Vault <--encrypted records------- storage backend
Vault --decrypt for authorized request--> Client
```

The administrator then checks the design in this order. First, identify which backend is configured and which team can read or alter it. Second, confirm that clients reach the Vault API over the organization’s approved protected network path. Third, verify that backend credentials and snapshots have restricted access. Fourth, document how the cluster is unsealed after a restart and who can satisfy the required key-control process. Finally, test a restore in a controlled environment and confirm that the recovered service can unseal and read an expected test value through the normal policy path.

For a hypothetical KV record, use a harmless test value such as `rotation-check-2026-12`. Write it through the Vault API, then have the storage administrator inspect only the backend representation using the backend’s approved tools. The administrator should not expect a human-readable secret value in the stored record. The Vault operator separately reads the test value through an identity granted only the required path capabilities. This checks both the storage boundary and the policy boundary. It does not authorize direct inspection of production data or justify sharing backend files.

Keep the evidence distinct. The storage test demonstrates what the backend contains. The policy test demonstrates which authenticated caller can retrieve a value. The restore test demonstrates that key custody and encrypted data remain usable together. A passed storage test does not prove that the audit device records every required operation, and a passed policy test does not prove that offline backups are protected. Each control answers a different question.

### Compare the controls around the barrier

Encryption at rest protects stored records from direct disclosure when the storage layer is separated from the running Vault service. Authentication identifies a caller, and policies authorize requests. TLS protects data on the network path. Audit devices provide a record of Vault requests and responses according to their configuration. Backend access controls restrict who can read, alter, or destroy persisted records. A complete design layers these controls because they address different failure modes.

A common review mistake is to say “the backend is encrypted, therefore the database team cannot affect the secrets.” Confidentiality and integrity are separate. A person able to delete or replace backend data can cause an outage or recovery event even without obtaining plaintext. Use least privilege for backend credentials, restrict administrative access, keep protected backups, and rehearse recovery. Another mistake is to imply that Vault encrypts secrets before a client submits them. Vault protects data within its own storage flow; client-side exposure before the request and application-side exposure after retrieval need their own controls.

### Worked diagnostic: storage is reachable while the barrier remains sealed

After a maintenance restart, the storage team confirms that the backend is reachable and its records are present. Vault's status still reports `sealed: true`, and an application read cannot proceed. The evidence does not establish data loss: storage reachability and cryptographic availability are separate conditions. Confirm the responding cluster identity and seal type, then follow that deployment's authorized startup procedure. For Shamir seal, coordinate the configured custodians and threshold; for auto-unseal, check the configured external seal dependency and its access path. Once Vault reports unsealed, use a harmless least-privilege health request and review application readiness. Avoid restoring a snapshot or reinitializing a cluster simply because a sealed server cannot serve a request. Those actions address different failure modes and may create additional recovery risk.

:::predict Storage health checks pass, but Vault status reports `sealed: true` and ordinary reads fail. What evidence should guide the next step?
Confirm the cluster identity and configured seal method, then check whether the authorized unseal threshold or auto-unseal dependency is ready. Storage reachability alone does not clear the seal barrier. After the status changes, verify a least-privilege client request before calling the service ready.
:::


:::warning Common pitfalls
- **Calling the unseal share the data encryption key.** Shares participate in the unseal arrangement. The barrier’s data encryption key performs data cryptography.
- **Confusing root key and root token.** One belongs to internal key protection, the other authenticates API calls. Keep their inventories and handling procedures separate.
- **Treating a backend copy as harmless.** It may not disclose plaintext directly, but it can reveal operational information or be deleted. Restrict and protect it.
- **Assuming encryption proves policy correctness.** Only authenticated requests evaluated by policies establish caller access. Test the intended identity and path.
- **Ignoring restore dependencies.** Encrypted backups need the correct seal arrangement and usable key services. Test recovery, not just snapshot creation.
- **Claiming all plaintext stays inside Vault.** Clients receive values they request. Prevent application logs, shell history, and process output from becoming a second leak path.
:::

:::exam-lens Exam focus
- Explain that Vault encrypts data before writing it to its storage backend.
- Distinguish the barrier, data encryption key, root key, and unseal mechanism.
- Separate the internal root key from a root token used for API authentication.
- Recognize that encryption at rest does not replace policies, transport protection, audit, or backend access control.
- Connect recovery readiness to both encrypted data and the ability to unseal the recovered service.
:::

## Summary

- Vault’s barrier encrypts and decrypts stored data as it moves between Vault and the backend.
- The backend stores encrypted records but remains important for availability, integrity, and recovery.
- The data encryption key, root key, and unseal mechanism have distinct roles.
- A root token is an authorization credential, not part of the cryptographic key hierarchy.
- Validate encryption, policy access, backend protections, and restore readiness as separate controls.
