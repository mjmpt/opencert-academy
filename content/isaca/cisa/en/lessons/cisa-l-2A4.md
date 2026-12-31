---
id: cisa-l-2A4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2A4]
title: "Use enterprise architecture to evaluate alignment and risk"
summary: "A regional health network is consolidating patient applications. Several sites use separate identity stores, duplicate data feeds, and local reporting tools. The audit must assess whether the target architecture supports business goals and controlled change."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Enterprise Architecture and Considerations", "Conduct periodic review of information systems and enterprise architecture"]
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT Enterprise Governance of Information and Technology"
    checked: 2026-12-31
    expect: ["align governance objectives with business priorities", "unique goals, risks and needs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional health network is consolidating patient applications. Several sites use separate identity stores, duplicate data feeds, and local reporting tools. The audit must assess whether the target architecture supports business goals and controlled change.
:::


## Architecture is a model of how technology supports the enterprise

Enterprise architecture describes relationships among business capabilities, processes, information, applications, technology, and external services. It helps leaders understand the current environment, plan a target state, and manage transition. An architecture model is useful when it informs decisions. A collection of diagrams that nobody maintains is not effective oversight.

The health network has duplicate patient data feeds and local identity stores. These may create inconsistent records, extra access paths, and support cost. The audit should determine whether the architecture has a clear owner, reflects how services actually work, and supports the network's goal of reliable patient access. It should also examine whether leaders consider risk and operating capacity when approving the target state.

:::brief The target diagram omits a local reporting tool
The enterprise diagram shows one patient portal and a central identity service. A clinic manager explains that staff use a local reporting tool with a separate account list. The auditor should reconcile the diagram with inventory, procurement, identity records, and data flows. The omission may indicate shadow IT, incomplete architecture governance, or a legitimate system that needs to be added to the model.
:::

## Compare current and target states

The current state shows what exists, including systems, interfaces, owners, data stores, providers, and dependencies. The target state describes intended capabilities and relationships. A transition plan explains how the organization will move between them. The auditor should compare all three. If the target state is approved but the transition plan lacks migration controls, the organization may know where it wants to go without controlling how it gets there.

Validate the current-state view. Compare architecture records with asset inventories, network diagrams, contracts, application catalogs, identity platforms, and interviews with service owners. Look for unofficial spreadsheets, user-built tools, data extracts, and vendor integrations. A model can omit a component because ownership is unclear or because it is not considered strategic. Those omissions can carry risk.

The target architecture should trace to business goals. If the goal is faster clinical access, identify the systems and data flows that enable it. If the goal is fewer duplicate records, determine which application becomes authoritative and how local data is reconciled. A technology diagram alone may not express business ownership, service measures, or risk acceptance.

## Evaluate architecture decisions

Architecture governance defines who reviews designs, what standards apply, how exceptions are approved, and how decisions are recorded. Review should occur at useful points, such as investment approval, design, major change, and periodic reassessment. Not every minor change needs an enterprise committee. The organization should set risk-based thresholds and delegate routine decisions clearly.

The auditor can select a major application integration and trace its business case, design review, security assessment, data ownership, interface controls, implementation approval, and operating monitoring. Check whether reviewers had authority and suitable expertise. Determine whether unresolved risks were accepted by an authorized person and whether acceptance had a review date.

Architecture standards may address approved technology, identity, data exchange, availability, and supportability. A standard is useful only when teams know it and exceptions are controlled. Compare selected systems against the relevant standards. If a design deviates, inspect the rationale, compensating safeguards, owner, expiration, and approval.

## Examine information and application relationships

Data architecture identifies important information, sources, ownership, movement, and use. Application architecture shows which systems perform business functions and how they exchange information. Technology architecture describes platforms and services that host applications. These views should connect. A change to identity or data storage may affect multiple applications and business processes.

For patient records, determine which system is the authoritative source for identity, clinical information, and reporting. Trace how corrections move through interfaces. If two systems can update the same record, look for conflict handling, reconciliation, and ownership. If a vendor hosts a component, understand what the network can inspect and what evidence the provider supplies.

Interface controls deserve particular attention. A data transfer can omit records, duplicate transactions, or alter values. Identify source and destination, frequency, error handling, monitoring, and reconciliation. Test an interface event from source through destination. A diagram that shows a connection does not establish that the interface preserves integrity.

| Architecture view | Audit focus | Evidence |
| --- | --- | --- |
| Business capability | Does technology support the intended service? | Strategy, process maps, service measures |
| Information | Are ownership, quality, and movement understood? | Data catalog, lineage, reconciliation records |
| Application | Are roles and dependencies known? | Application inventory, interface map, contracts |
| Technology | Are platforms supported and controlled? | Standards, configuration, lifecycle and capacity plans |
| Transition | Are migrations and dependencies managed? | Roadmap, change approvals, test and cutover evidence |

## Assess lifecycle and technical debt

Architecture decisions create long-term operating responsibilities. A platform may be supported today but approaching end of life. A local workaround may solve an immediate problem while increasing future cost and risk. The audit should determine whether leaders understand technical debt, support constraints, vendor dependence, and the cost of migration.

Review lifecycle plans and exceptions. Check whether unsupported components remain in service, whether migration dates have owners, and whether compensating controls are proportionate. Avoid assuming that a newer platform is automatically safer. A migration can introduce data conversion errors, access gaps, or availability problems. The transition needs testing and rollback planning.

Architecture should also account for resilience and concentration. If many critical services depend on one identity provider or network link, failure of that dependency can affect the whole enterprise. Determine whether architecture review considers recovery paths and capacity, not only feature delivery.

## Monitor architecture in operation

Periodic review checks whether systems and architecture still align with objectives. Changes in regulation, acquisitions, service demand, cloud use, threat conditions, or vendor contracts may alter the appropriate design. The review should lead to decisions: maintain, remediate, replace, isolate, or accept a documented risk.

Use measures with clear owners. Examples include systems without accountable owners, expired exceptions, unreviewed interfaces, unsupported components, or duplicate data sources. These indicators should be validated and tied to action. A dashboard of technical debt is not governance unless leaders use it to set priorities and resource plans.

## Worked review of the health network

The audit team selects a patient identity integration. It compares architecture diagrams with application inventories, vendor contracts, and actual identity configurations. It traces one patient update through the source application, interface, central store, and reporting tool. It checks reconciliation and exception handling. It also examines design approval, privacy and security review, and any local exceptions.

The team finds that the target diagram omits a clinic reporting tool and that its account list is not synchronized. The auditor tests whether the tool contains patient data, who can access it, whether its owner is known, and how reports are used. The finding should identify the specific exposure and evidence. It should not claim that every architecture artifact is inaccurate based on one omission.

## Evaluate cross-enterprise dependencies

Architecture decisions should account for dependencies that cross department and provider boundaries. A clinical service might rely on identity operated by a central team, network capacity supplied by a carrier, and a patient matching component operated by a vendor. If each team reviews only its own component, no one may assess the end-to-end service. Identify the service owner who can coordinate those dependencies and determine whether contracts, operating procedures, and monitoring responsibilities fit together. A dependency map should include failure modes and recovery expectations. Test a practical example such as revoking a compromised account across connected applications. If one system retains access after the central identity is disabled, that finding affects the service architecture and its operating controls.

## Communicate architecture conclusions clearly

Reports should connect architecture gaps to business objectives and risk. State which model or systems were examined, how the current state was validated, and which transition or decision controls were tested. Distinguish an incomplete diagram from a control failure. Explain what data, service, or dependency is affected and what evidence would demonstrate correction.

Recommendations can improve ownership, inventory reconciliation, exception handling, interface monitoring, or lifecycle planning. They should fit the organization's governance structure. Audit should not design every component or assume responsibility for architecture decisions. Management owns the target state and risk response.

## What this objective tests

Look for alignment among business goals, architecture, systems, data flows, and transition plans. Test the model against actual operations. Consider interfaces, ownership, exceptions, and lifecycle risk. A diagram is an input to audit work, not proof that the enterprise is aligned.

:::exam-lens Test architecture against a real service
Choose the response that validates the model, traces a key dependency or data flow, and checks whether decisions follow enterprise objectives and risk. Avoid conclusions based only on an approved diagram or committee name.
:::
