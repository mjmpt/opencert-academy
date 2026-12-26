---
id: sscp-l-5.2
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-5.2]
lang: en
title: "Applying cryptography: symmetric, asymmetric, hashing and signatures"
summary: "Symmetric cryptography uses one shared secret and suits bulk data at high speed. Asymmetric cryptography uses key pairs for exchange, signatures and identity. Hashing fingerprints data without secrecy, and password hashing needs slow salted designs. Digital signatures prove origin and integrity together using private keys. Hybrid systems combine asymmetric exchange with symmetric bulk encryption, as TLS does."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/131/a/r2/final
    title: "NIST SP 800-131A Rev. 2, Transitioning Cryptographic Algorithms (NIST)"
    checked: 2026-12-10
    expect: ["Transitioning the Use of Cryptographic Algorithms and Key Lengths"]
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)"
    checked: 2026-12-10
    expect: ["Recommendation for Key Management"]
  - url: https://csrc.nist.gov/pubs/sp/800/38/d/final
    title: "NIST SP 800-38D, Block Cipher Modes, Galois/Counter Mode (NIST)"
    checked: 2026-12-10
    expect: ["Galois/Counter Mode (GCM)"]
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "RFC 8446, TLS 1.3 (IETF)"
    checked: 2026-12-10
    expect: ["Transport Layer Security (TLS) Protocol Version 1.3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A payroll team must protect salary files sent to a bureau, prove that payment instructions were not edited in transit, and store user passwords safely after a database scare. One engineer proposes encrypting everything with the payroll public key, another hashes passwords with a fast checksum function, and a third signs files with a shared secret. The payroll manager needs a method that uses each primitive for the job it actually does. This lesson separates symmetric encryption, asymmetric operations, hashing and signatures with worked file examples.
:::

## What you need to know

### Symmetric encryption for bulk data

Symmetric encryption uses the same secret key to encrypt and decrypt. It is fast and handles large files efficiently, which is why bulk data, disks and network sessions use symmetric ciphers. The burden is key sharing: both sides need the same secret without adversaries learning it, and every additional holder multiplies exposure. Modes matter. Authenticated modes such as Galois Counter Mode, standardised in NIST guidance, provide confidentiality and integrity together, while unaudited home made modes invite tampering. Initialisation values must be unique per encryption under a key, since reuse can leak relationships between plaintexts. Key length and algorithm choice follow current standards, with retired ciphers and short keys excluded by policy. Exam stems about encrypting files, drives or streams at volume point to symmetric methods, and stems about distributing the key point away from symmetric alone toward hybrid exchange. Speed is the symmetric advantage. Sharing and scale are its costs.

### Asymmetric cryptography and key pairs

Asymmetric cryptography uses a mathematically linked key pair: a private key kept secret by its owner and a public key shared freely. Data encrypted with the public key can be opened only with the matching private key, supporting confidential delivery to the key owner. Operations performed with the private key, such as signatures, can be verified by anyone holding the public key, supporting origin proof. Key exchange protocols let two parties derive a shared symmetric secret over open networks without sending that secret itself. Asymmetric operations are slower and sized for small payloads or handshake roles, so bulk data passes to symmetric ciphers after exchange. Private key custody decides security: hardware storage, access control, backup discipline and rotation. Public key authenticity needs certificates or trusted distribution, otherwise attackers substitute their own keys. Exam stems mentioning pairs, public distribution or proving who signed point to asymmetric methods. Encrypting a whole salary file directly with a public key misunderstands the division of labour.

### Hashing and password storage

A cryptographic hash maps input of any size to a fixed length fingerprint that changes completely when one input bit changes. Hashes support integrity checks, file identification and message digests inside signatures. They provide no secrecy: anyone with the candidate input can recompute the hash and compare. That property makes fast hashes right for file integrity and dangerously wrong for password storage, where attackers test billions of guesses against stolen databases. Password storage therefore uses dedicated slow, salted, adaptive functions designed to cost attackers time per guess, with per password salts defeating precomputation. Pepper from a separate secret can add defence in depth where operations support it. Hash reuse across passwords, unsalted storage and security by hiding the algorithm all fail reviews. Exam stems distinguish integrity fingerprints from password vaults by their verbs. Verify a download with a hash. Store a password with a slow salted function. Mixing those jobs is the planted error examiners repeat.

### Signatures and hybrid systems

Digital signatures combine hashing with asymmetric private key operations. The signer hashes the message and transforms the digest with the private key. Verifiers recompute the digest and confirm the transformation with the public key, gaining integrity and origin proof together. Shared secrets cannot provide the same non repudiation, because any holder could have produced a message authentication code. Hybrid systems join the strengths: asymmetric exchange or signatures establish trust and fresh secrets, symmetric encryption carries bulk data, and hashes verify integrity throughout. TLS is the everyday example, negotiating authenticated asymmetric identity, deriving session keys, then protecting application data symmetrically. Email signing, software update verification and document approval workflows reuse the pattern. Exam answers should place each primitive in its hybrid seat. Bulk secrecy to symmetric ciphers, identity and exchange to key pairs, fingerprints to hashes, and origin proof to signatures. Proposals that force one primitive to do every job fail operationally even when the maths sounds plausible.

## How it works in practice

The payroll exchange uses each primitive in its proper seat. The commands below show hashing a file for integrity and encrypting it for the bureau key, in a lab pattern students can verify.

```text
Lab pattern, payroll file handling on Linux
Create an integrity fingerprint for the transfer record:
sha256sum salaries.csv
Encrypt the file for the bureau public key (hybrid tool handles session keys):
gpg --encrypt --recipient bureau@example.org salaries.csv
Verify a received signed payment instruction:
gpg --verify instruction.asc instruction.txt
Record the fingerprint and signature result on the transfer ticket.
Password storage check on a service database, expected properties:
  Each row has a unique salt and a slow password hash value.
  No fast general hash values and no plain text passwords are present.
  Changing the password changes only that row hash and salt.
```

Each command demonstrates a distinct service. The checksum fingerprints the file for integrity without hiding it. Encryption for the bureau public key protects confidentiality through a hybrid tool that derives session keys internally. Signature verification proves origin and integrity together. Password rows add salt and deliberate slowness because offline guessing is the threat model there. For the exam, name the service first, then the primitive, then key handling. Bulk data moves symmetrically, key exchange and signatures use pairs, hashes fingerprint, and passwords get dedicated slow storage. Any proposal collapsing those roles deserves rejection.

### Comparison

| Primitive | Keys involved | Job it performs well |
| --- | --- | --- |
| Symmetric encryption | One shared secret key | Bulk confidentiality and authenticated session data |
| Asymmetric encryption and exchange | Private and public key pair | Deliver secrets to owner and agree session keys |
| Hashing | No secret key for plain digests | Integrity fingerprints for files and messages |
| Password hashing | Unique salt plus slow adaptive function | Resist offline guessing after database theft |
| Digital signatures | Private sign, public verify | Origin proof and integrity for instructions and updates |

Hybrid design is normal, not indecision. Each primitive covers the weakness of the others when keys are generated well and stored separately from data.

:::predict The release team publishes a package and an ordinary checksum in the same folder. The receiving team needs assurance that the package was approved by a named publisher. Is matching the checksum sufficient?
A matching checksum shows agreement with that reference value. Verify a publisher signature using the approved trust source to establish the required association with the publisher.
:::

:::warning Common pitfalls
- Encrypting large files directly with public key operations instead of a hybrid tool.
- Storing passwords with fast unsalted hashes that attackers guess offline quickly.
- Using a shared secret code to prove origin, which every holder could forge.
- Reusing initialisation values or keys across unrelated encryptions.
- Treating a hash fingerprint as secrecy because contents look scrambled.
:::

:::exam-lens Exam focus
- Use symmetric encryption for bulk data with authenticated modes and unique values.
- Use key pairs for exchange, delivery and signatures with protected private keys.
- Fingerprint integrity with hashes and store passwords with slow salted functions.
- Place primitives correctly inside hybrid systems such as TLS and signed email.
- Verify public key authenticity before trusting encryption or signature results.
:::

## Summary

- Symmetric cryptography uses one shared secret and suits bulk data at high speed.
- Asymmetric cryptography uses key pairs for exchange, signatures and identity.
- Hashing fingerprints data without secrecy, and password hashing needs slow salted designs.
- Digital signatures prove origin and integrity together using private keys.
- Hybrid systems combine asymmetric exchange with symmetric bulk encryption, as TLS does.
