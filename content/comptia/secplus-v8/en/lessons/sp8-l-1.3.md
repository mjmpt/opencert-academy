---
id: sp8-l-1.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-1.3]
lang: en
title: "Cryptographic solutions: PKI, certificates, encryption levels, hashing, salting and signatures"
summary: "Symmetric and asymmetric encryption, how certificates and revocation work, where to encrypt, and what hashing, salting, signatures and obfuscation each protect."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc5280
    title: "RFC 5280, X.509 Certificate and CRL Profile (IETF)"
    checked: 2026-11-24
    expect: ["Certificate Revocation List"]
  - url: https://www.rfc-editor.org/rfc/rfc6960
    title: "RFC 6960, Online Certificate Status Protocol (IETF)"
    checked: 2026-11-24
    expect: ["Online Certificate Status Protocol"]
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)"
    checked: 2026-11-24
    expect: ["key management"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html
    title: "Password Storage Cheat Sheet (OWASP)"
    checked: 2026-11-24
    expect: ["salt"]
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446, TLS 1.3 (IETF)"
    checked: 2026-11-24
    expect: ["TLS"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Privacy audit reveals five cryptographic gaps
A regional medical clinic is preparing for a privacy compliance audit. The internal checklist flags five open findings: clinicians' laptops store cached patient records without disk encryption, the patient portal TLS certificate expires in nine days, a departed contractor's VPN client certificate was never revoked, a legacy portal stores passwords as plain unsalted SHA-256 hashes, and nobody can document where backup encryption keys are stored. The IT lead gets one change window per week to close all five findings safely.
:::

## Choosing between symmetric, asymmetric, and layered encryption

Cryptography solves different problems depending on whether both parties share a secret key beforehand:

- **Symmetric encryption** uses one shared key for both encryption and decryption. It is very fast and ideal for bulk data at rest and active network sessions. **AES** (typically AES-128 or AES-256) is the standard choice. Its operational challenge is secure key distribution and rotation.
- **Asymmetric encryption** uses a mathematically linked key pair: a public key and a private key. Anything encrypted with the public key can only be decrypted with the corresponding private key. Because asymmetric math is slower, systems reserve it for **key exchange**, **digital signatures**, and small payloads. **RSA** and **elliptic curve cryptography (ECC)** are the dominant families.
- **Key exchange** bridges the two worlds. In **TLS 1.3** (RFC 8446), the client and server perform an ephemeral Diffie-Hellman exchange (commonly ECDHE) to derive short-lived symmetric session keys without ever sending the secret key over the wire. Ephemeral keys also provide **forward secrecy**, meaning a later server private-key leak cannot decrypt previously captured traffic.
- **Key length and life cycle**: longer keys resist brute-force attacks for longer, though ECC achieves equivalent security strength with much shorter keys than RSA. **NIST SP 800-57 Part 1** provides lifecycle guidance for generating, rotating, archiving, and destroying keys.

Match the encryption layer directly to the threat you need to stop:

| Encryption level | Threat addressed | Typical implementation |
|---|---|---|
| Full disk | Lost or stolen laptop or desktop | BitLocker, FileVault, LUKS |
| Partition or volume | Isolating sensitive files on shared media | Encrypted data volume |
| File | Sharing or archiving individual records | Encrypted ZIP, GPG, age |
| Database | Theft of underlying database files or backups | Transparent data encryption (TDE) |
| Record or column | Limiting exposure to DBAs or partial leaks | Encrypted national ID or SSN column |
| Transport | Eavesdropping or tampering in transit | TLS 1.3, IPsec, SSH |

### Hardware and software key protection

Encryption is only as trustworthy as where the keys live. Leaving a decryption key in a plaintext configuration file beside the database defeats the encryption.

- **Trusted Platform Module (TPM)**: a dedicated chip on the motherboard that protects disk-encryption keys and measures boot integrity. If a thief pulls the drive and mounts it in another machine, the TPM refuses to release the key.
- **Hardware security module (HSM)**: a dedicated, tamper-resistant appliance or managed cloud service designed for generating, protecting, and using high-value keys such as a root CA signing key.
- **Key management system (KMS)**: centralized software that handles key creation, automated rotation, access auditing, and retirement across cloud and on-premises workloads.
- **Secure enclave**: an isolated execution region inside a processor that keeps cryptographic keys and sensitive computation separated from the main operating system kernel.

## Integrity, passwords, signatures, and obfuscation

Not every cryptographic tool is meant to hide data reversibly.

A **cryptographic hash** creates a fixed-length, one-way fingerprint of data. The same input always yields the same digest, and flipping a single bit changes the output completely. Use hashes to verify file and download integrity. **SHA-256** and **SHA-3** are current standards; **MD5** and **SHA-1** are broken against collision attacks and should be retired for security verification.

For stored passwords, a fast plain hash like bare SHA-256 fails quickly against modern GPUs and precomputed rainbow tables. OWASP recommends combining two defenses: a **salt** (a unique random value per user stored alongside the hash so identical passwords produce different digests) and **key stretching** (deliberately slow, memory-hard algorithms such as **Argon2id**, **scrypt**, **bcrypt**, or **PBKDF2**).

A **digital signature** proves both integrity and origin. The sender hashes the message and signs the digest using their **private key**. Any recipient holding the sender's **public key** can verify the signature. Because only the sender controls the private key, valid signatures support **non-repudiation**.

Three **obfuscation** techniques reduce sensitive data exposure without relying on full encryption everywhere:

- **Steganography**: hides data inside another medium such as an image or audio file. Security by hiding alone is weak, so it is rarely a primary defense.
- **Tokenization**: swaps a sensitive value (such as a payment card number) for a random, non-sensitive placeholder token. The real value resides inside a tightly controlled vault.
- **Data masking**: hides part of a value in displays or test environments, such as printing only the last four digits of an account number.

## Public key infrastructure (PKI) and revocation

**Public key infrastructure (PKI)** solves the trust problem: how does a browser know a public key genuinely belongs to `portal.clinic.example`? A **certificate authority (CA)** verifies the requester's identity and digitally signs an **X.509 certificate** (RFC 5280) binding the public key to the domain name inside the Subject Alternative Name (SAN) field.

To obtain a certificate, an administrator generates a key pair locally, keeps the private key secret, and sends a **certificate signing request (CSR)** containing the public key and requested names to the CA. Operating systems and browsers maintain a trust store of **root CA** certificates, which serve as the **root of trust**.

Common certificate types include **self-signed** certificates (signed by their own key, acceptable for isolated labs but untrusted by default), **third-party public CA** certificates (trusted globally by browsers), and **wildcard** certificates (covering a single subdomain level such as `*.clinic.example`). When recovery matters, **key escrow** stores encrypted backup copies of decryption keys with a trusted authority.

Revoking a certificate matters whenever a private key leaks or an employee leaves before the certificate expires:

- **Certificate revocation list (CRL)**: a signed list of revoked certificate serial numbers published periodically by the CA (RFC 5280).
- **Online Certificate Status Protocol (OCSP)**: allows clients to query whether one specific certificate serial number is still valid in real time (RFC 6960).
- **OCSP stapling**: shifts the query to the web server, which fetches a fresh signed OCSP response from the CA and attaches it during the TLS handshake, improving privacy and latency.

A **blockchain** (open distributed ledger) applies hashing in a different way: each block embeds the cryptographic hash of the previous block, creating an append-only chain where altering historical entries breaks downstream hashes without needing a single central administrator.

```oca-walkthrough
{
  "id": "sp8-1-3-tls-pki-flow",
  "mode": "flow",
  "title": "TLS 1.3 handshake and PKI certificate validation",
  "caption": "Step through how a browser verifies a server certificate chain, checks revocation via OCSP stapling, and derives symmetric session keys.",
  "trademark": "Illustrative protocol flow based on IETF RFC 8446 (TLS 1.3), RFC 5280 (X.509), and RFC 6960 (OCSP). OpenCert Academy is independent and not affiliated with CompTIA or the IETF.",
  "nodes": [
    { "id": "client", "label": "Browser Client" },
    { "id": "server", "label": "Portal Server" },
    { "id": "ca", "label": "Issuing & Root CA" },
    { "id": "ocsp", "label": "OCSP Responder" }
  ],
  "steps": [
    {
      "label": "1. ClientHello and key share",
      "note": "The browser initiates TLS 1.3 with supported cipher suites and an ephemeral ECDHE public key share.",
      "activeNodes": ["client", "server"],
      "activeEdge": "client->server",
      "badge": "RFC 8446"
    },
    {
      "label": "2. ServerHello and certificate chain",
      "note": "The server returns its key share, X.509 leaf certificate, and intermediate CA certificate. Both sides now derive symmetric traffic keys.",
      "activeNodes": ["server", "client"],
      "activeEdge": "server->client",
      "badge": "ECDHE + X.509"
    },
    {
      "label": "3. Verify signature chain",
      "note": "The browser validates the leaf certificate against the intermediate CA and a trusted Root CA already stored in the OS trust store.",
      "activeNodes": ["client", "ca"],
      "activeEdge": "client->ca",
      "badge": "RFC 5280"
    },
    {
      "label": "4. Check stapled OCSP status",
      "note": "Before trusting the key, the browser checks the server's stapled OCSP response signed by the CA responder to confirm the certificate is not revoked.",
      "activeNodes": ["server", "ocsp"],
      "activeEdge": "server->ocsp",
      "badge": "RFC 6960"
    },
    {
      "label": "5. Encrypted application traffic",
      "note": "With identity and revocation confirmed, patient portal traffic flows using fast symmetric AES-GCM encryption.",
      "activeNodes": ["client", "server"],
      "activeEdge": "client->server",
      "badge": "Symmetric AES"
    }
  ]
}
```

## Closing all five clinic audit findings

The IT lead sequences the remediation across four weekly change windows:

```text
Week 1  Laptops: enable BitLocker with TPM + PIN via MDM.
        Escrow recovery keys in the directory. Result: 212/215 encrypted.
Week 1  Portal certificate: generate new key pair and CSR for
        SAN=portal.clinic.example, www.portal.clinic.example.
        Deploy public CA cert and enable OCSP stapling.
Week 2  Departed contractor VPN cert: revoke on internal CA with
        reason=cessationOfOperation. Republish CRL and enforce OCSP.
Week 3  Legacy portal passwords: verify old hash on next login and
        transparently rehash with Argon2id plus unique per-user salt.
Week 4  Backup keys: migrate into centralized KMS backed by an HSM
        with automated annual key rotation.
```

After updating the patient portal certificate, the team verifies both the trust chain and stapled revocation status from a Linux workstation:

```bash
openssl s_client -connect portal.clinic.example:443 -status
```

:::predict You hash the same password with bare SHA-256 on two different servers. What happens if an attacker dumps both databases?
Both databases store the exact same digest. An attacker immediately spots duplicate passwords across users and cracks both accounts with a single precomputed lookup. Adding a unique random **salt** per user and switching to **Argon2id** ensures identical passwords produce different hashes and forces slow, per-account guessing.
:::

:::warning Common cryptographic mistakes to avoid
Never store disk recovery keys in a shared folder on the same network drive as backups. Never assume waiting for a certificate to expire is safe after a staff departure or key leak; revoke it immediately via CRL or OCSP. Do not confuse hashing (one-way integrity check) with encryption (reversible confidentiality control), and remember that digital signatures use the **private** key to sign and the **public** key to verify.
:::

:::exam-lens What SY0-801 tests on sp8-1.3
Match the encryption level (full disk, file, database, column, transport) directly to the threat described. Distinguish **TPM**, **HSM**, **KMS**, and **secure enclaves**. Know why password storage requires both **salting** and **key stretching**, and be ready to explain how **CSR**, **CA**, **CRL**, **OCSP**, and **OCSP stapling** work together inside PKI.
:::
