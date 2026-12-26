---
id: awsdeng-l-023
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-3
lang: en
title: Orchestrate Glue pipeline recovery with explicit dependencies
summary: Resume failed Glue workflow work from the right node while preserving downstream dependencies and output integrity.

origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/orchestrate-using-workflows.html
  title: Orchestrating AWS Glue jobs with workflows
  checked: '2026-12-13'
  expect:
  - design a complex multi-job, multi-crawler ETL process that AWS Glue can run and track as single entity
  - Repairing and resuming a workflow run
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-glue.html
  title: Start an AWS Glue job with Step Functions
  checked: '2026-12-13'
  expect:
  - The Run a Job (.sync) integration pattern is available
  - arn:aws:states:::glue:startJobRun.sync
- url: https://docs.aws.amazon.com/glue/latest/dg/resuming-workflow.html
  title: Repairing and resuming a workflow run
  checked: '2026-12-13'
  expect:
  - selected nodes and all nodes that are downstream from those nodes are then run
  - Restarting a node does not reset its state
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
A media company receives daily partner files, catalogs them, validates their schema, runs three independent transformations, and then publishes a consolidated table. The current schedule starts each job at a fixed time. On a slow-ingestion day, transforms begin before the crawler finishes and use yesterday’s metadata. When one transformation fails, an operator reruns the entire chain manually, sometimes duplicating output from jobs that had already succeeded. The team needs explicit dependencies and a recovery procedure that identifies the failed node and its downstream work.
:::

## What you need to know

### Model the pipeline as dependencies

A pipeline orchestrator should express what must finish before another activity begins. A timer says when to try; a dependency says what evidence is required before proceeding. AWS Glue workflows group jobs, crawlers, and triggers into an ETL process. Triggers can start a workflow on a schedule, on demand, or based on events and completion conditions. A conditional trigger can wait for prerequisite jobs or crawlers to reach specified states. This makes a workflow graph more reliable than several independent schedules with assumed timing.

Keep the graph understandable. A crawler can update catalog metadata after new files arrive. A validation job can then check required columns, partition values, and row counts. Independent transforms can run after validation, while a publication job waits for all required branches. A failed validation should stop publication rather than allow a partial table to appear complete. Avoid making a single trigger depend on unrelated conditions that operators cannot interpret from the run graph.

AWS Glue workflows capture run information and can be monitored in the console or through APIs. Use names and job arguments that identify the dataset, business date, and source batch. The run graph, job runs, logs, and outputs should let an on-call engineer answer which nodes ran, which did not, and why. A workflow’s successful overall state can be misleading if some nodes did not complete successfully; inspect node-level results rather than relying only on the top-level status.

### Choose Glue workflows or Step Functions deliberately

Glue workflows are a direct fit when orchestration is centered on Glue jobs, crawlers, and Glue triggers. Step Functions is useful when the process needs a broader state machine, such as service integrations, branching, explicit error handling, or coordinated work across AWS services. Either can start a Glue job, but avoid putting two orchestrators in charge of the same dependency chain. That creates two sources of truth for retries and run status.

Step Functions offers an optimized Glue integration using the `.sync` run-a-job pattern. With `arn:aws:states:::glue:startJobRun.sync`, the task waits for the Glue job to complete before the state machine continues. A request-response call that only starts the job is different: the next state could otherwise run before the job has finished. The state machine execution role needs permissions for the integration, including the relevant Glue start and status actions. Restrict its permissions to the intended jobs and resources where the integration supports that scope, and test the generated policy requirements in the target account.

Retries and catches should express operational policy, not suppress defects. A transient service throttling error may merit a bounded retry with backoff. A deterministic schema validation failure should usually go to a failure or quarantine path with the run context preserved, rather than retrying indefinitely. A `Catch` branch can notify an incident channel, record the failed date and job name, or run a cleanup action. Ensure cleanup is narrowly scoped and cannot erase valid output from another batch. Set timeouts according to realistic job duration and handle timeout as a distinct failure signal.

| Orchestration approach | Good fit | Recovery consideration |
| --- | --- | --- |
| Independent schedules | Unrelated jobs with no ordering dependency | Timing assumptions can race on variable-duration inputs |
| AWS Glue workflow | Jobs, crawlers, and Glue triggers form the core ETL graph | Inspect nodes and resume from a chosen attempted node |
| Step Functions with Glue `.sync` | Cross-service state machine needs waits, branches, retries, or catches | State machine IAM and error policy govern job progression |
| Manual rerun | Rare, controlled repair with an operator runbook | Operator must know safe restart point and output idempotency |

### Design restart points around side effects

An orchestrator can rerun a task, but it cannot automatically reverse arbitrary effects that task already performed. If a job wrote half of a partition before failing, restarting it may append duplicate records or overwrite good data. Make each stage retry-safe: write to a run-specific staging prefix, validate the staged result, then publish by a controlled pointer or replacement step. For table formats or transactional sinks, use the documented commit mechanism. For plain files, record the exact partition and replacement scope in the run context.

Glue workflow resume has specific behavior. After root causes are corrected, an operator can select one or more attempted job or crawler nodes as restart points; selected nodes and downstream nodes run. The resumed execution is tracked with a new run ID and retains a relationship to the previous run. A restart does not roll back partial data or reset a node’s state. This is why a pre-resume output inspection and cleanup or overwrite decision are operational requirements, not optional housekeeping. Do not select a trigger as the resume starting point.

Choose the earliest failed or invalid node that must be repeated, then consider its downstream effects. If an upstream job produced corrupt data that a downstream job consumed, restart from the upstream job so the normal graph reruns dependents. Restarting only a downstream node is appropriate only when its input is valid and stable. If multiple nodes are selected and one is upstream of another, the downstream node will run through the normal dependency path, so selecting both may be redundant.

## How it works in practice

The media company configures an AWS Glue workflow that begins when its ingestion manifest arrives. The first job validates that every expected partner file exists and writes a batch manifest with the business date and source checksums. A crawler updates catalog metadata. Three transforms run after successful validation and cataloging, in parallel. A final publisher waits for all three transforms. The publisher writes a staging result, checks row counts and required columns, then updates the production table’s date partition using a well-defined replacement operation.

The jobs receive the same immutable batch identifier as an argument. Logs include that identifier, input paths, output paths, and Glue run ID. The team configures alerts for failed nodes and a dashboard showing each stage’s duration and last successful business date. Operators can distinguish a missing partner file from a transform failure without inferring status from clock time. The validation job fails closed when the manifest is incomplete, so no publication branch is eligible to run.

On Tuesday, transform two fails because a source column changed type. The operator checks the failed node’s logs and confirms that transforms one and three produced valid staging outputs. The team corrects the schema mapping and verifies that the failure did not leave a partial production write. The operator resumes the workflow from transform two. The workflow runs that node and its downstream publisher, while already successful independent branches remain represented in the resumed run graph. The publisher verifies all expected batch identifiers and replaces only Tuesday’s partition.

If the team instead uses Step Functions because a Lambda notification and a cross-account approval are also part of the process, its Glue task uses the optimized `.sync` integration so subsequent states wait for completion. A bounded retry handles selected transient errors. A catch path records the failure context and alerts the owner. It does not mark the batch complete or advance the production pointer. The team tests both the success and failure branches in a nonproduction state machine and confirms the execution role has only required access.

:::predict A partner corrects a source file after cataloging succeeds but validation fails. Can recovery begin at the final publish step?
Identify which stages consumed the old version. Refresh affected metadata if the format changed, validate the corrected input and rebuild dependent outputs. Publish only the validated revision.
:::

:::warning Common pitfalls
- Scheduling dependent jobs at offsets and assuming the upstream stage will always finish on time.
- Treating workflow-level `COMPLETED` as proof that every graph node succeeded.
- Starting downstream work immediately after an asynchronous job-start request.
- Retrying deterministic data errors as though they were transient service failures.
- Resuming from a failed node without checking for partial writes or existing output.
- Assuming restart automatically rolls back data or resets node state.
- Rerunning the entire graph and duplicating valid side effects from earlier jobs.
- Allowing both Glue workflows and Step Functions to make competing retry decisions.
- Omitting batch identifiers and run IDs from logs, alerts, and output locations.
:::

:::exam-lens Exam focus
- Trace the dependencies of a failed job before choosing a workflow resume point.
- Separate reusable upstream results from outputs that require recomputation.
- Identify the checks that make replay safe for downstream tables and consumers.
:::

## Summary

- Express ETL order as explicit dependencies in a Glue workflow or a Step Functions state machine.
- Use Glue workflows for Glue-centered job and crawler graphs; use Step Functions when broader service orchestration and state-level error handling are needed.
- A `.sync` Glue task waits for completion.
- Recovery must inspect node-level outcomes, correct the root cause, and account for partial side effects before resuming from the right node.
- Make each stage traceable and retry-safe so an operator can restore the affected batch without hiding or duplicating data.
