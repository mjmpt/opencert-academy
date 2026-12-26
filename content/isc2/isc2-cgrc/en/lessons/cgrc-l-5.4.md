---
id: cgrc-l-5.4
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-5.4]
lang: en
title: "Reviewing the initial report and planning risk responses"
summary: "Fact adjudication and risk response are separate tracks. Responses need owners, feasible milestones and interim controls. Root cause fixes prevent relapse. Residual risk statements support authorizer decisions. Missed milestones escalate through governance."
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
Owners dispute two findings and accept five. The accepted findings need corrective actions, but dates in the draft plan precede procurement lead times. One accepted risk has no compensating control. The authorizer will review the initial report next week. The security manager must turn adjudicated findings into a risk response plan with owners, milestones, interim protections and residual risk statements.
:::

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

:::warning Common pitfalls
- Arguing facts to avoid accepting ownership of valid findings.
- Writing corrective actions without owners, dates or resources.
- Promising future tools as interim protection.
- Fixing symptoms while root process causes remain.
- Letting missed milestones pass without escalation.
:::

:::exam-lens Exam focus
- Adjudicate facts before planning responses.
- Require owners, milestones, resources and interim controls.
- State residual risk during the remediation window.
- Verify fixes over new operating periods.
:::


### Make response plans executable and governable

A report identifies that emergency account reviews were inconsistent. The proposed response says “retrain administrators by Friday,” but records show that the review queue is shared across three teams and the workflow does not assign a required approver. Training may help, yet the evidence points to a process design problem. A credible response names the accountable service owner, changes the workflow to require an independent approver, provides a dated test milestone, and states who funds or configures the change. Until deployment, a security reviewer can inspect each emergency account activation and compare the record with the approved request. The interim check needs an owner, cadence, exception path and evidence location. The authorizer can then judge the actual remaining exposure instead of relying on a promised future control.

Milestones should reflect dependencies and include evidence of completion. “Workflow update complete” is not enough if affected teams have not adopted it. A useful sequence might include approved design, configured test environment, user acceptance, production change approval, deployment, and a defined period of operating samples. Dates should account for change windows and supplier lead time. If a milestone slips, the plan should state who is notified and what interim protection continues. A missed date without escalation leaves the authorizer unaware that residual risk has grown.

Risk acceptance is a governance decision with an authorized owner, scope, rationale, duration and review trigger. An operational manager may provide impact details but may lack authority to accept enterprise risk. Confirm the delegation and record any conditions. Acceptance does not erase the finding or stop monitoring. If the accepted exposure changes materially, an exception should be revisited. A planned fix and an accepted risk are different response paths, and an item can have a temporary acceptance while a funded fix proceeds.

Verification should test the cause and the outcome. If unclear duties caused missing approvals, sample the redesigned workflow across teams and confirm both approval capture and timely account action. A one-time demonstration only shows that the new configuration can work. It does not show that operators use it over the next period. Tie closure to evidence from a defined operating window and retain the original finding reference so future monitoring can detect recurrence.

:::predict A corrective plan promises administrator training, but evidence shows emergency account reviews lack an assigned approver and the shared queue has no workflow gate. What response should the authorizer expect?
The plan should address the workflow and ownership cause, not rely on training alone. Name an accountable owner, implement and test the required approver gate, use a documented interim independent review, set dependency-based milestones, and state residual risk during the transition. Verify sustained operation with a later sample before closure.
:::

```oca-lab
{
  "type": "branch",
  "id": "cgrc-5-4-risk-response-branch",
  "title": "Build an executable risk response",
  "prompt": "Convert a verified emergency-account review gap into an owned response with interim protection.",
  "start": "cause",
  "nodes": {
    "cause": {
      "prompt": "Emergency account reviews lack assigned approvers. The queue is shared across teams, and the draft response proposes training only. What should the security manager do?",
      "choices": [
        {
          "label": "Assign a service owner to add and test a required approver workflow gate, while defining an interim independent review.",
          "next": "milestones",
          "verdict": "best",
          "outcome": "The response addresses the process cause and current exposure",
          "explain": "Training alone cannot enforce assignment or capture evidence when the queue lacks a gate. A workflow change addresses the observed cause, and an operating interim review protects the period before deployment."
        },
        {
          "label": "Close the finding after training because staff awareness is the fastest available corrective action.",
          "verdict": "avoid",
          "outcome": "The response leaves the workflow defect operating",
          "explain": "Training may support adoption, but the evidence shows that the process does not assign an approver. Without correcting that design and protecting the interim period, the same omission can recur."
        }
      ]
    },
    "milestones": {
      "prompt": "The workflow change depends on a vendor release window in six weeks. What should the response plan present to the authorizer now?",
      "choices": [
        {
          "label": "Set dependency-based design, test, approval, and deployment milestones; document interim review evidence, residual risk, owner, and escalation trigger.",
          "verdict": "best",
          "outcome": "The authorizer can judge exposure throughout remediation",
          "explain": "A future release does not protect today’s accounts. Milestones tied to the dependency and a defined interim control make progress and remaining risk visible until sustained operation can be verified."
        },
        {
          "label": "Keep the original Friday completion date and state that residual risk will be zero after the vendor update.",
          "verdict": "avoid",
          "outcome": "The date and risk claim ignore known dependencies",
          "explain": "A completion date that precedes the vendor window is not credible, and deployment alone does not demonstrate effective operation. State realistic milestones and verify the workflow across an operating period."
        }
      ]
    }
  }
}
```

## Summary

- Fact adjudication and risk response are separate tracks.
- Responses need owners, feasible milestones and interim controls.
- Root cause fixes prevent relapse.
- Residual risk statements support authorizer decisions.
- Missed milestones escalate through governance.
