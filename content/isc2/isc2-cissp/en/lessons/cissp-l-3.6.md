---
id: cissp-l-3.6
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.6]
lang: en
title: "Select and determine cryptographic solutions"
summary: "Symmetric, asymmetric, elliptic curve and quantum-resistant algorithms, hashing, signatures, PKI and the key management lifecycle."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)"
    checked: 2026-11-23
    expect: ["key management"]
  - url: https://csrc.nist.gov/pubs/fips/197/final
    title: "FIPS 197, Advanced Encryption Standard (NIST)"
    checked: 2026-11-23
    expect: ["advanced encryption standard"]
  - url: https://csrc.nist.gov/pubs/fips/203/final
    title: "FIPS 203, Module-Lattice-Based Key-Encapsulation Mechanism Standard (NIST)"
    checked: 2026-11-23
    expect: ["module-lattice"]
  - url: https://csrc.nist.gov/glossary/term/public_key_infrastructure
    title: "Public key infrastructure (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["public key infrastructure"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company is reviewing how it protects customer data. Backups are encrypted with a home-made scheme that XORs data with a repeating password. A mobile app sends API requests with a "signature" that is just an unsalted hash of the message. A new developer asks why the team cannot simply use the same shared secret for everything. The security architect has to select cryptographic building blocks that fit each purpose: confidentiality of stored data, integrity and authenticity of messages, proof of origin and safe exchange of keys. The choice must rely on public, vetted algorithms and sound key lengths, not invention.
:::

## What you need to know

### Goals of cryptography

| Goal | Provided by |
|---|---|
| Confidentiality | Encryption |
| Integrity | Hashes, message authentication codes, digital signatures |
| Authentication of origin | Message authentication codes, digital signatures, certificates |
| Nonrepudiation | Digital signatures with protected private keys |

Cryptography is a tool inside a larger design. Algorithms are public (Kerckhoffs's principle). The secret is the key.

### Symmetric encryption

One shared key encrypts and decrypts. It is fast and suits bulk data.

- **Block ciphers** process fixed-size blocks. AES (FIPS 197) uses 128-bit blocks and keys of 128, 192 or 256 bits. Triple DES is legacy and NIST has retired it for new uses. DES is broken by brute force.
- **Stream ciphers** produce a keystream combined with data, such as ChaCha20.
- **Modes of operation** decide how blocks chain. ECB encrypts identical blocks to identical output and leaks patterns, so it should not be used for general data. CBC chains blocks and needs an unpredictable initialization vector, but offers no integrity. CTR turns a block cipher into a stream cipher. **GCM** is an authenticated mode that gives confidentiality and integrity together, widely used in TLS and storage.
- **Key distribution** is the weakness: how do two parties share the key safely?

### Asymmetric encryption

A key pair has a public key, shared openly, and a private key, kept secret.

| Algorithm family | Based on | Uses |
|---|---|---|
| RSA | Difficulty of factoring large numbers | Encryption of keys, signatures, certificates; keys of 2048 bits or more |
| Diffie-Hellman (DH, ECDH) | Discrete logarithm | Key agreement over an open channel |
| Elliptic curve cryptography (ECC) | Discrete logarithm on elliptic curves | Signatures (ECDSA, EdDSA) and key agreement with shorter keys |
| ElGamal, DSA | Discrete logarithm | Encryption, signatures (DSA now legacy) |

ECC gives similar strength with much smaller keys. NIST SP 800-57 maps strengths: a 128-bit security level corresponds roughly to a 3072-bit RSA key and a 256-bit elliptic curve key.

Asymmetric operations are slow, so real systems use a **hybrid** approach: asymmetric cryptography agrees or wraps a session key, and symmetric encryption protects the data.

### Hash functions

A hash function maps any input to a fixed-length digest. Properties: one-way (preimage resistance), second preimage resistance and collision resistance. SHA-2 (SHA-256, SHA-384, SHA-512) and SHA-3 are current under FIPS 180-4 and FIPS 202. MD5 and SHA-1 have practical collision attacks and must not be used for security purposes such as signatures.

Hashes support integrity checks, password storage (with specialized slow, salted functions such as PBKDF2, bcrypt, scrypt or Argon2, not a plain fast hash), digital signatures and blockchain.

### Message authentication and signatures

- **MAC**: a keyed hash, such as HMAC. Both sides share the key, so a MAC proves integrity and that the sender had the key, but not which of the two parties produced it. No nonrepudiation.
- **Digital signature**: hash the message, then sign the digest with the private key. Anyone with the public key can verify. It gives integrity, authenticity and nonrepudiation.
- **Authenticated encryption (AEAD)** combines encryption and integrity in one operation.

### Randomness and salts

Strong keys and nonces need a cryptographically secure random number generator. Predictable randomness breaks otherwise good algorithms. A **salt** is a random value added before hashing a password so equal passwords hash differently. A **nonce** is a number used once. Reusing a nonce with some modes can leak keys.

### Post-quantum cryptography

A large quantum computer could break RSA and elliptic curve cryptography with Shor's algorithm. NIST published standards for post-quantum algorithms in 2024: FIPS 203 (ML-KEM for key establishment), FIPS 204 (ML-DSA for signatures) and FIPS 205 (SLH-DSA, hash-based signatures). Organizations are planning migration, starting with an inventory of where public key cryptography is used. Symmetric keys of 256 bits and strong hashes remain suitable against known quantum attacks.

### Selecting solutions

Match the algorithm to the need, the data sensitivity and lifetime, legal requirements, performance, interoperability and the key management you can operate. Prefer standard libraries and validated modules (FIPS 140), never custom algorithms.

## How it works in practice

### Fixing the software company's designs

| Weak design | Problem | Replacement |
|---|---|---|
| Backups XORed with a repeating password | Trivial to break, no integrity | AES-256 in an authenticated mode, key generated randomly and held in a key management service |
| API signature as plain hash of message | Anyone can compute it | HMAC-SHA-256 with a per-client secret, or a signature with a client key pair |
| Shared secret for everything | One leak breaks all uses | Separate keys per purpose and per environment, rotated on schedule |
| Passwords hashed with SHA-1 | Fast to crack | Argon2id or bcrypt with unique salts and a tuned cost |
| Keys stored in the application config | Exposed with the code | Keys in an HSM or managed key service, access by identity |

### Using hybrid encryption

```
Sender                                          Receiver
1. Generate random 256-bit session key K
2. Encrypt message with AES-256-GCM using K  ->  ciphertext + tag
3. Encrypt K with receiver public key       ->  wrapped key
4. Send ciphertext, tag, wrapped key
                                                5. Unwrap K with private key
                                                6. Decrypt and verify tag with K
```

If the tag does not verify, the receiver rejects the message. This shows integrity and confidentiality together.

### Choosing between MAC and signature

A mobile app and its own server can share a MAC key, but if many clients must be told apart and a client must not be able to forge another's messages, use signatures or per-client keys. Where legal proof is needed, use signatures with keys protected by hardware.

### A quick strength check

```
Requirement:  protect data for 15 years against well-funded attackers
Symmetric:    AES-256
Asymmetric:   RSA 3072 or ECC P-384 now; plan migration to ML-KEM / ML-DSA
Hash:         SHA-384 or SHA-512
```

The estimate includes the effect of future quantum risk, which matters for data with a long confidentiality life ("harvest now, decrypt later").

:::predict Evidence: the API “signature” is an unsalted hash, and the backup design uses repeating-password XOR. What must the architect replace first?
Replace the unsalted hash with a keyed MAC or digital signature appropriate to the API’s trust model, and replace repeating-password XOR with authenticated encryption. Manage keys, nonces, rotation, and recovery as part of the design. These mechanisms address different goals: request authenticity, plus confidentiality and integrity for backups.
:::

:::warning Common pitfalls
- **Inventing algorithms or modes.** Use vetted standards.
- **ECB mode.** It reveals structure in data.
- **Treating encryption as integrity.** Use authenticated modes or add a MAC.
- **Using fast hashes for passwords.** Use slow, salted password hashing.
- **Reusing nonces or keys across purposes.** It breaks security proofs.
- **Weak randomness.** Predictable keys undo the algorithm.
- **Short keys or retired algorithms.** Follow current NIST guidance.
:::

:::exam-lens Exam focus
- Match goals (confidentiality, integrity, authenticity, nonrepudiation) to symmetric, asymmetric, hash, MAC and signature tools.
- Recognize AES, RSA, ECC, DH and SHA families and their typical use and key sizes.
- Explain hybrid encryption and why it is used.
- Know that MAC lacks nonrepudiation and signatures provide it.
- Identify obsolete choices such as DES, MD5 and SHA-1 and the post-quantum direction.
:::

## Summary

- Symmetric ciphers protect bulk data. Asymmetric ciphers exchange keys and sign.
- Hybrid use combines speed and safe key exchange.
- Hashes give integrity, MACs add a shared key, signatures add nonrepudiation.
- Authenticated modes such as GCM give confidentiality and integrity together.
- Randomness, salts and nonces must be used correctly.
- Plan for post-quantum migration and avoid retired algorithms.
