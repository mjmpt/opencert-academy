---
id: cysa-l-4.1
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-4.1]
lang: en
title: "Vulnerability management reporting and communication"
summary: "How to report vulnerability findings to different audiences, build action plans, handle inhibitors to remediation such as legacy systems and business constraints, and use metrics and service level agreements to track progress."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/service_level_agreement
    title: "Service level agreement (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["service level agreement"]
  - url: https://csrc.nist.gov/glossary/term/key_performance_indicator
    title: "Key performance indicator (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["performance"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-24
    expect: ["patch management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital's monthly vulnerability scan produces a 600-page PDF with 14,000 findings. It is emailed to all IT teams, and nothing changes: the server team says the list is unreadable, the clinical engineering team says its medical devices "cannot be patched", and the CIO asks a simple question nobody can answer: "Are we getting better or worse?" The vulnerability management lead must turn raw scan data into reports and plans that lead to action.
:::

## What you need to know

### Know the audience

| Audience | What they need |
|---|---|
| Executives and board | Trend of risk over time, top business risks, SLA compliance, decisions needed |
| IT and asset owners | Specific assets, vulnerabilities, fixes, deadlines, owners |
| Security team | Detailed findings, exploitability, threat intelligence context |
| Auditors and regulators | Evidence of process: policy, scans, remediation records, exceptions |
| Vendors | Specific product vulnerabilities and requests for fixes |

One report rarely fits all. Produce a short executive summary and detailed, filtered lists for each owner.

### Report contents

A useful vulnerability report includes:

- **Scope** and scan dates, including what was not scanned.
- **Prioritized findings**: severity (such as CVSS), exploitability (known exploited vulnerabilities, exploit availability), asset criticality and exposure (internet-facing or internal).
- **Affected hosts** with owners.
- **Recommended actions**: patch, configuration change, upgrade, compensating control.
- **Trends**: new, fixed and overdue findings since the last report.
- **Exceptions** and accepted risks with expiry dates.

### Action plans

An action plan turns findings into work: owner, action, target date, dependencies, change ticket and verification method. Group fixes by patch or configuration change rather than by individual finding; one update may close hundreds of findings.

### Inhibitors to remediation

| Inhibitor | Example | Response |
|---|---|---|
| Legacy systems | OS out of support | Isolate, compensating controls, replacement plan |
| Proprietary or vendor-controlled systems | Medical devices certified by the vendor | Vendor engagement, segmentation, monitoring |
| Business process interruption | No downtime allowed in operating theatres | Planned maintenance windows, redundancy |
| Service level agreements and contracts | Vendor contract forbids changes | Contract review, risk acceptance by owner |
| Organizational governance | Change approvals slow | Pre-approved standard changes for patches |
| Degrading functionality | Patch breaks an app | Testing, vendor fix, temporary exception |

When remediation is not possible, document a **risk acceptance** or **exception** signed by the asset owner, with compensating controls and an expiry date.

### Metrics, KPIs and SLAs

- **Remediation SLAs**: maximum days to fix by severity, for example critical in 15 days, high in 30.
- **Mean time to remediate (MTTR)** by severity and team.
- **SLA compliance rate**: percentage fixed within target.
- **Number of overdue critical findings** and their age.
- **Scan coverage**: percentage of assets scanned (authenticated where possible).
- **Exceptions count** and how many are past expiry.
- **Recurrence**: vulnerabilities that come back after being fixed.

**Key performance indicators** show whether the program meets its goals; choose a few that drive the right behavior.

### Working with vendors and third parties

Some fixes depend on vendors: firmware for network devices, patches for medical or industrial systems, updates to SaaS platforms. Track vendor-dependent findings separately with the vendor's committed date, escalate overdue items through account managers and contract terms, and record compensating controls meanwhile. Include vendor responsiveness in procurement decisions, so products with poor patch support are less likely to be chosen next time.

### Automating reports

Scanner platforms and ticketing systems can produce owner reports automatically: filter by asset tag, export to tickets, and update status when rescans confirm fixes. Automation reduces manual spreadsheet work and makes reports more timely and consistent.

## How it works in practice

The hospital's new reporting:

```text
Executive one-pager (monthly)
  - Critical findings on internet-facing systems: 12 -> 3 (target 0)
  - SLA compliance: critical 71% (target 95%), high 64% (target 90%)
  - Top risks: 4 medical device models on unsupported OS (segmented, vendor plan due Q2)
  - Decision needed: approve weekend maintenance window for imaging servers
Owner reports (weekly, from the scanner, filtered by owner tag)
  - Server team: 38 hosts need the November OS update -> one change ticket closes 4,100 findings
  - Web team: TLS configuration fixes on 6 sites
Exceptions register
  - Infusion pump fleet: vendor-controlled; compensating controls: isolated VLAN,
    allow-list firewall, IDS monitoring; owner: clinical engineering; expires 2027-03-31
```

### Communicating well

Keep reports short and consistent month to month, so trends are visible. Explain risk in business terms ("an attacker could reach patient records from the internet") rather than only CVSS scores. Highlight progress as well as problems; teams respond better to recognition than to long lists of failures. Agree definitions (what counts as "fixed", which assets are in scope) once and keep them stable.

### Feeding results back

Reporting should change the program itself: recurring findings point to weak build images or missing configuration management, slow fixes point to process problems, and scan gaps point to missing agents or credentials. Review these patterns quarterly with IT leadership.

### Quarterly reviews with owners

Hold a short quarterly review with each major asset owner. Walk through their overdue findings, exceptions about to expire and recurring problems, and agree the next quarter's priorities. These meetings build working relationships between security and IT teams, which often does more for remediation speed than any report. Record agreed actions and dates in the ticketing system and check them at the next review, so commitments are visible and followed up.

Share a short summary of each review with the CIO, highlighting agreed priorities and any decisions that need leadership support.

Keep the notes short and factual.

Store them with the owner's report so the history of agreements is easy to find.

### Worked example: translating scan output into an action plan

A hospital vulnerability report contains duplicate detections, old host names, and findings from clinical systems with different maintenance windows. The security analyst first validates that each asset is still active and maps it to the current owner. Duplicate records are grouped only when they refer to the same underlying issue on the same asset. The analyst retains the source export so the summary can be traced back to the scan evidence.

The operations lead needs work that can be scheduled. The analyst groups confirmed findings by owner and identifies which are internet-facing, which affect sensitive services, and which have known operational constraints recorded in the asset inventory. Each action includes the verified host, finding identifier, detection date, evidence link, proposed fix or assessment step, and a requested completion date based on the approved risk process. Where the scanner result needs manual validation, that is stated as a validation task instead of a confirmed exposure.

The executive view uses a few stable measures: critical findings by business service, overdue high-risk items, coverage gaps, and exceptions nearing expiry. It explains a change in scope if a new clinic or asset class was added since last month. Leadership sees the decision needed, such as a maintenance window or vendor escalation, while technical owners receive the details they need to act.

The analyst tracks each response in the ticketing system. A closed ticket is not counted as resolved until the agreed verification confirms the finding is gone or the exception is formally approved. The next report shows what changed, what remains, and who owns the next step. This makes the report a control loop rather than a monthly snapshot.

:::predict The monthly scan report shows 18 critical findings, but six belong to a retired asset group and four have approved exceptions; what should the analyst send to the operations lead?
Reconcile scope and exception status first, then send the owner a short list of verified, actionable findings with affected asset, evidence date, business relevance, recommended next step, and due date. Keep the executive summary focused on the remaining risk and decisions needed. Do not silently remove records: explain how retired assets and exceptions were treated so totals remain traceable. Ask the asset owner to confirm ownership for any uncertain system, and route risk acceptance to the authorized approver. A report should help its reader make a decision, not require them to interpret raw scanner rows.
:::

:::warning Common pitfalls
- **Sending raw scanner output** to everyone.
- **Reporting only CVSS** without exploitability and asset context.
- **No owners or dates** in action plans.
- **Permanent exceptions** with no expiry or compensating controls.
- **Metrics that reward closing easy findings** while critical ones age.
:::

:::exam-lens Exam focus
- Tailor vulnerability reports to executives, owners, auditors and vendors.
- Build action plans with owners, dates and verification.
- Identify inhibitors to remediation and choose responses, including risk acceptance.
- Use metrics, KPIs and SLAs such as MTTR and SLA compliance.
:::

## Summary

- Different audiences need different reports.
- Prioritize by exploitability, asset criticality and exposure, not CVSS alone.
- Action plans need owners, dates and verification.
- Document exceptions with compensating controls and expiry dates.
- Track a few clear KPIs over time.
