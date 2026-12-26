---
id: sx-l-3.7
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.7]
lang: en
title: "Enterprise PKI architecture, certificate lifecycle, OCSP/CRL revocation, and trust governance"
summary: "Design resilient certificate authority hierarchies, automate lifecycle operations with ACME, operate revocation reliably, and govern cryptographic trust."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc5280
    title: "RFC 5280, Internet X.509 Public Key Infrastructure Certificate and CRL Profile"
    checked: 2026-12-22
    expect: ["certificate"]
  - url: https://www.rfc-editor.org/rfc/rfc6960
    title: "RFC 6960, X.509 Internet Public Key Infrastructure Online Certificate Status Protocol"
    checked: 2026-12-22
    expect: ["Online Certificate Status Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8555
    title: "RFC 8555, Automatic Certificate Management Environment (ACME)"
    checked: 2026-12-22
    expect: ["ACME"]
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt2/r1/final
    title: "NIST SP 800-57 Part 2 Rev. 1, Recommendation for Key Management: Best Practices"
    checked: 2026-12-22
    expect: ["key management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise banking group operates a single online root certificate authority (CA) that directly signs TLS server certificates, VPN user certificates, and internal code-signing binaries. Twice in the past year, expired certificates caused customer-facing API outages, and a recent audit criticized the lack of separation between CA governance and day-to-day operations. You must redesign the organization's PKI into a tiered hierarchy with an offline root, define strict certificate profiles and revocation workflows, and introduce automated certificate lifecycle management.
:::

## What you need to know

### Two-tier and three-tier CA hierarchies

Public key infrastructure (PKI) anchors trust in X.509 certificates binding identities to public keys, as specified in RFC 5280. Putting a single root CA online exposes the entire trust fabric: if that server is compromised, every relying party across the organization must distrust and replace the root certificate simultaneously.

A tiered CA hierarchy isolates risk by separating trust anchors from operational issuance:

- **Offline Root CA**: Stored in a physically secured environment, powered off between scheduled ceremonies, with its private key protected in a FIPS 140-3 HSM. It signs only subordinate (intermediate) CA certificates and its own long-lived Certificate Revocation List (CRL). Because it never connects to corporate networks, remote compromise is prevented.
- **Policy CA (optional third tier)**: In very large regulated organizations, an offline policy CA enforces distinct Certificate Policies (CP) and path-length constraints across regions or business units without touching the root.
- **Issuing (Subordinate) CAs**: Online servers that issue end-entity certificates for specific functions, such as internal TLS servers, user/device authentication, or code signing. Dedicating separate issuing CAs by use case prevents a compromised web-server issuing CA from minting valid code-signing certificates.

Every PKI also relies on two governance documents: the **Certificate Policy (CP)** states what levels of assurance and business purposes the PKI supports, and the **Certification Practice Statement (CPS)** details the operational procedures, physical controls, key ceremonies, and audits the CA uses to fulfill that policy.

### Certificate profiles, extensions, and trust validation

A relying party does not merely verify a signature chain back to a trusted root. Per RFC 5280, proper validation inspects expiration dates, revocation status, naming, and critical extensions:

- **Subject Alternative Name (SAN)**: Mandatory for modern TLS server validation; browsers ignore the legacy Common Name (CN) field for hostname matching.
- **Key Usage (KU) and Extended Key Usage (EKU)**: Restrict what a key is permitted to do (for example, `serverAuth`, `clientAuth`, `codeSigning`, or `keyCertSign`). A certificate valid for `clientAuth` must not be accepted as a TLS server certificate or CA signer.
- **Basic Constraints**: Marks whether a certificate is a CA (`CA:TRUE`) and specifies `pathLenConstraint` to prevent an issuing CA from creating unauthorized sub-CAs beneath itself.
- **Authority Information Access (AIA) and CRL Distribution Points (CDP)**: Publish the HTTP endpoints where clients locate intermediate CA certificates, OCSP responders, and CRL files.
- **Name Constraints**: Useful on cross-certified or partner issuing CAs to restrict issuance strictly to authorized DNS domains or IP ranges (for example, permitting a regional partner CA to sign only `.partner.example`).

Certificate pinning ties a client directly to a specific certificate or public key hash. While pinning can reduce exposure to rogue public CAs, it introduces severe outage risk during emergency rotation unless backup pins and rapid app update channels are engineered. In most modern enterprise designs, short-lived certificates, CAA DNS records (restricting which public CAs may issue for a domain), and Certificate Transparency (CT) monitoring provide safer governance without brittle pinning failures.

### Revocation mechanisms: CRL, OCSP, and OCSP stapling

When a private key is compromised, a device is stolen, or a server is decommissioned before its certificate expires, the CA must publish revocation status promptly:

- **Certificate Revocation List (CRL)**: A periodically published, CA-signed list of revoked serial numbers. CRLs work offline and require no per-connection callbacks, yet they can grow large in high-volume environments and introduce latency between revocation and the client's next refresh window. Delta CRLs shrink downloads by listing only changes since the last base CRL.
- **Online Certificate Status Protocol (OCSP, RFC 6960)**: Lets clients query an OCSP responder in real time for a single certificate's status (`good`, `revoked`, or `unknown`). However, direct client queries add handshake latency, create privacy leakage (the CA sees which sites clients visit), and introduce a hard availability dependency on the responder.
- **OCSP Stapling**: Transfers status retrieval to the web server. The server fetches and caches a signed, time-bounded OCSP response from the CA and attaches ("staples") it directly into the TLS handshake. Clients verify the CA signature offline without contacting the CA responder. Pairing stapling with the `Must-Staple` TLS extension prevents attackers from dropping the stapled response to trigger soft-fail bypasses.
- **Soft-fail versus hard-fail**: Most browsers default to soft-fail if an OCSP responder is unreachable, preserving availability at the expense of potentially accepting a revoked certificate. High-assurance internal mTLS services often configure hard-fail behavior or rely on very short certificate lifetimes (for example, hours to days) so revocation exposure shrinks naturally without fragile real-time checks.

### Automated certificate lifecycle management

Manual spreadsheets and calendar reminders fail reliably at enterprise scale. Short-lived certificates reduce the blast radius of compromised keys and eliminate much of the burden on revocation infrastructure, but they require automation.

**ACME (RFC 8555)** provides a standardized protocol for automated issuance, renewal, and revocation using cryptographic domain validation challenges (`http-01`, `dns-01`, or `tls-alpn-01`). For internal infrastructure, workload identity systems (such as SPIFFE/SPIRE) or internal ACME servers issue certificates with lifetimes measured in hours or days directly to services and containers. Certificate lifecycle management (CLM) platforms maintain a central inventory tracking issuer, owner, SANs, key algorithm, deployment endpoint, and days until expiry, alerting engineers well before renewal thresholds fail.

### Comparison of certificate status and trust mechanisms

| Mechanism | How status is checked | Latency and privacy | Availability risk | Best fit |
|---|---|---|---|---|
| CRL (and delta CRL) | Client downloads signed list of revoked serials | Periodic batch download; hides exact target site | Moderate (cached until `nextUpdate`) | Enterprise AD CS, closed networks, offline validation |
| Direct OCSP query | Client asks CA responder per certificate | Extra handshake RTT; reveals target to CA | High (depends on live responder uptime) | Legacy clients unable to support stapling |
| OCSP stapling | Server caches and attaches signed status in TLS | Zero extra client RTT; preserves user privacy | Low (server retries asynchronously) | Public web servers and modern API gateways |
| Short-lived certs (ACME / SPIFFE) | Automated re-issuance replaces long revocation tail | Fast renewal; minimal CRL/OCSP dependency | Requires resilient automated issuer pipeline | Cloud-native microservices, containers, internal mTLS |
| CAA DNS record | Public CA checks DNS before signing domain | Checked at issuance only; no client impact | Low (standard DNS resolution) | Preventing unauthorized public CA certificate issuance |

## How it works in practice

Administrators auditing a certificate profile and validating a server's chain and OCSP stapling behavior can run standardized OpenSSL inspections during change verification and troubleshooting.

```bash
# 1. Inspect X.509 certificate chain details, SANs, Basic Constraints, and EKU
openssl x509 -in api-server.pem -noout -text | grep -A 3 -E "Issuer:|Validity|Subject Alternative Name|Basic Constraints|Key Usage|Extended Key Usage"

# 2. Verify complete chain trust against the approved enterprise root bundle
openssl verify -CAfile corp-root-ca.pem -untrusted corp-issuing-ca.pem api-server.pem

# 3. Verify live TLS 1.3 handshake and confirm OCSP stapling response is attached
openssl s_client -connect api.corp.example:443 -servername api.corp.example -status -brief </dev/null

# 4. Illustrative DNS CAA record restricting public issuance to one approved CA
# api.corp.example.  IN CAA  0 issue "letsencrypt.org"
# api.corp.example.  IN CAA  0 iodef "mailto:pki-alerts@corp.example"
```

When deploying the new tiered hierarchy, execute the transition in controlled phases:

1. Generate the offline root CA key pair inside a FIPS 140-3 HSM during a witnessed ceremony, sign the CP/CPS baseline, and export only the root public certificate.
2. Distribute the new root certificate to endpoints, container base images, and trust stores before any issuing CA serves production traffic.
3. Bring dedicated issuing CAs online (separate instances for TLS, client/device auth, and code signing) with strict templates, name constraints, and CDP/AIA URLs.
4. Onboard external and internal services onto automated ACME renewal with monitoring alerts triggering at 30 percent remaining lifetime.
5. Rehearse a simulated issuing-CA key compromise drill in staging to verify revocation publishing, rapid re-issuance, and trust-store rollback.

:::predict One online root CA signs TLS, VPN, and code-signing certificates, and expired certificates caused API outages. What architecture change addresses both findings?
Keep a protected offline root and create purpose-separated issuing CAs with strict profiles, then automate renewal and monitor certificate expiry.
:::

```oca-lab
{
  "id": "sx-l-3-7-branch",
  "type": "branch",
  "title": "Restore certificate service resilience",
  "prompt": "Choose a safe administrative action from the supplied evidence.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "An issuing CA certificate expires in 20 days. The inventory shows three services without automated renewal, and the OCSP responder has no tested standby. Which action should the team take first?",
      "choices": [
        {
          "label": "Enroll the services in monitored renewal and test responder failover before changing revocation enforcement.",
          "verdict": "best",
          "next": "verify",
          "outcome": "The team can detect missed renewals and test continuity.",
          "explain": "Issuer expiry and responder failure pose separate risks."
        },
        {
          "label": "Enable hard-fail validation immediately on every client.",
          "verdict": "avoid",
          "outcome": "A responder outage may block every client.",
          "explain": "No alternate response path has been tested."
        }
      ]
    },
    "verify": {
      "prompt": "Renewal and failover tests pass. How should the new profile be introduced?",
      "choices": [
        {
          "label": "Move every service to the new profile in one change window.",
          "verdict": "avoid",
          "outcome": "A profile or chain issue could affect the entire service fleet at once.",
          "explain": "A staged cohort provides operational evidence before broader migration."
        },
        {
          "label": "Stage the purpose-specific issuing CA profile and migrate a small service cohort with expiry and chain checks.",
          "verdict": "best",
          "outcome": "A pilot validates the profile and renewal path before wider migration.",
          "explain": "A staged cohort catches profile or trust-chain issues while limiting impact."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Running a root CA online to simplify certificate issuance. A single compromise forces an organization-wide root replacement; keep the root strictly offline behind HSM quorum controls.
- Issuing multi-purpose certificates combining server authentication, client authentication, and code signing. Enforce minimal Key Usage and EKU extensions per dedicated template.
- Relying on spreadsheets or personal inbox reminders to track expiration dates. Automate discovery and renewal with ACME or CLM tooling and alert on failed renewal attempts before expiration.
- Leaving DNS names out of the SAN extension and expecting legacy Common Name fields to pass modern TLS clients. Populate SANs explicitly on every server certificate.
- Turning on OCSP Must-Staple or hard-fail validation without verifying redundant responder availability and caching behavior. Unplanned responder outages will lock out legitimate clients.
- Publishing unmonitored public domains without CAA records or Certificate Transparency alerting. Proactive monitoring spots unauthorized issuance before impersonation attacks escalate.
:::

:::exam-lens Exam focus
- Design offline root and purpose-separated issuing CA hierarchies, referencing CP and CPS governance documents.
- Interpret X.509 extensions (SAN, Basic Constraints, path length, Key Usage, EKU, Name Constraints, CDP, AIA) during validation and troubleshooting.
- Compare CRL, delta CRL, direct OCSP, OCSP stapling, Must-Staple, and soft-fail versus hard-fail behaviors.
- Explain how ACME automation, short-lived certificates, CAA records, and Certificate Transparency reduce outage and rogue-issuance risks.
- Plan safe decommissioning, revocation, and recovery exercises for compromised issuing CAs.
:::

## Summary

- A tiered PKI isolates the offline root CA inside an HSM while dedicating separate online issuing CAs to specific purposes such as TLS, client auth, and code signing.
- RFC 5280 validation verifies signatures, expiration, revocation, SANs, Basic Constraints, and strict EKU separation.
- OCSP stapling eliminates client-side privacy leaks and lookup latency, while short-lived certificates shrink the exposure window of revocation delays.
- Automated lifecycle tools such as ACME replace brittle spreadsheets and prevent expired-certificate outages.
- Governance documents (CP/CPS), CAA DNS records, CT monitoring, and rehearsed revocation drills keep enterprise trust resilient.
