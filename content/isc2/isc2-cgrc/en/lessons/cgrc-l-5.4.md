---
id: cgrc-l-5.4
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-5.4]
lang: en
title: "Reviewing the initial report and planning risk responses"
summary: "['Fact adjudication and risk response are separate tracks.', 'Responses need owners, feasible milestones and interim controls.', 'Root cause fixes prevent relapse.', 'Residual risk statements support authorizer decisions.', 'Missed milestones escalate through governance.']"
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
## Scenario

Owners dispute two findings and accept five. The accepted findings need corrective actions, but dates in the draft plan precede procurement lead times. One accepted risk has no compensating control. The authorizer will review the initial report next week. The security manager must turn adjudicated findings into a risk response plan with owners, milestones, interim protections and residual risk statements.

## What you need to know

### Review separates factual disputes from risk acceptance

Report review has two tracks. Factual disputes challenge observations or evidence with proof. Risk responses accept findings and plan correction or mitigation. Mixing the tracks lets teams argue facts to avoid ownership. Adjudication settles facts first. Response planning then assigns owners, actions, dates and interim controls for accepted gaps. Exam scenarios reward that sequence.

Owner responses should address each finding explicitly: agree and correct, agree and accept risk with authority, or disagree with evidence. Silence on a finding is not agreement. Response plans inherit finding identifiers so tracking stays traceable. Authorizers review the complete response set, including disagreements that remain unresolved.

### Corrective actions need milestones and interim protection

A corrective action states the fix, owner, milestone dates, resources and verification method. Interim compensating controls protect during remediation windows. Milestones should respect procurement and dependency reality from implementation strategy. Fantasy dates destroy plan credibility and push teams toward cosmetic fixes.

Root cause matters. Missing approvals may reflect unclear duties rather than individual error. Corrective actions that only retrain individuals will relapse. Fix process design, tooling defaults or staffing where root causes live. Verification plans test the fixed process over a new operating period, not a single corrected ticket.

### Residual risk statements for decision makers

Each response ends with residual risk after planned actions and interim controls. Authorizers need that statement to decide operation during remediation. Residual statements should name what remains exposed, for how long and under whose acceptance. Vague promises to remediate reduce nothing today.

Aging responses escalate through governance. Missed milestones trigger resource decisions, scope reductions or risk reacceptance at higher authority. Response plans link to exception records so plans and risk acceptance stay synchronized.

### Review outcomes become funded response plans

The initial report review accepts five findings and disputes two. Acceptance is only the doorway. Each accepted finding needs an accountable owner, a fix, dependency checked milestones, resources and interim protection while remediation runs. Dates that precede procurement lead times are wishes, not plans. One accepted risk has no compensating control at all, which the authorizer will read as unmanaged exposure during the remediation window.

Factual disputes and risk acceptance must stay separate. Adjudication settles what happened against criteria and period evidence. Response planning decides what to do about agreed facts: correct, accept with conditions, transfer where appropriate or avoid by removing exposure. Owners who relitigate facts to avoid ownership delay both tracks. Freeze finding facts first, then plan responses in the open with residual risk stated per item.

Interim controls carry the risk that fixes cannot yet remove. Independent sampling of privileged reviews, enhanced logging, restricted connections or manual approvals can operate today with evidence duties attached. Future tool purchases belong in milestones. The authorizer decision during remediation rests on interim state, so plans that offer a fix date as protection misstate the exposure for the entire window.

Residual risk statements translate findings into decision language. For each item, state exposure during remediation, protection operating now, milestone confidence and escalation triggers on misses. Link plans to exception records so aging items resurface at governance forums instead of sleeping in a tracker. Response plans that name owners, dates, resources and interim protection survive authorizer review. Intention lists do not.

Objective 5.4 decision pattern: adjudicate facts first, then convert accepted findings into response plans with named owners, resources, dependency checked milestones, operating interim protections and residual risk statements in mission terms. Future purchases never count as interim protection, and symptom fixes without root cause work reopen at retest. Link plans to exception records with escalation triggers on misses, and verify every fix over a new operating period before closure.

Two traps recur in response planning stems. The first writes corrective intentions without owners, dates, resources or interim protection. The second accepts future purchases as present compensating controls. Answers that freeze adjudicated facts, fund dependency checked milestones, operate interim protections now and state residual risk per finding give authorizers a decision they can defend during the remediation window.

## How it works in practice

Convert adjudicated findings into a credible risk response plan.

1. Adjudicate factual disputes with evidence and freeze finding facts.
2. Assign each accepted finding an owner, fix, milestones and resources.
3. Add interim compensating controls with effectiveness evidence duties.
4. State residual risk per finding for authorizer review.
5. Link plans to exception records with escalation triggers on misses.

```text
RISK RESPONSE PLAN (excerpt)
F-03 Missing approvals in privileged reviews
  Root cause: Approval duty unclear in ticketing workflow
  Fix: Workflow gate plus owner training, milestone day 30
  Interim control: Weekly independent sample review by security
  Residual risk: Medium until gate operates for one quarter
  Verification: Resample next quarter approvals, target zero missing
F-07 Legacy logging gap: Owner named, POA&M linked, expiry set
```

Convert adjudicated findings into the response plan. Freeze facts after adjudication, assign owners with fixes, milestones and resources per finding, add operating interim controls with effectiveness evidence duties, state residual risk per item, and link everything to exception records with escalation triggers. Date checks against procurement and dependency reality before the authorizer meeting.

### Comparison

| Response element | Must contain | Weak version |
| --- | --- | --- |
| Ownership | Named accountable owner | Team responsibility |
| Milestones | Dated, dependency checked | Fix soon |
| Interim protection | Operating compensating control | Plan to buy tool |
| Residual risk | Exposure during remediation | No statement |

The response elements table contrasts required content with weak versions that authorizers reject. Team responsibility, fix soon dates and future tools as protection are the recurring weak forms. Exam answers that supply named ownership, feasible milestones and present interim protection are the credible plans. Verify fixes over new operating periods before closing anything.

Root cause analysis deserves its own line in every accepted finding plan. Symptom fixes for approval failures that ignore workload, tooling or training causes will reopen at retest and consume the credibility the response plan was meant to build. Add a root cause statement, the systemic check that looks for sibling processes with the same weakness, and the verification sample that would expose recurrence. Authorizers fund credible plans, and credibility comes from causes addressed rather than activities announced.

## Common pitfalls

- Arguing facts to avoid accepting ownership of valid findings.
- Writing corrective actions without owners, dates or resources.
- Promising future tools as interim protection.
- Fixing symptoms while root process causes remain.
- Letting missed milestones pass without escalation.

## Exam focus

- Adjudicate facts before planning responses.
- Require owners, milestones, resources and interim controls.
- State residual risk during the remediation window.
- Verify fixes over new operating periods.

## Summary

- Fact adjudication and risk response are separate tracks.
- Responses need owners, feasible milestones and interim controls.
- Root cause fixes prevent relapse.
- Residual risk statements support authorizer decisions.
- Missed milestones escalate through governance.
