---
id: awsdeng-l-018
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-1
lang: en
title: Coordinate ETL jobs with Step Functions
summary: Use Step Functions service integration to run Glue jobs in sequence and make orchestration state observable.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-glue.html
  title: Start an AWS Glue job with Step Functions
  checked: '2026-12-13'
  expect:
  - The Run a Job (.sync) integration pattern is available
  - glue:GetJobRun
- url: https://docs.aws.amazon.com/step-functions/latest/dg/service-integration-iam-templates.html
  title: IAM policies for integrated services
  checked: '2026-12-13'
  expect:
  - Additional permissions for tasks using .sync
  - glue:GetJobRun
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
A logistics company has a daily pipeline that validates manifests, runs a Glue transformation, and checks whether the output meets a row-count threshold. Today, a Lambda function starts the job and polls its status with custom retry code. The team wants explicit workflow state, readable failures, and a controlled path to validation.
:::

## What you need to know

### Choose the orchestration boundary

AWS Step Functions coordinates task state and transitions. AWS Glue performs the ETL work. This boundary lets each service do its intended job: the state machine decides what runs next, while the Glue job reads and transforms data. The optimized Glue integration supports StartJobRun and the Run a Job .sync pattern. With .sync, the task waits for the Glue run to finish before the workflow advances. A request-response integration can return after starting the job, but then the state machine must separately model status checking if later work depends on completion.

### Understand the synchronous job task

The Glue integration uses the StartJobRun API. In a Step Functions definition, the optimized resource ARN ends with glue:startJobRun.sync. Parameters in Step Functions use PascalCase, such as JobName, even when the underlying service API uses another naming convention. The integration response normally contains JobRunID, and the optimized integration also returns JobName. Use a named Glue job that has already been deployed and pass only the run-specific arguments needed for this execution.

### Grant monitoring permissions

A synchronous task needs permission to start the Glue run and to learn whether it completed. The Step Functions documentation identifies glue:GetJobRun and glue:GetJobRuns as permissions associated with monitoring, and the integration may also need BatchStopJobRun. An execution role missing status permissions can leave the task unable to determine completion. Review the generated policy and scope permissions as narrowly as supported by the workflow. Do not copy a broad sample policy without checking its resource scope and the account’s deployment model.

### Model decisions and failures

A state machine can branch after a task, retry selected errors, or route a failure to a catch path. Retries should be bounded and based on failure type. A transient capacity problem may justify a retry with a delay, while invalid input usually needs quarantine and operator review. Avoid retrying every error identically. A task timeout is a workflow control, not proof that the Glue job stopped. Check downstream execution and cancellation behavior before designing timeout recovery. Make the workflow record include the source manifest or partition so an operator can trace a run.

### Keep workflow inputs deliberate

Pass stable identifiers and parameters rather than embedding large datasets in state input. Store files in S3 and pass bucket, key, date, and job parameters. Validate that external event fields are present and expected before starting the expensive task. Include a run identifier in logs and output metadata. This gives operators a common search key across Step Functions execution details, Glue run history, and output manifests without confusing a successful state transition with verified business correctness.

## How it works in practice

### Worked sequence

The logistics workflow receives a manifest location and batch date. Its first state validates that the manifest is present and within the approved prefix. A Glue task then starts the transform and waits for completion. The next state checks a compact validation result written by the job. A successful result proceeds to publication; an unacceptable row count goes to quarantine and emits an alert. A catch path records the failure category and execution identifier. Use a job task similar to this excerpt, with the actual job name and input parameters supplied by the deployment. The role needs start and monitoring permissions. In a lower environment, deliberately test invalid input, a job failure, and a retryable service error. Confirm that the execution graph reports the relevant state and that a timed-out execution does not leave an unnoticed Glue run continuing in the background. Store only identifiers and status summaries in execution data; keep bulk data in S3.

### Synchronous Glue task

The optimized integration waits for the Glue run before moving to the next state. Use the deployed job name and pass only the run-specific arguments required by its script.

```json
{
  "Type": "Task",
  "Resource": "arn:aws:states:::glue:startJobRun.sync",
  "Arguments": { "JobName": "transform-daily-claims" },
  "Next": "ValidateOutput"
}
```

### Compare orchestration patterns

| Pattern | State machine behavior | Use when |
| --- | --- | --- |
| Glue .sync task | Waits for the job outcome | Later states depend on completed ETL |
| Request response | Returns after starting the API action | The workflow handles status separately |
| Glue workflow | Coordinates Glue jobs and crawlers | The pipeline is primarily a Glue graph |

### Run visibility and operational handoff

A state machine execution gives the operator a sequence of named states and a terminal outcome. Name states by action, such as ValidateManifest, TransformBatch, and CheckOutput, rather than generic labels such as Task1. This improves the usefulness of execution history during a shift handoff. Keep the error branch specific enough to distinguish a rejected input from an unavailable dependency. The state history should point to a compact error code or object key, while detailed stack traces remain in the job logs.

The deployment should version the state machine definition alongside the Glue job code and its job parameters. A change to a task resource, retry policy, or input path can alter behavior even if the transformation script is unchanged. Review those changes together. In the change plan, identify the execution role, the Glue job name, the data prefix, and the expected output marker. A successful state machine update does not validate that the job has compatible arguments or that the output destination is writable.

For a long-running job, establish an operator procedure for checking both the Step Functions execution and the Glue run. If the execution appears stalled, compare their timestamps and states before restarting. Avoid launching a second execution until the first run’s output and cancellation state are understood. A run identifier passed to the job can help correlate logs and prevent two attempts from writing the same partition concurrently. These checks turn workflow visibility into a recovery tool instead of a dashboard that merely shows green or red.

:::predict A workflow starts a transformation and immediately publishes the previous day's manifest. The start request succeeded. What should control the transition to publication?
Wait for the intended run to complete successfully and verify its dated output. Carry the run identity through the state transitions. Acceptance of a start request cannot establish completion.
:::

```oca-lab
{
  "id": "awsdeng-018-review",
  "type": "branch",
  "title": "Advance a manifest workflow",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The transform is still running. Yesterday's output prefix exists. What evidence should the workflow wait for?",
      "choices": [
        {
          "label": "Any nonempty output directory.",
          "verdict": "avoid",
          "outcome": "The workflow can publish yesterday's data.",
          "explain": "Existing files are unrelated to the active run unless reconciled."
        },
        {
          "label": "A successful result for today's run and its expected files.",
          "verdict": "best",
          "outcome": "The decision follows the active execution.",
          "explain": "A reused prefix may contain older results.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The transform finishes but the validation report rejects a shipment. What should happen?",
      "choices": [
        {
          "label": "Hold publication under the agreed quality rule.",
          "verdict": "best",
          "outcome": "The rejected shipment can be investigated.",
          "explain": "Technical completion and business acceptance are separate checks."
        },
        {
          "label": "Mark the report valid because the job finished.",
          "verdict": "avoid",
          "outcome": "Consumers receive an unresolved discrepancy.",
          "explain": "The job reported a quality failure."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using the non-sync task when later states require job completion.** Model completion explicitly or use the supported .sync integration.
- **Granting StartJobRun but omitting status polling permissions.** Check the execution role for monitoring actions.
- **Assuming a Step Functions timeout necessarily cancels Glue work.** Verify the downstream run and define cleanup.
- **Retrying deterministic data errors as if they were transient.** Route malformed input to a review path.
- **Passing entire records through workflow state.** Pass object references and small control values.
:::

:::exam-lens Exam focus
- Recognize the optimized Glue StartJobRun integration and .sync behavior.
- Use PascalCase fields in Step Functions service task parameters.
- Identify the additional IAM permissions needed to monitor a synchronous Glue job.
- Separate orchestration decisions from ETL transformation logic.
:::

## Summary
- Use Step Functions to coordinate workflow state and AWS Glue to perform ETL; the optimized `glue:startJobRun.sync` task waits for job completion.
- Use PascalCase task parameters such as `JobName`, a deployed Glue job, and only the run-specific arguments it needs.
- Give the execution role permission to start and monitor the job, including the required Glue status actions and any applicable stop action.
- Model retries and catch paths by failure type; a Step Functions timeout does not prove that the Glue run stopped.
- Pass object references and small control values, then correlate the state-machine execution, Glue run, and output with a run identifier.
