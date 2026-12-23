---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: en
title: "High-performing block and file storage: EBS, instance store, EFS and FSx"
summary: "Separate IOPS, throughput, latency, sharing and failure requirements before choosing block or file storage."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The team has four distinct storage requests
An analytics company runs a PostgreSQL database on EC2. Its small random writes require stable latency during peak demand. Batch workers need throughput for large sequential files. Linux application servers in several AZs need to mount one report directory concurrently. A Windows team needs SMB access controlled by Active Directory. The purchasing request calls all four workloads fast storage. The change ticket needs a separate performance and access target for each.
:::

## Define the unit of performance and the sharing model

IOPS counts operations per second. Throughput measures bytes per second. Latency measures how long an operation takes. If an application issues 18,000 operations per second with an average size of 16 KiB, the bandwidth is about 281 MiB/s under that simplified workload. Check both numbers because hitting one limit can result in fewer completed operations than the application expects. At a different request size, the same number of operations can move more or less data. Measure the read and write mix, queue depth and percentile latency.

A block device presents a volume to an operating system. A file service exposes a shared set of paths through a protocol such as NFS or SMB. Decide whether processes on different machines need concurrent read and write access to one directory. Attaching a block volume is a different operation and does not create shared file semantics. Even a clustered system that supports a shared block device needs coordination appropriate for its file system and workload.

| Workload | Candidate | What the team should test |
|---|---|---|
| EC2 boot disk or general block workload | EBS gp3 | Volume and instance IOPS and throughput limits |
| Sustained transaction I/O with a tight latency target | EBS io2 Block Express on a compatible instance | Write latency and throughput at the tested queue depth |
| Large sequential files on EBS | EBS st1 if the throughput profile fits | Performance across the whole run, including burst balance |
| Temporary scratch data that can be regenerated | EC2 instance store | Rebuild time and behavior when a worker disappears |
| Concurrent access to a Linux report directory across AZs | Regional Amazon EFS | NFS mounting, operation latency and throughput mode |
| Windows users sharing files with directory identities | Amazon FSx for Windows File Server | SMB path, Active Directory permissions and required availability |
| Distributed compute files with a Lustre interface and S3 integration | Amazon FSx for Lustre | Throughput during parallel processing and how output is persisted |

## Compare EBS configurations with the real instance limits

The [EBS gp3 reference](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html) lists 3,000 baseline IOPS and 125 MiB/s baseline throughput. The current AWS Region maxima can reach 80,000 IOPS and 2,000 MiB/s with sufficient volume size and the required provisioning ratios. AWS Outposts has separate limits. Raising provisioned performance is separate from enlarging the logical disk, subject to those limits. For example, at 500 IOPS per GiB, the full 80,000 IOPS ceiling requires at least 160 GiB of capacity. The rule helps the team spot when a very small test volume cannot reach the requested value.

AWS documents that all io2 volumes, including earlier volumes, use the Block Express architecture. On compatible Nitro-based instances, io2 can support up to 256,000 IOPS and 4,000 MiB/s under the documented conditions. The [EBS volume type table](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html) also distinguishes older gp2 and io1 limits. Use instance bandwidth and IOPS ceilings in the design. Adding more provisioned volume performance cannot make a smaller instance deliver beyond its EBS limits. Test the database and any adjacent volumes together if they share the instance's EBS bandwidth.

A single-AZ volume stores its data redundantly within its AZ. Where supported, gp3 and io2 Multi-AZ volumes synchronously replicate to a separate standby AZ. The standby replica cannot be used for reads or writes until failover. Provision and rehearse the application and instance recovery path in the standby AZ. Measure write latency from the cross-AZ copy path, and use snapshots or other recovery points for logical data loss. An active and standby volume pair serves a different purpose from an EFS file system accessed concurrently by EC2 clients in both AZs.

## Inspect the EBS configuration used in the test

The [AWS CLI describe-volumes examples](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples) include selecting volumes and projecting output fields. This read-only version uses the volume ID directly to inspect the provisioned IOPS, throughput and attachment zone. Replace the illustrative volume ID and Region with a sandbox resource.

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

This simulated gp3 configuration illustrates an intentionally under-provisioned setup for the stated I/O rate. If the application needs 18,000 IOPS and about 281 MiB/s, the observed workload exceeds both provisioned settings below.

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

Before paying for io2, compare a properly sized gp3 configuration with io2 using the same representative test. Check whether each meets the latency requirement as well as the operation rate. Run the test against a disposable training volume with the relevant read and write mix. Store the observed percentile latency, operation count, bandwidth and the EC2 instance type with the result. Add a check with the other attached volumes active so the team can see contention at the instance level.

For a batch process that streams large blocks, record throughput over the entire input instead of the strongest minute. Compare the sustained rate with the time needed to finish processing. Suppose the team reads 1,024 GiB and puts one hour aside for that transfer. The disk path needs an average of around 291 MiB/s just to read the input. If reading and writing share the same path, add the amount written and leave time for application work. Compare the result after warming the file cache and with data large enough to expose slower storage behavior. The two results answer different questions about the workload.

## Verify the file path and failure behavior

For the Linux report directory, place a Regional Amazon EFS mount target in each AZ with clients. Choose Elastic throughput when the activity varies and the team wants throughput to follow demand, or assess provisioned or bursting throughput when the usage pattern fits their operating model. Mount the directory from two different subnets and check whether both can read and write an expected report. Verify ownership and permissions using the application identity. If the report clients are Windows and authentication relies on Active Directory, test the intended SMB access with FSx for Windows File Server.

Record the time to open a report and the time to read its contents. A large file transfer measures throughput, while listing and opening many small reports also exercises metadata operations.

Instance store is a temporary block device attached to the host. A scratch workspace can use it when the application can reconstruct its outputs from durable input. A scheduled copy at the end of a run is insufficient if the worker can disappear before that point and the business needs the intermediate state. Use an application-level checkpoint in durable storage and rehearse the restart. For a distributed job that needs a shared high-throughput parallel file system and associated S3 data, evaluate FSx for Lustre with the expected number of clients and test how to save the resulting data.

:::exam-lens Match I/O and access requirements to the storage type
Check IOPS, throughput and latency independently on the volume and the instance. Use block storage for a block device and EFS or a suitable FSx service when the clients need concurrent access to shared files. Verify AZ resilience separately from concurrent access and point-in-time recovery.
:::
