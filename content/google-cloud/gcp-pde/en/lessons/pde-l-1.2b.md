---
id: pde-l-1.2b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.2]
lang: en
title: "Exactly once thinking without magic: deduplication, checkpoints and dead letter handling"
summary: "Redelivery after failure makes duplicates a normal case, not an anomaly. Idempotent writes turn at least once delivery into once only effects. Durable state and checkpoints carry streaming jobs across restarts. Deduplication windows must outlast late and replayed data. Dead letter destinations keep bad records visible and repairable."
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "Pub/Sub overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Pub/Sub"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Cloud Dataflow overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Dataflow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A clickstream pipeline publishes events to Pub/Sub and a Dataflow job writes aggregates into BigQuery. After a worker restart the finance dashboard shows revenue events counted twice, and support finds the raw topic also contains a burst of malformed records with no home. The team lead asks for two things: processing that survives restarts without double counting, and a visible place where bad records wait for repair instead of vanishing or blocking the stream for everyone.
:::

## What you need to know

### Delivery is at least once in practice

Distributed messaging and streaming systems deliver messages at least once, because a worker can process a message, crash before acknowledging it, and receive the same message again after redelivery. Pub/Sub acknowledges messages after processing, and unacknowledged messages become eligible for redelivery. Dataflow checkpoints streaming state so a restarting job resumes from saved state rather than replaying the whole stream, but a side effect already written to an external sink cannot be recalled. The design consequence is firm: assume duplicates will arrive, and make the sink tolerate them. Exactly once language in exam options usually refers to exactly once processing of state inside the runner, not a guarantee that an external table received each effect one time. Options that promise end to end exactly once delivery into BigQuery by switching a single setting deserve suspicion. The honest pattern is at least once delivery plus idempotent writes plus deduplication keys, which produces an exactly once effect in the curated data.

### Idempotent sinks and deduplication keys

An idempotent write produces the same result whether it runs once or many times. Partition overwrite loads are naturally idempotent when the partition key identifies the full slice being replaced. Append loads need a business key, such as an event identifier, and a deduplication step that keeps one copy per key. Streaming pipelines often deduplicate in the warehouse with a qualifying row number over the event id, or they merge into a keyed table so a replay updates the same row. The deduplication window must exceed the maximum redelivery and late arrival horizon, or a very late duplicate slips past the window and counts again. Choosing the window is a contract decision with the producer: how long can a worker hold an unacknowledged message, and how late can a device send buffered events. Exam stems that show double counting after a restart expect the idempotent sink or the deduplication key, not a larger worker pool or a faster machine.

### Checkpoints and state recovery

Streaming jobs keep state: running aggregates, session windows, and deduplication caches. Dataflow persists that state so a job update or a worker loss resumes without recomputing from the beginning, as long as the source can be repositioned correctly. Pub/Sub subscriptions retain unacknowledged messages for a retention period, which bounds how far back a restarted consumer can re-read. Backfills exploit the same mechanics deliberately: rerun a date range into a scratch partition, compare, then swap. The reliability failure to avoid is state that exists only in worker memory, such as a deduplication set held in a local variable. That design double counts after every restart and looks correct in small tests. When a stem mentions job restarts, deployments, or autoscaling churn, ask where the state lives. Durable state plus idempotent sinks survives restarts. In memory state does not.

### Dead letter handling for bad records

Some records will always be malformed: a schema change upstream, a truncated file, or a poison message that fails every attempt. Dead letter handling routes those records to a separate topic, bucket, or table with the error attached, so the main flow continues and a human or a repair job can fix and replay them. Pub/Sub supports dead letter topics on subscriptions, and batch pipelines commonly land rejected rows in a quarantine dataset with a reason column. The key properties are visibility and replayability. Visibility means an alert fires on dead letter growth, because a silent quarantine is a silent data loss. Replayability means the original payload survives intact beside the error, so a corrected job can reprocess it after the upstream fix. Options that drop invalid records, crash the whole job on one bad record, or retry a poison message forever all fail the fidelity objective in different ways.

### Ordering, replay windows, and late evidence

Exactly once effects also depend on time. Deduplication windows must cover the maximum plausible redelivery interval, the subscription retention period, and device buffering behaviour, or a legitimately replayed event arriving after the window counts twice. Ordering keys in Pub/Sub preserve sequence for related messages, which matters when updates to one entity must apply in order even while unrelated entities proceed in parallel. Replay design states the window explicitly: events older than the dedupe horizon enter a correction flow with manual reconciliation instead of silently joining aggregates. Late evidence handling differs by consumer as well, because dashboards may accept corrections while closed finance periods require reopening approval. Exam options that set a one hour dedupe window for devices that buffer offline for a day fail on arithmetic the stem provides. Compute the horizon from producer behaviour, state it in the contract, and align subscription retention and quarantine replay windows with the same number.

## How it works in practice

The engineer adds an event identifier deduplication step before the curated aggregate and moves malformed records to a dead letter Pub/Sub topic with an alert on its depth. The SQL below builds the deduplicated click table from the raw landing table for one day partition.

```sql
CREATE OR REPLACE TABLE `data-prod-01.curated.clicks_deduped`
PARTITION BY event_date AS
SELECT * EXCEPT (rn)
FROM (
  SELECT *,
    DATE(event_ts) AS event_date,
    ROW_NUMBER() OVER (PARTITION BY event_id ORDER BY ingest_ts) AS rn
  FROM `data-prod-01.raw.clicks`
  WHERE DATE(event_ts) = DATE '2026-12-09'
)
WHERE rn = 1
```

After the change, a worker restart replays messages, the deduplication step keeps one row per event identifier, and the revenue aggregate matches the source count. Malformed records land in the dead letter topic with their parse error, the alert fires when the topic grows, and the repaired records replay through the same job after the producer fixes its schema. The pipeline now tolerates the delivery behavior it actually has, instead of the behavior the team wished for.

Measuring real device behaviour, the team finds p99 offline buffering at six hours and a maximum redelivery age of two hours. The dedupe window moves to twenty four hours, subscription retention extends to match, and events older than that route to the correction queue with an alert. A backlog replay after the tunnel incident now dedupes cleanly, including messages redelivered twice. The contract with the producer records the horizon in writing, so a future app change that buffers longer becomes a contract negotiation before it becomes a counting incident.

### Comparison

| Mechanism | Guarantee it supports | Limit to remember |
| --- | --- | --- |
| Acknowledgement after processing | Redelivery until success | Duplicates after a crash are normal |
| Idempotent partition overwrite | Safe replay of a whole slice | Slice key must cover the whole write |
| Deduplication by event id | One curated row per event | Window must cover late arrivals |
| Dead letter topic | Bad records wait visibly for repair | Needs alerts and a replay path |

When a stem promises exactly once into an external sink with no idempotency mentioned, treat the promise as the trap and look for the deduplication design.

```oca-lab
{
  "id": "pde12b-idempotent-replay",
  "type": "branch",
  "title": "Handle a replayed payment event",
  "prompt": "A restarted worker delivered a payment event twice. Both deliveries contain transaction key txn-8841, and the sink has a unique constraint on that key. Choose the recovery behavior and then confirm replay safety.",
  "start": "write",
  "nodes": {
    "write": {
      "prompt": "A restarted worker delivered a payment event twice. Both deliveries contain transaction key txn-8841, and the sink has a unique constraint on that key. Choose the recovery behavior and then confirm replay safety.",
      "choices": [
        {
          "label": "Discard every event with an amount and timestamp matching a previous event.",
          "verdict": "avoid",
          "outcome": "A weak fingerprint can merge distinct payments",
          "explain": "Two valid payments can share amount and timestamp. The supplied stable transaction key is stronger evidence and should define identity."
        },
        {
          "label": "Write using txn-8841 as an idempotency key, treating a matching existing record as the same logical event.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The repeated delivery converges safely",
          "explain": "The stable transaction key distinguishes a replay from a new payment. A conflict-safe write lets retries complete without creating a second logical record."
        }
      ]
    },
    "verify": {
      "prompt": "The replay completes without a second row. What should the operator verify before closing the incident?",
      "choices": [
        {
          "label": "Mark the incident resolved from the worker success metric alone.",
          "verdict": "avoid",
          "outcome": "A successful retry does not prove sink correctness",
          "explain": "The metric reports processing progress, not the final business invariant. Confirm the stored key and a distinct event before closing."
        },
        {
          "label": "Check the sink has one row for txn-8841, inspect the worker checkpoint and retry outcome, and confirm a separate valid transaction is still accepted.",
          "verdict": "best",
          "outcome": "Replay and new-event behavior are both evidenced",
          "explain": "One row confirms the duplicate did not create a second logical payment. A distinct transaction check guards against overbroad deduplication."
        }
      ]
    }
  }
}
```

:::predict A payment event was delivered twice after a worker restart. Both copies carry the same stable transaction identifier, and the destination has a unique key on that identifier. What should the pipeline do on replay?
Use the stable identifier as the idempotency key and make the destination write an upsert or conflict-safe operation. Replaying the event should converge on one logical transaction. A checkpoint alone cannot guarantee that an external side effect happened exactly once, and dropping every repeated payload without comparing identifiers could discard a legitimate later transaction.
:::

:::warning Common pitfalls
- Holding deduplication state only in worker memory, which resets on restart.
- Setting a dedupe window shorter than the real late arrival horizon.
- Retrying a poison record forever until it blocks its ordering key or partition.
- Quarantining bad records with no alert, turning repair into silent loss.
- Believing a runner setting alone makes external writes exactly once.
:::

:::exam-lens Exam focus
- Assume at least once delivery and design idempotent sinks.
- Keep streaming state durable so restarts resume cleanly.
- Choose dedupe keys and windows from the producer contract.
- Route poison records to a monitored, replayable dead letter destination.
:::

## Summary

- Redelivery after failure makes duplicates a normal case, not an anomaly.
- Idempotent writes turn at least once delivery into once only effects.
- Durable state and checkpoints carry streaming jobs across restarts.
- Deduplication windows must outlast late and replayed data.
- Dead letter destinations keep bad records visible and repairable.
