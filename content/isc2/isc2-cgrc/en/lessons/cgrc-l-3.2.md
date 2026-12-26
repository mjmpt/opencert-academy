---
id: cgrc-l-3.2
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-3.2]
lang: en
title: "Selecting and tailoring controls from the baseline"
summary: "Baseline first, then overlays and parameters, then approval. Tailoring rationale must trace to risk, obligation or context. Weakening a duty is a deviation, not a parameter choice. Dependencies between controls shape coherent selection. Selection records live and change under control."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/b/final
    title: "SP 800-53B, Control Baselines for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["baselines"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A transit scheduling platform receives a moderate baseline with more than two hundred control requirements. The engineering lead wants to implement every requirement literally, including settings designed for office endpoints. Drivers use shared depot terminals with gloves and fast turnarounds. A literal rollout will break operations and invite workarounds. The security architect must tailor controls to the operating context while preserving the baseline intent and recording every decision.
:::

## What you need to know

### Selection starts from baseline, then earns deviations

NIST based selection starts with the SP 800-53B baseline for the impact level, applies organization and legal overlays, then tailors parameters and enhancements to system risk. That order matters. Starting from a blank page invites omissions. Starting from the baseline and documenting changes creates an auditable claim. Enhancements should be added where risk or obligation demands more than the baseline base control provides.

Tailoring inputs include threat environment, architecture, data types and operational constraints. Shared terminals justify different session parameters than single user laptops, with compensating measures recorded. Public exposure justifies stronger boundary and monitoring overlays. Each tailoring decision needs rationale tied to those inputs. Preference or convenience alone is weak rationale.

### Risk based additions and removals

Controls beyond the baseline are added when risk assessment or obligations show the baseline insufficient. Removals or weakenings happen only through documented risk acceptance at the proper authority level. The exam distinguishes tailoring within parameters from renegotiating the duty itself. A parameter choice such as a review frequency remains tailoring. Dropping account review entirely is a deviation that changes the compliance claim.

Control selection also considers interplay. Strong authentication without reliable account lifecycle creates orphan access. Logging without review creates storage cost without detection. Selecting controls as a coherent set, with dependencies mapped, produces operable security. Assessors test outcomes across dependencies, so selection should too.

### Approval closes the selection loop

The tailored control set needs approval by the system owner and authorizing role before implementation funds are committed. Approval records the baseline origin, overlay stack, parameters, deviations and inherited claims. That record becomes the assessment target. Changes after approval follow change control, with impact review. Unapproved local edits to the control set undermine every later evidence claim.

Selection is revisited on triggers: new threats, incidents, architectural change, legal change and assessment findings. Each review asks whether parameters still fit and whether overlays remain necessary. Living selection records prevent baseline drift, where practice quietly diverges from the approved set.

### Tailoring depot terminals without breaking the transit service

Implementing every baseline requirement literally on shared depot terminals would break operations and invite the workarounds that defeat controls. Drivers wear gloves, turn around quickly and share devices between shifts. Settings designed for single user office endpoints need parameter tailoring for shared use, with compensating measures recorded. The baseline intent, accountability for actions taken on a terminal, survives. The literal office setting does not need to. That distinction is professional tailoring.

Selection order protects the result. Start from the moderate baseline, apply legal and organizational overlays, tailor parameters to operating context, then route weakenings as deviations to the accountable owner. Starting from a blank page invites omissions that later assessments find expensively. Starting from vendor defaults invites a different omission set. The baseline first sequence is auditable, and auditability is what makes tailoring defensible rather than convenient.

Dependencies shape coherent selection. Shared terminals need strong session discipline plus reliable account lifecycle, because orphan sessions and stale accounts multiply. Logging without review, authentication without lifecycle and encryption without recovery each fail as sets. Selection records should name those dependencies so implementation funds the chain, not isolated links. Assessors test outcomes across the chain, so selection should reason across it too.

Approval closes the loop and freezes the assessment target. The approved set records baseline origin, overlay stack, parameters, deviations and inherited claims under version control. Local edits after approval follow change control with impact review. Unapproved drift in the control set undermines every later evidence claim, because assessors no longer know which claim they tested.

Objective 3.2 decision pattern: select from the baseline, apply overlays, tailor parameters to operating context, and route weakenings as deviations requiring senior risk acceptance. Select coherent families with dependencies mapped, because encryption without lifecycle, logging without review and backups without restore tests fail as sets. Approval packs state residual risk per deviation in mission terms, operating compensating controls, alternatives and enforceable conditions, signed by the role authorized to accept that harm.

Selection records should read like decisions, not catalogs. For each addition, removal and parameter, the record states the input that justified it, the authority that approved it and the evidence that will prove it operates. Assessors trace those three elements per requirement during planning, and gaps between them explain most selection findings. Teams that write selection records as decision logs pass planning reviews with narrower samples and fewer surprises.

## How it works in practice

Tailor the baseline for shared depot terminals without breaking operations.

1. Start from the moderate baseline and apply transit legal overlays.
2. Set terminal parameters for shared use with compensating measures recorded.
3. Add overlays for public schedule data exposure and driver privacy.
4. Route removals or weakenings to the accountable risk owner for decision.
5. Publish the approved control set as the assessment target under version control.

```text
CONTROL SELECTION RECORD (excerpt)
Baseline origin: Moderate baseline for scheduling platform
Legal overlay: Driver hours records retention and access duties
Tailored parameters: Session lock 5 minutes on shared terminals
  Compensation: Badge tap resume, supervisor override logged
Added overlay: Enhanced logging for schedule changes
Deviation: None claimed at approval
Approved by: System owner, authorizer notified, version 3.2
```

Tailor the transit baseline in the approved order. Start moderate, apply transit overlays, set shared terminal parameters with compensating measures, add exposure and privacy overlays, route removals to the risk owner, and publish the approved set as the assessment target. Each step leaves an artifact the final approval pack can cite.

### Comparison

| Selection step | Input | Output |
| --- | --- | --- |
| Baseline | Impact and obligations | Starting requirement set |
| Overlay | Threat, legal, sector duties | Added or strengthened controls |
| Parameter tailoring | Operating context | Testable local values |
| Deviation | Unmet requirement | Risk decision with expiry |

The table separates baseline, overlay, parameter and deviation decisions. Exam stems often offer a deviation dressed as a parameter choice, such as removing account review while calling it a frequency setting. Name the rung, check the authority, and verify the record. That three step sorting test resolves most selection questions in this domain.


### Case review and decision evidence

Selection decisions are strongest when the record keeps four ideas distinct: starting baseline, additions, parameter choices and deviations. Combining them into one spreadsheet column makes it hard to see whether a requirement came from impact, law, threat or local convenience. For the transit depot, a staffing shortage may explain a delayed review, but it does not erase the exposure created by unattended terminals. A competing explanation is that the service is operationally critical and therefore should receive an exception automatically. Criticality can justify careful sequencing and compensating safeguards; it does not itself authorize noncompliance. Another explanation is to copy the strictest available baseline for every depot. That may increase cost and failure risk without evidence that every setting is suitable. The selection team should map each requirement to a mission need and document why an overlay applies. If a control cannot yet be met, identify a narrow scope, interim safeguard, accountable approver and date to reassess. That treatment makes tradeoffs visible and preserves the baseline as the starting point. The record should also note what evidence would close the deviation, so progress can be measured rather than described as ongoing.

:::predict A depot's unattended maintenance terminals appear in the system boundary, and a risk review identifies exposure during overnight shifts. Operations proposes excluding them because only maintenance staff use them. Should the selection record remove the access monitoring requirement?
No. The stated use does not resolve the overnight exposure. Keep the requirement, assess an appropriate overlay or measurable parameter, and document any temporary gap with safeguards, authority and expiry. The decision must follow risk evidence, not a narrow user label.
:::

:::warning Common pitfalls
- Starting from blank pages and missing baseline duties.
- Treating convenience as rationale for weakening controls.
- Selecting controls without mapping dependencies such as logging and review.
- Changing the approved set locally after approval without change control.
- Forgetting to revisit selection after incidents or architecture changes.
:::

:::exam-lens Exam focus
- Begin with the impact baseline and document every tailoring step.
- Add controls for risk and obligation, remove only by risk acceptance.
- Set testable parameters suited to operating context.
- Approve and version the selection as the assessment target.
:::

## Summary

- Baseline first, then overlays and parameters, then approval.
- Tailoring rationale must trace to risk, obligation or context.
- Weakening a duty is a deviation, not a parameter choice.
- Dependencies between controls shape coherent selection.
- Selection records live and change under control.
