---
id: cgrc-l-5.6
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-5.6]
lang: en
title: "Risk response plans: POA&M discipline and verification of fixes"
summary: "POA&M discipline turns findings into managed risk reduction. Owners, milestones and resources make plans credible. Aging triggers governance escalation. Interim controls carry risk during remediation. Retest evidence closes items, activity does not."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["assessing security and privacy controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "SP 800-39, Managing Information Security Risk (NIST)"
    checked: 2026-12-10
    expect: ["managing information security risk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A corrective action plan lists fourteen fixes with no owners for five. Two milestones slipped twice without escalation. A claimed fix for account reviews passes one sample ticket but fails the next quarter. Leadership asks whether the plan reduces risk or only documents intentions. The program manager must impose POA&M discipline: owners, milestones, interim controls, aging escalation and verification sampling.
:::

## What you need to know

### POA&M items are managed risk records

A plan of action and milestones, commonly called a POA&M, records each weakness with risk, planned actions, resources, milestones, interim compensating controls and completion criteria. It links assessment findings, authorizer conditions and monitoring discoveries in one register. Items without owners or dates are intentions, not plans. CGRC discipline keeps the register authoritative and current.

Prioritization follows risk and dependency. High risk items with feasible fixes move first. Long procurement items need interim controls and milestone checkpoints that prove progress. Closing items requires evidence under retest criteria agreed before work begins. That prevents declaring victory on activity completion.

### Aging and escalation

Aging items need scheduled escalation thresholds. Overdue milestones trigger added resources, scope changes or higher level risk acceptance. Repeated slips signal unrealistic planning or missing authority. Leadership reviews aging high risk items on a cadence matched to risk. Exam scenarios punish silent aging as surely as missing controls.

Exception expiry ties to POA&M status. When a milestone passes its approved date, the risk acceptance basis expires too. Renewal requires fresh decision, not administrative extension. Monitoring data on failed controls should update POA&M risk ratings as conditions change.

### Verification through retest

Fix verification resamples the population over a new operating period. One corrected ticket proves correction of a ticket, not operation of a fixed process. Retest scope matches finding scope: quarters, systems and strata. Failed retests reopen items with root cause review. Passed retests close items with evidence references retained for auditors.

Verification independence matters. Owners provide evidence, assessors or independent reviewers confirm. Self certification without sampling repeats the original failure. Build verification duties into assessment and monitoring plans so closure standards stay consistent.

### POA&M discipline: aging, interim risk and retest

The corrective plan lists fourteen fixes, five without owners, two milestones slipped twice without escalation, and a claimed account review fix that passes one ticket and fails the next quarter. The register documents intentions while risk stays put. POA&M discipline converts intentions into managed risk records: named owners, resources, dependency checked milestones, operating interim controls, completion criteria and verification resampling over new periods.

Aging rules make slippage visible at the right altitude. Thresholds with escalation owners and review cadence route repeated slips to authorizers while fresh risk acceptance remains an explicit option. Silent rescheduling is the failure mode aging rules exist to prevent. Exceptions that expire without renewal decisions transfer risk acceptance back to governance by default, which concentrates minds wonderfully during milestone reviews.

Interim controls protect the window between finding and fix. Weekly independent sampling for privileged reviews, enhanced monitoring, connection restrictions and manual approvals all operate today with effectiveness evidence. Fix dates protect nothing. Plans that name interim protection with owners and review duties give authorizers a truthful exposure statement for the remediation period. Exam options that offer future capabilities as present protection fail this distinction every time.

Verification closes items on evidence, not activity. Retesting across a new quarter sample proves the account review process now operates, while one corrected ticket proves only that someone can complete a ticket. Systemic findings need systemic resampling logic, with root cause notes when retests fail and items reopened honestly. Closure criteria stated at plan creation prevent the victory lap from replacing the test.

Objective 5.6 decision pattern: run every plan of action as an owned, dated, resourced risk record with interim protection operating during remediation and completion criteria stated at creation. Aging thresholds escalate slips to authorizers for fresh acceptance or intervention, and expired acceptances return automatically. Verify fixes by resampling new operating periods with systemic logic for systemic findings. One corrected ticket, activity completion or a favorable sample never closes an item.

Two traps recur in closure stems. The first closes items on activity completion or a single favorable artifact. The second lets milestones slip silently without escalation or fresh risk acceptance. Answers that resample new operating periods, reopen failures with root cause notes and escalate aging through named thresholds keep the register measuring risk reduction instead of documenting intentions. Interim protection reviews belong on the same cadence as milestone reviews, because protection that quietly expired leaves the remediation window naked while the register still claims coverage.

## How it works in practice

Clean up the POA&M register and verify two claimed fixes.

1. Assign owners, resources and feasible milestones to every open item.
2. Add interim controls and completion criteria per item.
3. Set aging thresholds with escalation owners and review cadence.
4. Retest the account review fix across a new quarter sample.
5. Close only items meeting criteria, reopen failures with root cause notes.

```text
POA&M REGISTER (excerpt)
Item: POAM-014 Privileged review approvals missing
Risk: High, interim weekly independent sampling operating
Milestones: Workflow gate day 30, training day 45, evidence period day 90
Verification: Resample next quarter, zero missing approvals required
Aging rule: Escalate to authorizer at first missed milestone
Item: POAM-019 Legacy logging gap, owner and expiry set, retest scheduled
```

Clean the register item by item. Assign owners, resources and feasible milestones to every open entry, add interim controls and completion criteria, set aging thresholds with escalation owners and cadence, retest claimed fixes across new operating periods, and close only items meeting criteria. Reopened failures carry root cause analysis back into planning.

### Comparison

| POA&M element | Discipline | Failure symptom |
| --- | --- | --- |
| Owner and resources | Named and funded | Team owned actions |
| Milestones | Dependency checked dates | Repeated silent slips |
| Interim controls | Operating protection now | Fix date as protection |
| Verification | New period resampling | One corrected ticket closes item |

The POA&M table contrasts disciplined elements with their failure symptoms. Team owned actions, silent slips, fix dates as protection and single ticket closures are the symptoms to name in review. When a stem asks whether a plan reduces risk, audit those four elements first. The answer is visible in the register long before the next assessment.

## Reviewing a corrective plan against evidence

At the monthly governance review, do not treat a green status field as proof of reduced risk. Read the finding, the affected boundary, the owner’s evidence, the interim protection, and the next milestone as one record. In the regional clinic case, the issue is not merely that the network change is late. The finding concerns a control that separates administrative access from clinical devices. The plan should state which locations and systems are affected, why the current configuration misses the requirement, who can approve the change, what resource is reserved, and when the organization will test the result. A date without an owner or a funded change window is a forecast, not a credible commitment.

Two explanations can fit an overdue milestone. A supplier delay may be outside the owner’s direct control, or the team may have failed to reserve staff and a maintenance window. The distinction matters because the response differs. Compare the purchase order and supplier delivery notice with the internal change calendar, staffing assignment, and prior milestone history. If the supplier has missed a confirmed date while internal prerequisites are complete, record the dependency, update the forecast, and escalate the residual exposure to the person who can accept or constrain it. If the internal prerequisites are absent, assign them explicitly instead of blaming the supplier. In either case, preserve the original date and explain the revision so the record shows the actual trajectory.

An interim control deserves credit only when evidence shows that it operates over the affected period. A supervisor’s promise to review access is weak evidence. A dated review record, a defined population, documented exceptions, and evidence that exceptions were resolved support a stronger conclusion. Ask who performs the review when that supervisor is absent, how late reviews are escalated, and whether the control covers every site in scope. If the evidence covers only the main clinic, state that limit; do not imply that the rural sites receive the same protection. Interim measures also need an end date or a trigger for renewal. Otherwise temporary risk acceptance can silently become permanent policy.

Closure is a separate decision from implementation. A change ticket marked complete proves that work was performed, but it does not prove that the finding is corrected. The verifier should use a suitable assessment method, inspect the changed configuration or sample operation, and record the result against the original requirement. When the check fails, keep the item open, describe the remaining gap, and revise the plan. When it passes, attach the evidence, identify the verifier, note the scope and date, and obtain the required review before closure. A successful retest on one system cannot close a finding that applies to several clinics unless the evidence justifies that sample or the remaining population is tested.

A useful review asks whether the plan is still the best response. A new dependency, a changed boundary, repeated missed dates, or an interim control failure can alter the risk even when the technical fix is unchanged. Escalation is not punishment for an owner. It gives governance a timely chance to add resources, narrow use, renew a temporary measure with justification, or reconsider the planned date. Keep the decision and its rationale in the same traceable record. This makes later review possible without relying on a meeting participant’s memory.

:::predict Ticket CG-184 is 41 days overdue: the supplier’s signed notice moved delivery by 30 days, the internal change window and staff are confirmed, and weekly access-review records cover only the main clinic although the finding includes three sites. What should the risk coordinator record and escalate before the next review?
Record the supplier dependency and revised forecast while preserving the original milestone, disclose that the interim review covers only one of three sites, and escalate the uncovered exposure for a decision on added protection or scope. Do not mark the item mitigated or closed from the delivery notice alone.
:::



:::warning Common pitfalls
- Keeping ownerless or dateless intentions in the register.
- Letting milestones slip without escalation or fresh risk acceptance.
- Closing fixes on activity completion rather than retest evidence.
- Sampling one favorable artifact to close a systemic finding.
- Forgetting interim controls during long remediation windows.
:::

:::exam-lens Exam focus
- Run POA&M items as owned, dated and resourced risk records.
- Escalate aging items and expire stale risk acceptance.
- Protect risk during remediation with interim controls.
- Verify fixes by resampling new operating periods.
:::

## Summary

- POA&M discipline turns findings into managed risk reduction.
- Owners, milestones and resources make plans credible.
- Aging triggers governance escalation.
- Interim controls carry risk during remediation.
- Retest evidence closes items, activity does not.
