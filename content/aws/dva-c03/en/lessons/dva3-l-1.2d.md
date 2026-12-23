---
id: dva3-l-1.2d
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.2]
lang: en
title: "Processing data in near real time with Lambda event sources"
summary: Event source mappings for SQS, Kinesis and DynamoDB Streams, batch size and window, event filtering, error controls, and Lambda for S3 and API events.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventsourcemapping.html
    title: "How Lambda processes records from stream and queue-based event sources"
    checked: 2026-12-13
    expect: ["event source mapping", "batch"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html
    title: "Using Lambda with Amazon SQS"
    checked: 2026-12-13
    expect: ["visibility timeout", "batch size", "maximum concurrency"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-kinesis.html
    title: "Using Lambda with Amazon Kinesis Data Streams"
    checked: 2026-12-13
    expect: ["shard", "parallelization factor"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-ddb.html
    title: "Using Lambda with Amazon DynamoDB"
    checked: 2026-12-13
    expect: ["trim_horizon"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventfiltering.html
    title: "Control which events Lambda sends to your function"
    checked: 2026-12-13
    expect: ["filter"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief One bad SQS record forces retries across the entire Lambda batch
A payments team keeps every card transaction in a DynamoDB table and wants a fraud check within seconds of each write, without adding code to the payment service. A second feed from a Kinesis stream carries web clickstream events that must be summarized once per minute. A third queue holds image jobs that must not overload a downstream API. All three can be solved with Lambda **event source mappings**, but each source has different batching, ordering and error rules.
:::

## Configure event source mappings for SQS, Kinesis, and DynamoDB Streams

### What an event source mapping is

An **event source mapping (ESM)** is a Lambda resource that **reads from a source for you** and invokes your function with batches. You do not write a polling loop. Lambda polls the source (SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka and others), builds a batch, invokes the function synchronously with that batch, and, on success, deletes the messages or advances the position. The execution role must be allowed to read from the source (for example `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes` or the Kinesis read actions).

Because the ESM invokes the function synchronously, an error is returned to the poller, and the poller decides on retries. Hence the source-specific behavior below.

### Common settings

- **Batch size**: the maximum number of records sent in one invocation. A larger batch reduces invocation count and cost, but one failing record can affect more records, and the payload must stay within the invocation size limit (6 MB for synchronous payloads).
- **Batching window** (`MaximumBatchingWindowInSeconds`): how long Lambda gathers records before invoking, to build larger batches from slow sources. A longer window means fewer invocations and more latency.
- **Filter criteria**: a JSON pattern, like an EventBridge pattern, that selects which records invoke the function. Records that do not match are dropped (for queues, deleted) without an invocation, saving cost.
- **On-failure destination**, **maximum retry attempts** and **maximum record age** for streams.

### SQS as an event source

Lambda scales the number of pollers with the queue depth. The function must be able to process a batch inside the queue's visibility timeout, so set the visibility timeout above the function timeout. If the function fails, the whole batch becomes visible again (use partial batch responses to limit it), and messages exceeding `maxReceiveCount` go to the queue's DLQ.

**Maximum concurrency** on the mapping limits how many concurrent invocations one SQS source can drive. Use it to protect a downstream system without lowering the whole function's reserved concurrency. Standard queues give at-least-once delivery, so handlers must be idempotent. With FIFO queues Lambda processes messages of one message group in order.

### Kinesis and DynamoDB Streams as event sources

Streams are ordered per shard. Lambda reads each shard, one batch at a time, in order. Therefore:

- A failing batch **blocks that shard**: Lambda retries the same records until they succeed or expire from the stream. A single poison record can delay everything behind it.
- Controls to bound the damage: **maximum retry attempts**, **maximum record age**, **bisect batch on function error** (splits a failing batch in two to isolate the bad record), **partial batch response** (report the first failed sequence number), and an **on-failure destination** (an SQS queue or SNS topic that receives metadata about the failed batch so you can fetch the records from the stream).
- **Parallelization factor** (1 to 10) processes more than one batch per shard concurrently, still keeping order per partition key.
- **Starting position**: `TRIM_HORIZON` (from the oldest record), `LATEST` (new records only) or `AT_TIMESTAMP` (Kinesis).
- **Tumbling windows** let Lambda aggregate across invocations for a fixed window (for example, counts per minute) by passing state between batches.

DynamoDB Streams records changes to a table (the stream view type picks `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE` or `NEW_AND_OLD_IMAGES`). Enable the stream on the table, then create the ESM on the stream ARN.

### Other triggers for near real-time work

- **Amazon S3 event notifications** invoke a function asynchronously when an object is created or removed. A prefix and suffix filter limits which keys fire.
- **API Gateway** and **ALB** call functions synchronously.
- **EventBridge** and **SNS** call asynchronously.

### Choosing

| Source | Order | Poison record effect | Typical use |
|---|---|---|---|
| SQS standard | None | Batch returns, then DLQ after `maxReceiveCount` | Work queues, buffering |
| SQS FIFO | Per message group | Blocks the message group | Ordered business events |
| Kinesis | Per shard | Blocks the shard until fixed or expired | Clickstream, telemetry |
| DynamoDB Streams | Per item key | Blocks the shard | Change data capture, audit, triggers |
| S3, SNS, EventBridge | None | Retried by Lambda, then DLQ or destination | Event reaction |

**Expecting ordering from a standard queue.**

## Enable partial batch response reporting to isolate poison records

Create the mapping for the fraud check, keeping only inserts and large amounts:

```bash
aws lambda create-event-source-mapping \
  --function-name fraud-check \
  --event-source-arn arn:aws:dynamodb:eu-west-1:111122223333:table/Payments/stream/2026-11-01T00:00:00.000 \
  --starting-position LATEST \
  --batch-size 100 \
  --maximum-batching-window-in-seconds 2 \
  --maximum-retry-attempts 3 \
  --maximum-record-age-in-seconds 3600 \
  --bisect-batch-on-function-error \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:fraud-failed"}}' \
  --filter-criteria '{"Filters":[{"Pattern":"{\"eventName\":[\"INSERT\"],\"dynamodb\":{\"NewImage\":{\"amount\":{\"N\":[{\"numeric\":[\">\",1000]}]}}}}"}]}'
```

The handler for a stream batch:

```python
def handler(event, context):
    for rec in event["Records"]:
        if rec["eventName"] != "INSERT":
            continue
        image = rec["dynamodb"]["NewImage"]          # DynamoDB JSON, values typed
        amount = int(image["amount"]["N"])
        check(image["paymentId"]["S"], amount)
    return {"batchItemFailures": []}
```

If `check` raises for one record, the function fails, Lambda retries up to 3 times, bisects the batch to isolate the poison record, and if it still fails sends metadata to the failure queue. After that the shard moves on, so one bad payment does not stall fraud detection forever.

For the SQS image jobs, cap the pressure on the downstream API:

```bash
aws lambda create-event-source-mapping --function-name image-job \
  --event-source-arn arn:aws:sqs:eu-west-1:111122223333:image-jobs \
  --batch-size 10 \
  --scaling-config MaximumConcurrency=5 \
  --function-response-types ReportBatchItemFailures
```

For the minute-by-minute clickstream summary, use a Kinesis mapping with a tumbling window of 60 seconds. The invocation receives the running `state` from the previous batch, adds to it, and on the final invocation of the window returns the totals. Keep the state small, because it has a size limit.

:::predict How do you prevent one malformed SQS message from causing nine healthy messages in the same Lambda batch to be reprocessed?
Enable ReportBatchItemFailures on the event source mapping and return only the failed message identifiers in batchItemFailures.
:::

:::warning Avoid throwing an unhandled error for one invalid message in a batch
- **Visibility timeout lower than function timeout** on SQS: messages are processed twice.
- **Not using partial batch response**, so one bad record repeats the whole batch.
- **Letting a poison record block a stream shard** with infinite retries. Set maximum retry attempts and record age, and an on-failure destination.
- **Huge batch size with a slow function**: a timeout loses the whole batch and retries it. Match batch size to processing time.
- **Forgetting stream retention.** If the function is down longer than retention (24 hours by default for Kinesis), records are lost before it can read them.
- **Reading DynamoDB JSON as plain JSON.** Stream records use typed values such as `{"N": "5"}`. Use the SDK's deserializer.
:::

:::exam-lens Match batch size, window, and error-handling options to each source
- Explain an event source mapping: Lambda polls, batches, invokes synchronously, and handles delete or checkpoint.
- Tune batch size and batching window, and use filter criteria to avoid needless invocations.
- Choose the right error controls for queues (visibility timeout, DLQ, partial batch) and streams (retry limit, record age, bisect, on-failure destination).
- Limit downstream pressure with maximum concurrency or reserved concurrency.
- Pick the trigger type for S3, API, stream and queue scenarios.

Key takeaways:

- An event source mapping lets Lambda read from SQS, Kinesis, DynamoDB Streams and more, and call your function with batches.
- Batch size, batching window and filters trade latency against cost and invocation count.
- Queues retry through visibility timeout and a DLQ. Streams retry in order and can block a shard, so set retry limits, bisect and an on-failure destination.
- Partial batch responses avoid repeating successful records.
- Maximum concurrency and reserved concurrency protect downstream systems.
:::
