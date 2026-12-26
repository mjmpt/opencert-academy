---
id: nca-l-3.2
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-3.2]
lang: en
title: "Prepare a Nutanix node for hardware maintenance"
summary: "Check cluster health and workload placement before servicing a host, then verify the node and cluster after maintenance."
scenario: "A datacenter technician needs to replace a failed network adapter in one AHV host. The administrator must confirm which workloads will move, whether the cluster has enough capacity, and how to verify service health after the hardware work."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["VMs can be moved between hosts in a cluster", "If a physical host fails, its VMs are automatically restarted"]
  - url: https://www.nutanix.com/products/life-cycle-manager
    title: "Nutanix Life Cycle Manager"
    checked: 2026-12-18
    expect: ["automates pre-upgrade health checks", "preserve availability during the upgrade process"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A datacenter technician needs to replace a failed network adapter in one AHV host. The cluster also runs a payroll application and several internal services. Before the technician starts work, you must determine whether workloads can run on the remaining hosts, confirm cluster health, and coordinate the work with the maintenance window. After the adapter is replaced, you need to verify the node and the applications that depend on it.
:::

## What you need to know

### A hardware task can affect cluster capacity and availability

Replacing a component is a physical task, but its impact reaches beyond the chassis. A host may carry virtual machines, storage resources, network paths, and cluster services. Before maintenance, identify the affected host and component, the workloads placed there, and the failure conditions the cluster currently reports.

Do not treat a maintenance request as safe because the host is already degraded. A degraded component may reduce the cluster's remaining failure tolerance. Check the current health and redundancy state, available compute and storage, and whether alerts are still active. If the cluster cannot maintain the required service level while one host is unavailable, schedule a different window or restore capacity first.

### Plan workload movement and non-migratable cases

AHV supports live migration of VMs between hosts in a cluster and high availability behavior that can restart VMs on healthy hosts after a physical host failure. These capabilities help with planned work and unexpected failures, but they do not prove that every VM can move or that every application will recover without checks.

Review workload placement, resource demand, and any host-specific constraints before starting. Some VM configurations may not support the same migration behavior as ordinary workloads. Check the deployed release documentation for applicable limitations. Confirm whether the maintenance workflow will migrate, power off, or block on a VM that cannot be evacuated. Coordinate with each application owner when a shutdown or service interruption may occur.

### Confirm the physical change and support path

Record the exact node, component, service tag or identifier, and replacement part. Check the hardware vendor's maintenance procedure and support entitlement. For a network adapter, the technician may need to confirm the interface mapping, cabling, switch port configuration, and link state after replacement. Use the approved change plan and keep the original interface and port details available.

Do not make an unrelated network redesign during a hardware replacement. If the physical component's replacement requires a configuration change, document the change, review it with the network owner, and agree on a rollback method. If the hardware issue is covered by a vendor support contract, follow that support process rather than improvising a repair procedure.

### Enter and exit maintenance deliberately

Use the current supported Prism procedure to prepare the host for maintenance. The procedure should check cluster health and workload placement, then evacuate eligible workloads or identify exceptions before the technician begins. Do not assume that clicking a maintenance action means the node has completed the transition. Verify the node's state and the status of related tasks in Prism.

After the physical work, verify the adapter, links, host network connectivity, cluster services, and workload health. Exit the maintenance state only after the hardware and network checks pass. Confirm that the node rejoins normal scheduling and that workloads or services are healthy. If a VM failed to move or restart, handle it as an application incident rather than closing the hardware ticket.

| Phase | Checks to perform | Evidence to keep |
|---|---|---|
| Before maintenance | Cluster health, redundancy, capacity, host workloads, hardware identity | Health status, task list, workload and component inventory |
| Workload preparation | Migration eligibility, resource headroom, service owner approval | VM placement and exception list |
| Physical service | Approved procedure, replacement part, cable and port mapping | Technician record and replaced component details |
| Return to service | Link state, host connectivity, cluster health, workload behavior | Post-maintenance status and application validation |

## How it works in practice

For the network adapter replacement, coordinate a controlled host maintenance operation.

1. Confirm the host identity, failed adapter, impacted uplinks, and technician's replacement plan.
2. Review cluster health, redundancy state, alerts, available host capacity, and workloads on the target host.
3. Check each affected VM for placement or migration constraints. Ask application owners to approve any possible outage.
4. In Prism, follow the current supported host maintenance procedure. Monitor the task until the host is confirmed in maintenance state.
5. Have the technician replace the adapter and verify the physical link and switch port state.
6. Follow the vendor procedure to return the host to service. Confirm the host's network paths and cluster status.
7. Verify VM placement, critical alerts, and payroll application access before closing the change.

If the host cannot enter maintenance mode, stop. Review the error and the non-migratable workloads or capacity constraint before proceeding. Do not power off the host as a substitute for a successful maintenance transition unless the approved recovery plan requires it.

For a real replacement, split the evidence into platform and physical checks. The platform side confirms the host identity, maintenance task, VM placement, cluster health, and returned scheduling state. The physical side confirms the replaced adapter, cable labels, switch port, link negotiation, and any expected redundancy or bond state. The network owner should validate the switch side when the port configuration is managed outside Nutanix. Record both sets of results so a passing Prism view is not mistaken for proof that the external switch path is correct.

If a port remains down after the adapter replacement, avoid changing several bonds or virtual switches to make the link come up. Verify that the cable is connected to the expected switch port and that the port profile matches the approved network design. Compare the new adapter's interface identity with the pre-maintenance record. If the physical link is up but VM connectivity fails, continue tracing the virtual switch, VLAN or virtual network, and upstream route. This ordered check narrows the failure without masking it with a broad network change.

The host should return to normal service only after the hardware work is complete and the change owner agrees that the next step is safe. Once the host resumes scheduling, validate representative VMs on that host and confirm no new alerts appeared. Keep an exception list for any workload that remained powered off or moved to another host. Its application owner should confirm when it is back in service.

:::predict A host is ready for hardware work, but one VM is marked non-migratable and the remaining hosts lack its required headroom. Should maintenance begin?
No. Resolve the VM placement or maintenance plan and confirm capacity before taking the host out of service. Proceed only when the supported workflow and workload impact are understood.
:::

:::warning Common pitfalls
- **Starting hardware work before checking cluster health.** A second failure during degraded operation can increase service impact.
- **Assuming every VM will migrate automatically.** Review placement limits and exceptions first.
- **Forgetting network dependencies during adapter replacement.** Verify interface mapping, cabling, switch configuration, and link state.
- **Treating a completed maintenance task as application validation.** Confirm the affected services with their owners.
- **Forcing the node offline when the maintenance workflow fails.** Diagnose the blocking condition and follow the approved procedure.
:::

:::exam-lens Exam focus
- Identify cluster health, capacity, and workload placement checks before a hardware task.
- Recognize that live migration and high availability support maintenance but do not replace validation.
- Coordinate component replacement with the physical network and hardware support teams.
- Verify the node and workloads after maintenance, and stop if the host has not entered the expected state.
:::

## Summary

- A node maintenance task can affect workloads, storage, and network paths.
- Check the cluster's current health and headroom before taking a host out of service.
- Confirm workload migration eligibility and application owner expectations.
- Verify physical links, host state, cluster health, and application behavior after replacement.
- Use the approved maintenance procedure and investigate blockers before proceeding.
