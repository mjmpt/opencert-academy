---
id: sx-l-3.8
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.8]
lang: en
title: "Applying encryption at rest and in transit, TLS 1.3, and envelope encryption hierarchies"
summary: "Select authenticated symmetric modes, harden TLS 1.3 and mTLS transport channels, and scale storage protection using KMS envelope encryption hierarchies."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/fips/197/final
    title: "FIPS 197, Advanced Encryption Standard (AES)"
    checked: 2026-12-22
    expect: ["advanced encryption standard"]
  - url: https://csrc.nist.gov/pubs/sp/800/38/d/final
    title: "NIST SP 800-38D, Galois/Counter Mode (GCM) and GMAC"
    checked: 2026-12-22
    expect: ["Galois/Counter Mode"]
  - url: https://csrc.nist.gov/pubs/sp/800/111/final
    title: "NIST SP 800-111, Guide to Storage Encryption Technologies"
    checked: 2026-12-22
    expect: ["storage encryption"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/kms-cryptography.html
    title: "AWS KMS cryptographic details"
    checked: 2026-12-22
    expect: ["envelope encryption"]
  - url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
    title: "NIST SP 800-52 Rev. 2, TLS Implementation Guidelines"
    checked: 2026-12-22
    expect: ["TLS"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An e-commerce logistics platform stores shipping manifests, customer invoices, and driver telemetry across object storage, managed relational databases, and distributed Kubernetes microservices. During a recent architecture review, engineers discovered legacy CBC-mode file encryption without integrity checks, internal microservices speaking plaintext HTTP inside the cluster, and a single static AES key stored in application environment variables encrypting 40 TB of object data. You must redesign transport protection, select authenticated encryption modes, and implement a scalable envelope encryption hierarchy.
:::

## What you need to know

### Authenticated encryption and cipher mode selection

Symmetric encryption protects bulk data efficiently, but choosing an unsafe cipher mode undermines confidentiality even when using AES-256 (FIPS 197). Legacy Electronic Codebook (ECB) mode maps identical plaintext blocks to identical ciphertext blocks, leaking structure and patterns visibly. Cipher Block Chaining (CBC) hides patterns better but provides no built-in integrity or authenticity; pairing CBC with unauthenticated padding or sloppy error handling exposes systems to tampering and padding-oracle flaws.

Modern enterprise engineering mandates **Authenticated Encryption with Associated Data (AEAD)** modes, which combine confidentiality and integrity verification in one construction:

- **AES-GCM (NIST SP 800-38D)**: Pairs counter-mode encryption with Galois Hash authentication. Hardware acceleration (`AES-NI`) makes it fast on modern CPUs. **Critical operational rule**: never reuse a nonce/IV with the same AES-GCM key. Nonce reuse catastrophically breaks both confidentiality and authentication tag integrity. Rotate keys well before random 96-bit nonce collision limits or use deterministic counter allocations.
- **ChaCha20-Poly1305**: A modern AEAD alternative that runs efficiently and in constant time on CPUs lacking AES hardware acceleration (such as older mobile or embedded devices).
- **AES-XTS**: Standardized for block-level disk and volume encryption where sectors are encrypted independently without expanding storage size. Note that XTS provides confidentiality without an authentication tag, so combine it with integrity controls or filesystem checks where tamper detection matters.

AEAD also authenticates **Additional Authenticated Data (AAD)**, such as a tenant ID, table name, or encryption context, without encrypting it. During decryption, the caller must supply the exact matching AAD; otherwise decryption fails. Binding ciphertext to its tenant context prevents an attacker from copying an encrypted blob from Tenant A's record into Tenant B's account.

### Hardening encryption in transit with TLS 1.3 and mTLS

Modern transport encryption standardizes on **TLS 1.3** (RFC 8446) while permitting hardened **TLS 1.2** strictly for legacy clients awaiting upgrades (per NIST SP 800-52 Rev. 2). TLS 1.3 removes legacy vulnerabilities by eliminating static RSA key exchange, CBC ciphers, SHA-1, and compression. Every TLS 1.3 key exchange uses ephemeral Diffie-Hellman (ECDHE or hybrid PQC), guaranteeing **Perfect Forward Secrecy (PFS)**: even if a server's long-lived private signing key leaks years later, previously recorded network sessions cannot be decrypted retroactively.

TLS 1.3 also reduces handshake latency to one round trip (1-RTT). Its optional **0-RTT early data** feature resumes connections even faster, yet architects must disable 0-RTT on state-changing HTTP methods (`POST`, `PUT`, `DELETE`) because early data lacks full replay protection on its own.

For east-west service-to-service traffic inside cloud clusters or hybrid links, **mutual TLS (mTLS)** verifies both server and client certificates. Combined with automated workload identities (such as short-lived X.509 certificates), mTLS ensures rogue containers or misrouted traffic cannot invoke internal APIs even inside a segmented network. At Layer 3, **IPsec** (IKEv2 + ESP with AEAD) secures site-to-site VPN tunnels across untrusted WAN links, and at Layer 2, **MACsec** provides line-rate hardware encryption between data-center switches.

### Layered encryption at rest

Encryption at rest addresses distinct threat boundaries depending on which layer performs the cryptography (NIST SP 800-111):

- **Full-disk / volume encryption**: Protects powered-off or physically stolen drives and decommissioned hardware. Once the host boots and mounts the volume, authorized OS processes read decrypted files transparently.
- **Database Transparent Data Encryption (TDE)**: Encrypts underlying database data files, logs, and backup snapshots automatically without application changes. It blocks offline disk theft but does not stop a compromised application account or DBA from running `SELECT *` queries against plaintext tables.
- **Application-level (column/field) encryption**: Encrypts specific high-sensitivity attributes (SSNs, tokens, health notes) inside the application before writing them to the database. Even database administrators and backup operators see only ciphertext, though encrypted columns lose standard range queries and full-text indexing unless paired with specialized techniques.

### Envelope encryption hierarchies

Sending 40 TB of object data across the network to a central HSM or KMS API is slow, expensive, and hits API payload limits (for example, AWS KMS direct encrypt caps payloads at 4 KB). **Envelope encryption** solves both scale and key-rotation bottlenecks through a two-layer (or multi-layer) key hierarchy:

1. A **Data Encryption Key (DEK)** is generated per file, object, or database segment and encrypts the actual bulk data locally at full memory/CPU speed using AES-256-GCM.
2. A **Key Encryption Key (KEK)** residing inside a KMS or FIPS-validated HSM encrypts ("wraps") the plaintext DEK.
3. The application stores the **encrypted data alongside the wrapped DEK** and metadata (key ID, version, AAD context), then immediately wipes the plaintext DEK from memory.

To decrypt, the application sends only the tiny wrapped DEK to KMS/HSM; KMS verifies IAM policy and AAD encryption context, unwraps the DEK, and returns it transiently over TLS. Rotating the KEK becomes operationally lightweight because only the small wrapped DEKs require re-wrapping rather than re-encrypting 40 TB of stored objects.

### Comparison of encryption layers and modes

| Mechanism | Layer / Scope | Primary threat mitigated | Integrity / PFS | What it does NOT stop |
|---|---|---|---|---|
| AES-256-GCM | Object, file, payload AEAD | Disclosure and ciphertext tampering | Built-in AEAD tag | Nonce reuse under the same key |
| TLS 1.3 + mTLS | Layer 4/7 network traffic | Eavesdropping, MITM, rogue internal clients | AEAD + mandatory PFS | Compromised endpoint or application logic |
| IPsec / MACsec | Layer 3 WAN / Layer 2 link | Link tapping across switches or carrier circuits | Integrity check + tunnel auth | Authorized host misuse after decapsulation |
| Volume / TDE encryption | Disk and database files at rest | Physical theft of drives or offline backup leaks | Typically confidentiality only | Privileged live SQL queries or compromised app role |
| Field-level envelope encryption | Specific sensitive columns/fields | Unauthorized DBA, backup, or cross-tenant reads | AEAD + bound AAD context | Application compromise holding decryption rights |

## How it works in practice

The platform team enforces TLS 1.3 hardening in NGINX (disabling 0-RTT early data on APIs and activating OCSP stapling) and configures envelope encryption with bound tenant context metadata.

```nginx
# Hardened TLS 1.3 / 1.2 transport configuration for API ingress
server {
    listen 443 ssl;
    http2 on;
    server_name api.logistics.example;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers off;
    ssl_ciphers ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305;
    ssl_early_data off;

    ssl_stapling on;
    ssl_stapling_verify on;
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
}
```

```json
{
  "envelope_version": "2",
  "algorithm": "AES-256-GCM",
  "kek_id": "arn:aws:kms:us-east-1:111122223333:key/alias/invoice-kek",
  "encryption_context_aad": {
    "tenant_id": "tenant-8492",
    "classification": "restricted-financial",
    "record_type": "invoice_pdf"
  },
  "wrapped_dek_b64": "<kms-ciphertext-blob>",
  "nonce_b64": "<unique-96-bit-random-nonce>",
  "ciphertext_tag_b64": "<aead-ciphertext-and-auth-tag>"
}
```

During envelope encryption rollouts, teams verify three operational safeguards:

1. Generate a fresh unique nonce for every encryption operation under a given DEK and verify random generator health.
2. Require exact `encryption_context_aad` matching on KMS decrypt calls so ciphertext cannot be replayed across customer tenants.
3. Audit TLS termination points end to end (re-encrypting between load balancers and backend pods via mTLS) so unencrypted internal segments never expose sensitive payloads.

:::predict The platform has unauthenticated CBC files, plaintext internal HTTP, and one static key for 40 TB. What change should the team make?
Use an authenticated encryption mode for stored data, mTLS for service links, and envelope encryption with per-data DEKs wrapped by a managed KEK.
:::

```oca-lab
{
  "id": "sx-l-3-8-branch",
  "type": "branch",
  "title": "Replace shared data encryption keys",
  "prompt": "Choose a safe administrative action from the supplied evidence.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A storage review finds one static key in application environment variables and legacy CBC ciphertext without an integrity check. Which action should the team take first?",
      "choices": [
        {
          "label": "Keep the same key and switch files to a new mode in place without validating recovery.",
          "verdict": "avoid",
          "outcome": "The only copy may become unreadable.",
          "explain": "An in-place rewrite leaves no verified fallback if conversion fails."
        },
        {
          "label": "Move key wrapping to the approved KMS and plan authenticated re-encryption with staged verification and rollback.",
          "verdict": "best",
          "next": "verify",
          "outcome": "Key handling moves out of the application environment.",
          "explain": "Managed wrapping limits direct exposure of long-lived keys."
        }
      ]
    },
    "verify": {
      "prompt": "Key management is ready. How should the team validate migration?",
      "choices": [
        {
          "label": "Convert all objects at once and delete the old copies immediately.",
          "verdict": "avoid",
          "outcome": "A conversion fault could leave no verified recovery copy.",
          "explain": "Staged conversion and restore checks protect data availability during migration."
        },
        {
          "label": "Pilot a representative dataset, verify authenticated decrypt and restore behavior, then schedule measured rollout.",
          "verdict": "best",
          "outcome": "The team validates correctness and recovery before expanding conversion.",
          "explain": "A representative pilot provides evidence that data and recovery procedures remain usable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Using ECB mode or unauthenticated CBC mode for new application encryption. Always select AEAD constructions such as AES-256-GCM or ChaCha20-Poly1305.
- Reusing a nonce/IV with the same AES-GCM key. Nonce reuse breaks both confidentiality and integrity tag guarantees.
- Assuming database TDE or volume encryption prevents unauthorized `SELECT` queries by compromised application accounts or DBAs. Add field-level encryption and strict least privilege for high-impact attributes.
- Encrypting large files directly through a KMS API call instead of using envelope encryption. Generate local DEKs and send only the wrapped DEK to KMS.
- Leaving TLS 1.3 `0-RTT` early data enabled for state-changing API endpoints. Early data lacks full replay protection unless explicitly mitigated at the application layer.
- Terminating TLS at an edge load balancer and sending plaintext HTTP across shared internal VPC or cluster subnets. Enforce end-to-end encryption using mTLS between internal services.
:::

:::exam-lens Exam focus
- Select appropriate encryption modes (AES-GCM, ChaCha20-Poly1305, AES-XTS) and explain why ECB and unauthenticated CBC are unsafe.
- Explain TLS 1.3 security improvements (mandatory ephemeral PFS, removal of legacy ciphers, 1-RTT speed, and 0-RTT replay caveats) alongside mTLS, IPsec, and MACsec.
- Distinguish volume encryption, database TDE, and application field-level encryption by the threat boundary each addresses.
- Diagram envelope encryption (DEK encrypting bulk data, KEK inside KMS/HSM wrapping the DEK, AAD binding ciphertext to context).
- Explain why nonce uniqueness and end-to-end TLS termination policies matter operationally.
:::

## Summary

- AEAD modes (AES-256-GCM, ChaCha20-Poly1305) protect both confidentiality and integrity, while requiring strict nonce uniqueness.
- TLS 1.3 mandates Perfect Forward Secrecy and modern ciphers; disable 0-RTT on state-changing requests and enforce mTLS for internal east-west traffic.
- Choose storage encryption layer deliberately: volume encryption and TDE defend offline media, whereas field-level encryption protects sensitive values from privileged live queries.
- Envelope encryption scales effortlessly by encrypting bulk data with local DEKs wrapped by centralized KMS/HSM KEKs and bound with AAD encryption contexts.
- Combine strong cryptography with HSTS, re-encrypted backend links, and verified key rotation procedures.
