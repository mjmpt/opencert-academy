---
id: crisc-l-2A4
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2A4]
title: "Building risk scenarios that survive a board review"
summary: "Shows how to build a structured risk scenario, evaluate it against likelihood and impact criteria, and use scenarios to explain IT risk to business owners."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect:
      - "risk scenario development and evaluation"
      - "evaluate threats, vulnerabilities, and risk to create information system risk scenarios"
  - url: https://www.isaca.org/resources/it-risk
    title: "IT Risk Resources (ISACA)"
    checked: 2027-01-01
    expect:
      - "the use of risk scenarios can enhance the risk management effort by helping the risk team understand and explain risk to business process owners and other stakeholders"
      - "the risk it framework fills the gap between generic risk management concepts and detailed it risk management"
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments"
    checked: 2027-01-01
    expect:
      - "risk assessments, carried out at all three tiers in the risk management hierarchy"
      - "providing senior leaders/executives with the information needed to determine appropriate courses of action in response to identified risks"
  - url: https://csrc.nist.gov/pubs/ir/8286/a/r1/final
    title: "NIST IR 8286A, Identifying and Estimating Cybersecurity Risk for ERM"
    checked: 2027-01-01
    expect:
      - "illustrate risk tolerance, risk appetite, and methods for determining risks in that context"
      - "additional detail regarding risk guidance, identification, and analysis"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Cedar Ridge University's payroll scenario

Cedar Ridge University pays 3,200 staff fortnightly through a managed payroll service. The risk register carries one entry for the service: "payroll payment fraud, high, high." When the audit committee asks what the rating means, the CIO reads the entry aloud and nothing else is written down. The committee asks which staff would miss a pay run, how long the university could operate, and what a response would cost. The risk manager rebuilds the entry as a scenario before the next meeting.

:::

## What a risk scenario contains

A risk scenario is a structured description of how a threat could act on an asset or process and what would happen next. It is more specific than a risk category and less certain than an event. "Ransomware" is a threat type. "Payroll interruption during the semester start" is a scenario. The difference is the path and the consequence.

A useful scenario answers six questions: who or what initiates the event, which condition or weakness allows it, what asset or business process is affected, what the immediate event is, what business consequence follows, and over what timeframe. Add an estimate of likelihood and impact after the description is clear. If the description is vague, the estimate will be vague too.

Scenarios also give the risk team a shared language with business owners. ISACA's IT risk resources say that scenarios strengthen the risk effort because they give the risk team a way to make risk clear to owners of business processes and to other stakeholders. The practical test is whether the payroll manager can read the scenario and recognize her process, her staff, and her deadline.

## From a weak entry to a decision-ready scenario

Cedar Ridge's original entry fails the six questions. Here is a rebuild step by step.

1. Actor and method: a financially motivated criminal group obtains a payroll administrator's credentials through a phishing message.
2. Condition: the administrator account can approve payment changes without a second approver, and the service provider's support account is not restricted by source address.
3. Event: the actor signs in, changes 40 bank account records, and submits a pay run change before the deadline.
4. Business consequence: 3,200 staff miss the pay run, the university faces a labor complaint and remediation costs, and the payroll team spends two weeks restoring records, so the following fortnightly run is missed as well.
5. Timeframe: the next pay run is four days away, and two weeks of recovery covers the run after it.
6. Evidence: the service provider reports two similar incidents in the sector and the university's own access review found shared credentials.

The table compares the old entry with the rebuilt one.

| Element | Original entry | Rebuilt scenario |
|---|---|---|
| Actor and path | Not stated | Phishing, stolen administrator credentials, provider support account |
| Affected process | Payroll service | Pay run for 3,200 staff before the semester start |
| Consequence | High | Late or missing pay, complaint, two weeks of remediation |
| Timeframe | Not stated | Four days to the next pay run |
| Evidence | None | Sector incidents, access review finding |

The rebuilt scenario is a description, not a prediction. It gives the committee enough detail to ask about controls: second approval, support account restrictions, monitoring of bank detail changes, and a tested fallback for an emergency pay run.

## Estimating likelihood and impact

Likelihood and impact need defined scales. Without them, two teams use "high" to mean different things and the scores cannot be compared. A simple frequency scale might define rare as less than once in ten years; unlikely as at least once in ten years but less than once in three; possible as at least once in three years but less than once a year; likely as at least once but less than three times a year; and almost certain as three or more times a year. The labels are less important than the definitions and the consistent use.

Impact should be expressed in business terms. For a university, the scale might combine hours of a critical service outage, number of people affected, dollar cost, regulatory or contractual exposure, and reputational effect. Write the thresholds down. "High" means little until it says that a pay run missed for more than one cycle reaches the high band.

Then estimate a range, not a single point. For Cedar Ridge, the team estimates a 10 to 25 percent chance of a successful credential attack in the next year, given the current control gaps, and an impact of 600,000 to 1,200,000 in remediation, overtime, and legal costs. The midpoint gives an expected loss of about 157,500 per year. The range is more honest and invites a sensitivity question: which assumption moves the number most?

## Evaluating scenarios against criteria

Risk evaluation is the process of comparing estimated risk with given risk criteria to determine its significance. That comparison is where a scenario becomes a decision. Cedar Ridge has a risk appetite statement that puts payroll continuity in the highest category and sets a tolerance of no more than one missed pay cycle. In this scenario the run four days away is missed and the following run is missed too, so the consequence exceeds that tolerance and cannot be accepted without treatment.

Evaluation should also consider velocity. A slow-moving risk gives the organization time to respond. A scenario that moves from credential theft to changed bank details in four days leaves little time for detection. Velocity is not a separate score in every framework, but it belongs in the narrative and in the treatment decision.

When several scenarios are compared, do not average away concentration. Three medium scenarios on the same payroll platform in the same week are not independent. Group them by asset and business process before the committee sees a total.

## Where scenario programs fail

The first failure is a label instead of a story. "Payment fraud, high" cannot be evaluated, monitored, or treated. If a business owner cannot describe what would happen, the scenario is not finished.

The second failure is worst-case only. A scenario that assumes every control fails and every loss is maximal gives the committee no way to compare options. Use a plausible path with stated assumptions.

The third failure is an estimate with no evidence or owner. A likelihood pulled from a vendor brochure is a guess. Record the source, the date, and the confidence, and assign a risk owner who can validate the assumptions and accept the residual risk.

## Keeping the scenario library current

A scenario library is a living asset. Review each scenario when the process, technology, or threat changes: a new service provider, a merger, a sector incident, a regulatory change, or a completed control project.

Version the scenarios and keep the old version. A committee that sees a rating move from high to medium should see which assumption changed: a new control, a lower likelihood estimate, or a corrected impact figure.

Use the scenarios in tabletop exercises and control testing. A scenario that predicts a pay run interruption gives the payroll team a concrete exercise: who calls the service provider, who approves an emergency payment file, and how staff are told.

:::predict A risk team writes the scenario "a cyber attack causes a major outage" and scores likelihood as high and impact as critical. The risk committee rejects the scenario and asks for more work. What is missing?

The scenario has no actor, path, asset, timeframe, or specific consequence. A committee cannot test a generic outage against controls or tolerance. The team should name a plausible path, the affected business process, the expected duration, and the evidence behind the estimate. The rating may stay high, but the committee will be able to see why and what would reduce it.

:::

:::exam-lens Writing risk scenarios that two teams can rate alike

A risk scenario is not a risk event, a risk category, or a risk rating, and the point is to describe a path that two teams can rate the same way. A scenario may describe a vague register entry, a rating that two teams cannot reproduce, or a scenario that ignores a dependency. The task is to write a plausible path with actor, condition, asset, consequence, and timeframe, then estimate likelihood and impact against defined criteria. Common confusions include treating the scenario as a forecast, using a single worst case for every decision, and comparing ratings produced from different scales. Another confusion is assuming that a scenario is complete once it has a score.

:::

:::warning A scenario library that no one reads

If scenarios live in a spreadsheet that only the risk team opens, they will not change a control or a response plan. Tie each scenario to a register entry, an owner, and at least one decision: a control project, a monitoring indicator, an exercise, or an accepted tolerance. A scenario with no decision attached is a writing exercise.

:::

## Back to Cedar Ridge's audit committee

The rebuilt payroll scenario reaches the committee with the six elements, the evidence, the range, and the owner. The committee sees that the next pay run is four days away and that the service provider's support account is reachable from the internet. It approves a second approver for bank detail changes, a restriction on the support account, and a tabletop exercise before the semester start.

The rating stays high until the controls are verified. The difference is that the committee now knows what the rating means, which assumptions would change it, and who is accountable for the next step.
