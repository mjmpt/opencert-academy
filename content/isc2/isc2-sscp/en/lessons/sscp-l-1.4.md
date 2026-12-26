---
id: sscp-l-1.4
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.4]
lang: en
title: "Documenting and maintaining security controls"
summary: "Documented controls state purpose, owner, settings, evidence and review date. Undocumented settings drift, and drift turns approved controls into unknown risk. Control records link each requirement to the setting and the test that proves it works. Reviews are scheduled by risk and change, not only by the audit calendar. Records must be readable by a new administrator without oral tradition."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "NIST SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Computer Security Log Management"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
    title: "OWASP Logging Cheat Sheet (OWASP)"
    checked: 2026-12-10
    expect: ["Logging"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An auditor asks how the help desk enforces account lockout after repeated sign in failures. The lead technician says the setting was applied two years ago, but nobody can produce the standard, the screenshots, or the last test result, and a spot check finds three servers with different thresholds. The auditor records a finding about control documentation while the technician argues that the control works in practice. This lesson shows how to write control records that survive staff changes, prove intent, and catch drift before an auditor or an attacker does.
:::

## What you need to know

### What a complete control record contains

A useful control record answers six questions without help from the original author. What risk or requirement does the control address. Who owns it and who operates it day to day. What exact setting, rule or procedure is approved, including values and scope. How compliance is evidenced, such as a configuration export, log extract or test ticket. When it was last verified and when it is next due. What exceptions exist and who accepted them. That structure turns a vague claim such as lockout is enabled into a checkable statement: domain policy sets five failures in ten minutes, servers inherit the domain setting, evidence is a settings export plus a test account result, review is quarterly and the owner is the identity lead. Examiners favour stems where a control exists but cannot be proven or repeated. The fix is rarely a new product. It is a record complete enough for a successor to reproduce the setting and for an auditor to test it without interviewing the author.

### Linking requirements to settings and tests

Traceability connects three items that are often filed apart: the requirement, the implementation and the verification. A regulation or internal standard states the outcome needed. A standard or build sheet states the exact setting chosen for this environment. A test result proves the setting produces the outcome, for example a lockout test on a dummy account or a restore test on an isolated folder. Gaps appear when any link is missing. A requirement with no setting leaves engineers guessing. A setting with no test may look correct while a local override silently changes behaviour, exactly the drift the auditor found. A test with no requirement wastes effort on settings nobody asked for. Mapping the three links in a simple register lets the team answer audit questions quickly and lets a new hire see why a value was chosen. In exam stems, prefer the answer that completes the chain over the answer that merely asserts the control is present.

### Drift, exceptions and change records

Controls drift when local fixes, emergency changes and default resets alter approved settings without updating the record. Drift is normal in busy environments, which is why documented controls need detection. Periodic configuration exports compared with the approved baseline catch silent changes. Emergency changes still need a record, even if the paperwork is completed after the incident, because the next engineer must know whether the temporary setting is intended to stay. Exceptions belong in the same register with compensating measures, an owner and an expiry date. An exception without an expiry becomes permanent by neglect. Change records close the loop by linking each modification to a ticket, an approver and a test. When an auditor asks why a firewall rule exists, the register plus change record should answer without archaeology. Practitioners who keep that chain short and current spend audit week answering questions instead of hunting for screenshots.

### Review cycles and ownership

Reviews should be scheduled by risk and rate of change, with the calendar as a backstop rather than the only trigger. Internet facing rules, privileged access and payment paths deserve frequent checks. Stable internal settings may need yearly review. Event driven reviews matter just as much: a platform upgrade, a team restructure or a serious incident should prompt a control review even if the date is not due. Every control needs a named owner who can change the setting, accept an exception or retire the control when the risk disappears. Ownership without authority produces records nobody updates. Authority without ownership produces drift nobody notices. The exam tests this balance with stems about departing staff, orphaned rules and standards that cite retired products. The defensible answer names an owner, sets a review trigger, updates the record at change time, and keeps evidence where a successor can find it.

## How it works in practice

The help desk lead rewrites the lockout record to the six question standard and attaches evidence. The extract below is the finished register entry.

```text
Control record: account lockout after failed sign in
Requirement: identity standard section 3.2, limit online guessing attacks
Approved setting: 5 failures in 10 minutes locks account for 15 minutes
Scope: all domain joined servers and workstations, no local overrides
Owner: identity lead, operator: help desk lead
Evidence: policy export plus test on account testlock dated this month
Review: quarterly export comparison, and after any identity platform change
Exceptions: none current, last exception for legacy scanner expired in March
Change link: ticket CHG-2291 applied the setting, ticket CHG-2410 removed override

Spot check method each quarter:
  Export the effective setting from a sample of servers in each group.
  Compare values with the approved setting above, record differences.
  Re-test with the dummy account and file the result with the export.
```

The rewritten entry would have answered the auditor in minutes. Requirement, setting, scope, owner, evidence and review date are all present, and the spot check method shows how drift will be caught. Note the language about local overrides: the earlier failure was not bad intent but three servers that diverged quietly. Documentation standards prevent that divergence by making the approved value findable and the comparison routine. For exam stems, translate every documentation question into the six questions. If an option cannot name the owner, the evidence or the review trigger, it is describing oral tradition, not a maintained control.

### Comparison

| Record element | Weak version | Audit ready version |
| --- | --- | --- |
| Requirement | Lockout is required by policy | Identity standard section 3.2 with outcome stated |
| Setting | Lockout enabled | 5 failures in 10 minutes, 15 minute lock, scope listed |
| Evidence | Technician remembers applying it | Policy export plus dated test on a dummy account |
| Ownership | IT team | Named identity lead with a named operator |
| Review | When someone remembers | Quarterly comparison plus after platform changes |
| Exceptions | Verbal agreement with a vendor | Register entry with owner and expiry date |

Judge a control record by whether a successor can reproduce and test the setting from the record alone. Anything less is memory, not documentation.

:::predict The control register requires a weekly review. The analyst shows 12 completed reports for a quarter covering 13 scheduled reviews. What should the reviewer request before recording a failure?
Identify the missing week and request its dated review evidence or an approved exception. Report generation and review are separate events. Check the reviewer decision and follow-up for each sampled week.
:::

:::warning Common pitfalls
- Recording that a control is enabled without the approved values, scope or evidence.
- Keeping the requirement, the settings screenshots and the test results in separate unlinked tickets.
- Letting emergency changes stay undocumented after the incident ends.
- Granting exceptions verbally with no owner, compensating measure or expiry date.
- Reviewing only on the audit calendar while platforms and teams change around the control.
:::

:::exam-lens Exam focus
- Describe the six elements of a complete control record and spot the missing one in a stem.
- Link requirement, approved setting and verification evidence into one traceable chain.
- Detect configuration drift with baseline comparisons and change records.
- Manage exceptions with owners, compensating measures and expiry dates.
- Trigger reviews from risk and change events as well as the scheduled calendar.
:::

## Summary

- Documented controls state purpose, owner, settings, evidence and review date.
- Undocumented settings drift, and drift turns approved controls into unknown risk.
- Control records link each requirement to the setting and the test that proves it works.
- Reviews are scheduled by risk and change, not only by the audit calendar.
- Records must be readable by a new administrator without oral tradition.
