---
id: cgrc-l-5.2b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-5.2]
lang: en
title: "Assessment evidence evaluation and finding severity"
summary: "['Ratings follow requirement elements and evidence strength.', 'Contemporaneous system records outweigh reconstructions.', 'Severity informs response after facts are established.', 'Exclusions need the same proof rigor as claims.', 'Calibration keeps ratings consistent across assessors.']"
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
## Scenario

Two assessors rate the same evidence differently. One sees clean tickets and marks a control satisfied. The other notes missing approvals inside those tickets and wants a deficiency. The system owner produces a manager email stating reviews happened. The assessment lead must apply agreed criteria for sufficiency, reconcile conflicting evidence and record the rationale so the final report is defensible.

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

## Common pitfalls

- Rating controls satisfied because artifacts exist, ignoring missing required elements.
- Treating manager recollection as equal to contemporaneous system records.
- Negotiating severity to erase factual findings.
- Accepting not applicable claims without scope evidence.
- Rating periods satisfied where records were never generated.

## Exam focus

- Evaluate evidence element by element against tailored text.
- Resolve conflicts with source reliability rules and wider sampling.
- Separate factual rating from severity and response urgency.
- Challenge exclusions with scope proof.

## Summary

- Ratings follow requirement elements and evidence strength.
- Contemporaneous system records outweigh reconstructions.
- Severity informs response after facts are established.
- Exclusions need the same proof rigor as claims.
- Calibration keeps ratings consistent across assessors.
