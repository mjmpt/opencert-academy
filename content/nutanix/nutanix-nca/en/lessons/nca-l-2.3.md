---
id: nca-l-2.3
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.3]
lang: en
title: "Match storage operations to workload access needs"
summary: "Distinguish block, file, and object storage use cases, review capacity evidence, and plan storage changes with the workload owner."
scenario: "An application team asks for more storage for a database, while a media group needs a shared archive. The administrator must identify the required storage access model, check capacity and protection needs, and avoid treating every storage request as a disk resize."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["Nutanix AOS: scale-out storage technology", "Nutanix Unified Storage (NUS)"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS)"
    checked: 2026-12-18
    expect: ["file, object, and block storage", "S3-compatible, SMB, or NFS and iSCSI protocols"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A database team reports that a VM is running out of disk space. At the same time, a media group asks for a shared archive that can be accessed by several applications. The requests both mention storage, but they describe different access patterns. Before changing capacity, you need to confirm the workload interface, review available capacity and data protection needs, and assign each request to the right storage service.

## What you need to know

### AOS provides the core distributed storage layer

Nutanix AOS provides scale-out software storage for the Nutanix Cloud Infrastructure platform. AOS combines storage resources across nodes and serves storage to workloads. This is different from managing every physical disk as an independent application disk. The platform presents storage through logical constructs that administrators manage according to the cluster and workload design.

When a VM needs additional capacity, identify which disk or data service is full. A VM's virtual disk, a storage container, an external file share, and an object bucket are not interchangeable. An increase to one layer may not solve capacity pressure at another layer. Review the VM and storage views in Prism, then confirm the application owner means the VM's disk rather than a database tablespace, file share, or object repository.

### Match the protocol to the application

Storage access usually starts with the protocol or interface an application requires. Block storage presents a device that an operating system or application can use as a disk. File storage provides a namespace for files and directories that clients access through protocols such as SMB or NFS. Object storage uses an object interface, often through an S3-compatible API, for data addressed as objects rather than as mounted file paths or block devices.

Nutanix Unified Storage (NUS) brings file, object, and block storage services together in a unified platform. The product page lists S3-compatible, SMB, NFS, and iSCSI access protocols. Pick the service by asking how the application expects to read and write data. A Windows team share may need SMB. A Linux shared directory may use NFS. An application expecting a block device may need iSCSI. An object workflow may require S3-compatible access.

The protocol is only part of the decision. Verify application support, authentication, network reachability, performance expectations, backup or recovery requirements, and the storage service's licensed and deployed scope. Do not select block storage merely because the application runs in a VM. A VM can consume block-backed virtual disks while the application separately uses a file or object service.

### Capacity and protection are separate questions

When a storage alert occurs, distinguish physical capacity from allocated, consumed, and protected capacity. Review the relevant Prism or storage service view, and compare the current value with the workload's growth pattern. Ask whether the request is for more capacity, lower latency, improved throughput, additional protection, or a new access method. These are different problems and lead to different actions.

Data protection also affects how storage is operated. Nutanix describes integrated snapshots and replication as platform capabilities for recovery from failures and larger site events. A snapshot can provide a point-in-time recovery option, but it is not the same as a complete backup strategy. Replication copies data to another location or environment, but recovery still needs an agreed plan and a tested process. Confirm retention, recovery point, recovery time, and ownership with the service team.

### Storage changes need a defined owner and rollback plan

Storage changes can affect performance, access, and recovery. Before expanding a virtual disk or changing a service configuration, identify what the application will see, whether downtime is expected, and who will validate it. Confirm the change is supported for the cluster's current release and the application's configuration. For a shared service, check who else uses the same namespace or storage endpoint.

Record the original configuration and capacity readings. Apply the smallest change that meets the documented need. After the change, verify that the VM or service sees the expected capacity, that the application can use it, and that alerts have cleared or have a known explanation. If the problem persists, do not continue expanding storage without checking the actual layer under pressure.

| Access need | Storage type to evaluate | Example workload question |
|---|---|---|
| A guest needs a disk-like device | Block, such as iSCSI or a VM virtual disk | Does the application or operating system require block access? |
| Multiple clients need shared files | File, such as SMB or NFS | Which clients and file permissions must be supported? |
| An application stores objects through an API | Object, such as S3-compatible access | Which API, identity, and retention needs apply? |
| A VM reports disk pressure | First identify the affected virtual disk or data service | Is the guest disk, database allocation, or remote service actually full? |

## How it works in practice

The database team requests an additional 200 GB for its service. You first determine whether the VM disk, database allocation, or a separate data service is constrained.

1. Confirm the VM and application owner, the affected database, and the error or capacity alert that triggered the request.
2. In Prism, review the VM's virtual disks and the cluster's storage status. Compare consumed and available capacity with recent growth.
3. Ask the database owner whether the constraint is guest disk space, database tablespace, transaction log, or a remote file or object service.
4. Confirm the requested change is compatible with the database layout and the cluster's capacity and protection plan.
5. Apply the approved storage change through the supported management workflow. Record the original and new values.
6. Ask the database owner to verify that the database sees the additional capacity and that application operations succeed.
7. Recheck storage alerts and record any remaining capacity risk for future planning.

For the media archive request, do not add another VM disk by default. Confirm whether the applications need file sharing, object API access, or block storage. Choose the supported service and document access controls and recovery expectations before provisioning it.

## Common pitfalls

- **Treating a VM disk, file share, and object bucket as the same thing.** Identify the application interface and protocol first.
- **Expanding capacity before identifying the full layer.** Check the guest, database, storage service, and cluster views.
- **Treating a snapshot as a full backup plan.** Confirm retention, recovery location, and the tested restore process.
- **Assuming the requested protocol is supported in every deployed edition.** Verify the current product, license, and release scope.
- **Closing a capacity ticket when the console change completes.** Confirm the guest and application can use the new capacity.

## Exam focus

- Distinguish block, file, and object access patterns.
- Recognize AOS as the core software storage layer and NUS as a unified storage service.
- Diagnose which storage layer is under pressure before changing capacity.
- Separate capacity expansion from performance, access, and protection requirements.
- Verify the application after a storage operation.

## Summary

- AOS provides scale-out software storage for NCI.
- NUS provides file, object, and block storage services with different access methods.
- Select storage based on the protocol and access pattern the workload requires.
- Capacity, performance, protection, and access are separate operational questions.
- Verify the storage change from the platform through the guest and application.
