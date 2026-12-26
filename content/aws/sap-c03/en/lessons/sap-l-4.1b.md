---
id: sap-l-4.1b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-4.1]
lang: en
title: "Migration execution: replication tools, data migration and cutover planning"
summary: "Test cutovers are the migration, production cutover is the repeat performance. DMS keeps targets current through change replication after the full load. DataSync scheduling protects constrained links. Source of truth moves exactly once at cutover. Rollback stays available until acceptance is recorded."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
    title: "AWS Transform MGN getting started (AWS)"
    checked: 2026-12-10
    expect: ["migration"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service (AWS)"
    checked: 2026-12-10
    expect: ["database migration service"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
    title: "What is AWS DataSync (AWS)"
    checked: 2026-12-10
    expect: ["datasync"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/what-is-AWS-Snowball.html
    title: "What is Snowball Edge (AWS Snowball Edge Developer Guide)"
    checked: 2026-12-10
    expect: ["snowball edge"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["no longer available to new customers", "Data Transfer Terminal"]
  - url: https://aws.amazon.com/data-transfer-terminal/
    title: "AWS Data Transfer Terminal (AWS)"
    checked: 2026-12-10
    expect: ["data transfer terminal"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS)"
    checked: 2026-12-10
    expect: ["storage class"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A manufacturer migrates 40 servers and a 6 TB database to AWS in three waves. The network link saturates during the first replication test, the database cutover plan assumes a weekend with no rehearsals, and file shares arrive without integrity checks. You need execution design for server replication, database migration and file data movement, with rehearsed cutover and rollback per wave.
:::

## What you need to know

### Server replication with application migration services

AWS application migration replication continuously replicates source servers to AWS so a cutover launches migrated instances with minimal downtime after testing. Replication agents on source servers stream block level changes, test instances validate applications in AWS networking, and cutover promotes a tested instance while source systems become the rollback path until decommission is approved. Rehearsals are the core of the method: each wave runs a test cutover with application owners verifying function, performance and integrations before the production window. Bandwidth throttling protects production links during replication, and scheduling initial replication over quiet windows prevents the saturation seen in the scenario.

Server migration tooling suits rehost patterns where the workload moves largely unchanged. Target subnet, instance type, IAM roles and tags are standardised in launch templates so waves repeat mechanically. Post launch automation applies patching, monitoring agents and configuration standards that the landing zone expects. Licensing constraints for commercial operating systems and databases must be resolved per workload before replication starts, because a technically successful replication of an unlicensed workload is a programme failure discovered at audit.

Cutover rehearsal metrics reveal risks that architecture diagrams conceal. Replication lag at cutover rehearsal predicts production data loss exposure, test instance performance predicts whether target shapes are adequate, and smoke test duration predicts whether the maintenance window is realistic. Teams that record these numbers per wave can tune throttling, instance shapes and window lengths from evidence, while teams that record only success or failure repeat the same surprises at production scale. Schema change control deserves the same rigour, because application teams under deadline pressure request mid migration schema changes that break replication tasks in ways detected only at validation. A change freeze communicated as a wave gate, with emergency exceptions routed through database owners, protects the replication investment. Licence verification belongs in rehearsal too, confirming target licensing positions before cutover rather than discovering commercial constraints when production traffic arrives. Rollback rehearsal completes the set, timing the return path with the same honesty as the forward path. Waves that pass these gates carry measured risk into production, which is the difference between a migration factory and a sequence of hopeful weekends.

### Database migration with continuous replication

AWS Database Migration Service migrates databases between engines and from on premises to AWS using ongoing replication from a source endpoint through a replication instance to a target. Full load plus change data capture keeps the target current while the source continues serving production. Schema conversion for heterogeneous moves, validation rules for row counts and checksums, and handling of large objects and unsupported types are designed and tested before cutover. DMS Serverless removes replication instance sizing from the operator in many cases, while target selection among RDS, Aurora and DynamoDB compatible targets follows the pattern decision from assessment.

Cutover sequencing protects data. Application writes are quiesced or drained according to the plan, replication lag is driven to zero and verified, connection strings and DNS switch to the target, smoke tests run, and the source remains available for rollback until business acceptance passes. A rehearsed cutover measures maximum lag, application downtime and rollback time, which become the wave gate numbers. Schema drift during the migration window is controlled by change freeze on the source schema, because a mid migration column change can break replication tasks in ways that surface at cutover.

### File and object data movement at scale

AWS DataSync moves file and object data between on premises storage and AWS services with scheduling, bandwidth limits, encryption in transit and integrity verification. It suits ongoing syncs and scheduled bulk movement over existing links. AWS Snowball Edge remains an option for existing customers. AWS directs new customers to AWS DataSync for online transfer or to AWS Data Transfer Terminal and partner solutions for physical transfer. Compare network throughput, physical locations, and the time available for the migration. S3 inventory and batch operations can help validate arrival counts and checksums for object migrations.

Data movement design states the source of truth per phase. Before cutover the source is authoritative and the target is a copy verified by counts and samples. During cutover writes move once to the target with the source frozen. After acceptance the target is authoritative and source decommission follows retention approval. Bandwidth budgeting is part of the plan: initial loads, ongoing change rates and cutover deltas are measured separately, because a link that handles daily deltas may still fail the initial load window. Integrity verification closes the loop, since a transfer that merely reported success without row, object or checksum validation has not proven the migration.

## How it works in practice

Rehearse every wave: replicate, test cutover on a schedule with owners present, measure lag and rollback, then cut production. The command block describes DMS replication tasks so lag and status can be gated before cutover.

```bash
aws dms describe-replication-tasks --filters Name=replication-task-status,Values=running --region us-east-1
aws datasync list-task-executions --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

Step 1: measure initial load size, daily change rate and available bandwidth per wave. Schedule initial replication in quiet windows, throttle to protect production traffic, and confirm the link can sustain ongoing deltas with headroom.

Step 2: configure server replication and DMS tasks with validation enabled. Run test cutovers into isolated target subnets, verify applications with owners, and record replication lag, test duration and defects per wave.

Step 3: freeze source schema changes inside the cutover window, drain writes per the runbook, drive replication lag to zero, switch DNS and connection configuration, and run smoke tests against agreed checks.

Step 4: hold rollback until business acceptance passes and the rollback window expires by decision record. Decommission sources only after retention and licence obligations are satisfied, and file the wave evidence against the readiness gate.

### Comparison

| Movement need | Tool pattern | Gate before cutover |
| --- | --- | --- |
| Server lift and shift | Continuous server replication to test instances | Test cutover verified by application owner |
| Database engine move | DMS full load plus ongoing replication | Zero lag and validation rules pass |
| File shares and object bulk | DataSync scheduled sync with verification | Object counts and checksums match |
| Very large offline transfer | Physical transfer option confirmed current | Device availability checked at design time |
| Wave rollback | Source retained until acceptance passes | Rollback rehearsed with timed steps |

:::predict A database rehearsal records nonzero replication lag, while the application owner has not completed target smoke tests and the source remains available. Should the team switch production traffic?
No. Keep the source authoritative, resolve or account for replication lag, and complete owner smoke tests in a rehearsal. Cut over only when the agreed lag, validation, and rollback gates pass, retaining the source until acceptance.
:::

:::warning Common pitfalls
- Cutting production over on a weekend plan that was never rehearsed with owners present.
- Saturating the production link with unthrottled initial replication during business hours.
- Changing the source database schema mid migration and breaking replication tasks.
- Declaring transfer success from job status without counts or checksum validation.
- Assuming physical transfer device availability from older material for a new design.
:::

:::exam-lens Exam focus
- Replicate continuously and rehearse test cutovers per wave.
- Use DMS full load plus change capture with validation for databases.
- Budget bandwidth for initial loads separately from ongoing deltas.
- Verify integrity by counts, checksums and owner smoke tests.
- Gate cutover on lag, rehearsal and rollback evidence.
:::

## Summary

- Test cutovers are the migration, production cutover is the repeat performance.
- DMS keeps targets current through change replication after the full load.
- DataSync scheduling protects constrained links.
- Source of truth moves exactly once at cutover.
- Rollback stays available until acceptance is recorded.
