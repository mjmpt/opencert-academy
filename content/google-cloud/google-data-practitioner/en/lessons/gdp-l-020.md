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

:::brief Scenario
A public health analytics team receives partner extracts in Cloud Storage and device status messages through Pub/Sub. A daily table should update after a complete file arrives, while small status events should trigger a lightweight validation. A single cron query cannot express both paths, and an alert that says only “failed” leaves the on-call analyst guessing which stage needs attention.
:::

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

:::warning Common pitfalls
- **Treating an object event as batch completion.** Use a manifest, watermark, or other explicit readiness condition.
- **Assuming Pub/Sub sends each message exactly once by default.** Handle duplicate delivery safely and acknowledge only after processing.
- **Using a scheduled query for a multi-service dependency chain.** Choose Workflows or another orchestrator when steps call separate services.
- **Adding Airflow to a single simple SQL schedule.** Prefer a smaller scheduler unless the dependency graph justifies it.
- **Ignoring source and trigger locations.** Match Eventarc location requirements to the bucket and test the route.
- **Retrying without checking output state.** Inspect the stage and deduplication behavior before replaying work.
:::

:::exam-lens Exam focus
- Select Pub/Sub for decoupled message delivery and Eventarc for event routing.
- Distinguish Dataform SQL dependencies from general service orchestration.
- Explain why consumers must accommodate redelivery.
- Identify useful monitoring points across trigger, workflow, and transformation.
- Choose an explicit completion signal before processing a multi-object batch.
:::


### Trace an event without assuming completion

Event-driven processing shortens the delay between an arrival and a response, but an event is evidence of one occurrence, not proof that a complete business batch is ready. A file-finalized event can arrive before a partner’s companion files. A Pub/Sub subscriber can process a message and then fail before acknowledging it, causing redelivery. Design each path around an explicit readiness signal and a repeat-safe operation.

A clinic receives one manifest and several data objects for a daily load. The workflow begins when the manifest object is finalized, but the destination table has fewer rows than expected. One explanation is that the manifest was written before all objects were available. Another is that the workflow validated the manifest but the Dataform action failed or was skipped. Correlate the manifest batch identifier with object names and sizes, the Workflows execution steps, and the Dataform invocation and action status. If objects are missing at trigger time, add a readiness check or have the producer publish a completion marker only after upload verification. If inputs are complete but the action failed, investigate that action’s error and retry behavior.

For Pub/Sub, distinguish published, delivered, processed, and acknowledged states. A subscriber should not acknowledge before durable processing. If it writes successfully but the acknowledgment is lost, it may receive the message again. A deduplication key or idempotent upsert can make the repeat safe. Track backlog and repeated delivery as operational signals, while avoiding alarms for harmless retries that do not threaten a service target.

Keep the orchestration service aligned to the dependency shape. Dataform handles dependencies among SQL actions. Workflows can coordinate a few service calls and conditional checks. A large cross-system task graph may justify managed Airflow. Adding a larger orchestrator does not resolve an unclear completion condition. Use narrow event filters, a dedicated identity, and logs that carry the same batch identifier across the trigger, workflow, and transformation.

During recovery, check whether the final partition already changed before replaying. Confirm whether the write replaces or appends, whether the input is immutable, and whether duplicate event handling is safe. Publish a completion notification only after output validation. An alert should name the failed stage and batch, not merely say “pipeline failed.” This lets the on-call analyst distinguish missing input, trigger delivery, orchestration, and transformation problems quickly.

:::predict A partner manifest event starts a workflow, but the destination row count is low. The workflow reached Dataform, where an action failed. What evidence should decide whether the first fix is an arrival-readiness change or a Dataform correction?
Correlate the manifest batch identifier with the expected object inventory and sizes, then inspect the failed Dataform action and its error. Missing or incomplete objects at workflow start support an arrival-readiness problem. A complete inventory with a specific transformation error supports a Dataform correction. The low row count alone cannot separate these explanations. Verify the destination write state before retrying so a repeat does not append duplicate rows.
:::

```oca-lab
{"id":"gdp020-event-recovery","type":"branch","title":"Recover a partner data event","start":"inventory","nodes":{"inventory":{"prompt":"A manifest event started the workflow and the destination row count is low. What evidence comes first?","choices":[{"label":"Compare the manifest batch identifier with expected objects, sizes, and the Dataform action error","verdict":"best","outcome":"This separates incomplete input from a failed transformation using correlated evidence.","explain":"Check both source completeness and the action failure. A manifest event alone does not prove all batch objects were ready, and an action error can independently explain missing output.","next":"retry"},{"label":"Increase event retry attempts before inspecting the batch","verdict":"avoid","outcome":"More deliveries can repeat work without fixing incomplete input or a deterministic action failure.","explain":"Retry policy does not establish readiness or correct a transformation. Correlate the batch and execution evidence first."}]},"retry":{"prompt":"The object inventory is complete and the action failed before writing the target partition. What is the safe recovery step?","choices":[{"label":"Send the completion notification because the trigger ran","verdict":"avoid","outcome":"The destination has not been validated, so the notification would claim success without evidence.","explain":"A trigger and workflow start are not publication success. Confirm the corrected action and target output first."},{"label":"Correct the action cause, check destination write behavior, rerun the batch, and validate the partition before notifying","verdict":"best","outcome":"Recovery addresses the failure and checks for safe, complete publication.","explain":"Inspect whether the action replaces or appends, then use a repeat-safe recovery and verify the batch partition before sending completion."}]}}}
```

## Summary

- Pub/Sub topics and subscriptions decouple publishers and consumers; messages can be redelivered.
- Eventarc routes filtered events to supported destinations such as Workflows.
- Dataform organizes dependent SQL actions, while Workflows coordinates service calls.
- Monitor individual stages with a batch identifier and safe retry procedure.
- Validate batch readiness instead of assuming the first event means all inputs arrived.
