---
id: nca-l-2.3b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.3]
lang: en
title: "Trace a storage request from cluster capacity to guest use"
summary: "Separate raw, usable, allocated, and guest-visible capacity before changing a VM disk or storage container."
scenario: "A database team says a volume is nearly full and asks for a larger virtual disk. The administrator must confirm where capacity is consumed and whether the VM, guest file system, or cluster needs action."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["Nutanix AOS: scale-out storage technology", "compute, storage, and networking resources"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS)"
    checked: 2026-12-18
    expect: ["block, file, and object storage", "software-defined data services platform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A database team reports that a volume is nearly full and asks for a larger virtual disk. The VM's configured disk size appears adequate, while the cluster storage view shows less free capacity than the application team expected. You need to determine whether the constraint is in the guest file system, the virtual disk, the storage allocation, or the cluster before making a change.
:::

## What you need to know

### Capacity has several different meanings

Storage capacity can be described as raw physical capacity, capacity available after platform protection, space allocated to virtual disks, and free space visible inside a guest file system. These values answer different questions. A large raw capacity does not mean every byte can be allocated to a VM. A virtual disk's configured size does not mean its guest file system has been extended or that the application has space available.

Start by identifying the exact object that is full. Ask for the VM, disk, guest mount point, and application volume. Record the observed capacity and time. Then compare the guest report with the VM disk configuration and cluster storage view. If the guest file system is full but the virtual disk has unused capacity, the guest may need a file system expansion. If the virtual disk is at its configured size, the platform may need a disk resize after checking capacity and approval.

### AOS provides the software storage layer

Nutanix AOS provides the scale-out storage technology in NCI. It combines storage resources across nodes for infrastructure workloads. Storage views may expose several measures, including capacity and allocation. Protection and existing workload placement affect how much capacity is available for additional use. Use the current cluster view and product guidance for the deployed configuration rather than converting raw disk totals into a promise of usable VM space.

Storage operations should be scoped to the intended cluster and workload. Check cluster health, alerts, current tasks, and capacity before expanding a disk or changing storage placement. If the cluster is degraded or another operation is running, reassess whether the change is safe now. A request to increase one disk should not silently become a broad storage reconfiguration.

### Disk allocation and guest use are separate steps

The platform can attach or resize a virtual disk through supported workflows. The guest operating system may still need to discover the device, expand a partition, create or extend a file system, and mount it. These steps are guest administration tasks and should follow the operating system's documented process. Do not instruct an operator to format a disk until the device identity and data handling plan are confirmed.

When a new disk is expected, check that it is attached to the intended VM and has the requested size. Confirm that the guest sees the expected device before initializing it. If the disk contains data, determine whether the task should preserve it. A wrong device selection can destroy data even if the platform operation itself succeeded.

### NUS and NCI storage roles are not interchangeable

NCI's AOS storage layer supports infrastructure workloads, including VM storage. Nutanix Unified Storage (NUS) addresses file, object, and block storage services. A request for a shared file service or object access may require a different design than a VM virtual disk. Clarify the access pattern and service boundary before routing a ticket to the storage team.

For any storage request, capture performance, protection, access, capacity growth, and recovery needs. A database disk may need different operational checks from a user file share. Avoid assuming that a product name guarantees a particular protocol, performance level, or license in a specific cluster. Confirm current product and deployment details before promising a feature.

| Reported issue | Likely layer | First evidence to compare |
|---|---|---|
| Guest mount is full but virtual disk has room | Guest file system or application use | Mount usage, disk layout, application growth |
| Virtual disk is at its configured size | VM disk configuration and cluster capacity | Requested size, current size, cluster health and free capacity |
| Cluster allocation is near a limit | Platform capacity and protection | Current capacity view, protection state, active tasks |
| New disk is absent in the guest | VM attachment or guest device discovery | Prism disk list, task status, guest device list |
| Shared file service request | NUS service design | Protocol, access, data protection, performance, ownership |

## How it works in practice

For the database request, gather evidence at each capacity boundary before approving a resize.

1. Ask the database owner for the exact VM, disk, mount point, current usage, growth rate, and service impact.
2. Compare the guest file system report with the virtual disk size shown in the VM configuration.
3. Review the cluster storage view, health, alerts, running tasks, and available capacity.
4. Determine whether the change is a guest file system extension, a virtual disk resize, or both.
5. Confirm the requested target size, data preservation requirements, approval, and maintenance impact.
6. Apply the supported platform disk operation. Record the task and verify the resulting VM disk size.
7. Ask the guest owner to complete the appropriate device or file system procedure and confirm application access.

Suppose the guest reports 98 percent use on a mount, but the virtual disk has unused space. Increasing the virtual disk may be unnecessary. The guest owner may need to expand the file system to use capacity that is already available. Verify the partition layout and change procedure before asking for a platform resize. If application logs are consuming the space, the team may need retention changes instead of more disk.

Suppose the virtual disk is full and the cluster's available capacity is limited. Do not approve a size increase from the guest percentage alone. Estimate the requested allocation, review protection and current cluster health, and confirm whether another storage operation is running. If the cluster cannot safely support the request, discuss cleanup, workload placement, or capacity expansion with the service owner before changing the VM.

After the platform task completes, keep the platform and guest results separate. Confirm that Prism shows the target disk size and the task succeeded. Then have the guest owner confirm the expected device and usable file system capacity. Ask the database team to run a read and write operation or its approved health check. A disk visible in the guest is not the same as a healthy database volume.

For shared file, object, or block requests, capture service-specific requirements and route them to the team responsible for NUS design. The VM disk workflow does not provision every storage service. Record access model, client scope, capacity, protection, and recovery requirements so the design can be reviewed against the appropriate product capabilities.

:::predict The guest reports 98 percent use on a mount, the virtual disk has 40 GB unallocated within its configured size, and the cluster reports a capacity alert; what must be resolved before choosing a resize?
Reconcile guest, virtual disk, and cluster evidence, then resolve the cluster capacity alert with the storage owner before any allocation change. The guest percentage alone does not establish that the cluster can safely provide more capacity.
:::

:::warning Common pitfalls
- **Treating raw capacity as usable workload capacity.** Check the current cluster view and protection state.
- **Resizing a virtual disk when only the guest file system needs work.** Compare all capacity boundaries first.
- **Formatting a disk before verifying its identity and data.** Confirm the device and preservation plan.
- **Approving a storage increase during degraded health without review.** Reassess cluster readiness and capacity.
- **Routing every storage request through VM disk operations.** Distinguish VM storage from NUS file, object, and block services.
:::

:::exam-lens Exam focus
- Describe the AOS storage role and distinguish it from guest file system management.
- Interpret raw, allocated, configured, and guest-visible capacity as separate measures.
- Select the layer that needs action based on the observed capacity boundary.
- Recognize when a request belongs to NUS rather than VM disk administration.
:::

## Summary

- Identify exactly which disk, mount, or storage service is constrained.
- Compare guest use, virtual disk configuration, and cluster capacity before changing size.
- A platform disk operation may need a separate guest file system step.
- Validate data preservation, cluster health, and application behavior.
- Route file, object, and block service requests to the right storage design process.
