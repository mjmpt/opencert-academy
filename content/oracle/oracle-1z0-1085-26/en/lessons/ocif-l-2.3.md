---
id: ocif-l-2.3
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-2.3]
lang: en
title: "Storage basics: Block Volume, Object Storage tiers, and local NVMe"
summary: "Understand OCI Block Volumes, Boot Volumes, performance tiers, Object Storage Standard, Infrequent Access, and Archive tiers, and local NVMe storage."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/overview.htm
    title: "Overview of Block Volume (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Block Volume"]
  - url: https://docs.oracle.com/iaas/Content/Object/Concepts/objectstorageoverview.htm
    title: "Overview of Object Storage (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Object Storage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage sizing and billing review
A media analytics team is migrating three datasets into OCI: a high-IOPS PostgreSQL database requiring sub-millisecond disk attachments, a 40 TB library of daily video transcodes accessed sporadically after 30 days, and an ephemeral scratch workspace for a high-performance compute cluster. Placing all three datasets on one storage type either stalls database throughput or inflates monthly storage bills.
:::

## Overview of OCI storage services

OCI separates cloud storage into four distinct service models based on how applications read and write bytes, durability guarantees, and physical scope:

1. **Local NVMe SSDs**: Ephemeral, non-replicated flash drives physically attached to Bare Metal or DenseIO compute instances.
2. **Block Volume (and Boot Volume)**: Persistent, network-attached virtual hard drives for Compute instances inside an Availability Domain.
3. **File Storage**: Managed, shared hierarchical NFS file system spanning multiple Compute instances concurrently.
4. **Object Storage**: Internet-scale, regional, flat-namespace storage accessed via HTTPS REST APIs, SDKs, or CLI.

This lesson covers **local NVMe**, **Block Volume**, and **Object Storage** tiers. The next lesson (`ocif-l-2.3b`) covers **File Storage**, backups, lifecycle rules, and replication.

## Local NVMe versus Block Volume

**Local NVMe storage** comes built into `DenseIO` and selected `HPC`/`GPU` compute shapes. Because NVMe drives sit directly on the physical host's PCIe bus, they deliver millions of IOPS with ultra-low latency. However, **local NVMe is ephemeral and non-persistent**: OCI does not replicate or back up local NVMe data automatically, and terminating the instance (or losing the physical host) permanently erases data on those drives. Use local NVMe only for temporary scratch space, caching, or clustered databases/file systems (like Cassandra or Lustre) that replicate data across nodes at the application layer.

By contrast, **OCI Block Volume** provides durable, persistent, network-attached block storage independent of a Compute instance's lifecycle:

- **Boot Volume**: A specialized Block Volume automatically created when you launch an instance to store its operating system disk. You can detach a Boot Volume from a stopped broken instance and attach it as a data volume to a healthy recovery VM to repair configuration errors.
- **Data Block Volume**: Attaches to Compute instances via **iSCSI** or **paravirtualized** attachment, formatted with NTFS, ext4, or XFS just like a physical disk.
- **Availability Domain scope**: A Block Volume exists inside **one Availability Domain** and attaches to instances in that same AD (from 50 GB up to 32 TB per volume, with multiple volumes attachable per instance).
- **Multi-attach and online resizing**: You can attach a single Block Volume to multiple Compute instances simultaneously (for clustered filesystems) and expand a volume's capacity online without detaching it.

Block Volume uses **Volume Performance Units (VPUs)** to adjust IOPS and throughput dynamically, even while the volume is attached and running:

- **Lower Cost (0 VPU/GB)**: Economical throughput-oriented option for sequential workloads and cold logs.
- **Balanced (10 VPU/GB)**: The default tier balancing solid IOPS and cost for general enterprise applications and boot disks.
- **Higher Performance (20 VPU/GB)**: High IOPS for busy transactional databases and low-latency applications.
- **Ultra High Performance (30 to 120 VPU/GB)**: Maximum IOPS and throughput for demanding databases and enterprise workloads (supports multipath iSCSI).

You can also enable **Performance-Based Auto-Tuning** so OCI adjusts VPU levels automatically within your configured min/max range as workload demand shifts.

| Storage characteristic | Local NVMe (`DenseIO`) | OCI Block Volume | OCI Object Storage |
|---|---|---|---|
| **Access protocol** | Direct PCIe NVMe block device | Network iSCSI / Paravirtualized block | HTTPS REST API / SDK / CLI |
| **Persistence** | Ephemeral (lost on termination or host failure) | Persistent independent of VM | Persistent and regional |
| **Scope** | Single physical host | Single Availability Domain | Regional (replicated across ADs/FDs) |
| **Shared across instances** | No (single host) | Optional multi-attach (requires cluster FS) | Yes (unlimited concurrent HTTP clients) |
| **Primary use case** | Scratch space, distributed cache | OS boot disks, relational databases | Unstructured files, backups, data lakes, media |

## OCI Object Storage and its four storage tiers

**OCI Object Storage** stores unstructured data of any type (images, backups, logs, Parquet files, VM snapshots) as **objects** inside logical containers called **buckets**. Every tenancy receives a globally unique **Object Storage namespace**, and buckets reside in a specific **region** and **compartment**.

Unlike Block Volumes, Object Storage has **no maximum bucket capacity limit**, scales smoothly to petabytes, automatically verifies data integrity with checksums, and replicates data across multiple Availability Domains (or across Fault Domains in single-AD regions) for high durability.

Object Storage offers **four distinct storage tiers** to match access frequency and retrieval speed with cost:

1. **Standard Tier**: Hot storage for frequently accessed, active data. Provides **instantaneous retrieval** (milliseconds) with zero minimum retention duration and no retrieval fees. Ideal for web assets, active analytics datasets, and daily ingestion pipelines.
2. **Infrequent Access (IA) Tier**: Designed for data accessed occasionally (for example, monthly audits or recent logs) while still requiring **immediate retrieval** with no restore wait time. Storage costs less per GB than Standard, but includes a **minimum 31-day retention charge** (deleting or moving objects earlier still bills 31 days) plus a **per-GB data retrieval fee** when read.
3. **Archive Tier**: Cold storage for long-term compliance records, historical raw data, and regulatory archives accessed rarely (fewer than a few times per year). Offers the lowest storage price per GB, requires a **minimum 90-day retention period**, and is **not immediately readable**: you must issue a **restore** request and wait up to **1 hour** (with restored copies remaining readable for a configurable window, default 24 hours) before downloading.
4. **Auto-Tiering (Standard <-> Infrequent Access)**: Automatically monitors object access patterns on a Standard bucket. Objects unaccessed for 30 consecutive days move to Infrequent Access automatically to save storage cost, and move back to Standard if read again, without writing custom lifecycle scripts or paying retrieval fees for auto-tiered reads.

:::exam-lens Comparing Object Storage tiers on 1Z0-1085-26
Memorize these exact tier triggers for `ocif-2.3`:
- **Immediate access, frequent reads, no minimum days** -> **Standard**.
- **Immediate access, rare reads, 31-day minimum + retrieval fee** -> **Infrequent Access**.
- **Cold compliance archive, 90-day minimum, ~1 hour restore wait** -> **Archive**.
- **Unpredictable access patterns needing hands-off optimization between Standard and IA** -> **Auto-Tiering**.
:::

:::predict A compliance officer wants to archive 5 years of transaction logs at the lowest possible storage cost. Auditors inspect logs only once every two years and can wait two hours for files to become downloadable. Which Object Storage tier matches this requirement?
**Archive Tier** matches best. It provides the lowest storage cost per GB for long-term retention (beyond its 90-day minimum), and the 2-hour audit tolerance easily accommodates Archive's restore step (typically up to 1 hour).
:::

:::warning Common Block and Object Storage mistakes
- **Storing production databases on local NVMe without cluster replication**: Local NVMe on DenseIO shapes is non-persistent. If the host fails or you terminate the instance, local data vanishes permanently.
- **Placing hot, daily-read analytics tables in Infrequent Access or Archive**: Retrieval fees (IA) and mandatory 1-hour restore steps (Archive) make frequent reads slower and more expensive than Standard or Auto-Tiering.
- **Expecting Block Volumes to attach across Availability Domains**: Block Volumes stay inside one Availability Domain; use regional backups or Object Storage when sharing data across ADs.
:::

For the media analytics team's Monday review: PostgreSQL runs on **Block Volume (Higher Performance 20 VPU/GB)**, aged video transcodes transition from **Standard** to **Infrequent Access** or **Archive**, and transient scratch files use **local NVMe** on DenseIO workers.
