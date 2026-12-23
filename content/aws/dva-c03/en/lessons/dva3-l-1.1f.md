---
id: dva3-l-1.1f
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.1]
lang: en
title: "Streaming data with Amazon Kinesis Data Streams"
summary: Shards, partition keys, producers and consumers, throttling and hot shards, and how streams differ from queues.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/key-concepts.html
    title: "Amazon Kinesis Data Streams terminology and concepts"
    checked: 2026-12-13
    expect: ["shard", "partition key", "sequence number"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Quotas and limits (Amazon Kinesis Data Streams)"
    checked: 2026-12-13
    expect: ["1 mb", "2 mb", "1,000 records"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-13
    expect: ["kinesis data streams"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Clickstream spike overwhelms a single Kinesis shard
A fleet-tracking company receives a GPS position every few seconds from 20,000 trucks. The dashboard must show positions with a delay of a few seconds, the billing job needs the same data an hour later, and the anomaly detector wants to replay yesterday's data after a bug fix. A queue would hand each message to one consumer and delete it. The team needs a stream: ordered records that several consumers can read independently and replay. You will use Amazon Kinesis Data Streams.
:::

## Model Kinesis shards, partition keys, retention, and ordering

### Stream, shard and record

Amazon Kinesis Data Streams is a managed service for ingesting and processing real-time data records in order. The basic terms:

- **Data record**: the unit of data, made of a **partition key**, a **sequence number** and a data blob.
- **Stream**: a set of shards.
- **Shard**: a uniquely identified sequence of records and the unit of capacity. A stream is as fast as the shards it has.
- **Partition key**: a string you choose when you write. Kinesis hashes it to decide which shard receives the record. Records with the same key go to the same shard, which preserves their order.
- **Sequence number**: assigned by Kinesis to each record within a shard, increasing over time.

The ordering guarantee is per shard, so per partition key. There is no global order across shards.

### Capacity and quotas

In provisioned mode, each shard supports writes of up to 1 MB per second and up to 1,000 records per second, and reads of up to 2 MB per second in total across the consumers that share that throughput. Record data is limited in size per record (see the limits page for the current value). Retention defaults to 24 hours and can be extended up to 365 days. A consumer that falls behind can still read, as long as it catches up inside the retention window.

There are two **capacity modes**:

| Mode | How it scales | Use when |
|---|---|---|
| **Provisioned** | You choose the number of shards and change it by resharding | Predictable traffic, cost control |
| **On-demand** | Kinesis scales capacity automatically | Unpredictable or spiky traffic, no capacity planning |

### Producers

A producer writes records with `PutRecord` (one) or `PutRecords` (up to 500 per call). The **Kinesis Producer Library (KPL)** batches and retries for high throughput, the **Kinesis Agent** ships log files, and AWS services can write to a stream too. `PutRecords` can **partially fail**: the response has a `FailedRecordCount` and per-record errors that you must retry.

If a producer exceeds a shard's limits it receives `ProvisionedThroughputExceededException`. The causes are either too few shards or, more often, a **hot shard**: many records share the same partition key (or a few keys) so one shard takes almost all the traffic while others are idle. Fix by choosing a **high-cardinality partition key** (for example the truck id rather than the fleet id) so records spread evenly, and retry with backoff.

### Consumers

Ways to read:

- **Lambda event source mapping**: the easiest. Lambda polls each shard and invokes your function with a batch of records (see the Lambda stream lesson).
- **Kinesis Client Library (KCL)**: a library for custom applications that distributes shards among workers, tracks progress with **checkpoints** in a DynamoDB table and handles resharding.
- **Direct API** with `GetRecords` and a **shard iterator** that points to where to start: `TRIM_HORIZON` (oldest record), `LATEST`, `AT_TIMESTAMP`, or `AT_SEQUENCE_NUMBER`.
- **Enhanced fan-out**: each registered consumer gets its own dedicated 2 MB per second per shard through push delivery, so several consumers do not compete for the shared read throughput.

Reading does not delete anything. Each consumer keeps its own position (checkpoint). That is the key difference from a queue.

### Kinesis Data Streams versus SQS

| | Kinesis Data Streams | SQS |
|---|---|---|
| Model | Ordered log that consumers read | Queue of messages that consumers delete |
| Consumers | Many independent consumers read the same data | One consumer handles each message |
| Replay | Yes, within retention | No, deleted when processed |
| Ordering | Per shard (partition key) | FIFO queues per message group |
| Scaling unit | Shard (or on-demand) | Automatic |

Related services: **Amazon Data Firehose** delivers streaming data to S3, Redshift, OpenSearch and others with little code, and **Amazon Managed Service for Apache Flink** runs analytics on streams.

**Assuming exactly-once.** Producer retries can write duplicates and consumers can re-read after a failure. Make processing idempotent.

## Scale shard throughput and prevent hot partition keys

Create a stream with two shards and write a record with the AWS CLI v2:

```bash
aws kinesis create-stream --stream-name truck-gps --shard-count 2

aws kinesis put-record --stream-name truck-gps \
  --partition-key truck-0417 \
  --data "$(echo '{"lat":59.33,"lon":18.06}' | base64)"
```

Or use on-demand mode:

```bash
aws kinesis create-stream --stream-name truck-gps \
  --stream-mode-details StreamMode=ON_DEMAND
```

A Python producer that batches and handles partial failure:

```python
import json, time, boto3

kinesis = boto3.client("kinesis")

def send(positions):
    records = [{"Data": json.dumps(p).encode(), "PartitionKey": p["truckId"]}
               for p in positions]
    delay = 0.1
    while records:
        resp = kinesis.put_records(StreamName="truck-gps", Records=records)
        if resp["FailedRecordCount"] == 0:
            return
        # keep only the failed records, in the same order
        records = [r for r, res in zip(records, resp["Records"]) if "ErrorCode" in res]
        time.sleep(delay)
        delay = min(delay * 2, 3)
```

The partition key is `truckId`: 20,000 distinct keys spread over all shards, and each truck's points stay in order. If the team had used `"fleet-1"` as the key, one shard would absorb everything and throttle.

The dashboard consumer is a Lambda function with an event source mapping. The billing job uses a second consumer. The anomaly detector reads from `TRIM_HORIZON` or `AT_TIMESTAMP` to replay yesterday's data. None of them affects the others. If the dashboard consumer is slow, enhanced fan-out gives it its own read throughput so it does not slow the others down.

When a batch contains a poison record that makes a consumer fail, a stream consumer may be **blocked on that shard** because it retries the same batch, in order, until it succeeds or the record expires. Lambda lets you bound this with maximum record age, retry attempts, bisecting the batch on error and an on-failure destination (covered in the Lambda lessons).

:::predict Multiple independent analytics apps must replay the last 24 hours of ordered click events. Does SQS or Kinesis Data Streams fit better?
Amazon Kinesis Data Streams fits better because it preserves ordering per partition key and lets multiple consumers read and replay retained records.
:::

:::warning Avoid static partition keys that concentrate writes on one shard
- **Low-cardinality partition key.** One hot shard, throttling and idle capacity elsewhere. Pick a key with many evenly used values.
- **Expecting global ordering.** Order is only per shard. If order matters across entities, use one key per ordering domain.
- **Ignoring `FailedRecordCount`.** `PutRecords` returns success for the call while some records failed. Retry those only.
- **Using Kinesis where SQS fits.** If you only need to hand each message to one worker and delete it, a queue is simpler and cheaper.
- **Letting consumers lag beyond retention.** Records expire after 24 hours by default. Raise retention or fix the consumer.
- **Several consumers on shared throughput.** They split 2 MB per second per shard. Use enhanced fan-out when you have more than a couple.
:::

:::exam-lens Compare Kinesis Data Streams with SQS for replayable streams
- Choose a stream over a queue when you need ordered records, multiple independent consumers or replay.
- Diagnose `ProvisionedThroughputExceededException` as a hot shard or too few shards, and fix with a better partition key, more shards or on-demand mode.
- Use shard iterator types to start from the right place, and enhanced fan-out for dedicated throughput.
- Handle partial failures in `PutRecords`.
- Match services: Firehose for delivery to stores, Flink for stream analytics, Lambda for simple processing.

Key takeaways:

- A stream is a set of shards. Records with the same partition key go to the same shard, in order.
- In provisioned mode, a shard takes 1 MB and 1,000 records per second in and gives 2 MB per second out. Retention is 24 hours by default and up to 365 days.
- Provisioned mode needs shard planning, on-demand mode scales for you.
- Consumers keep their own position and can replay. Enhanced fan-out gives each its own throughput.
- Use high-cardinality partition keys and retry only the failed records of `PutRecords`.
:::
