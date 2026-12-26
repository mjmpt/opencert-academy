---
id: awsscs-l-031
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.2
lang: en
title: Apply encryption at rest across AWS storage services
summary: Select storage encryption controls for new data, existing data, snapshots,
  and recovery paths.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/bucket-encryption.html
  title: Setting default server-side encryption behavior for Amazon S3 buckets
  checked: '2026-12-13'
  expect:
  - Amazon S3 encrypts an object before saving it to disk
  - Amazon S3 will enable encryption by default
- url: https://docs.aws.amazon.com/ebs/latest/userguide/encryption-by-default.html
  title: Enable Amazon EBS encryption by default
  checked: '2026-12-13'
  expect:
  - Encryption by default has no effect on existing EBS volumes or snapshots
  - Region-specific setting
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
  title: Encrypting Amazon RDS resources
  checked: '2026-12-13'
  expect:
  - Data that is encrypted at rest includes the underlying storage
  - Amazon RDS uses an AWS Key Management Service key
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A healthcare analytics team is closing an audit finding about unencrypted object uploads, database snapshots, and block volumes. The auditor also asks whether enabling a default changes existing data. The platform owner needs a service-by-service rollout that protects new writes and includes a migration plan for old resources.
:::

## What you need to know

### Encryption is a resource property and an access path

Encryption at rest protects stored data and the media that backs it. AWS storage services integrate with AWS Key Management Service (AWS KMS) for key creation and cryptographic operations. Encryption does not decide who may read an object or query a database. Identity permissions, resource policies, network controls, and application authorization remain necessary.

Start with the exact resource type and lifecycle. A bucket has a default for future object writes. An EBS account setting applies to new volumes and snapshot copies in a Region. RDS encryption is selected when creating an encrypted database instance. Those controls have different effects on existing resources. An audit plan should list the resource, current encryption state, intended key, owner, and conversion or replacement action.

### Amazon S3 objects

Amazon S3 applies server-side encryption to new objects by default with SSE-S3. Bucket default encryption can select SSE-S3 or AWS KMS-based choices. Use SSE-KMS when the organization needs control of the KMS key policy, grants, or key rotation. SSE-KMS introduces a dependency on permission to use the key, in addition to permission to access the object. A caller who can read an object but cannot use its KMS key may not be able to retrieve its plaintext.

A bucket default applies to new object uploads. It is not a retroactive rewrite of objects already stored. If an audit asks for all historical objects to use a chosen key, inventory and migrate those objects with an explicit operation. Validate that replication, analytics, backup, and restore roles can use the destination key. S3 Bucket Keys can reduce request traffic from S3 to KMS for SSE-KMS workloads, but they do not replace the need to set correct access policies.

### Amazon EBS volumes and snapshots

EBS encryption by default is configured per account and Region. Once enabled for a Region, new volumes and snapshot copies are encrypted, including volumes created when launching an instance and copies made from unencrypted snapshots. The setting does not alter volumes or snapshots that already exist. It also cannot be turned off for individual volumes or snapshots in that Region while the account-level default is enabled.

For older data, plan a conversion. A common pattern is to create an encrypted snapshot copy, then create a replacement volume from that copy and attach it through a controlled change. Check instance attachment behavior, application consistency, retention requirements, and rollback steps. A snapshot copy encrypted to a different KMS key is a full copy rather than an incremental one, so plan for additional time and storage. Confirm that operators and workloads retain the required key permissions throughout the migration.

### Amazon RDS databases

An encrypted RDS DB instance protects its underlying storage, logs, automated backups, read replicas, and snapshots. You select a KMS key when creating the encrypted instance. If you do not specify a customer managed key, RDS uses its AWS managed key for the service. An unencrypted DB instance cannot simply have encryption toggled on in place. A migration commonly uses an encrypted snapshot copy or a new encrypted instance and then moves the application during a planned window.

The key is part of the database's availability design. If RDS loses access to the key, the instance can enter an inaccessible encryption credentials state and operations may fail. Do not schedule key deletion while dependent instances or retained snapshots still need it. Keep a documented owner and recovery contact for keys that protect production databases.

### Compare the controls

| Service | Default control affects | Existing data | Important dependency |
|---|---|---|---|
| S3 | New object uploads in the bucket | Existing objects need a separate update or copy | Object permission and KMS key permission for SSE-KMS |
| EBS | New volumes and snapshot copies in one Region | Existing volumes and snapshots are unchanged | Region-specific setting and KMS access during use |
| RDS | Encrypted instance and related storage artifacts | Migrate or restore into an encrypted resource | The instance must retain access to its KMS key |

## How it works in practice

A security engineer receives an inventory with an S3 bucket, an EBS-backed analytics host, and an RDS database. The engineer first separates prevention from remediation. Bucket defaults and EBS encryption by default prevent some new unencrypted resources. They do not prove that the inventory's existing objects, volumes, or snapshots have been converted. RDS requires an encrypted-resource migration for an existing unencrypted instance.

For S3, the engineer reviews the bucket's default encryption configuration and chooses SSE-KMS with the approved customer managed key because auditors require key policy control. The change request identifies the application role, replication role, and restore role. Each is tested with the minimum required object and KMS actions in a nonproduction bucket. A small set of existing objects is copied or updated first. The team checks encryption metadata and confirms that the intended principals can read the results before scheduling the bulk change.

For EBS, the team enables encryption by default in the target Region and chooses the expected default key. It checks every attached and detached volume separately because the setting leaves old resources unchanged. For an old unencrypted data volume, the team creates a snapshot, copies it encrypted with the approved key, and builds a replacement volume. It tests the application against the replacement before changing production attachment. The rollback plan retains the original volume until validation finishes.

For RDS, the owner creates an encrypted snapshot copy or new encrypted database using the selected key, restores it into a test environment, and validates application behavior and backup recovery. The change record accounts for replication, endpoints, connection secrets, and a return path. After cutover, the team verifies the encryption state of the instance and snapshots. It also confirms that the key remains enabled and authorized for the RDS service path.

The evidence package includes configuration before and after, resource identifiers, key identifiers, migration logs, and a sample restore result. A policy statement alone is not proof that all stored data has been converted. Likewise, a service default is not evidence that a legacy resource was recreated. Keep findings scoped to the resources actually inspected.

### Decision sequence

Use this sequence during a design review:

1. Identify the service and whether the data is new or already stored.
2. Select the key ownership model based on audit, cross-account, and operational needs.
3. Set the service's future-write control where available.
4. Identify existing resources that require copy, restore, or replacement.
5. Test read, write, backup, and recovery roles against the key.
6. Record evidence and retain rollback material until the migration is accepted.

:::predict The audit inventory shows old unencrypted EBS volumes, while encryption by default is enabled only in the target Region. Which finding remains open?
The existing volumes and snapshots remain unchanged; schedule encrypted copies and replacement volumes, then verify the protected recovery path.
:::

:::warning Common pitfalls
- **Treating a default as retroactive.** S3 and EBS defaults govern future actions. Inventory and convert legacy data separately.
- **Checking only the primary resource.** RDS backups, snapshots, and replicas inherit encryption implications and must be included in recovery planning.
- **Using a customer managed key without testing service roles.** The data can become unavailable if required principals cannot use the key.
- **Assuming the account default covers every Region.** EBS encryption by default is configured independently per Region.
- **Ignoring migration cost and downtime.** Snapshot copies, replacement volumes, and database restores need time, capacity, and a tested cutover.
:::

:::exam-lens Exam focus
- Match the encryption control to S3, EBS, or RDS and distinguish new resources from existing data.
- Recognize when SSE-KMS provides key policy control and creates a key permission dependency.
- Explain which RDS artifacts are protected by instance encryption.
- Choose a conversion or migration path when an existing resource is unencrypted.
:::

## Summary

- Storage encryption protects persisted data but does not replace authorization controls.
- S3 default encryption and EBS encryption by default primarily affect new writes or resources.
- EBS defaults are Region-specific and do not change existing volumes or snapshots.
- RDS encryption covers storage, logs, backups, replicas, and snapshots associated with an encrypted instance.
- Existing unencrypted data requires a deliberate copy, restore, or replacement plan.
- Keep KMS access available for the full lifetime of data and recovery artifacts.
