---
id: nca-l-2.1
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.1]
lang: en
title: "Perform and verify common virtual machine tasks"
summary: "Use Prism to plan VM creation and routine changes, then verify VM state, resources, and application access."
scenario: "An application team requests a test VM, then reports that a later resize did not improve response time. The administrator must review the request, use the Prism management workflow, and validate both the VM configuration and the service result."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["creating and managing virtual machines (VMs)", "High Availability (HA)", "Live Migration"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["Prism Element is for single cluster operations", "Prism Central management plane"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company asks for a test VM for a new build pipeline. The request names a CPU and memory target but does not state the network, storage, or owner. After the VM is created, the build team says it is slow and asks for twice as many virtual CPUs. You need to make the request complete, apply the change through the appropriate Prism workflow, and verify whether the actual bottleneck is compute capacity.
:::

## What you need to know

### Plan the VM change

AHV provides virtualization capabilities for creating and managing VMs. Prism provides the management interface for the Nutanix infrastructure. In an operational setting, VM creation and modification should begin with a defined workload request. A form can collect settings, but it cannot decide whether those settings fit the application's performance, availability, and security needs.

Before creating or changing a VM, record its purpose, owner, environment, operating system, CPU and memory needs, network placement, storage requirements, and recovery expectations. A production database and a temporary build worker may use the same VM interface, but they have different change controls and operational requirements. Confirm who approves resource changes and how the team will verify the result.

### Choose the correct management scope

Nutanix Prism Element is used for operations on a single cluster. Prism Central provides a management plane for multiple Prism Elements. The appropriate scope depends on where the target VM is registered and what management workflow is available in the deployed release.

If the organization manages several clusters, verify the VM's cluster and project before making changes. Similar names can appear in separate environments. Confirm the VM identifier and cluster context in the console, not only the display name in a ticket. A change to a staging VM in one cluster will not resolve a performance issue affecting the production VM in another.

### Create or deploy a VM with the request details

When deploying a VM, select the appropriate image or installation method, then assign compute, memory, network, and storage settings according to the workload plan. The exact available controls depend on release, hypervisor, permissions, and installed features. Keep the operating system and application requirements explicit. Do not copy settings from a similar VM without checking its workload and ownership.

Use the requested network segment and access policy. A VM can be powered on and still be unreachable if its virtual network, address assignment, or guest configuration is wrong. Storage selection also matters. Confirm that the target storage is appropriate for the workload and available to the VM's cluster. If the deployment uses a template, verify its contents and update status before creating instances from it.

After creation, verify that the VM has the expected name, owner, image, CPU, memory, network, and disks. Check its power state and recent tasks. Then validate reachability and application behavior with the requestor. These checks turn a completed console task into a verified service change.

### Change resources based on evidence

Requests to add CPU or memory often reflect a symptom rather than a diagnosis. Review the VM's performance data and the host or cluster context before resizing. A VM can be slow because of guest-level configuration, network latency, storage response, host contention, or the application itself. Adding vCPU does not fix a storage bottleneck and can increase contention if cluster capacity is already constrained.

Plan a resource change with the application owner. Check the current allocation, observed usage, any relevant alerts, and the change window. Apply the smallest justified adjustment through the supported interface. Afterward, compare the same metrics and user-facing behavior. If the service does not improve, roll back or continue diagnosis according to the change plan instead of repeatedly increasing resources.

### Availability and movement

Nutanix describes AHV as providing high availability behavior that can restart VMs on healthy hosts after a physical host failure. AHV also supports live migration of VMs between hosts in a cluster. These capabilities help with availability and maintenance, but they do not remove the need to check workload health. An automatic restart may restore a VM while its application still needs recovery or validation.

Use live migration as a platform operation with a clear reason, such as a host maintenance procedure or a supported placement workflow. Check the current cluster health and resource capacity, then follow the documented interface procedure. Do not assume that a migration changes the VM's network or application configuration. Verify the VM after the task completes.

| VM task | Before the change | Verification after the task |
|---|---|---|
| Create or deploy | Confirm owner, image, network, storage, and requested resources | Check inventory, power state, assignments, reachability, and application behavior |
| Resize CPU or memory | Compare requested size with observed usage and cluster capacity | Review the same metrics and confirm user-visible improvement |
| Change network or disk | Verify application dependencies and approved target settings | Confirm attachment, connectivity, guest recognition, and service operation |
| Migrate between hosts | Check cluster health, capacity, and maintenance scope | Confirm task completion, VM state, performance, and application access |
| Restart after a failure | Determine whether the VM or application needs recovery steps | Confirm operating system readiness and application consistency |

## How it works in practice

The build team requests a larger VM. You use the ticket as the start of the investigation, not as proof that CPU is the bottleneck.

1. Confirm the VM identifier, cluster, environment, owner, and current resource assignment in Prism.
2. Review the time window when the build is slow. Compare CPU, memory, storage, and network information available for that VM and cluster.
3. Ask the build owner what action is slow and whether the same delay occurs from another VM or endpoint.
4. If the evidence supports a CPU increase, record the proposed value and expected impact. Confirm capacity and approval before applying it.
5. Apply the resource change through Prism in the approved window. Review the task result and confirm the VM's new configuration.
6. Ask the build owner to repeat the same workload. Compare completion time and platform metrics with the baseline.
7. If performance is unchanged, stop adding CPU. Restore the previous setting if appropriate and investigate other layers.

This process leaves an auditable reason for the change. It also avoids masking the original issue with a larger configuration that consumes more cluster capacity.

:::predict The build VM has 4 vCPU and 8 GB memory. During the reported slow build, CPU is not consistently busy, storage response time is high, and a second VM on the same network is also slow. Should you double the VM’s vCPU allocation as the first change?
No. The observed CPU data does not support a compute increase, while longer storage response times and a second affected VM point toward a shared storage or platform path that needs investigation. Confirm the time window, cluster context, and workload evidence with the application owner. Make a scoped change only when evidence identifies its cause, then compare the same build and metrics after the approved action.
:::

:::warning Common pitfalls
- **Creating a VM from an incomplete request.** Get the owner, environment, network, storage, and recovery needs before deployment.
- **Selecting a VM by display name alone.** Confirm its identifier and cluster context before making a change.
- **Increasing CPU without checking the bottleneck.** Compare performance evidence across compute, memory, storage, and network.
- **Assuming a successful task means the application works.** Verify reachability and the service with its owner.
- **Treating high availability as an application recovery plan.** A VM restart does not prove that the application is healthy or consistent.
:::

:::exam-lens Exam focus
- Identify AHV as the virtualization layer and Prism as the management interface.
- Recognize the planning details needed for VM creation and changes.
- Use workload and capacity evidence before selecting a resource adjustment.
- Verify VM state and application behavior after an operation.
- Distinguish VM availability features from application-level validation.
:::

## Summary

- VM tasks should follow a complete request and an approved change process.
- Confirm the VM and cluster context before changing resources.
- Use performance evidence to choose a change instead of guessing at the bottleneck.
- Validate task completion, VM configuration, connectivity, and application behavior.
- High availability and migration features do not replace service-level checks.
