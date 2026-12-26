---
id: cgrc-l-6.2
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-6.2]
lang: en
title: "Determining system risk posture from findings, responses and mission context"
summary: "Posture expresses residual risk in mission terms, with trajectory. Only operating protection reduces exposure in the statement. Mission benefit and delay harm frame acceptability. Aging and expiry move posture between authorizations. Dated statements with triggers keep posture living."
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
:::brief Scenario
A city benefits agency must decide whether its case portal can operate for the next payment cycle. Assessment found three major deficiencies, all with response plans under way. Interim manual checks operate daily. The payment cycle cannot move to the legacy system, which was decommissioned last year. The authorizer asks for the system risk posture in plain terms: what is exposed, what protects residents now, what closes by when, and what happens if operation waits. Finding counts alone cannot answer those questions.
:::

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

## Explain posture with a dated evidence trail

A posture statement should let a reader distinguish current exposure from planned improvement. Start with the finding and affected service, then describe the protection that is operating now, the evidence period, the remaining uncertainty, and the trend since the last review. The coastal dispatch system has a documented configuration gap, a manual approval step, and an overdue vendor fix. Calling its posture “improving” because work is scheduled confuses intention with present protection. The statement can report both facts: the manual step is operating with sampled evidence, while the vendor correction remains late and the exposure continues for the affected interfaces.

Competing explanations for a rising event count require investigation before the posture changes. The increase could reflect worsening control performance, or improved reporting that surfaces events previously missed. Compare the event definition, collection coverage, reporting participation, severity, and rate of confirmed exceptions over the same period. If coverage expanded, explain that the raw count is not directly comparable and use a consistent measure where available. If the same population and method show more unresolved exceptions, treat that as a deterioration signal. Do not select whichever explanation supports the desired authorization outcome. Record the evidence that supports the interpretation and the uncertainty that remains.

Mission context affects whether residual risk is acceptable, but it does not make a control gap vanish. For dispatch, service interruption during a storm may have serious operational consequences. Keeping the service available may therefore have substantial benefit, while exposing dispatch credentials may create a different mission harm. Put both sides in the decision record. State who depends on the system, what functions are affected, what alternatives exist, and what would make continued operation unacceptable. A statement that only describes mission benefit can understate risk; a statement that only lists technical weaknesses can conceal the cost of delay. The accountable decision maker needs both.

An interim measure changes posture only within its demonstrated scope and duration. If a manual approval process covers emergency changes but not routine vendor maintenance, describe that gap. Evidence might include sampled tickets, approval records, exception handling, and supervisory review. Ask whether the process operated on nights and weekends, whether the approver had authority, and whether the record identifies the exact change. A control that exists on paper but is routinely bypassed should not be presented as reliable protection. If evidence is incomplete, call the uncertainty out and set a short review trigger rather than assigning unsupported assurance.

Posture is time-sensitive. Set triggers that require reassessment, such as a missed milestone, an expired interim measure, a material boundary change, or a trend in failures. Each trigger needs an owner and reporting route so the response does not depend on someone noticing a dashboard. If a trigger fires, update the dated statement, revisit assumptions, and determine whether the authorization conditions remain suitable. Preserve earlier versions so the trajectory is visible. A posture record that changes without an explanation makes governance harder; a record that never changes despite new evidence is equally untrustworthy.

:::predict Dispatch posture evidence: the manual approval control passed 18 sampled emergency changes but does not cover routine vendor maintenance; the vendor fix is 24 days late, and event reporting expanded to include two depots this month. How should the posture statement describe the evidence and trend?
State the verified protection and its emergency-only scope, disclose the overdue vendor fix and continuing maintenance exposure, and explain that the event count is not directly comparable because collection coverage expanded. Set a trigger to reassess using consistent coverage or new control evidence.
:::

```oca-lab
{
  "id": "cgrc-62-posture-review",
  "type": "branch",
  "start": "coverage",
  "nodes": {
    "coverage": {
      "prompt": "Event reports rose after two depots were added to collection. The vendor correction is late, and the manual approval process covers emergency changes only. What belongs in the dated posture statement?",
      "choices": [
        {
          "label": "Call posture improved because the manual process is documented and reports increased",
          "outcome": "The statement treats documentation and additional reporting as proof that exposure fell.",
          "verdict": "avoid",
          "explain": "A documented measure does not establish coverage of routine maintenance, and more reports may reflect broader collection."
        },
        {
          "label": "Report the verified emergency-only protection, disclose the overdue correction and maintenance gap, and qualify the count trend because coverage expanded",
          "next": "trigger",
          "outcome": "The statement separates demonstrated protection, continuing exposure and a measurement change.",
          "verdict": "best",
          "explain": "The evidence supports limited protection, while broader collection prevents a simple like-for-like interpretation of the count."
        }
      ]
    },
    "trigger": {
      "prompt": "A required monthly review finds the interim approval records missing for the latest period. What is the sound governance response?",
      "choices": [
        {
          "label": "Escalate the missed evidence trigger, assess current exposure, and update the posture and conditions using available facts",
          "outcome": "Governance can make a timely decision while the evidence gap is investigated.",
          "verdict": "best",
          "explain": "A missed review is itself relevant evidence and should prompt reassessment rather than silent continuation."
        },
        {
          "label": "Keep the prior posture until the next annual assessment to avoid reacting to one missing report",
          "outcome": "The authorization record remains based on evidence that is no longer current.",
          "verdict": "avoid",
          "explain": "A failed reporting condition removes the basis for assuming the interim measure operated during the period."
        }
      ]
    }
  },
  "title": "Report a change in risk posture"
}
```

:::warning Common pitfalls
- Reporting finding counts as if they were a risk posture.
- Crediting planned controls as operating protection.
- Ignoring aging items and expired acceptances in the picture.
- Omitting the harm of delay from the decision.
- Filing the posture statement without review triggers or dates.
:::

:::exam-lens Exam focus
- Determine posture from findings, operating protection, trajectory and mission context.
- Credit only evidenced operating compensating controls.
- Weigh operating now against delay and denial alternatives.
- Date the statement and attach review triggers and escalation paths.
:::

## Summary

- Posture expresses residual risk in mission terms, with trajectory.
- Only operating protection reduces exposure in the statement.
- Mission benefit and delay harm frame acceptability.
- Aging and expiry move posture between authorizations.
- Dated statements with triggers keep posture living.
