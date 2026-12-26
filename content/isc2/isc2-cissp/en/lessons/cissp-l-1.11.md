---
id: cissp-l-1.11
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.11]
lang: en
title: "Supply chain risk management: suppliers, hardware, software and service providers"
summary: "Risks from third parties and components, how to assess suppliers and what minimum security requirements and SBOMs give you."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management (NIST)"
    checked: 2026-11-23
    expect: ["supply chain"]
  - url: https://csrc.nist.gov/glossary/term/supply_chain_risk_management
    title: "Supply chain risk management, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["supply chain risk management"]
  - url: https://www.cisa.gov/sbom
    title: "Software Bill of Materials (CISA)"
    checked: 2026-11-23
    expect: ["software bill of materials"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital buys infusion pumps from a manufacturer that uses a third-party firmware component. Three months after installation, a vulnerability is published in that component. The hospital cannot tell which of its devices contain it, the manufacturer is slow to answer, and the contract gives no right to ask. At the same time the hospital's cloud billing provider announces a change of subcontractor in another country. The risk committee asks the security manager to build a program so that supplier risk is understood before purchase, managed during the contract and handled cleanly at exit.
:::

## What you need to know

### What supply chain risk is

A supply chain is the set of organizations, people, processes and technology that deliver a product or service to you. Supply chain risk management (SCRM) is the practice of identifying, assessing and reducing risks that come from suppliers, their suppliers and the flow of components, software, data and services. Risks include counterfeit hardware, tampered firmware, compromised software updates, poor supplier security, insolvency, geopolitical constraints and lack of transparency about subcomponents.

The risk reaches you through several paths:

- **Hardware**: tampered or counterfeit parts, hidden functions, poor manufacturing quality.
- **Software**: vulnerable or malicious libraries, compromised build or update systems, abandoned open source projects.
- **Services**: cloud providers, managed security services, payment processors, outsourced developers.
- **Data**: suppliers who store or process your information.
- **People**: supplier staff with access to your systems.
- **Fourth parties**: suppliers of your suppliers.

### Program elements

NIST SP 800-161 treats SCRM as a program integrated with enterprise risk management at three levels: the enterprise, the mission or business process, and the system. Key elements are:

1. **Governance and policy**: leadership support, roles, risk appetite for suppliers.
2. **Supplier inventory and criticality**: list suppliers, rate by data access, system access, business dependence and replaceability.
3. **Due diligence before selection**: security questionnaires, evidence such as independent audit reports and certifications, financial health, location, ownership, incident history.
4. **Contract and requirements**: security terms, right to audit, breach notification time, subcontractor controls, data location, return and deletion of data, service levels, liability.
5. **Ongoing monitoring**: periodic assessments, performance review, threat and vulnerability tracking, news and sanctions screening.
6. **Incident and exit management**: how to respond to supplier incidents and how to leave without losing data or capability.

### Third-party assessment tools

| Tool | Use |
|---|---|
| Security questionnaire | Collects supplier answers on controls |
| Independent report such as a SOC 2 report or ISO/IEC 27001 certificate | Third-party assurance, check scope and dates |
| On-site or remote audit | Direct verification for critical suppliers |
| Continuous monitoring or rating services | External signals on exposure |
| Penetration test results | Evidence of tested defenses |
| Software bill of materials (SBOM) | Machine-readable list of software components, helps find affected products |

An SBOM is like an ingredients list for software. CISA promotes SBOM adoption so that when a component flaw appears, customers can tell quickly whether they are affected.

### Hardware and component assurance

Buy from authorized channels, check packaging and serial numbers, test firmware integrity against vendor hashes, use secure boot features, and keep a trusted source list. Consider the cost and the risk of gray market parts. For highly sensitive systems, procurement may include inspection or trusted foundry programs.

### Software supply chain

Controls include verifying signatures on packages and updates, pinning dependency versions, scanning dependencies for known vulnerabilities, using private mirrors, protecting build systems and requiring SBOMs from vendors. Secure development practices at vendors matter, and so do attestations about them.

### Contract levers

Contracts are the main way to turn expectations into duties. Typical terms: security requirements, audit and evidence rights, notification of incidents within a stated time, limits on subcontracting, data handling and deletion, business continuity commitments, escrow of source code for critical software, exit assistance, and consequences for failure.

### Resilience and concentration risk

Relying on one supplier for a critical function creates concentration risk. Options include dual sourcing, tested exit plans, escrow arrangements, and keeping a working copy of data under your control.

### Related terms

- **Third-party risk management (TPRM)** is the vendor-focused part of SCRM.
- **Service level agreement (SLA)** sets measurable service targets.
- **Memorandum of understanding and interconnection security agreement** record terms between organizations that connect systems.
- **Right to audit** allows you to inspect a supplier.

## How it works in practice

### Tiering suppliers

Not every supplier needs the same scrutiny. A simple tier model saves effort.

| Tier | Example | Criteria | Due diligence |
|---|---|---|---|
| 1 Critical | Infusion pump maker, cloud billing provider | Touches patient data or safety, hard to replace | Full assessment, on-site or detailed evidence, contract security schedule, yearly review, SBOM |
| 2 Important | Payroll provider | Handles sensitive staff data | Questionnaire and independent report, yearly review |
| 3 Standard | Office supplies | No data or system access | Basic checks |

### A pre-contract check for the pump maker

```
1. Request: SBOM in a standard format, secure development attestation,
   vulnerability handling policy, patch timeline commitments
2. Verify: independent assessment report scope covers the pump product line
3. Contract: notify the hospital within 72 hours of a vulnerability that
   affects delivered devices; supply patches within a stated time;
   allow security testing in a lab; transfer of support if the supplier exits
4. Operations: record each device, firmware version and SBOM in the
   asset system so a new advisory can be matched within hours
5. Exit: documented handover of service data and spare parts plan
```

### Responding to the component flaw

With an SBOM in the asset system, the team searches for the vulnerable component, lists affected pump models, applies compensating controls such as network isolation, asks the manufacturer for a patch date and schedules updates in a clinically safe window. Without an SBOM, they would still be asking questions.

### Monitoring the subcontractor change

The cloud provider's notice triggers a review: new location and law, data flows, certification of the new subcontractor, contract rights to object. The decision is documented. If the risk is not acceptable, the contract's exit clause is used.

:::predict Evidence: an infusion pump maker cannot identify which delivered devices contain a newly reported third-party firmware component, and the hospital contract provides no right to request component details. What should procurement and security require for the next renewal?
The hospital should classify the manufacturer as critical, require a usable component inventory such as an SBOM, and add contract terms for vulnerability notification, response commitments, evidence, and support through exit. Operations should record each device and firmware version so an advisory can be matched to deployed equipment. Until affected units are known, the team should ask the supplier for a scoped assessment and use clinically approved compensating safeguards where needed. A certificate alone cannot answer whether this exact product and version contain the component. The renewal should give the hospital a repeatable way to obtain that answer and coordinate safe updates without interrupting patient care.
:::

:::warning Common pitfalls
- **Assessing only at purchase.** Suppliers change over time. Monitor and reassess.
- **Accepting a certificate without checking scope.** An audit report may exclude the service you use.
- **Ignoring fourth parties.** Subcontractors can hold your data too.
- **No exit plan.** Dependence without a way out gives suppliers all the leverage.
- **Questionnaires with no follow-up.** Answers need review and evidence for critical suppliers.
- **Forgetting open source.** Free components are still part of the supply chain.
:::

:::exam-lens Exam focus
- Identify supply chain risks in hardware, software and services, and select appropriate controls.
- Know the purpose of SBOMs, right to audit, SLAs and independent assurance reports.
- Choose due diligence proportional to supplier criticality.
- Place security terms in contracts and plan for monitoring and exit.
- Recognize that you stay accountable for data even when a supplier handles it.
:::

## Summary

- SCRM covers suppliers of hardware, software, services and their subcontractors.
- Rate suppliers by criticality and match scrutiny to risk.
- Use due diligence, contract terms, monitoring and exit planning across the relationship.
- SBOMs and verified updates reduce software supply chain exposure.
- Independent reports help only when their scope matches your use.
- Plan for concentration risk with tested exit and fallback options.
