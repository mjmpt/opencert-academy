---
id: dva3-l-4.1
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-4.1]
lang: en
title: "Root cause analysis: CloudWatch Logs Insights, metrics and AWS X-Ray traces"
summary: "Find why an application fails: read Lambda and API Gateway errors, query logs with CloudWatch Logs Insights, follow requests with AWS X-Ray service maps and traces, and interpret common HTTP and service error codes."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-enabling-xray.html
    title: "Set up AWS X-Ray with API Gateway REST APIs"
    checked: 2026-12-23
    expect: ["REST APIs", "active tracing"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html
    title: "Analyzing log data with CloudWatch Logs Insights"
    checked: 2026-12-13
    expect: ["logs insights"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax.html
    title: "CloudWatch Logs Insights query syntax"
    checked: 2026-12-13
    expect: ["filter", "stats"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
    title: "What is AWS X-Ray?"
    checked: 2026-12-13
    expect: ["trace", "segment"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-concepts.html
    title: "AWS X-Ray concepts"
    checked: 2026-12-13
    expect: ["annotations", "subsegment"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
    title: "Sending Lambda function logs to CloudWatch Logs"
    checked: 2026-12-13
    expect: ["log group"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html
    title: "Throttle requests to your REST APIs (API Gateway)"
    checked: 2026-12-13
    expect: ["throttl", "429"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
    title: "Content Domain 4: Troubleshooting and Optimization (DVA-C03)"
    checked: 2026-12-13
    expect: ["Use AWS AI tools to analyze errors and to generate troubleshooting suggestions", "Interpret application metrics, logs, and traces"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/troubleshooting.html
    title: "Troubleshooting CloudFormation"
    checked: 2026-12-13
    expect: ["stack events", "failure event"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
    title: "Coding agents (AWS Quick)"
    checked: 2026-12-13
    expect: ["use Kiro to refactor a module", "delegate tasks"]
  - url: https://aws.amazon.com/documentation-overview/kiro/
    title: "Kiro Documentation (AWS)"
    checked: 2026-12-13
    expect: ["generating code, tests", "Spec-driven coding"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft

---

:::brief Intermittent 504 timeouts cross API Gateway, Lambda, and DynamoDB
At 09:40 the support queue fills with "checkout failed" tickets. The API Gateway dashboard shows 5xx errors rising from almost zero to 8 percent, and p99 latency jumping from 300 ms to 6 seconds. Nothing was deployed today. The on-call developer must find the cause before the 10:30 incident call: is it the code, a dependency, a quota or bad data? This lesson walks through the evidence AWS gives you and how to read it quickly.
:::

## Correlate CloudWatch Logs Insights, metrics, and AWS X-Ray traces

### Start from symptoms, then narrow

A root cause analysis moves from the user-visible symptom to the component that failed and then to the reason. On AWS the main evidence sources are:

- **CloudWatch metrics**: counts and durations per service (API Gateway `5XXError`, `4XXError`, `Latency`, `IntegrationLatency`; Lambda `Errors`, `Throttles`, `Duration`, `ConcurrentExecutions`; DynamoDB `ThrottledRequests`, `ConsumedReadCapacityUnits`; SQS `ApproximateAgeOfOldestMessage`).
- **CloudWatch Logs**: what the code and services wrote. Each Lambda function writes to the log group `/aws/lambda/<function-name>`, with one log stream per execution environment. Lambda adds `START`, `END` and `REPORT` lines; the `REPORT` line shows duration, billed duration, memory used and init duration on cold starts.
- **AWS X-Ray traces**: the path of a single request across services, with timing per segment.
- **AWS CloudTrail**: who changed what in the account (a deleted permission, a changed setting).

### Reading API Gateway latency

`Latency` is the full time API Gateway takes to answer. `IntegrationLatency` is the time spent in the backend (for example Lambda). If both rise together, the backend is slow. If only `Latency` rises, look at API Gateway itself: authorizers, mapping templates, throttling. API Gateway REST integrations time out after a maximum integration timeout (29 seconds by default), which the client sees as a 504.

### Common error codes and what they usually mean

| Code or error | Where | Usual cause |
|---|---|---|
| 400 Bad Request | API Gateway, SDK | Invalid input, request validation failed |
| 403 Forbidden / AccessDenied | API Gateway, any service | Missing IAM permission, authorizer denied, wrong resource policy, WAF block |
| 404 Not Found | API Gateway | Wrong path or stage, API not redeployed |
| 429 Too Many Requests | API Gateway | Throttling by account, stage, method or usage plan limits |
| 500 Internal Server Error | API Gateway with Lambda | Lambda returned an unhandled error or a malformed proxy response |
| 502 Bad Gateway | API Gateway with Lambda proxy | Function response not in the expected format |
| 503 / 504 | API Gateway | Backend unavailable or integration timeout |
| `ThrottlingException`, `ProvisionedThroughputExceededException` | SDK calls | Service quota or DynamoDB capacity exceeded; retry with backoff |
| `TooManyRequestsException` | Lambda Invoke | Concurrency limit reached |
| `Task timed out after N seconds` | Lambda logs | Function hit its timeout, often waiting on a slow dependency |

### CloudWatch Logs Insights

Logs Insights runs queries over one or more log groups for a time range. Commands are piped: `fields`, `filter`, `stats`, `sort`, `limit`, `parse`. It discovers fields in JSON logs automatically, and for Lambda it exposes `@duration`, `@billedDuration`, `@maxMemoryUsed`, `@initDuration` and `@requestId` from the `REPORT` lines. Structured JSON logs make queries much easier than free text.

### AWS X-Ray

X-Ray collects **traces**. A trace follows one request (identified by a trace ID passed in the `X-Amzn-Trace-Id` header) and is made of **segments** (one per service that handled the request) and **subsegments** (downstream calls, such as a DynamoDB `PutItem` or an HTTP call to a partner API). **Annotations** are indexed key-value pairs you can filter on (for example `customer_tier = "gold"`); **metadata** is extra data that is not indexed. The **service map** (trace map) draws every service and the error and latency rate between them, so a red node points at the failing dependency. **Sampling rules** decide how many requests are traced (by default the first request each second and a percentage of additional requests).

To trace Lambda, turn on **active tracing** for the function; for an API Gateway REST API, enable X-Ray tracing on the stage. Downstream AWS SDK calls appear as subsegments when the SDK is instrumented (X-Ray SDK or AWS Distro for OpenTelemetry).

### Other quick checks

- **Recent changes**: CloudTrail event history for `UpdateFunctionConfiguration`, `PutRolePolicy`, `UpdateTable` and similar.
- **Quotas**: Service Quotas console and Lambda `Throttles` metric.
- **Dead-letter queues and failure destinations**: messages there show which inputs failed.

### Deployment evidence and AI troubleshooting assistance

When a release fails, collect the service output before changing code. In CodeBuild, identify the failed phase and open its build log and test report. For CodeDeploy, inspect the deployment status, lifecycle event, and agent or function logs associated with that event. For a CloudFormation deployment, read stack events to identify the first resource that failed and inspect its reason. For ECS, compare service events with the stopped task reason and the container log stream. Preserve the deployment identifier and timestamp so these records can be compared with the application trace.

DVA-C03 includes AWS AI tools that analyze errors and suggest troubleshooting steps. An assistant can summarize an error excerpt or explain a likely cause. Give it only the minimum approved context, then verify the suggestion against the source logs, metrics, trace, and service documentation. Reproduce the issue or test the proposed fix in a nonproduction environment. A generated explanation is a lead for investigation. The evidence and a controlled change establish the root cause.

AWS Quick can delegate code analysis or debugging work to Kiro. Share a sanitized error excerpt and the relevant function, then verify every suggestion against AWS logs, metrics, traces, and service documentation.

```oca-walkthrough
{
  "id": "dva3-l-4-1-observability-flow",
  "mode": "flow",
  "platform": "CloudWatch and AWS X-Ray",
  "title": "Tracing a slow request across AWS services",
  "caption": "Trace IDs correlate logs, metrics, and segments across distributed hops.",
  "trademark": "Illustrative diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {
      "id": "apigw",
      "label": "API Gateway",
      "sub": "Trace header added"
    },
    {
      "id": "lambda",
      "label": "Lambda",
      "sub": "Handler segment"
    },
    {
      "id": "ddb",
      "label": "DynamoDB",
      "sub": "Subsegment latency"
    },
    {
      "id": "xray",
      "label": "X-Ray & Logs",
      "sub": "Root cause view"
    }
  ],
  "steps": [
    {
      "label": "1. Trace starts at edge",
      "note": "API Gateway attaches a trace ID header as the request enters.",
      "activeNodes": [
        "apigw"
      ]
    },
    {
      "label": "2. Lambda records segment",
      "note": "Active tracing captures initialization time and handler duration.",
      "activeNodes": [
        "lambda"
      ]
    },
    {
      "label": "3. Capture downstream subsegment",
      "note": "The instrumented SDK records latency and retries for DynamoDB calls.",
      "activeNodes": [
        "ddb"
      ]
    },
    {
      "label": "4. Correlate in X-Ray and Logs Insights",
      "note": "Filter slow traces and inspect matching structured logs using the shared request ID.",
      "activeNodes": [
        "xray"
      ]
    }
  ]
}
```

## Isolate slow downstream segments from function execution time

The on-call developer works through the evidence.

**1. Metrics.** API Gateway `IntegrationLatency` rises with `Latency`, so the backend is slow. Lambda `Errors` are up, `Throttles` are zero, and `Duration` for the checkout function is near its 6-second timeout.

**2. Logs Insights** on `/aws/lambda/checkout` for the last hour:

```
fields @timestamp, @requestId, @message
| filter @message like /Task timed out/ or level = "ERROR"
| sort @timestamp desc
| limit 50
```

Most errors are `Task timed out after 6.00 seconds`. A second query compares durations per five minutes:

```
filter @type = "REPORT"
| stats avg(@duration), max(@duration), count(*) by bin(5m)
```

Durations rose sharply at 09:38.

**3. X-Ray.** The service map shows the checkout function in yellow and a red edge to the external `payments.partner.example` HTTP endpoint. A trace for a failed request shows a 5.8-second subsegment on the partner call. Filtering traces with the annotation `payment_provider = "partner-a"` confirms all slow requests use that provider.

**4. Conclusion and action.** The partner API is slow, the function waits until its own timeout, and API Gateway returns 5xx. The team lowers the HTTP client timeout to 2 seconds with one retry, returns a "try again" response instead of hanging, and turns on the backup provider through a feature flag. Latency drops in minutes. Follow-ups: an alarm on partner-call latency and a circuit breaker.

For a different incident, a 429 spike, the analysis would start at API Gateway throttling settings and usage plans; a `ProvisionedThroughputExceededException` in logs would point at DynamoDB capacity or a hot partition key.

:::predict An API shows high p99 latency while p50 looks normal. Which tool reveals which downstream call stalled on slow requests?
AWS X-Ray distributed tracing shows segment-by-segment latency across API Gateway, Lambda, and downstream AWS services.
:::

:::warning Avoid guessing root cause from a single aggregate average metric
- **Reading only the code's error message.** "Timed out" is the symptom; traces show which call was waiting.
- **Raising the Lambda timeout as the fix.** It hides the slow dependency and makes users wait longer. Set client timeouts below the function timeout.
- **Free-text logs.** They are hard to query. Log JSON with a request ID and key fields.
- **Tracing turned off in production.** Enable X-Ray with sampling, so traces exist when an incident starts.
- **Confusing 403 and 429.** 403 is permissions or an authorizer; 429 is throttling.
- **Ignoring recent configuration changes.** Check CloudTrail even when "nothing was deployed".
:::

:::exam-lens Choose Logs Insights queries, metrics, or X-Ray for each symptom
- Read CloudWatch metrics and logs to locate a failing component, including Lambda `REPORT` lines.
- Write simple Logs Insights queries with `filter`, `stats` and `bin`.
- Use X-Ray service maps, traces, segments, subsegments and annotations to find slow or failing calls.
- Interpret HTTP status codes from API Gateway and common SDK exceptions.
- Distinguish throttling, permission, timeout and malformed-response problems.

Key takeaways:

- Work from symptom to component to cause, using metrics, logs, traces and CloudTrail.
- API Gateway `Latency` versus `IntegrationLatency` tells you whether the backend is slow.
- Logs Insights queries structured logs fast; Lambda `REPORT` fields show duration and memory.
- X-Ray traces and the service map show which downstream call fails or waits.
- Fix the cause (timeouts, retries, capacity, permissions), not just the symptom.
:::
