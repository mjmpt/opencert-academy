---
id: oci-l-3.1
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-3.1]
lang: en
title: "OCI Block Storage fundamentals: boot volumes, block volumes, attachment modes, and encryption"
summary: "Select between boot and block volumes, choose paravirtualized or iSCSI attachments, configure multi-attach shareable access, and verify encryption at rest and in transit."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/overview.htm
    title: "Overview of Block Volume (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Block Volume"]
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/bootvolumes.htm
    title: "Working with Boot Volumes (Oracle)"
    checked: 2026-12-30
    expect: ["Working with Boot Volumes"]
  - url: https://docs.oracle.com/iaas/Content/Block/Tasks/attachingavolume.htm
    title: "Attaching a Block Volume to an Instance (Oracle)"
    checked: 2026-12-30
    expect: ["Attaching a Block Volume to an Instance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage Incident Ticket: Orphaned Database Volume After Instance Termination
An application team terminated a test compute instance during an evening maintenance window, expecting its operating system disk and attached database disk to disappear together. The next morning, the team noticed that the 500 GB application data disk was still listed in the compartment while the operating system boot disk was gone. Another team also asked to mount a read-only reference dataset onto four worker nodes simultaneously without building an NFS server. Both tickets require a clear grasp of how Oracle Cloud Infrastructure Block Volume separates boot volumes, block data volumes, attachment protocols, and multi-attach access modes.
:::

## Boot volumes versus block volumes in an availability domain

The Oracle Cloud Infrastructure (OCI) Block Volume service provides persistent, durable block storage for Compute instances. Every block volume and boot volume resides inside a single **availability domain (AD)**, so it attaches only to instances running in that same AD. OCI replicates volume data across multiple storage servers inside the AD to protect against hardware failure without manual RAID setup.

When you launch a compute instance, OCI creates a **boot volume** from the chosen platform or custom image and attaches it as the root OS disk. When you terminate the instance, you choose whether to delete or preserve the boot volume. Preserving a boot volume lets you attach it as a data volume to a rescue instance for offline repair or launch a replacement instance from it.

Regular **block volumes** hold persistent application data, database files, or logs independently of the instance lifecycle. Terminating an instance automatically detaches its block volumes, keeping them intact in the compartment until reattached or deleted. Individual volumes scale from **50 GB** up to **32 TB** in **1 GB** increments.

| Storage attribute | Boot volume | Block volume |
|---|---|---|
| Creation trigger | Created automatically at instance launch | Created explicitly via Console, CLI, API, or Terraform |
| Primary purpose | Operating system and root filesystem | Persistent application data, databases, and logs |
| Size range | 50 GB to 32 TB (minimum depends on source image) | 50 GB to 32 TB in 1 GB increments |
| Instance termination behavior | Kept or deleted based on termination option | Automatically detached and preserved intact |
| Availability domain scope | Single AD; attaches only to instances in that AD | Single AD; attaches only to instances in that AD |
| Maximum attachments per instance | One boot volume per instance | Up to 32 volumes per compute instance |

:::predict Predict before checking: an engineer terminates an Oracle Linux VM and checks the "Permanently delete the attached boot volume" box, while two 2 TB block volumes remain attached. Which volumes survive the termination?
The boot volume is permanently deleted along with the instance. Both 2 TB block volumes are detached automatically during termination and remain intact in the compartment until someone deletes them explicitly.
:::

## Paravirtualized versus iSCSI volume attachments

When you attach a block volume to a compute instance, you select an attachment type: **paravirtualized** or **iSCSI**. Your choice affects OS setup steps, raw storage throughput, and how the guest operating system interacts with the storage network.

**Paravirtualized attachment** uses the hypervisor to present the volume to a virtual machine as a virtual PCI block device (such as `/dev/oracleoci/oraclevdb`). Because the hypervisor handles the network transport underneath, the OS recognizes the disk immediately after attachment without running `iscsiadm` discovery or login commands. Paravirtualized attachments simplify automation and cloud-init scripts, though they have lower maximum IOPS and bandwidth ceilings than iSCSI on large shapes. Bare metal instances do not support paravirtualized attachments; they always use iSCSI.

**iSCSI attachment** connects the guest OS directly to the Block Volume storage target over the instance's virtual network using the Internet Small Computer Systems Interface protocol. On Linux VMs, attaching an iSCSI volume requires running the `iscsiadm` commands generated by the OCI Console or CLI (Oracle Linux platform images can also use the `ocid` service via `oracle-cloud-agent` to automate iSCSI login). iSCSI delivers the full native storage performance of the volume and compute shape, making it mandatory for Ultra High Performance workloads that require multipath I/O.

| Attachment factor | Paravirtualized | iSCSI |
|---|---|---|
| Supported instance types | Virtual machines only | Virtual machines and bare metal instances |
| OS connection steps | Automatic; appears immediately as a local block device | Requires `iscsiadm` discovery and login commands (or agent automation) |
| Peak performance profile | Lower IOPS cap on high-tier volumes | Full native IOPS and bandwidth; supports multipath |
| Operational trade-off | Fastest setup and zero guest iSCSI maintenance | Extra OS configuration; highest performance for heavy I/O |
| In-transit encryption option | Configurable per VM attachment | Available on bare metal and supported VM shapes |

To inspect attachments or attach a volume via OCI CLI, verify the volume OCID and target instance OCID first:

```bash
oci compute volume-attachment list \
  --compartment-id ocid1.compartment.oc1..exampleprod \
  --instance-id ocid1.instance.oc1.iad.examplevm01

oci compute volume-attachment attach-paravirtualized-volume \
  --instance-id ocid1.instance.oc1.iad.examplevm01 \
  --volume-id ocid1.volume.oc1.iad.exampledata01 \
  --display-name app-data-pv \
  --is-read-only false \
  --is-pv-encryption-in-transit-enabled true
```

Always unmount the filesystem inside the guest OS (and run `iscsiadm` logout for iSCSI volumes) before detaching a volume from the control plane. Detaching an active, mounted filesystem risks buffered writes never flushing to disk and can cause I/O errors or filesystem corruption.

## Multi-attach volumes and read-only shareable access

By default, a block volume attaches in **read/write** mode to a single compute instance. OCI Block Volume also supports **multi-attach** (shareable volumes), allowing one block volume to attach to multiple compute instances in the same availability domain at the same time.

When configuring multi-attach, you choose between two access modes:

- **Read/write shareable (`--is-shareable true`, `--is-read-only false`)**: Multiple instances can read and write to the same block device concurrently. Because block storage exposes raw blocks without file-level locking, standard filesystems such as `ext4` or `XFS` will corrupt metadata immediately if two hosts mount the same block device read/write. You must deploy a cluster-aware filesystem such as **OCFS2** (Oracle Cluster File System 2) or **GFS2**, or use Oracle ASM, to coordinate concurrent writes safely.
- **Read-only shareable (`--is-shareable true`, `--is-read-only true`)**: Multiple instances attach the same volume strictly for reading. Writes from attached instances are blocked at the storage layer, so no cluster filesystem is required if the volume is populated beforehand and never modified while shared.

Read-only shareable attachments solve common operational patterns such as distributing large static reference datasets, machine learning weights, or immutable configuration bundles across a fleet of worker nodes without duplicating storage capacity on every node. If you later need to update the reference dataset, detach the read-only attachments or update the source volume through a single controlled writer instance before re-exposing it read-only.

```bash
oci compute volume-attachment attach-iscsi-volume \
  --instance-id ocid1.instance.oc1.iad.exampleworker02 \
  --volume-id ocid1.volume.oc1.iad.examplerefdata \
  --is-shareable true \
  --is-read-only true
```

:::warning Cluster filesystem requirement for concurrent writes
Never mount a read/write shareable block volume with standard local filesystems like `ext4`, `XFS`, or `NTFS` on two instances at once. Each OS kernel caches filesystem metadata independently and overwrites the other's allocation tables. Use a cluster filesystem (OCFS2 or GFS2) for shared read/write block access, or switch to OCI File Storage for standard NFS shared directories.
:::

## Encryption at rest and encryption in transit

OCI Block Volume enforces **encryption at rest** for every boot volume, block volume, and backup using **AES-256** encryption, which cannot be disabled. By default, OCI uses **Oracle-managed keys** and rotates them automatically.

For workloads requiring key lifecycle control, revocation, or audit logs, assign a **customer-managed master encryption key** stored in **OCI Vault**. Each volume receives a data encryption key wrapped by your Vault master key (envelope encryption). You can assign a Vault key at creation (`--kms-key-id`), switch key types later, or revoke access by disabling the key version in OCI Vault.

**Encryption in transit** protects traffic between compute instances and Block Volume storage servers:

- On **virtual machines with paravirtualized attachments**, enable in-transit encryption per attachment (`--is-pv-encryption-in-transit-enabled true`) or at boot volume creation.
- On **bare metal instances** and supported shapes using iSCSI attachments, in-transit encryption runs natively when enabled on the attachment.
- Volumes using Vault customer-managed keys also apply that key configuration to in-transit encryption.

Block Volume encryption protects against physical media exposure and network interception between compute and storage hosts; it does not replace OS permissions or database encryption for privileged guest users.

:::exam-lens Recognizing Block Storage architecture decisions on 1Z0-1072-26
Expect scenario questions on `oci-3.1` that test three architectural boundaries:
1. **Availability domain scope**: Boot and block volumes belong to a single AD. You cannot attach a block volume in AD-1 directly to an instance in AD-2; you must clone or restore a backup into AD-2 first.
2. **Paravirtualized vs iSCSI**: Choose paravirtualized for fast VM attachment without `iscsiadm` setup; choose iSCSI for bare metal instances or workloads needing maximum native IOPS and multipath.
3. **Shareable vs File Storage**: Choose read-only shareable block volumes for immutable shared reference disks in one AD, OCFS2/cluster filesystems for shared read/write block access, and OCI File Storage when standard NFS sharing across ADs in a region is required.
:::

## Operational verification checklist

Before closing a block volume provisioning or recovery ticket, confirm four points against the OCI Console or CLI output:

1. The volume `availability-domain` matches the target compute instance `availability-domain`.
2. The attachment type (`paravirtualized` or `iscsi`) and shareable flags (`is-read-only`, `is-shareable`) match the guest OS configuration and cluster filesystem design.
3. The `kms-key-id` field reflects the required OCI Vault master key when compliance mandates customer-managed encryption at rest.
4. For boot volumes kept after instance termination, the preserved boot volume is explicitly tagged or reattached before the next cleanup sweep deletes unattached disks.
