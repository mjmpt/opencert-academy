---
id: cisa-l-1A3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1A3]
title: "Build an audit plan around risk and evidence"
summary: "A credit union has limited audit hours, a new online account opening service, and an overdue review of a legacy reporting system. The audit lead must choose what to examine first and explain why the selected work matters."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Risk-Based Audit Planning", "Conduct audits in accordance with IS audit standards and a risk based IS audit strategy"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "Guide for Conducting Risk Assessments"
    checked: 2026-12-31
    expect: ["providing senior leaders/executives with the information needed to determine appropriate courses of action in response to identified risks", "risk assessments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A credit union has limited audit hours, a new online account opening service, and an overdue review of a legacy reporting system. The audit lead must choose what to examine first and explain why the selected work matters.
:::


## Why risk shapes the audit plan

An audit plan is a reasoned choice about where limited assurance resources can provide the most useful information. A calendar that repeats last year's schedule may miss a new service, a major change, or a developing threat. Risk-based planning begins with organizational objectives and the ways technology could prevent those objectives from being met. It then weighs the evidence available, the control environment, prior results, and the cost of delay.

Risk does not mean only a security vulnerability. It includes the possibility that a process fails, information is inaccurate, obligations are missed, or a service cannot support its users. A system can be technically secure and still produce unreliable financial reports. A well-controlled process can become high risk after a merger changes access paths and ownership. Planning should consider the business consequence, not only the technology label.

For the credit union, the new online account service handles identity data and affects customer onboarding. The legacy report system may also matter if leaders use its totals to make financial or regulatory decisions. The lead should compare the exposure and uncertainty of both areas, rather than automatically ranking new technology above old technology.

:::brief Choosing between a new service and an old report
The account service launched recently with a vendor identity component. Management says it passed release testing, but the audit team has not reviewed the vendor's access model or the exception process for identity mismatches. The report system is old, but the finance team has reconciled its output and no significant changes occurred this year. A risk-based plan may place the new service first because important controls and dependencies remain unverified. It should still record why the report system was deferred and what event would trigger an earlier review.
:::

## Define the planning universe

Before ranking work, identify the systems, processes, locations, providers, and information that support important objectives. Sources include the business strategy, system inventory, architecture maps, risk register, incident records, project portfolio, vendor register, prior audit findings, compliance obligations, and interviews with accountable managers. No single source is complete. A system inventory may omit spreadsheets maintained by staff. A risk register may lag behind a reorganization.

Set a planning horizon and gather facts about change. New services, acquisitions, cloud migrations, major patches, leadership changes, new laws, and unresolved incidents can change the risk picture. A control that worked last year may not cover a new integration. A process that once relied on a central team may now have local administrators. The plan should reflect the current environment and note assumptions that remain uncertain.

The audit universe is a model, not an assurance result. Listing a system does not prove that the system exists as described or that its owner understands the risks. During planning, validate important entries through corroborating sources. For a critical account platform, compare the architecture diagram with procurement records, identity provider configuration, and a conversation with the service owner. A mismatch can itself affect scope and priority.

## Evaluate risk using evidence and context

NIST SP 800-30 describes risk assessment as a way to give leaders information for choosing responses to identified risks. An auditor can use risk assessment thinking to organize planning, while maintaining the distinction between management's risk decisions and audit's independent evaluation. Management owns the business risk and decides how to respond. Audit evaluates whether the process and controls are suitable and whether residual exposure is understood.

For each candidate engagement, consider the business impact if the process fails, the likelihood or plausibility of the event, existing controls, changes in the environment, and how much uncertainty remains. Include direct financial effects, service interruption, privacy harm, inaccurate decisions, contractual consequences, and regulatory exposure when relevant. Do not assign numerical scores unless the organization has a defined and repeatable method. A score with false precision can hide weak assumptions.

Evidence sources have different strengths. A recent incident record may show a demonstrated failure. A design change may expose a new weakness even before an incident occurs. A manager's concern can identify an area for inquiry, but should be corroborated. A clean prior audit result is relevant, but it does not guarantee current effectiveness. Ask whether the system, threat conditions, ownership, or criteria changed since the prior work.

An audit lead should record why a candidate area is high priority. For example: the service is new, the identity provider is operated by a vendor, customer identity mismatches can open accounts incorrectly, and the exception workflow has not been independently reviewed. This is stronger than writing “high risk” with no basis. It allows a reviewer to challenge assumptions and allows the plan to be updated when facts change.

## Prioritize without turning the plan into a score contest

A ranked list can help compare proposals, but a score should not make the decision automatically. Two engagements may receive the same score while one addresses a mandatory obligation and the other a discretionary improvement. A low-likelihood event can still deserve attention when impact is severe. A high-impact service may have mature controls and strong monitoring, which changes the remaining risk but does not erase the importance of oversight.

Consider at least four planning dimensions:

| Dimension | Planning question | Example evidence |
| --- | --- | --- |
| Objective impact | What important service, decision, or obligation depends on this area? | Service maps, financial reports, business impact analysis |
| Change and exposure | What changed, and who or what can reach the system? | Project records, access paths, vendor dependencies |
| Control uncertainty | How much evidence exists that controls are suitable and working? | Prior findings, monitoring, exceptions, independent testing |
| Timing and constraints | When can the work be done, and what event makes delay costly? | Release dates, contract renewals, seasonal processing |

The audit director should also consider coverage across the plan. Repeatedly reviewing the same accessible systems can leave difficult areas untouched. A balanced plan may include a deep review of a high-risk service, targeted work on a known issue, and a smaller sample of lower-priority areas. The goal is justified coverage, not equal hours for every system.

## Scope the selected engagement

Once an area is selected, define a scope that answers the planning concern. For the account service, the concern is not simply “online banking security.” It may be whether new account identity checks, privileged vendor access, and exception handling are controlled. State what systems and providers are included, which period is covered, what locations or customer segments are excluded, and which criteria will be used.

Translate the risk concern into audit objectives. “Determine whether identity mismatches are resolved before account activation” is testable. It points toward a population, a decision point, and evidence. “Make sure onboarding is secure” is too broad. It does not specify what a successful result means.

Plan procedures that can answer each objective. Inspect configuration and access records. Trace a sample from the customer request to the activation decision. Compare exception records with supporting evidence. Interview the operator about overrides, then corroborate the explanation with system logs or workflow history. If the system owner cannot provide a reliable population, plan how to establish completeness before sampling.

Estimate skills, time, and access needs. A vendor-managed component may require contract rights or an audit report. A complex identity integration may require a technical specialist. If the necessary evidence cannot be obtained, record the constraint early and consider an alternative procedure. Do not promise assurance that the available evidence cannot support.

## Update the plan when risk changes

An annual plan is not frozen. A new incident, emergency acquisition, major migration, or newly identified regulatory requirement may justify reordering approved work. A follow-up can be necessary when a high-risk finding remains unresolved. Changes should be documented so governance stakeholders understand why planned work was added, deferred, or narrowed.

Use a trigger-based update. For instance, if the identity provider contract changes or a serious access incident occurs, revisit the online account review. If the reporting system is migrated to a new platform, its prior low change risk no longer applies. If a regulator changes a requirement, confirm whether the new rule affects the selected criteria and period.

Track deferrals with reasons and owners. “Deferred because capacity is limited” is incomplete. State the risk accepted by the organization, who approved the deferral, what monitoring remains in place, and the condition for reconsideration. Audit should present the exposure and alternatives. It should not silently assume management's risk acceptance.

## A practical planning record

For each proposed engagement, keep a concise record of the objective, risk concern, evidence sources, rating rationale, prior coverage, proposed scope, expected users, skills, timing, dependencies, and constraints. Connect the proposal to the organization's goals. This makes the plan explainable to senior leadership and useful when priorities shift.

The plan is an input to governance, not a substitute for governance. Senior leaders decide the resources available and the level of risk they are willing to accept. Audit leadership explains what the proposed plan can cover and where gaps remain. If the board approves a plan that omits an important area, the gap should remain visible. A plan's completeness cannot be inferred from its length or number of scheduled reviews.

## What this objective tests

In a scenario, distinguish risk-based priority from simple recency or convenience. Identify the business objective, material change, control uncertainty, and evidence that supports the concern. Then choose a scope and procedures that can answer a precise question. Strong planning makes assumptions, deferrals, and evidence limits visible. It does not confuse management's risk acceptance with audit's conclusion.

:::exam-lens Choose the audit work that reduces important uncertainty
Prefer a plan grounded in current evidence and organizational impact. The highest priority is not always the newest technology or the system with the most dramatic label. Look for a material objective, a plausible exposure, and a control area where independent work can produce useful evidence.
:::
