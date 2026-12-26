---
id: soa-l-2.3b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-2.3]
lang: en
title: "EBS snapshots and database point-in-time recovery"
summary: "How incremental EBS snapshots work and how they are restored, and how RDS point-in-time recovery uses retention to restore a database to an earlier time."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-snapshots.html
    title: "Amazon EBS snapshots"
    checked: 2026-12-08
    expect: ["incremental", "snapshot"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_PIT.html
    title: "Restoring a DB instance to a specified time"
    checked: 2026-12-08
    expect: ["point-in-time", "restore", "retention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A developer runs a migration script against the production orders database at 14:05. The script deletes about 4,000 rows from the wrong table. The incident is found at 14:20, and the business needs the data back as it was at 14:00. The same afternoon, a second ticket asks for a backup of an EBS volume that holds the reporting files, before a risky operating system upgrade. You must choose the right recovery mechanism for each case and explain the steps and their limits.
:::

## What you need to know

### EBS snapshots are incremental

An Amazon EBS **snapshot** is a point-in-time copy of an EBS volume. The documentation states that a snapshot is an **incremental** backup. The first snapshot copies all the data on the volume that holds data, and later snapshots save only the blocks that changed since the most recent snapshot. Incremental snapshots keep storage and cost low for volumes that change a little each day.

Incremental does not mean each snapshot depends on nothing. Every snapshot keeps the blocks it needs to be complete, so deleting an older snapshot does not corrupt the newer ones. You do not need to restore a chain in order. Still, you should understand that a snapshot is a copy of the volume at a point in time, not a live link to it.

You manage snapshots through the EC2 console and API, or through a lifecycle policy or AWS Backup. A snapshot taken from an encrypted volume is encrypted, and the encryption key must be available to restore it.

### Taking and restoring EBS snapshots

To restore from a snapshot, you create a new volume from it, in an Availability Zone you choose, and attach the new volume to an instance. The original volume is not changed. This matters for the reporting volume. A restore gives you a second volume to check, and you can compare the files before you swap the mount point.

Consistency matters too. A snapshot captures the blocks on the volume at the time of the request. Applications with data in memory, or with writes in progress, should be quiesced first, for example by flushing a database or pausing writes, so that the snapshot is usable.

### RDS point-in-time recovery

Amazon RDS keeps automated backups and transaction logs for a **retention** period that you set. Within that period, RDS can **restore** the database to a **point-in-time** that you choose, inside the retention window. The restore does not change the original database. RDS creates a new DB instance with the data as it was at that time.

The restore flow has three parts:

- A restore creates a new DB instance. The application needs a new endpoint, or the data must be moved back from the new instance to the old one.
- The restore time must be inside the backup retention period. Older times are not available.
- Restore time depends on the database size and the amount of change to replay, so plan the time before the incident, not during it.

Because the restore is a new instance, a point-in-time restore is safer than an in-place change. The team can compare the restored rows with the production rows and decide what to copy back.

### Choosing the mechanism

| Need | Mechanism | Limit |
|---|---|---|
| Copy of a volume before a risky change | EBS snapshot | Captures the volume, not application state |
| Undo a bad write from earlier today | RDS point-in-time restore | Only inside the retention period |
| Long-term copy for audit | AWS Backup plan or manual snapshot copy | Depends on retention rules |

## How it works in practice

**Part 1: the database incident.** The team has 14:00 as the target time and a retention period that covers the afternoon.

```bash
aws rds restore-db-instance-to-point-in-time \
  --source-db-instance-identifier orders-prod \
  --target-db-instance-identifier orders-restore-1400 \
  --restore-time 2026-12-08T14:00:00Z \
  --db-subnet-group-name orders-subnets
```

Wait until the new instance is available with `aws rds describe-db-instances --db-instance-identifier orders-restore-1400`, then query the deleted rows on the restored instance. Export only the missing rows, check them, and copy them back into production in a controlled change. Do not restore over the production instance, because that would also discard the good writes made after 14:00.

**Part 2: the reporting volume.** Before the OS upgrade, snapshot the volume with a clear description, then confirm it completed.

```bash
aws ec2 create-snapshot \
  --volume-id vol-0123456789abcdef0 \
  --description "reporting volume before OS upgrade 2026-12-08"

aws ec2 wait snapshot-completed --snapshot-ids snap-0a1b2c3d4e5f67890
```

Replace the snapshot ID with the value that the first command returns. The wait command returns when the snapshot is complete. If the upgrade fails, create a volume from the snapshot in the same Availability Zone as the instance, attach it, and check the files.

Record both recovery points in the change ticket: the RDS restore time and the snapshot ID. The next model or engineer should not have to guess which copy is which.


## Choosing a recovery point from the incident timeline

The database team confirms that the migration began at 14:05 and the first incorrect delete completed at 14:08. Monitoring detected the problem at 14:20. The request to restore the state as of 14:00 points to an RDS point-in-time restore, provided the database engine and configuration support that feature and the requested time is within the available retention period. Restoring to a new DB instance allows validation before the team changes application traffic. Rewinding the existing instance in place would remove valid writes made after 14:00 and would make rollback harder.

A snapshot is a separate recovery choice. The reporting volume is an EBS volume and the change is an operating system upgrade, not a database transaction error. A snapshot before the maintenance window gives a volume recovery point. Its completion status and timestamp should be checked before the upgrade begins. Snapshot creation is incremental after the initial snapshot, but the operator still needs to track the snapshot as a complete recovery point. The database point-in-time restore and EBS snapshot solve different problems; neither substitutes for the other.

Competing explanations for a slow restore include insufficient capacity in the target environment, a large database, or an incorrect restore time. Confirm the target DB configuration and restore request before escalating a service issue. After restore, validate row counts and application behavior against the incident record. For EBS, record the volume ID, snapshot ID, encryption context, and intended replacement procedure. The recovery runbook should state who validates data and who approves the endpoint change. A successful restore operation is not by itself proof that the business data is correct.

:::predict A migration deleted rows at 14:08, detection was at 14:20, and the request is the database state at 14:00; the separate change concerns an EBS reporting volume. Which recovery methods fit?
Restore the RDS database to a new instance at 14:00 and validate it before traffic changes. Create and verify an EBS snapshot before the volume maintenance. The database timeline calls for point-in-time recovery, while the volume change needs a volume recovery point.
:::

:::warning Common pitfalls
1. **Restoring over production.** A point-in-time restore creates a new instance. Copy back the rows you need, rather than replacing the good data.
2. **Assuming any time is available.** Times outside the retention window cannot be restored. Check the retention setting before the incident.
3. **Snapshot without quiescing the application.** A snapshot of a busy database can hold a half-written state. Flush or pause writes first.
4. **Deleting snapshots by hand without checking.** Each snapshot is independent, but a backup policy may still depend on it. Use the backup tooling to manage the lifecycle.
5. **No restore check.** A restored volume that was never mounted proves little. Mount it and read the files.
:::

:::exam-lens Exam focus
- Explain that EBS snapshots are incremental and that each one is a complete point-in-time copy.
- Restore an EBS volume from a snapshot and attach it without changing the original.
- Use RDS point-in-time recovery within the retention period, and explain that it creates a new instance.
- Choose between a volume snapshot and a database point-in-time restore for a given incident.
- Record recovery points so that the restore can be traced later.
:::

## Summary

- EBS snapshots are incremental, and each one is usable on its own.
- Restoring a snapshot creates a new volume. The original stays as it is.
- RDS point-in-time recovery creates a new instance from the retention window.
- A point-in-time restore cannot go back further than the retention period.
- Copy back only the rows you need, rather than restoring over production.
- Record the snapshot ID and the restore time in the change ticket.
