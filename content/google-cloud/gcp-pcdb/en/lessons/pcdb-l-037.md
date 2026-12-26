---
id: pcdb-l-037
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-3.1
lang: en
title: Control replication, cutover, and fallback
summary: Monitor initial load and change replication, then switch database authority through a controlled cutover
  gate.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/database-migration/docs/postgres/migration-types
  title: PostgreSQL migration flow
  checked: '2026-12-13'
  expect:
  - Data load phase
  - CDC phase
  - stop writes to the source database
- url: https://docs.cloud.google.com/database-migration/docs/postgres/guide-to-new-instance
  title: Migrate to a new destination instance
  checked: '2026-12-13'
  expect:
  - Stop all write operations on your source database
  - Promote the migration job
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
A media company is moving its PostgreSQL catalog to Cloud SQL before a seasonal launch. DMS has loaded the initial snapshot and is applying changes, but the release manager needs a reliable cutover criterion and a defensible fallback decision. The team must know when replication is caught up, how to prevent split writes, and what evidence to collect before declaring the new database primary.
:::

:::predict DMS reports near-zero lag during a quiet period. Is that enough to promote the destination?
No. Quiet-period lag does not demonstrate peak apply capacity. Observe lag and throughput during representative writes, stop source writes at the agreed boundary, confirm a stable final state, and verify destination application behavior before promotion.
:::

## What you need to know

### Initial load and CDC solve different parts

A continuous migration first captures an initial snapshot and loads it to the destination. It then applies changes made on the source through change data capture. In PostgreSQL migrations, DMS documents a sequence that includes setup, snapshot, data loading, constraint and index creation, CDC, and promotion. Monitoring should follow the current phase because a destination still loading its baseline is not equivalent to one that has entered steady replication.

CDC lag is a useful operational signal, but interpret it with source activity and destination health. A low lag reading during a quiet period does not prove that the target can keep up at peak write volume. Observe lag and throughput during representative load. Also verify that source logs or replication slots remain healthy and that the destination has capacity to apply changes.

### Cutover needs one writer

Before promotion, stop application writes to the source. This can involve maintenance mode, queue draining, scheduled job suspension, and blocking administrative writes. Confirm the source is quiet through application and database evidence. Let replication reach the agreed boundary, validate critical data, and then promote the migration job according to the documented workflow. Switch clients to the destination and test the application.

The single-writer rule avoids divergent histories. If source and destination both accept independent writes, neither is automatically reconciled as a safe peer. A database migration is not a dual-write design. Connection pools and background workers can keep stale connections, so include client restart or pool refresh steps and monitor the source for unexpected writes after the switch.

### Promotion changes the recovery problem

Before destination writes begin, returning to the source may be relatively simple, provided the source remained authoritative and the migration state is understood. After destination writes begin, the source is behind. A rollback then needs a way to preserve or reconcile those destination transactions. Options depend on the architecture and business rules. They may include reverse replication designed and tested in advance, a controlled read-only observation period, or a forward-fix decision that keeps the destination primary. No option should be assumed available merely because the source still exists.

Define a rollback deadline and decision owner. Specify which signals trigger rollback, which trigger a pause, and what happens to transactions accepted after cutover. A rollback plan that loses acknowledged orders is not a safe fallback. For some systems, the best recovery is to repair forward on the new primary while preserving the original source for forensic comparison.

| Cutover stage | Gate evidence | If the gate fails |
|---|---|---|
| Prepare | Approved change, tested destination, named decision owner | Reschedule and resolve the blocker |
| Quiesce source | Application writes stopped, jobs drained, source quiet | Keep source primary and restore service |
| Catch up | CDC healthy and lag at the agreed threshold | Continue waiting or investigate replication |
| Validate | Critical data and application checks pass | Do not promote; remediate or abort |
| Promote and switch | Destination is primary and clients use it | Follow the documented recovery decision |
| Observe | Error, latency, and data checks stay within limits | Pause traffic changes and invoke the owner |

### Distinguish migration status from application readiness

A migration job can report a technical phase without proving that the application is ready. Authentication, network access, TLS settings, connection limits, maintenance processes, and monitoring all need checks. Test representative reads and writes with the production service identity. Verify that alerts route to the on-call team and that backup and recovery controls are available for the promoted destination.

Preserve evidence: job phase, replication lag trend, source write-stop time, validation results, promotion time, client-switch time, and observed application health. This timeline helps explain a failed gate and supports incident response. It also gives the team a basis for improving future migration estimates.

## How it works in practice

For the media catalog, the team defines a 15-minute write pause as a target from its own service requirement, not a Google default. It runs a load rehearsal and chooses a maximum acceptable lag before cutover. The release manager approves the source write stop only after the destination's baseline load and CDC phase have completed and application tests pass.

During the change, the API enters maintenance mode and queue consumers stop. The database operator checks for active writers and confirms the lag trend is within the agreed threshold. The operator validates recent catalog records and key relationships, then promotes the job. The application owner updates the connection secret, recycles pools, and performs a controlled write/read test. The on-call engineer watches request failures and latency.

```text
source remains primary
        |
initial snapshot -> destination load -> CDC catches up
        |                                  |
        +------ writes continue -----------+
                                           v
maintenance mode -> stop source writes -> validate -> promote
                                           -> switch clients -> observe
```

If validation fails before promotion, the source remains primary. The team records the failed check, resumes service on the source, and corrects the destination or replication issue. If a serious application failure occurs after destination writes have started, the decision owner first stops further writes and determines whether the system has a tested reverse path. The team does not blindly repoint clients to a stale source.

The change record distinguishes the last source commit boundary, destination promotion, and first successful destination transaction. If a rollback path is part of the plan, rehearsal must show how writes accepted after promotion are retained or reconciled. The release manager cannot call rollback complete until those transactions are accounted for.

```oca-lab
{
  "id": "pcdb037-single-writer",
  "type": "branch",
  "title": "Gate database promotion",
  "prompt": "DMS shows low lag during a quiet period. Establish readiness and preserve one writer.",
  "start": "lag",
  "nodes": {
    "lag": {
      "prompt": "What should happen before promotion?",
      "choices": [
        {
          "label": "Observe representative peak workload, pause source writes at the agreed boundary, and confirm stable lag.",
          "verdict": "best",
          "outcome": "Peak workload and stable lag at the agreed write boundary provide stronger readiness evidence than a quiet-period sample.",
          "explain": "A low-lag observation during quiet traffic does not establish that replication can catch up under representative demand.",
          "next": "promote"
        },
        {
          "label": "Promote because quiet-period lag guarantees readiness.",
          "verdict": "avoid",
          "outcome": "Promotion based only on quiet-period lag can lose or omit changes when workload rises.",
          "explain": "Observe representative traffic and stop source writes at the agreed boundary before changing authority."
        }
      ]
    },
    "promote": {
      "prompt": "How should authority change?",
      "choices": [
        {
          "label": "Keep both databases writable until traffic settles.",
          "verdict": "avoid",
          "outcome": "Keeping both databases writable creates competing writers and makes the authoritative copy unclear.",
          "explain": "After cutover, direct writes to the destination only, under the agreed authority record."
        },
        {
          "label": "Verify destination access and acceptance, record the authority time, then allow destination writes only.",
          "verdict": "best",
          "outcome": "Destination access and acceptance are checked before recording the authority switch; allowing writes only on the destination preserves one writer.",
          "explain": "The sequence makes the cutover point explicit and avoids concurrent-write ambiguity."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a single lag sample as the cutover signal.** Review the trend and behavior under representative writes.
- **Leaving scheduled jobs or queue consumers active on the source.** Include every writer in the quiescence checklist.
- **Allowing both databases to accept writes during the switch.** Enforce one authoritative writer and test client reconnection.
- **Assuming the old source is a current rollback target.** Account for destination writes after promotion.
- **Calling migration success when only the database job is healthy.** Verify application access, transactions, monitoring, and recovery controls.
:::

:::exam-lens Exam focus
- Explain how initial snapshot and CDC work together during continuous migration.
- Sequence source write control, replication catch-up, validation, promotion, and client switch.
- Identify lag and source activity as cutover evidence, not as a substitute for application checks.
- Recognize the risk of independent writes to both source and destination.
- Evaluate fallback against the transactions accepted after destination promotion.
:::

## Summary

- The baseline load and CDC phases have different completion signals.
- Observe replication under representative load before setting a cutover window.
- Stop all source writers and validate before promoting the destination.
- Switch clients deliberately and verify application behavior after promotion.
- A stale source is not an automatic rollback target after destination writes begin.
- Document decision ownership, data reconciliation, and cutover evidence in advance.
