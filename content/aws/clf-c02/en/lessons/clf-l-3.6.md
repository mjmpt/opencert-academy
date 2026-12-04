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

## Scenario

A law firm is closing its server room. It stores scanned contracts that lawyers open often in the first month, rarely after that, and almost never after a year, but the firm must keep them for ten years. Its document management app will run on EC2 and needs a fast disk for its database. Windows users want a shared drive with the same folder permissions they have today. Two branch offices with slow links want local access to recent files. The IT lead gets a ticket: "One storage service per need, a cost plan for the contracts, and a backup plan that covers all of it."

## What you need to know

### Three kinds of storage

| Kind | How data is stored | AWS services | Access |
|---|---|---|---|
| **Object** | Whole objects with metadata in a flat bucket | **Amazon S3** | HTTP API, from anywhere with permission |
| **Block** | Fixed-size blocks on a volume, like a hard drive | **Amazon EBS**, instance store | Attached to an EC2 instance |
| **File** | Files and folders in a shared file system | **Amazon EFS**, **Amazon FSx** | Mounted by many servers over NFS or SMB |

### Amazon S3

**Amazon Simple Storage Service (Amazon S3)** stores objects in **buckets**. Each object has a key (its name), the data and metadata. S3 scales without limits you need to plan for, and it is designed for very high durability by storing data redundantly. It is used for backups, data lakes, static websites, media and application files. Access is controlled with IAM policies, bucket policies and Block Public Access settings.

### S3 storage classes

| Class | Best for | Note |
|---|---|---|
| **S3 Standard** | Frequently accessed data | No retrieval fee |
| **S3 Intelligent-Tiering** | Unknown or changing access patterns | Moves objects between access tiers automatically |
| **S3 Standard-IA** | Infrequently accessed data that must be quick to read | Lower storage price, retrieval fee |
| **S3 One Zone-IA** | Infrequent, re-creatable data | Stored in one Availability Zone only |
| **S3 Express One Zone** | Very low latency for frequently used data in one AZ | High-performance class |
| **S3 Glacier Instant Retrieval** | Archive data read about once a quarter, needed in milliseconds | Archive price, instant access |
| **S3 Glacier Flexible Retrieval** | Archives read rarely, minutes to hours acceptable | Low cost |
| **S3 Glacier Deep Archive** | Long-term retention read once or twice a year, hours acceptable | Lowest cost |

### S3 Lifecycle

**S3 Lifecycle** rules move objects to cheaper classes as they age (**transition actions**) and delete them when they are no longer needed (**expiration actions**). Rules can apply to a whole bucket, a prefix or objects with a tag. This is how the contracts plan works without anyone moving files by hand.

### Amazon EBS and instance store

**Amazon Elastic Block Store (Amazon EBS)** provides block storage volumes for EC2 instances. A volume lives in one Availability Zone and attaches to an instance in that zone. It keeps its data when the instance stops. **Snapshots** are point-in-time backups of a volume stored by AWS, which you can copy to other Regions. Volume types differ in performance and price, from general purpose SSD to provisioned IOPS SSD for demanding databases.

**Instance store** is temporary disk physically attached to the host. Its data is lost when the instance stops or terminates. Use it only for caches and scratch data.

### File storage: Amazon EFS and Amazon FSx

- **Amazon EFS** is a serverless, elastic file system for Linux workloads over NFS. Many instances across Availability Zones can mount it at once, and it grows and shrinks automatically.
- **Amazon FSx** offers fully managed file systems built on popular file systems: **FSx for Windows File Server** (SMB, Active Directory integration, Windows permissions), **FSx for Lustre** (high-performance computing), **FSx for NetApp ONTAP** and **FSx for OpenZFS**.

### Hybrid storage: AWS Storage Gateway

**AWS Storage Gateway** gives on-premises applications access to cloud storage. **Amazon S3 File Gateway** presents S3 buckets as an NFS or SMB file share in the office, with a local cache for recent files. Other gateway types serve volumes and virtual tape backups.

### Backups: AWS Backup

**AWS Backup** centralizes and automates backups across services such as EBS, EFS, FSx, RDS, DynamoDB and S3. A **backup plan** sets the schedule, retention and copy rules, and you assign resources by tag. Backup vaults hold the recovery points, and you can copy them to another Region or account.

## How it works in practice

The IT lead writes the storage plan.

```text
Need                          Service                         Setting
Scanned contracts             Amazon S3 bucket contracts-prod Lifecycle rule below
Database disk for the app     Amazon EBS gp3 volume           Encrypted, daily snapshots
Windows shared drive          FSx for Windows File Server     Joined to the firm's AD,
                                                              Multi-AZ deployment
Branch offices                Amazon S3 File Gateway          SMB share, local cache
Backups                       AWS Backup                      Plan by tag backup=daily
```

### The contracts lifecycle rule

```text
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

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

New scans start in S3 Standard while lawyers use them. After 30 days they move to Standard-IA, still readable in milliseconds. After a year they move to Glacier Deep Archive, the cheapest class, where a restore takes hours. After ten years they expire. The firm warns lawyers that contracts older than a year need a restore request.

### The backup plan

The AWS Backup plan runs daily at 01:00, keeps daily backups for 35 days and monthly backups for seven years, and copies monthly recovery points to a second Region. Every EBS volume and the FSx file system carry the tag `backup=daily`, so new resources are included automatically.

## Common pitfalls

- **Using instance store for data you need to keep.** It is lost when the instance stops.
- **Expecting an EBS volume to attach to many instances or another AZ.** Use EFS or FSx for shared files; use snapshots to move a volume.
- **Choosing EFS for Windows file shares.** EFS is NFS for Linux; Windows SMB shares use FSx for Windows File Server.
- **Archiving data people need in minutes into Deep Archive.** Restores take hours; use Glacier Instant Retrieval or Standard-IA.
- **Putting the only copy of important data in One Zone-IA.** It lives in one AZ; use it only for data you can re-create.

## Exam focus

- Tell object, block and file storage apart and map them to S3, EBS and EFS or FSx.
- Choose an S3 storage class from access frequency and retrieval time.
- Explain how S3 Lifecycle rules move and expire objects.
- Know that instance store is temporary and EBS persists independently of the instance.
- Recognize Storage Gateway for hybrid access and AWS Backup for central backup management.

## Summary

- S3 is object storage in buckets; EBS is block storage for one instance; EFS and FSx are shared file systems.
- S3 classes range from Standard for frequent access to Glacier Deep Archive for the lowest cost.
- Lifecycle rules transition and expire objects automatically by age, prefix or tag.
- FSx for Windows File Server serves SMB shares with Windows permissions; EFS serves Linux over NFS.
- Storage Gateway connects on-premises sites to cloud storage; AWS Backup centralizes backup plans.
