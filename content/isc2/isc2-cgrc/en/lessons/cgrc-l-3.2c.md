---
id: cgrc-l-3.2c
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-3.2]
lang: en
title: "Approving the control set: authorizer decisions and residual risk"
summary: "Authorization balances mission benefit against residual risk. Deviations need proper authority and operating compensation. Alternatives make the decision real and reviewable. Conditions convert approval into managed risk acceptance. Review triggers keep the decision current."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/b/final
    title: "SP 800-53B, Control Baselines for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["baselines"]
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
A research grants portal is ready for assessment. The tailored control set includes two deviations: delayed multifactor rollout for legacy instruments and reduced log retention for high volume telemetry. The project board wants approval to proceed. The authorizer asks for residual risk per deviation, compensating controls, milestones and the mission benefit of operating now. Approval without those elements would be a signature in search of a decision.
:::

## What you need to know

### Approvers decide on residual risk, not on control counts

Authorization weighs mission benefit against residual risk after tailored controls and compensating measures. A long control list can still leave unacceptable residual risk if deviations touch high impact duties. Conversely a short list with strong compensation in a low impact context may be acceptable. Exam answers should present residual risk in mission terms, with likelihood, impact and uncertainty stated plainly.

Conditions turn approval into a managed decision. Common conditions include remediation milestones, monitoring thresholds, scope limits and reassessment dates. Conditions need owners and reporting lines to the authorizer. Open ended approval with known major deviations invites drift. Write conditions into the decision record and track them like exceptions.

### Deviation approval needs proper authority

Deviations that weaken baseline duties require acceptance by roles with authority over the affected risk. A project manager may accept schedule risk but not enterprise privacy risk. Escalate when the consequence exceeds delegation. Record dissent from assessors or privacy owners when present. Documented disagreement strengthens governance because it shows challenge occurred before the decision.

Compensating controls must be operating controls, not planned purchases. If compensation depends on a future tool, the approval should condition operation on milestone dates with interim restrictions. Assessors will test compensating controls as controls in their own right, including evidence of operation.

### Mission benefit and alternatives

Responsible approval compares operating now with alternatives: delay, reduce scope, operate a subset or accept higher cost for full compliance. Each alternative carries mission harm that belongs in the record. A decision that only lists security cost hides the operational damage of delay. CGRC briefs present options fairly so the authorizer owns a real choice.

Reapproval triggers include condition breach, major change, new threat information and expiry. Authorization is therefore a living decision with review points. Programs that calendar those triggers avoid discovering expired approvals during customer audits.

### Approval packs that state residual risk honestly

The grants portal approval request contains two deviations that need more than signatures. Delayed multifactor rollout for legacy instruments and reduced log retention for high volume telemetry each carry residual risk after compensating measures. The authorizer question is not how many controls are implemented. It is what harm remains, what protects the system today, what the mission gains by operating now, and what alternatives were rejected. Approval packs that answer those questions earn defensible decisions.

Authority matching decides who may sign. Schedule owners and project boards can recommend and commit resources, but risk acceptance above delegated limits belongs to the role that owns the consequence. A signature collected from the delivery team for a high impact deviation is a governance finding waiting for an assessor. The pack should name the accepting role, its delegation reference and any dissent recorded during review.

Compensating controls must be operating and evidenced at approval time. Future purchases, roadmap commitments and vendor promises support milestones, not present protection. Legacy instruments awaiting multifactor rollout need interim authentication discipline with owners and logs available for inspection now. Telemetry retention reductions need interim review duties that cover the shorter window. Assessors test the interim state, not the roadmap.

Conditions keep approval alive after the meeting. Milestones, reporting cadence, reassessment dates and review triggers convert a one time signature into a managed decision. Alternatives presented honestly, including delay and reduced scope operation, protect the authorizer from a forced choice. Exam answers that attach conditions and expiry to deviations are usually the proportionate professional move.

Objective 3.2 decision pattern: select from the baseline, apply overlays, tailor parameters to operating context, and route weakenings as deviations requiring senior risk acceptance. Select coherent families with dependencies mapped, because encryption without lifecycle, logging without review and backups without restore tests fail as sets. Approval packs state residual risk per deviation in mission terms, operating compensating controls, alternatives and enforceable conditions, signed by the role authorized to accept that harm.

Selection records should read like decisions, not catalogs. For each addition, removal and parameter, the record states the input that justified it, the authority that approved it and the evidence that will prove it operates. Assessors trace those three elements per requirement during planning, and gaps between them explain most selection findings. Teams that write selection records as decision logs pass planning reviews with narrower samples and fewer surprises.

## How it works in practice

Prepare the authorizer decision pack for the grants portal.

1. State residual risk per deviation in mission and harm terms.
2. Evidence compensating controls that are operating now, with owners.
3. Present alternatives: delay, reduced scope, subset operation and full cost path.
4. Propose conditions with milestones, reporting and reassessment dates.
5. Record the decision, authority, dissent if any and review triggers.

```text
AUTHORIZER DECISION PACK (excerpt)
Benefit claimed: Grant submission deadlines met for spring cycle
Residual risk:
  D1 Legacy instruments without MFA: Medium, isolated segment
  D2 Telemetry retention 30 days: Low to medium, aggregated data
Compensating controls: Jump host recording, network restriction, weekly review
Conditions: MFA replacement milestone 120 days, scope freeze on legacy paths
Alternatives considered: Delay cycle, subset portal launch, expedited procurement
Decision owner: Authorizing official, review on milestone miss or incident
```

Prepare the decision pack deviation by deviation. State residual risk in mission terms, evidence operating compensating controls with owners, present delay and scope alternatives with costs, propose conditions with milestones and reporting, and record the decision with authority and dissent. The table contrasts each required element with its weak version, which is the fastest way to grade a pack you inherit.

### Comparison

| Decision element | Must state | Weak version |
| --- | --- | --- |
| Residual risk | Mission harm after compensation | Number of open findings |
| Conditions | Milestones, owners, reporting | Proceed and fix later |
| Authority | Role authorized to accept | Project team consensus |
| Alternatives | Delay and scope options | Only one path presented |

Count based approval requests are the trap in this lesson area. Percentages of controls implemented hide the two deviations that carry the risk. Reframe every approval question around residual harm per deviation, protection operating today and the authority of the signer. Options that do that reframing are the ones authorizers can defend later.


### Case review and decision evidence

Approval is a decision about the remaining exposure after safeguards, not a reward for completing paperwork. The approval pack should state the service affected, threat or harm, existing protections, uncertainty, alternatives and conditions. A count of open findings hides their different consequences. One unresolved access exception affecting a small test tenant is not equivalent to a recovery gap across clinical operations. The competing explanation is that a senior executive's signature settles the matter regardless of evidence. Authority is necessary, but an approver cannot make an uninformed risk decision. Provide the basis and explain what would cause the decision to be revisited. Another tempting route is to ask the project team to accept the risk because it understands the technical detail. Technical familiarity does not necessarily grant authority to accept mission or organizational risk. Present options such as delay, reduced scope, additional safeguards or a time-limited operation. State who monitors conditions and how incidents or missed milestones escalate. Approval should carry an expiry or review trigger tied to the facts, not an arbitrary promise to fix the issue later. This preserves a clear boundary between project recommendation and accountable risk acceptance.

:::predict A risk pack lists two open findings but does not describe mission impact, compensating safeguards or alternatives. The project lead signs “proceed” although the risk register assigns acceptance to the business system owner. Is the approval adequate?
No. The project lead's signature does not replace the authorized owner's decision, and the pack lacks the evidence needed to understand residual risk. Present impact, safeguards, alternatives and conditions to the system owner, then record a bounded decision and review trigger.
:::

```oca-lab
{
  "id": "cgrc-3-2c-case-branch",
  "type": "branch",
  "title": "Preparing a residual risk decision",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A project has two open findings, but the pack contains only a count and a project lead's recommendation. What belongs in the decision record before routing?",
      "choices": [
        {
          "label": "Describe mission impact, existing safeguards, remaining exposure, alternatives and proposed conditions.",
          "verdict": "best",
          "outcome": "The approver can compare real choices",
          "explain": "A count does not explain consequences. The pack must show what remains at risk and what options can reduce or avoid it.",
          "next": "route"
        },
        {
          "label": "Add the project lead's confidence rating and ask for approval on the current launch date.",
          "verdict": "avoid",
          "outcome": "Schedule pressure replaces risk evidence",
          "explain": "Confidence and a date do not identify impact, protection or alternatives. The decision remains unsupported."
        }
      ]
    },
    "route": {
      "prompt": "The business system owner is the designated risk authority. What should the project lead do with the completed pack?",
      "choices": [
        {
          "label": "Sign on the owner's behalf because the project team assembled the evidence.",
          "verdict": "avoid",
          "outcome": "The authority boundary is crossed",
          "explain": "Preparing evidence does not grant risk acceptance authority. Route the decision to the role assigned in governance records."
        },
        {
          "label": "Route it to the owner with monitoring duties, conditions and a review trigger, then record the owner's decision.",
          "verdict": "best",
          "outcome": "Authority and follow-up are explicit",
          "explain": "The project can recommend a path, while the designated owner accepts or rejects residual risk and sets conditions that can be monitored."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Presenting control counts instead of residual mission risk.
- Approving future purchases as current compensating controls.
- Letting schedule owners accept risks beyond their authority.
- Hiding assessor or privacy dissent from the decision record.
- Approving without review triggers or condition reporting.
:::

:::exam-lens Exam focus
- Frame approval around residual risk, benefit and alternatives.
- Require operating compensating controls for deviations.
- Match acceptance authority to consequence and record dissent.
- Attach conditions, milestones and reassessment triggers.
:::

## Summary

- Authorization balances mission benefit against residual risk.
- Deviations need proper authority and operating compensation.
- Alternatives make the decision real and reviewable.
- Conditions convert approval into managed risk acceptance.
- Review triggers keep the decision current.
