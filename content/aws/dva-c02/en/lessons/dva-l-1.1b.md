---
id: dva-l-1.1b
exam: dva-c02
exam_version: "exam guide version 2.1 (2024-12-12)"
objective_ids: [dva-1.1]
lang: en
title: "Calling AWS from code: SDKs, the CLI, retries and resilience"
summary: How the SDKs and CLI sign and send requests, how retries with exponential backoff and jitter work, and how to build resilient calls to AWS and third-party services.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
    title: "Retry behavior (AWS SDKs and Tools reference guide)"
    checked: 2026-11-23
    expect: ["retry", "backoff"]
  - url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
    title: "Credential providers (AWS SDKs and Tools reference guide)"
    checked: 2026-11-23
    expect: ["credential provider chain"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Programming.Errors.html
    title: "Error handling with DynamoDB"
    checked: 2026-11-23
    expect: ["provisionedthroughputexceededexception", "exponential backoff"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
    title: "Configuration and credential file settings (AWS CLI)"
    checked: 2026-11-23
    expect: ["credentials", "profile"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your team's import job copies 40,000 records into Amazon DynamoDB every night. Twice a week it dies halfway with `ProvisionedThroughputExceededException`, and once it hung for an hour because a partner pricing API stopped answering. The job calls AWS through the SDK and the partner through plain HTTP. You must make both calls survive short failures without hammering a service that is already struggling.

## What you need to know

### Every AWS service is an HTTPS API

Every AWS service exposes an HTTPS API. A request names an action (`PutItem`, `SendMessage`), carries parameters, and is **signed** with credentials using Signature Version 4 so the service knows which principal sent it. You rarely build that by hand:

- The **AWS SDKs** (Python boto3, JavaScript, Java, .NET, Go and others) wrap the API in language objects, sign requests, serialize data, and retry.
- The **AWS CLI v2** is a command line built on the same APIs: `aws <service> <operation> --parameter value`.
- **Infrastructure tools** such as AWS SAM and CloudFormation call the same APIs for you.

All of them look for credentials in a fixed order called the **credential provider chain**. A typical chain checks explicit code settings first, then environment variables, then shared config and credentials files, then web identity or SSO, and finally container or instance role credentials. The exact order differs slightly between SDKs, which is why the standard rule on AWS is: code should not contain keys. On compute services the SDK finds the role credentials of the Lambda function, ECS task or EC2 instance automatically.

### Errors you must tell apart

| Class | Examples | Retry? |
|---|---|---|
| Client error (4xx), request is wrong | `ValidationException`, `AccessDeniedException`, `ResourceNotFoundException` | No. Fix the request. |
| Throttling | `ThrottlingException`, `ProvisionedThroughputExceededException`, `TooManyRequestsException` | Yes, with backoff. |
| Server error (5xx), transient | `InternalServerError`, `ServiceUnavailable` | Yes, with backoff. |
| Timeouts and connection resets | read timeout, DNS failure | Yes, if the call is safe to repeat. |

Retrying a request that can never succeed (a missing permission) wastes time and quota.

### Exponential backoff and jitter

If many clients retry at the same moment they hit the service again together. **Exponential backoff** waits longer after each failed attempt (for example 100 ms, 200 ms, 400 ms, 800 ms). **Jitter** adds randomness to each wait so clients do not retry in lockstep. DynamoDB documentation recommends exponential backoff for throttled requests, and the AWS SDKs already do this for you. The SDK retry behavior has settings: a **maximum number of attempts**, a **retry mode** (for example `standard` or `adaptive`) and timeouts. The `adaptive` mode in some SDKs also slows the client when it sees throttling.

You can set them without changing code. With environment variables or the shared config file:

```ini
# ~/.aws/config
[default]
region = eu-west-1
retry_mode = standard
max_attempts = 5
```

And for a single client in Python:

```python
import boto3
from botocore.config import Config

cfg = Config(
    retries={"max_attempts": 6, "mode": "standard"},
    connect_timeout=3,
    read_timeout=10,
)
dynamodb = boto3.client("dynamodb", config=cfg)
```

Always set **timeouts**. A call with no timeout can hang for a very long time and hold a thread, a connection or a Lambda invocation that you pay for.

### Resilience for third-party calls

The SDK retries AWS calls for you. For other HTTP dependencies you add the same ideas yourself:

- **Retry with exponential backoff and jitter**, only for transient failures, with a small maximum.
- **Timeouts** on connect and read.
- **Circuit breaker**: after a number of consecutive failures the breaker "opens" and calls fail immediately for a cool-down period, protecting both your threads and the failing service. After the cool-down it lets one trial call through ("half open") and closes again if it succeeds.
- **Idempotency**: a retry must not create a second charge or a second order. Send an idempotency key that the receiver uses to ignore a repeat, or use a conditional write.
- **Fallbacks**: serve cached or default data when the dependency is down, and put work you cannot do now on a queue.
- **Dead-letter handling**: failures that exhaust retries go somewhere a person or job can inspect them.

### Pagination and batching

List and scan operations return pages. The response may include a continuation token (`NextToken`, `LastEvaluatedKey`, `NextContinuationToken`). A loop that ignores it silently processes only the first page. SDKs provide paginators. Batch operations such as `BatchWriteItem` (up to 25 items) or SQS `SendMessageBatch` (up to 10 messages) cut round trips, but they can **partially fail**: the response lists the unprocessed items and you must retry only those.

## How it works in practice

Fix the nightly import in three steps.

1. **Let the SDK retry throttling.** Raise `max_attempts` and use `standard` mode. If DynamoDB is still throttling after that, the real fix is capacity (see the DynamoDB lessons), not more retries.
2. **Handle partial batch failures.** `BatchWriteItem` can return `UnprocessedItems`. Loop with backoff until the list is empty:

```python
import random
import time

def write_all(client, table, items):
    request = {table: [{"PutRequest": {"Item": i}} for i in items]}
    delay = 0.1
    while request:
        resp = client.batch_write_item(RequestItems=request)
        request = resp.get("UnprocessedItems") or {}
        if request:
            time.sleep(delay + random.uniform(0, delay))  # jitter
            delay = min(delay * 2, 5)                      # exponential, capped
```

3. **Protect the partner call.** Wrap the HTTP request in a timeout, a bounded retry and a circuit breaker. A minimal breaker needs only a failure counter and a timestamp:

```python
import time
import requests

class Breaker:
    def __init__(self, limit=5, cooldown=30):
        self.limit, self.cooldown = limit, cooldown
        self.failures, self.opened_at = 0, 0.0

    def call(self, url):
        if self.failures >= self.limit and time.time() - self.opened_at < self.cooldown:
            raise RuntimeError("circuit open: skipping call")
        try:
            r = requests.get(url, timeout=(3, 10))
            r.raise_for_status()
            self.failures = 0
            return r.json()
        except requests.RequestException:
            self.failures += 1
            self.opened_at = time.time()
            raise
```

When the circuit is open, the job writes the record to a "retry later" queue instead of waiting. The import finishes, and the failed prices are processed in the morning.

To check which credentials the CLI will use when you debug "access denied" in a script, run `aws sts get-caller-identity`. It prints the account and the ARN of the principal the SDK chain resolved, which is the fastest way to see whether the job runs as the role you think.

## Common pitfalls

- **Retrying everything.** `AccessDeniedException` and `ValidationException` will fail again. Retry only throttling, 5xx and network errors.
- **Retries without backoff.** A tight retry loop turns a short slowdown into an outage because every client hammers the service at once.
- **No timeouts.** A hung dependency then hangs your Lambda for its full timeout, and you pay for the wait.
- **Ignoring `UnprocessedItems` or pagination tokens.** The job reports success while data is missing.
- **Hard-coding access keys** in code or a container image. Use roles and the credential chain, and keep local keys in `~/.aws/credentials` profiles.
- **Retrying non-idempotent calls blindly.** A retried "charge card" can charge twice. Use idempotency keys.

## Exam focus

- Choose exponential backoff with jitter for throttling, and know that the SDKs already retry by default.
- Distinguish errors that should be retried (throttling, 5xx) from those that should be fixed (4xx authorization and validation).
- Recognize a circuit breaker as the pattern for a failing third-party dependency, and a dead-letter queue for work that keeps failing.
- Explain the credential provider chain and why roles beat embedded keys.
- Handle pagination and partial batch failure correctly in code.

## Summary

- The SDKs and CLI sign API calls and find credentials through a provider chain.
- Retry throttling and transient errors with exponential backoff and jitter. Do not retry authorization or validation errors.
- Set timeouts and a maximum number of attempts on every client.
- Use circuit breakers, fallbacks and idempotency keys for third-party calls.
- Loop on pagination tokens and on `UnprocessedItems` of batch calls.
