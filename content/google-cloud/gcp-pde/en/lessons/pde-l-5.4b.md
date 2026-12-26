---
id: pde-l-5.4b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.4]
lang: en
title: "Troubleshooting processes: reading job history and isolating failures"
summary: "Timelines from job history isolate stages before repairs begin. Manifest reconciliation signatures point to fault classes. Layered evidence enables bisection to the failing stage. Repairs match fault class: rerun, dedupe, backfill, or rollback. Correctness is proven by reconciliation, not by green status."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/information-schema-intro
    title: "Introduction to INFORMATION_SCHEMA (Google Cloud)"
    checked: 2026-12-10
    expect: ["INFORMATION_SCHEMA"]
  - url: https://docs.cloud.google.com/dataflow/docs/guides/pipeline-best-practices
    title: "Dataflow pipeline best practices (Google Cloud)"
    checked: 2026-12-10
    expect: ["best practices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
At 06:10 finance reports the revenue table is wrong and the pipeline dashboard shows a completed run. The engineer faces three suspects: a late corrected file, a duplicate load, and a query change from yesterday. Job history, staging tables, and run logs hold the evidence, but nobody has a method. The lead engineer imposes a troubleshooting discipline: reconstruct the run timeline, reconcile partition contents against manifests, isolate the failing stage, and only then choose repair by rerun, merge correction, or rollback.
:::

## What you need to know

### Reconstruct the timeline first

Troubleshooting starts with the run timeline: schedule trigger, sensor waits, task states, load job identifiers, gate results, and publish moment, all tied to the logical date in question. INFORMATION_SCHEMA job history provides BigQuery job records with query text, bytes, slots, errors, and timing by job identifier. Orchestrator logs provide task attempts and sensor behaviour. Assembling these records answers whether the wrongness entered at landing, transform, load, or publish, before anyone edits code in a panic. Exam stems present symptoms without stage isolation and reward the option that gathers timeline evidence first. Jumping to rerun whole pipelines destroys the evidence and often duplicates the fault. Timeline first, hypothesis second, intervention third.

### Reconcile contents against expectations

Signature checks compare what landed with what the contract expected: manifest row counts, source sums, partition presence for the logical date, and duplicate rates on business keys. A partition holding yesterday rows under today label indicates a date parameter fault. Counts matching with sums differing indicates partial updates or a transform defect. Duplicate keys indicate a retry without idempotency. Each signature points to a stage and a repair class. Reconciliation queries become part of the runbook so night operators run the same checks the engineers designed. The exam language of numbers do not match invites this comparison. Trust, but reconcile with queries, before declaring any stage innocent.

### Isolate stage by stage with lineage

Lineage and staging tables bisect the pipeline. Compare raw landing counts with manifests to clear or convict ingestion. Compare cleaned zone output with expected transforms on sampled keys to test logic. Compare curated partition contents with cleaned inputs to test load and merge behaviour. The first stage where reality diverges from expectation owns the fault. This bisection works because the platform layers from earlier lessons retained evidence at each boundary. Pipelines that transform in memory from source to publish offer no bisect points, which is why layering matters operationally as well as architecturally. Exam options that rerun everything skip isolation. Options that bisect with retained stage outputs find the fault in one pass.

### Repair by class, not by habit

Repairs follow fault class. Late or missing input repaired by waiting or by rerunning the affected logical date after arrival, with idempotent slice overwrites. Duplicate loads repaired by deduplication merge or partition rebuild from cleaned inputs. Logic defects repaired by fixing code, testing on fixtures, then backfilling affected dates into scratch partitions with validation before swap. Schema faults repaired by contract migration and quarantine replay. Each repair ends with reconciliation proving the published number correct, not merely with a green run. Rollback enters when a recent change caused the defect and the prior logic output is still valid. The exam distinguishes these repair paths by fault signature. Match the repair to the isolated stage and fault class.

### Evidence preservation during incidents

Troubleshooting quality depends on evidence surviving the incident. Job history, run logs, staging outputs, and manifests rotate on schedules that may expire during long investigations. Preservation discipline snapshots relevant partitions, exports job history queries, and records dashboard states before repairs overwrite the scene. Change freezes during active investigation prevent well meaning reruns from destroying reproducibility. After-action timelines cite preserved evidence identifiers so reviews reconstruct facts instead of opinions. Exam stems that show teams rerunning first and asking questions later test this discipline through their consequences. Isolation without preserved evidence takes longer each time. The platform supports preservation by retaining run records and stage outputs beyond operational convenience windows, with incident exports as a standard runbook step. Evidence is cheap relative to repeated mystery outages.

Workload isolation during troubleshooting protects the next deadline while the current fault is hunted. Concurrent reruns of a suspect pipeline can exhaust quotas, overwrite evidence partitions, and confuse timeline reconstruction, so operators pause competing backfills and freeze non essential changes touching the affected datasets. Communication discipline matters in parallel: consumers receive a preliminary statement once the fault stage is isolated, not only after full repair, so finance can plan around uncertainty honestly. Evidence exports include query texts and parameters, because logic faults often hide in a changed parameter rather than code. The review afterwards checks whether isolation and communication followed the runbook, not merely whether data recovered. Exam answers that race to rerun may restore numbers while destroying the organisation ability to learn. Sequence the response: preserve, isolate, communicate preliminary findings, repair by class, reconcile, then review. Speed matters, but sequenced speed beats chaotic speed every close cycle.

## How it works in practice

The engineer pulls yesterday job history for the revenue projects, then reconciles the published partition against manifest totals. The query below lists recent load and query jobs with errors for the affected logical date window.

```sql
SELECT
  job_id,
  creation_time,
  user_email,
  state,
  error_result.message AS error_message,
  total_bytes_billed
FROM `region-us`.INFORMATION_SCHEMA.JOBS_BY_PROJECT
WHERE creation_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 2 DAY)
  AND (error_result IS NOT NULL OR state != 'DONE')
ORDER BY creation_time DESC
LIMIT 50
```

History shows the load succeeded while a late corrected supplier file landed after the publish step, so the partition holds pre-correction rows. Isolation clears ingestion and transform logic, convicts sequencing, and the repair reruns only the affected date slice after the corrected file, then reconciles sums before republication. A sensor upgrade enters the backlog so publish waits for the correction manifest. The timeline method turned a mysterious wrong number into a thirty minute, single stage repair.

During the revenue incident, the responding engineer exports job history and snapshots the published partition before any repair begins. The preserved timeline exonerates transform logic and convicts sequencing within the hour, and the review cites exact job identifiers. Rerun repairs then proceed without destroying the evidence trail. The runbook gains an explicit preserve first step for future incidents.

### Comparison

| Fault signature | Stage isolated | Repair class |
| --- | --- | --- |
| Yesterday rows under today label | Scheduling or date parameter | Rerun correct logical date slice |
| Counts right, sums wrong | Transform logic | Fix logic, backfill through scratch |
| Duplicate business keys | Load idempotency | Dedupe merge or partition rebuild |
| Late file after publish | Sequencing and sensors | Rerun slice, add readiness sensor |

Green runs prove execution, not correctness. Reconcile contents, bisect stages, then repair by class.

:::predict A published partition has 18,204 rows against a manifest expectation of 18,200, and all business keys are unique; a dashboard reports a difference of four. Should the team roll back immediately?
Do not roll back from count difference alone. Reconcile manifest semantics and inspect the four extra rows, uniqueness evidence, and filtering rules. A benign manifest convention is possible, but scope error remains possible. Preserve run evidence and apply the documented gate.
:::

:::warning Common pitfalls
- Rerunning the whole pipeline before reading job history evidence.
- Trusting completed status while partition contents diverge.
- Editing logic under pressure with no fixture test or backfill plan.
- Appending corrections without deduplication on business keys.
- Declaring victory on a green rerun without reconciliation sums.
:::

:::exam-lens Exam focus
- Reconstruct run timelines from job history and orchestrator logs.
- Reconcile partition contents against manifests and key checks.
- Bisect stages using retained landing and cleaned outputs.
- Repair by fault class with validated scratch backfills where needed.
:::

## Summary

- Timelines from job history isolate stages before repairs begin.
- Manifest reconciliation signatures point to fault classes.
- Layered evidence enables bisection to the failing stage.
- Repairs match fault class: rerun, dedupe, backfill, or rollback.
- Correctness is proven by reconciliation, not by green status.
