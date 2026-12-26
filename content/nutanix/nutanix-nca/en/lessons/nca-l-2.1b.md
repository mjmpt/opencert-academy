---
id: nca-l-2.1b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.1]
lang: en
title: "Validate VM changes from request to service handoff"
summary: "Translate a VM change ticket into settings, checks, and owner validation before closing the task."
scenario: "An application owner requests more memory and a new data disk for a reporting VM. The administrator must confirm the change scope, apply it through the supported workflow, and verify the guest and application afterward."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["VMs can be moved between hosts in a cluster", "built directly into the Nutanix Cloud Infrastructure (NCI) platform"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["VM Lifecycle Management", "Versatile Storage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An application owner requests more memory and a new data disk for a reporting VM. The ticket gives a deadline but does not state the current guest memory use, disk size, storage location, or maintenance impact. You need to make the request specific, check the target cluster, apply the supported VM changes, and confirm the application can use the result.
:::

## What you need to know

### A VM change starts with a bounded request

Translate the ticket into explicit before and after values. Identify the VM, cluster, owner, requested memory, virtual CPU, disk size, network, and reason for each change. Distinguish a resource resize from a new disk, a clone, a migration, or a power operation. Similar words in a ticket can describe different tasks with different risks.

Ask for the workload evidence behind the request. A memory increase may respond to guest pressure, an upcoming report, or a changed application requirement. A new disk may be for a data set, logs, or temporary output. Record the expected outcome and how the application owner will measure it. This prevents a larger VM from being treated as success when the actual bottleneck is storage, query design, or a guest configuration issue.

### Check cluster and VM state before editing

AHV runs virtual machines on the Nutanix platform. Prism provides VM lifecycle management workflows. Before an edit, verify the VM identity, cluster, power state, current configuration, alerts, and relevant tasks. Confirm that the target cluster has suitable capacity and that the planned change fits its operational constraints. If the VM is part of a protected or highly available service, include the owner and change window in the plan.

Do not assume a configuration can be changed in every state or release. Check the current product guide for the supported workflow and any restrictions that apply to the VM's devices or runtime state. If the console blocks an edit, read the reason instead of trying an alternate path without understanding the limitation.

### Review each resource separately

Memory and virtual CPU changes affect compute configuration. A virtual disk change affects storage assignment and may require guest operating system steps before the application can use the capacity. Check the target storage location and cluster health. Confirm whether the guest must rescan disks, initialize a device, create a file system, or mount it. These guest steps depend on the operating system and should follow the system owner's procedure.

Keep the requested and provisioned size distinct from guest usable space. A virtual disk can be attached while the guest has not extended a partition or file system. Similarly, increasing VM memory does not automatically improve an application if it is limited by its own configuration or another resource. Use the application's acceptance test to confirm the intended result.

### Treat a clone and an original VM as different assets

A clone or copied VM needs its own identity, network placement, access, and application handling. Before creating one, identify whether it is for a test, recovery, or deployment workflow. Confirm whether copied data can be used in the destination environment. Prevent duplicate machine identity or unintended production access according to the guest and application procedures.

After a clone operation, verify the destination VM separately. Do not assume that the source VM's service state applies to the copy. A cloned system may have an old address, credentials, or application registration. Assign the clone an owner and retirement date if it is temporary. Keep the source intact unless the change explicitly authorizes its removal.

| VM task | Platform checks | Guest or application check |
|---|---|---|
| Change memory or vCPU | VM identity, cluster capacity, current configuration, task result | Confirm application behavior and resource observation |
| Add a data disk | Disk assignment, storage location, capacity, operation status | Confirm device, file system, mount, and application access |
| Clone a VM | Source and destination identity, storage and network placement | Confirm identity, access, data use, and service isolation |
| Move a VM | Source and destination support, placement, network mapping | Confirm guest connectivity and application transactions |
| Power operation | Target VM, service owner, dependency and maintenance window | Confirm expected shutdown or recovery behavior |

## How it works in practice

For the reporting VM request, write the acceptance conditions before opening the VM edit workflow.

1. Confirm the VM name, cluster, application owner, maintenance window, and requested before and after memory values.
2. Ask why the memory change is needed and what observation will show improvement.
3. Confirm the new disk's purpose, requested capacity, storage location, and the guest procedure for making it usable.
4. Review cluster health, available compute and storage, current alerts, VM configuration, and active tasks.
5. Apply only the approved VM changes through the supported Prism workflow. Record the task identifier and result.
6. Ask the guest owner to confirm memory visibility and disk initialization or mounting as applicable.
7. Have the application owner run the agreed report and compare its result with the prior behavior.

If the VM change succeeds but the data disk does not appear in the guest, keep the platform operation and guest configuration as separate steps. Verify that the expected virtual disk is attached. Then follow the operating system's device discovery and initialization procedure. Do not repeatedly attach additional disks to compensate for a guest that has not rescanned its devices.

If performance does not improve after the memory change, compare the same application metric over a similar workload period. Check whether query time, storage latency, or CPU pressure changed. Avoid adding more resources until the owner and operator understand which resource remains constrained. A larger VM consumes more capacity and can affect placement or headroom for other workloads.

For a temporary clone, use a separate ticket section for identity and access checks. Confirm the destination network, copied data permissions, and whether the copy can contact production services. If the clone is used for testing, record how it will be removed and who can approve that cleanup. This reduces the chance that an old copy stays powered on with stale data or excess access.

At closure, compare the requested and actual configuration and note any difference. Attach the task outcome, guest confirmation, application test, and follow-up owner. If the application test fails, keep the change open or link an incident. A completed VM task is evidence that the platform operation completed, not proof that the service requirement was met.

:::predict The VM change ticket requests 8 GB more memory and a new 200 GB data disk, but its evidence shows guest memory pressure only during month-end reporting and no disk alert; what should you confirm before changing either resource?
Confirm the owner’s expected workload outcome and review VM and cluster state, guest disk use, and capacity separately. The memory symptom does not establish a disk need, and the requested disk does not prove a storage constraint.
:::

:::warning Common pitfalls
- **Approving a resource increase without a measurable reason.** Record the symptom and acceptance test first.
- **Confusing a virtual disk with guest usable space.** Verify the device and guest file system separately.
- **Applying more than the ticket authorizes.** Keep memory, disk, clone, and network changes distinct.
- **Assuming a clone is safe to run on the production network.** Review identity, access, and data handling.
- **Closing after the Prism task succeeds.** Confirm the guest and application outcomes with their owners.
:::

:::exam-lens Exam focus
- Describe VM tasks by the object and desired outcome, not vague ticket wording.
- Check VM identity, cluster state, capacity, and current tasks before editing.
- Distinguish platform disk assignment from guest use of that disk.
- Validate guest and application behavior after a VM change.
:::

## Summary

- Make the request specific with before and after values and an owner.
- Review cluster and VM state before applying changes.
- Verify compute, disk, clone, and network outcomes separately.
- A successful platform task does not guarantee application acceptance.
- Record the final state and any follow-up owner before closing the ticket.
