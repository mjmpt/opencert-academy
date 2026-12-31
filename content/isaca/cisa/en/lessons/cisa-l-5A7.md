---
id: cisa-l-5A7
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A7]
title: "Evaluate public key infrastructure governance"
summary: "A customer portal's certificate expires during a renewal handoff, and a separate internal certificate was issued to the wrong service because the requester and approver were the same person."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Public Key Infrastructure"]
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "Recommendation for Key Management: Part 1 General"
    checked: 2026-12-31
    expect: ["public key", "cryptographic keying material"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A customer portal's certificate expires during a renewal handoff. A separate internal certificate was issued to the wrong service because the requester and approver were the same person. Customers see connection failures, and operations staff cannot identify every system affected.
:::

## Understand PKI roles and trust

Public key infrastructure (PKI) supports the lifecycle and use of public key certificates and related cryptographic material. It can help establish identity, protect communications, or support signatures, depending on design and use. A certificate binds a public key to an identity or attributes under defined rules. Trust depends on the issuer, validation process, certificate status, key protection, and relying system behavior.

Map the organization's certificate ecosystem. Identify internal and external certificate authorities, registration processes, certificate inventories, applications, devices, users, and relying parties. Include automated services and supplier-managed certificates. Determine which certificate types support customer services, authentication, code signing, email, device trust, or internal communications.

The portal outage shows why the inventory must connect certificates to service owners and renewal responsibility. A list of serial numbers without system, owner, purpose, and expiration context does not support continuity. The incorrectly issued certificate raises a different question: whether identity validation and approval controls prevented misbinding.

## Review issuance and identity validation

Certificate requests should be authenticated and authorized. Examine how the organization verifies the requester, confirms the subject identity or service, approves the purpose, and limits certificate attributes. Determine whether the issuer follows documented policies and whether an independent party reviews sensitive requests.

Sample issued certificates from request through approval and deployment. Compare the subject, purpose, key usage, validity, and target system with approved requirements. Review denied, reissued, revoked, and exceptional requests. A technically valid certificate can still be inappropriate if it represents the wrong service or grants unintended trust.

Examine enrollment interfaces and automation. Automation can reduce manual error, but its service identities and templates may allow overbroad issuance if misconfigured. Review template changes, enrollment permissions, logs, and safeguards against unauthorized requests. Verify that certificate issuance records are protected and searchable.

## Govern keys, certificates, and revocation

Certificate private keys need protection suited to their use. Identify where keys are generated, stored, accessed, copied, backed up, and destroyed. Review whether hardware or software protections match risk and whether administrators can export key material. Separation of key administration and certificate approval may reduce misuse.

Renewal and expiration processes should have ownership, alerts, escalation, and tested procedures. Determine whether notifications reach both service owners and operations. Inspect how teams handle certificates that are lost, compromised, misissued, or no longer needed. Revocation decisions should be communicated to relying systems in a way that supports timely response.

Evaluate how applications check certificate validity and status. A certificate authority may publish status information, but a client may fail to retrieve or enforce it. Review configurations and evidence for critical relying systems. Consider cached status, unavailable validation services, and the behavior during network disruption. Do not assume revocation is effective simply because a record says “revoked.”

## Test service dependencies and lifecycle

Trace the portal certificate through inventory, owner, authority, renewal workflow, deployment, monitoring, and user connection. Identify dependencies such as name resolution, load balancers, APIs, mobile applications, and external trust stores. Determine whether the certificate's identity matches the endpoints users actually access.

A renewal handoff may fail because an alert is ignored, a key is generated in the wrong system, approval is delayed, or deployment is incomplete. Examine the actual timeline and determine which control failed. Verify certificate configuration after deployment and test the user path. Avoid attributing the incident to one operator when records show a process gap.

Assess lifecycle rules for planned and emergency changes. A certificate may need replacement when an application changes, a key is suspected compromised, or an organization restructures. Check whether stale certificates are removed and whether owners can identify dependent systems before revocation. Removing a certificate without dependency analysis can cause an outage; retaining a compromised key can create security exposure.

| PKI control | Evidence to examine | Audit concern |
| --- | --- | --- |
| Identity validation | Request and approval records | Requester approves own service identity |
| Certificate inventory | Owner, purpose, system, expiration | Dependencies are unknown at renewal time |
| Key protection | Storage, access, backup records | Private key is broadly exportable |
| Status handling | Revocation and validation behavior | Relying system ignores status failure |
| Renewal monitoring | Alerts and escalation records | Expiration notification has no owner |

## Assess assurance and governance

Review policy, certificate practice documentation, operating procedures, supplier agreements, and periodic assurance. Confirm that management understands the trust model and the impact of issuing authority compromise. Evaluate incident response for suspected key compromise and misissuance, including containment, communication, replacement, and post-incident analysis.

Use multiple evidence types. A certificate inventory can establish recorded scope; configuration checks show actual deployment; issuance logs show process activity; and incident records reveal operational weaknesses. Compare these sources to identify missing or stale records. Sample both critical public-facing services and internal use cases with different owners.

For the scenario, the auditor should establish the cause of the expired certificate, determine the reach of the mistaken issuance, and evaluate whether approval controls were designed and operating. A conclusion should distinguish a single error from a broader lifecycle weakness. Recommendations might clarify ownership, separate sensitive approvals, test renewal alerts, and reconcile certificate inventories against deployed services.

## Check service ownership and renewal signals

Certificate monitoring should connect a technical alert to an accountable service owner and an operational action. Sample expiring certificates and trace notification, acknowledgement, renewal request, approval, deployment, and post-deployment check. Confirm that alert thresholds leave enough time for vendor or change processes. A notification sent to a retired mailbox is not an effective control.

For externally managed certificates, examine the division of work between provider and customer. Determine who validates identity, controls the private key, renews the certificate, deploys it, and responds to compromise. Verify that contract contacts and technical escalation routes are current. Test one certificate from inventory against a live service endpoint to detect stale records or undocumented deployments.

## Investigate revocation behavior

Select a revoked or retired certificate and determine how relying systems learned that it should no longer be trusted. Check whether monitoring shows successful status retrieval and whether cached validation affects the result. Also verify that dependent services did not continue accepting the old credential after the organization expected it to be blocked.

:::exam-lens Trace trust from request to relying system
Evaluate identity validation, issuance, key custody, inventory, renewal, revocation, monitoring, and incident response. PKI assurance depends on correct binding and continued management across the certificate lifecycle.
:::
