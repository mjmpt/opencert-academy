---
id: ccsp-l-6.5
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-6.5]
lang: en
title: "Outsourcing and cloud contract design"
summary: "How to design cloud contracts and manage vendors: business requirements in SLAs, MSAs and SOWs, vendor assessment, lock-in and viability, escrow, contract clauses for right to audit, metrics, termination, data ownership and security, and supply-chain management with ISO/IEC 27036."
origin: ai-draft
sources:
  - url: https://www.iso.org/standard/82905.html
    title: "ISO/IEC 27036 Supplier relationships"
    checked: 2026-11-24
    expect: ["27036"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "NIST SP 800-161 Rev. 1"
    checked: 2026-11-24
    expect: ["supply chain"]
  - url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
    title: "CSA Cloud Controls Matrix"
    checked: 2026-11-24
    expect: ["cloud controls matrix"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A mid-sized bank is about to sign a five-year contract with a SaaS provider for loan origination. The provider's standard terms offer 99.5 percent availability "excluding maintenance", no audit rights, data return "on request" without a format, and liability capped at one month of fees. The procurement lead asks the cloud security manager which terms the bank must negotiate, how to assess the vendor, and how to avoid being locked in.
:::

## What you need to know

### Contract documents

- **Master service agreement (MSA)**: the overall legal terms governing the relationship (liability, confidentiality, governing law, data protection).
- **Statement of work (SOW)**: specific services, deliverables, timelines and prices for a project or service.
- **Service-level agreement (SLA)**: measurable service commitments (availability, support response times, recovery targets, security incident notification) with remedies such as service credits.
- **Data processing agreement**: privacy obligations when the vendor processes personal data.

### Vendor management

- **Vendor assessment**: security posture (certifications, reports, questionnaires), financial health, location, subprocessors, incident history, references.
- **Lock-in risk**: proprietary formats, unique features, high switching costs; mitigated with exit plans and portable data formats.
- **Vendor viability**: risk of failure or acquisition; monitor financial signals.
- **Escrow**: source code or data held by a neutral third party and released if the vendor fails, useful for critical software from smaller vendors.

### Key contract clauses

| Clause | What to secure |
|---|---|
| Right to audit and assurance | Access to SOC reports, ISO certificates, security questionnaires, and audit or assessment rights for regulators and the customer |
| Metrics and definitions | Clear definitions of availability, how it is measured, maintenance windows, response times |
| Termination | Termination for cause and convenience, transition assistance, notice periods |
| Data ownership and access | Customer owns its data; access to data at any time; export in agreed formats |
| Data return and deletion | Return within a set time after termination, then certified deletion |
| Security requirements | Encryption, access control, vulnerability management, incident notification timelines, subprocessors approval |
| Compliance | Adherence to applicable laws and standards; support for customer's regulatory obligations |
| Litigation and legal requests | Handling of government and legal requests, cooperation in eDiscovery |
| Cyber risk insurance | Vendor insurance coverage levels |
| Liability and indemnity | Caps that reflect data breach risk |

### Supply-chain management

**ISO/IEC 27036** provides guidance on information security in supplier relationships, including cloud services: defining requirements, selecting suppliers, agreements, managing the relationship and ending it. NIST SP 800-161 covers supply chain risk management practices. Fourth parties (the vendor's suppliers) should be disclosed and covered.

### Ongoing management

Contracts need follow-up: review SLA reports, collect assurance evidence yearly, hold service reviews, track incidents and issues, reassess risk on changes, and keep the exit plan current.

### Contract review checklist

Before signing, walk through a standard checklist with procurement and legal: service description and SLA definitions, security requirements and evidence, data location and transfers, subprocessors, incident notification, audit and information rights, business continuity commitments, data ownership, export and deletion, termination and transition assistance, liability, insurance and governing law. Mark each item as accepted, negotiated or a documented risk. Keep the checklist with the contract, so the next review starts from known gaps rather than a fresh reading of the whole agreement.

### A worked example: an exit clause that works
Compare two exit clauses. The weak one says the provider "will make customer data available on request". The strong one says that within 30 days of notice the provider exports all customer data and metadata in documented CSV and JSON formats, supports a test export once a year, keeps the service running for up to 90 days during transition, and then deletes all copies, including backups, within a stated period and confirms it in writing. The second version can be tested before it is needed. Procurement should ask for the annual test export and keep its results with the contract file.

## How it works in practice

The manager's negotiation list for the loan SaaS:

1. **SLA**: 99.9 percent monthly availability with maintenance limited to four hours a month announced seven days ahead; RTO 4 hours and RPO 15 minutes for the service; support response for severity 1 within 30 minutes; meaningful service credits and termination right after repeated misses.
2. **Security**: SOC 2 Type II yearly, ISO/IEC 27001 certificate, encryption with bank-controlled keys, vulnerability fix timelines, security incident notification within 24 hours, prior notice of new subprocessors with right to object.
3. **Audit**: right for the bank and its regulator to audit or receive information, as outsourcing rules for banks require.
4. **Data**: bank owns all data; export at any time in documented formats (CSV and JSON with schema); return within 30 days of termination and deletion certificate within 60 days; transition assistance up to six months.
5. **Viability**: financial review yearly; escrow of configuration and data exports with a neutral agent.
6. **Liability**: higher cap for data protection breaches; vendor cyber insurance of an agreed minimum.
7. **Exit plan**: documented alternative vendor and migration approach, tested data export twice a year.

Exit clause summary:

```
On termination for any reason, Provider shall: (1) continue service for up to 6 months on request;
(2) deliver a full export of Customer Data in agreed formats within 30 days;
(3) cooperate with the successor provider; (4) delete all Customer Data, including backups,
within 60 days after export confirmation and issue a written deletion certificate.
```

### Negotiation leverage

Large providers rarely change standard terms for small customers, but they often offer addenda for regulated industries, enterprise tiers with stronger SLAs, and documentation that satisfies audit requirements. Where terms cannot change, record the gap as a risk, add compensating controls (own backups, customer-held keys, exit tests) and get the risk accepted at the right level.

:::predict Evidence check: A renewal draft promises prompt incident notice, but it does not define the notice channel, required details, or the provider contact outside business hours. What should the vendor manager resolve before renewal?

Ask legal, security, and service owners to define the notice trigger, delivery channel, required facts, escalation contact, and update cadence in the contract or an incorporated procedure. Confirm the terms match the incident workflow and the customer obligations. Then verify that named contacts and escalation routes are maintained during the contract term. A general promise of prompt notice is hard to operate if teams cannot tell when the clock starts or where the notice must go.
:::

:::warning Common pitfalls
- **Signing standard terms unread.** Critical protections are missing. Review against a checklist.
- **Availability defined vaguely.** Exclusions make the SLA meaningless. Define measurement and exclusions.
- **No right to audit.** Regulators may require it. Negotiate audit or information rights.
- **Data return without format or timeline.** Exit becomes impossible. Specify both.
- **Ignoring fourth parties.** Subprocessors carry your data. Require disclosure and approval.
- **No exit plan.** Lock-in grows unnoticed. Document and test the exit.
:::

:::exam-lens Exam focus
- Distinguish MSA, SOW, SLA and data processing agreements.
- Manage vendors: assessment, lock-in, viability, escrow.
- Negotiate key clauses: audit rights, metrics, termination, data ownership, security, insurance.
- Apply supply-chain management guidance such as ISO/IEC 27036.
:::

## Summary

- Contracts turn security and resilience requirements into enforceable commitments.
- SLAs need clear definitions and remedies.
- Audit rights, data ownership and exit terms protect the customer.
- Vendor assessment and viability checks continue during the contract.
- Plan and test the exit from the start.
