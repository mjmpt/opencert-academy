---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: en
title: "High-performing block and file storage: EBS, instance store, EFS and FSx"
summary: "Match block and file storage to performance needs: EBS volume types, instance store, EFS throughput modes and the FSx family."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-11-23
    expect: ["gp3", "io2", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-11-23
    expect: ["instance store"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-11-23
    expect: ["bursting", "elastic", "provisioned"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-11-23
    expect: ["fsx"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A trading analytics company runs a PostgreSQL database on EC2 that needs steady, very low latency disk I/O. Its batch jobs write large log files sequentially. Twenty application servers in three AZs need a shared directory for reports, and a Windows team needs an SMB file share with Active Directory permissions. A single "fast disk" answer does not cover all four needs, and you must choose a storage type for each.

## What you need to know

### Characteristics that drive the choice

Storage performance has several dimensions: **IOPS** (operations per second, important for small random reads and writes such as databases), **throughput** (MB/s, important for large sequential transfers such as logs and analytics), **latency** (time per operation) and **scalability** (how large and how many clients). Access type matters too: block (one host, raw volume), file (shared, POSIX or SMB semantics) and object (HTTP, covered next lesson).

### Amazon EBS

EBS provides network-attached block volumes for EC2 in one AZ, with durable replication within that AZ and snapshots for backup. Volume families:

| Type | Medium | Strength | Use |
|---|---|---|---|
| gp3 | SSD | Baseline 3,000 IOPS and 125 MiB/s, IOPS and throughput configurable independently of size, up to 16,000 IOPS | Default for most workloads, boot volumes |
| gp2 | SSD | IOPS tied to size (burst credits), older | Legacy, migrate to gp3 |
| io2 and io2 Block Express | SSD | Provisioned IOPS, highest durability, sub-millisecond latency, io2 up to 64,000 IOPS (Block Express more) | Critical databases with sustained IOPS |
| io1 | SSD | Provisioned IOPS, older | Legacy |
| st1 | HDD | Low-cost throughput-optimized | Big data, log processing, sequential |
| sc1 | HDD | Lowest cost cold HDD | Infrequent access, large sequential |

Rules of thumb: choose gp3 unless you can show a need for more than the gp3 maximum IOPS or for Multi-Attach, then io2. Choose st1 for streaming sequential workloads, and sc1 only for cold data. HDD volumes cannot be boot volumes. Performance is also capped by the **instance**: an EC2 instance has its own EBS bandwidth and IOPS limits, so a fast volume on a small instance is wasted. **EBS-optimized** instances give dedicated bandwidth. You can modify volume type, size and IOPS on a live volume (Elastic Volumes). **Multi-Attach** on io1 and io2 lets several Nitro instances in the same AZ attach one volume for clustered applications. Snapshots are incremental, and **Fast Snapshot Restore** removes the first-access latency when creating volumes from snapshots.

### EC2 instance store

Instance store is disk physically attached to the host. It offers very high IOPS and throughput at no extra charge (NVMe SSD on storage optimized instances), but the data is **ephemeral**: it is lost if the instance stops, hibernates or the hardware fails. Use it for caches, buffers, scratch space and replicated data stores such as Cassandra or Kafka where the application tolerates the loss of a node. Never use it as the only copy of important data.

### Amazon EFS

Amazon EFS is a managed, elastic NFS file system for Linux, shared by thousands of clients across AZs. It grows and shrinks automatically. Key choices:

- **Throughput modes**: **Elastic** (automatically scales throughput with the workload, the recommended default for spiky or unpredictable patterns), **Provisioned** (you set throughput independent of size) and **Bursting** (throughput scales with the size of data stored).
- **Performance mode**: General Purpose (lowest latency, recommended) and Max I/O for highly parallel workloads, in older configurations.
- **Storage classes**: Standard, Standard-IA, Archive and One Zone variants, with lifecycle management to move cold files.
- Mount with the `efs` mount helper over TLS, with mount targets in each AZ and security groups.

EFS works with EC2, containers on ECS and EKS, and Lambda. It has higher latency per operation than EBS, so a database engine on EFS is usually the wrong choice.

### Amazon FSx

FSx provides fully managed file systems built on popular technologies:

| Service | Protocol and feature | Choose when |
|---|---|---|
| FSx for Windows File Server | SMB, Active Directory, DFS, Windows ACLs, Multi-AZ | Windows applications, user shares, SQL Server shared storage |
| FSx for Lustre | Parallel file system, sub-millisecond latency, hundreds of GB/s throughput, links to S3 | HPC, machine learning, media rendering |
| FSx for NetApp ONTAP | NFS, SMB, iSCSI, snapshots, cloning, tiering | Migrating NetApp workloads, multi-protocol |
| FSx for OpenZFS | NFS, snapshots, cloning, low latency | Migrating ZFS or Linux file servers |

### Choosing

| Requirement | Pick |
|---|---|
| Boot volume, general database | EBS gp3 |
| Highest sustained IOPS, mission-critical database | EBS io2 |
| Large sequential throughput at low cost | EBS st1 |
| Temporary very fast scratch | Instance store |
| Shared Linux file system across AZs | EFS |
| Windows SMB with AD | FSx for Windows File Server |
| HPC scratch tied to S3 | FSx for Lustre |
| Mixed NFS, SMB and iSCSI from NetApp | FSx for ONTAP |

## How it works in practice

For the analytics company:

1. Put the PostgreSQL data on an io2 volume sized for the working set, with 20,000 provisioned IOPS, on an EBS-optimized instance whose EBS limits are above that number. Put WAL on a separate gp3 volume.
2. Put batch logs on an st1 volume attached to the batch instance, since writes are large and sequential.
3. Create an EFS file system with Elastic throughput and mount targets in three AZs. Mount it on all 20 servers for shared reports.
4. Create an FSx for Windows File Server Multi-AZ file system joined to the company Active Directory for the SMB share.
5. Use instance store on the cache nodes for temporary query results and rebuild it from the database on failure.

```bash
aws ec2 create-volume --availability-zone eu-west-1a --volume-type io2 --size 500 --iops 20000 --encrypted
aws ec2 modify-volume --volume-id vol-0abc1234 --volume-type gp3 --iops 6000 --throughput 250
sudo mount -t efs -o tls fs-0123456789abcdef0:/ /mnt/reports
```

Benchmark with a tool such as `fio` that matches the application's block size and queue depth, and watch the CloudWatch metrics `VolumeQueueLength` and `BurstBalance` (gp2 and HDD) to see saturation.

## Common pitfalls

- **Buying IOPS the instance cannot deliver.** Check the instance's EBS limits.
- **Using EFS for a transactional database.** Latency per operation is too high.
- **Putting important data on instance store.** It disappears with the instance.
- **Using HDD for random I/O.** st1 and sc1 are built for sequential throughput.
- **Staying on gp2 out of habit.** gp3 is usually cheaper and more predictable.
- **Single-AZ thinking.** An EBS volume lives in one AZ. Share data across AZs with EFS or FSx Multi-AZ, or replicate at the application layer.

## Exam focus

- Select the EBS volume type from IOPS, throughput, latency and cost needs.
- Identify when instance store, EFS, FSx for Windows or FSx for Lustre fits.
- Know the limits of EBS attached to a single AZ and instance performance caps.
- Choose EFS throughput mode for spiky workloads (Elastic).
- Recognize storage that can scale to meet future needs.

## Summary

- gp3 is the default SSD, io2 serves sustained high IOPS, st1 and sc1 serve sequential and cold data.
- Instance store is fast but ephemeral.
- EFS is a shared elastic NFS system. FSx covers Windows, Lustre, ONTAP and OpenZFS needs.
- Instance limits cap EBS performance.
- EBS is per AZ. Use EFS or FSx for multi-AZ shared access.
- Match storage to the access pattern, then measure.
