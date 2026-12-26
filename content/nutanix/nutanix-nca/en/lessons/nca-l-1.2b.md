---
id: nca-l-1.2b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-1.2]
lang: en
title: "Map service requests to Nutanix solutions"
summary: "Translate a team's requirement into a product capability, then confirm deployment, licensing, and ownership boundaries."
scenario: "A platform review combines a file share request, a self service VM catalog, and a database refresh request. The administrator must route each request to the right solution and define what the product does not own."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/cloud-platform
    title: "Nutanix Cloud Platform"
    checked: 2026-12-18
    expect: ["Nutanix Cloud Manager (NCM)", "Nutanix Unified Storage (NUS)", "Nutanix Database Service (NDB)"]
  - url: https://www.nutanix.com/library/datasheets/ncm
    title: "Nutanix Cloud Manager (NCM)"
    checked: 2026-12-18
    expect: ["Intelligent Operations", "Self-Service", "Cost Governance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A platform review combines three requests. A department needs shared file storage, developers want an approved self service VM catalog, and a database team needs a repeatable refresh process. The infrastructure manager asks you to route each request to the correct Nutanix capability and explain which team owns the work after initial deployment.
:::

## What you need to know

### Start with the service requirement

Nutanix offers products beyond core NCI. The names alone do not define the exact operational scope. Begin with the requested service: file or object access, database lifecycle, virtual machine operations, cost reporting, or container orchestration. Then identify the product capability that matches. Confirm the current product page and licensing details for the target environment before making a commitment.

A product may integrate with the platform without being part of every deployment or license. A single Prism view may expose some management functions, but that does not make every adjacent service automatically available. Keep product capability, subscription, deployment, and responsibility as separate checks. In a real change request, record which of these are confirmed and which require a separate team.

### Match the request to its service boundary

Nutanix Unified Storage (NUS) addresses storage services such as file, object, or block use cases, subject to the supported product design. Nutanix Database Service (NDB) focuses on database lifecycle workflows. Nutanix Cloud Manager (NCM) adds cloud management capabilities such as intelligent operations, self service, cost governance, and security functions. Nutanix Kubernetes Platform (NKP) is relevant when the requirement is a Kubernetes platform. Nutanix Move supports workload migration between supported environments.

These categories help route the request, but they do not replace sizing or compatibility review. A file share requirement still needs protocol, capacity, performance, protection, and access details. A database automation request needs an identified database engine, version, lifecycle step, and operational owner. A Kubernetes request needs a cluster design and workload team. The product label is the beginning of a solution review, not its end.

### NCM and Prism have related but different roles

Prism is the management interface for Nutanix infrastructure. NCM adds management capabilities that extend operational workflows. For example, a self service catalog request is not the same as creating a VM directly in Prism. A catalog can apply approvals, policies, and service definitions. Cost governance adds a different view from host capacity. Determine whether the request is about operating a resource, governing its lifecycle, or reporting its cost.

For operations, ask what user action the product enables and what policy controls it. Identify who approves a request, which environment it targets, and how the resulting resource is handed to steady state support. Do not promise cost allocation from a VM inventory alone. Confirm the data source and the governance function in the product edition being used.

### Migration ends at a handoff, not at a successful boot

Move can support migration tasks, but it does not become the ongoing owner of the application. Before a move, record source and target compatibility, network mapping, storage needs, downtime constraints, and rollback criteria. After the workload arrives, validate application behavior, access, monitoring, backup, and the support owner. A VM that boots successfully can still have an incorrect address, missing data, or an application dependency left on the source system.

Use separate acceptance checks for the migration and the service. The migration team can confirm that the VM and disks transferred. The application owner confirms transactions and dependencies. Operations confirms alerting, backup, access, and change ownership. If any acceptance item is open, document the remaining owner rather than closing the migration as a complete service transition.

| Request | Product area to evaluate | Required clarification |
|---|---|---|
| Shared departmental files | NUS | Protocol, access control, capacity, protection, and user groups |
| Approved VM catalog | NCM self service plus Prism or NCI resources | Approval, policy, target cluster, quota, and lifecycle owner |
| Database refresh | NDB | Database engine, version, operation, backup, and application owner |
| Container platform | NKP | Kubernetes version, cluster scope, network, storage, and platform team |
| Move a VM from another platform | Nutanix Move | Compatibility, mapping, cutover, rollback, and acceptance owners |

## How it works in practice

For the platform review, do not approve products by department name. Convert every request into a service statement and a set of verification questions.

1. Ask the file team which access protocol, user groups, capacity, performance, and data protection they require.
2. Ask the developers which VM sizes and approved images belong in the catalog, who approves requests, and which cluster receives them.
3. Ask the database team which engine and version they use, what refresh means, and how they validate data and application connectivity.
4. Map each service statement to the relevant Nutanix product page and current entitlement. Record any capability that needs a separate license or deployment.
5. Identify implementation and steady state owners. Set an acceptance test and a handoff record for each request.

Suppose the developer request says “make VMs self service.” Clarify whether developers need a catalog with approval and guardrails, or simply permission to create VMs in a cluster. Those are different operating models. In the first case, evaluate NCM self service capabilities and policies. In the second, review Prism roles and the platform's access design. Do not grant broad cluster permissions to satisfy a catalog requirement without checking governance needs.

For the database refresh, specify whether the team wants a clone for testing, a patch workflow, or recurring lifecycle automation. Confirm the NDB capability and version support. Define who approves source data use and who checks the refreshed database before application testing. This prevents a platform task from being mistaken for approval to expose production data in a test environment.

For the file request, avoid translating “shared storage” directly into a product without knowing access patterns. Collect expected client count, data growth, access rules, recovery requirements, and performance expectations. The storage team can then confirm whether the requested NUS service and design match. Do not infer the available protocol or feature set from a product name alone.

At review close, document four things for each request: product capability, confirmed entitlement, operational owner, and acceptance test. If the entitlement or design is unresolved, make it an explicit dependency. This gives procurement, platform, security, and application teams a concrete next step and avoids promising a capability that is not enabled in the target environment.

:::predict A service review lists a file share requirement, a self service VM catalog, and a database refresh workflow. Which solution areas should own initial discovery, and what evidence keeps the routing decision from becoming a product-name guess?
Route shared file storage discovery to Nutanix Unified Storage, catalog and cost or self service workflow discovery to the relevant Nutanix Cloud Manager capability, and repeatable database lifecycle work to Nutanix Database Service. Validate the required protocol or workflow, deployment scope, licensing, and operating owner against the customer environment. A product name alone does not confirm that a feature is licensed or configured.
:::

```oca-lab
{
  "id": "nca-l-1-2b-service-routing",
  "title": "Route three platform service requests",
  "start": "requests",
  "nodes": {
    "requests": {
      "prompt": "A reviewed request specifies shared files, a self service VM catalog, and repeatable database refresh. Which routing is the strongest initial product match?",
      "choices": [
        {
          "label": "Assign all three to NCI because each service uses infrastructure.",
          "verdict": "avoid",
          "outcome": "The broad platform label hides distinct service ownership.",
          "explain": "NCI is core infrastructure, but the ticket asks for differentiated storage, self service, and database capabilities. Route each requirement to the relevant solution area."
        },
        {
          "label": "Explore NUS for shared storage, NCM for self service workflows, and NDB for database lifecycle provisioning.",
          "verdict": "best",
          "next": "validate",
          "outcome": "Each request is routed by its service capability.",
          "explain": "The mapping follows the requested outcome. It is an initial discovery route and still needs confirmation against the deployed environment."
        }
      ]
    },
    "validate": {
      "prompt": "The environment owner confirms the product areas but has not confirmed entitlements or supported deployment scope. What belongs in the ticket before implementation is scheduled?",
      "choices": [
        {
          "label": "Schedule all three implementations because the product names match the requests.",
          "verdict": "avoid",
          "outcome": "The plan assumes availability that has not been established.",
          "explain": "The owner explicitly has not confirmed entitlement or scope. Resolve those facts before promising implementation dates."
        },
        {
          "label": "Record the required workflow, product availability and licensing checks, supported scope, service owner, and acceptance evidence.",
          "verdict": "best",
          "outcome": "Discovery is complete enough to assign accountable follow-up.",
          "explain": "Capability fit does not prove licensing or support in this environment. Record those checks and who will accept the delivered service."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Selecting a product before understanding the service requirement.** Capture protocol, workflow, scale, and ownership first.
- **Assuming adjacent products are included in every environment.** Confirm the edition, license, and deployment.
- **Using Prism as a synonym for NCM.** Separate infrastructure management from added governance and service workflows.
- **Closing migration when a VM boots.** Validate the application and assign steady state ownership.
- **Treating a test database refresh as purely technical.** Confirm data approval, access, and application checks.
:::

:::exam-lens Exam focus
- Match non-NCI products to their broad operational use cases.
- Distinguish Prism infrastructure tasks from NCM management workflows.
- Recognize that storage, database, container, and migration requests need different requirements.
- Identify entitlement, compatibility, and ownership questions before implementation.
:::

## Summary

- Start product selection with the service the team needs.
- NUS, NDB, NCM, NKP, and Move address different service areas.
- Confirm the target deployment and entitlement before promising a capability.
- A successful migration does not complete application acceptance or steady state handoff.
- Record the owner and acceptance test for each requested service.
