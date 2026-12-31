---
id: cisa-l-4A1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A1]
title: "Map the components that deliver an IT service"
summary: "A distribution company experiences intermittent order delays. The application team reports that its software is available, while the network team reports no outage. The service depends on servers, cloud storage, identity, network links, databases, and a carrier interface."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IT Components", "Evaluate whether IT operations and maintenance practices support the organization's objectives"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["information systems and organizations", "system and services acquisition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A distribution company experiences intermittent order delays. The application team reports that its software is available, while the network team reports no outage. The service depends on servers, cloud storage, identity, network links, databases, and a carrier interface.
:::


## A service is more than its application

IT components include hardware, software, networks, data stores, cloud services, identity systems, interfaces, facilities, and people who operate them. A business service depends on combinations of these components. An audit that examines only the application may miss the source of a delay or a control gap at a dependency.

The order service relies on servers, storage, identity, connectivity, a database, and a carrier interface. Each team reports its own component as available, yet orders are delayed. The auditor should map the service path from customer request to fulfillment, identify ownership, and examine evidence at the boundaries between components.

:::brief The application is healthy but orders are stuck
The application returns a successful response to users. Orders remain in a queue because a carrier interface is retrying failed messages. The issue crosses application, network, and provider boundaries. The audit should determine who monitors the queue, how messages are reconciled, and whether the service-level reports capture the business effect.
:::

## Establish the service boundary

Start with the business outcome and trace the technology that supports it. Identify users, processes, applications, infrastructure, data, providers, and external connections. The boundary should include components that can affect confidentiality, integrity, or availability, even if they are owned by another team.

Use inventories, architecture records, contracts, operational diagrams, network paths, and interviews. Compare those sources because each can be incomplete. A procurement record may show a cloud subscription that is missing from the application catalog. A local script may trigger a key business process without appearing on an architecture diagram.

For each component, identify owner, purpose, location, criticality, dependencies, and support status. The owner should know how the component contributes to the service and who can change it. If responsibility is divided between the organization and provider, record the boundary and evidence each party can supply.

## Understand component relationships

Components exchange data and depend on each other. A login service may depend on DNS, certificates, network connectivity, and a directory. A database may rely on storage, backup, monitoring, and operating system configuration. A service can fail even when each component is individually functioning because the relationship between them is not controlled.

Map important interfaces. Identify source and destination, protocol or transfer method, schedule, data owner, validation, error handling, and monitoring. Determine whether a failed transfer is retried, queued, discarded, or manually corrected. A design diagram should be corroborated with logs or a walkthrough.

Consider concentration and shared dependencies. Several critical services may use the same identity provider, cloud region, network carrier, or database platform. A component with many dependents can create a broad outage or security impact. Management should understand these dependencies when setting priorities and recovery plans.

## Check configuration and change ownership

Components have configurations that influence security and service behavior. The organization should know the approved state, who can change it, and how changes are tested and monitored. An asset label or vendor default does not establish that the current configuration is suitable.

Select a critical component and compare its production state with approved documentation. Check version, access, capacity, monitoring, and relevant security settings. Investigate deviations and verify whether they were approved. If the component is managed by a provider, determine what the organization can inspect directly and what assurance evidence it receives.

Change ownership should be clear across boundaries. A carrier may modify a routing service, while the organization controls its own interface configuration. A provider change can affect the customer's system even when the customer did not initiate it. Contracts and operating procedures should define notice, testing, and response responsibilities.

| Component | Service dependency | Audit evidence |
| --- | --- | --- |
| Application | Applies order rules and creates requests | Version, configuration, transaction logs |
| Identity | Authenticates staff and service accounts | Role records, access events, exception review |
| Database | Stores orders and state changes | Schema, access, integrity checks, backup evidence |
| Network | Connects users and dependent services | Path map, monitoring, capacity and incident records |
| Provider interface | Sends orders to the carrier | Contract, message logs, queue reconciliation |
| Operations staff | Monitors and resolves exceptions | Runbooks, tickets, ownership and escalation |

## Assess support, capacity, and lifecycle

Components need support, skills, spare capacity, and maintenance. Identify unsupported hardware or software, expiring contracts, resource constraints, and specialist dependencies. An old component is not automatically a failure, but management should understand the risks and planned treatment.

Capacity measures should reflect the service. Average server utilization can hide queue growth or peak demand. Examine transaction volume, response time, storage growth, interface backlog, and business periods. Determine whether thresholds trigger action and whether capacity forecasts include new projects.

Support arrangements should identify who responds, how incidents are routed, and what information is available. If operations depends on one employee or provider, assess continuity. Runbooks should reflect current architecture and identify recovery dependencies.

## Evaluate component security in context

Security controls apply across components. Access, configuration, logging, patching, physical safeguards, and network protections should fit the risk. A secure application can be undermined by an exposed management interface or shared service account. A hardened database may still be vulnerable if backups are broadly accessible.

Use a risk-based approach. Identify sensitive data and critical functions, then examine controls on components that store, process, transmit, or administer them. Review whether logs cover important events and reach an owner. Check whether monitoring crosses provider and internal boundaries so events can be correlated.

Do not assume that a component is safe because it is cloud-based, virtualized, or managed by a specialist. Determine the configuration and responsibility split. The organization should retain enough information to understand risks and respond to incidents.

## Work through the delayed order service

The auditor maps the path from order entry to carrier confirmation. The team checks application logs, queue metrics, network events, database state, and provider tickets. It identifies that the application creates messages, the integration service retries failed delivery, and the operations team receives no alert when the queue age exceeds its business threshold.

The finding should identify the missing monitoring and reconciliation control at the interface. It should not claim that all application components failed. The audit can recommend an owner, queue threshold, exception workflow, and end-to-end service measure. Follow-up should verify that a failed message produces a timely alert and that reconciliation identifies missing orders.

## What this objective tests

Look for a complete service boundary, component owners, dependencies, interfaces, configuration, capacity, and support. The strongest response traces a business outcome across components rather than relying on a single team's status report.

:::exam-lens Follow the service across its boundaries
Choose the action that maps the components and interfaces behind the business process, then tests ownership and evidence at the dependency. A component's isolated availability does not prove that the end-to-end service works.
:::
