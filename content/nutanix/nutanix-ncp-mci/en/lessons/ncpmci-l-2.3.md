---
id: ncpmci-l-2.3
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-2.3]
lang: en
title: "Manage workload storage"
summary: "Provision and manage VM virtual disks, Nutanix Volumes iSCSI Volume Groups, disk bus types, snapshots, and external storage connectivity for enterprise workloads."
scenario: "A SQL failover cluster requires shared block storage accessible simultaneously from multiple VMs, while an existing application VM needs an online disk expansion and improved storage performance."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/volumes
    title: "Nutanix Volumes"
    checked: 2026-12-18
    expect: ["block storage", "iscsi", "access block storage resources from vms and iscsi simultaneously"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS)"
    checked: 2026-12-18
    expect: ["block, file, and object storage", "s3-compatible, smb, or nfs and iscsi protocols"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two enterprise applications need storage changes during the weekend window. First, a web analytics VM is running low on its data volume and requires online vDisk expansion without downtime. Second, a Microsoft SQL Server Always On Failover Cluster Instance (FCI) requires shared block storage visible simultaneously to both cluster nodes. Choosing the wrong attachment type or forgetting iSCSI security controls can break cluster failover or prevent the guest OS from recognizing expanded disks.
:::

## What you need to know

### VM virtual disks (vDisks) and bus selection

Standard AHV virtual disks attach directly to a single VM using one of several virtual bus types:

- **SCSI:** The recommended bus type for most OS and data disks on modern Linux and Windows guests (with VirtIO drivers installed on Windows). It supports multiple disks, good concurrency, and hot-plug/hot-add operations.
- **PCI:** Offers low-overhead direct presentation for specialized high-throughput Linux or supported workloads, though fewer total disks may be supported per VM compared to SCSI.
- **IDE:** Legacy compatibility bus used primarily for CD-ROM/ISO media or older operating systems lacking VirtIO support. Avoid placing production database disks on IDE.

When expanding an existing vDisk in Prism, always complete the change in two layers: first enlarge the virtual disk in Prism, then rescan and extend the partition and filesystem inside the guest operating system. Shrinking an attached vDisk directly in place is not supported because it risks truncating guest filesystem data.

### Nutanix Volumes and Volume Groups

Nutanix Volumes exposes enterprise-grade, scale-out block storage as **Volume Groups (VGs)** inside AOS. A Volume Group contains one or more virtual disks that can be presented to:

- **AHV VMs via direct attachment** (managed through Prism without configuring in-guest iSCSI initiators).
- **In-guest or external physical clients via iSCSI** (connecting through the cluster Data Services IP address).

Volume Groups are ideal for clustered databases (such as SQL FCI, Oracle RAC, or Windows Server Failover Clustering), shared application data, and workloads needing independent snapshot, QoS, or backup lifecycles separate from the VM's boot disk. Nutanix Volumes supports simultaneous access from multiple authorized initiators when configured with shared attachment for cluster-aware filesystems.

### Securing iSCSI access with IQN and CHAP

Never leave a Volume Group open to anonymous network discovery. Restrict access explicitly by approving each client's iSCSI Qualified Name (IQN) or client IP attachment list. For environments requiring an additional authentication layer, enable Challenge-Handshake Authentication Protocol (CHAP) with strong passwords rotated according to security policy.

Verify network path isolation for iSCSI traffic. Keep the Data Services IP reachable over reliable, low-latency uplinks, and confirm firewall rules allow TCP port 3260 between approved initiators and the DSIP.

### Workload storage QoS and Flash Mode

When noisy neighbor workloads compete for storage IOPs on a shared cluster, administrators can review vDisk or Volume Group latency metrics in Prism and apply targeted controls. Storage QoS limits cap excessive I/O from runaway batch jobs or test servers so latency-sensitive databases stay responsive. For small, latency-critical datasets, Flash Mode (pinning data in the SSD tier on hybrid clusters) can reduce read latency spikes without affecting other workloads.

### Nutanix Files and Objects overview

When workloads need shared filesystems rather than block disks, deploy Nutanix Files (SMB and NFS) instead of attempting to force multiple unrelated VMs onto a single shared block disk without a cluster-aware filesystem. For cloud-native logs, backups, and unstructured data repositories, Nutanix Objects offers S3-compatible object storage from the same platform.

| Workload storage option | Protocol / attachment | Best-fit use case |
|---|---|---|
| Standard VM vDisk (SCSI) | Direct VirtIO SCSI to 1 VM | OS boot disks and single-VM application data |
| Volume Group (Direct Attach) | Attached to AHV VM(s) via Prism | Independent lifecycle, resizing, or clustered VMs |
| Volume Group (iSCSI) | TCP 3260 via Data Services IP | Physical servers, SQL FCI, Oracle RAC, containers |
| Nutanix Files | SMB / NFS | Shared user folders, home directories, app file shares |
| Nutanix Objects | S3-compatible REST | Backups, archives, logs, and cloud-native apps |

## How it works in practice

Use this workflow to expand a VM disk and provision a shared Volume Group for a two-node SQL cluster:

1. Confirm the cluster has a configured Data Services IP (DSIP) address and adequate free space inside the target storage container.
2. For the analytics VM, locate the VM in Prism, open Disks, edit the target SCSI data vDisk to the new larger size, and save.
3. Log in to the analytics VM guest OS, rescan storage devices, extend the partition, and grow the filesystem. Verify the new capacity in both the OS and Prism.
4. For the SQL cluster, create a new Volume Group in Prism (`vg-sql-shared`), assign it to the database storage container, and add the required data and log virtual disks.
5. Configure client authorization by adding both SQL node IQNs (and enable CHAP authentication if mandated by security policy). Enable shared attachment as required for failover clustering.
6. Inside both SQL nodes, connect the iSCSI initiator to the cluster DSIP, verify persistent targets are configured, and bring the shared disks online within the cluster manager only.
7. Run a failover test moving the cluster role from Node 1 to Node 2 to validate continuous read/write access across the shared Volume Group.

### Separate a disk-size symptom from a shared-storage requirement

The weekend request contains two independent tickets. The analytics VM needs more capacity on a disk it owns. The SQL failover pair needs a shared block device that both authorized cluster nodes can access under cluster control. Reusing the same attachment pattern for both tasks would add complexity to the first and create risk for the second. Begin by confirming the application owner, maintenance window, current free capacity, guest operating system, and rollback plan for each request.

For the analytics VM, collect the current virtual disk size and the guest's partition and filesystem layout. A larger value in Prism proves only that the virtual device was expanded. If the guest still reports the old filesystem size, likely explanations include a missing device rescan, an intervening partition, or a filesystem-specific extension step that has not been completed. The evidence that resolves the question is a guest-side device and filesystem view after the rescan, compared with the Prism disk capacity. Preserve the existing data and do not attempt an in-place shrink as a cleanup shortcut. If the guest cannot extend online, schedule the supported guest procedure rather than claiming the Prism edit alone completed the request.

For SQL, record both node IQNs, the target Data Services IP, network reachability, and the cluster's supported shared-disk configuration. If only one node sees the target, check authorization and the initiator path on the missing node before rebuilding the Volume Group. If both discover it but the cluster cannot use it, discovery is not the same as safe concurrent ownership. Confirm shared attachment and cluster-aware disk handling. A standalone filesystem mounted read-write by two unrelated guests can corrupt data. Conversely, if the application only needs ordinary shared folders, a file service may fit better than raw block storage.

Security checks must be part of the storage change. Restrict initiators to approved IQNs or attachment entries, apply CHAP where policy requires it, and verify that TCP 3260 is allowed only across the intended network path. A broad firewall opening may make a test pass while exposing discovery to systems that have no business access. Keep credentials out of tickets and capture only the evidence needed to prove authorization and connectivity.

After the disk expansion, confirm the guest sees the expected capacity and the application can write to the intended mount point. After Volume Group provisioning, confirm both nodes see the expected disks and perform a controlled role failover with application-owner approval. Monitor latency and errors during the test. Close each ticket with its own before-and-after evidence because a successful guest resize says nothing about shared-storage failover, and a successful failover says nothing about the analytics filesystem.

:::predict Prism shows the analytics vDisk at its new size, but the guest filesystem still shows the old capacity after the change. Which completion step is missing?
Rescan storage inside the guest, then extend the partition and filesystem using the supported procedure for that OS. Prism changed the virtual device size only. Verify the guest filesystem reports the new capacity and the application can use it.
:::

:::warning Common pitfalls
- **Attaching a single block Volume Group to two standalone non-clustered VMs.** Without a cluster-aware filesystem (like WSFC/CSV), simultaneous writes corrupt data immediately.
- **Expanding a vDisk in Prism and forgetting the guest OS.** The extra capacity stays unallocated until the guest rescans and extends its partition and filesystem.
- **Skipping IQN or CHAP authorization for iSCSI Volume Groups.** Leaving discovery unrestricted lets unauthorized hosts mount or overwrite production block storage.
- **Using IDE for production database disks.** Always prefer SCSI (with VirtIO drivers on Windows) for modern performance and hot-add support.
- **Expecting to shrink a vDisk directly inside Prism.** Disk shrinking is unsafe in place; migrate data to a smaller newly attached disk instead.
:::

:::exam-lens Exam focus
- Compare SCSI, PCI, and IDE disk bus types on AHV.
- Know when to use standard vDisks versus Volume Groups (direct attach or iSCSI) versus Nutanix Files/Objects.
- Understand the role of the Data Services IP, IQN authorization, and CHAP authentication for Nutanix Volumes.
- Remember that vDisk expansion requires both a Prism change and a guest OS partition/filesystem extension.
:::

## Summary

- Standard SCSI vDisks handle single-VM OS and data disks efficiently with VirtIO drivers.
- Nutanix Volumes provides scale-out iSCSI and direct-attach Volume Groups for clustered databases and physical clients.
- Protect iSCSI Volume Groups with explicit IQN authorization, CHAP where required, and reliable DSIP connectivity.
- Match shared files to Nutanix Files (SMB/NFS) and S3 workloads to Nutanix Objects rather than misusing raw block storage.
- Never mount a shared block volume concurrently from non-clustered VMs without a cluster-aware filesystem.
