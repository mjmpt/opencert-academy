---
id: cisa-l-5A1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A1]
title: "Use security frameworks and standards as audit criteria"
summary: "A company claims it is secure because its policy cites a recognized framework, but leaders cannot show which controls address its highest risks or who accepted remaining gaps."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Information Asset Security Frameworks, Standards, and Guidelines"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["security and privacy controls", "organizational operations and assets"]
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT Enterprise Governance of Information and Technology"
    checked: 2026-12-31
    expect: ["governance objectives", "business priorities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A company claims it is secure because its policy cites a recognized framework. Leaders cannot show which controls address its highest risks, how requirements were tailored, or who accepted remaining gaps. An auditor must evaluate the program without treating a framework name as proof of operation.
:::

## Use frameworks to organize governance

Security frameworks, standards, and guidelines offer structured ways to govern risk, define expectations, select controls, and evaluate performance. They are tools for management and assurance. A framework does not automatically make an organization secure, certify every system, or replace legal and contractual analysis. Its value depends on how the organization selects, tailors, implements, and monitors relevant practices.

Start by identifying what the organization has adopted and why. Determine the scope: enterprise, business unit, system, supplier, or a particular regulatory obligation. Review governance approval, ownership, version, mapping to internal policies, and plans for updates. A policy that cites a current framework may still be incomplete, unapproved, or disconnected from actual operations.

Different documents serve different purposes. A governance framework may help align direction and accountability. A control catalog describes safeguards that can be selected and tailored. A standard may establish requirements for a defined topic or system. Guidance explains approaches but may not be mandatory. Clarify the organization's use of each document instead of assuming every reference creates an obligation.

## Select criteria that fit risk and context

Management should identify obligations and risk before selecting controls. Consider information sensitivity, business criticality, threats, architecture, supplier reliance, privacy needs, and operational constraints. Tailoring may include choosing controls, defining parameters, documenting exclusions, and adding safeguards. The rationale should be traceable to risk and approved by accountable leaders.

The auditor should establish the criteria for each test. A requirement may come from law, contract, policy, selected framework control, system design, or management-approved procedure. State which criterion applies and whether it is mandatory. If a framework recommendation was not adopted, examine the decision and risk acceptance rather than presenting it as a violation without basis.

Check that mappings preserve meaning. Organizations often map one control to another to reduce duplicate work. A crosswalk is a starting point, not proof of equivalence. Compare scope, intent, evidence, and implementation. A single internal policy may partially address several framework outcomes while leaving important elements uncovered.

## Examine the control environment

A security program includes governance, policies, roles, risk processes, technical controls, people, suppliers, and monitoring. Review how board or executive oversight receives information and makes decisions. Identify the security program owner, control owners, system owners, and independent assurance functions. Confirm that responsibility and authority are clear, including escalation when remediation is delayed.

Inspect whether the organization maintains an accurate control inventory or statement of applicability. It should show which controls apply, who owns them, how they are implemented, what evidence demonstrates operation, and what exceptions remain. The inventory should reflect actual systems and data. A spreadsheet can be useful but may be stale or populated with generic statements that do not describe implementation.

For a sample control, trace the chain from framework or obligation to internal policy, implementation, operational evidence, testing, issue handling, and management reporting. If the policy says access is reviewed, inspect the population, review criteria, exceptions, and follow-up. If the control is outsourced, establish what the provider does and what the organization remains responsible for.

## Evaluate risk acceptance and exceptions

Exceptions should be documented, bounded, approved by appropriate authority, and tied to a risk owner. Determine the affected assets, reason, duration, compensating controls, review date, and remediation plan. A standing exception with no expiration or business rationale may function as an unapproved permanent gap.

Risk acceptance does not erase the exposure. It records an informed decision by an accountable party. Check whether decision makers received accurate information about likelihood, impact, dependencies, and alternatives. Verify that material changes or incidents trigger reconsideration. The auditor reports the condition and governance implications while respecting that management owns risk decisions.

The company in the scenario may have chosen a framework but accepted gaps without documentation. The auditor should not simply demand adoption of every framework control. Instead, test whether the selection method is risk-based, whether residual risk is visible and approved, and whether the controls in scope operate as intended.

## Test implementation and assurance evidence

Framework self-assessments can identify gaps, but their conclusions need support. Review methodology, participant competence, sampling, evidence, scoring, and quality review. Determine whether the assessment distinguishes design from operating effectiveness. A control may be documented but not consistently performed; another may operate informally without adequate accountability or evidence.

Independent audits, penetration tests, certifications, and supplier reports each have boundaries. Check the period, scope, exclusions, criteria, exceptions, and remediation status. A clean report for one provider service does not cover the organization's configuration or identity controls. Avoid treating a logo, certificate, or management summary as conclusive evidence.

Measures should support governance decisions. Useful information might include high-risk control gaps, overdue remediation, exception age, recurring findings, supplier issues, or incident trends. Confirm definitions, data quality, ownership, and audience. A maturity score can obscure a critical unaddressed weakness if leaders focus on the average.

| Framework activity | Evidence | Audit question |
| --- | --- | --- |
| Adoption and scope | Approval, boundary, version | Does the chosen scope cover critical assets? |
| Tailoring | Risk rationale and control selections | Are exclusions approved and still valid? |
| Implementation | Procedures, configurations, records | Does practice match the stated control? |
| Assurance | Test method, samples, findings | Is evidence sufficient and independent where needed? |
| Governance | Reporting, acceptance, remediation | Do leaders act on material gaps? |

## Make an objective conclusion

Use the framework as a source of criteria only after confirming its applicability and the organization's adoption. Gather evidence from policies, control owners, configurations, records, assessments, incidents, and governance decisions. Explain the scope and limitations of each source. Corroborate claims that materially affect the conclusion.

For the company, a defensible conclusion might state that framework references are present, but control selection and exception approval lack traceability. This is different from concluding that the organization is insecure in every respect. Recommendations should strengthen risk-based selection, ownership, evidence, and review of accepted gaps. Follow-up should verify that decisions are made and controls operate, not merely that the framework name remains in policy.

## Use maturity claims as prompts for evidence

A maturity rating can help management discuss capability over time, but the scale and evidence rules should be clear. Ask whether ratings describe policy, deployment, consistent operation, measurement, or improvement. Review who assigned each score and whether independent challenge occurred. Compare ratings with incidents and open findings. A high overall score should not conceal one critical control gap that threatens a key service.

:::exam-lens Evaluate adoption and operation
Assess scope, governance, risk-based tailoring, control implementation, evidence, exceptions, and oversight. Framework alignment is meaningful when it supports accountable decisions and demonstrable safeguards.
:::
