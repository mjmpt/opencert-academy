---
id: cism-l-4.a1
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4a1]
title: Build an incident response plan with clear authority
summary: "Define activation, roles, decision rights, coordination, and fallback paths before an incident begins."
scenario: "Ransomware affects a customer service platform. The response plan lists the security director as incident lead, but that person is travelling and no alternate can approve containment or customer communication."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["incident response plan"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "Incident Response Recommendations and Considerations for Cybersecurity Risk Management"
    checked: 2026-12-31
    expect: ["Incident Response Recommendations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Treat the plan as a decision guide

An incident response plan describes how the organization prepares for, coordinates, and manages security incidents. It should connect to business continuity and disaster recovery arrangements. It must help people act under pressure. A plan that only lists contacts or tools may not explain when to activate, who decides, or how the organization protects business services during response.

The ransomware scenario exposes an authority gap. The named lead is unavailable, and no alternate can approve containment or customer communications. The organization should define primary and alternate roles before an incident. It should also specify which decisions each role can make, when escalation is required, and how the team records the decision.

Plan for outcomes. The goal may be to detect and contain threats, preserve evidence, reduce harm, meet obligations, and restore trusted operations. Not every incident needs the same actions. The plan should provide a structure that can adapt to event type, severity, service, and impact.

## Define activation and authority

State how incidents are identified and who can declare or escalate them. Define thresholds using impact, scope, threat, affected services, and uncertainty. Avoid relying on one score from a monitoring tool. An analyst may identify a likely event, while an incident manager coordinates severity and business response.

Delegation should be explicit. The alternate lead needs authority to activate response, request resources, and make time-sensitive decisions within defined limits. Some actions may require executive or legal approval. If the primary decision maker is unavailable, the plan should route to a named alternate, not leave the team waiting.

| Plan element | What to define | Example decision |
| --- | --- | --- |
| Activation | Event criteria and who can open response | Is the customer platform impact sufficient to activate the team? |
| Roles | Primary and alternate responsibilities | Who coordinates technical and business work? |
| Containment | Approval limits and safety constraints | Can the alternate isolate one service? |
| Communications | Fact validation and approval route | Who approves a customer notice? |
| Escalation | Triggers and next authority | When does the executive sponsor take over? |

## Assign response roles

The response team may include security, IT operations, service owners, legal, privacy, communications, human resources, procurement, and external providers. Assign roles by function, not only individual names. Maintain current contacts and alternates. A team member should know what information to bring and what decision they can make.

Technical responders investigate and contain. Business owners explain service impact and operational priorities. Legal and privacy advisers assess obligations. Communications staff coordinate approved messages. Executives decide material tradeoffs and allocate resources. These roles may be combined in a small organization, but the decision boundaries should remain clear.

Suppliers can be part of response. Contracts should identify notification, support, evidence, and coordination duties. The plan should specify how a provider is contacted and what happens if its portal or primary contact is unavailable. The organization still needs an internal owner to coordinate the relationship and assess business consequences.

## Connect incident response to continuity and recovery

Incident response manages the security event and its effects. Business continuity focuses on sustaining priority operations during disruption. Disaster recovery restores technology and information services. The plans need shared assumptions, contacts, triggers, and dependencies, but each has a distinct purpose.

For ransomware, containment may require taking a platform offline. Continuity procedures can move customer service to a safe alternate process. Recovery planning determines how to restore systems and data. A response plan should not declare a system safe merely because it is available again. Recovery needs trusted sources, validation, and business acceptance.

Identify dependencies across plans. A response team may rely on identity, communications, logging, and supplier support. If an incident affects those dependencies, provide alternate paths. Keep emergency contact methods outside the systems likely to be unavailable.

## Preserve evidence and records

The plan should explain how responders preserve relevant evidence while limiting harm. Identify logging sources, chain-of-custody expectations, access controls, and approved storage. Evidence needs may vary by legal duty, investigation, and business context. Legal advisers can help define requirements.

Maintain a decision log with time, role, facts known, alternatives, decision, and follow-up. This record supports coordination and later review. It should distinguish confirmed observations from working hypotheses. During an incident, assumptions can change quickly.

Avoid allowing response activity to destroy useful information without considering the consequences. Some containment actions can remove volatile evidence or interrupt business services. The incident lead should coordinate with technical and legal advisers, but act promptly when delay could increase harm. The plan should define emergency authority for these tradeoffs.

## Keep the plan current

Plans become stale as staff, services, suppliers, and technology change. Assign an owner to review contacts, dependencies, activation criteria, and communication paths. Update the plan after acquisitions, major architecture changes, incidents, exercises, and changes in legal or contractual duties.

Keep the operational version accessible during an outage. Staff should know how to find it without relying on a compromised identity service. Use controlled copies, protect sensitive information, and communicate updates. Do not distribute confidential response details broadly without need.

Test the plan. A tabletop can reveal unclear roles, inaccessible contacts, or conflicting assumptions. A technical exercise can test containment and evidence collection. Record findings with owners and due dates. Plan updates should reflect lessons and be checked in a later exercise.

## Apply the exam lens

When asked about response planning, look for clear activation criteria, accountable roles, delegated authority, alternate contacts, evidence handling, and links to continuity and recovery. A plan should allow action when the primary leader is unavailable.

The best response resolves governance gaps before an incident. It does not depend on one person, a single tool, or a contact list. It defines what decisions can happen at each level and how the organization escalates when impact exceeds authority.

:::brief Alternate lead
The organization names an alternate incident lead with authority to activate response and isolate a defined service. Customer notices require legal and executive review. The team tests both contacts and records how decisions move when the primary director is unreachable.
:::

## Manage the incident room and update cycle

The plan should explain how the incident lead establishes a working rhythm. Set a current status summary, next update time, open decisions, and owners. Keep technical work from becoming disconnected from business decisions. The lead can run short coordination meetings while analysts continue investigation. Record decisions in the case record, not only in meeting notes.

For the unavailable director, the alternate lead should know how to reach service owners and executives, where to find the plan, and how to obtain emergency resources. Test access to the plan without normal corporate identity. Store a protected offline copy or another approved access method. Review contacts after staff and supplier changes.

If response spans several regions, identify whether local leaders can act under delegated rules or must escalate to a central authority. Time zone differences and local obligations may affect timing. Define how regional facts reach the enterprise lead and how central decisions are returned to local responders. The plan should avoid parallel, conflicting incident commands.
