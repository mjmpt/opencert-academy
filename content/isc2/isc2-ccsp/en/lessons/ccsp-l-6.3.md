---
id: ccsp-l-6.3
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-6.3]
lang: en
title: "Audit processes and methodologies for the cloud"
summary: "How audits adapt to cloud environments: internal and external audit controls, assurance challenges of virtualization and cloud, SOC, SSAE and ISAE reports and scope restrictions, gap analysis, audit planning, ISMS, policies, stakeholders and highly regulated industries."
origin: ai-draft
sources:
  - url: https://www.iso.org/standard/27001
    title: "ISO/IEC 27001"
    checked: 2026-11-24
    expect: ["27001"]
  - url: https://cloudsecurityalliance.org/star
    title: "CSA STAR"
    checked: 2026-11-24
    expect: ["star"]
  - url: https://www.pcisecuritystandards.org/standards/
    title: "PCI Security Standards"
    checked: 2026-11-24
    expect: ["pci dss"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A listed insurance company runs claims in the cloud. Its external financial auditor needs assurance over IT general controls, the internal audit team plans a cloud security audit, and a regulator asks how the company audits a provider it cannot visit. The cloud security manager must help plan audits that work in the cloud: what evidence to use, how to read provider reports, and how to close gaps.
:::

## What you need to know

### Internal and external audit

- **Internal audit** is independent from management inside the organization and reports to the board or audit committee; it tests whether controls work and advises on improvement.
- **External audit** is performed by independent firms, for example financial statement auditors or certification bodies, and produces opinions, reports or certificates.

Both need evidence about controls that the organization operates and controls the provider operates.

### Assurance challenges of virtualization and cloud

Auditors cannot inspect provider data centers or hypervisors, infrastructure changes constantly, resources are short-lived, and responsibilities are shared. Solutions: rely on independent provider reports, collect customer-side evidence automatically (configuration exports, logs, policy-as-code results), test controls over time instead of once, and understand the shared responsibility split per service.

### Audit reports

| Report | Standard | Content |
|---|---|---|
| SOC 1 | SSAE 18 (US), ISAE 3402 (international) | Controls relevant to customers' financial reporting |
| SOC 2 | AICPA trust services criteria | Security, availability, processing integrity, confidentiality, privacy |
| SOC 3 | Same criteria as SOC 2 | Short public report |
| Type I / Type II | | Design at a point in time / operating effectiveness over a period |
| ISO/IEC 27001 certificate | ISO/IEC 27001 | Certified ISMS for a defined scope |
| CSA STAR | CCM | Cloud-specific self-assessment or third-party assessment |

**Scope restrictions**: reports cover defined services, locations and periods; **carve-outs** exclude subservice organizations; **complementary user entity controls** list what customers must do. Read these before relying on a report.

### Gap analysis

A **gap analysis** compares current controls with a target (a standard, a regulation, a baseline), using control analysis, baselines and **risk and control self-assessments**. It produces a list of gaps with risk ratings and remediation plans.

### Audit planning

Planning defines objectives, scope (systems, providers, locations, period), criteria (frameworks), approach (interviews, document review, testing, automated evidence), resources, timeline and reporting. In the cloud, include provider evidence collection early and agree with auditors which provider reports they accept.

### ISMS, controls and policies

An **information security management system (ISMS)** (for example per ISO/IEC 27001) provides the structure audits test: risk assessment, policies, controls, monitoring, internal audits and management review. Policies exist at several levels: **organizational** (overall security policy), **functional** (access control, encryption, incident response) and **cloud computing** policies (approved providers, data placement, account guardrails).

### Stakeholders and regulated industries

Involve stakeholders early: business owners, IT, provider managers, legal, compliance and auditors. Highly regulated industries add requirements: **NERC CIP** for the North American bulk electric system, **HIPAA and HITECH** for US health data, **PCI DSS** for card data, and sector supervisors for finance. A **distributed IT model** across countries means audits must consider multiple jurisdictions and their rules.

### Using automation as audit evidence

Auditors increasingly accept automated evidence when they can trust how it is produced: policy-as-code results, configuration exports from APIs, and continuous compliance dashboards. Agree with auditors how the tools work, who can change them, and how results are retained, and keep the scripts or tools under change control. Automated evidence covers every resource rather than a sample, which often finds gaps that manual sampling would miss. Keep human-reviewed evidence for controls that tools cannot see, such as access reviews and management approvals.

### A worked example: reading a report before trusting it
When a SOC 2 Type 2 report arrives from a provider, a reviewer should check four things before filing it. First, the period: twelve months is common, and a report ending a year ago leaves a gap that a bridge letter should cover. Second, the scope: which services and regions are included. Third, the exceptions: tested controls that failed, and the provider's response. Fourth, the complementary user entity controls, which list what the customer must do itself, such as reviewing user access. Those customer controls then go into the customer's own control set and audit plan.

## How it works in practice

The manager's support for the audits:

1. **Provider evidence**: SOC 1 Type II for the financial auditor (claims processing affects financial statements), SOC 2 Type II and ISO/IEC 27001 certificate for internal audit, mapped to the regions and services in use; CUECs extracted into the company's control set.
2. **Customer-side evidence**: automated monthly exports of IAM roles, MFA status, encryption settings, logging configuration and policy compliance; change tickets linked to infrastructure commits.
3. **Gap analysis** against the company's cloud security policy and ISO/IEC 27001: 11 gaps found (for example no quarterly access review for one SaaS, backup restore tests missing for two systems), each with an owner.
4. **Audit plan** for internal audit: scope claims platform and two SaaS services, period last 12 months, criteria company policy and CCM, testing samples of changes, access reviews and incidents.
5. **Regulator answer**: the company explains reliance on independent reports, its contractual right to audit and information, its own continuous monitoring, and its exit plan.

CUEC tracking extract:

```
Provider SOC 2 CUEC: "Customers are responsible for reviewing user access to their tenant at least quarterly."
Company control: AC-REV-03 quarterly SaaS access review
Status: implemented for 2 of 3 SaaS services -> gap G-07, owner: IAM lead, due 2026-12-31
```

### Continuous audit readiness

Instead of a yearly scramble, keep evidence flowing: dashboards of control status, automated exports stored in an evidence repository, and regular self-assessments. Auditors then test samples rather than chase screenshots.

:::predict Evidence check: An auditor receives a control report that covers the provider platform, but the customer operates identity approvals and key rotation. The report period ended before a recent service change. What evidence should the auditor seek?

Confirm the report scope, period, exceptions, and complementary customer controls, then request evidence for the customer responsibilities and the recent change. A provider report cannot establish that the customer completed its own approvals or that a later change remained within scope. Reconcile control owners across the shared responsibility model and inspect dated records for the gap after the report period. Document which conclusions are supported and which require additional assurance.
:::

:::warning Common pitfalls
- **Relying on a provider report without reading scope.** Your services or regions may be excluded.
- **Ignoring CUECs.** Provider controls depend on your controls. Implement them.
- **Point-in-time evidence only.** Cloud changes constantly. Use evidence over time.
- **Wrong report for the purpose.** Financial auditors need SOC 1; security reviews need SOC 2 or ISO.
- **No stakeholder involvement.** Audits stall. Engage owners early.
- **Forgetting sector rules.** Regulated industries add specific requirements.
:::

:::exam-lens Exam focus
- Distinguish internal and external audits and their use of cloud evidence.
- Explain assurance challenges of virtualization and cloud.
- Know SOC 1, 2, 3, Type I and II, SSAE, ISAE, scope restrictions and CUECs.
- Perform gap analysis and plan audits, using ISMS and policies.
- Recognize regulated-industry requirements such as NERC CIP, HIPAA, HITECH and PCI.
:::

## Summary

- Cloud audits combine provider reports with customer-side evidence.
- Read report scope, carve-outs and CUECs carefully.
- Gap analysis and audit planning structure the work.
- An ISMS and layered policies give auditors a framework to test.
- Continuous evidence makes audits faster and more reliable.
