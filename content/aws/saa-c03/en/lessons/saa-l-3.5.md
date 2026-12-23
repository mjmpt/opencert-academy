---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: en
title: "Data ingestion and streaming: Kinesis, Firehose, MSK and ingestion patterns"
summary: "Choose an ingestion pattern, size a stream by both record rate and bytes, and handle a partially successful producer batch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Meter readings overwhelm the database at the start of each minute
Two million meters send readings each minute. A company needs alerts within seconds and a durable copy for later analysis. Today each request opens a connection to a relational database. Workers slow down when many devices report at once. The ticket asks for independent alerting and archival consumers, a way to replay missing work and enough capacity to handle both the record count and the data volume.
:::

## Choose who reads the event and when it must arrive

A batch workload can accept a daily export and process a complete file. A streaming workload needs to act while events are arriving. Give the team separate targets for an alert deadline and an archival destination. Alerting may have seconds to examine each reading. An S3 delivery job can batch multiple events into larger objects if the analysts can wait for the buffer. Store the device ID, event ID and time recorded by the device so consumers can detect repeats and reason about late events.

| Requirement | Service or pattern | What to verify |
|---|---|---|
| Several consumers need independent replay and checkpoints | Kinesis Data Streams or Amazon MSK | Each consumer can resume within the configured retention window |
| Existing producers and consumers use Kafka APIs | Amazon MSK | Message keys, topic and partition plan, consumer group behavior and client compatibility |
| Deliver buffered stream data to an S3 destination | Amazon Data Firehose | Delivery times, format conversion results and failed delivery records |
| Join readings to thresholds and compute a rolling window | A stream processing consumer such as Managed Service for Apache Flink | Output for late and duplicate readings and lateness rules for the window |
| Assign one unit of work to one of many workers | Amazon SQS | Acknowledgement and repeat-safe processing |

Kinesis Data Streams retains data so independent consumers can read it within its retention period. Check whether consumers share read throughput or use enhanced fan-out with its own throughput and cost. Amazon MSK preserves the Kafka protocol and ecosystem for existing applications. Consumer group offsets are part of its replay model. Amazon Data Firehose provides managed delivery to supported destinations and can transform or convert supported data. Keep the stream or another authoritative source for application consumers that need independent replay. Firehose's delivery buffering has different timing from a latency-sensitive consumer reading directly from the stream.

## Size both throughput limits and verify the distribution

Two million records per minute is about 33,333 records per second if submissions are evenly distributed. At 500 bytes per record, this is about 16.7 million bytes per second. In provisioned mode, each shard supports up to 1,000 records per second or 1 MB per second for writes. The record limit calls for at least 34 shards, even though about 17 shards would satisfy only the byte-rate calculation with decimal units. This is a lower bound before capacity for peaks, retries or uneven partition keys. At the top of the minute, if twice the average record rate arrives while data volume remains proportional, the estimate rises to 67 shards for the record limit alone.

A partition key based on the device identifier provides many distinct key values. Check the observed traffic distribution. A single device sending unusually frequently can still place disproportionate demand on its shard. Use a matching identifier to associate events that need related processing, and keep an event timestamp or per-device sequence value so the consumer can recognize out-of-order arrival. AWS documents up to 10 MiB for an individual Kinesis data payload and describes the large-record support as burst capacity. Use the actual sustained write limits and record size distribution to decide how to carry larger samples. On-demand capacity changes the capacity management model, but you still need to account for quotas, hot keys and expected traffic growth.

When measuring capacity, record the average rate and the largest short peak. A service collecting 33,333 readings per second on average can still receive a much larger batch when devices align on one clock boundary. If the device fleet can tolerate it, stagger send times and compare the resulting peak. Keep some capacity unused for a consumer recovering its backlog. Record throttling separately from the age of the oldest unprocessed reading so that a capacity increase on the write path cannot hide a slow alerting application.

## Run the vendor's batch example with training records

The [AWS CLI Kinesis PutRecords example](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples) sends records with different partition keys in one call. This adaptation uses a stream the learner has already created in a sandbox and two disposable meter events. Replace the illustrative stream name and Region. The raw input setting allows the JSON container to carry each record as a string that the CLI sends as binary data.

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

The [AWS producer guide](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html) shows a batch with a mix of successful and failed records. This simulated output uses the same response shape. The first entry succeeded. The second returned a shard throughput error. The response order lets the client map each result to its original input.

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

Retry the failed entry after the applicable backoff, preserving its event ID. A whole-batch retry can produce duplicates of previously accepted records. If the client loses the entire response, the outcome can be uncertain, so consumers should maintain repeat-safe processing by event ID. A later successful record can reach the stream before the retry of an earlier record. Use an ordering design appropriate for requirements that cannot tolerate such reordering.

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "Handle a Kinesis batch that partly succeeded",
  "prompt": "The AWS CLI example returns one sequence number and one throughput error. Decide what to send next and how the consumer should handle repeats.",
  "trademark": "Amazon Kinesis and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001 succeeded and E-002 returned a throughput error. What do you send next?",
      "choices": [
        {"label":"Retry E-002 with the same event ID after backoff","verdict":"best","explain":"The response identifies the failed entry. Keep the event ID stable across attempts.","next":"duplicate"},
        {"label":"Resend both events immediately","verdict":"avoid","explain":"The accepted event can be delivered again and immediate retries can add pressure.","next":"response"}
      ]
    },
    "duplicate": {
      "prompt": "A consumer receives E-002 twice after a network interruption. How should it apply its effect?",
      "choices": [
        {"label":"Check E-002 against the durable processing record","verdict":"best","explain":"A stable event ID lets the consumer detect a repeated delivery before writing another result."},
        {"label":"Treat a second delivery as another device reading","verdict":"avoid","explain":"Repeated delivery can reflect a retry of the original event. Check the event ID before applying it.","next":"duplicate"}
      ]
    }
  }
}
```

## Observe both consumer paths during the peak

Record throttled producer records, the age of data at each alerting consumer and the oldest data that still needs archiving. A successful producer operation does not guarantee both destinations handled its record. Deliver a test window with known IDs through the pipeline. Compare alert results for expected out-of-range readings and count expected IDs at the archive destination. Re-run a subset from a saved consumer position while preventing duplicate alerts. Include a reading after the intended event-time window and make sure the application handles it according to the agreed policy.

Keep access limited to the intended producer and consumer operations. Include durable event status or downstream reconciliation if a destination can reject a record after an upstream success. Set retention and recovery targets so the team can catch up within the available replay window. Record time to alert, time to archived object and replay results separately.

Use a training dataset that includes a reading within range, one beyond the alert threshold and a duplicate event. If the threshold test produces one alert and the archive contains two distinct event IDs, confirm that those IDs correspond to the expected readings. Repeat with a deliberately delayed input. Document whether it updates a previously calculated window or goes into a separate late-record process.

:::exam-lens Check replay, delivery and capacity independently
Use a retained stream when consumers need checkpoints and replay. Use Firehose when delivery to a supported destination is the work to automate. Size a provisioned stream from both records per second and bytes per second, then check skew and peak rates. Inspect each outcome in a batched write.
:::
