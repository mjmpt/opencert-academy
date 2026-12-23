---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: en
title: "Cost-optimized storage: S3 storage classes, lifecycle policies and right-sized EBS"
summary: "Estimate storage savings using the access pattern, retention requirements and the time it takes to restore a sample."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Older footage is expensive, but editors still need it
A media company keeps recent editing footage and long-term originals in one S3 bucket. Storage costs increase while most objects older than six months see little use. Editors need footage from the last two months immediately. Older projects can wait for an archive restore if that delay is documented. The same account has EBS volumes provisioned for database workloads that have changed. The team must compare total cost and test a restore before moving the archive.
:::

## Group objects by expected reads and restoration deadline

| Access pattern | S3 storage class to evaluate | Price or timing consideration |
|---|---|---|
| Frequent edits and unpredictable work on new projects | S3 Standard | Immediate access without a per-GB retrieval charge |
| Access patterns change after publication | S3 Intelligent-Tiering | Eligible objects incur monitoring and automation charges; optional archive tiers have restore delays |
| Older projects need immediate access on occasional reads | S3 Standard-IA | Per-GB retrieval and minimum storage duration or object size charges |
| A reconstructible data set has little use | S3 One Zone-IA | Lower storage cost with a single-AZ storage boundary |
| An archive object needs occasional immediate retrieval | S3 Glacier Instant Retrieval | Minimum duration, minimum billable object size and retrieval charges |
| Original footage can wait for a restore | S3 Glacier Flexible Retrieval or S3 Glacier Deep Archive | Account for restore time, retrieval options and minimum storage duration |

Ask the legal or records owner which objects must be retained and how long. Ask the editors what restoration time matters for the oldest footage. These answers define what is eligible to move, expire or restore. Determine a cost per group of objects rather than one storage price across the whole bucket. Separate stored bytes, counts, ingestion and transition requests, retrieval volume, minimum duration and any retained noncurrent versions. A small storage price per GB can still cost more overall when each object is small, accessed frequently or deleted before a minimum duration.

For example, two policies might reduce the monthly storage bill for old footage by a similar amount. If one stores it in S3 Glacier Flexible Retrieval, the restore must happen before the editor can read the original. If the editor needs to load an old file immediately several times a week, an instant-access tier may produce a better operating result. Use recorded accesses from the preceding period and include an unusually busy restoration month in the comparison. Measure time to ingest, find, restore and open the footage in an isolated rehearsal.

## Adapt a Lifecycle rule for one eligible prefix

AWS provides [Lifecycle configuration examples](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html) for transitioning objects and aborting incomplete multipart uploads. This illustrative JSON adapts the examples to a training prefix and expresses two separate actions. Use it as a review artifact. Its ages are training choices, and an existing bucket's full configuration should be reviewed before any change.

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

The transition ages are measured from object creation. At day 180, a qualifying object that entered Standard-IA on day 60 has spent roughly 120 days there. Verify permitted transitions and early-deletion charges for the selected classes, including rules that can delete the current object before the retention goal. The abort action removes incomplete upload parts after the specified age and leaves completed footage in place. Check active upload lengths before choosing seven days. The AWS documentation also specifies that the abort action cannot use a tag-based filter.

S3 applies a default minimum object size for new or modified Lifecycle transition configurations. Objects smaller than 128 KB do not transition by default. Some older configurations can have a different default, and an explicit size filter can change behavior under the documented rules. Count small objects separately in the estimate. A million tiny sidecar files can yield far less savings than the same count of large footage files. If versioning is enabled, inspect current and noncurrent data separately. Define noncurrent retention against the business policy and verify there is a recoverable version after the change.

The [AWS CLI get-bucket-lifecycle-configuration reference](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html) lists the read operation to inspect the installed settings. Use a configured sandbox profile and an existing training bucket.

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

Confirm that the target prefix excludes active footage and that data the team wants to keep is covered by its retention rules. Inspect a sample object's storage class using the training bucket after the transition is eligible. A valid configuration proves the rule exists. It does not show that an expected object has already been processed. Retain the expected day boundaries and observed changes in the ticket before comparing a later invoice.

## Right-size block and file storage from measured use

For a candidate EBS volume, collect peak and typical IOPS, throughput, latency and the volume's attached instance limits. Review whether gp3 meets the measured requirements before reducing io2 provisioned performance. A volume type change can affect latency, so confirm the workload in a test. Elastic Volumes can modify eligible volume type, capacity or performance without replacing an instance under supported conditions. It cannot shrink an EBS volume in place. For unused provisioned space, plan a migration to a smaller volume or evaluate a compatible adaptive volume type using current specifications.

Count backups separately from live storage. Standard EBS snapshots are incremental. An archived snapshot is converted to a full snapshot in the archive tier and must be restored to the standard tier before ordinary use. Compare a rarely restored long-lived snapshot with the incremental snapshots you would otherwise retain, considering the applicable minimum archive period. Use a representative restore test to measure the wait and create a disposable volume from the restored snapshot. Leave the recovery policy open until an operator can find the right snapshot and verify its data.

:::exam-lens Choose the lowest cost that meets the access requirement
Include request and retrieval charges, minimum duration and recovery deadlines. Match a Lifecycle rule to one eligible data set and verify both transitions and retained versions. Right-size live EBS performance and separately test the backup recovery path.
:::

## Measure realized savings with the access pattern

In the first review month, choose a representative cohort and record original object count, byte size, transitioned objects, retrieval requests and retrieval bytes. Keep the original and new periods comparable by normalizing against bytes retained and requests served. Check the bill for transition and retrieval charges before treating a lower storage rate as the final result.

When records are versioned, sample old and current versions separately. A filter that matches a current key can leave earlier noncurrent versions accumulating when no noncurrent action applies. Retain the dates at which the versions became noncurrent so reviewers can predict eligibility. Agree with the data owner on an allowed lifetime before changing expiration. If retrieval tests miss the deadline, leave the time-sensitive cohort in a suitable tier and rerun the model for the remaining objects.
