---
id: awsdeng-l-005
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-3
lang: en
title: Orchestrating a batch pipeline with Step Functions
summary: Coordinate extraction, transformation, validation, and publication as observable workflow stages.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: 'DEA-C01 Domain 1: Data Ingestion and Transformation'
  checked: '2026-12-13'
  expect:
  - 'Task 1.3: Orchestrate data pipelines.'
- url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
  title: What is AWS Step Functions?
  checked: '2026-12-13'
  expect:
  - a series of event-driven steps
- url: https://docs.aws.amazon.com/glue/latest/dg/workflows_overview.html
  title: AWS Glue workflows overview
  checked: '2026-12-13'
  expect:
  - The static view indicates the design of the workflow.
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
A regional retailer receives a compressed sales file from each store every night. A Glue job converts the files to partitioned Parquet, but analysts sometimes query a partition before its quality check finishes. The data team needs an explicit workflow that waits for each stage, stops publication on failure, and leaves enough execution history to diagnose a missed delivery.
:::

## What you need to know

### Model the workflow as state transitions

AWS Step Functions coordinates tasks and control flow in a state machine. A state can invoke supported AWS integrations, evaluate a choice, wait, run work in parallel, or handle errors. The workflow definition describes what happens next. That makes dependency order visible instead of burying it in a script that starts several jobs and hopes they finish in time.

For this retailer, a useful sequence is: confirm the object exists, start the transform, validate its output, update the catalog, and mark the batch ready. The catalog update is downstream of validation. If validation fails, the workflow should enter a failure path and avoid the ready marker. A successful Glue job only establishes that the job completed according to its own execution; it does not prove that the result meets the retailer's business rules.

Step Functions offers service integrations so a state machine can call AWS services directly. A workflow can also invoke Lambda for a small decision or custom check. Keep transformation in a service suited to the volume and processing pattern. A workflow coordinates work; it should not become a second data engine that moves large datasets through state input and output.

### Choose orchestration boundaries

AWS Glue workflows can orchestrate Glue jobs, crawlers, and triggers around Glue ETL activity. Step Functions is a broader workflow service for coordinating AWS services and control flow. Choose based on the boundary of the process. A Glue-centered ETL chain with Glue resources may fit a Glue workflow. A process that includes delivery checks, branching, notifications, and multiple service integrations may be easier to reason about as a Step Functions state machine.

The orchestration layer should pass identifiers and small metadata, such as a bucket, key, batch date, or job run identifier. It should not pass the full sales file between states. The file remains in durable storage, while each task receives enough context to locate its input and write its output. This keeps workflow payloads focused and makes retries less likely to duplicate data movement. Glue provides static and dynamic workflow views. The static view describes the design; the dynamic view shows recent run information, including job and crawler status and error details. That distinction helps an operator compare intended dependencies with the actual run. A static graph can look correct while a specific execution is waiting on a trigger or has failed at one node. For either orchestrator, alert on the operational outcome that matters, such as a batch not reaching ready by its deadline, rather than only on whether a start request was accepted.

### Separate success from readiness

A workflow can be technically successful while the dataset is operationally unusable. Define an explicit validation task that checks expected partitions, schema compatibility, and business constraints. Then let a later state publish a ready marker or update a catalog only when the check passes. This protects consumers from interpreting an incomplete batch as complete.

A retry is appropriate for a transient service error, such as a temporary dependency failure. It is not a remedy for invalid data or a missing required file. Route permanent errors to a failure state, retain the batch identity, and notify the responsible operator. If a task may be retried after a timeout, design its side effects to be repeatable or detect prior completion.

| Orchestration choice | Good fit | Boundary to watch |
|---|---|---|
| Step Functions | Multi-service flow with branching and explicit error paths | Keep payloads small and task side effects safe to retry |
| Glue workflow | ETL coordination centered on Glue jobs, crawlers, and triggers | Use a broader orchestrator if the process spans many service types |
| One scheduled script | A small, simple task with limited dependencies | Avoid hidden sequencing and weak failure visibility as stages grow |

## How it works in practice

The team uses an S3 object-created event to start a state machine with the incoming object key and expected batch date. The first state verifies that the key belongs to the expected prefix. A task then starts the Glue transform and waits for its completion. A following validation task checks the output manifest and record counts. Only a passing result reaches the catalog update and ready notification.

An illustrative Amazon States Language fragment can express the control flow. Service integration parameters must match the selected integration and the job's actual arguments; this example focuses on the decision structure.

```json
{
  "StartAt": "Transform",
  "States": {
    "Transform": {
      "Type": "Task",
      "Resource": "arn:aws:states:::glue:startJobRun.sync",
      "Parameters": {
        "JobName": "nightly-sales",
        "Arguments": {
          "--source_key.$": "$.key",
          "--batch_date.$": "$.batch_date"
        }
      },
      "Next": "Validate"
    },
    "Validate": {
      "Type": "Task",
      "Resource": "arn:aws:lambda:REGION:ACCOUNT:function:validate-sales",
      "Next": "PublishReady",
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "Failed"}]
    },
    "PublishReady": {"Type": "Task", "End": true},
    "Failed": {"Type": "Fail", "Cause": "Batch validation failed"}
  }
}
```

In deployment, replace the illustrative Lambda ARN with the actual function ARN and ensure the state machine role can invoke only the required Glue job and validation function. Configure the workflow's retry policy for known transient failures rather than applying a blanket retry to every error. Give each run a batch identifier that can be correlated with the S3 object, Glue run, validation result, and downstream notification.

Before enabling the event trigger, exercise the workflow with a valid file, a missing expected field, a failed Glue run, and a duplicate event. Confirm that the invalid cases cannot reach `PublishReady`. Check the execution history to see which state failed and what sanitized input was passed. Avoid embedding customer records or credentials in state data; pass references and operational metadata instead.

:::predict Every scheduled job finished successfully, but the manifest names one more store than the published report. Which condition should control publication?
Reconcile expected store IDs with validated input and output before publishing. Report the missing store separately. Successful processing of received files does not establish that all stores reported.
:::

:::warning Common pitfalls
- **Treating a completed transform as validated data.** Add a separate check for the dataset's contract and business constraints.
- **Starting downstream work without waiting for the dependency.** Use a completion-aware integration or an explicit status check.
- **Retrying every failure.** Retry transient faults and route invalid input to a terminal failure path.
- **Passing large records through state data.** Keep files in storage and pass object identifiers and small metadata.
- **Publishing a partition before the catalog or quality stage is ready.** Put publication after all required gates.
- **Assuming the trigger delivers an event exactly once.** Make tasks tolerate duplicate starts or detect an already processed batch.
:::

:::exam-lens Exam focus
- Identify when a workflow service is needed to coordinate dependent stages.
- Distinguish broad service orchestration from Glue-centered ETL workflow coordination.
- Place validation and publication after successful transformation.
- Match retry behavior to transient failures and make repeated side effects safe.
- Use execution history and run identifiers to trace a failed stage.
:::

## Summary

- A state machine makes dependencies, branching, and failure handling explicit.
- Keep orchestration payloads small and leave datasets in durable storage.
- Validate output before updating catalogs or announcing readiness.
- Select Step Functions or Glue workflows based on the services and control flow involved.
- Design retries and duplicate-event handling around safe, repeatable side effects.
