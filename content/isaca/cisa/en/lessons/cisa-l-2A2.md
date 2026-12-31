---
id: cisa-l-2A2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2A2]
title: "Connect technology strategy to enterprise governance"
summary: "A regional health network is consolidating its patient systems. The board approved a digital access goal, but technology teams have different priorities, and nobody can show who owns the final decisions."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Organizational Structure, IT Governance, and IT Strategy", "Evaluate the effectiveness of IT governance structure and IT organizational structure"]
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT Enterprise Governance of Information and Technology"
    checked: 2026-12-31
    expect: ["governance system works", "align governance objectives with business priorities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional health network is consolidating its patient systems. The board approved a digital access goal, but technology teams have different priorities, and nobody can show who owns the final decisions.
:::


## Governance connects decisions to outcomes

Information technology governance defines how the organization directs and monitors its use of technology. It helps leadership ensure that investments support enterprise objectives, risks have accountable owners, and performance is visible. Governance is broader than an IT department's management structure. Business units, finance, legal, privacy, security, vendors, and the board may all have roles in technology decisions.

The health network's board approved a goal to give clinicians secure access to patient information across locations. That goal needs translation into technology priorities, architecture choices, funding, risk decisions, and measures of success. If teams focus only on deploying a single portal, they may overlook identity, data quality, service reliability, and clinical workflow. Governance keeps the investment connected to the business outcome.

:::brief Two teams, conflicting priorities
The infrastructure group wants to consolidate identity platforms to reduce support cost. The clinical team wants a fast rollout for a new patient service. Both plans affect the board's access goal. An effective governance process identifies the tradeoff, evaluates cost, risk, and benefits, assigns a decision owner, and records the rationale. An auditor should look for this decision path, not assume a steering committee's existence proves that governance works.
:::

## Distinguish governance from management

Governance evaluates needs, sets direction, and monitors whether outcomes are achieved. Management plans and executes the activities that follow that direction. Exact role names vary by organization, so the auditor should compare responsibilities with the approved governance model rather than rely on titles.

The board may oversee strategy and risk appetite. An executive committee may prioritize investments. A technology leadership team may plan architecture and operations. Service owners may make delegated decisions within approved limits. A clear model states who can approve funding, accept risk, set standards, and resolve conflicts.

The auditor should check that management's responsibilities do not blur oversight. A board committee that approves day-to-day system changes may be operating below its intended level. An IT department that accepts enterprise privacy risk without delegated authority may exceed its role. Responsibilities should be documented and understood by participants.

## Evaluate structure and decision rights

Organizational structure influences how information moves and how decisions are challenged. A centralized IT model may standardize controls but be slow to respond to local needs. A decentralized model may allow faster service delivery but create duplicated tools and inconsistent safeguards. Neither structure is effective by itself. The governance model must define common responsibilities, decision limits, and escalation paths.

Map key decisions to owners. Who approves enterprise architecture? Who can accept a technology risk above tolerance? Who resolves a dispute between a business sponsor and security? Who verifies that a major investment delivers its expected outcome? Who monitors a vendor that operates a critical service? For each decision, identify the authority, required evidence, and record of the outcome.

Look for conflicts of interest and incompatible duties. A project sponsor may advocate for delivery while a risk function challenges assumptions. An independent oversight role should have access to decision makers and enough authority to escalate material issues. If the same manager designs, approves, operates, and reviews a high-risk control, the organization may need additional challenge.

## Align strategy, architecture, and funding

Technology strategy should show how capabilities, investments, and operating priorities support enterprise objectives. It should account for current systems, target state, resource limits, dependencies, and risks. An architecture roadmap can express how systems and data flows will change over time. The roadmap should have owners and transition plans, not exist only as a diagram.

For patient access, the architecture may connect an identity service, clinical applications, devices, and external providers. The strategy should address identity proofing, authorization, data sharing, resilience, and privacy. Funding decisions should include the operating costs and support skills needed after launch. A project that is funded for implementation but not ongoing monitoring may fail to deliver its intended value.

Governance should connect investment proposals to business cases and measurable outcomes. If the expected benefit is reduced duplicate records, leaders should define how they will measure data quality and who owns correction. If the benefit is faster clinician access, leaders should measure time to access and examine security exceptions. Measures should not reward activity alone, such as number of systems migrated.

| Governance decision | Evidence of effective practice | Warning sign |
| --- | --- | --- |
| Set technology direction | Approved priorities tied to enterprise goals | IT roadmap has no business owner |
| Prioritize investment | Documented comparison of benefits, risks, cost, and capacity | Projects approved only by sponsor influence |
| Assign accountability | Clear decision rights and service ownership | Multiple teams assume another team is responsible |
| Monitor performance | Measures reviewed and acted on by accountable leaders | Dashboards exist without thresholds or decisions |
| Resolve risk conflict | Escalation path and recorded risk acceptance | Unresolved exceptions remain informal |

## Use performance information to direct action

Governance bodies need timely, relevant information. A dashboard can show availability, investment progress, incident trends, capacity, vendor performance, and risk indicators. Measures should have definitions, sources, owners, thresholds, and review schedules. A metric without a decision attached may create activity without oversight.

The auditor should check whether reports are accurate and whether leaders use them. If a board receives availability figures but not major service failures, the report may omit important context. If a risk indicator stays above threshold for several periods without action, investigate whether leadership accepted the risk, misunderstood the measure, or lacked authority to respond.

Avoid relying only on retrospective measures. A service may meet its uptime target while capacity demand is increasing and recovery testing is overdue. Leading indicators, incident information, and change plans can expose emerging risks. The governance process should decide which indicators matter for each objective.

## Test governance through a real decision

A practical audit traces one major decision from business objective to outcome. Select the consolidation proposal. Inspect the business case, architecture review, risk analysis, funding decision, assigned owners, and progress report. Confirm that the decision maker had authority and that alternatives were considered. Interview participants to understand how the process worked, then corroborate their descriptions with records.

Next, determine whether the decision was implemented as approved. Trace project changes, risk exceptions, and benefit measures. If leadership approved a conditional rollout, check whether conditions were met. If a risk was accepted, confirm the authority and duration of acceptance. A committee minute that says “approved” may not show what was approved or what conditions applied.

If the organization has no clear decision record, ask whether this is an isolated documentation gap or evidence that governance is informal. Review other significant decisions and interview responsible leaders. The audit should avoid judging governance from one committee chart alone. Effective governance is demonstrated by decisions, accountability, challenge, monitoring, and action.

## Identify gaps without prescribing an org chart

Organizations can use different structures while meeting governance objectives. The auditor should not prescribe a centralized CIO model or require a committee for every decision. Instead, assess whether the existing structure defines authority, separates conflicting roles where needed, supports timely decisions, and makes accountability clear.

A small provider may combine several roles. It can still document who approves risk, who reviews sensitive changes, and who reports to the board. A large network may have multiple committees, but those bodies can still overlap or leave gaps. Evaluate how the structure works in practice.

Recommendations should address the observed weakness. If strategy is disconnected from investment, improve the decision criteria and oversight of expected outcomes. If risk ownership is unclear, assign accountability and define escalation. If performance reports arrive late, clarify data owners and reporting cycles. Avoid recommending a new committee when the real problem is missing evidence or authority.

## What this objective tests

Look for alignment between enterprise objectives, technology direction, decision authority, risk ownership, and performance monitoring. The strongest answer follows an actual governance decision and tests whether leadership received accurate information and acted within its role.

:::exam-lens Test decisions, not organization charts
Choose the response that evaluates authority, alignment, accountability, and monitoring in practice. A committee, policy, or strategic plan is only evidence that a structure exists; it does not prove that the structure delivers outcomes.
:::
