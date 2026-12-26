---
id: nca-l-1.2
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-1.2]
lang: en
title: "Recognize Nutanix solutions outside core infrastructure"
summary: "Distinguish infrastructure management, data services, Kubernetes, and migration solutions by the operational problem each one addresses."
scenario: "An infrastructure manager receives requests for cost reporting, database provisioning, and migration from another hypervisor. The team needs to identify which Nutanix solution addresses each request and which work remains part of core infrastructure operations."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/cloud-platform
    title: "Nutanix Cloud Platform"
    checked: 2026-12-18
    expect: ["Nutanix Cloud Manager (NCM)", "Nutanix Unified Storage (NUS)", "Nutanix Database Service (NDB)"]
  - url: https://www.nutanix.com/library/datasheets/ncm
    title: "Nutanix Cloud Manager (NCM)"
    checked: 2026-12-18
    expect: ["Intelligent Operations", "Self-Service", "Cost Governance", "Security Central"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare provider is expanding a Nutanix environment and reviewing several operational requests. The finance group needs cost allocation, a database team wants repeatable database provisioning, and an application owner needs to move VMs from a different platform. The infrastructure manager asks you to map each request to the right Nutanix solution before assigning implementation work.
:::

## What you need to know

### Core infrastructure and adjacent solutions

Nutanix Cloud Infrastructure (NCI) provides a foundation for infrastructure workloads. Nutanix also offers products that add management, storage, database, Kubernetes, migration, and security capabilities. These offerings can integrate with NCI, but their roles are not interchangeable. The exam asks you to recognize use cases for technologies beyond core NCI, so start with the operational problem and then identify the product that addresses it.

Product names and bundles can change. Some capabilities may be available as a feature or entitlement in a specific NCI or NCM edition, while others require a separate deployment or license. A role-based answer is safer than assuming that a product is always a separate appliance or always included. For a real deployment, verify the current edition matrix, release documentation, and subscription terms.

### Nutanix Cloud Manager

Nutanix Cloud Manager (NCM) provides management capabilities for operating and governing cloud environments. Nutanix describes NCM through areas such as Intelligent Operations, Self-Service, Cost Governance, and Security Central. These capabilities help teams optimize infrastructure, automate provisioning, understand costs, and manage security or compliance visibility.

Use NCM when the request involves cross-environment operations, automated self-service, resource optimization, cost accountability, or governance. A team may define repeatable application provisioning in Self-Service, then apply approval and consumption controls. Cost Governance can provide visibility used for budgeting or chargeback. Intelligent Operations supports monitoring and optimization workflows. These concerns are related to infrastructure but do not replace the hypervisor or storage layer.

Do not confuse NCM with Prism. Prism is the core Nutanix management interface. NCM adds management capabilities such as automation, cost governance, and intelligent operations. A ticket asking how to inspect a VM may be handled in Prism. A request to publish a governed self-service application workflow may point to NCM Self-Service.

### Nutanix Unified Storage and database services

Nutanix Unified Storage (NUS) provides storage services for file, object, and block use cases. This can serve applications that need shared files, object-based data, or block storage. Choose the storage service based on the protocol and access pattern the application requires. Do not select a storage product only because its name sounds familiar. Ask whether the workload expects file shares, object access, or block devices, then verify the supported configuration.

Nutanix Database Service (NDB) addresses database lifecycle management. A database team may need repeatable provisioning, cloning, patching, or recovery operations across supported database engines and infrastructure. NDB focuses on database operations. It does not replace the underlying VM or storage platform. If a database VM has a host or cluster issue, the infrastructure team still investigates the relevant NCI and Prism health data.

### Kubernetes and migration

Nutanix Kubernetes Platform (NKP) is intended for teams running and managing Kubernetes environments. A request for orchestration of containerized applications differs from a request to create a VM. Containers may run on infrastructure that includes VMs, while Kubernetes adds a layer for deploying and operating container workloads. Confirm the application architecture before assuming that every container request belongs in a VM workflow.

Nutanix Move supports workload migration between supported sources and destinations. It is relevant when a project needs to move VMs or workloads as part of a platform transition. Migration is a planned workflow that includes source and destination readiness, compatibility, network mapping, testing, and cutover decisions. Move does not replace ongoing VM administration after the migration completes.

| Request from a team | Solution area to investigate | Operational distinction |
|---|---|---|
| Show capacity trends and automate infrastructure recommendations | NCM Intelligent Operations | Optimization and operational insight across environments |
| Let application owners request governed deployments | NCM Self-Service | Automation, request flow, and lifecycle governance |
| Report resource costs or plan chargeback | NCM Cost Governance | Cost visibility, budgets, and financial allocation |
| Provide file, object, or block storage services | NUS | Storage access model should match application needs |
| Standardize database provisioning and lifecycle work | NDB | Database lifecycle functions on top of infrastructure |
| Operate Kubernetes clusters and container applications | NKP | Container orchestration and Kubernetes operations |
| Move workloads from a supported source environment | Nutanix Move | Migration workflow, separate from steady-state management |

## How it works in practice

Suppose the provider has a project to migrate an application and then offer it through a governed internal catalog. The two needs are related but require different capabilities.

1. Inventory the application components and identify which VMs, databases, file shares, or container services it needs.
2. Use Nutanix Move for the supported workload migration path. Confirm source and destination compatibility, network mappings, and a test plan before cutover.
3. Validate the migrated workload in the target infrastructure. Use the normal Prism and platform views to check VM state, health, and resource assignments.
4. If application owners will request this stack repeatedly, model the provisioning workflow in NCM Self-Service. Include the required inputs, approvals, and operational ownership.
5. If finance needs reporting, identify the appropriate Cost Governance views and define which teams or projects should receive cost attribution.
6. Document which team owns the workload after migration. The migration tool does not become the operator of the application.

This process separates a one-time platform transition from recurring service management. It also makes handoff explicit. Migration success is not only the moment a VM boots. The application owner must validate the service, and operations must know how it will be monitored, changed, and recovered.

:::predict Finance requests showback by department, a database team requests repeatable database provisioning, and an application owner asks to migrate VMs from another hypervisor. Which product capability best matches each request, and what must still be confirmed before assigning implementation?
Route cost governance and showback to the relevant Nutanix Cloud Manager capability, database lifecycle provisioning to Nutanix Database Service, and workload migration to Nutanix Move. Then confirm product availability, licensing, supported source and destination, and the accountable service owner in the actual environment. Product fit identifies a likely workstream; it does not establish entitlement, compatibility, or application acceptance.
:::

:::warning Common pitfalls
- **Treating all Nutanix products as core NCI components.** Map each tool to the stated capability and verify edition and licensing details.
- **Choosing a product by brand name instead of workload need.** Match file, object, block, database, VM, or container requirements to the relevant solution.
- **Using NCM as a synonym for Prism.** Prism is the management interface. NCM adds capabilities for operations, self-service, costs, and governance.
- **Assuming migration ends the operational work.** Validate the application and assign steady-state ownership after the move.
- **Assuming every Kubernetes request is a VM request.** Confirm whether the workload needs a container orchestration platform and which team manages it.
:::

:::exam-lens Exam focus
- Recognize the use cases for NCM, NUS, NDB, NKP, and Nutanix Move.
- Distinguish management, storage, database, Kubernetes, and migration roles.
- Match a concrete operational request to a product capability without assuming bundle details.
- Identify when separate licensing, release, or compatibility documentation must be checked.
:::

## Summary

- Nutanix has solutions beyond the core NCI infrastructure foundation.
- NCM addresses intelligent operations, self-service, cost governance, and security capabilities.
- NUS, NDB, and NKP address storage, database lifecycle, and Kubernetes use cases.
- Nutanix Move supports workload migration and does not replace steady-state operations.
- Confirm the current feature and licensing scope for a real deployment.
