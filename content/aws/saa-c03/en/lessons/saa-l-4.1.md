---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: en
title: "Cost-optimized storage: S3 storage classes, lifecycle policies and right-sized EBS"
summary: "How to cut storage costs on AWS by matching S3 storage classes to access patterns, automating transitions with lifecycle rules, choosing EBS volume types, and controlling backup and snapshot growth."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-11-24
    expect: ["intelligent-tiering", "glacier"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (Amazon S3)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-11-24
    expect: ["gp3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A media company's AWS bill shows that storage now costs more than compute. It keeps 900 TB of video in S3 Standard, although analytics show that 80 percent of objects have not been read for more than six months. Every EC2 instance uses io1 volumes "because they are fast", most at under 10 percent of their provisioned IOPS, and nightly EBS snapshots have been kept forever. The finance director asks the architect for a plan to cut storage spending without losing data or breaking the editing workflow.

## What you need to know

### S3 storage classes

Amazon S3 offers storage classes with different prices for storage, retrieval and minimum duration. Choosing the right class for each access pattern is the biggest storage saving.

| Class | Typical access | Notes |
|---|---|---|
| S3 Standard | Frequent | Low latency, no retrieval fee |
| S3 Intelligent-Tiering | Unknown or changing | Moves objects between access tiers automatically for a small monitoring fee; no retrieval fees |
| S3 Standard-IA | Infrequent, but fast when needed | Lower storage price, retrieval fee, minimum storage duration and object size charges |
| S3 One Zone-IA | Infrequent, re-creatable data | Stored in one Availability Zone; lower cost, less resilience |
| S3 Glacier Instant Retrieval | Rare, but needs milliseconds access | Archive pricing with instant reads |
| S3 Glacier Flexible Retrieval | Archive; minutes to hours | Lower storage cost; retrieval options with different speeds |
| S3 Glacier Deep Archive | Long-term archive; hours | Lowest storage cost |
| S3 Express One Zone | Very low latency, single AZ | Performance class, not a cost-saving class |

Infrequent-access and archive classes charge for retrieval and have **minimum storage durations**. Moving small or short-lived objects to them can cost more than leaving them in Standard. Intelligent-Tiering suits data whose access pattern you cannot predict.

### Lifecycle policies

**S3 Lifecycle** rules apply actions to objects automatically by age, prefix or tag:

- **Transition actions** move objects to a cheaper class after a number of days.
- **Expiration actions** delete objects, old versions or incomplete multipart uploads.

With **versioning** on, old versions keep accumulating cost; add rules to expire **noncurrent versions** after a set time. Also delete **incomplete multipart uploads**, which are invisible in normal listings but still billed. **S3 Storage Lens** and **Storage Class Analysis** show access patterns and help decide when to transition.

### Block storage: EBS volume types

| Type | Use | Cost notes |
|---|---|---|
| gp3 (General Purpose SSD) | Most workloads | Baseline performance included; IOPS and throughput can be raised independently of size |
| gp2 | Older general purpose | Performance tied to size; gp3 is usually cheaper |
| io2 / io1 (Provisioned IOPS SSD) | Databases needing high, consistent IOPS | You pay for provisioned IOPS whether used or not |
| st1 (Throughput Optimized HDD) | Big sequential workloads such as logs | Low cost per GB |
| sc1 (Cold HDD) | Rarely accessed data | Lowest EBS cost |

Right-sizing means choosing the type and size that meet measured needs. CloudWatch metrics such as `VolumeReadOps`, `VolumeWriteOps` and throughput show real use. Moving from io1 to gp3 where IOPS needs are moderate often cuts cost sharply. **Elastic Volumes** let you change type and size without detaching.

### File storage

**Amazon EFS** offers Standard and Infrequent Access (and Archive) storage classes with lifecycle management that moves files not accessed for a set period. **Amazon FSx** offers managed file systems (Windows File Server, Lustre, NetApp ONTAP, OpenZFS) with their own cost options such as data deduplication and capacity pools.

### Backup and snapshot costs

EBS snapshots are incremental, but keeping every daily snapshot forever adds up. Use **Amazon Data Lifecycle Manager** or **AWS Backup** plans to set retention, and move long-term snapshots to the **EBS Snapshots Archive** tier where restore time allows. Delete snapshots of deleted volumes and AMIs you no longer use.

## How it works in practice

The media company's plan:

```text
1. Analyze: enable S3 Storage Class Analysis and Storage Lens on the video buckets
   -> 80% of objects not read in 180 days; editing works on the newest 60 days
2. Lifecycle rule on prefix raw/:
   - Day 60: transition to S3 Standard-IA
   - Day 180: transition to S3 Glacier Flexible Retrieval
   - Noncurrent versions: expire after 30 days
   - Incomplete multipart uploads: abort after 7 days
3. Unknown-pattern buckets (marketing assets): S3 Intelligent-Tiering
4. EBS: review CloudWatch IOPS; convert io1 volumes under 3,000 IOPS to gp3
5. Snapshots: AWS Backup plan with 35-day daily retention, monthly copies archived
6. Measure: compare Cost Explorer storage spend after one and three months
```

A lifecycle configuration fragment:

```text
{
  "Rules": [{
    "ID": "raw-video-tiering",
    "Filter": { "Prefix": "raw/" },
    "Status": "Enabled",
    "Transitions": [
      { "Days": 60,  "StorageClass": "STANDARD_IA" },
      { "Days": 180, "StorageClass": "GLACIER" }
    ],
    "NoncurrentVersionExpiration": { "NoncurrentDays": 30 },
    "AbortIncompleteMultipartUpload": { "DaysAfterInitiation": 7 }
  }]
}
```

Changing a volume type with the AWS CLI:

```text
aws ec2 modify-volume --volume-id vol-0abc123 --volume-type gp3 --iops 3000 --throughput 125
```

Before archiving, confirm with the editors how quickly they need old footage back. Glacier Flexible Retrieval restores take minutes to hours; if editors need instant access occasionally, Glacier Instant Retrieval is the better fit despite a higher storage price.

### Thinking in total cost

The cheapest storage class is not always the cheapest choice. Add storage price, retrieval charges, request costs, minimum durations and early deletion fees, and compare with the expected access pattern. A rarely used class that is read heavily during a yearly audit can cost more than Standard-IA. Model a few scenarios in the AWS Pricing Calculator before changing large datasets.

## Common pitfalls

- **Transitioning small objects to IA or Glacier classes.** Minimum object size and per-object charges can outweigh savings.
- **Forgetting noncurrent versions** in versioned buckets; they silently grow the bill.
- **Ignoring incomplete multipart uploads.**
- **Paying for provisioned IOPS that are not used.** Measure, then right-size to gp3.
- **Keeping snapshots forever** without a retention policy.
- **Archiving data that is needed quickly**, then paying for expedited retrievals.

## Exam focus

- Choose the S3 storage class for an access pattern and durability need.
- Design lifecycle rules for transitions, expiration, noncurrent versions and multipart uploads.
- Select EBS volume types and right-size them with metrics.
- Control backup and snapshot costs with retention policies and archive tiers.

## Summary

- Match S3 classes to access patterns; use Intelligent-Tiering when unsure.
- Lifecycle rules automate transitions and deletions, including old versions.
- gp3 is the cost-effective default EBS type; pay for provisioned IOPS only when needed.
- Set retention for snapshots and backups and archive long-term copies.
- Compare total cost, including retrieval and minimum duration charges.
