---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: en
title: "Storage on AWS: S3 storage classes, EBS, EFS, FSx and backups"
summary: "Object, block and file storage, how S3 storage classes and lifecycle rules trade cost for access speed, and the hybrid storage and backup options."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Law Firm Storage Exit & 10-Year Retention Plan
A law firm closing its server room needs four storage patterns plus centralized backups: (1) scanned legal contracts opened frequently for 30 days, rarely in months 2 to 12, and archived for 10 years, (2) persistent low-latency disk storage for an EC2 document database, (3) shared Windows drives preserving Active Directory SMB permissions, and (4) local branch caching over slow WAN lines. Mapping object, block, file, hybrid, and backup services keeps storage durable and economical.
:::

## Object, Block, and File storage on AWS

| Storage category | AWS Service | Protocol / attachment | Persistence & Multi-AZ scope | Law-firm fit |
|---|---|---|---|---|
| **Object** | **Amazon S3** | HTTPS API (flat buckets + object keys) | Ultra-high durability across multiple AZs (except One Zone classes) | Scanned contracts, backups, data lakes, static sites |
| **Block (Persistent)** | **Amazon EBS** | A single-AZ volume attaches to EC2 in that AZ | Persists across EC2 stop/start. Point-in-time snapshots can be copied to another Region. | EC2 document database disk (`gp3` SSD) |
| **Block (Ephemeral)** | **EC2 Instance Store** | Physically attached host NVMe/SSD | **Temporary**: data lost on stop/terminate | Scratch space and disposable caches only |
| **File (Linux NFS)** | **Amazon EFS** | Serverless elastic **NFS** file system | Mounted simultaneously by many Linux instances across multiple AZs | Shared Linux web/app content |
| **File (Windows / Specialized)** | **Amazon FSx** | **FSx for Windows File Server (SMB + AD)**, FSx for Lustre (HPC), NetApp ONTAP, OpenZFS | Managed Multi-AZ file systems | Windows shared drives preserving native AD NTFS permissions |
| **Hybrid Cache** | **AWS Storage Gateway** | **Amazon S3 File Gateway** exposes S3 buckets as local SMB/NFS shares with hot-file cache | Bridges on-premises offices to S3 | Branch offices over slow links |
| **Central Backup** | **AWS Backup** | Unified tag-driven **backup plans** & vaults across EBS, EFS, FSx, RDS, DynamoDB, S3 | Automated cross-Region / cross-account recovery points | Daily backup policy on `backup=daily` tag |

When evaluating failover, distinguish single-AZ EBS from [EBS Multi-AZ volumes](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html). Supported `gp3` and `io2` Multi-AZ volumes replicate synchronously to a standby in a second Availability Zone in the same Region. The standby cannot serve reads or writes until failover. For an application that needs many Linux clients across zones to use the same files at the same time, evaluate Regional Amazon EFS as a shared file system.

## Choosing the right Amazon S3 Storage Class

| S3 Storage Class | Access pattern | Retrieval speed | Key exam distinction |
|---|---|---|---|
| **S3 Standard** | Frequently accessed active data | Milliseconds (no retrieval fee) | Default for hot scans (days 0 to 30) |
| **S3 Intelligent-Tiering** | **Unknown or changing** access patterns | Milliseconds (auto-moves tiers) | Small monitoring fee; zero retrieval fee; optimizes cost automatically |
| **S3 Standard-IA** | Infrequent access, immediate need | Milliseconds (per-GB retrieval fee) | Multi-AZ infrequent data (days 30 to 365) |
| **S3 One Zone-IA** | Infrequent, **re-creatable** data | Milliseconds | Stored in **one AZ only** (lower cost, lost if AZ fails) |
| **S3 Express One Zone** | Ultra-low-latency hot data in one AZ | Single-digit milliseconds | Highest-performance S3 class |
| **S3 Glacier Instant Retrieval** | Archive read ~once/quarter, **instant** need | Milliseconds | Archive storage cost with immediate retrieval |
| **S3 Glacier Flexible Retrieval** | Rarely read archives | **Minutes to hours** | Balanced low-cost archive |
| **S3 Glacier Deep Archive** | Long-term 7 to 10 year compliance | **Hours** (typically 12 hours standard) | **Lowest-cost S3 storage class** |

## Automating contract aging with S3 Lifecycle rules

**S3 Lifecycle** rules execute **transition actions** (move to cheaper storage classes) and **expiration actions** (delete after legal retention ends) automatically by prefix or object tag:

```json
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```bash
aws s3api put-bucket-lifecycle-configuration \
  --bucket contracts-prod \
  --lifecycle-configuration file://lifecycle.json
```

:::predict Predict before checking: a team needs a shared file system mounted simultaneously by 15 **Windows** EC2 instances using **SMB** and **Active Directory permissions**, AND needs an S3 storage class for data with **completely unpredictable** access patterns. Name both exact AWS services.
**1. Amazon FSx for Windows File Server** (managed SMB file shares with native Active Directory integration; **Amazon EFS** is Linux NFS only). **2. Amazon S3 Intelligent-Tiering** (automatically shifts objects across access tiers as access patterns change).
:::

:::warning Common AWS storage exam traps
- **Storing persistent data on EC2 Instance Store**: Instance Store is ephemeral and disappears when an instance stops or terminates; use **Amazon EBS** for persistent block disks.
- **Choosing EFS for Windows SMB shares**: EFS speaks NFS for Linux; use **Amazon FSx for Windows File Server** for Windows SMB/AD shares.
- **Putting irreplaceable data in S3 One Zone-IA**: One Zone-IA resides in a single Availability Zone; use it only for easily re-creatable data (like thumbnails).
- **Expecting millisecond reads from Glacier Deep Archive**: Deep Archive takes hours to restore; pick **S3 Glacier Instant Retrieval** when archived objects must be read immediately.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.6) checkpoints
- Distinguish S3 object storage, EBS persistent block storage, EC2 Instance Store temporary storage, and shared file systems such as Amazon EFS and Amazon FSx for Windows File Server.
- Master **S3 Storage Classes**: **Intelligent-Tiering** (unknown/changing access), **One Zone-IA** (re-creatable), **Glacier Instant** (ms archive), **Glacier Flexible** (min to hrs), **Glacier Deep Archive** (lowest cost, hours).
- Know **S3 Lifecycle** (transitions + expiration), **AWS Storage Gateway / S3 File Gateway** (hybrid on-prem cache to S3), and **AWS Backup** (centralized cross-service backup plans).
:::
