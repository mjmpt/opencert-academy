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

:::brief Scenario
A software company sells a cloud HR platform to large employers. Every enterprise customer sends a security questionnaire of 300 questions, and two of them want to send their own auditors on site. The sales director estimates the company spends one full-time person per year answering questionnaires. At the same time, the company itself relies on a cloud hosting provider and a payroll processor and has never looked at their audit reports. The CISO proposes two changes: commission an independent SOC 2 Type II examination to give customers one trusted report, and start reviewing the SOC reports of the company's own critical suppliers.
:::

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

### Check whether a supplier report covers the service

A payroll processor sends the HR platform company a SOC 2 Type II report. The title looks relevant, but the procurement reviewer checks the service description and learns that the report covers the processor's domestic payroll platform, not the separate identity service used by the company's employees. The period ends two months before the current review. One sampled access review also has an exception, and the report lists customer-managed MFA as a complementary user entity control. The reviewer records the scope gap, period gap, exception and customer responsibility in the supplier assessment. The procurement owner asks the processor for the identity service's assurance evidence and a status for the access review exception. Internally, the HR platform company verifies its own MFA process. This review does not treat the auditor's opinion as a blanket guarantee for every supplier service. It connects the assurance evidence to the exact service in use and to the controls the customer still has to operate. The reviewer keeps the report and assessment notes with the supplier record so a later renewal can compare the same service boundary and unresolved items.

:::predict The payroll processor's Type II report covers its domestic payroll platform, but the HR platform also depends on a separate identity service omitted from scope. Can procurement treat the report as assurance for both services?
No. Record the report's stated scope and request suitable evidence for the identity service. Also review the period, exceptions and complementary user controls, then verify the customer-owned MFA control internally. An independent report supports conclusions only for the services and controls it actually covers.
:::

```oca-lab
{
  "id": "cissp-65-supplier-report-branch",
  "type": "branch",
  "title": "Review supplier assurance scope",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A payroll processor provides a SOC 2 Type II report covering its domestic payroll platform. Your HR platform also uses a separate identity service that the report omits. What is the appropriate assessment?",
      "choices": [
        {
          "label": "Treat the report as coverage for every service sold by the processor because both services share one supplier.",
          "verdict": "avoid",
          "outcome": "The assessment claims assurance beyond the report scope.",
          "explain": "A supplier relationship does not establish that an omitted service was examined. The scope statement must guide the conclusion."
        },
        {
          "label": "Record the scope gap and request assurance evidence for the identity service before extending the conclusion.",
          "verdict": "best",
          "outcome": "The supplier review matches evidence to the services actually used.",
          "explain": "The report's scope limits what its opinion supports. Evidence for the separate identity service is needed to assess that dependency.",
          "next": "controls"
        }
      ]
    },
    "controls": {
      "prompt": "The report lists customer-managed MFA as a complementary user entity control and includes one access review exception. What should the customer do next?",
      "choices": [
        {
          "label": "Assume the auditor tested the customer's MFA and close the exception because the overall opinion is unqualified.",
          "verdict": "avoid",
          "outcome": "A customer-owned control and a reported exception go unexamined.",
          "explain": "Complementary user controls remain the customer's responsibility. An overall opinion does not erase individual testing exceptions."
        },
        {
          "label": "Verify its own MFA process and ask the supplier for the exception's remediation status.",
          "verdict": "best",
          "outcome": "Both customer and supplier responsibilities receive follow-up.",
          "explain": "The customer must operate complementary controls, while the exception needs a status and impact review before the supplier assessment is complete."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a Type I report as proof of operation.** It covers design at one moment only.
- **Filing supplier SOC reports without reading them.** Exceptions and user entity controls matter.
- **Ignoring carved-out subservice organizations.** Part of the service may be outside the report.
- **Auditors who audit their own work.** Independence gives the audit its value.
- **Providing statements instead of system evidence.** Auditors need reliable, dated evidence.
- **Not tracking audit findings to closure.** Follow-up is part of the audit cycle.
:::

:::exam-lens Exam focus
- Distinguish internal, external and third-party audits and who relies on each.
- Describe the audit process, evidence quality and sampling.
- Compare SOC 1, SOC 2 and SOC 3, and Type I and Type II.
- Explain how to review a supplier's SOC report, including user entity controls and subservice organizations.
- Describe how to facilitate an audit effectively.
:::

## Summary

- An audit is independent, uses defined criteria and rests on sufficient, appropriate evidence.
- Internal, external and third-party audits serve different audiences.
- Sampling lets auditors test frequent controls efficiently.
- SOC 1 covers financial reporting controls, SOC 2 the Trust Services Criteria, SOC 3 a public summary.
- Type I assesses design at a point in time; Type II assesses operating effectiveness over a period.
- Read supplier reports for scope, period, exceptions, user entity controls and subservice organizations.
