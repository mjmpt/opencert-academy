---
id: linux-l-3.5
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.5]
lang: en
title: "Cryptographic concepts and tools in Linux"
summary: "Explain hashing, symmetric and asymmetric encryption, certificates, and OpenSSL and GPG operations for administration."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/curl.1.html
    title: "curl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["URL"]
  - url: https://man7.org/linux/man-pages/man5/crypttab.5.html
    title: "crypttab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["crypttab", "encryption"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A compliance ticket asks three crypto questions at once: prove a downloaded firmware image matches the vendor value, encrypt a backup archive for transport on removable media, and explain why the web server certificate chain validates in browsers. The administrator must use sha256sum for integrity, GPG or OpenSSL for encryption and key handling, and inspect a certificate with openssl x509. The ticket notes must separate confidentiality from integrity and authentication, because using a hash where encryption is required, or encryption where a signature is required, would fail the review even though the commands look similar.

## What you need to know

### Core ideas for this ticket


**Hashing and integrity**: A cryptographic hash such as SHA-256 maps data to a fixed size digest, and comparing digests detects alteration or corruption. Hashing is one way, so it proves integrity against a trusted reference value but does not hide content or prove who created the file without a signature. Verify downloads with sha256sum -c against vendor values.

**Symmetric encryption**: Symmetric ciphers such as AES use one shared secret key for encryption and decryption, making them fast for bulk data such as backup archives. The challenge is distributing that one key safely, which is why symmetric encryption is commonly combined with asymmetric key exchange. Use symmetric encryption for volumes and archives.

**Asymmetric encryption and signatures**: Public key systems use a key pair, where public keys encrypt or verify and private keys decrypt or sign. Signatures with the private key prove origin and integrity together, while encryption to a recipients public key protects confidentiality for that recipient. Sign for authenticity, encrypt to a public key for secrecy.

| Goal | Mechanism | Example tool |
|---|---|---|
| Detect tampering | Hash comparison | sha256sum -c |
| Hide archive contents | Symmetric encryption | gpg symmetric or LUKS |
| Prove origin | Digital signature | gpg --sign |
| Validate server identity | Certificate chain | openssl x509 and s_client |

### How the pieces fit together

**Certificates and chains**: X509 certificates bind a public key to an identity with a signature from a certificate authority, forming a chain to a trusted root. openssl x509 inspection shows subject, issuer, validity dates, and fingerprint, and expiry is a frequent cause of validation failures. Inspect issuer and dates with openssl x509.

**OpenSSL operations**: openssl x509 reads certificates, openssl s_client tests a TLS endpoint, and openssl enc handles file encryption with care about its legacy warnings. Command choice depends on the object, so certificate questions belong to x509 and endpoint questions to s_client. Match the openssl subcommand to the object.

**GPG for files and archives**: GnuPG encrypts to recipients keys, signs data, and verifies signatures, with symmetric mode available for passphrase only archives. Key management, trust, and fingerprint checking determine whether a signature is meaningful in a review. Verify fingerprints out of band for important keys.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Hash the firmware and verify it against the vendor file, inspect the server certificate identity and validity, and encrypt the backup archive to the operations public key.

```bash
sha256sum firmware.img
sha256sum -c firmware.img.sha256
openssl x509 -in server.crt -noout -subject -issuer -dates -fingerprint -sha256
gpg --encrypt --recipient ops@example.org backup.tar.gz
```

sha256sum prints the digest of the downloaded image, and checking it with sha256sum -c against the vendor supplied file proves the bytes match what the vendor published, provided that reference file arrived through a trusted channel. The openssl x509 command extracts subject, issuer, validity window, and SHA-256 fingerprint without dumping the whole certificate, which is exactly the evidence needed when a browser reports a validation error. Encrypting the backup to the operations public key with GPG means only the holder of the matching private key can read it during transport, while the host disk encryption still protects the archive at rest. The ticket must keep the three goals named separately: integrity by hash, identity by certificate chain, and confidentiality by encryption. Swapping them is the classic exam trap, for example offering a hash as a confidentiality control or a password encrypted archive as proof of vendor origin. Key fingerprints should be exchanged through a trusted channel before first use, expired certificates checked before blaming clients, and private keys kept out of tickets and scripts. With those distinctions written down, the compliance reviewer can map each command to the property it actually provides.

## Common pitfalls

- **Using a hash for secrecy.** Hashes detect changes but reveal nothing is hidden, content remains readable.
- **Encrypting where a signature is needed.** Confidentiality does not prove who created the data.
- **Ignoring certificate expiry.** Validity dates explain many sudden validation failures.
- **Trusting a key fingerprint from the same untrusted channel.** Verify important fingerprints out of band.
- **Putting private keys in tickets or scripts.** Private key material never leaves its owner boundary.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For cryptographic concepts and tools in linux, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Hashing and integrity: Verify downloads with sha256sum -c against vendor values.
- Symmetric encryption: Use symmetric encryption for volumes and archives.
- Asymmetric encryption and signatures: Sign for authenticity, encrypt to a public key for secrecy.
- Certificates and chains: Inspect issuer and dates with openssl x509.
- OpenSSL operations: Match the openssl subcommand to the object.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
