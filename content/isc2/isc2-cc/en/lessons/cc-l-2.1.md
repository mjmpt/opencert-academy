---
id: cc-l-2.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-2.1]
lang: en
title: "Planning governance, risk and compliance (GRC)"
summary: "How an organization plans governance, risk and compliance as one program: setting roles and scope, choosing a framework, mapping legal and contractual requirements to controls, assessing gaps, and tracking evidence for audits."
origin: ai-draft
sources:
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["cybersecurity framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-24
    expect: ["risk assessments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief New AI assistant triggers a GRC review across departments
A mid-sized online pharmacy faces three demands in the same quarter. A regulator announces an inspection of how patient prescriptions are protected. The card payment processor sends its yearly compliance form. And the board, after reading about a competitor's breach, asks: "How do we know we are secure enough?" Today, security, legal and IT each keep their own spreadsheets, and the same control is described three different ways. The new GRC analyst is asked to plan one program that answers all three.
:::

## Integrate governance, risk, and compliance into operations

### What GRC means

**GRC** stands for **governance, risk and compliance**. The three parts are planned together because they depend on each other:

- **Governance**: leadership sets direction, roles, policies and how decisions are made.
- **Risk management**: the organization identifies, assesses and treats risks within its appetite.
- **Compliance**: the organization meets its obligations from laws, regulations, contracts and its own policies, and can **prove** it.

Without governance, nobody owns risk decisions. Without risk management, compliance becomes box-ticking that may miss real threats. Without compliance, the organization may face fines, lost contracts or lawsuits even if it is quite secure.

### Step 1: scope and roles

A GRC plan starts by defining:

- **Scope**: which business units, systems, locations and data are in the program. The pharmacy might start with the online store, prescription database and payment flow.
- **Roles**: who is **accountable** (often a senior executive), who runs the program (CISO or GRC lead), who **owns** each risk and control, and who provides independent review (internal audit).
- **Governance bodies**: a steering committee or risk committee that meets regularly and makes decisions.

A simple **RACI** chart (responsible, accountable, consulted, informed) helps make roles clear.

### Step 2: obligations

The next step is a list of everything the organization must comply with:

- **Laws and regulations**: data protection law, health information rules, breach notification deadlines.
- **Contracts and industry standards**: the payment card industry data security standard, client contracts with security clauses.
- **Internal policies**: the organization's own rules, which are also obligations once approved.

Each obligation is broken into **requirements**, such as "encrypt prescription data at rest" or "report breaches within the legal deadline".

### Step 3: choose a framework and a control set

Rather than build controls separately for every obligation, the organization picks a **framework** and a **common control set**:

- The **NIST Cybersecurity Framework** gives a structure of outcomes under Govern, Identify, Protect, Detect, Respond and Recover.
- A control catalogue, such as ISO/IEC 27001 Annex A or NIST SP 800-53, gives specific controls.

Each requirement is **mapped** to one or more controls. One control often satisfies many obligations. For example, "MFA for all remote access" can satisfy the card standard, the health rules and a client contract at once. This is the main efficiency gain of GRC: **test once, comply many times**.

### Step 4: assess risk and gaps

- A **risk assessment** identifies the most important risks to prioritize.
- A **gap assessment** compares the current state of each control with the target. Controls can be missing, partial or in place but not documented.

The results go into a **risk register** and a **remediation plan** with owners and dates.

### Step 5: monitor, evidence and report

Compliance has to be shown, not just claimed. The program:

- Collects **evidence** for each control: screenshots, configuration exports, logs, signed policies, training records.
- Runs **control testing** on a schedule, by control owners or internal audit.
- Reports **metrics** to leadership, such as percentage of controls effective and number of high risks open.
- Prepares for **external audits** and assessments, such as a regulator's inspection.

### Continuous improvement

Threats, laws and the business change. A GRC program has a yearly cycle: review scope and obligations, update the risk assessment, retest controls and report. Major events, such as a new product or an incident, trigger an extra review.

### AI and GRC

New AI regulations and customer questions about AI use are new obligations. A GRC plan adds them like any other: list the requirements, map them to controls (an AI use policy, model inventory, human review), assess gaps and collect evidence.

### Third-party risk

Suppliers and cloud providers also create obligations and risks. A GRC program includes vendor assessments before contracts, security clauses and regular reviews of critical suppliers.

## Track exceptions, owners, and compliance evidence

The GRC analyst's plan:

```text
Scope (year 1): online store, prescription DB, payment flow, support desk
Roles: CEO accountable; CISO runs program; system owners own controls;
       internal audit tests twice a year; risk committee meets monthly
Obligations register:
  - Health data rules (regulator)      -> 18 requirements
  - Card industry standard (processor) -> 40 requirements
  - Data protection law                -> 12 requirements
  - Client contract clauses            -> 9 requirements
Common control set: 65 controls mapped to NIST CSF 2.0
  Example: C-12 "MFA on all remote and admin access"
           satisfies 6 requirements across 3 obligations
Gap assessment: 41 in place, 15 partial, 9 missing
Remediation: 24 items, owners and dates, tracked monthly
Evidence: shared repository per control, refreshed each quarter
```

### Answering the three demands

For the regulator, the analyst exports the controls mapped to health data rules with their evidence. For the payment processor, the same repository produces the card standard form. For the board, a one-page dashboard shows controls effective, top five risks and remediation progress. Three demands, one set of controls.

### What changed for the teams

Before, the IT team answered the same question about encryption three times a year in three formats. Now they keep one evidence item for control C-07 and refresh it each quarter. The time saved goes into fixing the 15 partial controls.

During a governance review of generative AI tools, assign a named business owner before approving any pilot. Record what data classifications the tool may process, whether vendor prompts are retained for model training, and which regulatory obligations apply to the output. Link every approved exception to an expiration date and a compensating control so risk decisions remain auditable. When teams share this evidence across legal, privacy, and security reviewers, GRC shifts from a slow annual hurdle to a practical decision process that keeps new technology inside agreed boundaries.

:::predict An organization passes its annual compliance audit, yet a new shadow AI tool leaks customer records. What gap does this illustrate?
Compliance verifies adherence to a specific baseline at a point in time, not complete protection against emerging risks and unapproved tools.
:::

:::warning Avoid treating compliance checklists as complete security
- **Treating compliance as security.** Passing an audit does not mean the organization is safe from the threats it faces.
- **Separate spreadsheets for each obligation**, repeating work and creating conflicting answers.
- **No named owners** for controls and risks.
- **Collecting evidence only before audits**, which makes it stale and stressful.
- **Forgetting contracts** when listing obligations.
:::

:::exam-lens Separate governance oversight from day-to-day execution
- Explain how governance, risk management and compliance relate.
- Describe the steps of planning a GRC program: scope and roles, obligations, framework and controls, assessment, monitoring.
- Explain control mapping and why one control can satisfy many requirements.
- Recognize the role of evidence, testing and reporting in compliance.

Key takeaways:

- GRC joins governance, risk management and compliance into one program.
- Start with scope, roles and a list of obligations.
- Map requirements to a common control set based on a framework.
- Assess risks and gaps, then remediate with owners and dates.
- Keep evidence current, test controls and report to leadership.
:::
