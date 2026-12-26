---
id: cissp-l-6.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-6.1]
lang: en
title: "Design and validate assessment, test and audit strategies"
summary: "How to plan internal, external and third-party assessments and audits: goals, scope, methods, independence, frequency and rules of engagement, so that testing produces evidence leaders can trust."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-25
    expect: ["information security testing"]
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
A payments company runs a lot of security testing, but nobody can say what it adds up to. The IT team runs a weekly vulnerability scan. A penetration test is bought every year from whichever firm is cheapest, with a scope chosen the week before. Internal audit reviews access controls when it has time. A large bank customer now demands evidence that the company's controls work, and the board asks the CISO: "What do we test, why, how often, and who checks the checkers?" The CISO must design an assessment, test and audit strategy that covers internal, external and third-party views, and that can itself be validated.
:::

## What you need to know

### Assessment, test and audit

These words overlap in daily use, but the differences matter.

| Activity | Purpose | Typical output |
|---|---|---|
| Test | Exercise a control or system to see how it behaves | Technical findings, such as open ports or exploitable flaws |
| Assessment | Determine whether controls are implemented correctly, operate as intended and meet requirements | Assessment report with findings and risk ratings |
| Audit | Independent examination against defined criteria, such as a standard, policy or contract | Formal opinion or report for management, regulators or customers |

NIST SP 800-115 covers technical testing methods. NIST SP 800-53A describes how to assess controls, using three methods: **examine** (review documents, configurations and records), **interview** (talk to people who run the controls) and **test** (exercise the control and observe the result).

### Starting from goals and risk

A strategy begins with questions, not tools. Which risks matter most? Which regulations, contracts and standards apply? What decisions will the results support: a go-live, an authorization, a customer contract, a board report? The answers decide scope, depth and frequency. High-risk systems, such as payment processing, deserve deeper and more frequent testing than a cafeteria menu site.

### Internal, external and third-party

| Type | Who performs it | Strengths | Limits |
|---|---|---|---|
| Internal | The organization's own staff (security team, internal audit) | Knows the environment; frequent; cheaper | Less independent; may share blind spots |
| External | Hired outside firm working for the organization | Independent skills and view; credibility | Cost; less context; limited time |
| Third-party | An independent party assessing for someone else, such as a customer's auditor, a certification body or a regulator | Highest independence for the relying party | Scope set by others; findings may be shared |

Many organizations combine all three: internal continuous testing, an external annual test, and third-party audits for certifications or customer assurance. Assessing **suppliers** is part of the same strategy: the company may itself be the third party auditing a vendor.

### Location: on-premises, cloud and hybrid

Assessments must follow the systems. On-premises systems allow direct testing. Cloud services follow a **shared responsibility** model: the customer tests what it controls (configurations, identities, applications) and relies on the provider's audit reports for the rest. Many providers publish rules for what customers may test without asking. Hybrid environments need both, plus the connections between them.

### Independence and objectivity

The value of a result depends on who produced it. People should not audit their own work. Internal audit usually reports to the audit committee of the board, not to the CIO, to protect its independence. External testers should be rotated or at least have their scope varied, so the same blind spots are not repeated every year.

### Rules of engagement

Every technical test needs written authorization before it starts. Rules of engagement state: scope (systems, addresses, applications), exclusions, testing windows, permitted techniques (for example, no denial of service), data handling, contacts for emergencies, and what happens if testers find evidence of a real attack. Testing without written permission can be illegal, even with good intentions.

### Frequency and triggers

Some tests run continuously (vulnerability scanning, configuration compliance checks), some periodically (annual penetration tests, quarterly access reviews) and some on triggers: a major change, a new system, a merger, or a serious incident.

### Validating the strategy

A strategy must itself be checked. Questions to ask: does testing cover all high-risk systems? Are findings fixed on time? Do different tests confirm each other? Are results reported to the people who make decisions? Internal audit or an external reviewer can assess the testing program like any other control.

## How it works in practice

### The payments company's test plan

```text
Asset / area                 Method                         Who            Frequency
Internet-facing systems      Authenticated vuln scan         Internal       Weekly
Payment application          Pen test (app + API)            External firm  Annual + major release
Cloud configuration          Posture checks vs baseline      Internal tool  Continuous
Access controls              Control assessment (examine,    Internal audit Semi-annual
                             interview, test)
Whole control environment    SOC 2 Type II examination       Independent    Annual
                                                             auditor
Key suppliers                Review SOC reports, questionnaires Vendor risk  Annual
Incident response            Tabletop exercise               Internal       Semi-annual
```

### Rules of engagement for the annual test

```text
Scope: payment app (prod-like staging), public APIs, two production web front ends
Out of scope: card processor connection, denial of service, social engineering
Window: 20:00 to 06:00 local time, weekdays
Contacts: CISO (primary), NOC (24x7), test lead (vendor)
Stop condition: evidence of real compromise -> stop, call CISO, preserve evidence
Data: no card data extracted; screenshots redacted; report encrypted
Authorization: signed by CIO and system owner before start
```

### Reporting to the board

The CISO reports coverage (which high-risk systems were tested), trends (findings by severity over time) and remediation performance (percentage fixed within target), not raw scanner counts.

:::predict An external assessor asks to include a production payment processor in a scheduled test, but the signed rules of engagement exclude that connection. What should the test lead do?
Keep the processor out of scope and stop any activity that could reach it. The signed rules define the authorized boundary, and a request from an assessor does not amend that authorization. The test lead should contact the named company sponsor and system owner, document the requested scope change, and obtain written approval from the required authorities before any revised work begins. The approval should state the systems, permitted methods, window, contacts, data handling, and stop conditions. If approval cannot be obtained before the scheduled window, continue only with the approved in-scope systems or reschedule the affected work. Notify the processor owner through the agreed channel if there is any uncertainty about observed traffic. Preserve test notes so that the report distinguishes a planned exclusion from a tested control. This protects service availability and makes the evidence defensible. After the assessment, compare actual activity with the authorized scope and record any deviation for management review.
:::

:::warning Common pitfalls
- **Testing without goals.** Tools and vendors chosen first produce results nobody needs.
- **Starting a test without written authorization.** It risks legal trouble and outages.
- **Letting people audit their own work.** Independence is what gives audit results weight.
- **Repeating the same scope every year.** Attackers do not respect last year's scope.
- **Ignoring cloud and suppliers.** Shared responsibility and vendor reports must be part of the plan.
- **Measuring activity instead of results.** Number of scans says little; time to fix says more.
:::

:::exam-lens Exam focus
- Distinguish tests, assessments and audits.
- Choose internal, external or third-party assessment for a need.
- Describe the examine, interview and test methods.
- List the contents of rules of engagement and why written authorization matters.
- Explain how to validate that an assessment strategy works.
:::

## Summary

- Start with risks, obligations and decisions, then choose scope, depth and frequency.
- Internal, external and third-party assessments give different independence and depth.
- NIST SP 800-53A assesses controls by examining, interviewing and testing.
- Cloud testing follows shared responsibility and provider rules.
- Rules of engagement and written authorization come before any technical test.
- The testing program itself needs review: coverage, timeliness and reporting.
