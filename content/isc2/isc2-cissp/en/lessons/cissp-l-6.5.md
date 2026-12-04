---
id: cissp-l-6.5
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-6.5]
lang: en
title: "Conduct or facilitate security audits"
summary: "Internal, external and third-party audits from planning to report, audit evidence and sampling, the auditor's independence, and how SOC 1, SOC 2 and SOC 3 reports and Type I and Type II examinations are used."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/audit
    title: "Audit (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["audit"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)"
    checked: 2026-11-25
    expect: ["assessing security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A software company sells a cloud HR platform to large employers. Every enterprise customer sends a security questionnaire of 300 questions, and two of them want to send their own auditors on site. The sales director estimates the company spends one full-time person per year answering questionnaires. At the same time, the company itself relies on a cloud hosting provider and a payroll processor and has never looked at their audit reports. The CISO proposes two changes: commission an independent SOC 2 Type II examination to give customers one trusted report, and start reviewing the SOC reports of the company's own critical suppliers.

## What you need to know

### What an audit is

An **audit** is an independent review and examination of records and activities to assess whether controls are adequate, ensure compliance with established policies and procedures, and recommend changes. Three ideas define it: **independence** of the auditor, **criteria** to audit against (a standard, a regulation, a contract or internal policy) and **evidence** that supports each conclusion.

### Audit types

| Type | Performed by | For whom | Example |
|---|---|---|---|
| Internal audit | The organization's internal audit function | Management and the board's audit committee | Review of access management against policy |
| External audit | An outside auditor engaged by the organization | The organization and, often, outside parties | Financial statement audit; certification audit |
| Third-party audit | An independent party on behalf of another party | Customers, regulators, partners | A customer's right-to-audit visit; a regulator's inspection; SOC examination used by customers |

Security teams both **conduct** audits (internal audits, supplier audits) and **facilitate** them (supporting auditors who examine the organization).

### The audit process

1. **Planning**: define objectives, criteria, scope and timeline; understand the area; assess risk to focus effort.
2. **Fieldwork**: collect evidence through inspection of documents and configurations, interviews, observation and re-performance of controls.
3. **Analysis**: compare evidence with criteria; identify exceptions and their causes.
4. **Reporting**: findings, their significance, and recommendations; management responses with owners and dates.
5. **Follow-up**: verify that agreed actions were completed.

### Audit evidence and sampling

Evidence must be **sufficient** (enough of it) and **appropriate** (relevant and reliable). Evidence produced by systems or obtained directly by the auditor is usually more reliable than statements from the people being audited. When a control runs thousands of times, auditors use **sampling**: they test a selection of instances, such as 25 access requests out of 3,000, and draw conclusions about the whole population. Sample size depends on how often the control runs and how much assurance is needed.

### Facilitating an audit well

- Agree scope, timeline and evidence requests early.
- Nominate one coordinator and keep a log of requests and responses.
- Provide evidence directly from systems where possible, with dates.
- Answer the question asked; do not volunteer unrelated material or speculate.
- Track findings to closure after the report.

### SOC reports

The AICPA's **System and Organization Controls (SOC)** reports are a common way for service organizations to give assurance to their customers.

| Report | Focus | Audience |
|---|---|---|
| SOC 1 | Controls relevant to customers' financial reporting | Customers' management and financial auditors |
| SOC 2 | Controls relevant to the Trust Services Criteria: security, availability, processing integrity, confidentiality, privacy | Customers and partners under NDA |
| SOC 3 | Summary of a SOC 2 examination for general use | The public; marketing |

Each SOC 1 and SOC 2 report can be:

- **Type I**: the auditor's opinion on the **design** of controls at a **point in time**;
- **Type II**: the auditor's opinion on design and **operating effectiveness** over a **period**, commonly six to twelve months.

Type II gives much stronger assurance, because it shows the controls actually worked over time.

### Using a supplier's SOC report

Reading a SOC 2 report is more than checking that it exists. Check the **scope** (which services and locations), the **period**, the **opinion** (unqualified or with exceptions), the listed **exceptions** in testing, and the **complementary user entity controls**: the controls the customer must operate for the provider's controls to work, such as managing its own user access. Also check **subservice organizations** the provider relies on and whether they are included or carved out.

## How it works in practice

### The SOC 2 project

```text
Month 1-2   Readiness: choose Trust Services Criteria (security, availability,
            confidentiality); map controls; fix gaps; collect policies
Month 3     SOC 2 Type I examination (design at a point in time) -> early report
            for customers waiting
Month 4-9   Observation period: controls operate; evidence collected continuously
Month 10    SOC 2 Type II fieldwork: auditor samples access requests, changes,
            incidents, backups across the period
Month 11    Report issued; questionnaires answered with "see SOC 2 report" plus
            a short bridge letter for the gap until the next period
```

### Reviewing the hosting provider's report

```text
Report: SOC 2 Type II, period Jan 1 to Dec 31, security + availability
Opinion: unqualified
Exceptions: 2 of 25 sampled terminations disabled after 3 days (target 1 day)
  -> ask provider for remediation status
Complementary user entity controls: customer manages its own console users and MFA
  -> confirm our process covers this
Subservice: data center colocation carved out -> request that provider's report
```

## Common pitfalls

- **Treating a Type I report as proof of operation.** It covers design at one moment only.
- **Filing supplier SOC reports without reading them.** Exceptions and user entity controls matter.
- **Ignoring carved-out subservice organizations.** Part of the service may be outside the report.
- **Auditors who audit their own work.** Independence gives the audit its value.
- **Providing statements instead of system evidence.** Auditors need reliable, dated evidence.
- **Not tracking audit findings to closure.** Follow-up is part of the audit cycle.

## Exam focus

- Distinguish internal, external and third-party audits and who relies on each.
- Describe the audit process, evidence quality and sampling.
- Compare SOC 1, SOC 2 and SOC 3, and Type I and Type II.
- Explain how to review a supplier's SOC report, including user entity controls and subservice organizations.
- Describe how to facilitate an audit effectively.

## Summary

- An audit is independent, uses defined criteria and rests on sufficient, appropriate evidence.
- Internal, external and third-party audits serve different audiences.
- Sampling lets auditors test frequent controls efficiently.
- SOC 1 covers financial reporting controls, SOC 2 the Trust Services Criteria, SOC 3 a public summary.
- Type I assesses design at a point in time; Type II assesses operating effectiveness over a period.
- Read supplier reports for scope, period, exceptions, user entity controls and subservice organizations.
