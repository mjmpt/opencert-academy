---
id: ccsp-l-6.4
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-6.4]
lang: en
title: "Cloud and enterprise risk management"
summary: "How cloud fits enterprise risk management: assessing providers' risk programs, data roles (owner, controller, custodian, processor, steward), regulatory transparency requirements, risk treatment, risk frameworks, risk metrics and assessment of the risk environment."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2026-11-24
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1"
    checked: 2026-11-24
    expect: ["risk assessment"]
  - url: https://www.iso.org/standard/27001
    title: "ISO/IEC 27001"
    checked: 2026-11-24
    expect: ["27001"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A bank's enterprise risk committee reviews cloud risk for the first time as a top-ten enterprise risk. Members ask: how risky are our providers, who owns cloud data risks, what must we disclose to regulators and investors, how do we measure cloud risk, and are we within appetite? The cloud security manager prepares the committee pack.
:::

## What you need to know

### Assessing providers' risk management programs

Evaluate how providers manage their own risks: their controls, methodologies, policies, risk profile and risk appetite, based on assurance reports, questionnaires, contract terms, incident history and financial health. A provider with a high risk appetite (for example releasing features with limited testing) may not fit a conservative customer.

### Data roles

| Role | Responsibility |
|---|---|
| Data owner | Business accountability for the data, classification and access decisions |
| Data controller | Decides purposes and means of processing personal data (legal role) |
| Data custodian | Operates and protects the data on behalf of the owner (often IT) |
| Data processor | Processes personal data on behalf of a controller (often the provider) |
| Data steward | Manages data quality, metadata and use |

Clear roles mean each risk has an accountable owner.

### Regulatory transparency requirements

- **Breach notification** laws require informing authorities and affected people within set timelines.
- **Sarbanes-Oxley (SOX)** requires listed US companies to maintain and attest to internal controls over financial reporting, including IT controls for cloud-hosted financial systems.
- **GDPR** requires transparency to data subjects, records of processing, and breach notification.
- Securities regulators increasingly expect disclosure of material cybersecurity incidents and risk management practices.

### Risk treatment

Options: **avoid**, **mitigate**, **transfer**, **share**, **accept**. Decisions must fit the organization's **risk appetite** (how much risk it is willing to take) and **tolerance** (acceptable variation), and be approved at the right level.

### Risk frameworks

Common frameworks: **ISO 31000** (enterprise risk management principles), **ISO/IEC 27005** (information security risk), **NIST SP 800-37** Risk Management Framework (categorize, select, implement, assess, authorize, monitor), **NIST SP 800-30** for risk assessments, **COSO ERM**, and the **CSA** guidance for cloud. Choose one primary framework and map others.

### Metrics for risk management

Key risk indicators (KRIs) show whether risk is rising: percentage of critical findings older than SLA, number of high-risk providers without current assurance, share of Restricted data with customer-managed keys, privileged accounts without phishing-resistant MFA, mean time to detect, provider concentration (share of critical services on one provider).

### Assessment of the risk environment

Consider risk from the **service** (criticality, data), **vendor** (stability, assurance, location), **infrastructure** (architecture, resilience) and **business** (strategy, regulation, market) perspectives.

### Third-party risk tiers

Not every vendor needs the same scrutiny. Tier vendors by the data they handle and the criticality of their service: critical vendors (core systems, Restricted data) get full assessments, contract reviews and yearly evidence; medium vendors get questionnaires and certificates; low-risk vendors get basic checks. Review tiers when the service or data changes. Tiering focuses effort where risk is highest and keeps the program sustainable.

### Risk reporting cadence

Report cloud risk to the risk committee quarterly with KRIs, top risks, changes since the last report and decisions needed. Escalate immediately when a KRI breaches its threshold for a critical risk. Use the same scales and formats as other enterprise risks, so cloud risk can be compared and prioritized with them, and record committee decisions so accepted risks have a clear authority and review date.

### Concentration and exit

Regulators in financial services increasingly treat dependence on a few cloud providers as a systemic risk. Measure how many critical services depend on each provider, maintain exit strategies for critical outsourced services, and test parts of them, such as data export, regularly.

### A worked example: one risk register line
A useful risk register entry for a cloud service is specific. For example: "Payment SaaS region outage stops online orders; likelihood low, impact high; current controls: provider multi-zone design and SLA credits; residual risk above appetite; treatment: add a second payment provider by Q3; owner: head of e-commerce; review: quarterly." Every part is checkable. The owner is a business person, not the security team. The treatment has a date. When the second provider goes live, the entry is updated with the new residual risk and the reasoning, which gives auditors the trail they look for.

## How it works in practice

The committee pack:

1. **Top cloud risks** with owners: concentration on one provider for core banking (CTO), privileged account compromise (CISO), SaaS data leakage (CIO), regulatory non-compliance in outsourcing rules (Compliance).
2. **Provider risk**: 14 critical providers rated; two lack current SOC 2 reports and are flagged high.
3. **Appetite**: the bank's statement says "low appetite for loss of customer data, moderate for service disruption under 4 hours"; current residual risk exceeds appetite for SaaS data leakage.
4. **Treatment**: mitigate SaaS leakage with CASB and DLP within six months; accept provider concentration for two years with an exit plan and multi-region design; transfer part of the financial impact through cyber insurance.
5. **KRIs** dashboard:

```
KRI                                              Current  Threshold  Status
Critical vulnerabilities past SLA                3        0          Red
Critical providers without current assurance     2        0          Red
Admins with phishing-resistant MFA               92 %     100 %      Amber
Restricted data with customer-managed keys       100 %    100 %      Green
Share of critical services on primary provider   88 %     90 %       Amber
```

6. **Disclosure**: the incident disclosure procedure is aligned with breach laws and securities rules; SOX IT controls for the cloud ledger tested by internal audit.

### Integrating cloud risk into enterprise risk

Cloud risk should not live only in the security team's register. Link cloud risks to enterprise risks (operational resilience, data protection, third-party risk), report them in the same format, and use the same appetite statements, so the board sees cloud risk in business terms.

:::predict Evidence check: A critical cloud provider has a current assurance report, but your service owner reports that an alternate provider cannot accept the workload for several months. What should the risk owner record?

Record the concentration and exit risk, the business impact of the delay, current mitigations, the accountable owner, and a dated treatment decision. The assurance report supports control assessment for its stated scope and period; it does not remove dependency risk or prove that exit is practical. Validate recovery assumptions with the service owner and track actions such as tested export procedures or an approved continuity plan. Report the residual risk at the cadence required by its tier.
:::

```oca-lab
{
  "id": "ccsp-6-4-provider-risk",
  "type": "branch",
  "title": "Assess provider dependency",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A provider assurance report is current, but an alternate cannot take the workload for months. What should the risk owner assess?",
      "choices": [
        {
          "label": "Close the risk because the assurance report is current.",
          "verdict": "avoid",
          "outcome": "The dependency remains untreated.",
          "explain": "Assurance scope does not remove concentration risk."
        },
        {
          "label": "Report scope and period, plus concentration and exit impact.",
          "verdict": "best",
          "outcome": "Control assurance and dependency risk are both visible.",
          "explain": "The report does not prove that workload exit is practical.",
          "next": "treatment"
        }
      ]
    },
    "treatment": {
      "prompt": "The service owner confirms export steps are undocumented. What is a useful treatment action?",
      "choices": [
        {
          "label": "Assign an owner to document and test an approved export plan.",
          "verdict": "best",
          "outcome": "Exit readiness becomes measurable.",
          "explain": "A test can expose practical gaps before a disruption."
        },
        {
          "label": "Record the risk as accepted with no owner or review date.",
          "verdict": "avoid",
          "outcome": "No one is accountable for reassessment.",
          "explain": "Treatment needs ownership and follow-up."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Cloud risk handled only by IT.** Business owners must own risks.
- **Unclear data roles.** Nobody is accountable. Define owner, controller, custodian, processor and steward.
- **No appetite statement.** Decisions are inconsistent. Agree appetite with the board.
- **KRIs without thresholds.** Numbers mean nothing. Set thresholds and actions.
- **Ignoring concentration risk.** One provider failure affects everything. Measure and plan.
- **Accepting risks without review.** Conditions change. Review accepted risks regularly.
:::

:::exam-lens Exam focus
- Assess providers' risk management programs.
- Distinguish data owner, controller, custodian, processor and steward.
- Know transparency requirements (breach notification, SOX, GDPR).
- Apply risk treatment within appetite, using recognized frameworks.
- Use risk metrics and assess service, vendor, infrastructure and business risk.
:::

## Summary

- Cloud risk is enterprise risk and needs business owners.
- Assess providers' own risk programs and appetite.
- Clear data roles create accountability.
- Treat risks within an agreed appetite using a recognized framework.
- KRIs with thresholds show whether cloud risk is under control.
