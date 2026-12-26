---
id: nca-l-1.1b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-1.1]
lang: en
title: "Trace a workload request across NCI layers"
summary: "Follow a VM request through compute, storage, networking, and Prism, then identify which layer owns each check."
scenario: "An application team asks for a database VM and reports that it starts but cannot reach its service network. The administrator must trace the request through the platform layers before changing settings."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["Nutanix AOS: scale-out storage technology", "Nutanix AHV: lightweight cloud hypervisor built into NCI", "Prism: management UI including Prism Element and Prism Central"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["VM Lifecycle Management", "Versatile Storage", "Overlay Networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An application team asks for a database VM. The VM appears in inventory and powers on, but the application owner cannot reach its service network. The change ticket also requested a separate data disk, and the operations team needs to confirm which layer handles each part. Trace the request through compute, storage, virtual networking, and management before changing settings.
:::

## What you need to know

### A workload uses several platform layers

Nutanix Cloud Infrastructure (NCI) combines compute, storage, and networking resources. A VM request crosses these parts of the platform. AHV provides the hypervisor that runs the guest. AOS provides the software storage layer. Prism gives administrators a management interface for deploying and inspecting the VM, its disks, its network assignment, and the cluster state.

These roles are related but distinct. A powered-on VM proves that a guest has started. It does not prove that the correct disk is attached, that the guest has the expected address, or that its application can reach a service. Begin with the user's exact symptom. Then identify which platform object can confirm or disprove each part of the request.

### Compute placement is more than a VM power state

AHV runs virtual machines on hosts in a cluster. The VM configuration defines resources such as virtual CPUs and memory. Placement and runtime behavior depend on available host capacity, cluster state, and workload settings. If a VM will not start, check its state and task details, then inspect relevant capacity and host conditions. If it starts but runs slowly, its power state alone does not explain the performance.

Keep the guest and platform boundaries clear. The platform can show the VM's host, resource assignment, and task status. The guest operating system and application provide additional evidence about operating system services, interface configuration, and application health. A successful platform operation does not guarantee that the guest has completed its own initialization.

### Storage assignment affects what the VM can use

The requested boot disk and data disk are separate items to verify. Prism's VM management workflows can provision and resize VM disks across virtualized containers. AOS supplies the software storage layer for NCI. Confirm the VM disk inventory, requested size, selected storage location, and task result. Then check inside the guest that the expected device is visible and initialized according to the operating system procedure.

Do not assume that a requested disk is usable just because it appears in the change ticket. The wrong disk can be attached, the size may differ, or guest configuration may still be pending. Also keep raw physical capacity separate from capacity allocated to workloads. A storage change should be checked against cluster health and current capacity before it is approved.

### Network assignment has virtual and external parts

Prism provides workflows to define and manage networks. Overlay networking can use virtual components such as VPCs and subnets, depending on the product and license configuration. A VM's network assignment is one part of connectivity. The guest interface, virtual network, host uplink, physical switch, routing, and any security policy may also affect reachability.

Test one boundary at a time. First confirm the VM is assigned to the intended virtual network. Then verify that the guest interface is enabled and has the expected configuration. If the guest can reach its default gateway but not the application endpoint, examine the route and service path. If several VMs on the same host have the same problem, compare shared network paths. If only one VM is affected, inspect its interface and guest configuration before changing cluster-wide networking.

### Prism helps connect the evidence

Prism is the management interface used to inspect and manage platform objects. The NCI description names Prism Element and Prism Central. Prism capabilities cover VM workflows, storage, networks, health, and performance. A management view can help an operator follow the VM from inventory to its disk and network assignments, but the operator still needs to interpret each object and confirm workload behavior.

Use the right scope. A cluster-specific task should be checked against the intended cluster. In a multi-cluster environment, a central view may show several registered clusters, but the VM and its resources still belong to a particular environment. Record the cluster and VM identity before making changes. Avoid relying on a global overview when the service issue is isolated to one workload.

| Request or symptom | Platform layer to inspect | Evidence to collect |
|---|---|---|
| VM will not start | AHV, VM configuration, host and cluster state | Task result, resource assignment, capacity, relevant alerts |
| Requested disk is missing | VM disk configuration and AOS-backed storage | Disk inventory, selected location, operation status, guest device view |
| VM has no network access | VM network assignment, guest interface, virtual and physical path | Network identity, guest configuration, path checks, related alerts |
| VM is slow | Workload metrics and shared host, storage, or network dependencies | Time range, affected objects, baseline, application observations |
| Task completed but service fails | Guest and application layer plus platform dependencies | Platform result, guest status, service check, owner confirmation |

## How it works in practice

For the database request, first split the ticket into its expected outcomes: the VM starts, its data disk is present, and the application can reach its service network. Keep the requested outcomes separate so a success in one layer does not mask a failure in another.

1. Confirm the cluster, VM name, application owner, requested compute resources, disk, and network from the change record.
2. In Prism, inspect the VM inventory and operation task. Verify that the VM is on the intended cluster and has the expected resource assignments.
3. Review the VM's disk inventory and confirm the requested data disk and capacity. Check the relevant cluster storage state before closing the storage part of the task.
4. Confirm the VM is connected to the expected virtual network. Record the network name or identifier rather than relying on a label from memory.
5. Ask the guest administrator to verify interface state, address, route, and access to the expected gateway.
6. Test the application endpoint from the agreed location. If it fails, trace the shared virtual and physical path and review relevant alerts or events.
7. Record which outcomes passed, which remain open, and which owner will perform the next check.

Suppose Prism shows the VM on the right cluster with the requested disk and a completed deployment task. The guest reports an address from an unexpected subnet. That evidence points to a network assignment or guest configuration question. It does not justify resizing the VM or changing storage. Confirm whether the selected virtual network is correct for the requested service, then review the guest's network configuration with the responsible team.

If the guest has the expected address and reaches its gateway, but an application endpoint is unavailable, the problem may be farther along the path. Check whether other VMs on the same network reach that endpoint. If peers work, inspect the affected VM's guest firewall, route, and application configuration. If peers fail too, review shared virtual network, uplink, or upstream service evidence. These comparisons narrow the next step without treating one failed connection as proof of a cluster fault.

For a failed task, preserve its identifier and result before retrying. Confirm whether the VM, disk, or network assignment partially changed. An operation that appears to fail may still have created an object or changed state. Repeating it without checking can create duplicates or make the final state harder to understand. Follow the current documented workflow for cleanup or retry.

At handoff, write a short outcome table in the ticket. Mark compute, storage, and network separately. Include the evidence and responsible owner for any open item. The application team can then see whether it is waiting for a VM operation, a disk check, or a network path investigation. This is more useful than recording only “VM deployed” when the application is still unreachable.

:::predict The change record says a VM is running on AHV, has a data disk, and is attached to “Prod-App.” The service owner reports that the application cannot connect, while Prism shows the VM powered on. What should the administrator verify before altering compute or storage?
Check that “Prod-App” is the intended network for this VM and that the guest has the expected network configuration. A running VM and attached disk are evidence about compute and storage objects, not proof of end-to-end connectivity. If the assignment is correct, follow the approved network and guest troubleshooting path and record the result. Avoid changing CPU or disk settings without evidence tying either resource to the symptom.
:::

```oca-lab
{
  "id": "nca-l-1-1b-layer-triage",
  "title": "Trace the unreachable database VM",
  "start": "assignment",
  "nodes": {
    "assignment": {
      "prompt": "The database VM is powered on, its data disk is attached, and Prism shows the “Prod-App” network. The ticket requires “DB-Service.” What is the best first check?",
      "choices": [
        {
          "label": "Compare the VM network assignment with the approved DB-Service design, then verify the guest network details.",
          "verdict": "best",
          "next": "evidence",
          "outcome": "The first check targets the layer implicated by the mismatch.",
          "explain": "The ticket and inventory name different networks. Confirm the intended assignment and guest settings before changing compute or storage."
        },
        {
          "label": "Increase vCPU because the application is unreachable.",
          "verdict": "avoid",
          "outcome": "The proposed change has no supporting compute evidence.",
          "explain": "Reachability does not establish CPU pressure. The explicit network-name discrepancy is the stronger lead, so preserve the current resource allocation while checking network evidence."
        }
      ]
    },
    "evidence": {
      "prompt": "The assignment is corrected to DB-Service, but the owner still cannot connect. The VM remains powered on and its disk is attached. What should the administrator record and investigate next?",
      "choices": [
        {
          "label": "Recreate the data disk because the service port is unreachable.",
          "verdict": "avoid",
          "outcome": "Storage recreation would not test the remaining network path.",
          "explain": "The disk is attached and the symptom is connectivity. Recreating storage adds risk without evidence that the disk caused the reported failure."
        },
        {
          "label": "Record the corrected assignment and guest address evidence, then follow the approved connectivity checks with the network and application owners.",
          "verdict": "best",
          "outcome": "The next investigation follows the unresolved service path.",
          "explain": "The assignment now matches the ticket, but that alone does not prove guest configuration or application reachability. Capture results and continue at those layers."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Treating a powered-on VM as proof that the service is ready.** Verify disk, network, guest, and application outcomes separately.
- **Changing the wrong layer to fix a symptom.** Use the observed evidence to select compute, storage, network, guest, or application checks.
- **Assuming the selected network name proves end-to-end connectivity.** Check the guest and path beyond the virtual assignment.
- **Retrying a failed task before checking partial state.** Inspect the task and current inventory first.
- **Using a global management overview for a cluster-specific incident.** Confirm the target cluster and object identity.
:::

:::exam-lens Exam focus
- Match AHV, AOS, and Prism to compute, storage, and management responsibilities.
- Follow a VM request across its resource assignments and platform dependencies.
- Distinguish VM operation status from guest and application health.
- Use scope and evidence to select the next layer to inspect.
:::

## Summary

- A VM request crosses compute, storage, networking, and management layers.
- AHV runs the guest, AOS provides software storage, and Prism manages platform objects.
- Check the VM, disk, network, and application outcomes as separate results.
- A task can complete while the guest or application still needs attention.
- Record evidence and owners so unresolved work is clear at handoff.
