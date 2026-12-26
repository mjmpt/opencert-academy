---
id: awsdeng-l-001
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-1
lang: en
title: Choose a reliable ingestion path for live telemetry
summary: Compare direct stream consumption with managed delivery and design for retries, duplicates, and replay.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
  title: What is Amazon Kinesis Data Streams? (AWS)
  checked: '2026-12-13'
  expect:
  - collect and process large streams of data records in real time
- url: https://docs.aws.amazon.com/streams/latest/dev/kinesis-record-processor-duplicates.html
  title: Handle duplicate records (AWS)
  checked: '2026-12-13'
  expect:
  - producer retries and consumer retries
  - Your application must anticipate and appropriately handle processing individual records multiple times
- url: https://docs.aws.amazon.com/firehose/latest/dev/basic-deliver.html
  title: Understand data delivery in Amazon Data Firehose (AWS)
  checked: '2026-12-13'
  expect:
  - automatically delivered to your chosen destination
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
A regional grocery delivery company receives order events from mobile apps and checkout services. Operations needs a near-real-time count of delayed orders, while the analytics team needs a durable history for later correction and reporting. The current service writes local files and uploads them every hour, so a failed host can leave gaps that are difficult to identify.
:::

## What you need to know

### Batch and streaming are different operating choices

Batch ingestion collects records for a bounded run. A daily export from a billing system is a batch even if it is split into many files. The consumer can validate the complete delivery, process it, and publish a result when the run finishes. This pattern suits sources that already produce files, tolerate delay, or need a whole-period consistency check.

Streaming ingestion handles an ongoing sequence of records. A stream is useful when the business needs updates while events are still arriving, or when several consumers need to react independently. Amazon Kinesis Data Streams accepts records continuously and lets applications read them. AWS documents infrastructure logs, application logs, feeds, and clickstream as typical inputs. Streaming does not mean every downstream result is instantaneous. Consumer lag, transformation time, destination capacity, and delivery buffers all contribute to end-to-end delay.

Start with the business freshness target. “Within five minutes” is different from “as soon as possible,” and neither automatically requires a custom consumer. List source rate, burst behavior, ordering needs, number of independent readers, replay horizon, file-size needs, and destination format. A managed delivery service can reduce consumer operations when records mainly need to reach a destination. A stream gives teams a shared retained event source when multiple readers must process independently or when custom processing is required.

### Select a stream or managed delivery

Kinesis Data Streams is an event stream from which processing applications read records. The producer writes records, and consumer applications perform their own logic. Two applications can consume the same stream for different purposes, such as a live aggregate and an archive. That separation prevents a dashboard consumer from owning the only copy of the input. It also means the team must operate or configure consumers and understand how their checkpoints and retries behave.

Amazon Data Firehose is a managed delivery path. A producer sends data to a Firehose delivery stream, and Firehose delivers it to a configured destination. For an S3 destination it combines incoming records according to buffering configuration and writes S3 objects. This helps produce analytics-sized files without building a custom consumer that batches and uploads them. The destination and transformation needs determine whether Firehose is suitable. It is not a general replacement for a stream when several applications need independent event processing.

The services can also work together. A Firehose delivery stream can use a Kinesis data stream as its source and deliver records onward. This preserves a stream for other readers while using managed delivery for a landing destination. Decide whether that extra component solves an actual consumer or retention requirement. Every additional hop adds configuration, permissions, metrics, and failure handling to the runbook.

### Delivery semantics require defensive consumers

Do not assume a record is processed exactly once just because a service accepted it. A producer can time out after sending a request but before it receives an acknowledgment. Retrying may create a second record. A consumer can also restart from its last checkpoint after doing work but before checkpointing, so it may process the same records again. AWS calls out both producer and consumer retries for Kinesis Data Streams.

Design side effects to be idempotent where possible. Give each business event a stable identifier, such as an order event ID, and make the destination write an upsert or conditional operation keyed by that identifier. If an aggregate is recomputed from a window, define how that window is replaced. If output is written as files, use deterministic partitioning and naming only when it is safe for a retry to replace the same result. A unique filename for every attempt can preserve duplicates that the consumer intended to suppress.

Keep raw records long enough to investigate and replay within the retention and storage design chosen for the workload. Separate raw landing data from curated output when auditability or correction matters. Record schema version, event time, producer identity, and a stable event key where the source can supply them. Do not treat arrival time as event time without a business decision. Late events can otherwise land in a different reporting interval from the one the source intended.

### Buffering is a latency and file-size tradeoff

Firehose buffers before delivery. Larger or longer buffers can produce fewer, larger S3 objects, which can be easier for downstream analytics to scan. Smaller buffers can reduce delivery delay but create more objects and more downstream file-management work. Destination-specific constraints matter, and AWS recommends checking the destination guidance rather than selecting a universal setting. Data freshness metrics help show whether delivery is falling behind.

| Requirement | Kinesis Data Streams | Amazon Data Firehose |
|---|---|---|
| Several independent readers | Natural fit for multiple applications reading a stream | One configured destination per delivery stream |
| Custom event processing | Consumer applications own processing logic | Optional managed processing before delivery, within supported flow |
| S3 file creation | Consumer must batch and write objects | Buffers records and delivers S3 objects |
| Operational focus | Consumer scaling, checkpoints, and duplicate-safe effects | Destination configuration, buffering, delivery errors, and freshness |
| Replay and independent use | Retained stream records can be read by applications within configured retention | Use source and backup or landing design appropriate to the destination |

## How it works in practice

The grocery company chooses a stream because both alerting and archival consumers need the same events. Each producer emits a compact event with a stable key and event timestamp. The archive path uses Firehose with the stream as its source and S3 as its destination. The alert consumer writes current order state using the order ID as a key.

An event might look like this:

```json
{
  "event_id": "evt-84e2",
  "order_id": "ord-7721",
  "event_type": "courier_assigned",
  "event_time": "2026-12-13T10:42:18Z",
  "schema_version": 3
}
```

The producer retries a timed-out request only according to its client policy, but the consumer still treats duplicates as possible. The alert consumer stores the last applied event identifier or uses a conditional update that prevents an older transition from overwriting a newer one. The archival consumer retains raw events so an analytics correction can be rebuilt separately.

The on-call runbook checks three distinct signals: whether producers can write, whether the stream has records available to read, and whether destination delivery freshness is increasing. A green producer metric does not prove that S3 objects are current. If the destination cannot accept delivery, operators inspect delivery errors and backlog indicators before changing buffer settings. They avoid deleting the source stream or shortening retention while records remain unprocessed.

Before go-live, test an interrupted consumer and a destination outage in a nonproduction account. Confirm that retry behavior does not duplicate business effects, that raw data remains available for the intended recovery period, and that alerts distinguish a quiet source from a blocked destination. Document who can replay data and how a replay avoids contaminating current aggregates.

:::predict A checkout event reaches the order dashboard in seconds. A new consumer needs yesterday's events to rebuild a projection. Does the dashboard latency establish that a replay is possible?
Check how far back the retained stream or archive reaches and how the consumer selects its starting position. Test a known order across that boundary. Fast delivery alone says nothing about recovery history.
:::

:::warning Common pitfalls
- **Calling every frequent file feed streaming.** Choose based on freshness, replay, and reader requirements, not on how often a file arrives.
- **Assuming successful ingestion means successful delivery.** Monitor producer writes, consumer progress, and destination freshness separately.
- **Building non-idempotent side effects.** Retries can repeat work; key writes by stable business identifiers.
- **Using unique output names for every retry.** That can preserve duplicate results; define replacement or deduplication behavior.
- **Reducing buffers without checking analytics impact.** Smaller objects may lower delay but increase file counts and scan overhead.
- **Treating a stream as permanent archival storage.** Set an explicit retention and raw-data landing plan for required replay and audit needs.
:::

:::exam-lens Exam focus
- Match batch or streaming ingestion to freshness and source characteristics.
- Distinguish a shared event stream from managed delivery to a destination.
- Recognize why producer and consumer retries can create duplicate processing.
- Choose stable event keys and idempotent destination behavior.
- Evaluate buffering against latency, object size, and destination capacity.
:::

## Summary

- Batch ingestion processes bounded deliveries; streaming handles ongoing records.
- Kinesis Data Streams supports independent consumer applications.
- Firehose manages delivery and buffers records before writing to destinations such as S3.
- Accepted records can still be processed more than once after retries.
- Stable identifiers and idempotent effects make retries safer.
- Monitor each pipeline stage and preserve a deliberate replay path.
