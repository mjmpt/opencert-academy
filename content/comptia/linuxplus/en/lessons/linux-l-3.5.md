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
  - url: https://docs.openssl.org/3.5/man1/openssl-x509/
    title: "OpenSSL 3.5 x509 certificate inspection"
    checked: 2026-12-23
    expect:
      - "expires within the next arg seconds"
  - url: https://manpages.ubuntu.com/manpages/noble/man1/gpg.1.html
    title: "Ubuntu 24.04 LTS GnuPG verification manual"
    checked: 2026-12-23
    expect:
      - "detached signature"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Verify firmware and keep a transported backup private
A compliance ticket asks three crypto questions at once: prove a downloaded firmware image matches the vendor value, encrypt a backup archive for transport on removable media, and explain why the web server certificate chain validates in browsers. The administrator must use sha256sum for integrity, GPG or OpenSSL for encryption and key handling, and inspect a certificate with openssl x509. The ticket notes must separate confidentiality from integrity and authentication, because using a hash where encryption is required, or encryption where a signature is required, would fail the review even though the commands look similar.
:::

## Checksums, certificates and encryption goals

### Integrity, identity and confidentiality

**Hashing and integrity**: A cryptographic hash such as SHA-256 maps data to a fixed size digest, and comparing digests detects alteration or corruption. Hashing is one way, so it proves integrity against a trusted reference value but does not hide content or prove who created the file without a signature. Verify downloads with sha256sum -c against vendor values.

**Symmetric encryption**: Symmetric ciphers such as AES use one shared secret key for encryption and decryption, making them fast for bulk data such as backup archives. The challenge is distributing that one key safely, which is why symmetric encryption is commonly combined with asymmetric key exchange. Use symmetric encryption for volumes and archives.

**Asymmetric encryption and signatures**: Public key systems use a key pair, where public keys encrypt or verify and private keys decrypt or sign. Signatures with the private key prove origin and integrity together, while encryption to a recipients public key protects confidentiality for that recipient. Sign for authenticity, encrypt to a public key for secrecy.

| Goal | Mechanism | Example tool |
|---|---|---|
| Detect tampering | Hash comparison | sha256sum -c |
| Hide archive contents | Symmetric encryption | gpg symmetric or LUKS |
| Prove origin | Digital signature | gpg --sign |
| Validate server identity | Certificate chain | openssl x509 and s_client |

### Certificate chains and storage encryption

**Certificates and chains**: X509 certificates bind a public key to an identity with a signature from a certificate authority, forming a chain to a trusted root. openssl x509 inspection shows subject, issuer, validity dates, and fingerprint, and expiry is a frequent cause of validation failures. Inspect issuer and dates with openssl x509.

**OpenSSL operations**: openssl x509 reads certificates, openssl s_client tests a TLS endpoint, and openssl enc handles file encryption with care about its legacy warnings. Command choice depends on the object, so certificate questions belong to x509 and endpoint questions to s_client. Match the openssl subcommand to the object.

**GPG for files and archives**: GnuPG encrypts to recipients keys, signs data, and verifies signatures, with symmetric mode available for passphrase only archives. Key management, trust, and fingerprint checking determine whether a signature is meaningful in a review. Verify fingerprints out of band for important keys.

## Validate the input and rehearse authorized recovery

Hash the firmware and verify it against the vendor file, inspect the server certificate identity and validity, and encrypt the backup archive to the operations public key.

```bash
sha256sum firmware.img
sha256sum -c firmware.img.sha256
openssl x509 -in server.crt -noout -subject -issuer -dates -fingerprint -sha256
gpg --encrypt --recipient ops@example.org backup.tar.gz
```

sha256sum prints the digest of the downloaded image, and checking it with sha256sum -c against the vendor supplied file proves the bytes match what the vendor published, provided that reference file arrived through a trusted channel. The openssl x509 command extracts subject, issuer, validity window, and SHA-256 fingerprint without dumping the whole certificate, which is exactly the evidence needed when a browser reports a validation error. Encrypting the backup to the approved operations public key with GPG protects it during transport for recovery by holders of authorized decryption credentials, while the configured host disk encryption addresses the separate storage policy. The ticket must keep the three goals named separately: integrity by hash, identity by certificate chain, and confidentiality by encryption. Swapping them is the classic exam trap, for example offering a hash as a confidentiality control or a password encrypted archive as proof of vendor origin. Key fingerprints should be exchanged through a trusted channel before first use, expired certificates checked before blaming clients, and private keys kept out of tickets and scripts. With those distinctions written down, the compliance reviewer can map each command to the property it actually provides.

### Distinguish a checksum from a trusted signature

A digest check can verify that the downloaded bytes match a known expected digest. Get that reference through the vendor's trusted distribution process and record the precise firmware model, version and published manifest reference. If the vendor publishes a detached signature, GnuPG documents verifying a detached signature against the separately named data file. Follow the vendor's trusted signing-key enrollment procedure before relying on the result.

```console
$ gpg --verify firmware.img.sig firmware.img
```

The filenames above describe a local teaching example. Do not assume a vendor calls its signature file by that name. Verify the GnuPG return status and compare the signing identity with the approved fingerprint or managed trust configuration. If only a checksum is available, retain the integrity result and make clear what channel supplied the expected checksum. A matching digest does not tell you whether the image is for the right hardware model.

For the certificate part of the ticket, certificate fields are useful before deployment but do not perform path validation. OpenSSL 3.5's `x509 -checkend` can test whether the local certificate expires within a specified number of seconds. The command below uses seven days. Use a separate trust and hostname validation when the claim concerns browser authentication.

```console
$ openssl x509 -in server.crt -noout -checkend 604800
```

For the encrypted backup, obtain the approved recipient certificate or key through the documented process, then run one authorized restore to a protected scratch directory. Record the recipient identifier and the restore outcome without exposing private keys or decrypted contents. Check recovery ownership and retention before removing an older backup. The fact that a file is encrypted is separate from knowing that the team's recovery procedure can restore it later.

## Wrong trust roots and missing recovery credentials

- **Using a hash for secrecy.** Hashes detect changes but reveal nothing is hidden, content remains readable.
- **Encrypting where a signature is needed.** Confidentiality does not prove who created the data.
- **Ignoring certificate expiry.** Validity dates explain many sudden validation failures.
- **Trusting a key fingerprint from the same untrusted channel.** Verify important fingerprints out of band.
- **Putting private keys in tickets or scripts.** Private key material never leaves its owner boundary.

:::exam-lens Associate each tool with an assurance claim
Choose checksum verification, signing-key validation and encryption for their separate assurance claims. Test restoration and validate server certificates with the intended trust.
:::

## Record integrity, identity and recovery checks

- Hashing and integrity: Verify downloads with sha256sum -c against vendor values.
- Symmetric encryption: Use symmetric encryption for volumes and archives.
- Asymmetric encryption and signatures: Sign for authenticity, encrypt to a public key for secrecy.
- Certificates and chains: Inspect issuer and dates with openssl x509.
- OpenSSL operations: Match the openssl subcommand to the object.
