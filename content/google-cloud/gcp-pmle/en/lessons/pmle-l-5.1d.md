---
id: pmle-l-5.1d
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-5.1]
lang: en
title: "Orchestrating events and schedules around pipelines"
summary: "Events signal data readiness, schedules signal cadence. Completeness rules define honest triggers. Workflows coordinate surrounding operations. Idempotency keys deduplicate every trigger path. Alerts route to the owner of the failing stage."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/workflows/docs/overview
    title: "Workflows overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Workflows overview"]
  - url: https://docs.cloud.google.com/scheduler/docs/overview
    title: "About Cloud Scheduler (Google Cloud)"
    checked: 2026-12-10
    expect: ["About Cloud Scheduler"]
  - url: https://docs.cloud.google.com/pubsub/docs/overview
    title: "What is Pub/Sub (Google Cloud)"
    checked: 2026-12-10
    expect: ["What is Pub/Sub"]
  - url: https://docs.cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Dataflow overview"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Features arrive from three systems on different rhythms: orders stream all day, payments land hourly and a partner file arrives once a day. The ML platform lead must trigger pipeline stages from the right signals without stale features, duplicate runs or midnight surprises. She combines event driven notifications, scheduled refreshes and a workflow coordinator, with idempotency rules for every trigger.
:::

## What you need to know

### Events for data readiness, schedules for cadence

Event driven triggers fire when data lands. Pub/Sub style notifications signal that a file arrived or a stream window closed, and the pipeline starts from that signal rather than from a clock guess. Scheduled triggers fire on calendar cadence for periodic retraining and reporting, using Cloud Scheduler jobs that invoke HTTP targets or start workflows. Choosing by rhythm keeps training windows honest: event triggered runs use the data that actually arrived, while scheduled runs accept the latest complete window at the scheduled time.

Each trigger needs a completeness definition. A partner file trigger should fire on the confirmed arrival of the expected file for a stated business date, not on every object creation event in a prefix. Streaming windows need watermark and late data rules, handled in the stream processing layer such as Dataflow style pipelines. The trigger condition is part of the data contract, and vague triggers produce pipelines that train on partial days with great confidence.

### Workflows as coordinators between systems

Workflows provide a serverless orchestration layer for coordinating calls across services with explicit steps, retries and error handling in a workflow definition. In an ML platform, a workflow can sequence the non pipeline steps around a run: validate inputs, start the pipeline, wait for completion signals, notify owners and open follow up tasks. The pipeline itself remains the ML lifecycle owner. The workflow owns the surrounding operational choreography that spans services the pipeline framework does not naturally call.

Keep coordinator logic thin. Workflows that reimplement pipeline stages inside step definitions split ownership and confuse failure handling. The coordinator should start, observe and report. The pipeline should train, evaluate and promote through its gates. That separation keeps ML quality authority inside the pipeline condition design and operational notification in the workflow layer, each testable without the other.

### Idempotency, deduplication and alerting

Triggers repeat. Files land twice, messages redeliver, schedulers retry and operators rerun jobs by hand. Every trigger handler needs an idempotency key derived from the business window, such as feature date plus source version, and a record of runs already started for that key. Duplicate handling returns the existing run reference instead of launching a twin. The pipeline promotion controls from the previous lesson then only ever see one candidate per window.

Alerting follows the run record. Failed validation, failed gates and failed deployments notify different owners with different evidence attached. A single generic pipeline failed message to a shared channel trains everyone to ignore it. Route data failures to data owners, gate failures to model owners and deployment failures to platform owners, each message carrying run and artefact identifiers. Orchestration maturity shows in who gets woken for what, with links that answer the first questions without a search.

## How it works in practice

The scheduler snippet creates the calendar trigger for the monthly refresh. Event triggers for file arrivals follow the same run identity rule in their handlers.

```bash
gcloud scheduler jobs create http monthly-churn-refresh \
  --location=us-central1 \
  --schedule="0 3 1 * *" \
  --uri="https://WORKFLOW_RUNNER_HOST/runs" \
  --http-method=post \
  --message-body='{"window":"2026-10","source":"scheduled"}'
```

The schedule runs at a stated time on the first day of the month and posts a window identifier the coordinator uses as its idempotency key. A duplicate delivery of the same monthly window finds the existing run record and returns it instead of starting a second refresh. Event triggered runs for the partner file carry the business date in the same key shape, so scheduled and event paths deduplicate against each other where windows overlap. Review trigger logs weekly during rollout: counts per source, duplicate suppressions and runs started with incomplete inputs. Those counts reveal trigger design errors while they are still cheap.

Trigger completeness rules need worked examples because partial data trains confident wrong models. A partner file expected by 06:00 for business date D triggers only on the confirmed object for D with matching row count expectations from the manifest. Object creation events for temporary upload files never reach the trigger handler. Stream windows close on watermarks defined by the processing layer, with late data routed to a correction path rather than silently appended to closed windows. Scheduled runs carry the latest complete window identifier available at fire time, and the run record states that identifier so reviewers can see which data the schedule considered current. Coordinator workflows observe pipeline completion signals and notify owners with run identifiers, while pipeline stages retain authority over quality gates. Duplicate suppression works across trigger types by keying runs to business window plus source version, so a late event and a scheduled run for the same window converge on one run record. Weekly trigger reviews count firings per source, suppressions and incomplete input blocks. Rising incomplete counts expose source reliability problems while they are still data tickets rather than model quality incidents.

Coordinator workflows earn their place at the seams between systems. Validation of trigger payloads, run record creation, pipeline submission, completion watching and owner notification form a reliable operational shell around the pipeline definition. Retries at this layer handle transient service faults without restarting completed pipeline stages, because stage artefacts already exist and the coordinator resumes observation rather than execution. Status visibility for operators comes from coordinator records keyed by business window, answering what is running for this window without querying several systems. Keep the shell thin, logged and owned by the platform team, and pipeline stages stay focused on ML quality logic.

### Comparison

| Trigger source | Fits which rhythm | Key design rule |
| --- | --- | --- |
| Data arrival event | Files and stream windows landing | Fire on confirmed completeness |
| Calendar schedule | Periodic retraining cadence | Window identifier as idempotency key |
| Workflow coordinator | Cross service operational steps | Start, observe, notify, do not retrain |
| Manual rerun | Investigation or recovery | Same run identity rules apply |
| Operator action | Failure recovery by stage | Rerun named stage, not whole history |

Trigger choice follows data rhythm. Events prove readiness, schedules prove cadence, and workflows coordinate the operational edges. Idempotency keys and routed alerts make the combination safe under redelivery, which is the normal behaviour of distributed triggers rather than an anomaly.

:::predict A daily partner file for business date 2026-10-14 arrived at 02:10 UTC, but its manifest lists 8 of 9 expected partitions; the monthly scheduler also fired at 03:00 UTC and would use the same date key. What should the coordinator do before starting training?
Hold the run until the missing partition arrives or an approved completeness exception is recorded. Keep the date and source version as the idempotency key, so the scheduler and file event resolve to one run record. Starting from the scheduler alone would make an incomplete window look ready.

For the partner feed, keep three timestamps in the run record: object arrival, manifest confirmation, and the business window represented. An arrival notification at 02:10 is not proof that all expected partitions exist. The scheduler at 03:00 is a cadence signal, not a second source of readiness. If the manifest is short, the coordinator should mark the window waiting, publish the missing partition count to the data owner, and leave the idempotency record available for a later event. A competing explanation is that the partner intentionally reduced its partition count. Resolve that by comparing the manifest against the agreed feed contract for that date, not by accepting a familiar-looking object count. Once the contract confirms completeness, the waiting run can proceed exactly once. This record also explains why an apparently late model run was a deliberate data quality control rather than an orchestration failure.
:::

:::warning Common pitfalls
- Clock based triggers training on partial days before files land.
- File arrival triggers firing per object instead of per complete business date.
- Duplicate runs from redelivered events promoting the same window twice.
- Workflow coordinators reimplementing pipeline stages and splitting ownership.
- One generic failure channel that trains owners to ignore alerts.
:::

:::exam-lens Exam focus
- Use events for readiness and schedules for cadence.
- Define completeness for every data trigger.
- Keep workflow coordinators thin and operational.
- Key runs by business window for idempotency.
- Route alerts by failure owner with identifiers.
:::

## Summary

- Events signal data readiness, schedules signal cadence.
- Completeness rules define honest triggers.
- Workflows coordinate surrounding operations.
- Idempotency keys deduplicate every trigger path.
- Alerts route to the owner of the failing stage.
