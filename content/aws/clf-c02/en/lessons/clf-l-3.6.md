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
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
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

**S3 Lifecycle** rules change storage classes or make objects eligible for expiration based on the configured filter and object age. This training example sets transition timing for the `scans/` prefix. Agree the retention start event and release requirements with the records owner before adding expiration. For required deletion protection, evaluate version-level retention or a legal hold with [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html).

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

## Read storage controls without changing the bucket

The legal-records ticket needs evidence that versioning and lifecycle rules are configured, but a review should begin with read-only requests. The following two-step local exercise uses AWS CLI v2 commands that retrieve state. The bucket name and output are simulated training fixtures, not a real customer bucket. The first read asks whether versioning is enabled. The second reads only the lifecycle rule ID, state, prefix, and transition details so the team can compare the configured rule with the retention ticket.

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "Inspect versioning and lifecycle evidence",
  "prompt": "Check the training archive bucket's versioning state, then inspect its lifecycle transition. Do not write, delete, or change bucket configuration.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell read-only storage check",
  "envBadge": "Simulated local fixture",
  "welcome": "Training archive fixture. Bucket: oca-training-archive-example. This simulation sends no AWS request and changes no bucket state.",
  "helpText": "Milestone 1 reads versioning. Milestone 2 reads lifecycle rules. A transition rule is not proof of a successful backup or restore.",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "Milestone 1: retrieve the versioning Status for the exact training bucket.",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "Versioning is enabled in the simulated response. That can preserve older object versions after an overwrite, but it does not prove that a restore was tested or that a separate backup exists.",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "This ticket asks for read-only evidence. Do not change the bucket's versioning configuration."
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "Keep the exact training bucket, status projection, and Region from the hint."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Versioning is the active first milestone. Read its status before inspecting the lifecycle rule."
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "Milestone 2: after checking versioning, list the configured lifecycle rule ID, state, prefix, and transition for the same bucket.",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "The simulated rule applies to the logs/ prefix and transitions matching objects after 90 days. Confirm that the prefix and timing match the approved retention policy before making any change.",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "The versioning read is already complete. Continue with the lifecycle read for the same training bucket."
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "This exercise is an inspection, not a configuration change. Use the get operation to read the current rule."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Keep the exact bucket, prefix projection, and output format so the rule can be checked against the ticket."
        }
      ]
    }
  ]
}
```

An enabled transition to `GLACIER` is not the same as a completed backup job. Lifecycle manages object storage-class transitions and expiration actions. AWS Backup manages backup plans and recovery points for supported resources. Versioning can retain prior object versions when a key is overwritten, but administrators must still understand version retention, permissions, and lifecycle actions. A restore exercise should select an approved recovery point, restore into an isolated location, verify the expected object and access controls, and record how long that took. The exercise should not overwrite the live contract bucket as a test.

For the firm, map the original legal requirement to a class and retrieval expectation before optimizing price. Frequently opened scans may start in S3 Standard. If access becomes uncertain, S3 Intelligent-Tiering can be considered, with its own monitoring and archive-tier choices. A document required within seconds should not be placed in a class whose restore takes minutes or hours. A lower storage rate can still be the wrong answer when a legal request has a short retrieval deadline. One Zone-IA is suitable only when the data is recreatable and the single-AZ risk is acceptable, not for the only retained copy of a signed contract.

The lifecycle example also needs a policy check. The fixture transitions objects under `logs/` after 90 days; it does not express a ten-year contract retention rule. A production transition rule should target the correct prefix or tags and use the exact approved timeline. Before enabling expiration, confirm legal holds and retention requirements with the records owner. In a versioned bucket, review how current-version expiration and noncurrent-version retention interact so an older version does not remain indefinitely or disappear earlier than intended. Document who approved the rule, when a transition should occur, and how the team will verify a restored sample after the change.

Finally, match the storage interface to how clients use data. EBS is block storage attached to compute for a database volume; it is not a shared Windows drive. EFS supplies shared NFS for Linux clients. FSx for Windows File Server provides SMB and Active Directory integration where Windows ACLs and familiar file shares matter. S3 is an object API, not a mounted POSIX disk by default. Storage Gateway can cache S3-backed files for a branch office, but the team must test WAN interruption behavior and cache capacity. AWS Backup centralizes supported backup plans, yet service support, retention, vault controls, and restore permissions still need review.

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
