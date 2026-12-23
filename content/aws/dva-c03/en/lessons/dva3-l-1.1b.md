---
id: dva3-l-1.1b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.1]
lang: en
title: "Calling AWS from code: SDKs, the CLI, retries and resilience"
summary: How the SDKs and CLI sign and send requests, how retries with exponential backoff and jitter work, and how to build resilient calls to AWS and third-party services.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
    title: "Retry behavior (AWS SDKs and Tools reference guide)"
    checked: 2026-12-13
    expect: ["retry", "backoff"]
  - url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
    title: "Credential providers (AWS SDKs and Tools reference guide)"
    checked: 2026-12-13
    expect: ["credential provider chain"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Programming.Errors.html
    title: "Error handling with DynamoDB"
    checked: 2026-12-13
    expect: ["provisionedthroughputexceededexception", "exponential backoff"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
    title: "Configuration and credential file settings (AWS CLI)"
    checked: 2026-12-13
    expect: ["credentials", "profile"]
  - url: https://aws.amazon.com/documentation-overview/kiro/
    title: "Kiro documentation overview"
    checked: 2026-12-13
    expect: ["Spec-driven coding", "generating code, tests"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
    title: "Carry out a conversation with the Converse API"
    checked: 2026-12-13
    expect: ["Converse API"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-in-scope-services.html
    title: "DVA-C03 in-scope AWS services"
    checked: 2026-12-13
    expect: ["Amazon Bedrock AgentCore", "Amazon Quick", "Kiro"]
  - url: https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html
    title: "Converse (Amazon Bedrock Runtime API Reference)"
    checked: 2026-12-13
    expect: ["modelId", "stopReason"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief SDK retries amplify transient throttling into duplicate writes
Your team's import job copies 40,000 records into Amazon DynamoDB every night. Twice a week it dies halfway with `ProvisionedThroughputExceededException`, and once it hung for an hour because a partner pricing API stopped answering. The job calls AWS through the SDK and the partner through plain HTTP. You must make both calls survive short failures without hammering a service that is already struggling.
:::

## Configure SDK clients, retries, timeouts, and backoff safely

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

### AI-assisted code development

A code assistant can draft a function from a written specification, suggest completions, explain code, or propose a refactor. Treat each output as a proposed change. The developer still checks behavior, dependencies, permissions, and security findings before merging. A generated test can miss an edge case if the specification leaves it out. Keep the specification and acceptance tests in version control so reviewers can compare the generated change with the intended behavior.

Kiro supports spec-driven development. Keep the requirements, design, and implementation tasks reviewable, then check generated code with tests and security tools. Amazon Bedrock Runtime supports model inference; Amazon Bedrock AgentCore supports agent applications; Amazon Quick is an in-scope managed AI application. Choose a service that matches the application task and its data controls.

### Integrating a managed AWS AI service

An application can call a managed model through Amazon Bedrock Runtime APIs. The application sends a request to an approved model and handles the returned response. Keep model access in the application's IAM role, select the model deliberately, and validate both request and response data. A model response is untrusted input. It must not bypass normal authorization or business rules.

For example, a support service can send a redacted ticket summary to a model for a draft classification, then store the result for a human agent to review. The application should handle throttling and service errors, limit the data it sends, and avoid treating generated text as an instruction to execute. The Bedrock Converse API provides a consistent message interface across supported models.

| Development task | Suitable use | Required developer check |
| --- | --- | --- |
| Code completion | Draft repetitive, local code | Review logic, dependencies, and permissions |
| Code review assistance | Flag possible defects | Confirm each finding against the code and tests |
| Managed model inference | Classify or summarize approved input | Validate data handling and treat output as untrusted |

Common pitfalls include merging generated code without tests, sending sensitive data without policy approval, granting a model application broad IAM permissions, and executing generated output directly.

```oca-lab
{
  "id": "dva3-l-1-1b-sdk-retry-triage",
  "type": "branch",
  "title": "Triage SDK retry and duplicate-charge incidents",
  "prompt": "A payment worker sees ThrottlingException spikes and two duplicate charges after a brief downstream slowdown. Pick the next step.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "retry",
  "nodes": {
    "retry": {
      "prompt": "The worker retries immediately in a tight loop with no delay. What fixes the retry storm safely?",
      "choices": [
        {
          "label": "Use bounded exponential backoff with jitter and an idempotency token",
          "next": "verify",
          "verdict": "best",
          "outcome": "Retry traffic smooths out and duplicate charges stop",
          "explain": "Backoff with jitter reduces contention while idempotency keys prevent duplicate side effects."
        },
        {
          "label": "Double the maximum retry attempts with zero delay",
          "verdict": "avoid",
          "outcome": "Throttling worsens and duplicate writes increase",
          "explain": "Immediate retries hammer the already throttled downstream endpoint."
        }
      ]
    },
    "verify": {
      "prompt": "A request still hits a client timeout after the server committed the write. How should the worker confirm state?",
      "choices": [
        {
          "label": "Retry with the same idempotency key so the server deduplicates the request",
          "verdict": "best",
          "outcome": "The server returns the existing outcome without charging twice",
          "explain": "Idempotency guarantees safe retries when network outcomes are uncertain."
        },
        {
          "label": "Generate a brand new order ID on every retry attempt",
          "verdict": "avoid",
          "outcome": "Each retry creates a separate charge",
          "explain": "Changing the key defeats server-side deduplication."
        }
      ]
    }
  }
}
```

## Pair retries with jitter and idempotency keys

A support handler receives an approved model ID and a ticket summary that the redaction step has already sanitized. The call returns a draft in the same request. Check `stopReason` and route the text to a human reviewer before using it. The model output stays untrusted.

```python
import boto3


def summarize_ticket(approved_model_id: str, sanitized_ticket: str) -> str:
    runtime = boto3.client("bedrock-runtime")
    response = runtime.converse(
        modelId=approved_model_id,
        messages=[{
            "role": "user",
            "content": [{"text": f"Summarize this support ticket in one sentence: {sanitized_ticket}"}],
        }],
        inferenceConfig={"maxTokens": 128},
    )

    stop_reason = response["stopReason"]
    if stop_reason != "end_turn":
        raise ValueError(f"Review incomplete model response: {stop_reason}")

    message = response["output"]["message"]
    draft = "".join(
        block["text"] for block in message["content"] if "text" in block
    ).strip()
    return draft
```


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

:::predict Why does adding jitter to exponential backoff help during a brief service throttling event?
Jitter spreads retry attempts across time so clients do not surge back in lockstep and worsen throttling.
:::

:::warning Avoid unbounded retries on non-idempotent write operations
- **Retrying everything.** `AccessDeniedException` and `ValidationException` will fail again. Retry only throttling, 5xx and network errors.
- **Retries without backoff.** A tight retry loop turns a short slowdown into an outage because every client hammers the service at once.
- **No timeouts.** A hung dependency then hangs your Lambda for its full timeout, and you pay for the wait.
- **Ignoring `UnprocessedItems` or pagination tokens.** The job reports success while data is missing.
- **Hard-coding access keys** in code or a container image. Use roles and the credential chain, and keep local keys in `~/.aws/credentials` profiles.
- **Retrying non-idempotent calls blindly.** A retried "charge card" can charge twice. Use idempotency keys.
:::

:::exam-lens Diagnose throttling, timeouts, and retry storms
- Choose exponential backoff with jitter for throttling, and know that the SDKs already retry by default.
- Distinguish errors that should be retried (throttling, 5xx) from those that should be fixed (4xx authorization and validation).
- Recognize a circuit breaker as the pattern for a failing third-party dependency, and a dead-letter queue for work that keeps failing.
- Explain the credential provider chain and why roles beat embedded keys.
- Handle pagination and partial batch failure correctly in code.

Key takeaways:

- The SDKs and CLI sign API calls and find credentials through a provider chain.
- Retry throttling and transient errors with exponential backoff and jitter. Do not retry authorization or validation errors.
- Set timeouts and a maximum number of attempts on every client.
- Use circuit breakers, fallbacks and idempotency keys for third-party calls.
- Loop on pagination tokens and on `UnprocessedItems` of batch calls.
:::
