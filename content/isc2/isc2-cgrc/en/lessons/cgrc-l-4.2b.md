---
id: cgrc-l-4.2b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-4.2]
lang: en
title: "Implementation in operations: patching, access administration and change discipline"
summary: "Implemented controls decay without operating routines. Patching needs prioritization, emergency paths and verification. Account lifecycle must be timely and approved. Drift detection keeps live settings at baseline. Operating metrics expose erosion before audits do."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "SP 800-128, Guide for Security-Focused Configuration Management of Information Systems (NIST)"
    checked: 2026-12-10
    expect: ["configuration management"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["cis controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Six months after launch, a hospital portal passes its penetration test fixes but fails operations review. Patches wait for vendor windows that never align. Leaver accounts remain active for weeks. Configuration drift accumulates after emergency fixes. The controls were implemented once, yet daily operations erode them. The hospital needs operating routines that keep implemented controls effective between formal assessments.
:::

## What you need to know

### Implementation decays without operating routines

Controls need recurring operation: patch cycles, account lifecycle processing, configuration monitoring, log review and backup verification. Project implementation proves a control can work. Operations prove it keeps working. CGRC scenarios often describe a strong launch followed by quiet erosion. The correct response builds routines with owners, schedules and evidence, rather than repeating the original project.

Operating cadence should follow risk and change rate. Internet facing systems patch faster than isolated batch systems. Privileged accounts review more often than standard user lists. Document cadences in standards so assessors can test against stated values. Cadence gaps become findings when operations invent shorter cycles informally.

### Patch and vulnerability operations

Patch management connects vulnerability discovery to remediation or documented risk acceptance. Prioritization uses exploitability, exposure and impact, not severity score alone. Emergency paths exist for actively exploited flaws, with expedited testing and retrospective review. Unpatched items age into exceptions with compensating controls and escalation. Metrics such as overdue critical patch age reveal operating health to leadership.

Patch operations must include verification. Scan results, reboot completion and application smoke tests prove remediation. Failed patches need rollback plans. Exam scenarios that stop at patch available miss the operating duty to apply, verify and evidence the change.

### Access administration and drift control

Account administration processes joins, moves and removals with approvals and timely disablement. Periodic recertification catches privilege creep. Configuration drift detection compares live settings to baselines and tickets corrections. Emergency changes enter the same system retrospectively within defined windows. These routines produce the evidence assessors sample, so ticket quality matters as much as tooling.

Segregation in administration matters. The person requesting privileged access should not approve it, and administrators should not review their own activity. Break glass paths need logging and review. Operating routines that respect separation survive audits and reduce insider risk.

### Operating routines that stop control decay

Implementation decays predictably when operating routines are missing. The hospital portal passed launch scrutiny and then eroded: patches waited for aligning vendor windows, leaver accounts stayed active for weeks, and emergency fixes drifted configuration away from baseline. None of those failures required an attacker. They required only the absence of scheduled duties with owners and evidence. Operations is where controls prove durable or decorative.

Patch discipline connects discovery to verified remediation. Prioritization weighs exploitability and exposure beside severity, because an internet facing flaw with known exploitation outranks a higher scored flaw on an isolated batch host. Emergency paths compress testing without skipping verification, followed by retrospective review of the compression. Scan results, reboot completion and application smoke tests prove the fix landed. Patch available is a supply state, not a control outcome.

Account administration runs on authoritative events. Human resources joiner, mover and leaver signals should drive approvals, provisioning and timely disablement without depending on hallway knowledge. Periodic recertification catches privilege creep that event processing misses, with extra rigor for privileged access. Segregation matters inside the routine: requesters do not approve their own privilege, and administrators do not review their own activity. Break glass paths need logging and after the fact review.

Drift control closes the loop between approved state and live state. Baseline comparison reports ticket corrections for divergence, including divergence introduced by emergency fixes once the emergency passes. Monthly operating metrics to the system owner, with aging items visible, convert quiet erosion into managed work. Assessors sample exactly these routines, so ticket quality is control evidence, not administration trivia.

Objective 4.2 decision pattern: build controls into pipelines, golden images and identity integration, remove default credentials, manage secrets with rotation, and test the integrated set including failure cases before production. Operating routines for patching by exposure, account lifecycle from authoritative events, drift detection and privileged recertification keep implemented controls effective after launch. Handover of runbooks, alerts and evidence duties completes implementation, and options that end at deployment are incomplete.

Two traps recur in implementation stems. The first ends the sequence at deployment, leaving operations without runbooks, alerts or evidence routines. The second tests each control alone and declares readiness, missing the identity, logging and recovery interactions that fail under real conditions. Answers that build in pipelines, gate on integrated negative tests with a named go or no go authority, and complete operational handover are the complete implementations.

## How it works in practice

Install operating routines for patching, accounts and drift on the hospital portal.

1. Set patch cadences by exposure with emergency path and verification steps.
2. Automate joiner mover leaver flow from HR events with approval routing.
3. Enable drift detection against the approved baseline with ticketing.
4. Schedule privileged recertification and break glass review duties.
5. Report operating metrics monthly to the system owner with aging items.

```text
OPERATING ROUTINES (excerpt)
Patching: Critical internet facing 14 days, standard 30 days, emergency path documented
Accounts: HR trigger hourly, leaver disable same business day, mover review 5 days
Drift: Nightly baseline comparison, tickets auto created, 7 day correction SLA
Reviews: Privileged recertification monthly, break glass review weekly
Metrics: Overdue patches, active orphan accounts, drift ticket age
Owner: Operations manager, system owner accountable for escalations
```

Install the routines as a set. Set exposure based patch cadences with emergency paths and verification, automate lifecycle flow from HR events with approvals, enable drift detection with ticketing, schedule privileged recertification and break glass review, and report aging metrics monthly. Each routine needs a named owner and an evidence artifact assessors can sample.

### Comparison

| Routine | Cadence driver | Evidence |
| --- | --- | --- |
| Patching | Exposure and exploitability | Scan before and after with tickets |
| Account lifecycle | HR events and risk | Approval and disablement logs |
| Drift control | Change rate | Baseline comparison reports |
| Reviews | Privilege sensitivity | Recertification records |

The table links cadence drivers to evidence types. Exposure drives patching, HR events drive lifecycle processing, change rate drives drift checks and privilege sensitivity drives reviews. Stems that describe launch success followed by quiet failure are asking for operating routines, not a rebuild. Choose the option that schedules, owns and evidences the routine.

:::warning Common pitfalls
- Treating launch implementation as permanent effectiveness.
- Patching by severity score alone without exposure and verification.
- Leaving leaver accounts active while teams debate ownership.
- Allowing emergency fixes to bypass drift and change records forever.
- Letting administrators approve and review their own privileged access.
:::

:::exam-lens Exam focus
- Operate controls through scheduled routines with evidence.
- Prioritize patching by exposure and verify remediation.
- Drive account changes from authoritative HR events.
- Detect and ticket configuration drift against baselines.
:::


### Operating evidence distinguishes a missed cycle from a bad record

Consider a hospital patch register showing a critical server update as overdue for 41 days. The service owner says the scanner is stale because the server was patched during an emergency window. Two explanations fit the dashboard: the patch never completed, or the inventory and scan data did not refresh. Resolve the difference with the approved change ticket, package deployment result, reboot record, post-change scan and application health check. If deployment succeeded but the scan points to an old asset identifier, correct inventory mapping and document the evidence trail. If the reboot failed and the current scan still reports the vulnerable version, the control did not operate for that asset. Do not mark the item resolved from a ticket closure alone.

Account lifecycle evidence needs the same care. A terminated contractor remains in the directory, but HR says the person transferred to a different supplier. Compare the authoritative personnel status, sponsor approval, account owner and last authentication event. A transfer can explain a still-needed account, but it does not authorize an old role or remove the duty to recertify access. The resolution is an approved current sponsorship and least privilege, or prompt disablement. Record the decision and completion time in the identity workflow so the next reviewer can distinguish a valid transfer from a missed leaver action.

Operational metrics should preserve denominators and age. “Ninety percent patched” hides whether the remaining ten percent are isolated test servers or externally exposed systems. Report counts by severity, exposure, exception age and business owner. Pair a patch metric with verification failures and rollback rates. A falling backlog can otherwise reflect closed tickets rather than corrected systems. When metrics disagree, reconcile the source population and sample records before changing a risk conclusion. This is how daily administration becomes evidence of control operation rather than a dashboard decoration.

:::predict A critical patch ticket is closed, but the next authenticated scan still reports the vulnerable version on the same production host. What evidence should determine whether the patch control operated?
Use the deployment result, reboot status, current host identity and post-change scan to establish actual state. The closed ticket records workflow completion, not successful remediation. If the scan is stale, validate its timestamp and asset mapping, then collect a current scan. Keep the exception open until evidence shows the vulnerable version is removed or an authorized, time-bounded response is operating.
:::

## Summary

- Implemented controls decay without operating routines.
- Patching needs prioritization, emergency paths and verification.
- Account lifecycle must be timely and approved.
- Drift detection keeps live settings at baseline.
- Operating metrics expose erosion before audits do.
