---
id: ccsp-l-1.4
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-1.4]
lang: en
title: "Design principles of secure cloud computing"
summary: "How to design securely for the cloud: the secure data life cycle, cloud-based BC and DR planning, business impact analysis with cost-benefit and ROI, functional requirements such as portability and lock-in, responsibilities per service category, design patterns and DevOps security."
origin: ai-draft
sources:
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance"
    checked: 2026-11-24
    expect: ["security guidance"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/business_impact_analysis
    title: "Business impact analysis (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["business impact analysis"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, Secure Software Development Framework"
    checked: 2026-11-24
    expect: ["secure software development framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An insurance company is designing a new claims platform on a public cloud. The project sponsor wants "security handled later by the security team". The CISO insists that security is designed in: data protection across its whole life, continuity requirements set by the business, a clear split of responsibilities with the provider, and secure delivery practices for the DevOps team. The cloud security architect must turn these principles into concrete design decisions.
:::

## What you need to know

### The cloud secure data life cycle

The CSA guidance describes data passing through phases: **create**, **store**, **use**, **share**, **archive** and **destroy**. Each phase needs controls:

| Phase | Typical controls |
|---|---|
| Create | Classification at creation, labeling, input validation |
| Store | Encryption, access control, backups, location rules |
| Use | Access control, monitoring, masking in non-production |
| Share | DLP, IRM, encryption in transit, contracts with recipients |
| Archive | Encryption, retention rules, integrity checks, retrievability |
| Destroy | Cryptographic erase, verified deletion, legal hold checks |

Data does not always move in a straight line; it can be shared and used many times. Designing per phase prevents gaps.

### Business continuity and disaster recovery in the cloud

Cloud changes DR options: multiple regions, infrastructure as code, managed replication. Planning still starts with the business: what is critical, how long can it be down, how much data can be lost. The cloud can be the primary site, the recovery site, or both, and the plan must cover provider failures (a region or a whole provider) as well as customer mistakes.

### Business impact analysis

A **BIA** identifies critical processes, their dependencies and the impact of disruption over time, producing **RTO**, **RPO** and maximum tolerable downtime. **Cost-benefit analysis (CBA)** and **return on investment (ROI)** compare the cost of a control (for example a second region) with the losses it prevents. A control that costs more than the risk it reduces needs a business decision, not a technical one.

### Functional security requirements

Some requirements protect the customer's freedom and resilience:

- **Portability**: move workloads and data between providers or back on-premises.
- **Interoperability**: work with other systems and providers.
- **Vendor lock-in**: dependence on one provider's proprietary services, formats or contracts, which reduces options during price changes, incidents or provider failure.

### Responsibilities by service category

In IaaS the customer secures the OS, applications, data and network configuration; in PaaS the provider covers the platform and the customer secures code, data and configuration; in SaaS the customer secures data, identities and configuration. A **responsibility matrix** per service makes this explicit and is checked against the provider's documentation and contract.

### Cloud design patterns

The outline names sources of patterns: **SANS security principles**, provider **Well-Architected Frameworks** (security, reliability and other pillars), the **CSA Enterprise Architecture**, and **secure by design** practices (secure defaults, least privilege, defense in depth, minimizing attack surface).

### DevOps security

DevSecOps integrates security into delivery: threat modeling in design, secure coding standards, automated security tests in pipelines (SAST, SCA, DAST), signed artifacts, infrastructure as code with policy checks, secrets management, and monitoring in production. NIST's Secure Software Development Framework (SP 800-218) lists practices for preparing the organization, protecting software, producing well-secured software and responding to vulnerabilities.

### Security requirements in contracts and designs

Write security requirements so both the design team and the provider can be held to them. Good requirements are specific ("customer data encrypted with customer-managed keys in EU regions"), testable (there is a way to verify them), and traceable (each maps to a risk or a regulation). Put provider-related requirements in the contract or SLA, and customer-side requirements in the design and the pipeline as policy checks. During design reviews, walk through each life-cycle phase and each responsibility in the matrix and confirm a requirement covers it.

## How it works in practice

The architect's design decisions for the claims platform:

1. **Data life cycle**: claims data classified as confidential at creation; encrypted with customer-managed keys; masked in test environments; shared with repair partners only through an API with per-partner scopes; archived after case closure to cold storage with integrity checks; destroyed after ten years by key destruction unless a legal hold applies.
2. **BIA results**: claim intake RTO 2 hours, RPO 15 minutes; analytics RTO 2 days. A second region for intake costs 180,000 EUR per year; the BIA estimates losses of about 50,000 EUR per hour of intake downtime. The CBA supports the second region for intake only.
3. **Lock-in decision**: use the provider's managed database (accepted lock-in for lower operations risk) but containers for application code and open data formats for exports, with an exit plan reviewed yearly.
4. **Responsibility matrix** for each service, signed off by the provider relationship owner.
5. **DevSecOps**: pipeline with SAST, dependency scanning and container scanning; infrastructure as code with policy checks; no deployment without signed artifacts.

```
Responsibility matrix extract (PaaS database)
Control                      Provider   Customer
Physical security            X
Database engine patching     X
Encryption at rest           X (feature)  X (key management, CMEK)
Access control to data                  X
Backup configuration         X (feature)  X (retention, restore tests)
Query-level auditing                    X (enable, review)
```

:::predict The claims platform has a one-hour RTO and a fifteen-minute RPO; what should the team validate before selecting cross-region replication?

Validate that the business approved those targets through a BIA, then measure whether the proposed replication and recovery process can meet them during a realistic regional disruption. Replication alone does not prove recovery: the team needs tested access to infrastructure definitions, identity services, keys, dependencies, and current backups. It should also check data residency, consistency, failover authority, and the cost of the second region. If recovery depends on a provider service unavailable in the alternate region, the design misses its objective. Record test evidence and the conditions under which the business accepts residual risk. Assign an owner to each recovery dependency and review it after material service changes.
:::

```oca-lab
{
  "id": "ccsp-141-branch",
  "type": "branch",
  "title": "Validate recovery objectives",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The claims service requires a one-hour RTO and fifteen-minute RPO. What should the team do first?",
      "choices": [
        {
          "label": "Buy a second region before checking recovery needs.",
          "verdict": "avoid",
          "outcome": "The design may spend without meeting the required outcome.",
          "explain": "A control choice follows the BIA and cost-benefit review."
        },
        {
          "label": "Confirm the targets and dependencies through a business impact analysis.",
          "verdict": "best",
          "outcome": "Recovery design is tied to approved business impact.",
          "explain": "RTO and RPO must reflect business priorities and dependencies.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A replication test meets the data-loss target but recovery takes three hours. What should change?",
      "choices": [
        {
          "label": "Test and improve the full recovery path, including identity and keys.",
          "verdict": "best",
          "outcome": "The test measures the service against both objectives.",
          "explain": "Recovery dependencies and timing must be exercised together."
        },
        {
          "label": "Declare success because the data replicated.",
          "verdict": "avoid",
          "outcome": "The one-hour availability target remains unmet.",
          "explain": "Replication does not prove service recovery."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Security added after design.** Retrofitting costs more and leaves gaps. Design it in.
- **Ignoring the destroy phase.** Data lingers in backups and exports. Plan deletion and key destruction.
- **DR designed without a BIA.** Spending does not match business impact. Start with the BIA.
- **Unexamined lock-in.** Exit becomes impossible when needed. Decide and document where lock-in is accepted.
- **Assuming the provider covers more than it does.** Use a responsibility matrix per service.
- **DevOps speed without security gates.** Vulnerabilities ship fast. Automate security tests in pipelines.

- **One DR design for all systems.** Critical and minor systems get the same, expensive protection or the same weak one. Tier systems by BIA results.
:::

:::exam-lens Exam focus
- Apply controls to each phase of the cloud secure data life cycle.
- Use BIA, CBA and ROI to justify BC and DR designs.
- Address portability, interoperability and vendor lock-in as functional requirements.
- Assign security responsibilities for IaaS, PaaS and SaaS.
- Recognize design pattern sources and DevOps security practices.
:::

## Summary

- Design controls for create, store, use, share, archive and destroy.
- BIA sets recovery targets; CBA and ROI justify the cost of controls.
- Portability and interoperability reduce lock-in risk; accept lock-in deliberately.
- Responsibility matrices make the shared model concrete.
- Secure by design and DevSecOps build security into delivery.
- Write security requirements that are specific, testable and traceable, and place them in contracts or pipelines.
