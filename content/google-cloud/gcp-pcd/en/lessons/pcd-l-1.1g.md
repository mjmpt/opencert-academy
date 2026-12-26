---
id: pcd-l-1.1g
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.1]
lang: en
title: "Schedule jobs and queue deferred HTTP work"
summary: "Choose Cloud Scheduler, Cloud Tasks, and Cloud Run jobs by delivery contract, timing, retries, and execution duration."
origin: ai-draft
sources:
  - url: https://cloud.google.com/scheduler/docs/overview
    title: "Cloud Scheduler overview"
    checked: 2026-12-19
    expect: ["scheduled units of work", "regular intervals"]
  - url: https://cloud.google.com/tasks/docs/dual-overview
    title: "Cloud Tasks overview"
    checked: 2026-12-19
    expect: ["Cloud Tasks", "outside of your main application flow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A photo marketplace sends image thumbnails to a processor after each purchase. The synchronous checkout request sometimes exceeds its deadline because the image processor is slow. The accounting team also needs a nightly reconciliation at a fixed time. The platform lead must separate deferred per-request work from recurring scheduled work and choose a compute target that runs to completion.
:::

## What you need to know

### Cloud Tasks queues an HTTP task for later delivery

Cloud Tasks manages delivery of tasks to an HTTP target. It is useful when an application needs to defer work, control dispatch rate, and retry failed requests according to queue settings. The producer creates a task and returns to the user without waiting for the task handler to finish. The handler must be designed for retries and duplicate delivery.

Use a task when a specific request creates a unit of deferred work that should be delivered to a target. Include a stable task or business ID so the handler can deduplicate. Do not put sensitive data into task payloads unless required and protected. A task should carry the minimal data needed, often a record identifier that the worker can retrieve through its authorized identity.

Cloud Tasks is not the same as Pub/Sub. A task queue gives the producer more control over scheduled delivery and dispatch behavior to a target. Pub/Sub distributes messages to subscriptions and is a common fit for event fan-out and independent consumer groups. The delivery model, ordering requirement, and consumer pattern should drive the choice.

### Cloud Scheduler starts work on a recurring time rule

Cloud Scheduler invokes configured targets on a schedule. It is suitable for recurring maintenance, periodic reconciliation, or starting a workflow at a defined cadence. A scheduler request may be retried according to its configuration, so the target should handle duplicate invocations safely. The schedule triggers work; it does not perform heavy processing itself.

Scheduler can invoke HTTP endpoints or supported Google Cloud targets. Configure authentication for private targets and grant the scheduler caller identity permission to invoke them. Use a target that acknowledges quickly and hands work to a job or workflow if the task is long-running. Avoid using an HTTP request with a short deadline as a container for lengthy batch processing.

### Cloud Run jobs execute finite work to completion

Cloud Run jobs are designed for tasks that start, perform work, and exit. They can be run manually, on a schedule, or through a workflow. A job execution can use tasks that run independently in parallel where the work can be partitioned. Set task count, parallelism, retries, and timeout according to the backing resource capacity and processing requirements.

The job should checkpoint or process idempotently if tasks may retry. A scheduled invocation should not start overlapping executions unless the workload supports concurrency. A queue can buffer work while a job or service processes it. Use a request-driven Cloud Run service for short HTTP interactions, a job for finite batch work, and a worker pool or subscriber for continuous background processing where suitable.

| Service | Trigger | Work pattern | Primary concern |
|---|---|---|---|
| Cloud Scheduler | Recurring schedule | Start a target | Duplicate invocation and target authentication |
| Cloud Tasks | Application enqueues task | Deferred HTTP request | Retry, deduplication, and dispatch rate |
| Cloud Run job | Manual, schedule, or workflow | Finite task to completion | Partitioning, timeout, and task retries |
| Pub/Sub | Publisher sends event | Fan-out or subscription processing | Redelivery, acknowledgment, and idempotency |

## How it works in practice

After checkout, the application writes an order record and creates a Cloud Task containing the order ID. The authenticated task target reads the order, generates a thumbnail, and records the result. If the target times out, Cloud Tasks may retry; the worker checks whether the thumbnail generation is already complete before writing again.

For nightly reconciliation, Cloud Scheduler invokes a workflow that starts a Cloud Run job. The job partitions records by date and writes each result idempotently. The runbook prevents overlapping jobs or defines how concurrent runs claim partitions. The job reports processed count and failures before marking the date complete.

```text
Checkout API
  -> persist order
  -> enqueue task(order_id)
  -> return response

Cloud Tasks
  -> authenticated HTTP call to thumbnail service
  -> retry transient failures with bounded policy

Cloud Scheduler at night
  -> start reconciliation workflow
  -> execute Cloud Run job
  -> record checkpoint and result counts
```

The team tests duplicate task delivery and repeated scheduler invocation. It verifies the target identity has only invoker access and the worker identity has only the required bucket and database permissions. It monitors queue age, retry count, job duration, and incomplete partitions.

Choose task dispatch rate from the target's measured throughput. If a queue releases work faster than a database can process it, retries and timeouts can increase the backlog. A maximum dispatch rate can protect a dependency, but it extends completion time. Set the queue's retry and retention behavior based on how long an operation remains useful. A stale thumbnail task may be discarded after the source object is deleted, while a financial reconciliation task may require explicit repair.

For recurring work, make the schedule's timezone and daylight-saving behavior explicit in the operational runbook. A local business-day schedule may not mean the same thing as a fixed UTC interval. The target should record which scheduled period it processed so an operator can safely rerun one period without affecting others. Monitor missed or overlapping runs rather than assuming a scheduler invocation completed the business task.

:::warning Common pitfalls
- **Keeping slow background work in the user request.** Enqueue or schedule it and return promptly.
- **Using Scheduler as a durable queue per user action.** Use Cloud Tasks for deferred application tasks.
- **Assuming scheduled targets run exactly once.** Make invocations idempotent.
- **Using a service for finite batch processing by default.** Consider a Cloud Run job.
- **Launching too many parallel tasks for a limited database.** Bound concurrency from downstream capacity.
- **Ignoring queue age and retries.** Monitor delay and repeated failures.
:::

:::exam-lens Exam focus
- Distinguish Scheduler, Tasks, Pub/Sub, and Cloud Run jobs.
- Match each service to schedule, deferred task, event fan-out, or finite execution.
- Configure authenticated targets with separate caller and runtime identities.
- Design idempotent handlers for retried invocations.
- Bound parallelism and monitor completion and backlog.
:::

:::predict The incident ticket reports: A scheduled report is sometimes late, while an urgent customer refresh is occasionally submitted twice. Scheduler logs show successful dispatch, and the target endpoint returns intermittent 503 responses. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
The dispatch log confirms only that Scheduler started the target request. Correlate each refresh business ID with Cloud Tasks delivery attempts and worker completion records, then check the reconciliation job duration and overlap. Make refresh handling idempotent and bound retries while the endpoint returns 503. Keep the nightly schedule as the trigger for finite reconciliation, and run that work in a Cloud Run job with per-period completion records.
:::

```oca-lab
{
  "id": "gcppcd-scheduled-work-branch",
  "type": "branch",
  "title": "Triage deferred and scheduled work",
  "prompt": "A nightly report is late and customer refreshes are sometimes duplicated. Scheduler reports successful dispatch, while the target returns intermittent 503 responses.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "What should the administrator inspect first?",
      "choices": [
        {
          "label": "Increase retry volume and run more report workers immediately.",
          "verdict": "avoid",
          "outcome": "The change can add load while the target is already failing.",
          "explain": "Intermittent 503 responses do not show whether overload, duplicate delivery, or job duration caused the symptoms."
        },
        {
          "label": "Correlate refresh business IDs with task delivery attempts and worker completion, then inspect the report job duration and overlap.",
          "next": "mitigation",
          "verdict": "best",
          "outcome": "The records distinguish delivery, duplicate handling, and slow batch execution.",
          "explain": "Scheduler dispatch success does not establish that the work completed. Correlation identifies the failing boundary before changing retry or concurrency settings."
        }
      ]
    },
    "mitigation": {
      "prompt": "The records show task redelivery after 503 responses and a finite nightly reconciliation. What is the safer service design?",
      "choices": [
        {
          "label": "Make refresh processing idempotent with bounded retries, and let the schedule start a Cloud Run job that records completion for each period.",
          "verdict": "best",
          "outcome": "Repeated delivery converges safely, and the report has an observable completion record.",
          "explain": "Cloud Tasks fits deferred request work, while a Cloud Run job fits finite processing started on a recurring schedule."
        },
        {
          "label": "Keep the full reconciliation inside a short Scheduler HTTP request and treat dispatch success as completion.",
          "verdict": "avoid",
          "outcome": "Long work can time out and remain untracked despite successful dispatch.",
          "explain": "The target must report actual work completion, and finite batch processing should not depend on a short request remaining open."
        }
      ]
    }
  }
}
```

## Case evidence and resolution

The team separates recurring initiation from deferred task delivery and finite execution. Cloud Scheduler can invoke a target on a schedule. Cloud Tasks can deliver an HTTP task later with retry controls. Cloud Run jobs suit finite work that runs to completion. The logs show dispatch success, not completion of the report. The worker needs an observable completion record and a retry-safe operation.

The duplicate refresh could come from a caller retry, task redelivery, or a second schedule run. Correlating a stable business request ID with task name and execution record resolves which path occurred. The team makes repeated refresh requests converge on one result, bounds retries, and monitors exhausted attempts. It avoids increasing retry volume while the endpoint is returning 503, because that can intensify overload. For the recurring report, it checks schedule timezone and duration overlap. It chooses the trigger by timing requirement, then designs processing and idempotency around the observed failure mode.

## Summary

- Scheduler starts recurring work; it does not process a long batch itself.
- Cloud Tasks delivers deferred HTTP tasks with queue controls.
- Cloud Run jobs run finite work to completion.
- Pub/Sub is suited to event delivery and independent subscriptions.
- Retries and repeated triggers require idempotent processing.
