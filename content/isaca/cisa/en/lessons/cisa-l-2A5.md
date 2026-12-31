---
id: cisa-l-2A5
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2A5]
title: "Audit how enterprise risk is owned and monitored"
summary: "A manufacturer relies on cloud systems, operational technology, and a small set of suppliers. Its risk register lists technology risks, but leadership cannot tell how they combine or who must act when exposure exceeds tolerance."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Enterprise Risk Management", "Evaluate the organization's enterprise risk management (ERM) program"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "Managing Information Security Risk: Organization, Mission, and Information System View"
    checked: 2026-12-31
    expect: ["integrated, organization-wide program for managing information security risk", "risk management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A manufacturer relies on cloud systems, operational technology, and a small set of suppliers. Its risk register lists technology risks, but leadership cannot tell how they combine or who must act when exposure exceeds tolerance.
:::


## Enterprise risk needs a common view

Enterprise risk management gives leadership a way to identify, assess, respond to, and monitor risks that could affect objectives. Technology risk is part of that view. It can affect production, customer service, financial reporting, safety, privacy, and strategic change. A risk register that separates every concern into a technical silo may fail to show how dependencies combine.

The manufacturer relies on cloud systems, operational technology, and suppliers. A supplier outage could delay production, while weak network separation could allow an IT incident to affect industrial systems. The auditor should determine whether management identifies these relationships, assigns owners, evaluates exposure against risk appetite, and reports material changes to decision makers.

:::brief Three risks, one business impact
An identity provider outage prevents staff from accessing cloud scheduling. A supplier delay affects production parts. A plant network change may expose an operational system to corporate devices. Each risk appears in a different register. The enterprise process should show their combined effect on production continuity, the accountable executives, and the actions that reduce exposure.
:::

## Understand risk appetite and tolerance

Risk appetite expresses the type and amount of risk leadership is willing to pursue or retain to achieve objectives. Tolerance describes acceptable variation in a particular objective or measure. Definitions and terminology vary, so the auditor should inspect the organization's approved model and test how it is used.

Statements such as “low tolerance for outages” are not enough unless leaders connect them to decisions and monitoring. A service may have a recovery objective, capacity threshold, or supplier dependency limit. Measures should indicate when exposure approaches a boundary and who must respond. Risk limits that are never reported or enforced have little governance effect.

Management owns risk decisions. The risk owner understands the objective, evaluates response options, and accepts residual risk within delegated authority. Audit independently evaluates whether the framework and controls are suitable and whether risk information is reliable. Auditors should not become the owner of the business risk they later assess.

## Examine the risk process end to end

Trace how risks enter the enterprise view. Sources may include strategy changes, incidents, audits, projects, vendor reviews, regulatory updates, threat information, operational metrics, and business continuity analysis. Determine how teams identify a risk, describe its cause and consequence, estimate likelihood and impact, choose a response, and monitor residual exposure.

Look for consistent definitions. One unit may call a supplier delay an operational risk. Another may record it as a continuity concern. Inconsistent labels can make aggregation difficult. The framework should allow risks to be compared without erasing their context. A common taxonomy can help, but should not force every issue into a category that hides the actual scenario.

Evaluate whether assessments consider inherent risk and existing controls. The organization should distinguish the exposure before safeguards from residual risk after safeguards. If a risk rating falls because a control is listed, verify whether that control is implemented and effective. A policy or purchase order cannot justify a lower rating without evidence.

## Check ownership and response authority

Each material risk should have an owner with authority to make or obtain decisions. The owner should understand the risk, track actions, and report changes. A risk coordinator may maintain the register, but administrative ownership does not replace business accountability.

Response options can include avoidance, reduction, sharing, or acceptance, depending on the organization's framework and obligations. The auditor should inspect the rationale, expected effect, cost, dependencies, and approval. A mitigation plan needs an owner, deadline, milestones, and evidence of completion. A transferred risk through insurance or a vendor contract may leave operational, legal, or reputational exposure with the organization.

If residual risk exceeds delegated authority, the escalation path should lead to an authorized decision maker. The record should show who accepted the exposure, what information was available, the duration, and conditions for reconsideration. An expired acceptance should not remain in the register as if it were current.

| ERM element | Audit question | Evidence |
| --- | --- | --- |
| Risk identification | Do sources cover strategy, operations, change, suppliers, and incidents? | Risk process, interviews, incident and project records |
| Assessment | Are causes, consequences, likelihood, and impact defined consistently? | Criteria, scenario analysis, supporting data |
| Ownership | Can an accountable person act within delegated authority? | Role assignments, approvals, escalation records |
| Response | Does the action address exposure and dependencies? | Treatment plan, milestones, control evidence |
| Monitoring | Do leaders see changing exposure and overdue action? | Risk reports, thresholds, meeting decisions |

## Evaluate aggregation and interdependence

Enterprise leaders need to understand concentrations and shared dependencies. Several business services may depend on the same cloud region, identity provider, network carrier, or specialist supplier. Separate low ratings can obscure a large combined impact. The risk process should identify common causes and correlated events where they matter to objectives.

Aggregation should not create false precision. Adding ordinal scores from unrelated scales does not produce a meaningful enterprise value. If the organization uses quantitative analysis, examine assumptions, data, uncertainty, and model validation. If it uses qualitative assessment, ensure that categories have definitions and that leadership understands what they mean.

Scenario analysis can help leaders see how events propagate. For a cloud identity outage, ask which services stop, which emergency access routes remain, what manual operations are possible, and how long recovery takes. Compare those results with service objectives and supplier commitments. A scenario that ignores dependencies can make resilience appear stronger than it is.

## Examine reporting and challenge

Risk reporting should tell leaders what changed, where exposure exceeds tolerance, what actions are late, and which decisions are needed. Check whether reports are timely, accurate, and tailored to the decision level. Operational managers may need specific events. Executives may need concentration and trend information. The board may need material risk, appetite alignment, and major response choices.

Challenge is important. Risk owners should be able to question assumptions and evidence. Independent risk, compliance, or security functions may provide review. Internal audit provides separate assurance. The organization can structure these responsibilities in different ways, but the roles should not be confused. A risk function that writes the assessment may not be the same as a business owner accepting the exposure.

## Worked review of the supplier outage scenario

The auditor selects a critical supplier and traces its risk from service inventory to enterprise reporting. Inspect the contract, business impact analysis, incident history, continuity test, risk assessment, response plan, and leadership review. Confirm who owns the service, which systems depend on it, and whether the supplier concentration is visible in the organization's broader risk view.

The team tests one risk treatment. If management chose a backup provider, check whether the backup can supply equivalent parts within the required period and whether the process was exercised. If management accepted the risk, verify approval authority and the rationale. If the report says risk is low because a contract contains service credits, determine whether credits address production interruption or only recover a financial amount.

## Report weaknesses in the process

A finding should distinguish missing risk information from a control failure. If the register lacks dependency data, report the gap and its effect on enterprise decisions. If a response plan exists but is not tested, explain what evidence is missing. Avoid asserting that the organization has no risk management simply because one record is incomplete.

Recommendations can clarify ownership, connect risk sources, define escalation thresholds, and improve monitoring. Management chooses its response. Audit should communicate risk that remains above tolerance and track whether accepted exposure is reviewed when conditions change.

## What this objective tests

Look for a complete process from identification through monitoring, with clear owners and authority. Test whether controls and dependencies support ratings. The strongest answer evaluates how leadership uses risk information rather than merely checking whether a register exists.

:::exam-lens Follow risk through ownership and action
Choose the response that connects risk to objectives, verifies control evidence, identifies an accountable owner, and checks whether leaders monitor residual exposure. A risk score without its assumptions and decision path is weak evidence.
:::
