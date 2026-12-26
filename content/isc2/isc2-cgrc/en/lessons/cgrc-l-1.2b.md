---
id: cgrc-l-1.2b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-1.2]
lang: en
title: "Program processes in depth: authorization, monitoring and exceptions"
summary: "Authorization is a conditional risk decision that must be maintained. Monitoring provides the current status that sustains authorization. Exceptions need interim protection and an end date. Independent assessment protects the authorizer decision. Material change weakens the old decision until reviewed."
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
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "SP 800-137, Information Security Continuous Monitoring (NIST)"
    checked: 2026-12-10
    expect: ["continuous monitoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A government contractor operates a case management system under a three year authorization. In month eight, the hosting provider changes regions and a major feature ships. Monitoring shows two controls failing repeatedly, yet the team plans to wait for the scheduled annual review. An exception approved last year has no expiry and no compensating control record. Leadership asks whether the authorization still means anything and what must happen now. The answer depends on keeping authorization, monitoring and exceptions connected.
:::

## What you need to know

### Authorization is a decision with conditions, not a certificate on a wall

Authorization to operate states that a system may operate with known risks under defined conditions. It rests on security categorization, control selection, implementation, assessment and a risk decision by an authorizing official or equivalent. Conditions can include remediation timelines, monitoring requirements and limits on data or connections. When the system, threat or environment changes materially, the basis for the decision weakens. CGRC work keeps the decision current rather than treating approval as permanent.

The assessor and the authorizer have different jobs. Assessors test controls and report results with independence. Authorizers weigh mission benefit against residual risk and accept or reject that risk. Merging those roles removes challenge. Exam scenarios test this separation when a project team wants to grade its own work or when schedule pressure asks the assessor to soften findings. Protect independence, document disagreements and let the authorizer decide.

### Continuous monitoring sustains the decision

Continuous monitoring tracks control status, vulnerabilities, incidents and changes so leaders see drift before the next formal review. NIST SP 800-37 Rev. 2 makes monitoring part of the authorization lifecycle, and SP 800-137 describes an approach for federal systems that other programs adapt. Monitoring outputs feed risk updates, assessment planning and exception reviews. A monitoring program needs defined metrics, reporting cadence and triggers that force action, not only dashboards.

Monitoring scope should follow risk. High impact systems and chronically failing controls need closer attention. Stable, well evidenced controls can be sampled on a longer cycle. That risk based approach keeps effort proportionate and defensible. In exam answers, monitoring that merely collects logs without decision triggers is incomplete. Name the metric, the threshold, the owner and the action that follows a breach of threshold.

### Exceptions need compensating controls and an end date

An exception, often called a POA&M item in federal contexts, records a known weakness, its risk, the planned correction and any interim compensating controls. Without compensating controls, risk sits exposed during the correction window. Without an end date, exceptions become permanent acceptance by neglect. Aging exceptions should escalate, gain resources or trigger scope changes. Auditors sample exceptions precisely because they reveal how governance handles bad news.

Compensating controls must address the same risk by another path. Network restriction can compensate for delayed patching on an isolated segment, for example, while a promise to patch soon compensates for nothing. Record effectiveness evidence for compensating controls too. When a scenario offers an exception with no owner, no milestone and no interim protection, the correct action is to build that record and escalate resources or risk acceptance.

### Authorization days: what changes force a revisit

An authorization is a risk decision with conditions and a period, not a permanent badge. The hosting region change and the major feature release in this scenario both alter the facts the original decision rested on. Monitoring that shows two controls failing repeatedly is evidence that the decision basis has moved. Waiting for the annual review treats the calendar as more important than the evidence. The program response is prompt impact review, authorizer briefing and scoped reassessment of the changed areas.

Exceptions are part of the same loop. An exception without expiry, compensating controls or an owner is not a risk decision, it is a forgotten problem. Each exception should state the weakness it covers, the protection operating in the meantime, the milestone that removes it and the date it expires or returns for fresh acceptance. When that record is missing, the authorizer no longer knows what risk the authorization actually covers.

Independence keeps the loop credible. The team that built the case management system can supply facts and options, but assessors test claims and the authorizer accepts residual risk. Collapsing those roles produces approvals that look complete and mean little. Exam stems signal the collapse with phrases such as the project approved its own exception. The correct response separates the roles and records who challenged the claim.

Objective 1.2 decision pattern: keep authorization, monitoring and exceptions connected as one lifecycle. When a stem describes a material change, repeated control failure or an aging exception, the strong answer triggers impact review and authorizer briefing now, rather than waiting for a scheduled milestone. Separate policy intent, measurable standards, procedures and operating evidence whenever artifacts are mixed, and always attach an owner, an interim protection and an end date to exceptions.

## How it works in practice

Rebuild the authorization file after the hosting and feature changes.

1. Log both changes as material and open impact reviews for affected controls.
2. Refresh monitoring metrics for the two failing controls and set action thresholds.
3. Rewrite the open exception with compensating controls, milestones and an expiry date.
4. Brief the authorizer with residual risk and options, including a narrowed authorization.
5. Schedule reassessment of changed areas before the annual review date.

```text
EXCEPTION RECORD (POA&M style)
Weakness: Privileged session timeout not enforced after region move
Risk: Medium, internal users only, segment restricted
Compensating control: Jump host with session recording, weekly review
Milestone: Vendor fix validated in test by sprint 14
Owner: System owner, identity lead supporting
Expiry: 90 days, escalate to authorizer if missed
Residual risk accepted by: Authorizing official signature and date
```

Rebuild the authorization file in dependency order. Log the region change and the feature release as material changes, open impact reviews for affected controls, and refresh monitoring for the two failing controls with action thresholds. Rewrite the open exception with compensating controls and an expiry date, then brief the authorizer with residual risk and the option of a narrowed authorization. Schedule reassessment of changed areas now, not at the annual review.

### Comparison

| Process | Output | Failure mode |
| --- | --- | --- |
| Authorization | Risk decision with conditions | Approval treated as permanent |
| Monitoring | Current control and risk status | Dashboards with no action triggers |
| Exception | Weakness, plan and interim protection | Open ended items with no owner |

Read the table as a health check for any authorization you inherit. If the approval has no conditions, monitoring has no triggers, or exceptions have no owners, the file is describing a past decision rather than a living one. Those three gaps predict most authorization findings. Fixing them in the file, with dates and names, is the practical skill this lesson is building.

:::warning Common pitfalls
- Waiting for the annual review after a material change. Reassess changed areas promptly.
- Letting implementers assess and approve their own systems without independent challenge.
- Recording an exception with a future fix date as the only protection. Add compensating controls.
- Collecting monitoring data that nobody reviews or acts on.
- Allowing exceptions to age silently past their expiry dates.
:::

:::exam-lens Exam focus
- Keep authorization, monitoring and exceptions connected across the lifecycle.
- Separate assessor independence from authorizer risk acceptance.
- Require compensating controls, owners, milestones and expiry for exceptions.
- Trigger reassessment and authorizer review on material change.
:::

## Summary

- Authorization is a conditional risk decision that must be maintained.
- Monitoring provides the current status that sustains authorization.
- Exceptions need interim protection and an end date.
- Independent assessment protects the authorizer decision.
- Material change weakens the old decision until reviewed.

:::predict A hosting region change and major feature release occurred while two controls repeatedly fail and an exception has no expiry. What should the system team do now?
Notify the authorizer of material changes and recurring failures, reassess control status and authorization conditions, and replace the unbounded exception with an approved, time-limited decision.
:::
