---
id: cissp-l-3.6b
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.6]
lang: en
title: "Public key infrastructure, certificates and key management"
summary: "How certificates bind identities to keys, how certificate authorities and trust chains work, and how to manage keys through their whole life cycle."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "SP 800-57 Part 1 Rev. 5, Key Management (NIST)"
    checked: 2026-11-23
    expect: ["key management"]
  - url: https://datatracker.ietf.org/doc/html/rfc5280
    title: "RFC 5280 X.509 Certificate and CRL Profile (IETF)"
    checked: 2026-11-23
    expect: ["certificate", "revocation"]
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
An online retailer's checkout page throws certificate warnings on a Monday morning because a wildcard certificate expired over the weekend. Nobody owned the renewal, the certificate was installed manually on twelve load balancers, and the private key sits in a shared folder that eight engineers can read. A week earlier, a partner asked how the company would revoke a certificate if its private key leaked, and nobody could answer. The security architect is asked to build a certificate and key management practice that prevents outages, limits exposure and survives staff changes.
:::

## What you need to know

### What a certificate does

Public key cryptography needs a way to know that a public key belongs to the party you think it does. A **digital certificate** binds an identity (a name, a domain, a device or an organization) to a public key and is signed by a **certificate authority (CA)**. The usual format is X.509, profiled for the internet in RFC 5280. A certificate contains the subject, the public key, the issuer, validity dates, the key usage, extensions such as subject alternative names, and the CA's signature.

### Public key infrastructure components

| Component | Role |
|---|---|
| Certificate authority (CA) | Issues and signs certificates |
| Root CA | Top of the trust tree, self-signed, kept offline and highly protected |
| Intermediate (issuing) CA | Signs end-entity certificates on behalf of the root so the root stays offline |
| Registration authority (RA) | Verifies identity before the CA issues |
| Certificate repository | Publishes certificates and revocation data |
| Certificate revocation list (CRL) | Signed list of revoked certificates |
| Online Certificate Status Protocol (OCSP) | Real-time query for a certificate's status |
| End entity | Server, user, device or service that holds a certificate |
| Relying party | The party that checks a certificate before trusting it |

A client builds a **chain of trust** from the end certificate through intermediates to a root it already trusts. It checks signatures, validity dates, the name, key usage and revocation status.

### Public and private CAs

Public CAs are trusted by browsers and issue web certificates after validating domain control (and for some types, organization identity). Private (enterprise) CAs issue certificates for internal use: devices, users, VPN, code signing, internal services. Running a private CA means you must protect it as critical infrastructure, publish revocation information and keep policies.

### Certificate types and uses

| Type | Use |
|---|---|
| TLS server certificate | Authenticate a website or service; may be a wildcard or cover several names |
| Client certificate | Authenticate a user or device, for example in mutual TLS or VPN |
| Code signing certificate | Prove software origin and integrity |
| Email certificate (S/MIME) | Sign and encrypt email |
| Device certificate | Identify IoT or managed devices |

### Revocation and validity

Certificates have limited lifetimes to bound the damage of a key leak. When a private key is compromised or an identity changes, the CA revokes the certificate. Clients learn of revocation through CRLs or OCSP. OCSP stapling lets the server deliver a fresh signed status with the handshake. Industry rules have been shortening public TLS certificate lifetimes, so automation (for example the ACME protocol) is now the norm.

### Trust models

- **Hierarchical** (CA tree): the standard on the internet.
- **Web of trust**: users sign each other's keys, as in PGP.
- **Bridge and cross-certification**: link separate hierarchies.
- **Certificate pinning**: an application accepts only expected keys. Powerful, but risky if poorly managed.

### Key management life cycle

NIST SP 800-57 describes key life cycle phases and the factors that set key lifetimes.

1. **Generation**: use approved random generators, in a protected environment.
2. **Distribution and establishment**: secure channels, key wrapping, key agreement.
3. **Storage**: HSMs, key management services, strong access controls, separate from the data they protect.
4. **Use**: one key for one purpose, with restricted access.
5. **Rotation and rekeying**: change keys on a schedule or after events, and re-encrypt or re-wrap as needed.
6. **Backup and escrow**: store protected copies for recovery. Key escrow places copies with a trusted party under defined release rules.
7. **Revocation and suspension**.
8. **Archival**: keep keys needed to decrypt retained data.
9. **Destruction**: remove all copies when no longer needed and record it.

Controls include **split knowledge** (no one knows the whole key), **dual control** (two people must act), separation of duties between key custodians and data administrators, and audit logging of every key operation. A **key hierarchy** uses a master key to protect data encryption keys, so rotating the master does not require re-encrypting all data.

### Cryptoperiod

A cryptoperiod is the time a key is authorized for use. Shorter periods limit exposure and the amount of data under one key. Factors include algorithm strength, data sensitivity, volume of use and ease of rotation.

### Cloud key management

Cloud key management services and customer-managed keys let customers control rotation and revoke provider access. Bring-your-own-key and hold-your-own-key models raise the level of control but add operational duty.

## How it works in practice

### Preventing the next expiry outage

1. **Inventory** every certificate: owner, names, issuer, expiry, location, key storage. Use network discovery and CA logs.
2. **Automate** issuance and renewal with ACME or the CA's API, and deploy through the load balancer's API.
3. **Alert** at 30, 14 and 7 days with a named owner and a fallback owner.
4. **Shorten lifetimes** because automation makes frequent renewal cheap.
5. **Protect keys**: generate on the device or in an HSM, never email or store in shared folders.

An inventory record:

```
Certificate:  *.shop.example.com
Issuer:       Public CA, intermediate "Issuing CA 2"
Valid:        2026-09-01 to 2026-12-01
Owner:        Platform team (primary), Web team (secondary)
Key storage:  Cloud key service, non-exportable
Deployed to:  lb-eu-1 to lb-eu-12 via automation job "cert-sync"
Renewal:      Automatic at day 60; alert if not renewed by day 75
```

### Planning for a key compromise

Write a runbook: revoke the certificate at the CA, issue a new key pair and certificate, deploy, confirm OCSP status shows revoked, search logs for use of the old key, notify partners and record the incident. Practice it once a year.

### Setting up a private CA safely

```
Root CA:          offline, in a safe; HSM; two-person access; used only
                  every few years to sign intermediates
Issuing CAs:      online, in an HSM, issue short-lived certificates
Policy:           documented certificate policy and practice statement
Revocation:       CRL published every 24 h; OCSP responder highly available
Audit:            all signing events logged and reviewed
```

Keeping the root offline means a compromise of an issuing CA can be repaired by revoking it without replacing trust everywhere.

:::predict Evidence: one wildcard certificate expired across twelve load balancers, and eight engineers can read its private key. What should the owner prioritize?
Prioritize replacing the expired certificate and restricting access to its private key. Assign a service owner, inventory all twelve load balancers, deploy and validate the renewed chain, then remove broad engineer read access through a protected key store or service identity. Preserve endpoint and client checks so the owner can verify old credentials are no longer accepted.
:::

:::warning Common pitfalls
- **No owner for renewal.** Expiry outages are management failures.
- **Private keys in shared locations.** Keys must be unreadable to people who do not need them.
- **Ignoring revocation checking.** If clients do not check status, revocation protects nothing.
- **Long lifetimes without rotation.** A leak stays useful for years.
- **Running an unprotected private CA.** Its compromise lets an attacker mint trusted certificates.
- **Forgetting archival keys.** Data kept for years may need old keys to be read.
:::

:::exam-lens Exam focus
- Describe a PKI: root and intermediate CAs, RA, CRL, OCSP, chain of trust.
- Know what a certificate contains and how a client validates it.
- Follow the key life cycle and apply split knowledge, dual control and separation of duties.
- Choose to keep root CAs offline and issue through intermediates.
- Plan revocation and rotation, and explain the role of automation.
:::

## Summary

- Certificates bind identities to public keys through a CA signature.
- Trust flows from root to intermediate to end certificate, checked with validity and revocation data.
- Offline roots, HSMs and strict procedures protect the CA.
- Key management covers generation, storage, use, rotation, archival and destruction.
- Split knowledge, dual control and logging reduce the risk from any single person.
- Automation and inventory prevent expiry outages and speed incident response.
