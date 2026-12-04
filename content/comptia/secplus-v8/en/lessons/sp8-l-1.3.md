---
id: sp8-l-1.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-1.3]
lang: en
title: "\"Cryptographic solutions: PKI, certificates, encryption levels, hashing, salting and signatures\""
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

## Scenario

A medical clinic network is preparing for a privacy audit. The checklist has five open items: laptops carry patient records without disk encryption, the patient portal certificate expires in nine days, a former employee's certificate for the VPN was never revoked, the old portal stored passwords as plain unsalted hashes, and nobody can say where the encryption keys for the backup system are kept. The IT lead has one change window per week and must fix all five before the auditor arrives.

## What you need to know

### Symmetric and asymmetric encryption

- **Symmetric** encryption uses one shared key to encrypt and decrypt. It is fast and suits bulk data. AES is the standard choice. The hard part is sharing the key safely.
- **Asymmetric** encryption uses a key pair. Data encrypted with the public key can only be decrypted with the private key. It is slower, so it is used for key exchange, signatures and small data. RSA and elliptic curve cryptography (ECC) are common.
- **Key exchange** solves the sharing problem. In TLS 1.3, the client and server use Diffie-Hellman (usually elliptic curve) to agree on session keys, then encrypt traffic symmetrically.
- **Key length**: longer keys resist brute force longer. NIST SP 800-57 gives guidance on key sizes, lifetimes and how keys move through their life cycle.

### Levels of encryption

| Level | What it protects | Example |
|---|---|---|
| Full disk | Everything on a lost or stolen device | BitLocker, FileVault |
| Partition or volume | One volume | Encrypted data partition |
| File | Individual files | Encrypted archive of a report |
| Database | Whole database files (transparent) | Transparent data encryption |
| Record or column | Specific fields | Encrypted national ID column |
| Transport | Data moving across the network | TLS, IPsec, VPN |

### Tools that protect keys

- **Trusted Platform Module (TPM)**: a chip on the device that stores keys and checks boot integrity. Disk encryption uses it so the disk opens only on that device in a known state.
- **Hardware security module (HSM)**: a dedicated, tamper-resistant device or cloud service for creating and using high-value keys, such as a CA's signing key.
- **Key management system**: software that creates, rotates, stores and retires keys centrally.
- **Secure enclave**: an isolated area of a processor that protects keys and code from the rest of the system.

### Hashing, salting and key stretching

A **hash** is a one-way, fixed-length fingerprint of data. The same input always gives the same output, and a tiny change gives a very different output. Hashes check integrity. SHA-256 is common. MD5 and SHA-1 are obsolete for security.

For passwords, a plain hash is not enough. Attackers use precomputed tables and fast hardware. OWASP recommends a **salt**, a unique random value per password, stored with the hash, so identical passwords give different hashes and precomputed tables fail. **Key stretching** makes each guess slow by running a deliberately expensive algorithm such as Argon2id, scrypt, bcrypt or PBKDF2.

### Digital signatures and non-repudiation

To sign, the sender hashes the message and encrypts the hash with the **private key**. Anyone with the **public key** can verify it. A valid signature proves integrity and origin, which supports non-repudiation.

### Obfuscation

- **Steganography** hides data inside other data, such as a picture.
- **Tokenization** replaces a sensitive value with a random token. The real value lives in a protected vault. Card payment systems use it.
- **Data masking** shows only part of the value, such as the last four digits.

### Public key infrastructure (PKI)

A **certificate authority (CA)** signs certificates that bind a public key to a name. RFC 5280 defines the X.509 format. A **certificate signing request (CSR)** carries the public key and the requested name to the CA. The **root of trust** is the root CA certificate stored in browsers and operating systems.

- **Self-signed** certificates are signed by their own key. Fine for a lab, not trusted by others.
- **Third-party** certificates come from a public CA.
- **Wildcard** certificates cover one level of subdomains, such as `*.clinic.example`.
- **Key escrow** stores a copy of a key with a trusted party for recovery.

**Revocation** tells clients to stop trusting a certificate before it expires. A **certificate revocation list (CRL)** is a signed list of revoked serial numbers. The **Online Certificate Status Protocol (OCSP)**, defined in RFC 6960, answers "is this certificate still good?" for one certificate. **OCSP stapling** lets the server attach a recent OCSP response so clients do not query the CA themselves.

### Blockchain and open ledgers

A blockchain is a shared, append-only ledger. Each block includes the hash of the previous block, so changing an old entry breaks the chain. It gives integrity without a single trusted keeper.

## How it works in practice

The IT lead handles the five audit items over four weeks.

```text
Week 1  Laptops: enable BitLocker with TPM + PIN via MDM policy.
        Recovery keys escrowed to the directory. Report: 212/215 encrypted.
Week 1  Portal certificate: new key pair + CSR, CN=portal.clinic.example,
        SAN=portal.clinic.example, www.portal.clinic.example
        Issued by public CA, installed, OCSP stapling enabled.
Week 2  VPN certificate of former employee: revoked at internal CA,
        reason=keyCompromise not proven -> reason=cessationOfOperation.
        CRL republished; VPN gateway set to check OCSP.
Week 3  Old portal passwords: on next login, verify old hash, then
        rehash with Argon2id + per-user salt. Force reset after 60 days.
Week 4  Backup keys: moved into the KMS backed by an HSM; rotation yearly.
```

### Checking a certificate

The team checks what the portal presents and whether the chain is valid:

```text
openssl s_client -connect portal.clinic.example:443 -status
  -> Certificate chain: portal -> Issuing CA -> Root CA
  -> OCSP Response Status: successful, Cert Status: good
```

### Why each fix fits

Full disk encryption fits lost laptops, because it protects everything at rest without changing user habits. Revocation fits the former employee, because waiting for expiry leaves a valid credential in the wild. Salting and key stretching fit stored passwords, because they slow offline cracking.

## Common pitfalls

- **Encrypting the disk but leaving the recovery key in a shared file.** Escrow it in a protected system.
- **Assuming expiry is enough.** A compromised or no-longer-needed certificate must be revoked.
- **Hashing passwords with SHA-256 and no salt.** Use a salted, slow password hashing function.
- **Confusing hashing with encryption.** Hashes are one-way. Encryption is reversible with the key.
- **Signing with the public key.** You sign with your private key, others verify with your public key.
- **Letting certificates expire.** Track expiry dates and automate renewal where possible.

## Exam focus

- Choose the right level of encryption for a scenario: full disk, file, database, record or transport.
- Explain where TPM, HSM, KMS and secure enclaves fit.
- Compare hashing, salting, key stretching, signatures, tokenization and masking.
- Describe PKI parts: CA, CSR, root of trust, wildcard, self-signed, and revocation with CRL and OCSP.
- Explain why a blockchain ledger resists tampering.

## Summary

- Symmetric encryption is fast for bulk data. Asymmetric encryption handles key exchange and signatures.
- Pick the encryption level that matches the threat: device loss, file sharing, database theft or network sniffing.
- Keys belong in a TPM, HSM or KMS, not in files.
- Passwords need a unique salt and a slow hashing algorithm.
- Signatures use the private key and prove origin and integrity.
- CRL and OCSP revoke certificates before they expire.
