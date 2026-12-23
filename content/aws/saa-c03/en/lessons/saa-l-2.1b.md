---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Serverless architectures: Lambda, Fargate, API Gateway and Step Functions"
summary: "Separate request handling from asynchronous media processing and verify retry behavior in a Step Functions workflow."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Uploads arrive faster than the workers can process them
A small media team accepts photo uploads. After a campaign, the backend times out while it creates thumbnails and scans images. The team needs users to see a durable upload with a pending status, then see the result when processing finishes. It must handle repeats and inspect failed jobs without maintaining a fleet of web servers.
:::

## Decide when the browser can leave

The user requests permission to upload, sends the object to S3 using the returned presigned URL, then asks the API for processing status. Store status durably with a stable upload ID. The service can acknowledge storage while showing that processing is pending. A worker can consume an upload notification or a queued job and use the ID to avoid creating multiple public records. Before kicking off another job after a timeout, the worker can inspect which steps are already recorded.

Use an Amazon API Gateway HTTP API for a simple status API with a JWT authorizer and a Lambda integration. If the requirement includes API Gateway usage plans with API keys, a managed API cache or features available only on REST APIs, choose a REST API. API keys identify clients for usage plans and an authorizer controls access. Use a WebSocket API if the application needs a two-way connection for live progress updates. Polling a status endpoint is an alternative if the team does not need a persistent connection.

Plan where the client learns about backpressure. API Gateway can throttle incoming requests. A caller that receives HTTP 429 can wait and retry with a limit. A queue gives the system a separate place to hold accepted work until workers are ready. Keep the queue age and failure metrics visible to the team. A successful response from the upload API does not prove that the queued scan progressed.

## Set boundaries for bursty and long-running work

| Work | AWS option | Design boundary |
|---|---|---|
| Resize a thumbnail in seconds | Lambda | Choose memory, timeout and concurrency from the measured work |
| Transcode a batch that can take 100 minutes | Fargate task with ECS | Size CPU and memory and observe task completion |
| Wait for multiple steps and record failures | Step Functions | Choose workflow type and define task retry and catch behavior |
| Hold jobs when the downstream service is saturated | SQS | Track the backlog and make the worker safe to repeat |

An on-demand Lambda Event Function invocation can run for up to 30 minutes. Lambda Managed Instances also supports up to 30 minutes for synchronous invocations and up to 90 minutes for eligible asynchronous and event source mapping invocations. Amazon MQ and Amazon DocumentDB event source mappings are exceptions to the 90-minute limit. For on-demand functions, configured memory also determines CPU allocation. Try a larger memory setting in a training environment, then compare duration and compute cost for the same input set before choosing it. Temporary storage can hold intermediate files during processing. Write final records and derived objects durably so an execution environment can be replaced without losing application state.

Reserved Lambda concurrency both sets aside a share of the account's concurrency for a function and caps how many concurrent executions that function can have. Use it to protect a database or another dependency once you have measured an appropriate concurrency level. Provisioned concurrency initializes environments in advance for predictable startup needs and incurs a capacity cost. If the API needs fast photo status responses but thumbnail work arrives in bursts, they can be different functions with distinct concurrency settings. Confirm account and Region quotas before configuring reservations.

Fargate supplies compute for containers in services such as Amazon ECS. The team supplies the image and task requirements, such as CPU and memory, and AWS operates the underlying compute. A 100-minute uninterrupted transcoding job can run as an ECS task because it exceeds the longest single Event Function invocation described above. Keep application logs and job state outside the container. Decide how the caller knows a Fargate task stopped, how intermediate results are written and which failed jobs may be retried.

## Adapt the vendor's bounded retry example

The AWS Step Functions guide includes a [Retry with MaxDelaySeconds example](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html) and an [optimized Lambda invocation example](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html). Combine those patterns in a sample JSONPath workflow. The sample function name and upload workflow are illustrative. Give a real workflow permission to call its specific Lambda function and verify the function's response contract before deploying it.

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

If Lambda throttles the call on every attempt, the waits before retries are two, four and five seconds. The retry budget is three additional attempts after the initial invocation. When retries are exhausted, the catcher stores the error output at `scanError` on an object-shaped input and transfers control to `ProcessingFailed`. A successful function response ends this sample. In the complete system, connect its successful result to a step that decides what to do with the scan and sets the relevant status. A malformed image that will always fail validation is a different case from temporary throttling. Additional retries on a permanent failure consume time without recovering the job.

To check the definition without creating a state machine, save the JSON as `photo-scan.asl.json` and use the [documented validation command](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html). Use configured AWS CLI v2 credentials in your sandbox and its Region.

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

Inspect the result and diagnostic messages. An `OK` result can still contain warnings. A successful syntax validation does not test the execution role, the real function or its response. In an isolated exercise, test the successful result and a controlled temporary failure. Confirm that duplicate events for one upload do not publish multiple records. Use the same upload ID through each step so a retry can identify any completed operation.

Use a known training object and record the time the API accepts its upload, the time the first workflow task starts and the time the application shows a final status. During the failure exercise, retain the input upload ID, the error name and the attempt timing. That lets an operator distinguish a slow backlog from retry delays after the workflow has started. If the operator replays a job, reuse its ID and ensure a completed thumbnail or metadata record can be recognized. For example, a thumbnail can use a key based on the input object version and selected dimensions. Check that the retry does not overwrite a newer output when a user uploaded a replacement image.

The sample catches errors it can handle at the task level. Review the documented error matching rules before using `States.ALL` as a general fallback. Keep an alarm for executions that terminate without writing a final application status.

## Choose a workflow type around the business process

Step Functions Standard provides durable execution history, supports workflows up to one year and can wait for activities such as a review. Standard workflow execution has exactly-once semantics, while configured retries can intentionally invoke a task again. Design external operations that can recognize repeated work. Express workflows run up to five minutes. Asynchronous Express provides at-least-once execution. Synchronous Express provides at-most-once execution. Their retry, logging and integration requirements deserve a separate check before switching workflow types. Select the workflow type from the maximum duration, integration pattern and business effect of repetition.

:::exam-lens Match processing, orchestration and admission to separate requirements
A request can return while downstream work continues. A Lambda function executes a task, Step Functions coordinates steps, and a queue buffers work. A job that cannot meet the Lambda time limit needs an execution environment that supports its duration. When a question asks for reliable retries, verify what a repeat would do to data already written.
:::
