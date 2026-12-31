---
id: cisa-l-1A4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1A4]
title: "Evaluate controls by purpose, scope, and dependency"
summary: "An online lender relies on automated eligibility rules, a manual exception queue, and a nightly reconciliation. The audit team must identify what each control is meant to prevent or detect and whether the controls work together."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Types of Controls and Considerations", "Evaluate logical, physical, and environmental controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["catalog of security and privacy controls", "controls are flexible and customizable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
An online lender relies on automated eligibility rules, a manual exception queue, and a nightly reconciliation. The audit team must identify what each control is meant to prevent or detect and whether the controls work together.
:::


## Identify the risk a control addresses

A control is a policy, process, configuration, or activity that changes the chance or impact of an unwanted event. The auditor should begin with the risk and objective, then evaluate whether the control addresses them. A control's name is not evidence that it works. “Dual approval” may sound strong, but it does little if one person can approve both steps or if the system allows an undocumented override.

The online lender's automated eligibility rules can prevent some ineligible applications from progressing. The manual exception queue can route unusual cases to an authorized reviewer. A nightly reconciliation can detect differences between approved applications and funded loans. These controls have different purposes and operate at different points. The audit should establish how they depend on each other.

Control categories are useful ways to organize thinking. They do not replace an understanding of the system, business process, and evidence. A preventive control may fail to prevent an event. A detective control may identify a problem too late. A corrective control may restore service but not address the cause. The auditor should assess the design and operation of each control against its specific risk.

:::brief The exception that bypassed the rule
During a release, a developer changes the eligibility threshold. The automated rule still blocks ordinary applications, but an emergency override can fund a loan without the manual queue. A daily reconciliation reports the difference the next morning. The preventive rule is only one part of the design. The auditor should test override authorization, queue routing, reconciliation completeness, and how quickly exceptions are investigated.
:::

## Classify by what the control does

Preventive controls aim to stop an unwanted action before it occurs. Examples include access restrictions, required approvals, input validation, and physical barriers. Detective controls identify an event or condition after or while it occurs. Examples include reconciliations, monitoring alerts, exception reports, and independent reviews. Corrective controls restore or improve a situation after a problem is found. Examples include restoring a backup, revoking improper access, or repairing a faulty configuration.

The same control can support more than one purpose. A monitoring alert can detect a change and prompt a preventive response if it blocks an unsafe operation. A reconciliation detects a difference and becomes part of correction when staff investigate and repair the source records. Classify controls by their actual behavior and evidence, not by a fixed label.

Controls can also be administrative, technical, or physical. Administrative controls include policies, approvals, training, and assigned responsibilities. Technical controls include authentication, encryption, validation, logging, and automated workflow rules. Physical controls include locks, barriers, environmental sensors, and access badges. A complete process often combines these categories. A secure server room does not ensure that database administrators have appropriate access. Strong logical access does not prevent an unauthorized person from entering a facility and tampering with equipment.

Another useful distinction is general controls versus application or process controls. General controls support the reliable operation of technology across multiple systems. They can include access administration, change management, backup, and job operations. Application controls operate within a particular transaction or system. They can validate fields, enforce business rules, sequence workflow, or reconcile output. A weak general change process can undermine the reliability of an otherwise well-designed application control.

## Examine design before operation

Design asks whether a control, if implemented as described, can address the risk. Implementation asks whether the control is present in the relevant environment. Operating effectiveness asks whether it functioned consistently during the period. These are separate questions. A documented policy may describe a suitable approval, but the system may not enforce it. A configured rule may block a test transaction, but production users may have an undocumented bypass.

For the lender, design testing should trace the risk of unauthorized funding to the controls that should constrain it. Identify who can change thresholds, who can invoke overrides, what evidence is required for exceptions, and which reconciliations should identify unmatched funding. Consider whether the control covers all relevant channels, including API integrations, batch processing, and manual adjustments.

Implementation testing can inspect the configuration, roles, workflow, and current operating procedures. It should confirm that the control exists in the production environment or clearly state if the review covered a test environment only. Operating tests should examine evidence from the audit period. A successful demonstration today does not establish how the control operated six months ago.

## Evaluate manual and automated controls

Automated controls can apply rules consistently and handle high transaction volumes. Their reliability depends on input integrity, correct configuration, authorized change, and the technology components they depend on. An automated threshold control may be bypassed by a privileged operator. It may rely on a stale customer classification. It may be changed through a release process that was not tested.

Manual controls depend on people performing review or approval activities. They may respond to context that software cannot interpret, but can vary by reviewer, workload, and training. A manual exception review needs clear criteria, assigned authority, evidence of review, and escalation for unusual cases. A signature alone does not demonstrate that the reviewer examined the relevant information.

Where a control is automated, inspect who can change it, how changes are authorized, and how the team verifies the deployed configuration. Where a control is manual, inspect the evidence of execution and the reviewer's access to necessary information. For either type, consider segregation of duties, population completeness, exceptions, and how performance is monitored.

| Control purpose | Lender example | Evidence to inspect | Failure mode to consider |
| --- | --- | --- | --- |
| Preventive | Eligibility rule blocks a prohibited application state | Approved rule specification, production configuration, change record | Unauthorized override or stale input |
| Detective | Reconciliation compares approved and funded loans | Complete input populations, reconciliation output, exception tickets | Missing records or uninvestigated differences |
| Corrective | Staff reverse an improper funding event and repair the cause | Reversal approval, investigation, corrective change | Reversal without root-cause action |
| Administrative | Policy assigns who may approve exceptions | Current policy, role assignment, evidence of communication | Responsibility is unclear or ignored |
| Technical | Role-based workflow restricts override access | Access configuration, role membership, activity records | Excess privilege or shared accounts |
| Physical | Restricted office access protects payment operations | Entry records, visitor process, access review | Badge sharing or ineffective visitor escort |

## Test the control system, not an isolated label

Controls can be designed as a set. A preventive control reduces an event, a detective control identifies failures, and corrective action limits continuing harm. The set still needs clear ownership and escalation. If the daily reconciliation detects a mismatch but no one owns the alert, the detective control may exist technically but fail operationally.

Consider complementary controls. A privileged access system may require a strong login and log administrative changes. The login control supports authorization; the log supports detection and accountability. If the account is shared, both controls lose value because the log may not identify the person. The auditor should understand the dependency and test the identity relationship, not merely confirm that logging is enabled.

Compensating controls can reduce exposure when a preferred control is impractical. A small operation may not have separate staff for every approval step. A documented independent daily review can provide a compensating check if it is timely, evidence-based, and performed by someone with appropriate authority. Management's assertion that “someone looks at it” is not enough. Establish what records the reviewer sees, what exceptions are investigated, and how completion is proven.

## Use risk and evidence to judge effectiveness

Do not count controls without considering their coverage. Four weak controls may provide less protection than one well-designed control with reliable monitoring. Conversely, a single control may be a critical point of failure if it has no independent check. Consider the consequence of failure, the strength of the evidence, the frequency of operation, and whether the control addresses the full population.

When testing a control, define what counts as a successful instance before examining results. For an approval control, identify the valid approver, timing, transaction details, and required evidence. For an automated rule, identify the expected behavior and the relevant configuration. For a reconciliation, identify the complete source populations, the tolerance, the review owner, and the treatment of exceptions. Clear criteria make results repeatable and reduce hindsight bias.

If an exception appears, investigate its cause and reach. A single override might indicate a training gap, a design flaw, a deliberate bypass, or an emergency process. Determine whether it is isolated or part of a pattern. Compare related logs, tickets, and approvals. Do not generalize from one event until the population and sampling approach support the conclusion.

## Worked review of the release change

The audit team can trace the threshold change across the control system. First, compare the requested change with an approved business requirement. Next, inspect the change ticket, testing evidence, approval, and production deployment record. Then inspect who could change the threshold and whether the configured value matches the approved value. Select applications around the release period to determine whether the rule behaved as intended.

For the manual queue, identify the complete population of exceptions and sample cases. Confirm that the assigned reviewer had authority and that review occurred before funding. Examine how unusual decisions were escalated. For the reconciliation, compare the input populations to source records, inspect unmatched items, and verify that owners investigated and resolved differences. Finally, assess whether the combined controls provide timely protection and whether an override can bypass the set.

This work avoids a narrow conclusion such as “the eligibility rule is enabled.” The actual audit question is whether the rule and related controls limit unauthorized funding, identify exceptions, and drive correction. The report should state the evidence and any limitations, such as incomplete historical logs or an inability to confirm the full population.

## What this objective asks you to recognize

When a scenario names a control, classify what it is intended to do, then test whether the design and evidence support that purpose. Look for dependencies and bypasses. Distinguish a policy from a configured mechanism, a configured mechanism from evidence of operation, and an alert from a completed investigation. The best answer connects the control to a risk and identifies the evidence needed to judge it.

:::exam-lens Follow the control from design to outcome
Prefer answers that identify the risk, the control's purpose, the operating evidence, and related safeguards. A control label or configuration screenshot alone rarely supports a broad conclusion.
:::
