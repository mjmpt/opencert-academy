---
id: ccsp-l-1.5
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-1.5]
lang: en
title: "Evaluating cloud service providers: criteria, certifications and assurance"
summary: "How to evaluate a cloud provider before and during a contract: verification against criteria such as ISO/IEC 27001, 27017, 27018 and SOC reports, CSA STAR and the Cloud Controls Matrix, and product certifications such as Common Criteria and FIPS 140."
origin: ai-draft
sources:
  - url: https://www.iso.org/standard/27001
    title: "ISO/IEC 27001 Information security management systems"
    checked: 2026-11-24
    expect: ["27001"]
  - url: https://www.iso.org/standard/27017
    title: "ISO/IEC 27017:2026, Information security controls based on ISO/IEC 27002 for cloud services"
    checked: 2026-11-27
    expect: ["27017"]
  - url: https://cloudsecurityalliance.org/star
    title: "CSA Security, Trust, Assurance and Risk (STAR)"
    checked: 2026-11-24
    expect: ["star"]
  - url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
    title: "CSA Cloud Controls Matrix"
    checked: 2026-11-24
    expect: ["cloud controls matrix"]
  - url: https://csrc.nist.gov/pubs/fips/140-3/final
    title: "FIPS 140-3, Security Requirements for Cryptographic Modules"
    checked: 2026-11-24
    expect: ["cryptographic module"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A pharmaceutical company plans to buy a SaaS platform for clinical trial data and to host analytics on a hyperscaler. Procurement has three SaaS candidates. Each vendor's sales deck says "bank-grade security" and "fully compliant". The cloud security manager must evaluate the providers with evidence: which certifications and reports apply, what they cover, what they do not, and how the company keeps checking after signing.
:::

## What you need to know

### Verification against criteria

Providers should be evaluated against defined criteria, not marketing. Common criteria and evidence:

| Criterion or report | What it shows | Watch for |
|---|---|---|
| ISO/IEC 27001 certification | An information security management system is certified by an accredited body | Scope statement: which services, locations and processes are covered |
| ISO/IEC 27017 | Cloud-specific security controls guidance applied | Usually assessed with 27001 |
| ISO/IEC 27018 | Protection of personal data in public clouds acting as processors | Relevant for privacy |
| SOC 2 Type II report | Controls tested over a period by an auditor | Period, exceptions, complementary user entity controls |
| SOC 1 report | Controls relevant to financial reporting | Needed for financial auditors |
| SOC 3 | Public summary of a SOC 2 | Less detail |
| CSA STAR registry | Self-assessment (level 1) or third-party certification/attestation (level 2) against the Cloud Controls Matrix | Level and date |
| Sector schemes | For example government cloud authorizations, health or payment standards | Applicability to your use |

The **Cloud Controls Matrix (CCM)** is the CSA's control framework for cloud, mapped to other standards; the **CAIQ** questionnaire lets providers answer how they meet it.

### System and product certifications

- **Common Criteria (ISO/IEC 15408)** evaluates products against protection profiles, with evaluation assurance levels.
- **FIPS 140** (now FIPS 140-3) validates cryptographic modules; regulated customers often require FIPS-validated encryption and HSMs.

These certify a product or module, not how a provider operates it.

### Reading assurance reports

- Check the **scope**: services, regions and time period. A certificate for one data center does not cover another.
- Read **exceptions** and management responses in SOC reports.
- Note **complementary user entity controls (CUECs)**: controls the customer must operate for the provider's controls to work.
- Check **subservice organizations** (the provider's own providers) and whether they are carved out or included.
- Confirm reports are **current**; a two-year-old report is weak evidence.

### Continuous evaluation

Evaluation does not end at signing: request updated reports yearly, monitor the provider's incident history and status pages, review changes to subprocessors, include **right to audit** or assessment clauses, and reassess when the provider changes ownership, location or services.

### Weighing evidence

Not all evidence is equal. Third-party audits with testing over time (SOC 2 Type II, ISO/IEC 27001 certification by an accredited body, STAR level 2) carry more weight than self-assessments and questionnaires. Recent evidence is better than old. Evidence that covers exactly the services and regions you will use is better than general statements. When evidence is weak for a critical control, compensate: contractual commitments, your own testing where allowed, additional encryption you control, or a decision to accept the risk explicitly.

### Exit and concentration risk

Evaluation also covers what happens if the provider fails or you must leave. Ask about data export formats, timelines for data return and deletion certificates, financial stability, and dependence on a single provider for many critical services (concentration risk). Regulators in finance increasingly require exit strategies for critical outsourced services; plan them during evaluation, not during a crisis.

## How it works in practice

The manager's evaluation of the three SaaS vendors:

| Evidence | Vendor A | Vendor B | Vendor C |
|---|---|---|---|
| ISO/IEC 27001 (scope includes product) | Yes | Yes, but scope excludes the EU data center | No |
| ISO/IEC 27018 | Yes | No | No |
| SOC 2 Type II, last 12 months | Yes, 2 minor exceptions | Type I only | Self-assessment |
| CSA STAR | Level 2 | Level 1 | None |
| FIPS 140 validated encryption | Yes | Not stated | Not stated |
| Subprocessors disclosed | Yes | Partially | No |

Vendor A goes forward. The manager reads its SOC 2 exceptions (two late access reviews, remediated), lists the CUECs the company must operate (SSO enforcement, access reviews of its own users, export of audit logs), and adds them to the company's control set. For the hyperscaler, the same process uses the provider's compliance portal: ISO certificates with scopes covering the chosen regions, SOC 2 reports, and STAR entries.

The contract includes yearly report delivery, notification of material changes and incidents within agreed times, and a right to assessment.

### Questionnaires and follow-up

Standard questionnaires (such as the CAIQ) save time, but answers need verification: ask for evidence for the controls that matter most to your risk (encryption, access by provider staff, logging, incident response, data location). Record open questions and follow them up before signing; unresolved items become contract clauses or accepted risks with an owner.

:::predict Analysts see a sudden increase in high-severity alerts, but one cloud account stopped sending audit events; what is the first operational concern?

Treat the missing telemetry as a visibility incident and verify the collection path, account scope, timestamps, and permissions before trusting the alert trend. Restore the source or route, preserve available logs, and compare the affected interval with other evidence such as provider audit records and change tickets. Do not interpret fewer or more alerts as a reliable measure while coverage is incomplete. In the bank scenario, the log-source health alert should surface independently from the detection model. Analysts can then triage the confirmed signals, document the gap, and decide whether any response action needs human approval. The operations record should distinguish a confirmed event from an inference, note the time range with missing evidence, and name the person responsible for restoring coverage. That record lets the incident lead communicate uncertainty accurately and prevents a dashboard from being treated as complete proof. The operations record should distinguish a confirmed event from an inference, note the time range with missing evidence, and name the person responsible for restoring coverage. That record lets the incident lead communicate uncertainty accurately and prevents a dashboard from being treated as complete proof.
:::

:::warning Common pitfalls
- **Accepting "compliant" without evidence.** Ask for certificates, reports and scopes.
- **Ignoring report scope.** The service or region you use may be excluded.
- **Skipping exceptions and CUECs.** You miss weaknesses and your own obligations.
- **Confusing product and provider certifications.** FIPS or Common Criteria cover products, not operations.
- **One-time evaluation.** Providers change. Reassess yearly and on changes.
- **No subprocessor review.** Data may flow to parties you never evaluated.

- **Evaluating only the main provider.** The provider's subprocessors handle your data too. Review the list and their assurance.
- **No owner for the provider relationship.** Reports arrive and nobody reads them. Assign an owner who reviews evidence each year.
:::

:::exam-lens Exam focus
- Choose appropriate evidence: ISO/IEC 27001, 27017, 27018, SOC 1, 2 and 3, CSA STAR and CCM.
- Read assurance reports for scope, period, exceptions, CUECs and subservice organizations.
- Distinguish product certifications (Common Criteria, FIPS 140) from provider attestations.
- Plan continuous provider evaluation and contractual assurance rights.
:::

## Summary

- Evaluate providers against criteria with independent evidence.
- ISO certificates show a certified ISMS; SOC 2 Type II shows controls operating over time.
- CSA STAR and the CCM provide cloud-specific assurance.
- Product certifications cover modules and products, not provider operations.
- Read scopes, exceptions and customer obligations, and reassess regularly.
- Weigh evidence by independence, recency and scope, and plan exit and concentration risk during evaluation, not during a crisis.
