---
id: pcdb-l-006
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.2
lang: en
title: Plan cross-region recovery for Cloud SQL
summary: Match regional disaster recovery to RTO and RPO, including asynchronous replica lag, promotion, and fallback
  decisions.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/intro-to-cloud-sql-disaster-recovery
  title: About disaster recovery in Cloud SQL
  checked: '2026-12-13'
  expect:
  - database disaster recovery (DR) is about providing continuity of processing
  - Because this setup uses asynchronous replication
- url: https://docs.cloud.google.com/spanner/docs/instance-configurations
  title: Regional, dual-region, and multi-region configurations
  checked: '2026-12-13'
  expect:
  - balance availability, read and write latency, cost, and data residency requirements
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
A travel booking company operates its application in two regions but keeps its Cloud SQL primary in one region. Its continuity plan promises service recovery in minutes after a regional outage. The database team must choose a recovery path, account for replication lag, and state how the application will reach the recovered database.
:::

## What you need to know

### Regional availability versus disaster recovery

Cloud SQL high availability (HA) protects a regional instance against failure of an instance or zone. Its primary and standby are in separate zones within one region. If that whole region is unavailable, both are unavailable. A cross-region recovery design addresses a larger failure domain. The common Cloud SQL pattern keeps an HA primary in the primary region and a read replica in a secondary region. The cross-region replica follows the primary asynchronously.

Asynchronous replication means the secondary can lag. If the primary region fails, writes accepted by the primary but not yet replicated may not exist on the promoted replica. This is the recovery point objective (RPO) exposure. The recovery time objective (RTO) includes detecting the incident, deciding to fail over, promoting or otherwise making the secondary writable, validating it, and routing applications. A replica can shorten recovery compared with creating a database from an export or backup, but it does not make regional failover instantaneous or lossless.

A cross-region replica is a prepared recovery resource, not a fully independent application. The network path, credentials, DNS or connection configuration, service dependencies, and operator permissions must also work in the secondary region. Keep these dependencies in the runbook. Test both the data path and the application path. A database that is promoted successfully but cannot accept application traffic does not meet the service objective.

### Failover and fallback are separate decisions

When the primary region becomes unavailable, incident command should establish that the outage meets the failover criteria and that the secondary is sufficiently current. The operator then promotes or uses the configured recovery procedure for the replica. The application is redirected to the new primary. The team must treat the secondary as the authoritative writer after promotion and prevent split-brain writes to the former primary if it becomes reachable again.

Fallback is not simply reversing a DNS change. After the original region recovers, the databases may have diverged because applications wrote to the promoted database. The team needs a controlled re-seeding or replication plan, a write freeze or reconciliation window, and a decision about when to return traffic. Some designs keep the secondary region as the new primary. Others return to the original region after recovery. The choice should be made before an outage, with network latency and region-specific dependencies documented.

Use RTO and RPO as measurable acceptance criteria. For example, define the maximum tolerable replica lag at which the incident commander may authorize promotion. Define who accepts possible data loss, how to identify transactions that need reconciliation, and how long application routing may take. A test should record actual observed times and lag, not just confirm that a replica resource exists.

### Compare recovery options

| Design | Best fit | Recovery tradeoff |
| --- | --- | --- |
| Same-region HA | Instance or zone failure | Managed failover within a region; does not address region loss |
| Cross-region read replica | Regional continuity with low RTO | Faster prepared path, but asynchronous lag can create nonzero RPO |
| Backup or export restore in another region | Lower-cost or less frequent DR needs | Requires provisioning and restore work, so RTO is generally longer |
| Spanner multi-region configuration | Workload needing distributed database placement and availability | Choose from documented topology, latency, residency, and cost needs; not a Cloud SQL replica pattern |

Spanner uses instance configurations to define geographic placement and replication topology. Regional, dual-region, and multi-region configurations have distinct placements and availability characteristics. They can be considered during technology selection, but an organization should not assume that choosing a multi-region label eliminates application, consistency, or recovery planning.

## How it works in practice

The travel company sets a target to restore critical booking writes within twenty minutes and accepts at most a small, explicitly approved window of missing writes. Its Cloud SQL primary is HA in the main region. The team creates a cross-region read replica in the recovery region and monitors replication lag. The alert threshold is set below the business RPO, with a higher severity threshold that pages the database on-call engineer.

In a quarterly exercise, the incident lead declares the simulated primary region unavailable. The operator checks the last known replication status and records the replica's lag. The incident lead confirms that the exercise can proceed, then the operator follows the documented promotion process. The application team switches its connection configuration to the promoted database, verifies write permissions and runs a synthetic booking transaction. The team checks dependent services, not only database readiness.

The runbook records the steps in this order:

1. Declare the regional incident and stop changes that could modify the old primary.
2. Record replica freshness and obtain the designated approval for any RPO exposure.
3. Promote or activate the secondary database using the supported Cloud SQL procedure.
4. Update application routing and confirm that only the recovered primary accepts writes.
5. Run integrity checks and reconcile transactions that may be missing.
6. Track the recovery time and preserve logs for the post-incident review.

After the exercise, the original primary is treated as potentially stale. The database lead plans how to rebuild or resynchronize it before any fallback. The team decides whether to retain the recovery region as primary or return to the original region. If returning, it schedules a controlled cutover, confirms replication direction and catches up before switching writers. The choice is recorded with the application's latency and residency constraints.

The exercise report separates availability targets from replica freshness. Example measurements include detection at 2 minutes, decision at 5 minutes, promotion at 9 minutes, and successful application writes at 14 minutes. If the business RTO is 20 minutes, this run met the target. If lag at promotion represented 90 seconds of writes, the report also records that RPO exposure, even if the service came back quickly. A passing recovery time does not imply zero data loss.

The report also captures assumptions that need follow-up. Credentials must permit the operator to promote the replica during an incident. The application configuration must not hard-code the primary region's private address. Monitoring must remain available if the primary region's logging or alerting stack fails. Recovery procedures should be practiced by the people who will be on call, with approvals and escalation contacts current.

:::warning Common pitfalls
- **Confusing HA with DR.** A standby in another zone still shares the same region. Use a cross-region recovery approach for regional loss.
- **Assuming asynchronous replication has zero RPO.** Measure lag and make data-loss acceptance part of the promotion decision.
- **Treating replica creation as a complete plan.** Test promotion, application routing, credentials, validation, and fallback.
- **Reversing traffic before resynchronization.** A former primary may be stale or divergent. Plan how it becomes a safe replica or new target.
- **Using backups for a minute-level RTO without evidence.** Restore time depends on provisioning and data volume. Test the actual recovery path.
:::

:::exam-lens Exam focus
- Explain why cross-region DR differs from same-region HA.
- Relate asynchronous replication lag to RPO and promotion time to RTO.
- Choose between a replica and a restore approach from recovery requirements.
- Include application routing and fallback in the design decision.
:::

:::predict The application runs in two regions, but the Cloud SQL primary is in one. A cross-region replica has measurable lag, and the recovery promise is minutes. What must the recovery test verify?
Measure replica lag and promotion steps, then test application routing, credentials, permissions, and dependencies in the secondary region. Confirm recovered data freshness and elapsed recovery time against the objective.
:::

## Summary

- Cloud SQL HA addresses zone failures within one region.
- Cross-region replicas support regional DR but can lag because replication is asynchronous.
- Promotion and traffic routing determine recovery time; lag influences potential data loss.
- Define failover and fallback procedures before an outage.
- Test the application path, not only the database resource.
