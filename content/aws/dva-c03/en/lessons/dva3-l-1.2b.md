---
id: dva3-l-1.2b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.2]
lang: en
title: "Lambda invocation types, retries, destinations and dead-letter queues"
summary: Synchronous, asynchronous and polling invocation, how each handles errors, and how destinations and dead-letter queues keep failed events.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
    title: "Invoking Lambda functions"
    checked: 2026-12-13
    expect: ["synchronous", "asynchronous"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-error-handling.html
    title: "Handling errors for an asynchronous Lambda invocation"
    checked: 2026-12-13
    expect: ["6 hours", "retries"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-retain-records.html
    title: "Capturing records of Lambda asynchronous invocations"
    checked: 2026-12-13
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-configuring.html
    title: "Configuring asynchronous invocation"
    checked: 2026-12-13
    expect: ["destination"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
    title: "Handling errors for an SQS event source in Lambda"
    checked: 2026-12-13
    expect: ["reportbatchitemfailures"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Async Lambda job silently drops failed events after retries
A support portal uploads attachments to S3. An S3 event invokes a Lambda function that scans each file and writes the verdict to DynamoDB. Last Tuesday the scanning service was down for two hours. Some files were never scanned and nobody noticed until a customer complained. You must decide how the function is invoked, how Lambda retries, and where failed events end up so that nothing disappears silently.
:::

## Compare sync, async, and event source mapping invocations

### Three ways Lambda runs your code

| Model | Who calls | Waits? | Examples | Who retries on error |
|---|---|---|---|---|
| **Synchronous** | The caller invokes and waits for the response | Yes | API Gateway, Application Load Balancer, SDK `Invoke` with `RequestResponse`, Cognito triggers | The caller |
| **Asynchronous** | The caller hands the event to Lambda's internal queue and gets `202` | No | S3, SNS, EventBridge, SDK `Invoke` with `Event` | Lambda |
| **Poll-based** (event source mapping) | Lambda polls a source and invokes your function with a batch | n/a | SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka | Depends on the source |

The S3 trigger in the scenario is asynchronous, so Lambda owns the retries.

### Synchronous errors

For a synchronous call the error comes back in the response. The caller (API Gateway, your code) decides what to do. Lambda does not retry for you. This is why clients and the SDK have their own retry logic with backoff.

### Asynchronous errors

When an asynchronous invocation fails, Lambda **retries**. By default it retries twice (three attempts in total), with a delay between attempts, and keeps the event for up to 6 hours while it retries (throttling and system errors can be retried for the whole window). You can lower the **maximum retry attempts** (0 to 2) and the **maximum event age** on the function's asynchronous configuration. If the event is still not processed it is discarded **unless** you configured a place for failures.

Two ways to keep failed events:

- **Dead-letter queue (DLQ)**: an SQS queue or SNS topic that receives the event payload after the attempts fail. This is the older feature. It carries the event with a few attributes.
- **Destinations**: a newer and richer option. You configure an **on failure** and an **on success** destination: another Lambda function, an SQS queue, an SNS topic or an EventBridge bus. A destination receives the **invocation record**: the original event, the response or the error, and context such as the request id and the approximate invocation count. AWS recommends destinations over DLQs for new work because the record shows why it failed. A DLQ and a failure destination can coexist.

The function's execution role needs permission to send to the destination (`sqs:SendMessage`, `sns:Publish`, `events:PutEvents`, `lambda:InvokeFunction`).

### Poll-based sources: batch and partial failure

With an SQS event source mapping Lambda reads a batch of messages and invokes the function once for the batch. If the function **throws**, the **whole batch** returns to the queue (after the visibility timeout) and every message is retried, including those that succeeded. To avoid reprocessing, enable **partial batch response** (`ReportBatchItemFailures`) and return the ids of the messages that failed:

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            process(record["body"])
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

Only the listed messages return to the queue. Messages that keep failing move to the **queue's dead-letter queue** after `maxReceiveCount` receives. For SQS the DLQ belongs to the queue, not to the function. Stream sources (Kinesis, DynamoDB Streams) behave differently, because records must be processed in order per shard: a failing batch blocks the shard until it succeeds or expires. The stream lesson shows the controls.

### Idempotency

Because retries and at-least-once delivery exist everywhere, your function can see the same event more than once. Design for it: use a unique request id as a key, write with a **conditional expression** (`attribute_not_exists`) so a second write fails harmlessly, or use a library such as Powertools for AWS Lambda idempotency utility that stores keys in DynamoDB.

### Invoking from code

The SDK `Invoke` call takes an `InvocationType`: `RequestResponse` (default, synchronous), `Event` (asynchronous) or `DryRun` (validate permissions only). `LogType=Tail` returns the last 4 KB of the log in the response, which is handy in tests.

**Missing permission to the destination.** Failures then vanish, and you see only an error metric.

```oca-walkthrough
{
  "id": "dva3-l-1-2b-lambda-async-flow",
  "mode": "flow",
  "platform": "AWS Lambda",
  "title": "Asynchronous Lambda invocation, retries, and Destinations",
  "caption": "AWS Lambda queues async events internally and retries twice before routing failures.",
  "trademark": "Illustrative diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {
      "id": "caller",
      "label": "Invoker",
      "sub": "Async Event call"
    },
    {
      "id": "queue",
      "label": "Internal Queue",
      "sub": "Lambda-managed"
    },
    {
      "id": "fn",
      "label": "Lambda Function",
      "sub": "Up to 2 retries"
    },
    {
      "id": "dest",
      "label": "Destination / DLQ",
      "sub": "OnFailure or OnSuccess"
    }
  ],
  "steps": [
    {
      "label": "1. Caller submits event",
      "note": "Lambda returns 202 Accepted after placing the event in its internal queue.",
      "activeNodes": [
        "caller",
        "queue"
      ]
    },
    {
      "label": "2. Function runs and retries",
      "note": "On error, Lambda retries the invocation up to two additional times with delay.",
      "activeNodes": [
        "fn"
      ]
    },
    {
      "label": "3. Route final outcome",
      "note": "Exhausted failures go to an OnFailure Destination or DLQ for triage and replay.",
      "activeNodes": [
        "dest"
      ]
    }
  ]
}
```

## Route async failures to Destinations or dead-letter queues

Configure the scanner function so failures are kept. With the AWS CLI v2:

```bash
aws lambda put-function-event-invoke-config \
  --function-name file-scanner \
  --maximum-retry-attempts 2 \
  --maximum-event-age-in-seconds 3600 \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}}'
```

Allow the role to write to the queue:

```json
{"Effect":"Allow","Action":"sqs:SendMessage",
 "Resource":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}
```

Add a CloudWatch alarm on the queue's `ApproximateNumberOfMessagesVisible` so a person is notified. When the scanning service recovers, a small function or a script reads the failure queue and re-sends the events. The delivered record has this shape (shortened):

```json
{
  "version": "1.0",
  "timestamp": "2026-11-17T09:12:44.012Z",
  "requestContext": {
    "requestId": "9c3d...", "functionArn": "arn:aws:lambda:eu-west-1:111122223333:function:file-scanner:$LATEST",
    "condition": "RetriesExhausted", "approximateInvokeCount": 3
  },
  "requestPayload": { "Records": [ { "s3": { "object": { "key": "uploads/invoice.pdf" } } } ] },
  "responseContext": { "statusCode": 200, "functionError": "Unhandled" },
  "responsePayload": { "errorMessage": "scanner unreachable" }
}
```

The `condition` shows `RetriesExhausted`, and the payload carries the original event. Now outages create a visible backlog rather than lost files.

For synchronous callers, handle errors in the caller. Calling the function from a service with the SDK looks like this:

```python
import json, boto3
lam = boto3.client("lambda")
resp = lam.invoke(FunctionName="price-quote", Payload=json.dumps({"sku": "A1"}).encode())
if resp.get("FunctionError"):             # function ran but raised an error
    raise RuntimeError(resp["Payload"].read().decode())
result = json.loads(resp["Payload"].read())
```

Note that an unhandled exception in the function returns HTTP status `200` for the `Invoke` API itself, with `FunctionError` set. A caller that checks only the status code misses it.

:::predict What advantage do Lambda Destinations offer over a simple DLQ for asynchronous invocations?
Destinations can route both success and failure outcomes with richer invocation metadata to targets such as SQS, SNS, Lambda, or EventBridge.
:::

:::warning Avoid ignoring failed retries on fire-and-forget async calls
- **Assuming Lambda retries synchronous errors.** It does not. API Gateway just returns a `502` or `500`.
- **No failure destination on an asynchronous function.** After retries the event is gone. Add a destination or DLQ and alarm on it.
- **Putting a DLQ on the Lambda function for an SQS source.** That setting applies to asynchronous invocation. For SQS configure the **queue's** redrive policy.
- **Throwing for one bad message in an SQS batch.** All messages are retried and side effects repeat. Use partial batch response.
- **Not being idempotent.** Retries, duplicates and replays will double-charge or double-email.
- **Visibility timeout shorter than the function timeout.** A message can be delivered to a second invocation while the first still runs.
:::

:::exam-lens Verify retry counts, backoff, and Destination versus DLQ behavior
- Classify an event source as synchronous, asynchronous or poll-based, and say who retries and how many times.
- Choose destinations (with the invocation record) or a DLQ to capture failed asynchronous events, and know the IAM permission needed.
- Fix a "whole batch reprocessed" symptom with partial batch response, and a "poison message blocks the shard" symptom with stream controls.
- Choose idempotent design to survive duplicates.
- Know the `Invoke` types: `RequestResponse`, `Event`, `DryRun`.

Key takeaways:

- Synchronous callers handle errors and retries. Lambda retries asynchronous events (twice by default, up to 6 hours) and keeps failures only if you configure a destination or DLQ.
- Destinations carry the full invocation record and cover both success and failure.
- SQS, Kinesis and DynamoDB Streams are polled by Lambda. Use partial batch response so one bad record does not repeat the whole batch.
- Each queue owns its DLQ. Alarm on it.
- Write idempotent handlers.
:::
