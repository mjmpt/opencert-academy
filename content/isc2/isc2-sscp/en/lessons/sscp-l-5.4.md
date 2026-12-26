---
id: sscp-l-5.4
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-5.4]
lang: en
title: "Public key infrastructure: certificates, authorities and trust"
summary: "Public key infrastructure binds identities to public keys through certificates issued by authorities. Trust chains validate from leaf certificate through intermediates to a trusted root. Revocation, expiry and renewal keep certificates accurate over changing organisations. Private key protection and authority operations decide whether the whole system deserves trust. PKI failures usually involve validation errors, compromised keys or unmanaged inventories."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc5280.txt
    title: "RFC 5280, Internet X.509 PKI Certificate Profile (IETF)"
    checked: 2026-12-10
    expect: ["Public Key Infrastructure Certificate"]
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)"
    checked: 2026-12-10
    expect: ["Recommendation for Key Management"]
  - url: https://csrc.nist.gov/projects/cybersecurity-framework
    title: "NIST Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["Cybersecurity Framework"]
  - url: https://www.isc2.org/certifications/sscp
    title: "SSCP certification (ISC2)"
    checked: 2026-12-10
    expect: ["Systems Security Certified Practitioner"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A staff member receives a browser warning that a supplier portal certificate is expired and issued for a different name, clicks through because ordering is urgent, and uploads pricing documents. The supplier says its public website certificate is fine, while the upload portal runs under a different name with its own certificate nobody owns. This lesson explains how certificate authorities, chains, expiry and revocation are supposed to bind names to keys, and how to run that system so warnings mean something again.
:::

## What you need to know

### Certificates and what they bind

A public key certificate is a signed statement binding a subject name or identity to a public key, with validity dates, permitted uses and issuer information. The authority signature lets verifiers trust that binding without meeting the key holder. Browsers and operating systems ship trust stores containing root authorities they accept by default. Servers present a leaf certificate plus intermediates forming a chain to a trusted root, as profiled by standards such as RFC 5280. Name matching matters: a certificate for one host does not authenticate another, which is why the supplier portal warning was meaningful. Extended key usage separates server authentication, client authentication, code signing and email signing purposes. Inspecting a certificate shows issuer, subject, dates and fingerprint, useful evidence during incidents. Exam stems signal PKI problems with expired dates, wrong names, unknown issuers or click through warnings. Each symptom breaks a different link in the binding, so name the broken link before proposing renewal theatre.

### Authorities, registration and issuance

Certificate authorities operate issuance processes that verify the applicant controls the name or identity before signing. Domain validated certificates prove control of a domain through challenges, organisation validated types add legal identity checks, and internal authorities bind employee or device identities inside an enterprise. Registration discipline decides real assurance. Weak domain control checks, help desk shortcuts or stolen validation mailboxes let attackers obtain genuine certificates for victim names. Internal PKI adds enrolment policies for workstations, smart cards and servers, with approval workflows matched to privilege. Authorities also publish the metadata verifiers need: chains, policy identifiers and revocation endpoints. Root operation is heavily guarded because a trusted root compromise poisons every chain beneath it. Exam answers should ask who validated the name, which authority signed, and whether private keys were generated and held by the right party. A certificate is only as trustworthy as the issuance checks behind its signature.

### Validation, expiry, revocation and renewal

Validation walks the chain at connection time. The client checks signatures to a trusted root, confirms the name matches the intended service, verifies dates cover today, checks permitted uses, and consults revocation status where supported. Expiry is a hard stop in well behaved clients, protecting against forgotten keys living forever. Renewal replaces keys and certificates on schedule, with automation for short lived public certificates and planned rotation for internal ones. Revocation handles compromise and organisational change before expiry: authorities publish revocation lists or status responses so verifiers reject replaced keys. Soft fail validation settings undermine revocation when responders cannot reach status services, a known operational tension handled by careful endpoint policy. Inventory discipline ties certificates to owners, systems and expiry alerts. The supplier portal failure was ownership failure before it was cryptography failure. Exam answers should include validation checks, revocation paths and owned renewal calendars, not merely longer validity periods.

### Private keys and PKI operations

The private key counterpart is the crown jewel. Server keys live in protected storage with least privilege access, code signing keys sit in hardware modules under dual control, and user smart card keys never leave their devices. Backup and escrow rules balance recovery against theft, with documented ceremonies for root operations. Compromise response revokes affected certificates, rotates keys, reviews issuance logs for fraudulent certificates and notifies relying parties through authority channels. Monitoring watches expiry horizons across public and internal inventories, including forgotten subdomains and partner integrations. Certificate transparency logs for public web certificates add detection for misissued names. PKI operations also need disaster thinking, since authority outage can block enrolment while existing certificates keep working until expiry. Exam stems about stolen signing keys test revocation speed and issuance audit scope. The defensible answer contains the key, revokes promptly, hunts misissuance, and fixes the custody or validation weakness that allowed misuse.

## How it works in practice

The supplier portal gets a certificate inventory entry with owner and validation test. The extract below shows inspection steps using a standard tool.

```text
Certificate inspection pattern, supplier portal
View the certificate presented by the portal:
openssl x509 -in portal_cert.pem -noout -subject -issuer -dates -fingerprint -sha256
Checks recorded on the ticket:
  Subject name matches portal host name exactly
  Issuer chain reaches a trusted root through the intermediate presented
  Validity dates cover today, renewal owner and alert date recorded
  Revocation endpoint reachable from user networks, validation test passed
Private key custody: key file restricted to the portal service account, backup encrypted
Inventory entry created with owner, system, expiry month and renewal procedure
```

Inspection turns a warning into four checkable links: name, chain, dates and revocation. Ownership and renewal calendar prevent the next silent expiry, while key custody protects the counterpart the certificate vouches for. Notice the test was recorded rather than assumed from browser behaviour alone. For the exam, walk validation in order from leaf name through chain, dates, uses and revocation, then ask who owns renewal and where private keys live. PKI trust is a maintained inventory and issuance discipline with signatures attached, not a padlock icon.

### Comparison

| Validation check | Failure symptom | Operational fix |
| --- | --- | --- |
| Name matching | Certificate issued for a different host | Reissue for the correct portal name and test from users |
| Chain trust | Unknown issuer or missing intermediate | Present complete chain to a trusted root |
| Validity dates | Expired or not yet valid warning | Owned renewal calendar with expiry alerts |
| Permitted uses | Signing certificate offered for server authentication | Issue certificates scoped to their intended uses |
| Revocation status | Compromised key still validates | Prompt revocation through authority channels and monitoring |

Validate name, chain, dates, uses and revocation in that order for every warning. Renewal ownership and key custody keep the binding true over time.

:::predict A renewed certificate is valid for another year. Clients still reject the service because its new public hostname is absent from the certificate. Which part of the rollout needs correction?
Obtain and deploy the approved certificate covering the hostname clients actually use. Verify the served identity and chain from a client after the change. Extending the validity period cannot correct a name mismatch.
:::

```oca-lab
{
  "id": "sscp-5.4-review",
  "type": "branch",
  "title": "Verify a certificate rollout",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Internal tests pass, but external users see the previous certificate. Which inventory entry matters first?",
      "choices": [
        {
          "label": "Identify where external TLS sessions terminate and inspect the certificate presented there.",
          "verdict": "best",
          "outcome": "The external path is tested directly.",
          "explain": "The public endpoint may terminate sessions before they reach the application server.",
          "next": "second"
        },
        {
          "label": "Renew the internal application certificate again.",
          "verdict": "avoid",
          "outcome": "The external certificate may remain unchanged.",
          "explain": "Internal success does not identify the public termination point."
        }
      ]
    },
    "second": {
      "prompt": "Two public listeners present different certificate versions. What should the change owner verify?",
      "choices": [
        {
          "label": "Close when one request shows the renewed certificate.",
          "verdict": "avoid",
          "outcome": "Some clients may still see the previous version.",
          "explain": "The second listener remains outside the verification sample."
        },
        {
          "label": "Check the approved binding on both listeners and retest each client path.",
          "verdict": "best",
          "outcome": "The rollout covers both entry points.",
          "explain": "A single successful request can reach only the updated listener."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Clicking through expired or wrong name warnings because ordering feels urgent.
- Presenting a leaf certificate without the intermediate chain users need.
- Letting certificates expire unowned because the inventory misses subdomains and portals.
- Storing private keys readable by broad service accounts or beside public web roots.
- Delaying revocation after key compromise while fraudulent certificates stay valid.
:::

:::exam-lens Exam focus
- Explain certificates as signed bindings between names, public keys and permitted uses.
- Validate chains to trusted roots with name, date, use and revocation checks.
- Govern issuance verification by certificate type and privilege level.
- Protect private keys with custody, rotation and compromise revocation procedures.
- Inventory certificates with owners, expiry alerts and renewal automation.
:::

## Summary

- Public key infrastructure binds identities to public keys through certificates issued by authorities.
- Trust chains validate from leaf certificate through intermediates to a trusted root.
- Revocation, expiry and renewal keep certificates accurate over changing organisations.
- Private key protection and authority operations decide whether the whole system deserves trust.
- PKI failures usually involve validation errors, compromised keys or unmanaged inventories.
