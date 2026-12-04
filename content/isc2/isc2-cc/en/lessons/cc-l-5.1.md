---
id: cc-l-5.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.1]
lang: en
title: "\"Data security: classification, encryption, hashing, retention and disposal\""
summary: "How data is protected across its life cycle: classification and labelling, data states, symmetric and asymmetric encryption, hashing and digital signatures, data loss prevention, retention and secure disposal of media."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/encryption
    title: "Encryption (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["encryption"]
  - url: https://csrc.nist.gov/glossary/term/hash_function
    title: "Hash function (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hash function"]
  - url: https://csrc.nist.gov/glossary/term/sanitization
    title: "Sanitization (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["sanitization"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-24
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/glossary/term/data_loss_prevention
    title: "Data loss prevention (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["data loss prevention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A law firm sells 60 old office PCs to a refurbisher. A month later a journalist calls: one of the PCs still held client case files, readable after a simple undelete. In the same quarter, a paralegal emails a spreadsheet of client bank details to a personal address "to work from home", and the firm cannot tell which of its thousands of documents are actually confidential. The managing partner asks the IT security lead for a data security plan from creation to disposal.

## What you need to know

### The data life cycle

Data moves through stages: **create**, **store**, **use**, **share**, **archive** and **destroy**. Controls are needed at each stage. Data also exists in three **states**:

- **At rest**: stored on disks, databases, backups, USB drives.
- **In transit (in motion)**: moving across networks.
- **In use**: being processed in memory by an application or user.

### Classification and labelling

**Data classification** groups data by sensitivity and value so the right controls can be applied. A typical business scheme:

- **Public**: approved for anyone (marketing material).
- **Internal**: for staff, low harm if leaked (internal procedures).
- **Confidential**: significant harm if leaked (client files, contracts).
- **Restricted / highly confidential**: severe harm (bank details, health data, legal privilege).

Government schemes use levels such as Confidential, Secret and Top Secret. **Data owners** decide the classification; **custodians** (often IT) apply the controls. **Labels** (in headers, file metadata or document markings) make the classification visible to people and tools.

### Encryption

**Encryption** transforms readable data (plaintext) into unreadable ciphertext using an algorithm and a key, so only holders of the right key can read it.

- **Symmetric encryption** uses **one shared key** for encryption and decryption. It is fast and used for bulk data. Example: **AES**. The challenge is distributing the key securely.
- **Asymmetric encryption** uses a **key pair**: a **public key** anyone can have and a **private key** the owner keeps secret. Data encrypted with the public key can only be decrypted with the private key. Examples: **RSA**, elliptic curve cryptography. Slower, used for key exchange and digital signatures.
- Real systems combine both. **TLS**, for example, uses asymmetric methods to agree a session key, then symmetric encryption for the data.

Use encryption at rest (full-disk encryption, database encryption) and in transit (TLS, VPN). **Key management** (generation, storage, rotation, revocation) is as important as the algorithm.

### Hashing and digital signatures

- A **hash function** turns input of any size into a fixed-size output (a digest). A tiny change in the input gives a completely different digest, and you cannot reverse a hash to get the input. Hashes support **integrity**: compare the digest before and after to detect changes. Examples: SHA-256, SHA-3. MD5 and SHA-1 are considered weak.
- Passwords should be stored as **salted hashes** using slow, purpose-built algorithms, not encrypted or in plain text.
- A **digital signature** is a hash of a message encrypted with the sender's **private key**. Anyone with the public key can verify that the message is unchanged (integrity) and came from the key owner (authenticity and **non-repudiation**).

### Data loss prevention

**Data loss prevention (DLP)** tools detect and block sensitive data leaving where it should not: emails with card numbers to external addresses, uploads to personal cloud storage, copies to USB drives. DLP uses patterns, classification labels and context. It works best with good classification.

### Retention

A **retention policy** sets how long each type of data is kept, based on laws, regulations, contracts and business need. Keeping data too briefly breaks legal duties; keeping it too long increases risk and storage cost. **Legal hold** suspends deletion for data relevant to litigation.

### Secure disposal

Deleting a file or formatting a drive usually leaves data recoverable. **Media sanitization** makes data unrecoverable. NIST SP 800-88 describes three levels:

- **Clear**: overwrite data with standard read/write commands, protecting against simple recovery tools.
- **Purge**: stronger techniques, such as cryptographic erase or firmware-based secure erase, protecting against laboratory recovery.
- **Destroy**: physical destruction, such as shredding, disintegrating or incinerating, after which the media cannot be reused.

Other methods include **degaussing** magnetic media (not effective on SSDs). Paper records are shredded or pulped. Keep a **certificate of sanitization or destruction** as evidence.

### Key and certificate life cycle

Encryption keys and digital certificates expire, get compromised and must be replaced. A **public key infrastructure (PKI)** issues certificates through a **certificate authority (CA)** and lets them be revoked. Expired certificates cause outages; lost keys can make data unrecoverable.

## How it works in practice

The security lead's plan:

```text
Classification: Public / Internal / Confidential / Restricted
  Client files = Confidential; bank and ID data = Restricted
  Labels applied in the document system; defaults to Confidential
Encryption
  At rest: full-disk encryption on all laptops and PCs (AES)
  In transit: TLS for email between firms; secure client portal
  Keys: escrowed recovery keys in the directory, access restricted
Integrity: signed PDFs for court filings (digital signatures)
DLP: block Restricted data to external email and USB; warn on Confidential
Retention: client matters 10 years after closure; then delete; legal hold
  process owned by the records manager
Disposal: drives purged (cryptographic erase) or shredded by a certified
  vendor; certificate per device recorded in the asset register
```

### Why the old PCs failed

The refurbisher got PCs that were only reformatted. With full-disk encryption and cryptographic erase, the data would have been unreadable even without shredding, because destroying the key makes the ciphertext useless.

### What DLP catches

In the first month, DLP blocks 11 attempts to email Restricted spreadsheets outside the firm. Most were honest mistakes; staff get a prompt explaining the secure portal instead.

## Common pitfalls

- **Thinking delete or format removes data.**
- **Confusing hashing and encryption.** Hashing is one-way for integrity; encryption is reversible with a key.
- **Encrypting passwords** instead of storing salted hashes.
- **Using degaussing on SSDs.**
- **Classifying data but applying no different controls.**

## Exam focus

- Describe classification levels and the roles of owners and custodians.
- Distinguish data at rest, in transit and in use.
- Compare symmetric and asymmetric encryption and know where each is used.
- Explain hashing, salted password storage and digital signatures.
- Describe DLP, retention, and clear, purge and destroy.

## Summary

- Classify data so controls match its sensitivity.
- Symmetric encryption is fast with one key; asymmetric uses a public/private pair.
- Hashes detect changes; signatures add authenticity and non-repudiation.
- DLP stops sensitive data leaving; retention policies set how long to keep it.
- Sanitize media by clearing, purging or destroying, and keep evidence.
