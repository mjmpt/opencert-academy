---
id: cism-l-1.b2
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-1b2]
title: Align security decisions with enterprise architecture
summary: "Use business capabilities, dependencies, and trust boundaries to guide security architecture across a changing enterprise."
scenario: "A retailer is moving order fulfillment to a cloud service. The design includes customer identity, warehouse devices, payment events, and a supplier API, but the project diagram shows only application boxes."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["enterprise architecture"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "Risk Management Framework for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Risk Management Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Read architecture as a business map

Enterprise architecture describes how business capabilities, information, applications, and technology fit together. Security architecture should align to that wider picture. It describes how the organization protects those capabilities and information across the systems that support them. A security design disconnected from enterprise architecture can miss dependencies, duplicate controls, or impose a restriction that blocks a required process.

The retailer’s fulfillment service is more than a cloud application. It depends on identity, payment events, supplier interfaces, warehouse connectivity, inventory records, and customer communication. A security manager needs to understand which capabilities depend on each component and what failure means to the business. Architecture work begins with the service outcome and its dependencies, not with a product diagram.

Ask business owners to describe the critical processes and acceptable interruption. Ask system owners to identify information handled, trust relationships, and upstream and downstream services. Ask technology teams where identity is asserted, where data is copied, and what happens when a dependency is unavailable. These perspectives form a shared map. Without them, security reviews often test only the components that are easiest to see.

## Trace business capabilities to systems and information

Start with the capabilities the organization needs, such as placing orders, validating payment, updating stock, and notifying customers. Map each capability to the processes, people, applications, data, and infrastructure that support it. Mark external services and manual workarounds. The goal is not to document every technical detail. It is to find critical paths and security decisions that affect them.

For each important flow, identify what information crosses a boundary, why it is needed, who can access it, and how the organization verifies the receiving party. A payment event might travel from the order service to a processor and then to a reconciliation system. Each handoff has an owner and a purpose. If the architecture shows only “payment integration,” reviewers cannot assess access, integrity, or failure behavior.

Use consistent labels for systems and data. A diagram should distinguish production from test environments, customer data from operational telemetry, and internal services from supplier endpoints. If the same label means different things across teams, the diagram will mislead. Keep an owner and date with each view. Architecture is a working model that changes with the enterprise.

## Identify trust boundaries and control responsibilities

A trust boundary is a point where assumptions about identity, control, or responsibility change. Examples include an internet-facing API, a supplier connection, a separate administrative plane, or a handoff between a customer’s service and a provider. The security design should identify what must be verified at each boundary. Do not assume that a network location proves a user or workload is authorized.

In the retail design, warehouse devices may have limited functions but connect to the order service. The supplier API may be operated outside the retailer’s direct control. A payment processor may return status events that influence fulfillment. The architecture should identify identities for users and services, permitted data, authentication methods, integrity checks, monitoring, and failure handling. Exact controls depend on the risk and environment, but the decision should be explicit.

A responsibility boundary matters as much as a technical boundary. The cloud provider may operate infrastructure, while the retailer configures identities and application access. The supplier may secure its endpoint, while the retailer controls what data it sends. A shared responsibility description should be specific to the service and contract. “The provider handles security” is too broad to guide implementation or review.

| Architecture question | Why it matters | Evidence to request |
| --- | --- | --- |
| Which business capability depends on this component? | Establishes impact and priority | Service map and business owner confirmation |
| What crosses each boundary? | Reveals exposure and required protection | Data flow with purpose and classification |
| Which identity can initiate the action? | Establishes authorization assumptions | User and workload identity paths |
| Who operates each safeguard? | Prevents control ownership gaps | Responsibility map and service terms |
| What happens when a dependency fails? | Exposes resilience and unsafe fallback | Failure scenario and recovery design |

## Compare current and target states

Architecture decisions often happen during migration. Build a current state that captures important dependencies and controls. Then describe the target state and the transition path. A target diagram alone can hide temporary risks. A migration might run old and new identity services in parallel, copy records to a staging environment, or allow temporary supplier connectivity.

For each transition, identify data movement, access, logging, rollback, and exception owners. Define when temporary paths expire. If a team cannot meet the target design before launch, document the gap and options. A security exception should have an owner, rationale, safeguards, and review trigger. It should not become an invisible permanent part of the target architecture.

Compare options against business outcomes and constraints. A centralized service may improve consistency but create a concentration point. A separate regional service may reduce latency or meet a location requirement but create uneven control coverage. A supplier integration may reduce internal workload but add dependency and assurance needs. The security manager should frame these tradeoffs for the decision owner, not declare one architecture universally correct.

## Use architecture to guide control selection

Architecture helps place controls where they protect the intended boundary. Identity controls belong at meaningful access paths. Data protections should follow information through storage, transfer, and use. Monitoring should cover critical actions and dependencies. Resilience measures should reflect how a business service can fail and recover. Avoid selecting controls from a catalog without checking whether they address the actual risk.

For the order service, the project team should trace an order from customer entry through payment confirmation, warehouse fulfillment, and customer notice. At each step, ask what could be altered, exposed, delayed, or misrouted. Identify who can make administrative changes. Determine whether supplier events are authenticated and whether duplicate or delayed events can create incorrect orders. Record design decisions and owners. This analysis can reveal business logic risk that a network diagram misses.

Security architecture also needs to fit enterprise standards. Reuse approved patterns when they fit. If a new requirement makes a pattern unsuitable, document the reason and route the exception to the proper authority. Reuse should not mean copying a control without checking new data, users, dependencies, or threat conditions.

## Govern architecture changes over time

Major changes should trigger architecture review before commitments become difficult to reverse. Triggers may include a new business capability, acquisition, provider change, new information category, material threat, or change in legal requirements. The organization should define who initiates review and what information is required. Architecture decisions should remain linked to risk decisions and investment approvals.

After release, compare the deployed service with the approved view. Sample actual identities, integrations, data destinations, and logging. If production differs, determine whether the difference is approved, accidental, or evidence that the design assumptions were wrong. Update diagrams and control records when the change is accepted. Outdated architecture can make incident response and future planning unreliable.

During an incident, the architecture map can help identify affected services and external parties. It can also show recovery dependencies. This is one reason to maintain a compact, accurate view instead of producing a diagram only for project approval. Owners should be able to use it during change planning and disruption.

## Apply the exam lens

When a scenario describes new technology or a migration, identify the business capability, data flow, identity path, trust boundary, and external dependencies. Then determine whether security architecture aligns to enterprise architecture and whether owners can operate the selected controls. A box-level diagram or vendor feature list is not enough.

If architecture conflicts with business requirements, clarify the outcome and present options with risk and operational effects. If the design changes after approval, reassess assumptions and update affected control ownership. The best response creates a traceable design decision that business owners and operators can use.

:::brief Architecture review
The retailer adds a service map for order, payment, warehouse, and supplier paths. Each boundary has a named owner and evidence need. The migration plan includes temporary paths, rollback conditions, and review dates. The release board can now see which service outcomes depend on each security decision.
:::
