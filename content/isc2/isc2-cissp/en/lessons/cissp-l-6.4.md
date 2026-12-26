---
id: cissp-l-6.4
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-6.4]
lang: en
title: "Analyze test output and generate reports"
summary: "Turning raw test results into decisions: validation of findings, risk-based prioritization, clear reports for different audiences, remediation tracking, exception handling and ethical disclosure."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-25
    expect: ["information security testing"]
  - url: https://csrc.nist.gov/glossary/term/vulnerability_assessment
    title: "Vulnerability assessment (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["vulnerability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An e-commerce company receives its annual penetration test report: 180 pages, 214 findings, most of them rated "medium" by the scanner the testers used. The CIO forwards it to the infrastructure team with one line: "Fix all of this." Three months later, 30 findings are closed, mostly the easy ones, while the one finding that allowed the testers to take over a payment administrator account is still open because it needs a code change. The CISO decides that the problem was not the test but what happened after it. Test output must be analyzed, prioritized by real risk, reported to the right people and tracked to closure, with exceptions handled formally.
:::

## What you need to know

### From raw output to findings

Test tools and testers produce raw output: scanner results, screenshots, logs, notes. Analysis turns this into validated findings.

1. **Validate**: confirm each result is real. Scanners report false positives; a manual check or a second tool confirms the issue.
2. **De-duplicate and group**: the same missing patch on 400 servers is one finding with 400 instances, not 400 findings.
3. **Find root causes**: many findings often share one cause, such as a missing patch process or a weak build image. Fixing the cause closes many findings and prevents new ones.
4. **Rate the risk**: combine technical severity with context.

### Prioritizing by risk

A severity score such as CVSS describes the technical characteristics of a vulnerability. Risk also depends on **context**:

- Is the asset exposed to the internet or isolated?
- What data or function does it hold?
- Is there a known exploit or active exploitation in the wild?
- Do compensating controls reduce the chance or impact?
- Does the finding form part of an **attack chain**, such as the testers' path to the payment administrator?

A "medium" finding on an internet-facing payment system with a public exploit may deserve more urgency than a "critical" finding on an isolated lab server.

### Writing reports for audiences

| Audience | Needs | Content |
|---|---|---|
| Executives and board | Business risk and decisions | Short summary, key risks in business terms, trends, decisions requested |
| Managers and system owners | What to fix and by when | Prioritized findings, owners, deadlines, resources needed |
| Technical teams | How to reproduce and fix | Evidence, affected assets, steps to reproduce, remediation guidance, retest criteria |

A good report states scope and method, so readers know what was not tested. NIST SP 800-115 treats reporting as a phase of its own, with mitigation recommendations, not just a list of problems.

### Remediation

Each finding gets an **owner**, a **target date** set by risk level, and a **status**. Common practice is a service level by severity, for example critical exposed issues within days and lower issues within weeks or months, as defined by policy. After a fix, the finding is **retested** before it is closed. Metrics such as mean time to remediate and percentage fixed within target show whether the process works.

### Exception handling

Some findings cannot be fixed by the target date: legacy systems, vendor dependencies, business constraints. An **exception** (or risk acceptance) process records:

- the finding and the reason it cannot be fixed now;
- compensating controls that reduce the risk;
- the residual risk and who accepts it (a manager with the authority to accept that level of risk, not the person who wants the exception);
- an **expiry date**, after which the exception must be reviewed.

Exceptions without expiry dates quietly become permanent risk.

### Ethical disclosure

Sometimes testing finds a vulnerability in a **third-party product**, not in the organization's own configuration. Ethical practice is **coordinated (responsible) disclosure**: report it privately to the vendor, give them reasonable time to fix it, and coordinate any public disclosure. Many vendors publish a vulnerability disclosure policy or a security contact. Testers must also follow the rules of engagement and the law: findings and data from testing are confidential and are shared only with the people authorized to receive them.

## How it works in practice

### Reworking the e-commerce report

```text
Raw: 214 scanner and tester findings
Step 1 validate:        31 false positives removed            -> 183
Step 2 group:           same issue on many hosts merged        -> 47 findings
Step 3 root cause:      29 of 47 trace to an outdated server build image
                        and a missing patch window for the web tier
Step 4 rate with context:
  F-01 attack chain: weak password reset + missing MFA on admin portal
       -> payment admin takeover. Internet-facing, payment data.  -> Critical, 7 days
  F-02 outdated TLS on internal reporting server, no sensitive data -> Low, 90 days
  ...
Root-cause fixes: new hardened build image, monthly patch window
```

### The executive summary, in four sentences

"Testers could take over a payment administrator account from the internet in under a day by chaining two weaknesses. We will fix this within seven days and add phishing-resistant MFA for all admin accounts. Most other findings come from an outdated server build, which we will replace this quarter. We request approval for two extra weeks of developer time."

### An exception record

```text
Finding: F-17 unsupported OS on warehouse label server (vendor app not certified on newer OS)
Compensating controls: isolated VLAN, inbound only from print queue server, EDR, daily log review
Residual risk: medium. Accepted by: VP Operations. Expires: 2027-06-30 (vendor upgrade due)
```

### Decide whether an exception is defensible

The payment team cannot complete a planned code change before the stated remediation date because the payment gateway vendor must certify the release. The finding remains open: the affected administrator function is internet-facing and its business impact is high. The service owner proposes an exception. The security analyst documents the dependency, the affected version, and the proposed temporary controls, including limiting the administrative route to an approved management path and reviewing its access logs. The authorized business risk owner evaluates the remaining exposure and records the decision with an expiry date tied to the vendor release window. The analyst does not close the original finding merely because the exception is approved. The record distinguishes remediation from temporary risk acceptance, and the follow-up date prompts review if the release slips. When the code change is installed, the team retests the original condition and closes the finding only after evidence shows the weakness is corrected. This keeps the report honest about both residual exposure and verified repair.

:::predict The payment administrator finding remains open because the vendor must certify the code change. The service owner proposes temporary access restrictions and log review. What makes this an acceptable exception record?
Record the reason, affected finding, compensating controls and residual risk. Obtain acceptance from a manager authorized for that risk, set an expiry date, and keep the finding open until a retest verifies the eventual fix. Approval documents a time-limited decision; it does not prove remediation. The report should show the exception owner and next review date beside its status. That lets management distinguish accepted residual risk from findings already retested and closed.
:::

:::warning Common pitfalls
- **Forwarding raw reports.** Unvalidated, ungrouped findings overwhelm teams and hide what matters.
- **Prioritizing by scanner score alone.** Context changes risk.
- **Fixing the easy items first.** Visible progress can hide critical open risks.
- **Closing findings without retest.** A fix that did not work is still a finding.
- **Exceptions without expiry or proper approval.** They turn into permanent, unowned risk.
- **Publishing a third-party flaw before the vendor can respond.** Use coordinated disclosure.
:::

:::exam-lens Exam focus
- Describe how to validate, group, root-cause and prioritize test results.
- Write findings and summaries suitable for executives, managers and technical staff.
- Explain remediation tracking, retesting and service levels.
- Describe exception handling: compensating controls, accountable approval and expiry.
- Explain ethical, coordinated disclosure of vulnerabilities in third-party products.
:::

## Summary

- Validate and group raw output before reporting it.
- Prioritize by risk: severity plus exposure, data, exploitability and attack chains.
- Tailor reports to executives, owners and technical teams.
- Assign owners and dates, retest fixes and track time to remediate.
- Exceptions need compensating controls, accountable approval and an expiry date.
- Report third-party product flaws through coordinated disclosure.
