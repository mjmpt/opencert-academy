---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Serverless architectures: Lambda, Fargate, API Gateway and Step Functions"
summary: "Decide when to use serverless compute and design APIs and workflows with Lambda, API Gateway and Step Functions."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda?"
    checked: 2026-11-23
    expect: ["lambda", "serverless"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-11-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
    title: "What is Amazon API Gateway?"
    checked: 2026-11-23
    expect: ["api gateway", "rest api"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
    title: "What is Step Functions?"
    checked: 2026-11-23
    expect: ["state machine", "workflow"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-11-23
    expect: ["fargate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A startup builds a photo-sharing backend. Traffic is spiky: nearly nothing at night and large bursts after marketing emails. The team of four has no operations staff. Uploaded photos must be resized, scanned and indexed, and a new user signup flow includes several steps that can fail and must be retried. They want no servers to patch, costs that follow usage and a design that scales without capacity planning.

## What you need to know

### What serverless means

A serverless service has no servers for you to provision or patch, scales automatically with demand, has built-in high availability and charges for use rather than for idle capacity. The main serverless building blocks on AWS are Lambda (compute), Fargate (containers), API Gateway (APIs), Step Functions (workflows), DynamoDB, S3, SQS, SNS, EventBridge and Aurora Serverless.

### AWS Lambda

Lambda runs your code in response to events, in functions. Key properties:

- **Triggers**: S3 events, API Gateway, SQS, SNS, EventBridge, DynamoDB Streams, Kinesis and more.
- **Configuration**: memory from 128 MB to 10,240 MB. CPU is allocated in proportion to memory, so a CPU-bound function is often faster and sometimes cheaper with more memory. Timeout up to 15 minutes. Ephemeral storage up to 10,240 MB in `/tmp`.
- **Concurrency**: each simultaneous request needs one execution environment. An account has a default Regional concurrency quota (1,000 per Region, which can be raised). **Reserved concurrency** guarantees and caps a function's share. **Provisioned concurrency** keeps environments initialized to remove cold start latency.
- **Cold starts**: the first request in a new environment pays an initialization delay. Reduce it with smaller packages, lighter runtimes, provisioned concurrency or SnapStart on supported runtimes.
- **Invocation types**: synchronous (API Gateway waits), asynchronous (S3 and SNS, with retries and a DLQ or on-failure destination) and event source mapping (Lambda polls SQS, Kinesis, DynamoDB Streams).
- **VPC access**: a function can attach to private subnets to reach an RDS database. Use RDS Proxy to avoid exhausting database connections.
- **Layers and container images** package dependencies. Lambda functions are stateless, so state lives in DynamoDB, S3 or ElastiCache.

Lambda fits short, event-driven, spiky work. It is a poor fit for long-running processes over 15 minutes, for steady high-volume jobs where a container or instance is cheaper, and for workloads that need specialized hardware.

### AWS Fargate

Fargate is a serverless compute engine for containers on ECS and EKS. You define CPU and memory per task or pod, and AWS runs it without you managing EC2 instances. It suits long-running services, tasks beyond Lambda's limits, and teams that already use containers. Fargate has no 15-minute limit.

### Amazon API Gateway

API Gateway creates, publishes and secures APIs at any scale.

| Type | Use |
|---|---|
| REST API | Full feature set: API keys, usage plans, request validation, caching, WAF, resource policies, private APIs |
| HTTP API | Lower cost and latency, JWT authorizers, simpler features |
| WebSocket API | Two-way communication, chat and live dashboards |

It integrates with Lambda, HTTP backends, other AWS services and VPC resources through VPC links. Features to know: throttling (default account-level limit with per-stage and per-method overrides), a response **cache** for REST APIs, stages and canary releases, authorizers (IAM, Cognito, Lambda), and request and response transformation. API Gateway returns HTTP 429 when throttled.

### AWS Step Functions

Step Functions orchestrates workflows as **state machines** defined in Amazon States Language. States include Task, Choice, Parallel, Map, Wait, Pass, Succeed and Fail. Built-in retry and catch, error handling and visual execution history remove the need for custom coordination code. Two workflow types exist:

| Type | Duration | Typical use |
|---|---|---|
| Standard | Up to one year, exactly-once workflow execution | Long-running business processes, human approval |
| Express | Up to five minutes, at-least-once, very high rates | Streaming data processing, IoT, high-volume event handling |

Step Functions integrates directly with more than 200 AWS services, so many steps need no Lambda code. Use it rather than chaining Lambda functions that call each other, which creates coupling and hides failures.

### Other managed building blocks

AWS Transfer Family offers managed SFTP, FTPS and FTP endpoints backed by S3 or EFS, so a legacy partner integration needs no server. Amazon Cognito handles sign-in. AWS AppSync provides managed GraphQL. Choosing **purpose-built managed services** removes operational work: use DynamoDB rather than a self-managed key-value store, SQS rather than a self-run broker.

## How it works in practice

Photo pipeline:

1. The mobile app uploads a photo to S3 with a presigned URL.
2. The S3 event invokes a Lambda function that creates thumbnails (memory set to 1,024 MB after testing).
3. A Step Functions Standard workflow runs: scan the image with Amazon Rekognition, branch on the result with a Choice state, write metadata to DynamoDB and notify the user through SNS. Each task has a retry with exponential backoff and a Catch that routes to a failure handler.
4. API Gateway (HTTP API with a JWT authorizer from Cognito) exposes the photo list from a Lambda function that reads DynamoDB.
5. Reserved concurrency of 200 on the thumbnail function protects the database and other functions from a flood.

An excerpt of a state machine with retry:

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": { "FunctionName": "scan-image", "Payload.$": "$" },
      "Retry": [{ "ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2, "MaxAttempts": 3, "BackoffRate": 2 }],
      "Catch": [{ "ErrorEquals": ["States.ALL"], "Next": "NotifyFailure" }],
      "Next": "SaveMetadata"
    },
    "SaveMetadata": { "Type": "Succeed" },
    "NotifyFailure": { "Type": "Fail" }
  }
}
```

Set memory and timeout from the CLI:

```bash
aws lambda update-function-configuration --function-name thumbnailer --memory-size 1024 --timeout 60
```

## Common pitfalls

- **Using Lambda for a job that runs for an hour.** The limit is 15 minutes. Use Fargate or Batch.
- **Letting Lambda scale into a database.** Thousands of concurrent connections can overwhelm RDS. Use RDS Proxy or reserved concurrency.
- **Storing state in the function.** Environments are reused or discarded at will. Use DynamoDB or S3.
- **Chaining functions with direct calls.** Use Step Functions or queues.
- **Treating API keys as authentication.** Use authorizers.
- **Ignoring cold starts for latency-critical paths.** Use provisioned concurrency or a different compute model.

## Exam focus

- Decide when serverless fits, and when containers or instances fit better.
- Size Lambda with memory, timeout and concurrency, and know its limits.
- Select the API Gateway type and an authorization method.
- Choose Step Functions for orchestration, with Standard versus Express.
- Use Transfer Family and other managed services instead of self-run servers.

## Summary

- Serverless services scale automatically, need no patching and charge for use.
- Lambda runs short event-driven code: up to 15 minutes, up to 10,240 MB, concurrency controls.
- Fargate runs containers without servers and has no short time limit.
- API Gateway publishes REST, HTTP and WebSocket APIs with throttling, caching and authorizers.
- Step Functions coordinates steps with retry and error handling.
- Use managed, purpose-built services to reduce operations.
