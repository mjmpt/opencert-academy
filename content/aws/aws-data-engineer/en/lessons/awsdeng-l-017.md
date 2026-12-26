---
id: awsdeng-l-017
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-1
lang: en
title: Start data processing from reliable arrival events
summary: Use AWS Glue workflows and EventBridge to respond to arriving data while designing for duplicate and missed
  events.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/starting-workflow-eventbridge.html
  title: Starting a workflow with an EventBridge event
  checked: '2026-12-13'
  expect:
  - AWS Glue does not provide guaranteed delivery of EventBridge messages
  - You must manage idempotency based on your use case
- url: https://docs.aws.amazon.com/glue/latest/dg/workflows_overview.html
  title: Overview of workflows in AWS Glue
  checked: '2026-12-13'
  expect:
  - Any EventBridge event type can start a workflow
  - maximum number of concurrent workflow runs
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
A regional insurer receives claim extracts from several partner systems at unpredictable times. The on-call team currently checks an S3 prefix by hand and starts a crawler and ETL job, so late files delay the morning report. The data platform team needs arrival-driven processing with a clear duplicate-handling plan.
:::

## What you need to know

### Events are signals, not a transaction

An event-driven workflow reacts to a signal that something happened. Amazon EventBridge rules match events and route them to targets. AWS Glue workflows can consume EventBridge events through an event start trigger, which suits irregular arrivals better than polling or a fixed schedule. A scheduled trigger remains useful when the business defines a clock time, even if no new object arrived. An on-demand trigger suits controlled backfills and operator initiated runs. These start mechanisms solve different timing needs; choosing one does not remove the need to validate the input.

### Construct the arrival path

For S3 object API events, AWS documentation describes enabling CloudTrail data events and delivering them to EventBridge. A rule can match the S3 source, the CloudTrail event detail type, the PutObject event name, and a specific bucket. The EventBridge target is the Glue workflow ARN and uses a role that permits EventBridge to start that target. The Glue trigger then names the jobs or crawlers to begin. Keep the bucket and event pattern narrow. A rule that accepts every event from a busy account can start expensive work for unrelated objects.

### Batching and workflow state

A Glue event trigger can start on one event or wait for a batch condition. BatchSize is required when you configure a batch; BatchWindow is optional. AWS documents a default maximum window of 900 seconds when omitted. Batching trades response time for fewer workflow starts and can group a partner’s multipart delivery pattern, but a quiet feed can wait for the window. Glue workflows also support a configured maximum number of concurrent runs. Set concurrency with the downstream capacity and report freshness target in mind.

### Duplicate delivery and idempotency

AWS explicitly warns that Glue does not guarantee delivery of EventBridge messages and does not deduplicate duplicates. Therefore an event is not a once-only work contract. Design the processing unit around a stable business key such as source system, object key, version identifier, and ingestion date. Record completed work in a durable manifest or destination metadata. Before writing a partition, decide whether a retry should replace the same partition, append a new version, or stop for review. A retry should not silently double financial totals.

### Failure and recovery boundaries

A workflow graph helps operators see which job or crawler failed, but it does not make the entire pipeline an atomic transaction. Earlier nodes may have completed before a later node fails. Document which outputs are safe to reuse and which must be rebuilt. A rerun should be based on the failed stage and idempotency behavior, not on the assumption that all preceding work was rolled back. Keep raw input immutable when possible so a corrected transform can be replayed against a known source object.

## How it works in practice

### Worked sequence

For the insurer, define a dedicated raw bucket prefix for finalized partner extracts. Configure an S3 data event trail and an EventBridge rule matching only the relevant bucket and PutObject calls. Create a Glue workflow with an event trigger that starts validation first, then a crawler or schema registration step only when validation succeeds, and finally the transform job. If partners publish many small objects, select an event batch size and window consistent with the report freshness objective. Set a maximum concurrent workflow count so overlapping arrivals cannot overwhelm the target system. Use a manifest keyed by partner and object version; the transform checks the manifest before committing the output. Test the rule disabled with representative event samples, inspect the target association and workflow graph, then enable it during a monitored change window. For a missed or malformed event, operators can use an on-demand backfill path that invokes the same validation and idempotent transform logic.

### Event match example

The pattern below is intentionally narrow. Adapt account and bucket conditions to the producer contract before enabling the rule.

```json
{
  "source": ["aws.s3"],
  "detail-type": ["AWS API Call via CloudTrail"],
  "detail": {
    "eventSource": ["s3.amazonaws.com"],
    "eventName": ["PutObject"],
    "requestParameters": {"bucketName": ["partner-claims-raw"]}
  }
}
```

### Compare workflow starts

| Start type | Good fit | Main tradeoff |
| --- | --- | --- |
| EventBridge event | Irregular finalized input | Requires event filtering and idempotent processing |
| Schedule | Predictable recurring window | Can start when no new input is available |
| On demand | Backfill or operator controlled run | Requires a separate trigger action |

### Event design review

Before enabling the rule, compare the producer’s upload contract with the event pattern. A PutObject event can describe an API operation, but the producer may upload a temporary object and rename or copy it into a finalized prefix afterward. The event that matters is the one that marks the data ready for consumers. If the partner sends a manifest after all files are present, match that manifest event and let validation enumerate the declared objects. This avoids starting a report after only the first file of a multi-file delivery.

Keep the rule and workflow in the same Region as the intended resources unless the design explicitly handles cross-Region routing. Include a clear rule description and tag the workflow with its owning team and data product. During incident response, operators should be able to tell which partner feed a rule serves without reverse-engineering the event JSON. Store sample sanitized events with the deployment notes so a future change to a pattern can be reviewed against known-good and known-unwanted cases.

A controlled replay should use an explicit manifest or object version, not an unbounded prefix scan. The replay should invoke validation and transformation with the same code and parameters used by normal arrivals. Record whether the replay replaces an existing output or creates a new revision. For customer-visible reporting, publish only after validation confirms the expected date range and row-count checks. This makes an event workflow operationally useful during both ordinary delivery and recovery.

:::predict Three notifications arrive for one claim file while a second expected file is absent. Does the notification count justify starting a complete batch?
Reconcile distinct delivery identities with the required manifest. Record repeated notifications against the same input and wait for the missing delivery or an approved exception.
:::

:::warning Common pitfalls
- **Treating an EventBridge event as proof that the object is complete.** Require a producer completion marker or validate the object before transformation.
- **Matching every S3 event in an account.** Narrow the event pattern to the intended bucket and operation.
- **Assuming Glue removes duplicate events.** Build idempotency into output writes and run records.
- **Batching without accounting for idle feeds.** Include the maximum wait in the freshness objective.
- **Replaying a whole workflow after a late-stage failure without checking earlier outputs.** Define stage recovery behavior.
:::

:::exam-lens Exam focus
- Choose event, schedule, or on-demand starts based on when data becomes available.
- Trace S3 data events through CloudTrail, EventBridge, a Glue trigger, and workflow actions.
- Explain why duplicate handling belongs in the application and data design.
- Relate event batching and workflow concurrency to latency and capacity.
:::

## Summary
- Use CloudTrail S3 data events and a narrowly scoped EventBridge rule to start a Glue workflow when finalized data arrives.
- Choose event, scheduled, or on-demand starts based on the delivery pattern, and set batching and concurrency to meet freshness and capacity needs.
- Treat delivery as duplicable or missable; use stable business keys and a durable manifest to make writes idempotent.
- A Glue workflow is not an atomic transaction, so define which completed stages can be reused and how failures are replayed.
- Validate a producer completion signal and use the same validation and transformation path for controlled backfills.
