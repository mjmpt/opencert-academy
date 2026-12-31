---
id: cisa-l-2B4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2B4]
title: "Assess technology quality management"
summary: "A release team reports that every deployment passed its checklist, yet recurring defects appear after release and business users cannot tell whether fixes solved the underlying problem."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Quality Assurance and Quality Management of IT", "improve the quality and control of information systems"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["assessment procedures", "analyzing assessment results"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A release team reports that every deployment passed its checklist. Recurring defects still appear after release, and business users cannot tell whether fixes solved the underlying problem. The delivery manager tracks closed tickets but has no view of defect trends by cause or service impact.
:::

## Quality means fitness for an intended use

Quality management establishes how an organization defines, plans, assures, measures, and improves the quality of its information technology products and services. The audit should begin with the organization's stated outcomes. A system can conform to a checklist and still fail the users who depend on it. Conversely, a defect does not automatically demonstrate that the whole quality program is ineffective. The auditor needs criteria tied to the service, risk, and agreed requirements.

Distinguish quality planning, quality assurance, quality control, and improvement. Planning defines objectives, responsibilities, standards, and evidence. Assurance evaluates whether processes are designed and followed. Control activities detect defects in a product or service. Improvement uses results to change the process. Organizations may use these terms differently, so establish the actual roles and activities rather than relying on labels.

For the release team, ask what the checklist is meant to prevent or detect. Determine whether it covers requirements, design, code, configuration, data migration, access, performance, user acceptance, and operational readiness as relevant. A completed form is evidence that someone recorded completion, not proof that the checks were meaningful or performed competently.

## Connect quality criteria to requirements

Trace selected business requirements through design, implementation, and validation. Requirements should be clear enough to test and approved by accountable stakeholders. If a requirement changes, examine how scope, risk, test cases, documentation, and acceptance decisions are updated. Ambiguous acceptance criteria create disputes after release because teams may have different ideas of success.

A traceability matrix can help connect requirements with design elements, test cases, defects, and approval. It is not effective merely because it exists. Sample a requirement and follow the links. Then sample a high-impact test and determine which requirement or risk it addresses. Missing links may indicate that a requirement was never tested or that testing no longer reflects current behavior.

Quality criteria should reflect users and operating conditions. A workflow that passes in a test environment may fail with realistic data volume, role permissions, integrations, or accessibility needs. Determine how the organization selects representative test data while protecting sensitive information. Review whether environment differences are understood and controlled. The objective is credible evidence about production behavior, not a large test count detached from risk.

## Review assurance across the delivery lifecycle

Quality assurance should be integrated throughout the lifecycle. Early reviews can identify unclear requirements and architectural issues before they become expensive changes. Design reviews, code review, configuration control, testing, release approval, and post-deployment monitoring each address different failure modes. The auditor should identify which controls apply to the system and whether responsibilities are clear across product, engineering, security, operations, and business teams.

Examine how teams select and maintain standards. A standard should be approved, accessible, relevant, and updated when technology or risk changes. Deviations need rationale, approval, and an owner. An organization that measures compliance with outdated rules can produce reassuring but irrelevant metrics. Compare the current procedure with actual practice and with the risks the control is supposed to address.

Evaluate independence and competence where they matter. The person who builds a change may not be the best sole reviewer of its test evidence. Smaller teams may not be able to separate every task, but management can use compensating review, automated checks, sampling, or external assessment. The auditor should consider whether the safeguard actually reduces the conflict and whether exceptions are visible to decision makers.

## Design testing that can find consequential defects

A sound test strategy explains coverage, risk prioritization, environments, data, expected results, defect handling, and exit criteria. Unit, integration, system, security, performance, regression, and user acceptance testing have different purposes. No single layer proves the entire solution is fit for use. Ask how the organization knows that critical business paths and failure paths were exercised.

Inspect test cases and execution evidence for a sample of changes. Confirm that expected results were defined before the test and that failures were not silently reclassified as acceptable. Review defect severity, ownership, age, retest, and closure. A ticket marked fixed should be connected to evidence that the defect no longer occurs and that related functionality still works.

The release team's recurring defects may arise because tests cover the happy path but omit a role, interface, data boundary, or recovery condition. Compare production incidents with test scenarios. Look for defects that escaped, patterns by component, and changes made after release. Do not equate a high pass rate with strong quality if tests are narrow or expected outcomes are weak.

## Use measures with care

Useful quality measures can include escaped defects, severity, rework, failed changes, customer-reported incidents, unresolved defect age, test coverage of critical requirements, and time to corrective action. Choose a small set that supports decisions. Define the numerator, denominator, population, time period, source, owner, and interpretation. A rate is misleading when the denominator changes or teams alter classifications.

| Measure | Decision it can support | Question for the auditor |
| --- | --- | --- |
| Escaped defects by severity | Whether pre-release controls miss important failures | Are incidents consistently linked to releases? |
| Reopened defects | Whether fixes address the reported cause | What evidence is required to close a defect? |
| Failed changes | Whether change risk is controlled | How are rollback and impact defined? |
| Critical requirement coverage | Whether key user needs are tested | Who approves the requirement and expected result? |
| Rework effort | Where process weakness creates avoidable cost | Are estimates comparable across teams? |

Metrics need context. A team may reduce reported defects by discouraging users from filing them. A decline may also reflect a quieter release period. Corroborate the dashboard with incident records, user feedback, samples, and independent testing. Ask whether managers investigate adverse trends and assign corrective actions.

## Investigate causes and verify improvement

A useful quality program learns from defects and near misses. Root cause analysis should distinguish a direct trigger from the process conditions that allowed it. For example, an incorrect calculation may be the symptom; the cause could involve ambiguous requirements, an overlooked interface contract, weak review, or a test environment that lacks representative data. Avoid accepting “human error” as a complete explanation without examining how the process made the error possible.

Corrective actions should have owners, dates, scope, and evidence of effectiveness. Some actions fix a single defect. Others change standards, training, tooling, review, or release criteria. Follow up by checking whether the action was implemented and whether later data shows improvement. A policy update alone does not demonstrate that recurring failures have stopped.

For the case, compare defects before and after the team's proposed changes. Verify classifications, inspect examples, and check whether affected users confirmed service restoration. If the organization cannot establish a reliable baseline, recommend improving data quality before claiming a trend. Report the limitation clearly and avoid overstating causation.

## Form an audit conclusion

Use a balanced evidence set: standards, plans, requirement traceability, test artifacts, defects, production incidents, metrics, and interviews. Evaluate both design and operation. A mature process may still have isolated failures; a spotless sample may conceal weak coverage. Explain the scope and limitations of the sample.

A finding should connect the observed practice to an approved requirement or a demonstrable business risk. State whether quality gates are designed appropriately, applied consistently, and improved using outcome evidence. Recommendations should target the cause within management's control, such as risk-based test coverage, independent review, stronger defect validation, or a trend process with accountable follow-up.

:::exam-lens Verify outcomes, not paperwork
Assess whether quality criteria reflect business needs, lifecycle controls operate, tests can detect consequential failures, and defect learning leads to effective changes. A completed checklist is one piece of evidence, not the quality conclusion.
:::
