---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: en
title: "Data protection, governance and recovery: S3 controls, Object Lock, Backup and compliance"
summary: "Apply data access, retention, classification, backup and replication controls to meet compliance and recovery requirements."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-11-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-11-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-11-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-11-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-11-23
    expect: ["compliance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional bank must keep loan records unchanged for seven years, prove that nobody including administrators altered them, restore a database to any point in the last 35 days after a mistaken update, and keep a copy of critical data in a second Region. It also needs the compliance reports that AWS publishes about its own controls, for the bank's own auditors. The design must connect retention rules, access control and recovery.

## What you need to know

### Data classification and governance

Governance starts with knowing what data you hold. Classify data by sensitivity (public, internal, confidential, regulated) and label it with tags so that policies can follow the tags. Amazon Macie finds sensitive data in S3. Tag-based access control (ABAC) lets IAM policies compare a principal tag with a resource tag. AWS Lake Formation adds column and row level permissions for data lakes. AWS Organizations tag policies keep tags consistent. AWS Config and Security Hub check that buckets and volumes are encrypted and not public.

### Controlling access to S3 data

S3 gives several layers that are evaluated together:

- **Block Public Access** at account and bucket level overrides public ACLs and policies. Enable it for all accounts unless a bucket must be public.
- **Bucket policies** for cross-account and conditional access (`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- **Object Ownership** set to "bucket owner enforced" disables ACLs so policies are the only access control.
- **Access points** give each application its own name and policy for a shared bucket.
- **Presigned URLs** give time-limited access to one object.
- **MFA Delete** (with versioning) requires MFA to delete versions or change versioning.

### Retention and immutability

**S3 Versioning** keeps every version of an object, so an overwrite or delete can be undone. A delete adds a delete marker rather than removing data. **S3 Object Lock** provides write once, read many (WORM) protection and works on versioned buckets. It has two retention modes:

| Mode | Who can remove protection before the end | Typical use |
|---|---|---|
| Governance | Users with a special permission (`s3:BypassGovernanceRetention`) | Internal retention rules with a way out |
| Compliance | Nobody, including the root user. The retention period cannot be shortened. | Regulations that require immutability |

A **legal hold** is separate from retention periods. It prevents deletion until it is removed, and has no expiry date. **S3 Glacier Vault Lock** gives a similar lock for S3 Glacier vaults. S3 **lifecycle rules** move and expire objects, so that data is deleted when the retention period ends.

### Backup and replication

**AWS Backup** is a central service for backup policy across many services: EC2 and EBS, RDS and Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway and others. A **backup plan** defines schedule, window, lifecycle (transition to cold storage and expiry) and copy rules. Backups go into a **backup vault**, which can be locked with **Vault Lock** (WORM) and can be copied cross-Region and cross-account. Backup supports organization-wide policies and audit frameworks through **Backup Audit Manager**.

Service-native options also matter:

- **RDS automated backups** give point-in-time recovery inside the retention period (1 to 35 days) and **manual snapshots** stay until deleted.
- **EBS snapshots** are incremental and stored in S3 behind the scenes. Amazon Data Lifecycle Manager automates them.
- **DynamoDB** has on-demand backups and point-in-time recovery for the last 35 days.
- **S3 Replication**: Cross-Region Replication (CRR) and Same-Region Replication (SRR) copy new objects asynchronously and need versioning on both buckets. Existing objects are copied with Batch Replication. Replication Time Control adds a 15-minute target for replication of most objects.

### Meeting compliance requirements

AWS shares responsibility: AWS certifies the infrastructure, and you must configure your workload. **AWS Artifact** is the portal for AWS compliance reports (SOC, PCI, ISO) and agreements. **AWS Audit Manager** collects evidence for your own controls. **Config conformance packs** and Security Hub standards check configuration. Region selection and the service control policies that limit Regions help with data residency requirements.

## How it works in practice

Design for the bank:

1. Create a bucket with versioning and Object Lock enabled at creation time. Set a default retention of seven years in Compliance mode.
2. Turn on Block Public Access, bucket-owner-enforced ownership and SSE-KMS with a customer managed key.
3. Configure CRR to a bucket in a second Region, with a replica key in that Region.
4. Add a lifecycle rule that moves objects to S3 Glacier Flexible Retrieval after 90 days and expires current versions after the retention period ends.
5. Create an AWS Backup plan for the RDS database: daily backup with 35-day retention, a copy to a vault in another Region and a locked vault.
6. Download the AWS SOC and PCI reports from AWS Artifact for the auditors and map the bank's own controls in Audit Manager.

Default retention can be set from the CLI:

```bash
aws s3api put-object-lock-configuration --bucket loan-records-prod \
  --object-lock-configuration '{"ObjectLockEnabled":"Enabled","Rule":{"DefaultRetention":{"Mode":"COMPLIANCE","Years":7}}}'
```

Point-in-time restore of the mistaken update:

```bash
aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier loans-db \
  --target-db-instance-identifier loans-db-restore --restore-time 2026-11-20T09:15:00Z
```

## Common pitfalls

- **Choosing Governance mode when the regulator needs immutability.** Compliance mode is the one nobody can bypass.
- **Enabling Object Lock after the bucket exists without planning.** It requires versioning, and you should plan it before loading data.
- **Expecting replication to copy deletions or existing objects automatically.** Existing objects need Batch Replication, and delete markers are not replicated by default.
- **Keeping backups in the same account and Region only.** An account compromise or regional event takes backups too. Copy cross-account and cross-Region.
- **Mixing up Artifact and Audit Manager.** Artifact gives AWS's reports. Audit Manager gathers your evidence.
- **Relying on ACLs.** Disable them with bucket owner enforced and use policies.

## Exam focus

- Choose Object Lock modes, legal holds and Vault Lock for retention requirements.
- Combine versioning, MFA Delete and replication for protection against deletion.
- Pick AWS Backup for central, policy-based backup, and native features for point-in-time recovery.
- Use Artifact for AWS compliance documents and Macie, Config and Lake Formation for governance.
- Design cross-Region and cross-account copies for recovery.

## Summary

- Classify and tag data, then enforce access with policies, Block Public Access and tags.
- Versioning protects against overwrite and delete. Object Lock gives WORM retention in governance or compliance mode.
- AWS Backup centralizes backup plans, vaults, cross-Region copies and Vault Lock.
- S3 replication needs versioning and covers new objects by default.
- RDS and DynamoDB offer point-in-time recovery, up to 35 days.
- Artifact provides AWS compliance reports, Audit Manager collects evidence for your controls.
