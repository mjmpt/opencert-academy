---
id: ccsp-l-2.3
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-2.3]
lang: en
title: "Data security technologies: encryption, key management and hashing"
summary: "How to apply encryption and key management to cloud data at rest, in transit and in use, choose key ownership models, use hashing for integrity and non-repudiation, and manage keys, secrets and certificates."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management"
    checked: 2026-11-24
    expect: ["key management"]
  - url: https://csrc.nist.gov/pubs/fips/140-3/final
    title: "FIPS 140-3, Security Requirements for Cryptographic Modules"
    checked: 2026-11-24
    expect: ["cryptographic module"]
  - url: https://csrc.nist.gov/glossary/term/non_repudiation
    title: "Non-repudiation (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["non-repudiation"]
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446, TLS 1.3"
    checked: 2026-11-24
    expect: ["transport layer security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A payments processor is moving its transaction archive (eight years of records) and its live API to a public cloud. Regulators require strong encryption, the company's risk committee wants assurance that provider staff cannot read data, auditors need proof that archived records have not been changed, and engineers keep pasting database passwords into chat channels. The cloud security architect must design the encryption, key, hashing and secrets approach.
:::

## What you need to know

### Encryption at rest, in transit and in use

- **At rest**: storage, databases and backups encrypted, typically with AES-256. Most providers encrypt by default with provider keys; customers add control with customer-managed keys.
- **In transit**: TLS (1.2 or 1.3) for all connections, including between services inside the cloud; IPsec or private links for site connectivity; mutual TLS where both sides must authenticate.
- **In use**: **confidential computing** uses hardware trusted execution environments to keep data encrypted in memory while processed, reducing trust in the provider's administrators and hypervisor.

### Key ownership models

| Model | Who holds keys | Control | Trade-off |
|---|---|---|---|
| Provider-managed | Provider | Lowest customer control | Simplest |
| Customer-managed in provider KMS | Provider infrastructure, customer controls policies | Rotation, revocation, audit | Provider still operates the KMS |
| Customer-supplied / bring your own key (BYOK) | Customer generates and imports keys | Key origin control | Keys still live in provider KMS after import |
| Hold your own key / external key management (HYOK) | Customer's own HSM or key service outside the provider | Strongest separation | Availability depends on external system; added latency |

**HSMs** validated under **FIPS 140** (now FIPS 140-3) protect keys in hardware. Envelope encryption is the usual pattern: data encrypted with data keys, data keys encrypted with a key encryption key in the KMS or HSM.

### Key life cycle

NIST SP 800-57 describes the key life cycle: generate with approved methods, distribute securely, store protected, use only for the intended purpose, rotate on schedule (cryptoperiod), revoke on compromise, archive if needed for decryption of old data, and destroy securely. Apply **separation of duties** (key custodians are not data administrators) and **dual control** for sensitive operations such as key destruction.

### Hashing

A **cryptographic hash** (SHA-256, SHA-3) produces a fixed-size digest; any change to the data changes the digest. Uses:

- **Integrity**: store hashes of archived records and verify them later.
- **Non-repudiation**: combine hashing with **digital signatures** (the sender's private key signs the hash), so the signer cannot credibly deny the record. Plain hashes alone do not provide non-repudiation, because anyone can compute them.
- **Password storage** uses dedicated slow algorithms (bcrypt, scrypt, Argon2, PBKDF2) with salts, not fast hashes.

### Keys, secrets and certificates management

- **Secrets managers** store passwords, API tokens and connection strings with access control, versioning, audit logging and rotation.
- **Certificate management**: automate issuance and renewal, track expiry, protect private keys, and use short lifetimes where possible.
- **No secrets in code, images, tickets or chat.** Scan repositories for leaked secrets and rotate anything found.

### Choosing a key model by risk

Start from the threat you want to address. If the concern is lost disks or provider hardware disposal, provider-managed encryption is enough. If you need to show auditors who can use keys, rotate them on your schedule and revoke access quickly, use customer-managed keys in the provider's KMS with HSM backing. If the concern is compelled access or insider access at the provider, or a regulator requires keys outside the provider, use external key management, accepting that your key service becomes critical for availability. Apply the strongest model only where the data's classification and the threat justify it, because each step up adds cost and operational risk. Document the choice per data category.

## How it works in practice

The architect's design for the payments processor:

1. **Live API data**: database encrypted with customer-managed keys in the provider KMS, HSM-backed; TLS 1.2+ externally, mutual TLS between internal services.
2. **Card data tokenization** (see the obfuscation lesson) so card numbers rarely exist in clear form.
3. **Archive**: records stored in object storage with object lock; each daily batch is hashed with SHA-256, the batch hash is signed with a signing key in an HSM, and the signature and hash are stored in a separate account.
4. **Provider access concern**: the most sensitive dataset uses an external key manager (HYOK) so provider staff cannot decrypt without the company's key service; the risk committee accepts the added latency for that dataset only.
5. **Secrets**: database credentials in the secrets manager, rotated every 30 days automatically; repository scanning blocks commits containing secrets; a chat bot warns when a secret-like string is posted.

Integrity check of an archived batch:

```bash
sha256sum batch-2026-11-23.parquet
# compare with stored digest, then verify the signature over the digest
openssl dgst -sha256 -verify archive-signing-pub.pem \
  -signature batch-2026-11-23.sig batch-2026-11-23.digest
```

Auditors can now verify any archived batch independently.

### Crypto agility

Algorithms weaken over time, and quantum computing threatens some public-key algorithms in the future. Design for **crypto agility**: know where each algorithm is used (a cryptographic inventory), use libraries and services that allow changing algorithms and key sizes, and follow NIST guidance on transitions, including post-quantum algorithms as they are standardized and supported by providers.

:::predict Auditors need proof that archived batches were not changed, while provider access to the most sensitive records is a concern; what design evidence answers both?

Use a controlled integrity process that hashes each batch and signs the digest with a protected signing key, then retain the signature and verification material separately from the archive. For the restricted dataset, select an external key arrangement only if the threat and policy require provider-independent key control, and test the availability dependency it creates. A plain hash can detect a mismatch when compared with a trusted recorded value, but it does not identify who attested to that value. Document key custodians, rotation, recovery, and verification steps so auditors can reproduce the check without gaining data access.
:::

```oca-lab
{
  "id": "ccsp-231-branch",
  "type": "branch",
  "title": "Protect archived evidence",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "An auditor needs evidence that archived batches remain unchanged. What should the architect establish?",
      "choices": [
        {
          "label": "Hash each batch and sign the digest with a protected signing key.",
          "verdict": "best",
          "outcome": "Integrity and signer evidence can be checked later.",
          "explain": "A hash alone does not establish who attested to it.",
          "next": "second"
        },
        {
          "label": "Store only a checksum beside each batch.",
          "verdict": "avoid",
          "outcome": "The checksum can be replaced with the batch.",
          "explain": "The expected digest needs protected, trustworthy provenance."
        }
      ]
    },
    "second": {
      "prompt": "Provider-independent key control is required for one restricted dataset. What is the next design check?",
      "choices": [
        {
          "label": "Test the external key service dependency and recovery process.",
          "verdict": "best",
          "outcome": "The control can be assessed with its availability trade-off.",
          "explain": "External key control makes the customer key service critical."
        },
        {
          "label": "Move every workload to external keys immediately.",
          "verdict": "avoid",
          "outcome": "Availability and operational costs may create unnecessary risk.",
          "explain": "Key models should be selected by data risk and policy."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Relying on default provider encryption when control is required.** Use customer-managed or external keys where policy needs it.
- **Hashes without signatures for non-repudiation.** Anyone can recompute a hash. Sign it.
- **Fast hashes for passwords.** They are cracked quickly. Use salted, slow password hashing.
- **Keys and data administered by the same people.** Separate duties.
- **Secrets in code or chat.** They spread and persist. Use a secrets manager and scanning.
- **No cryptographic inventory.** Algorithm changes become impossible to plan.

- **Rotation that never happens.** Key rotation is planned but not automated, and keys stay in use for years. Automate rotation and monitor key age.
:::

:::exam-lens Exam focus
- Apply encryption at rest, in transit and in use, including confidential computing.
- Choose key ownership models (provider-managed, customer-managed, BYOK, HYOK) and HSMs.
- Manage the key life cycle with separation of duties and dual control.
- Use hashing for integrity and signatures for non-repudiation.
- Manage keys, secrets and certificates securely.
:::

## Summary

- Encrypt everywhere; key control decides who can read data.
- HYOK and HSMs give the strongest separation, with availability trade-offs.
- Keys have a life cycle from generation to destruction.
- Hashes prove integrity; signatures add non-repudiation.
- Secrets and certificates need managed storage, rotation and monitoring.
