---
id: gdp-l-020
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-3.2
lang: en
title: Coordinate events and dependent data processing
summary: Route arrivals and messages into a controlled workflow, then monitor each processing stage.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/dataform/docs/schedule-runs
  title: Schedule runs | Dataform
  checked: '2026-12-13'
  expect:
  - You can use workflow configurations to execute Dataform workflows on a schedule
- url: https://docs.cloud.google.com/eventarc/standard/docs/workflows/quickstart-storage
  title: Trigger Workflows with direct events from Cloud Storage
  checked: '2026-12-13'
  expect:
  - The Eventarc trigger sends events from the Cloud Storage bucket to the Workflows destination
- url: https://docs.cloud.google.com/pubsub/docs/subscription-overview
  title: Subscription overview | Pub/Sub
  checked: '2026-12-13'
  expect:
  - To receive messages published to a topic, you must create a subscription to that topic
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario
A public health analytics team receives partner extracts in Cloud Storage and device status messages through Pub/Sub. A daily table should update after a complete file arrives, while small status events should trigger a lightweight validation. A single cron query cannot express both paths, and an alert that says only “failed” leaves the on-call analyst guessing which stage needs attention.

## What you need to know

### Separate the event path from the transformation path
Pub/Sub decouples a publisher from its consumers. A publisher writes a message to a topic, and subscriptions represent independent interests in that topic. A consumer acknowledges a message after processing. If the acknowledgement does not arrive before the deadline, Pub/Sub can deliver the message again. Design consumers to handle repeated delivery safely, often by storing a message identifier or making the downstream write idempotent.

Eventarc routes supported events to a destination such as Workflows, Cloud Run, or Cloud Run functions. A direct Cloud Storage event can signal that an object was finalized. A trigger filters the event type and bucket, then starts the destination. The source bucket and trigger location have documented location requirements. An event means an object event occurred, not that every file in a multi-file delivery has arrived or passed validation. A workflow must check readiness before publishing a dataset.

### Choose orchestration by dependency shape
Dataform workflow configurations schedule a selected compiled workflow and run its actions according to dependencies. This is appropriate for SQL transformations in BigQuery, where model dependencies and execution status matter. Cloud Scheduler can trigger Workflows for a time-driven or event-driven process that calls multiple APIs. Workflows is useful when the process has clear steps and conditional branches, such as checking a manifest, invoking a Dataform workflow, and notifying an operations topic.

Managed Airflow is a better fit for a larger DAG with many tasks and dependencies that span systems. A set of independent BigQuery queries may need only scheduled queries or Dataform. A new orchestrator adds its own permissions, configuration, and monitoring. Keep the design no more complex than the operational requirement.

| Workload shape | Primary fit | What it provides |
|---|---|---|
| One recurring query | BigQuery scheduled query | Recurrence and query run records |
| Related SQL models | Dataform workflow | Dependency-aware execution of SQL actions |
| Event plus a few API steps | Eventarc and Workflows | Event routing and explicit orchestration steps |
| Large cross-service DAG | Managed Airflow | Scheduling and dependency management across many tasks |
| Independent messages for consumers | Pub/Sub topics and subscriptions | Decoupled delivery to separate subscribers |

### Make processing observable
Monitoring begins with a defined expected outcome. For a file pipeline, record the source object, event time, validation result, workflow invocation, target partition, and publication status. Cloud Logging and the service’s execution history can expose different parts of the path. Correlate them with a stable batch or object identifier. Avoid relying on a single final status when the source event may be retried.

For Pub/Sub, distinguish a message that is published from one that has been acknowledged by a subscriber. Unacknowledged messages can be redelivered. Configure alerting around backlog growth or repeated delivery when those conditions threaten a service target. A handler should record completion before acknowledging, or safely repeat the work if acknowledgment fails after the write. Acknowledging too early can lose work; acknowledging too late can cause unnecessary retries.

For Dataform, inspect the workflow invocation and the action that failed. A run can be skipped if a previous scheduled run has not finished by the next start. For Workflows, inspect the execution and step error. For Eventarc, verify the trigger is active, its service account has destination access, the event filter matches the source, and location requirements are satisfied. Monitoring should follow the actual service boundary, not just the final table.

### Keep triggers narrow and defensive
A trigger should filter to the event types and source resources required for the task. Limit the event destination’s identity to the permissions necessary to perform that task. Validate object path, format, expected schema, and batch identifier before transformations. Quarantine malformed inputs and notify an owner. Do not infer a full batch from the first object event unless a manifest or other explicit completion signal defines the batch boundary.

## How it works in practice

The team establishes two flows. For partner files, the provider writes objects under `incoming/` and writes a manifest only after all files have uploaded. Eventarc routes the manifest creation to a Workflows execution. The workflow validates the manifest and object metadata, then starts a Dataform workflow for the corresponding date. Dataform runs the dependent BigQuery actions. The workflow records the resulting invocation identifier and publishes a completion message only after checking the final action status.

For device status, publishers send one message per reading to a Pub/Sub topic. A subscriber validates the schema and writes to a staging table with a deduplication key. It acknowledges only after the write has completed or the duplicate has been recognized. The daily transformation processes the staged readings after a watermark indicates the ingestion period has closed.

An operational review can follow this sequence:

1. Confirm the expected manifest or topic message exists and note its batch identifier.
2. Check the Eventarc trigger or Pub/Sub subscription delivery status.
3. Open the Workflows execution or subscriber logs and identify the first failed step.
4. Check whether Dataform started, which action failed, and whether a previous run is still active.
5. Verify the destination partition and row counts before replaying or publishing completion.
6. Retry only after confirming the step is safe to repeat and the input is still valid.

When configuring the storage trigger, use the bucket’s location for the trigger and filter for the object event and bucket. Grant the trigger’s service account access to invoke the workflow. A trigger may take time to become functional after creation, so send a controlled test object and observe the execution before relying on it. Keep the test object outside production input prefixes or label it so downstream validation will ignore it.

The runbook should include expected schedule or event volume, alert recipient, source ownership, retry approach, and recovery steps. A useful alert gives the resource name, batch identifier, failure stage, and run link. It should not include sensitive row contents. If repeated failures are caused by an invalid source file, pause publication and alert the partner contact rather than retrying the same bad input indefinitely.

## Common pitfalls

- **Treating an object event as batch completion.** Use a manifest, watermark, or other explicit readiness condition.
- **Assuming Pub/Sub sends each message exactly once by default.** Handle duplicate delivery safely and acknowledge only after processing.
- **Using a scheduled query for a multi-service dependency chain.** Choose Workflows or another orchestrator when steps call separate services.
- **Adding Airflow to a single simple SQL schedule.** Prefer a smaller scheduler unless the dependency graph justifies it.
- **Ignoring source and trigger locations.** Match Eventarc location requirements to the bucket and test the route.
- **Retrying without checking output state.** Inspect the stage and deduplication behavior before replaying work.

## Exam focus

- Select Pub/Sub for decoupled message delivery and Eventarc for event routing.
- Distinguish Dataform SQL dependencies from general service orchestration.
- Explain why consumers must accommodate redelivery.
- Identify useful monitoring points across trigger, workflow, and transformation.
- Choose an explicit completion signal before processing a multi-object batch.

## Summary

- Pub/Sub topics and subscriptions decouple publishers and consumers; messages can be redelivered.
- Eventarc routes filtered events to supported destinations such as Workflows.
- Dataform organizes dependent SQL actions, while Workflows coordinates service calls.
- Monitor individual stages with a batch identifier and safe retry procedure.
- Validate batch readiness instead of assuming the first event means all inputs arrived.
