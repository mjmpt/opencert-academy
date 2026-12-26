---
id: cissp-l-6.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-6.3]
lang: en
title: "Collect security process data"
summary: "Which technical and administrative data show whether security processes work: account management, management review and approval, KPIs and KRIs, backup verification, training and awareness, and disaster recovery and business continuity data."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/55/v1/final
    title: "SP 800-55 Vol. 1, Measurement Guide for Information Security (NIST)"
    checked: 2026-11-25
    expect: ["measurement"]
  - url: https://csrc.nist.gov/glossary/term/key_risk_indicator
    title: "Key risk indicator (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["risk indicator"]
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "SP 800-137, Information Security Continuous Monitoring (NIST)"
    checked: 2026-11-25
    expect: ["continuous monitoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new CISO at a logistics group inherits a monthly security report of 40 pages. It lists the number of blocked emails, the number of firewall rules and the number of antivirus updates. The audit committee chair asks three questions the report cannot answer: "Are leavers removed on time? Could we restore our systems if ransomware hit tonight? Are staff falling for phishing less than last year?" The CISO decides to rebuild the reporting around security **process** data: the evidence that controls work, collected on a schedule and turned into indicators leaders can act on.
:::

## What you need to know

### Why process data

Technical tests show weaknesses at a moment in time. Process data shows whether the routines that keep an organization secure are running: accounts are reviewed, backups are tested, people are trained, plans are exercised. NIST SP 800-55 describes how to build security measures, and NIST SP 800-137 describes **information security continuous monitoring**, which keeps this data flowing instead of collecting it once a year.

### Measures, metrics and indicators

- A **measure** is a raw value: 37 leavers last month; 35 disabled within one day.
- A **metric** combines measures into something meaningful: 95 percent of leavers disabled within one day.
- A **key performance indicator (KPI)** tracks how well a process performs against a target.
- A **key risk indicator (KRI)** signals that risk is rising, ideally before a loss occurs, such as a growing number of critical vulnerabilities past their fix date.

Good indicators are tied to goals, have a target or threshold, have an owner, are collected the same way each time and lead to decisions.

### Account management data

Data to collect: time from termination to account disablement, number of orphaned accounts, results of access reviews (how many entitlements removed), number of privileged accounts and their trend, and service accounts without owners. These show whether identity processes work.

### Management review and approval

Many controls rely on a person approving something: change requests, access requests, exceptions, risk acceptances. Process data shows whether approvals happen before the action, by the right person, and whether management reviews (such as quarterly security reviews or policy reviews) took place and produced decisions.

### Backup verification data

A backup that has never been restored is a hope, not a control. Collect: backup job success rates, the date and result of the last **test restore** for each critical system, achieved restore times compared with the recovery time objective, and whether offline or immutable copies exist and are tested.

### Training and awareness data

Collect completion rates for required training, by department; phishing simulation results (click rate and, more useful, report rate); time to report suspicious messages; and role-based training for admins and developers. Completion alone shows attendance, not behavior, so combine it with behavioral indicators.

### Disaster recovery and business continuity data

Collect: dates and results of DR tests and BC exercises, recovery times achieved against recovery time objectives (RTO), data loss against recovery point objectives (RPO), number of open action items from exercises, and how current each plan is (date of last review, contacts verified).

### Technical versus administrative data

| Data type | Examples | Typical source |
|---|---|---|
| Technical | Patch latency, vulnerability age, backup job results, log coverage | Tools: scanners, backup software, SIEM |
| Administrative | Training completion, review sign-offs, exception approvals, exercise reports | Workflow systems, HR, GRC tools, meeting records |

Both are needed: tools show what the systems do, records show what people do.

### Data quality and integrity

Indicators are only as good as the data behind them. Process data should come from systems of record where possible, not from spreadsheets that people fill in by hand before a meeting. Each indicator needs a written definition: what is counted, from which source, over which period and with which exclusions. If the definition changes, note it on the report so that a sudden jump is not mistaken for a real change. Protect the data too: logs and records used as evidence should be stored where the people being measured cannot edit them.

### From data to decisions

Every indicator should answer the question "so what?". When an indicator misses its target, the report states the cause, the action and the owner. When an indicator stays green for a long time, consider raising the target or replacing it with a more useful one. A short list of indicators that drive decisions is worth more than a long list that only fills pages.

### Continuous monitoring in practice

NIST describes continuous monitoring as maintaining ongoing awareness of security, vulnerabilities and threats to support risk decisions. In practice this means automating collection where possible, setting a frequency for each measure based on how fast it can change, and reviewing the results at fixed meetings where someone has the authority to act.

## How it works in practice

### The new audit committee dashboard

```text
Indicator                                         Type  Target      This quarter  Trend
Leavers disabled within 1 business day            KPI   >= 98%      91%           up
Orphaned accounts found in monthly reconciliation KRI   0           6             down
Critical vulns past 15-day fix target             KRI   <= 5        12            up (bad)
Critical systems with successful test restore     KPI   100%        80%           flat
  in last 90 days
Worst achieved restore time vs RTO (4 h)          KPI   <= 4 h      7 h           n/a
Phishing simulation report rate                   KPI   >= 60%      48%           up
Required training completion                      KPI   >= 95%      97%           flat
Open DR exercise actions older than 60 days       KRI   0           3             down
```

Each red item has an owner and a date. The 40-page report is reduced to this page plus short appendices.

### How the data is collected

- Identity platform exports leaver and reconciliation data automatically each month.
- Vulnerability management tool computes age past target daily.
- Backup team runs scheduled test restores and logs the result and duration.
- Awareness platform provides training and phishing data.
- DR coordinator records exercise results and actions in the GRC tool.

### Turning a dashboard row into a decision

The identity export lists 44 terminated workers for the quarter. The account platform shows that 39 were disabled within one business day, while five were disabled later. Before reporting a percentage, the analyst confirms that both systems use the same termination date, that service accounts are excluded consistently, and that the report covers the same quarter. The resulting measure is 39 of 44 within target, about 89 percent. That value is below the stated 98 percent target, so the owner checks the five delayed records for a shared cause. Three tickets waited for a manager approval after HR's notice, while two had stale identity records. The dashboard should show the missed target and a corrective action with an owner and due date. It should not label the process green because most accounts were handled promptly. Next quarter, the same definition and source systems let the committee tell whether the approval route and record correction changed the result.

:::predict The quarterly identity export shows 39 of 44 leavers disabled within one business day against a 98 percent target. What should the CISO report and request?
Report the defined result, about 89 percent, as below target. Validate the five delayed records, identify their causes, and assign corrective actions and an owner. Keep the denominator, time window and source definition visible so a later report can be compared consistently.
:::

```oca-lab
{
  "id": "cissp-63-process-measures-branch",
  "type": "branch",
  "title": "Interpret a security process indicator",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "The quarterly identity report lists 39 of 44 leavers disabled within one business day, against a 98 percent target. The source export and termination dates use the same quarter. What should the CISO present?",
      "choices": [
        {
          "label": "Report the measured result as below target, then review the five delayed records and assign an owner to corrective work.",
          "verdict": "best",
          "outcome": "The dashboard shows the control gap and a trackable response.",
          "explain": "The observed rate is about 89 percent, below the stated threshold. Reviewing the delayed cases can reveal process causes, while an owner makes follow-up actionable.",
          "next": "followup"
        },
        {
          "label": "Mark the indicator green because most accounts were disabled on time and omit the denominator.",
          "verdict": "avoid",
          "outcome": "The missed target and scope of the measure are hidden.",
          "explain": "A result below the published target remains below target. Removing the denominator also prevents readers from judging the population and comparing periods."
        }
      ]
    },
    "followup": {
      "prompt": "The review finds three delays awaiting manager approval and two stale HR records. What is the strongest next reporting step?",
      "choices": [
        {
          "label": "Replace the indicator with training completion because the identity rate is uncomfortable.",
          "verdict": "avoid",
          "outcome": "The original access lifecycle risk loses visibility.",
          "explain": "Changing the subject does not address the observed delays. Keep the measure defined and track the approval and record issues to resolution."
        },
        {
          "label": "Assign owners and due dates for the approval route and record correction, then recalculate next quarter with the same definition.",
          "verdict": "best",
          "outcome": "The committee can assess whether corrective work changes the result.",
          "explain": "Specific actions address both causes. Using the same sources, period and denominator definition preserves a meaningful trend."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Reporting activity counts.** Blocked emails and number of rules say little about control effectiveness.
- **Counting backups without restores.** Only test restores show recoverability.
- **Relying on training completion alone.** Measure behavior, such as reporting rates.
- **Indicators without targets or owners.** Numbers nobody owns do not change.
- **Changing how data is collected each quarter.** Trends become meaningless.
- **Collecting once a year.** Continuous monitoring catches drift early.
:::

:::exam-lens Exam focus
- Identify process data for account management, approvals, backups, training and DR/BC.
- Distinguish KPIs from KRIs and give examples of each.
- Explain why backup verification needs test restores.
- Relate process data to continuous monitoring and management decisions.
:::

## Summary

- Process data shows whether security routines actually run.
- KPIs track performance against targets; KRIs warn of rising risk.
- Account management, approvals, backups, training and DR/BC each produce key evidence.
- Test restores, not backup job logs, prove recoverability.
- Combine technical data from tools with administrative data from records.
- Report a few indicators with targets, owners and trends.
