---
id: pcdb-l-035
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-3.1
lang: en
title: Plan a database migration around workload and downtime
summary: Choose a migration pattern from source compatibility, write volume, downtime tolerance, and destination
  requirements.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/database-migration/docs/overview
  title: Database Migration Service overview
  checked: '2026-12-13'
  expect:
  - Continuous migration
  - One-time migration
  - initial snapshot
- url: https://docs.cloud.google.com/database-migration/docs/postgres/migration-types
  title: PostgreSQL migration flow
  checked: '2026-12-13'
  expect:
  - Continuous migrations progress through the following sequential phases
  - Cutover and promotion phase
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
A regional retailer runs PostgreSQL on virtual machines and must move its order database to Cloud SQL for PostgreSQL. The business permits a brief write pause on Sunday, but cannot tolerate a weekend-long outage. The platform team needs to choose a migration path and prove that the destination is ready before changing application traffic.
:::

:::predict The retailer permits only a short write pause, and rehearsal shows a full snapshot would exceed it. Which migration approach fits, and what must still be proven before promotion?
Use continuous migration with an initial snapshot and CDC, then pause writes at a controlled boundary and verify lag, destination access, and business acceptance checks. Continuous replication shortens the final pause but does not guarantee zero downtime or prove application readiness.
:::

## What you need to know

### Match the migration method to the downtime budget

A one-time migration copies a point-in-time database snapshot. It is straightforward when the source can remain unchanged during the copy, but new writes cannot be accepted during the migration without a separate reconciliation process. A large database or a slow transfer can therefore make the outage much longer than the final application switch.

A continuous migration starts with an initial snapshot and then sends subsequent changes to the destination. Database Migration Service (DMS) uses change data capture (CDC) for this stream. The source remains available while the bulk copy runs, and the destination approaches the source as changes are replayed. A short planned write pause can then let replication reach a known boundary before promotion. Continuous migration reduces cutover downtime, but it does not remove preparation, testing, or the final switch.

Do not equate “continuous” with a zero-downtime guarantee. The application still needs a controlled point to stop writes, verify the destination, update connection settings, and handle clients that retain old connections. A migration with a low measured replication lag can still fail acceptance checks if objects, permissions, sequences, or application assumptions were not validated.

### Engine compatibility changes the work

A homogeneous migration keeps the database technology, such as PostgreSQL to Cloud SQL for PostgreSQL. The target still has version, extension, parameter, and operational differences to assess, but SQL semantics are broadly aligned. A heterogeneous migration changes engines, such as Oracle to PostgreSQL. It requires schema and code conversion because types, functions, procedures, transaction behavior, and query plans may not map directly.

DMS supports migrations into Cloud SQL and AlloyDB for PostgreSQL. For heterogeneous paths, conversion workspaces can help translate schema and database objects. Treat generated conversion as a starting point. Review unsupported constructs, manually repair conversion issues, and run application tests against the converted schema. Data movement cannot by itself prove that stored procedures or application queries preserve business behavior.

### Inventory before selecting the destination

Record database size, write rate, peak activity, growth, allowed outage, source engine and version, destination engine, network path, security requirements, and application dependencies. Identify large objects and tables without stable keys. Confirm that the proposed service and migration path support the source features that the workload uses. A technology choice based only on the database engine name misses extensions, collations, jobs, and external integrations.

Estimate the initial copy time using representative transfer rates, not a best-case network benchmark. Then observe how quickly CDC catches up under production-like write volume. If ongoing writes arrive faster than they can be applied, the migration will not converge. Reduce source load, improve the path, or revise the migration approach before scheduling cutover.

| Pattern | Appropriate when | Main operational constraint | Cutover expectation |
|---|---|---|---|
| One-time snapshot and load | Source can be held stable and the copy fits the outage window | Writes must stop or be reconciled during copying | Destination becomes usable when load completes |
| Continuous DMS migration | The source must stay active during bulk loading | Source prerequisites, replication capacity, and lag need monitoring | Brief write pause, catch-up, then promotion |
| Heterogeneous conversion plus migration | Destination engine differs and conversion is feasible | Schema and application semantics need remediation and testing | Technical cutover follows conversion and data validation |

### Define acceptance and fallback before moving data

Write acceptance criteria before migration. Examples include row counts for critical tables, checksums or sampled comparisons, application transaction tests, permission checks, latency targets, and a maximum replication lag at the cutover gate. Select checks that fit the data and risk. A row count alone cannot detect every missing or transformed value.

Fallback is not simply “point the application back.” Once applications write to the destination, those new writes may not exist on the original source. Establish a decision deadline and a write strategy. Teams may keep the source read-only for a defined observation period, capture destination-side changes for reconciliation, or accept a documented recovery point. DMS does not provide a dual-write arrangement that safely makes both databases writable as peers. Decide who can authorize rollback and how customer transactions will be protected.

## How it works in practice

The retailer chooses a continuous homogeneous PostgreSQL migration. The team first checks source prerequisites and destination sizing, creates the source connection profile, configures private connectivity, and creates a migration job. The exact setup depends on source hosting and connectivity. The sequence below is an operational gate list, not a substitute for the applicable setup guide.

```text
1. Inventory source version, extensions, schemas, size, and peak write rate.
2. Confirm DMS support and configure the required source replication settings.
3. Create and test the source connection profile.
4. Create the target and migration job in the intended project and region.
5. Start the job and monitor snapshot loading, then CDC progress and lag.
6. Run destination validation while the source remains authoritative.
7. At the approved window, stop application writes to the source.
8. Confirm the source is quiet and replication has caught up.
9. Promote the job, switch application connection configuration, and test transactions.
```

For this scenario, the cutover ticket names the order-service owner, database operator, and incident lead. A read-only replica comparison runs before the write pause. During the window, the service enters maintenance mode, workers drain outstanding jobs, and the operator confirms that no source writes continue. The change proceeds only if lag reaches the pre-agreed threshold and validation checks pass. After promotion, a small, reversible application transaction verifies the new connection path. The incident lead watches error rate and latency while the team keeps the source available under the agreed fallback policy.

If replication stalls, the team does not repeatedly restart the job without understanding the cause. It checks source logs, network connectivity, replication capacity, and DMS job status. A source outage, unsupported object, or exhausted log retention can require remediation and a new schedule. Preserve the source as the system of record until the change authority approves cutover.

:::warning Common pitfalls
- **Choosing a snapshot because it looks simpler.** Calculate whether the entire copy and validation fit the permitted write outage.
- **Assuming continuous replication means no downtime.** Plan for write quiescence, catch-up, promotion, and connection changes.
- **Treating a cross-engine schema conversion as complete application migration.** Test routines, types, permissions, and application queries.
- **Using average write rate to predict convergence.** Measure CDC behavior during representative peak activity.
- **Defining fallback after cutover.** Decide how destination writes will be handled before the first production transaction.
:::

:::exam-lens Exam focus
- Select one-time or continuous movement based on source write availability and outage tolerance.
- Distinguish homogeneous data movement from heterogeneous conversion and remediation.
- Identify snapshot load and CDC as separate phases in an online migration.
- Make cutover depend on source write control, replication status, and acceptance checks.
- Recognize that fallback after destination writes requires an explicit data reconciliation plan.
:::

## Summary

- A snapshot migration is suitable only when its write interruption fits the business window.
- Continuous migration copies a baseline and then applies changes through CDC.
- Engine changes add schema and application conversion work beyond copying rows.
- Measure convergence and validate data before authorizing a cutover.
- Promotion and application traffic switching are controlled steps with an owner.
- Rollback planning must account for writes made after the destination becomes primary.
