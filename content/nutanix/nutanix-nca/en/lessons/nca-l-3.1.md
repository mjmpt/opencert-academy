---
id: nca-l-3.1
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-3.1]
lang: en
title: "Review cluster options and resiliency before a change"
summary: "Check the deployment model, cluster scope, capacity, and redundancy settings before expansion or maintenance."
scenario: "A regional office plans to add a node to its Nutanix cluster and asks whether the change preserves its current resilience. The administrator must confirm the cluster design, available capacity, and redundancy configuration before approving the expansion."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["NCI editions are determined at the cluster level", "compute, storage, and networking resources"]
  - url: https://www.nutanix.com/library/datasheets/nci-edge
    title: "Nutanix Cloud Infrastructure (NCI) Edge"
    checked: 2026-12-18
    expect: ["Tunable Redundancy Factor with choice of RF2 or RF3", "Built-in data replication and recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional office is expanding a Nutanix cluster to host a new logistics service. The project team asks whether one additional node will provide enough capacity and preserve the current failure tolerance. The change ticket lists the hardware model but not the cluster's current redundancy configuration, workload growth, or maintenance constraints. You need to inspect the design before approving the expansion.
:::

## What you need to know

### Cluster design is a set of related choices

A Nutanix cluster combines compute, storage, and networking resources. Its operating behavior depends on the selected deployment and licensing model, hardware compatibility, redundancy configuration, workload placement, and available capacity. A cluster option is not a single switch. Before a change, identify the relevant settings and understand which team owns each decision.

Start with the intended workload and service level. A test environment, a remote office, and a production service can have different availability, performance, capacity, and licensing requirements. Document the requirements before choosing a cluster configuration. Avoid copying another site's design without checking its workloads, hardware, and recovery needs.

### Understand redundancy and data copies

Nutanix uses redundancy and replication capabilities to protect data and cluster services. Product documentation describes tunable redundancy options and built-in data replication and recovery. These settings affect how the platform responds to component failures and how much capacity is available to workloads.

Do not treat redundancy as a guarantee against every outage. A setting that protects against one class of failure may not address a site outage, a network partition, a software defect, or a degraded node. Data protection also depends on the configuration applied to the workload's storage and the way the cluster is designed. Verify the desired redundancy state in the current Prism view and confirm that it matches the service requirement.

### Check capacity and compatibility before expansion

Adding a node changes compute, storage, and network capacity. It may also change the licensed capacity or require the cluster to follow hardware and software compatibility rules. Check that the target node model and component versions are supported with the current cluster release. Review capacity at the cluster level, including the space and resources needed for resiliency and maintenance.

An expansion plan must account for the cluster's present state. A degraded cluster or an unresolved critical alert can affect whether it is safe to proceed. Check health, tasks, available capacity, and the planned update or maintenance state before scheduling the change. Use the vendor's current compatibility and expansion documentation for the exact platform and release.

### Distinguish cluster scope from product and license scope

Some settings are cluster-level, while other management views can cover multiple clusters. Nutanix documents that NCI editions are determined at the cluster level. This matters when an operator reviews a design in Prism Central: a shared management view does not make every cluster's capacity, redundancy, or license assignment identical.

For a change affecting several clusters, record each cluster's identity and relevant settings separately. Confirm which cluster receives the node, which license applies, and whether the change affects any replication or disaster recovery relationship. Do not rely on a global inventory total to determine the status of an individual cluster.

### Plan failure domains and maintenance

A resilience design depends on where components are placed and which failures the design intends to tolerate. Physical placement, networking, data copies, and recovery procedures all matter. If a design includes rack awareness or another failure-domain feature, verify that it is configured and that the cluster has the required infrastructure and topology.

Maintenance can temporarily reduce resilience or capacity. Before taking a node or block out of service, review the cluster's current redundancy state, workload capacity, and maintenance procedure. Avoid overlapping hardware changes that consume the same safety margin. If the planned maintenance changes the failure exposure, document the risk and schedule the work so that the required protection is restored afterward.

| Design question | What to inspect | Why it matters |
|---|---|---|
| Which workloads use this cluster? | Owners, service level, resource profile, recovery need | Determines the configuration and capacity requirements |
| What failure tolerance is configured? | Current redundancy and workload storage policy | Confirms whether the design matches the service expectation |
| Is the proposed hardware supported? | Model, firmware, hypervisor, AOS, and release compatibility | Prevents an unsupported expansion combination |
| Is the cluster ready for change? | Health, alerts, tasks, and capacity | Finds conditions that could make the change unsafe |
| What is the license scope? | Cluster edition, capacity, and term | Keeps the expanded cluster within its entitlement |

## How it works in practice

Before approving the regional office expansion, gather evidence from the cluster and the project owner.

1. Confirm the cluster name, site, owner, production role, and planned workload with the change request.
2. In Prism, review the cluster health, redundancy state, available compute and storage, current alerts, and running tasks.
3. Check that the proposed node and its components are supported for the cluster's current software release.
4. Compare the projected post-expansion capacity and failure tolerance with the service requirement.
5. Confirm the cluster's license scope and whether added capacity changes the assigned entitlement.
6. If the cluster is healthy and the proposed design meets the requirement, follow the current expansion procedure and monitor the task.
7. After expansion, verify node membership, cluster health, capacity, redundancy state, and workload behavior.

If the evidence is incomplete, defer the change and identify the missing information. A node count alone does not establish that the cluster will meet the application's availability or capacity needs.

For example, the new node may add enough CPU for the logistics service but not enough usable storage under the selected protection configuration. The opposite can also happen. Storage capacity may increase while a VM's required memory reservation still cannot be met during host maintenance. Compare the projected state against the service's actual resource profile instead of relying on one aggregate capacity number.

If the expansion involves a mixed hardware cluster, record the model and key component versions for the existing nodes and proposed node. Validate the combination against the vendor's current matrix before ordering or installing the node. If the cluster's failure tolerance depends on racks or blocks, confirm that the proposed node will join the intended fault domain. A node in the wrong location may increase capacity without satisfying the failure design.

Keep the change plan explicit about expected states. Before expansion, list the normal health state, redundancy state, and capacity that will be checked. During the procedure, stop if discovery, compatibility validation, or cluster health differs from the plan. After expansion, compare the actual inventory and capacity with the expected values. This makes it possible to catch a partially completed operation before workloads are placed on a node that is not ready.

:::predict The proposed node adds CPU, but the protected storage projection remains below the logistics service requirement. Is the expansion ready for approval?
No. The capacity evidence does not meet the service requirement under the selected protection design. Rework the capacity or workload plan, then verify compatibility, health, and redundancy before approval.
:::

:::warning Common pitfalls
- **Approving an expansion from the hardware list alone.** Verify compatibility, health, capacity, and redundancy first.
- **Assuming the management plane gives every cluster the same configuration.** Review each cluster's own state and license.
- **Equating data replication with complete disaster recovery.** Check the separate site protection and recovery design.
- **Performing maintenance during a degraded state without reassessment.** Confirm current resilience and available headroom.
- **Using a cluster-wide capacity total without considering workload placement.** Check the target cluster and service's actual resource needs.
:::

:::exam-lens Exam focus
- Identify cluster-level settings and requirements before expansion or maintenance.
- Explain how redundancy and replication relate to failure tolerance and usable capacity.
- Check hardware and software compatibility before adding components.
- Distinguish cluster configuration from multi-cluster management and licensing scope.
- Verify cluster health and workload behavior after a change.
:::

## Summary

- Cluster design includes workload needs, capacity, compatibility, redundancy, and licensing.
- Redundancy choices affect failure behavior and usable capacity.
- Confirm the current state and supported hardware before expansion.
- Management across multiple clusters does not remove the need to inspect each cluster.
- Validate health, capacity, and service behavior after changes.
