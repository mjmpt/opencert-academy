---
id: cissp-l-8.4
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-8.4]
lang: en
title: "Assess the security impact of acquired software"
summary: "Evaluating software you buy or adopt: commercial off-the-shelf, open source, third-party developed, managed services and cloud services in IaaS, PaaS and SaaS, using supply chain risk management, SBOMs and contracts."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management Practices (NIST)"
    checked: 2026-11-25
    expect: ["supply chain"]
  - url: https://www.cisa.gov/sbom
    title: "Software Bill of Materials (CISA)"
    checked: 2026-11-25
    expect: ["software bill of materials"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital group plans three software purchases in one quarter: a commercial radiology imaging system installed on site, an open source analytics library that its data team wants to use, and a SaaS scheduling platform for 20,000 patients. Last year, a vulnerability in a widely used logging library hit dozens of products the hospital owned, and it took weeks to find which ones were affected. The CISO wants a repeatable way to assess the security impact of acquired software before purchase and during its use, and to know what is inside each product.
:::

## What you need to know

### Why acquired software needs assessment

Most software an organization runs was written by someone else. The organization cannot review all of it, but it remains accountable for the risk. Acquired software brings the supplier's security practices, the supplier's own suppliers and the supplier's ability to respond to vulnerabilities. NIST SP 800-161 Rev. 1 describes **cybersecurity supply chain risk management (C-SCRM)** practices for managing these risks.

### Types of acquired software

| Type | Control over code | Main risks | Key assessment actions |
|---|---|---|---|
| Commercial off-the-shelf (COTS) | None; vendor controls | Vendor vulnerabilities, slow patches, insecure defaults, end of support | Vendor security practices, patch history, hardening guides, support lifecycle |
| Open source | Code visible; community or foundation maintained | Unmaintained projects, vulnerable or malicious packages, license issues | Project health, maintainers, release activity, SCA scanning, license review |
| Third-party developed (custom) | Contract defines rights | Quality of the developer's practices, ownership of code and fixes | Contract security requirements, code review rights, testing, escrow |
| Managed services | Provider operates systems for you | Provider access to your data and systems | Provider controls, audit reports, access management, incident duties |
| Cloud services (IaaS, PaaS, SaaS) | Varies by model | Shared responsibility gaps, configuration errors, data location | Audit reports, configuration options, data protection, exit plan |

### Cloud service models and shared responsibility

- **IaaS**: the provider runs the physical infrastructure and virtualization; the customer manages operating systems, applications, data and much of the configuration.
- **PaaS**: the provider also manages the operating system and runtime; the customer manages applications, data and access.
- **SaaS**: the provider manages almost everything; the customer manages users, access settings, data and how the service is configured and used.

In every model, the customer remains responsible for its data, identities and access decisions. Assessments check what the customer can configure and what evidence the provider gives for the rest.

### Software bill of materials

A **software bill of materials (SBOM)** is a formal list of the components that make up a piece of software, including open source and commercial parts, with versions and relationships. CISA promotes SBOMs to improve transparency. With SBOMs from suppliers, an organization can answer quickly whether it is affected by a newly announced vulnerability in a component. Suppliers may also provide information on whether a known vulnerability is actually exploitable in their product.

### Assessment methods

- **Security questionnaires** and evidence requests, mapped to a framework.
- **Independent audit reports**, such as SOC 2 Type II or ISO/IEC 27001 certificates, with attention to scope.
- **Secure development attestations**, for example against the NIST SSDF.
- **Technical testing** of products before deployment, where licenses allow: vulnerability scans, configuration reviews, penetration tests.
- **Vulnerability and patch history**: how quickly does the vendor fix and disclose issues?
- **Financial and operational health** of the supplier, and support lifecycle dates.

### Contracts

Contracts turn expectations into obligations: security requirements, right to audit or to receive audit reports, vulnerability notification and fix timelines, breach notification deadlines, data location and handling, subcontractor rules, SBOM delivery, end-of-support notice and exit and data return terms. For custom development, **source code escrow** protects the customer if the developer stops supporting the product.

### Ongoing monitoring

Assessment does not end at purchase. Monitor supplier advisories, track SBOM components against new vulnerabilities, review audit reports annually, and reassess when the product, the supplier or the use changes.

### Exit planning and data return

Acquired software and services must also be assessed for how they end. Before signing, the buyer asks how data is returned at the end of the contract, in which format, within what time, and how the supplier proves deletion from production systems and backups. For software, escrow of source code can protect the buyer if the supplier fails, and a documented migration path avoids lock-in to a product that stops receiving security updates. An exit plan written at the start is far cheaper than one negotiated during a dispute.

## How it works in practice

### The hospital's three assessments

```text
Radiology system (COTS, on site)
  Vendor SOC 2 Type II and patch history (median 21 days for critical fixes)
  SBOM required in contract; hardening guide applied; system on a medical device VLAN
  End-of-support date 2031 recorded; contract: 72 h notice of critical vulnerabilities

Analytics library (open source)
  Project health: active maintainers, recent releases, security policy published
  SCA scan: two vulnerable transitive dependencies -> pin fixed versions
  License: permissive, approved by legal; added to internal approved component list

Scheduling platform (SaaS)
  Shared responsibility: hospital manages SSO, roles, data exports, retention settings
  Evidence: SOC 2 Type II (security, availability, confidentiality), pen test summary
  Data: patient data stored in-country; encryption at rest; breach notice within 24 h
  Exit: full data export in standard format within 30 days of termination
```

### Answering the next library vulnerability

When a new flaw is announced in a common component, the security team searches the SBOM inventory and finds the affected products in minutes, then checks supplier advisories for fix status.

:::predict The scheduling supplier provides a current audit report, but its scope excludes the tenant service that will hold patient data. Is the report sufficient evidence for approval?
No. Request evidence that covers the tenant service and its relevant controls, such as a scoped independent report or specific control documentation. Verify customer responsibilities and contract commitments for access, incident notice, data return and deletion. Keep the scope gap open until evidence or an authorized risk decision addresses it.
:::
```oca-lab
{
  "id": "cissp-8-4-supplier-scope",
  "type": "branch",
  "title": "Assess supplier evidence",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A hospital is considering a scheduling SaaS service for patient records. The supplier's audit report excludes the tenant service. What should procurement request?",
      "choices": [
        {
          "label": "Evidence covering the tenant service and its relevant controls",
          "verdict": "best",
          "outcome": "The assessment addresses the service and data in the proposed use.",
          "explain": "Audit scope must match the service being evaluated.",
          "next": "terms"
        },
        {
          "label": "Approve based on the supplier's name and general report summary",
          "verdict": "avoid",
          "outcome": "A material evidence gap remains for the tenant service.",
          "explain": "A report cannot support conclusions about a service it excludes."
        }
      ]
    },
    "terms": {
      "prompt": "The supplier supplies a scoped report, but the draft contract says nothing about breach notice or patient data return. What should the hospital do?",
      "choices": [
        {
          "label": "Proceed and negotiate data handling only if the service ends",
          "verdict": "avoid",
          "outcome": "The hospital may lack enforceable incident and exit obligations.",
          "explain": "Exit and incident terms are more difficult to secure after signature."
        },
        {
          "label": "Resolve notification, data return and deletion terms before approval",
          "verdict": "best",
          "outcome": "The contract defines key duties for incidents and service exit.",
          "explain": "Contract terms make supplier expectations and responsibilities explicit."
        }
      ]
    }
  }
}
```

The hospital should evaluate a supplier against the service it will actually use and the data that service will handle. An audit report is useful only after checking its period, scope, exceptions and any complementary customer controls. A security questionnaire can identify gaps, but answers should be supported by evidence such as policies, test summaries or contract terms. For the scheduling platform, the hospital must verify which identity settings it controls, how patient records are exported and what happens to backups at termination. For the imaging product, patch commitments matter alongside the supplier's ability to provide a safe update process for the installed environment. An SBOM supports component visibility, but the buyer also needs a way to receive updates and connect component findings to affected product versions. These checks should be proportionate to business impact and revisited when the supplier, product or use changes. Procurement, security, legal and service owners each contribute different evidence. The decision record should state unresolved gaps and who is accountable for accepting them.

:::warning Common pitfalls
- **Assuming vendors handle all security.** Shared responsibility leaves real work for the customer.
- **Using open source without checking project health.** Unmaintained components stay vulnerable.
- **Buying without security terms in the contract.** After signature, leverage is gone.
- **Reading audit reports without checking scope.** The service you use may be excluded.
- **No inventory of components.** Without SBOMs, impact analysis takes weeks.
- **Forgetting end of support and exit.** Plan for the end before you begin.
:::

:::exam-lens Exam focus
- Compare the risks of COTS, open source, custom, managed and cloud software.
- Explain shared responsibility for IaaS, PaaS and SaaS.
- Describe SBOMs and how they support vulnerability response.
- List assessment methods and contract terms for acquired software.
- Explain ongoing monitoring of suppliers under supply chain risk management.
:::

## Summary

- Acquired software brings the supplier's security practices and supply chain.
- COTS, open source, custom, managed and cloud software each need tailored assessment.
- In every cloud model, the customer still owns data, identity and access decisions.
- SBOMs make component vulnerabilities traceable across products.
- Contracts must include security, notification, audit, SBOM, support and exit terms.
- Monitor suppliers and components for the whole time you use them.
