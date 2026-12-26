---
id: cysa-l-4.1b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-4.1]
lang: en
title: "Vulnerability management metrics, SLAs and stakeholder engagement"
summary: "How to design remediation SLAs, choose and calculate vulnerability management metrics, build dashboards that drive action, and work with asset owners, vendors and leadership to keep remediation moving."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-24
    expect: ["patch management"]
  - url: https://csrc.nist.gov/glossary/term/key_performance_indicator
    title: "Key performance indicator (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["performance"]
  - url: https://csrc.nist.gov/glossary/term/service_level_agreement
    title: "Service level agreement (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["service level agreement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Six months into the hospital's new reporting, the CIO asks the vulnerability management lead to define formal remediation SLAs, put them into the IT service agreements, and present a dashboard at the monthly operations meeting. Team leads worry that the SLAs will be impossible to meet and that the dashboard will be used to blame them. The lead must design targets and metrics that are fair, measurable and lead to better security.
:::

## What you need to know

### Designing remediation SLAs

An SLA sets the maximum time to remediate a vulnerability, usually by risk level. A risk-based SLA considers:

- **Severity** (for example CVSS base score bands).
- **Exploitation**: vulnerabilities known to be exploited in the wild get the shortest deadlines.
- **Exposure**: internet-facing assets before internal ones.
- **Asset criticality**: systems with sensitive data or essential services first.

| Risk tier | Example criteria | Target |
|---|---|---|
| Emergency | Known exploited, internet-facing | 72 hours |
| Critical | CVSS 9.0+ or known exploited internal | 15 days |
| High | CVSS 7.0 to 8.9 | 30 days |
| Medium | CVSS 4.0 to 6.9 | 90 days |
| Low | Below 4.0 | Next maintenance cycle or accept |

Targets should be agreed with IT leadership and reflect real maintenance capacity; unrealistic SLAs lead to exceptions everywhere. Define clearly when the clock starts (first detection) and stops (verified fix by rescan).

### Metrics that matter

- **Mean time to remediate (MTTR)**: average days from detection to verified fix, by tier and team.
- **SLA attainment**: percentage of findings fixed within target.
- **Backlog age**: number of open findings by age band (0 to 30, 31 to 90, 90+ days).
- **Coverage**: percentage of assets in inventory that are scanned, and the share with authenticated scans.
- **Exception health**: number of active exceptions, overdue exceptions, and those without compensating controls.
- **Risk trend**: a weighted score (for example, findings times asset criticality) over time.
- **Patch latency**: days from vendor release to deployment for key platforms.

### Dashboards

Good dashboards show a few metrics, consistently, with trends and owners. Use team-level views so each owner sees their own work, and an executive view with overall trends. Avoid vanity metrics such as total scans run. Make data sources and definitions visible to build trust.

### Engaging stakeholders

- **Asset owners**: agree priorities, provide clear fix instructions and verify fixes promptly by rescanning.
- **Change management**: create standard, pre-approved changes for routine patching.
- **Vendors**: track vendor fix dates and escalate through contracts.
- **Leadership**: present decisions needed (budget, downtime, risk acceptance) rather than only problems.
- **Recognition**: highlight teams that improve.

### Exceptions process

Exceptions need a request with justification, compensating controls, risk owner sign-off, an expiry date and periodic review. Report exception counts openly; a growing exception list is itself a risk indicator.

### Benchmarks and context

Numbers mean more with context. Compare MTTR and SLA attainment over time for the same team rather than across very different teams; a team that maintains specialized medical equipment will never match a workstation team with automatic patching. Explain changes in scope when presenting trends: adding a new site to scanning raises open counts without any loss of security. When leadership asks how the organization compares to others, use industry reports carefully and focus on your own trend and risk.

### Linking metrics to risk decisions

Metrics are most useful when they lead to decisions: approving maintenance windows, funding automation, replacing unsupported systems, or accepting specific risks with eyes open. End each dashboard review with the decisions needed and record them, so the meeting produces actions and not only discussion.

## How it works in practice

```text
SLA policy v1 (approved by CIO)
  - Clock starts at first detection; stops at verified fix in rescan
  - Emergency 72h, Critical 15d, High 30d, Medium 90d
Monthly dashboard (operations meeting)
  Team        Open crit  SLA attain  MTTR crit  Overdue >90d  Exceptions (expired)
  Servers          4        88%        11 d          2              5 (0)
  Network          1        92%         9 d          0              2 (0)
  Clinical eng.    9        40%        48 d         14             12 (3)
  Web              0       100%         6 d          0              0 (0)
Actions
  - Clinical engineering: vendor meeting on device patch program; renew 3 expired exceptions
    with updated compensating controls or escalate to risk committee
  - Servers: standard change approved for monthly OS patching -> expected MTTR 8 d
```

Calculating MTTR for a team is simple once data is exported:

```text
MTTR (critical, Servers) = sum(fix_date - detect_date) / number_fixed
                         = (10 + 12 + 9 + 13) / 4 = 11 days
```

### Avoiding perverse incentives

If teams are judged only on counts, they may fix easy, low-risk items first. Weight metrics by risk, and track critical and exploited findings separately. If SLA misses lead to blame, teams will hide assets from scans; reward coverage and transparency.

### Improving over time

Review SLAs yearly. As automation improves (for example, automatic patching for workstations), targets can tighten. Share before-and-after results with leadership to justify investment in tools and staff.

### Communicating metric changes

When you change a metric definition, an SLA target or the scope of scanning, announce it before the next report and show the old and new numbers side by side for one period. Unexplained jumps in a dashboard damage trust quickly, while a short note keeps everyone reading the numbers the same way. Keep a change log for the dashboard itself, with the date and reason for each change.

Invite team leads to suggest improvements to the dashboard each quarter; metrics that owners helped design are far more likely to be trusted and used.

Record their suggestions and the decision taken.

Publish the agreed changes with the next monthly dashboard so everyone sees them.

### Worked example: interpreting a metric before changing an SLA

A monthly dashboard reports 40 open findings for clinical engineering, up from 25. At the same time, authenticated scan coverage increased from 62 percent to 91 percent because credentials were fixed for several device segments. The manager should show that scope change beside the count. The new total is important work, but comparing it with the previous month as if the same assets were measured would mislead the audience.

The team then separates the findings by risk tier, age, service importance, and exception status. Three critical findings affect devices with a vendor-controlled maintenance process. The asset owner confirms the next approved service window and provides the vendor's support reference. The vulnerability manager records a dated action plan, names the owner, and reviews whether existing isolation and monitoring controls are still in place. Any exception has an approver and expiry date. The dashboard can show that the items remain open while explaining the managed constraint.

Before proposing a tighter SLA, the manager reviews the clock definition and the team's recent verified remediation times. The clock begins at detection and stops after the fix is confirmed, not when a ticket is marked complete. Averages are shown with the count and age bands, because a small number of cases can make a mean look better or worse than the underlying queue. SLA attainment is paired with scan coverage so teams cannot appear successful by leaving assets unseen.

At the operations meeting, the manager asks for a vendor coordination decision and a recurring maintenance slot. The next report will show whether the slot reduced overdue risk and whether coverage remained high. If definitions or scope change, the dashboard notes the date and reason and presents one period of comparable old and new results.

:::predict A dashboard shows that the clinical engineering team's open findings rose after an authenticated scan reached previously unseen devices, while its average remediation time stayed stable; what should the manager explain?
Separate the coverage change from remediation performance, show the prior and expanded scope, and report verified risk by age and asset criticality. The higher count may reflect better visibility rather than worsening response, but newly discovered findings still need owners and prioritization. Keep definitions and measurement windows consistent, disclose how exceptions are counted, and avoid ranking unlike teams without context. Use the review to identify a decision, such as a vendor maintenance window or additional scanning support. Metrics should make risk and next actions clearer, not reward incomplete coverage.
:::

:::warning Common pitfalls
- **SLAs that ignore exploitation and exposure.**
- **Clocks that stop when a ticket is closed** instead of when a rescan confirms the fix.
- **Too many metrics** that nobody reads.
- **Dashboards used to blame teams**, leading to hidden assets.
- **Exceptions without expiry or review.**
:::

:::exam-lens Exam focus
- Design risk-based remediation SLAs.
- Calculate and interpret MTTR, SLA attainment, backlog age and coverage.
- Build dashboards and reports that drive action.
- Engage owners, vendors and leadership and manage exceptions.
:::

## Summary

- Base SLAs on severity, exploitation, exposure and asset criticality.
- Verify fixes by rescanning before stopping the clock.
- Track a few risk-weighted metrics with clear definitions.
- Use dashboards to support teams, not to blame them.
- Manage exceptions with owners, controls and expiry dates.
