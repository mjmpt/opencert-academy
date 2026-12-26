---
id: lpidev-l-002
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.1
lang: en
title: Persistence, sessions, and safe schema change
summary: Keep service state durable and evolve database schemas without stranding running application versions.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: Exam 701 objectives, version 2.0.0 (LPI)
  checked: '2026-12-13'
  expect:
  - Understand aspects of data storage, service status and session handling
  - Awareness of database schema updates and database migrations
- url: https://12factor.net/processes
  title: The Twelve-Factor App, Processes
  checked: '2026-12-13'
  expect:
  - stateless processes
- url: https://learn.microsoft.com/en-us/ef/core/managing-schemas/migrations/
  title: Migrations overview (Microsoft)
  checked: '2026-12-13'
  expect:
  - incrementally update the database schema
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
A public transit software vendor runs two versions of its dispatch application during a rolling release. The new version expects a `route_code` column, while the old version still writes `route_name`. A rushed schema rename could stop dispatch or lose route descriptions. The release manager needs a migration sequence that tolerates both versions while the fleet is being updated.
:::

## What you need to know

### Separate durable data from process state

An application process is replaceable. It can restart after a crash, move to another host, or scale from one instance to several. Information that must survive those events belongs in a durable backing service such as a database, object store, or message broker. Process memory is appropriate for temporary calculations and caches whose loss is acceptable. It is not a dependable source of truth for orders, user sessions, or job progress.

A stateless process does not mean the whole application has no state. It means requests can be handled without requiring a particular process instance to remember prior requests. The system can store session data in a shared store, or use a client token for limited identity claims. Either design needs explicit expiry, revocation, and confidentiality decisions. A cache can reduce repeated reads, but cache invalidation and stale values must be considered. Do not silently make the cache the only copy of critical data.

Data ownership matters across services. If dispatch owns route assignments, another service should request a change through a contract rather than update dispatch tables directly. This lets the owner validate invariants and evolve its schema. Cross-service workflows may be eventually consistent. A report that reads from a replica or event projection may lag behind the authoritative write. The user interface should communicate meaningful pending states instead of implying a transaction completed when it has not.

### Understand migration as a sequence

A database migration changes schema or data over time. A safe migration has a known starting point, a repeatable change, and a verification step. For a live service, application and database versions overlap. A deployment is rarely instantaneous across every process, so schema changes need compatibility across the overlap window.

An expand and contract sequence is one common approach. First add the new schema in a form compatible with the old application. Deploy code that can read both representations or write both where necessary. Backfill existing data in controlled batches. Verify counts, null rates, and application behavior. Then deploy code that uses only the new representation. After old instances and background workers are gone, remove the old column in a separate contract change.

Not every migration can be reversed by applying an inverse SQL statement. A destructive conversion may discard information, and a rollback of application binaries does not restore deleted data. Prefer forward fixes and backups with a tested restore process. A backup that has never been restored is not proven recovery. Large backfills should have throttling, progress tracking, and a restart strategy. Watch database load so a migration does not degrade customer traffic.

### Transactions, concurrency, and consistency

A database transaction groups operations under the database's documented guarantees. Keep the transaction boundary around invariants that need atomicity, such as decrementing available seat inventory while creating a reservation. A transaction in one database does not automatically include a remote payment provider or another service. For multi-step workflows, record durable progress and define compensating actions or reconciliation.

Concurrency can make apparently simple updates unsafe. If two operators read a version and then overwrite it, the later write may erase the earlier one. Optimistic concurrency uses a version or conditional update to reject stale writes. Constraints protect invariants even when a code path forgets a check. Choose the smallest mechanism that enforces the real rule and verify behavior under parallel requests.

## How it works in practice

For the transit change, the team first adds `route_code` as nullable. The existing application continues to work because it does not depend on the new column. A compatible application release writes both old and new fields when updating a route, and reads the new value with a fallback. The team backfills in bounded batches, records progress, and compares row counts and sampled values. It deploys the reader that uses `route_code` only after the backfill passes.

A migration might be represented as versioned SQL:

```sql
ALTER TABLE routes ADD COLUMN route_code TEXT;

UPDATE routes
SET route_code = route_name
WHERE route_code IS NULL;
```

This simple example is only safe if the database and table size permit the operation and if `route_name` has the intended semantics. For a large table, use batches and avoid locking the full table longer than the platform allows. Establish the migration tool's transaction behavior from its documentation. Run it in a representative staging environment and measure lock time and execution duration.

The team then observes old and new application versions during the rolling rollout. A dashboard tracks the percentage of rows with a route code, migration duration, database errors, and dispatch latency. A query verifies there are no missing codes before the new reader becomes mandatory. Once every process and worker uses the new field, a later release stops writing `route_name`. A final migration removes it only after retention and reporting dependencies are checked.

For user sessions, the application stores a random session identifier in an HTTP-only cookie and keeps session records in a shared store with an expiration. The application does not put passwords or secrets in a token. When an instance restarts, another instance can retrieve the same valid session. If the store is unavailable, the service has an explicit behavior and alert rather than silently accepting unauthenticated requests.

| State location | Survives process restart | Typical use | Main concern |
|---|---|---|---|
| Process memory | No | Temporary calculation or disposable cache | Lost on restart and not shared |
| Shared cache | Usually, subject to its configuration | Short-lived lookup or session data | Expiry, eviction, and staleness |
| Transactional database | Yes, under its durability configuration | Authoritative records and invariants | Schema evolution, backup, and contention |
| Event or job store | Yes, under its durability configuration | Asynchronous work and progress | Duplicate delivery and eventual completion |


### Worked diagnostic: a mixed-version migration stalls

During the route migration, the dashboard shows that 8 percent of active route rows still have a null `route_code`. New application instances are healthy, but an older background worker remains in the deployment and continues to update `route_name`. A count query also shows that the null percentage stopped falling after the backfill job completed. This is not evidence that the new column itself is defective. It shows that at least one active writer is outside the assumed migration sequence, or that the backfill selection did not cover all eligible records.

Pause the step that makes `route_code` mandatory. Record the migration version, application and worker versions, row counts, update timestamps, and database errors. Inspect the old worker's write path and the backfill predicate. Run a read-only sample query for rows that meet the intended eligibility rule but remain null. If the worker is an old writer, deploy a compatible version or drain it through the normal owner-approved process. If the backfill skipped valid rows, correct the batch selection and rerun it with progress and load monitoring. Do not fabricate a route code from a display label unless the data contract defines that mapping.

After the null count reaches the expected value, compare samples against the source field and confirm the new reader's behavior. Continue only when all active writers are compatible and the verification query is repeatable. Keep removal of `route_name` as a later contract step.
:::predict Evidence: `route_code` remains null for 8 percent of active records, and an older worker still writes `route_name`. Which migration gate should remain closed, and what should be inspected first?
Do not require the new column yet. Identify active writers and verify the backfill predicate against eligible null rows. Resume only after compatible writers and the expected data coverage are demonstrated.
:::

:::warning Common pitfalls
- **Renaming a column in one deployment.** Old processes may still reference it. Use a compatibility period and separate removal.
- **Assuming rollback restores data.** Code rollback cannot recreate deleted values. Preserve recovery options and test restore procedures.
- **Running a full-table backfill without measurement.** It may lock or overload production. Batch, throttle, observe, and record progress.
- **Treating a cache as authoritative.** Eviction or outage can remove the only copy. Keep durable facts in an appropriate store.
- **Expecting a transaction across remote services.** Local database guarantees do not cover a network workflow. Persist progress and define recovery.
:::

:::exam-lens Exam focus
- Distinguish process-local state from durable backing-service data.
- Explain session handling when requests can reach different instances.
- Recognize why old and new application versions need schema compatibility.
- Choose an expand and contract migration sequence for a rolling release.
- Identify the limits of transactions across service boundaries.
:::

## Summary

- Processes should tolerate restart without losing authoritative business state.
- Session and cache design must account for sharing, expiry, and failure.
- Live schema changes should support the application versions that overlap during rollout.
- Backfills need verification, bounded load, and a restart plan.
- A rollback plan must address data changes, not only application binaries.
