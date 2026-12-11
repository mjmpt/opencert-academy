---
id: cgrc-l-6.2
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-6.2]
lang: en
title: "Determining system risk posture from findings, responses and mission context"
summary: "['Posture expresses residual risk in mission terms, with trajectory.', 'Only operating protection reduces exposure in the statement.', 'Mission benefit and delay harm frame acceptability.', 'Aging and expiry move posture between authorizations.', 'Dated statements with triggers keep posture living.']"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "SP 800-39, Managing Information Security Risk (NIST)"
    checked: 2026-12-10
    expect: ["managing information security risk"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["assessing security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A city benefits agency must decide whether its case portal can operate for the next payment cycle. Assessment found three major deficiencies, all with response plans under way. Interim manual checks operate daily. The payment cycle cannot move to the legacy system, which was decommissioned last year. The authorizer asks for the system risk posture in plain terms: what is exposed, what protects residents now, what closes by when, and what happens if operation waits. Finding counts alone cannot answer those questions.

## What you need to know

### Posture combines exposure, protection and change

System risk posture is the current residual risk picture after protections and planned responses, expressed in mission terms. It weighs open findings by harm and exploitability, credits operating interim protections with evidence, and accounts for trajectory: risks closing on credible milestones weigh differently from stagnant items. Two systems with identical finding counts can hold opposite postures when one trends downward with funded fixes and the other accumulates aging exceptions.

### Interim protection changes posture only when it operates

Compensating controls reduce exposure only while they run, with owners, procedures and evidence. Manual checks that operate daily for the payment cycle materially change posture. Manual checks described in a plan do not. Posture statements distinguish protection operating now from protection promised, with verification evidence for the operating claims. Authorizers discount promised protection to zero, correctly, and exam answers should apply the same discount.

### Mission context decides acceptable posture

Posture acceptability depends on mission consequence and alternatives. A benefits portal that must pay residents this cycle, with daily manual reconciliation bounding errors, can carry a medium residual posture under conditions. The same posture for a discretionary analytics platform with a safe delay option would be indefensible. Authorizers weigh benefit of operating now against harm during remediation, including harm caused by delay itself. Posture statements that omit the delay alternative present half the decision.

### Posture is revisited on triggers, not filed

New findings, slipped milestones, expired interim protections and mission changes all move posture. Governance reviews keyed to those triggers keep the statement current between formal authorizations. Expired risk acceptance returns items to the authorizer automatically in mature programs, rather than waiting for someone to notice. A posture statement with a review date and named triggers behaves like a living control. Without them it becomes historical narrative within one quarter.

### Posture over time: trajectory and aging

Posture statements age at different rates for different findings. A high harm finding with a funded fix closing next quarter carries different weight from a medium finding that has slipped twice and carries no interim protection. Trajectory analysis examines milestone credibility, resource commitment and dependency risk, then ages items that governance has ignored. Programs that report posture as a static count hide the items most likely to become incidents.

Interim protection credibility needs staffing reality checks. Daily manual reconciliation protects the payment cycle while staffed and supervised. Overtime funded protection that expires next month supports posture today and endangers it at expiry. Posture statements should name protection expiry dates as review triggers, so governance revisits the picture before protection lapses. Authorizers read expiry aware statements as professional and expiry blind statements as optimistic.

Delay harm completes the posture picture in public sector missions. Benefits not paid, warehouses operating manually and clinics reverting to paper each carry measurable harm that belongs beside security residual risk. Including delay harm does not excuse weak protection. It allows proportionate decisions where operation under conditions harms residents less than shutdown. Exam posture questions test whether both sides of that ledger appear.

Objective 6.2 decision pattern: determine posture from open finding harm, operating interim protection, milestone trajectory and mission alternatives, including the harm of delay itself. Credit only evidenced protection operating today, discount promised controls to zero, surface aging items and expiring protections as triggers, and date the statement. Present all four authorizer decisions with enforceable conditions, owners, reporting cadence and automatic consequences, preserving dissent and assumptions in the decision record.

Two traps recur in posture stems. The first reports finding counts as risk posture without harm, protection or trajectory. The second presents only the proceed recommendation, hiding conditioned, narrowed and denial alternatives. Answers that weigh operating protection, aging, mission benefit and delay harm, then date the statement with triggers, give authorizers a posture they can actually decide on. Posture reviews should be rehearsed before authorizer meetings, with finding owners able to defend trajectory and protection expiry from evidence rather than optimism.

## How it works in practice

Determine the benefits portal posture for the payment cycle decision.

1. List open findings with harm, exposure and period impact in mission terms.
2. Credit only operating interim protections, with evidence and owners stated.
3. Assess trajectory from milestone credibility, aging and funded resources.
4. Compare operating now against delay alternatives, including harm from delay.
5. Issue a dated posture statement with review triggers and condition recommendations.

```text
POSTURE STATEMENT (excerpt)
Open exposure: 3 major findings, payment integrity and case privacy
Operating protection: Daily manual reconciliation, dual review on disbursements
Trajectory: Two findings close next quarter, one depends on procurement week 18
Delay alternative: Legacy system unavailable, residents unpaid this cycle
Posture: Medium residual with conditions, monthly reporting, review at week 10
Expiry trigger: Any missed milestone or reconciliation failure returns to authorizer
```

Determine the portal posture with trajectory explicit. List findings by harm, credit daily reconciliation with its staffing evidence, assess milestone credibility for the procurement dependent item, compare delay harm for unpaid residents, and issue a dated statement with triggers. The fence format shows the required elements in one page.

### Comparison

| Posture input | What it contributes | Common distortion |
| --- | --- | --- |
| Open findings | Harm and exposure today | Raw counts treated as risk |
| Interim protection | Exposure reduction now | Future tools credited early |
| Trajectory | Direction of risk | Milestone dates believed blindly |
| Alternatives | Cost of delay or denial | Only proceed option presented |

Counts are the trap in posture stems. Seven findings can describe a falling risk trend or a rising one. Strong answers state harm, operating protection, trajectory and alternatives, then date the statement. Weak answers report numbers and recommend proceeding or stopping without that context.

## Common pitfalls

- Reporting finding counts as if they were a risk posture.
- Crediting planned controls as operating protection.
- Ignoring aging items and expired acceptances in the picture.
- Omitting the harm of delay from the decision.
- Filing the posture statement without review triggers or dates.

## Exam focus

- Determine posture from findings, operating protection, trajectory and mission context.
- Credit only evidenced operating compensating controls.
- Weigh operating now against delay and denial alternatives.
- Date the statement and attach review triggers and escalation paths.

## Summary

- Posture expresses residual risk in mission terms, with trajectory.
- Only operating protection reduces exposure in the statement.
- Mission benefit and delay harm frame acceptability.
- Aging and expiry move posture between authorizations.
- Dated statements with triggers keep posture living.
