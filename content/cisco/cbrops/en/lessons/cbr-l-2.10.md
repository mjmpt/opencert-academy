---
id: cbr-l-2.10
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.10]
lang: en
title: "Certificates, PKI and asymmetric and symmetric encryption"
summary: "How symmetric and asymmetric cryptography differ, how public and private keys are used across the network, how PKI and certificate authorities build trust, how a TLS 1.3 handshake combines them, and what certificates and encryption mean for security monitoring."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/public_key_infrastructure
    title: "Public key infrastructure (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["public key infrastructure"]
  - url: https://csrc.nist.gov/glossary/term/symmetric_key_algorithm
    title: "Symmetric key algorithm (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["symmetric"]
  - url: https://csrc.nist.gov/glossary/term/asymmetric_cryptography
    title: "Asymmetric cryptography (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["asymmetric"]
  - url: https://datatracker.ietf.org/doc/html/rfc8446
    title: "RFC 8446, The Transport Layer Security (TLS) Protocol Version 1.3"
    checked: 2026-11-25
    expect: ["handshake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital's SOC gets two tickets on the same morning. In the first, a developer asks whether he can email the private key of the patient portal's certificate to a contractor "so they can test the load balancer". In the second, the network team reports that the IDS sees almost nothing interesting on the internet link any more, because nearly all traffic is TLS 1.3. The SOC lead decides both tickets are really about the same topic: how keys and certificates work, which parts are public and which must never cross the network, and what encryption does to monitoring.
:::

## What you need to know

### Symmetric cryptography

**Symmetric** algorithms use the **same secret key** to encrypt and decrypt. AES is the standard example. They are fast and suited to bulk data: file encryption, disk encryption, and the data stream inside a TLS or IPsec session. The hard part is **key distribution**: both sides need the same key, and anyone who gets it can read everything. Sending a symmetric key in clear text over the network defeats its purpose.

### Asymmetric cryptography

**Asymmetric** (public key) cryptography uses a **key pair**: a **public key** that can be shared with anyone, and a **private key** that the owner keeps secret. What one key does, only the other can undo.

- **Encryption for confidentiality**: encrypt with the recipient's public key; only their private key can decrypt.
- **Digital signatures for integrity and authenticity**: the owner signs with the private key; anyone verifies with the public key.
- **Key exchange**: algorithms such as Diffie-Hellman (in its elliptic curve form, ECDHE) let two parties agree on a shared secret over an open network without sending it.

Examples: RSA and elliptic curve algorithms (ECDSA, ECDH). Asymmetric operations are much slower than symmetric ones, so protocols use asymmetric cryptography to authenticate and agree on keys, then switch to symmetric encryption for the data.

### Public and private keys crossing the network

| Item | May cross the network? | Why |
|---|---|---|
| Public key, inside a certificate | Yes, routinely | It is meant to be shared; servers send it in every handshake |
| Private key | Never in normal operation | Whoever has it can impersonate the owner and, in older key exchange modes, decrypt recorded traffic |
| Symmetric session key | Not in clear; derived or exchanged securely | It protects the session's data |
| Encrypted data | Yes | Protected by the session key |

The developer's request breaks the most important rule: a private key should never be emailed. If the contractor needs to test, they should get their own test certificate.

### PKI and certificate authorities

A **public key infrastructure (PKI)** is the framework of policies, roles, software and hardware used to issue, manage, distribute, revoke and trust certificates. Key parts:

- **Certificate authority (CA)**: a trusted entity that signs certificates, vouching that a public key belongs to a named subject.
- **Root CA and intermediate CAs**: the root is trusted by operating systems and browsers; intermediates, signed by the root, issue end-entity certificates. This forms a **chain of trust**.
- **Registration authority (RA)**: checks the identity of requesters before the CA issues.
- **Certificate revocation**: certificate revocation lists (CRLs) and OCSP let relying parties check whether a certificate has been revoked, for example after a key is compromised.

A browser trusts a server certificate if it chains to a trusted root, has not expired or been revoked, and the name matches the site.

### How TLS 1.3 combines them

In a TLS 1.3 handshake (RFC 8446):

1. The client sends a ClientHello with supported cipher suites and a key share (ECDHE).
2. The server replies with its key share; both sides compute the same shared secret, then derive symmetric session keys.
3. The server sends its certificate (with its public key) and a signature made with its private key over the handshake, proving it owns that key.
4. The client validates the certificate chain and the signature.
5. Application data then flows encrypted with symmetric keys (for example AES-GCM).

TLS 1.3 encrypts more of the handshake than earlier versions, including the server's certificate, and uses ephemeral key exchange, which gives **forward secrecy**: stealing the server's private key later does not decrypt past recorded sessions.

### Impact on security monitoring

- Encryption hides payloads from network IDS, DLP and file inspection.
- In TLS 1.3, the certificate is encrypted, so passive sensors see less; the server name indication (SNI) is often still visible, along with addresses, timing and sizes.
- Options: TLS inspection at a proxy or NGFW (the device acts as a trusted intermediate CA for managed clients), endpoint telemetry, and metadata analysis.
- Attackers use certificates too: self-signed or newly issued certificates on C2 servers are a useful indicator.

## How it works in practice

The SOC lead answers both tickets.

```text
Ticket SEC-881: request to email portal private key to contractor
  Decision: REJECTED
  Reason  : private key compromise lets anyone impersonate portal.hospital.example
  Instead : issue a separate test certificate for lb-test.hospital.example from the internal CA
  Note    : if the key was already sent, revoke the certificate and reissue with a new key pair

Ticket NET-2290: IDS blind on TLS 1.3 traffic
  Facts   : 91% of outbound web traffic is TLS; 74% TLS 1.3
  Visible : IPs, ports, SNI, JA3/JA4 fingerprints, bytes, timing
  Hidden  : URLs, payloads, server certificate (TLS 1.3)
  Plan    : TLS inspection on the web proxy for managed devices
            (exclude banking and health sites per policy),
            EDR for endpoint visibility, alerts on rare SNI + new domain
```

### Checking a certificate from the command line

```text
$ openssl s_client -connect portal.hospital.example:443 -servername portal.hospital.example < /dev/null
...
Certificate chain
 0 s:CN = portal.hospital.example
   i:C = US, O = Example Trust, CN = Example Trust TLS CA R3
 1 s:C = US, O = Example Trust, CN = Example Trust TLS CA R3
   i:C = US, O = Example Trust, CN = Example Trust Root CA
Protocol  : TLSv1.3
Cipher    : TLS_AES_256_GCM_SHA384
Verify return code: 0 (ok)
```

The chain goes from the portal's certificate through an intermediate to a trusted root, the session uses TLS 1.3 with AES-256-GCM, and verification succeeded.

:::warning Common pitfalls
- **Sharing private keys.** Each system or party should have its own key pair.
- **Mixing up which key does what.** Encrypt with the recipient's public key; sign with your own private key.
- **Using asymmetric encryption for bulk data.** It is slow; protocols use it to exchange symmetric keys.
- **Ignoring revocation.** A compromised key must be revoked, not just replaced.
- **Assuming TLS inspection is free.** It needs managed trust, privacy exceptions and careful key protection on the inspection device.
:::

:::predict Branch users see an expired proxy certificate on the secondary node, while the primary has the renewed certificate and deployment records show the secondary missed the change. Should users bypass the warning to restore access?
No. The warning reflects a real validation failure even though the evidence points to an internal deployment gap. Repair the secondary through the approved change, verify issuer and validity from the affected branch, and confirm service recovery. User bypass would hide the failure and weaken trust checks.
:::

:::exam-lens Exam focus
- Compare symmetric and asymmetric cryptography and their uses.
- Explain which keys may cross the network and which must stay private.
- Describe PKI components: CAs, intermediates, roots, RAs and revocation.
- Describe how TLS uses both types of cryptography and how encryption affects monitoring.
:::

### Evidence review and competing explanations

The incident commander receives three reports about a possible outage: a monitoring alert says the service is unreachable, a user says a certificate warning appeared, and a network dashboard shows normal traffic volume. These observations can coexist. The analyst first checks whether the alert measures availability from the affected user segment or from a central probe. A central probe succeeds, while branch users fail, narrowing the issue to a path or branch-specific trust configuration. The certificate presented at the branch proxy has the expected subject but an expired validity date. That is concrete evidence for a trust failure, but it does not explain every failed request until DNS resolution and proxy reachability are checked. The team compares the proxy certificate with its approved renewal record and confirms that the renewed certificate was installed on the primary node but not the secondary node serving this branch. A malicious interception hypothesis is considered because unexpected certificate changes can be serious. The issuer, deployment logs, and node inventory instead point to a missed update in the managed proxy pair. The corrective action is a controlled certificate deployment followed by verification from the user segment. Do not ask users to bypass warnings. Record the exact endpoint, issuer, dates, and serving node so the fix addresses the affected path and the renewal process.

## Summary

- Symmetric uses one shared key and is fast; asymmetric uses a public and private key pair.
- Public keys travel in certificates; private keys never leave their owner.
- PKI builds trust through CAs and certificate chains, with revocation for compromised keys.
- TLS uses asymmetric cryptography to authenticate and agree keys, then symmetric encryption for data.
- Encryption limits network inspection; use metadata, endpoints and controlled TLS inspection.
