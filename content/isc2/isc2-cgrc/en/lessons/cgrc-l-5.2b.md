---
id: cgrc-l-5.2b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-5.2]
lang: en
title: "Assessment evidence evaluation and finding severity"
summary: "Ratings follow requirement elements and evidence strength. Contemporaneous system records outweigh reconstructions. Severity informs response after facts are established. Exclusions need the same proof rigor as claims. Calibration keeps ratings consistent across assessors."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["assessing security and privacy controls"]
  - url: https://www.isc2.org/certifications/cgrc/cgrc-certification-exam-outline
    title: "CGRC certification exam outline (ISC2)"
    checked: 2026-12-10
    expect: ["governance, risk and compliance"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Two assessors rate the same evidence differently. One sees clean tickets and marks a control satisfied. The other notes missing approvals inside those tickets and wants a deficiency. The system owner produces a manager email stating reviews happened. The assessment lead must apply agreed criteria for sufficiency, reconcile conflicting evidence and record the rationale so the final report is defensible.
:::

## What you need to know

### Evaluation compares evidence to requirement text

Assessors evaluate each requirement as satisfied, partially satisfied or not satisfied under program criteria, or use the rating scale defined in the plan. The tailored parameter is the standard. Evidence must address actor, action, frequency and scope stated in the requirement. Approvals missing inside review tickets fail the action element even when tickets exist. Evaluation notes should quote the gap elements precisely.

Conflicting evidence needs resolution rules. System generated logs generally outweigh recollections. Contemporaneous records outweigh reconstructions. Direct tests outweigh staged screenshots. When evidence conflicts materially, expand sampling or test live behavior before rating. Record the resolution logic so report readers can follow the judgment.

### Severity and risk inform response, not truth

Finding severity reflects risk consequence, scope and persistence. A single missing approval differs from a year of unreviewed privileged access. Severity guides corrective timelines and authorizer attention. It must not change the factual rating. Teams sometimes argue severity to avoid a finding. The assessment first establishes what happened, then rates risk impact with owner input on mission harm.

Rating consistency across assessors needs calibration. Preparation should define severity criteria with examples. Lead assessor review of draft wording catches drift. Consistent ratings let leadership compare systems and track corrective progress. Inconsistent ratings destroy trend value and invite negotiation on every report.

### Not applicable and not assessed need proof

Requirements marked not applicable need scope proof, such as architecture showing the element absent. Not assessed items need reasons tied to plan limits, access denials or scope amendments. Both categories can hide risk when used loosely. Assessors should challenge exclusions with the same rigor as satisfied claims.

Unavailable evidence defaults honestly. If records do not exist for the period, the control cannot be rated satisfied for that period. Owners may accept the finding and fix record generation. Assessors must not fill gaps with interviews alone where examination is the agreed method.

### Rating evidence element by element

Two assessors disagree because they read different claims. One sees tickets and rates satisfied. The other reads the tailored requirement, finds missing approvals inside the tickets and sees a deficiency. Element mapping resolves the dispute: actor, action, frequency and scope must each be evidenced. Tickets proving reviews occurred without proving approvals fail the action element. Ratings follow the weakest required element, not the most visible artifact.

Conflicting evidence needs resolution rules agreed before fieldwork heat arrives. System generated contemporaneous logs outweigh recollections. Direct tests outweigh staged screenshots. Records created during the period outweigh reconstructions after it. When conflict is material, expand sampling or test live behavior before rating. The lead assessor records the resolution rationale so report readers can follow the judgment instead of trusting personalities.

Severity follows facts, never edits them. A single missing approval differs from a year of unreviewed privileged access, and severity captures that difference for response urgency. It must not convert a factual deficiency into satisfaction or the reverse. Teams that argue severity to erase findings are negotiating vocabulary. Assessors establish what happened against criteria first, then rate mission consequence with owner input.

Exclusions need proof equal to claims. Not applicable requires scope evidence that the element is absent, such as architecture showing no such interface. Not assessed requires reasons tied to plan limits, access denials or formal amendments. Unavailable evidence for a period means the control cannot be rated satisfied for that period. Honest defaults protect the report better than charitable gap filling.

Objective 5.2 decision pattern: test every claim against evidence, live behavior and interviews, word findings with requirement, observation, period and risk impact, and escalate scope or pressure disputes to sponsors through daily communication. Rate satisfaction element by element against tailored requirement text, resolve conflicts with reliability rules and wider sampling, and separate factual rating from severity. Verbal explanations never substitute for records, and criteria softening under pressure is a finding about the assessment itself.

Two traps recur in fieldwork stems. The first accepts verbal explanations as evidence and saves findings for a surprise final meeting. The second softens criteria under schedule or relationship pressure instead of escalating disputes to sponsors. Answers that test claims directly, communicate daily, word findings precisely with requirement and impact, and amend plans formally preserve both independence and usefulness.

## How it works in practice

Resolve the access review rating dispute with criteria worked examples.

1. Restate the tailored requirement elements: actor, action, frequency and scope.
2. Inventory evidence per element and mark missing approvals explicitly.
3. Expand the sample across quarters because pattern risk is now in question.
4. Rate factual satisfaction first, then assign severity with mission impact.
5. Record conflict resolution rationale for lead assessor review.

```text
EVALUATION NOTE (excerpt)
Requirement: Privileged access reviews quarterly by business owner
Evidence: Tickets exist all quarters, approvals missing in 40 percent sample
Conflicting claim: Manager email stating reviews occurred verbally
Resolution: Contemporaneous ticket content outweighs recollection
Rating: Partially satisfied, approval element failed
Severity: High, privileged scope with year long pattern
Not applicable claims: None accepted without scope proof
```

Resolve the access review dispute by elements. Restate actor, action, frequency and scope, inventory evidence per element with missing approvals explicit, expand sampling across quarters because pattern risk is now in question, rate factual satisfaction, assign severity from mission impact, and record conflict rationale for lead review. Each step leaves an auditable trace from requirement text to rating.

### Comparison

| Evaluation step | Question | Output |
| --- | --- | --- |
| Element map | What exactly must happen? | Requirement breakdown |
| Evidence inventory | What proves each element? | Gaps listed per element |
| Conflict rule | Which source outweighs? | Recorded rationale |
| Rating | Satisfied against criteria? | Consistent severity assignment |

The evaluation table is the workflow in miniature. Element map, evidence inventory, conflict rule, rating. Exam options that jump from artifact existence to satisfaction skip the middle steps where most rating errors live. Slow down at the element map, and the correct rating usually becomes unavoidable.

:::warning Common pitfalls
- Rating controls satisfied because artifacts exist, ignoring missing required elements.
- Treating manager recollection as equal to contemporaneous system records.
- Negotiating severity to erase factual findings.
- Accepting not applicable claims without scope evidence.
- Rating periods satisfied where records were never generated.
:::

:::exam-lens Exam focus
- Evaluate evidence element by element against tailored text.
- Resolve conflicts with source reliability rules and wider sampling.
- Separate factual rating from severity and response urgency.
- Challenge exclusions with scope proof.
:::


### Separate the existence of a record from proof of the required action

Two assessors review a set of access tickets. One sees a ticket for every sampled account and marks the review satisfied. The other notices that several tickets lack an approver and two accounts remained active after a removal decision. The owner supplies a manager email saying that approvals were completed. The evidence supports multiple explanations: ticket fields may be incomplete while approval occurred elsewhere, or the required approval and removal steps may genuinely have been missed. Resolve the conflict by checking the authoritative workflow history, identity events, reviewer delegation records and timestamps for the sampled period. If an approved alternate channel existed, verify its records and scope. If no such records exist, the email is corroboration of recollection, not proof that each required action occurred.

Rate each requirement element against the agreed criteria before discussing severity. Capture whether the evidence establishes the correct actor, action, frequency, population and period. A control can be partly effective when review decisions occurred but follow-through was delayed; the rating should use the program’s defined scale and explain the unmet element. Severity then considers exposure, duration, number of accounts, privilege and compensating protections. A high consequence does not create missing evidence, and a low consequence does not erase a documented failure.

Exclusions require positive support. A system owner may state that an emergency account is outside the quarterly review population. Check the approved scope, account inventory, documented exception, expiration and monitoring requirements. If the account is genuinely excluded under an authorized rule, explain the boundary and any remaining obligation. If it is only absent from the spreadsheet, treat that as a population completeness issue. Excluding difficult records after selection biases the sample and can hide precisely the risk the assessment is meant to evaluate.

Calibration should compare reasoning, not force identical outcomes where evidence differs. Assessors can review a common case against the same criteria, note why evidence is persuasive or limited, and record how severity factors were applied. When disagreement persists, a lead reviewer should identify the controlling requirement and resolve facts through additional evidence or testing. Record the rationale, including uncertainty. A defensible rating shows the path from evidence to requirement judgment and from judgment to risk severity.

:::predict Access tickets exist for every sampled account, but several lack approvers and two accounts remained active after removal decisions. A manager email says approvals occurred. What should resolve the rating disagreement?
Check authoritative workflow history, identity events, approved alternate approval records and period timestamps for each sampled account. The email may guide that search but does not prove the required actions. Rate each requirement element under the agreed criteria, then assess severity separately using exposure and duration.
:::

```oca-lab
{
  "type": "branch",
  "id": "cgrc-5-2b-rating-evidence-branch",
  "title": "Rate conflicting access evidence",
  "prompt": "Resolve competing evidence explanations before assigning a rating or severity.",
  "start": "tickets",
  "nodes": {
    "tickets": {
      "prompt": "Tickets exist for sampled accounts, but some lack approvers and two accounts stayed active after removal decisions. A manager email says approvals occurred. What should the lead do?",
      "choices": [
        {
          "label": "Accept the email and ticket count as sufficient because the manager owns the review process.",
          "verdict": "avoid",
          "outcome": "Role authority is substituted for evidence of completion",
          "explain": "Ownership does not prove each required approval or disablement occurred. The email can direct evidence collection, but the control rating needs records that establish the actions for the sample period."
        },
        {
          "label": "Compare workflow history, identity events, delegated approval records and timestamps to the requirement elements for each account.",
          "next": "calibrate",
          "verdict": "best",
          "outcome": "Conflicting explanations are tested against authoritative evidence",
          "explain": "Tickets, email and technical events support different parts of the claim. Reviewing source records by actor, action and time can establish whether an alternate approved channel was used or required steps were missed."
        }
      ]
    },
    "calibrate": {
      "prompt": "Workflow evidence confirms four approvals, but two accounts remained enabled for ten days after removal decisions. What is the sound conclusion process?",
      "choices": [
        {
          "label": "Rate the approval and follow-through elements under the agreed scale, document the two delays, then assess severity from privilege, duration, and exposure.",
          "verdict": "best",
          "outcome": "Requirement judgment and risk impact remain distinct",
          "explain": "The evidence supports completed approvals but also a removal delay. The plan’s rating criteria govern the control judgment, while severity reflects the actual exposure and any protections."
        },
        {
          "label": "Mark the control satisfied because approvals were recorded, then mention the two delays only in a general risk paragraph.",
          "verdict": "avoid",
          "outcome": "A required follow-through element is hidden from the rating basis",
          "explain": "If removal is part of the requirement, delayed disablement is material evidence. A general paragraph cannot substitute for rating the required element and preserving the sample-specific rationale."
        }
      ]
    }
  }
}
```

## Summary

- Ratings follow requirement elements and evidence strength.
- Contemporaneous system records outweigh reconstructions.
- Severity informs response after facts are established.
- Exclusions need the same proof rigor as claims.
- Calibration keeps ratings consistent across assessors.
