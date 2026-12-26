---
id: cgrc-l-2.2b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-2.2]
lang: en
title: "Tailoring the required baseline: overlays, parameters and documented deviations"
summary: "Tailoring sets values and adds context, preserving the duty. Deviations need approval, compensation and expiry. Parameters must be measurable for assessment. Overlays trace to risk or binding obligations. Tailoring records stay current through monitoring reviews."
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
A hospital inherits a moderate baseline for its scheduling system. The baseline requires automatic session termination after a short idle period, which conflicts with clinical workflows that keep charts open during care. Clinicians propose disabling the control. Privacy rules forbid weakening access protection for records. The compliance team must tailor parameters and compensating measures openly instead of quietly deviating or forcing an unsafe workflow.
:::

## What you need to know

### Tailoring adjusts parameters, it does not erase duties

Baselines contain control parameters such as password length, lockout thresholds and review frequencies. Tailoring sets those values for context, adds overlays for specific threats and records rationale. Removing a required control outright changes the compliance claim and needs governance approval with risk acceptance. The exam rewards parameter reasoning over blanket acceptance or blanket rejection of baselines.

Overlays add or strengthen controls for particular environments, classifications or threats. A public facing portal may need stronger boundary controls than an internal tool. A system processing highly sensitive data may add monitoring and inspection overlays. Overlays must trace to risk or obligation statements. Random hardening choices create cost without audit value.

### Deviations need owners, compensating controls and expiry

Where a required parameter cannot be met as written, document the deviation, the risk, compensating controls and the approving owner. Time bound deviations with milestones keep the baseline honest. Silent local deviations destroy assessor trust because sampled evidence will contradict the claimed baseline. CGRC records align tailoring, exceptions and assessment plans so findings match reality.

Parameter choices should be testable. An idle timeout of fifteen minutes can be tested. A requirement to use appropriate timeouts cannot. NIST control language often leaves values to organizations, which makes documented parameters part of the control itself. Assessors will test your stated value. Choose values you can operate and evidence.

### Community and legal overlays

Some communities publish overlays for sectors or technologies that refine baseline selection. Legal and contractual overlays add duties that generic baselines miss. Combine overlays in a documented stack: enterprise baseline, legal overlay, system specific tailoring. Conflicts between overlays need resolution by obligation force, with the stricter binding duty prevailing unless governance records a considered exception.

Tailoring review belongs in continuous monitoring. Parameters that were sensible at authorization may become weak as threats evolve. Periodic review of timeouts, review frequencies and logging retention keeps the baseline aligned with risk. Treat the tailoring record as a living control artifact with version history.

### Tailoring that clinicians can actually sustain

The hospital session timeout conflict looks like a choice between safety and usability. Professional tailoring refuses that framing. The requirement, automatic session termination for unattended access to records, stays. The parameter, the idle value and the surrounding measures, gets engineered for clinical reality and tested with staff. Disabling the control protects workflow by abandoning the duty. Forcing an unsustainable value protects the document by guaranteeing workarounds that defeat both goals.

Parameters are where controls become testable. A parameter states the value that must hold, its owner and its rationale, so assessors can examine configuration and logs against a claim. Undefined appropriately often settings cannot be tested and therefore cannot be assessed as satisfied. Every tailored value in a baseline record should read like a sentence an auditor can verify on a Tuesday afternoon.

Compensating measures must operate now, not arrive with a future project. Badge tap reauthentication, room access rules, privacy screens and short reauthentication paths for returning clinicians are operating protections with evidence. A promised portal redesign is a milestone, not a compensating control. Exam stems blur that line often, offering future purchases as present protection. Name what operates today and evidence it.

Overlays enter the same governed record. Community or legal overlays that strengthen requirements trace to an obligation source, and conflicts resolve by obligation force rather than by team preference. When a clinical workflow requirement and a privacy duty truly conflict at the stated parameter, the honest outcome is a documented deviation with senior risk acceptance, compensating measures and an expiry. Quiet local edits are the one outcome tailoring exists to prevent.

Objective 2.2 decision pattern: required compliance is derived per flow from scope, categorization, law and contract, never selected from a preferred badge or vendor tier. Contracts that exceed legal minimums bind commercially and belong in the obligation register with force and effective dates. Tailoring adjusts parameters and adds overlays with rationale and owners, while removing required controls becomes documented risk acceptance at the proper authority. Version the determination and review it on change triggers.

## How it works in practice

Resolve the clinical session timeout conflict through documented tailoring.

1. Keep the session termination requirement and test shorter clinical values with staff.
2. Set a parameter value that balances protection and care workflow, with evidence.
3. Add compensating measures such as badge tap reauthentication and room access rules.
4. Record the tailored value, rationale, owner and review date in the baseline record.
5. Brief assessors on the parameter so testing matches the documented claim.

```text
TAILORING RECORD (excerpt)
Requirement: Automatic session termination for idle sessions
Baseline parameter: Organization defined period
Tailored value: 10 minutes workstations, 5 minutes shared terminals
Rationale: Clinical workflow observation, patient safety impact of lockouts
Compensating measures: Badge tap resume, privacy screens, room access limits
Owner: Clinical systems owner with privacy officer concurrence
Review: 6 months or after access incident
```

Resolve the timeout conflict through the steps. Keep the termination requirement, test shorter values with clinical staff, set a sustainable parameter with evidence, add operating compensating measures, and record value, rationale, owner and review date in the baseline record. Brief assessors on the tailored claim so testing matches the documentation. The result protects records and preserves care workflow, which is the point of tailoring.

### Comparison

| Tailoring move | Effect | Governance need |
| --- | --- | --- |
| Set parameter | Makes control testable | Owner and rationale recorded |
| Add overlay | Strengthens for context | Risk or obligation traced |
| Record deviation | States honest non compliance | Approval, compensation, expiry |
| Remove control | Changes compliance claim | Senior risk acceptance |

Use the tailoring table as a decision ladder. Setting a parameter is normal engineering. Adding an overlay strengthens for context. Recording a deviation states non compliance honestly. Removing a control changes the compliance claim and needs senior acceptance. Exam options often place the decision on the wrong rung. Identify the rung first, then check whether the named authority matches it.


### Case review and decision evidence

Tailoring records need enough detail for a second administrator to reproduce the decision. A parameter such as review frequency should state the population, interval, trigger and evidence location. A phrase like reviewed regularly cannot be assessed because two teams can interpret it differently. An overlay should identify the risk or obligation that justifies additional rigor and name the system boundary where it applies. A deviation should distinguish temporary inability from a permanent design choice, identify compensating safeguards, and set a review or expiry date. The competing explanation in a busy clinic is that a uniform quarterly review is safer than maintaining separate schedules. Uniformity can reduce administration, but it does not prove that the selected interval fits every account population or staffing pattern. Conversely, reducing the interval simply because evidence is difficult to collect does not solve the underlying control gap. Compare actual workflow evidence, user turnover and risk exposure, then approve a measurable parameter. Keep the rationale beside the setting so later assessors can test whether circumstances changed.

:::predict A clinic's access review record says only “regularly,” while the approved baseline requires a defined review interval and the service desk can provide monthly account-change records. Can the team mark the parameter implemented based on that phrase?
No. Define the population, interval, responsible reviewer, evidence source and escalation for overdue reviews. Use the account-change records to support the cadence decision, then obtain the required approval and retain the rationale. The vague phrase is not a testable setting.
:::

```oca-lab
{
  "id": "cgrc-2-2b-case-branch",
  "type": "branch",
  "title": "Tailoring a clinical access review",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "The clinic's baseline requires recurring access review. Evidence shows monthly account-change events, temporary staff turnover, and one shared scheduling role. What should the administrator do first?",
      "choices": [
        {
          "label": "Change the baseline interval to “as needed” because the clinic cannot produce a complete roster today.",
          "verdict": "avoid",
          "outcome": "The requirement becomes untestable",
          "explain": "Missing roster evidence is a control gap to resolve. Making the parameter vague removes the ability to assess whether reviews occurred."
        },
        {
          "label": "Set a measurable review population and interval, separate shared-role ownership, and document why the cadence matches the evidence.",
          "verdict": "best",
          "outcome": "A testable parameter is ready for approval",
          "explain": "The account-change record and turnover pattern inform a measurable cadence. Separating the shared role prevents a nominal review from hiding unclear accountability.",
          "next": "approval"
        }
      ]
    },
    "approval": {
      "prompt": "The roster is now reconciled, but two temporary accounts lack named sponsors. What is the sound disposition?",
      "choices": [
        {
          "label": "Record a time-bounded deviation for those accounts, assign sponsors and compensating checks, and route approval to the authorized risk owner.",
          "verdict": "best",
          "outcome": "The exception is visible and controlled",
          "explain": "The evidence identifies a narrow gap. Ownership, compensation, expiry and proper approval preserve accountability while the roster process is corrected."
        },
        {
          "label": "Treat the provider's general access report as proof that the two accounts have sponsors.",
          "verdict": "avoid",
          "outcome": "Evidence is being stretched beyond its scope",
          "explain": "A general report does not establish sponsorship for specific accounts. Obtain account-level evidence or record the unresolved deviation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Disabling a required control locally without a deviation record.
- Leaving parameters undefined so assessors cannot test the claim.
- Adding overlays by preference with no risk or obligation trace.
- Choosing values operations cannot sustain, guaranteeing silent failure.
- Letting tailoring fossilize while threats and workflows change.
:::

:::exam-lens Exam focus
- Tailor parameters and overlays with documented rationale.
- Treat removal of required controls as risk acceptance, not editing.
- Make every parameter testable and owned.
- Resolve overlay conflicts by obligation force and record the result.
:::

## Summary

- Tailoring sets values and adds context, preserving the duty.
- Deviations need approval, compensation and expiry.
- Parameters must be measurable for assessment.
- Overlays trace to risk or binding obligations.
- Tailoring records stay current through monitoring reviews.
