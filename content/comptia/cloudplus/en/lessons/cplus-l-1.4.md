---
id: cplus-l-1.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.4]
lang: en
title: "Object, block and file storage with the tier and disk that fit"
summary: "Compares object, block and file storage, maps hot to archive tiers onto real classes with their minimum durations, and shows how IOPS and throughput decide between SSD and HDD."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Storage classes for Amazon S3 (AWS)"
    checked: 2027-01-02
    expect:
      - "s3 standard-ia and s3 one zone-ia"
      - "minimum storage duration"
      - "amazon s3 charges a retrieval fee for these objects"
  - url: https://learn.microsoft.com/en-us/azure/storage/common/storage-introduction
    title: "Introduction to Azure Storage (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "block-level storage volumes for azure vms"
      - "object store for text and binary data"
      - "managed file shares for cloud or on-premises deployments"
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Google Cloud)"
    checked: 2027-01-02
    expect:
      - "minimum storage duration"
      - "99.999999999% annual durability"
      - "low-cost, highly durable storage service"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes (AWS)"
    checked: 2027-01-02
    expect:
      - "deliver a consistent baseline throughput performance of 125 mib/s"
      - "maximum of 2,000 mib/s"
      - "can provision additional iops"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes (AWS)"
    checked: 2027-01-02
    expect:
      - "volume throughput up to 4,000 mib/s"
      - "provisioned iops up to 256,000"
      - "nitro-based instances"
  - url: https://aws.amazon.com/s3/pricing/
    title: "Amazon S3 pricing and minimum storage durations (AWS)"
    checked: 2027-01-02
    expect:
      - "S3 Glacier Deep Archive"
      - "180 days"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types (AWS)"
    checked: 2027-01-02
    expect:
      - "99.99999999% (10 nines)"
      - "99.9999% (6 nines)"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS)"
    checked: 2027-01-02
    expect:
      - "synchronously replicates your data across two availability zones"
      - "two availability zones in the same aws region"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Alderbridge University imaging archive

Alderbridge University's research lab keeps 40 TB of microscope images on block volumes attached to two analysis servers. Each experiment's images are read heavily for six weeks and then almost never again, yet every terabyte stays on the same general purpose SSD. The grant review asks why the storage bill grew while the data volume barely changed. The lab manager has one week to propose a tiering plan that keeps recent images fast and moves the rest somewhere cheaper without breaking a lookup tool that expects millisecond access.

:::

## Three storage types and what each one exposes

Object storage keeps whole objects under a key, served by an HTTP API. Azure Blob Storage is described as an object store for text and binary data, and Amazon S3 and Google Cloud Storage follow the same model. You write, read, copy, and delete an object; you do not mount it. Metadata travels with the object, which makes object storage a good fit for images, backups, logs, and static assets.

Block storage exposes a volume that behaves like a disk. Azure managed disks are block-level storage volumes for Azure VMs, and Amazon EBS provides the same thing for EC2. You attach the volume to an instance, put a file system on it, and the operating system sees a device. Latency is low and the size is fixed, which is what a database wants.

File storage exposes a shared directory over a network protocol. Azure Files offers managed shares for cloud and on-premises deployments, reachable over SMB, NFS, or a REST API, and mountable from Windows, Linux, and macOS. This is the type that lets a legacy application keep calling the same file APIs after a move to the cloud.

| Type | Unit you work with | Protocol | Typical workload | Azure example |
|---|---|---|---|---|
| Object | Whole object under a key | HTTP REST | Images, backups, logs, static sites | Blob Storage |
| Block | Volume formatted as a disk | Attached device | Databases, boot volumes, analysis servers | Managed Disks |
| File | Shared directory | SMB, NFS | Legacy apps, shared configuration, home drives | Azure Files |

## Tiers follow access patterns, and minimum durations

Cloud storage prices access, not only capacity. A hot tier charges more per gigabyte and little or nothing to read. A cold tier charges less per gigabyte and adds a retrieval fee and a minimum storage duration. The duration is the trap: you are charged for the minimum period even if you delete or move the object sooner.

Amazon S3 sets the pattern. Standard is the default class for new objects. The Standard-IA and One Zone-IA classes are meant for long-lived data that is read rarely; objects in them are still available for millisecond access, and S3 bills a retrieval charge on those objects. Both classes have a 30-day minimum storage duration, and objects smaller than 128 KB are billed as 128 KB. The archive side adds three classes: Glacier Instant Retrieval for millisecond access, Glacier Flexible Retrieval for archives where parts might be needed in minutes, and S3 Glacier Deep Archive for data that is almost never read.

Google Cloud Storage uses the same shape with different names and durations. Standard is for hot data, Nearline for data read less than once a month, Coldline and Archive for colder data. The table on the storage classes page lists minimum durations of 30 days for Nearline, 90 days for Coldline, and 365 days for Archive, each with retrieval fees. All classes share the same high durability figure, 99.999999999% annual durability, so the difference between tiers is availability and retrieval, not data loss risk.

| Practical tier | Amazon S3 class | Google Cloud class | Minimum duration | Retrieval |
|---|---|---|---|---|
| Hot | S3 Standard | Standard | None | No fee |
| Warm | S3 Standard-IA | Nearline | 30 days | Fee |
| Cold | Glacier Instant Retrieval | Coldline | 90 days | Fee |
| Archive | S3 Glacier Deep Archive | Archive | 180 days for Deep Archive, 365 days for Google Archive | Fee; S3 needs a restore first |

Whatever the provider calls the tier, read three columns before you move data: the per-gigabyte rate, the retrieval charge, and the minimum duration.

## SSD for small random reads, HDD for streaming

Disk type is a performance decision before it is a cost decision. AWS says SSD volumes suit transactional workloads with frequent small reads and writes, where IOPS is the measure that matters. HDD volumes suit large streaming workloads, where throughput is the measure that matters.

General purpose SSD gp3 provides a baseline of 3,000 IOPS and 125 MiB/s, with provisioned performance that can be scaled separately from volume size. Current AWS documentation lists ceilings of 80,000 IOPS and 2,000 MiB/s per volume, subject to the volume's IOPS-to-throughput ratio and the attached instance's limits. Provisioned IOPS SSD io2 is for workloads that need more consistent, low-latency I/O. AWS lists up to 256,000 IOPS and 4,000 MiB/s for io2 Block Express on eligible Nitro-based instances. The instance can impose a lower effective limit. The older 64,000 IOPS and 1,000 MiB/s figures do not describe the current maximum for eligible io2 Block Express volumes. Check the current volume and instance tables before sizing.

The pattern is easy to remember once you see it: HDDs are measured with a 1 MiB I/O size because they are built to move large blocks sequentially, and SSDs are measured with 16 KiB I/O because they are built for many small random operations.

## Sizing IOPS, throughput and volume cost together

IOPS and throughput are linked by I/O size. Multiply one by the other and you get the ceiling:

```text
gp3 at 16,000 IOPS, 16 KiB per I/O
throughput = 16,000 x 16 KiB = 256,000 KiB/s
           = 256,000 / 1,024 = 250 MiB/s   (the gp3 cap)

st1 at 500 IOPS, 1 MiB per I/O
throughput = 500 x 1 MiB = 500 MiB/s       (the st1 cap)
```

The same calculation helps separate a workload's request pattern from the provider's limit. At 16,000 IOPS with 16 KiB per I/O, the arithmetic yields 250 MiB/s. That result is below gp3's current 2,000 MiB/s per-volume ceiling. A 300 MiB/s requirement therefore is not ruled out by the gp3 volume ceiling alone. Check the provisioned IOPS-to-throughput ratio and the attached instance's EBS bandwidth before selecting a volume. Raising IOPS does not help if an instance-level throughput cap is already binding.

The same arithmetic applies to objects. A lab that uploads 100,000 small thumbnail files of about 60 KB each stores roughly 5.7 GiB of data, but on an infrequent access class every object is billed at the 128 KB minimum:

```text
stored  = 100,000 x 60 KB  = 6,000,000 KB  = 5.7 GiB
billed  = 100,000 x 128 KB = 12,800,000 KB = 12.2 GiB
```

Billing more than doubles for the same bytes, and that is before the retrieval fee. Small objects belong in a standard class, or aggregated into larger objects before they are tiered down. AWS makes this explicit for S3 Intelligent-Tiering: objects under 128 KB are not monitored and stay in the frequent access tier.

## Durability, redundancy and the zone question

Durability and availability are different promises. Durability is the chance the bytes still exist; availability is the chance you can reach them now. AWS states that all of its S3 storage classes offer high durability, and then separates them on resilience: Standard-IA keeps data across several availability zones, while One Zone-IA keeps it in a single zone and does not survive the loss of that zone. It is as durable as Standard-IA on paper and less available in practice, which is why AWS recommends it for reproducible data and replicas.

Azure Storage takes a different route. The platform stores multiple copies of your data, and you can choose to replicate it across datacenters or geographic regions. The redundancy option belongs to the storage account, so a design that needs regional copies has to plan the account layout early.

EBS documents separate durability targets for single-AZ and Multi-AZ volumes. Single-AZ io2 volumes are designed for 99.999% durability; other single-AZ volume types are designed for 99.8% to 99.9%. Multi-AZ gp3 volumes are designed for 99.9999%, and Multi-AZ io2 volumes for 99.99999999%. Multi-AZ is an explicit volume configuration that synchronously replicates to a standby in a second Availability Zone. It is not a property of every gp3 or io2 volume. Check the volume type and configuration before using these figures. Snapshots and object replication remain separate options for recovery across Regions.

## Moving data between tiers without breaking lookups

Three mechanisms move objects down a tier. Lifecycle rules transition objects on a schedule you write. S3 Intelligent-Tiering watches access and moves objects after 30 days without a read to the infrequent tier, after 90 days to archive instant access, and after 180 days to the optional archive tiers. Google Cloud's Autoclass does the equivalent job on a bucket. In all three cases the move is automatic, and the lookup tool sees the same object key.

What changes is latency and cost. A transition into Glacier Flexible Retrieval or Deep Archive makes the object unavailable until it is restored, and the restore takes minutes to hours. Instant Retrieval classes keep millisecond access, which is what the lab's lookup tool needs. So the tiering plan for Alderbridge writes itself: images younger than six weeks stay on performance storage or a standard object class, images older than that move to an instant retrieval cold class, and the project metadata that is read daily stays hot. The retrieval fee is paid only on the rare occasion an old experiment is reopened, and the lookup tool never sees an error.

:::warning The tier you cannot read back

A team sets a lifecycle rule that moves everything older than 30 days into a deep archive class to cut cost, and discovers at the next audit that the compliance tool expects to read those files on demand. Restoring a whole prefix takes hours and incurs retrieval charges that exceed the saving. Before writing a lifecycle rule, list the consumers of the data and their latency requirement. If any consumer needs immediate access, the rule should stop at an instant retrieval class.

:::

:::exam-lens Matching the type, then the tier, then the disk

Objective 1.4 covers three separate decisions, and one scenario often mixes them. First pick the type from how the data is accessed: whole objects over HTTP, a mounted volume, or a shared directory. Then pick the tier from read frequency plus the minimum duration and retrieval fee. Then pick the disk from the dominant metric: IOPS for small random transactional I/O, throughput for large streaming I/O. The common wrong turn is choosing a cold tier for data that must stay readable in milliseconds, or assuming a cheaper tier has weaker durability when the class page says durability is the same and availability is what dropped.

:::
