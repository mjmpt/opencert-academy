---
id: aip-l-2.4b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.4]
lang: en
title: "Handling Bedrock errors, quotas, SDK retry behavior, and API keys"
summary: "Diagnosing Bedrock API error codes, planning for TPM and RPM quotas, configuring standard and adaptive SDK retry modes, and managing Bedrock API keys."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
    title: "Troubleshooting Amazon Bedrock API Error Codes"
    checked: 2026-12-06
    expect: ["429 ThrottlingException", "idle connection timeout"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
    title: "Quotas for Amazon Bedrock"
    checked: 2026-12-06
    expect: ["requests per minute", "tokens per minute"]
  - url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
    title: "Retry behavior"
    checked: 2026-12-06
    expect: ["exponential backoff with full jitter", "client-side rate limiter"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
    title: "API keys"
    checked: 2026-12-06
    expect: ["Amazon Bedrock API keys", "bearer token instead of AWS"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise document-summarization worker running on Amazon ECS behind a NAT Gateway begins failing during peak morning traffic. CloudWatch logs show spikes of HTTP 429 `ThrottlingException`, occasional HTTP 503 `ServiceUnavailable` errors, and mysterious 70-second cold delays followed by connection resets after periods of low traffic. Meanwhile, a developer in a separate sandbox account hardcoded a long-term Bedrock API key into a test container, raising a security review flag. You need to diagnose each failure mode, separate quota exhaustion from service capacity limits, tune AWS SDK retry behavior for multi-tenant versus single-resource workloads, fix the VPC connection drops, and replace the long-term API key with a production-safe pattern.
:::

## What you need to know

### Bedrock API error codes and connection resets

Understanding HTTP status codes and Bedrock error types prevents wasted retries and misdirected escalations:

- **Client and authorization errors (400, 403, 404).** `ValidationError` (400, also surfaced as `ValidationException` in SDKs) means the payload violated API constraints or schema rules. `NotAuthorized` (400) and `AccessDeniedException` (403) point to missing IAM permissions, expired temporary credentials, or restrictive SCPs. `InvalidClientTokenId` (403) indicates an invalid access key ID, `IncompleteSignature` (400) indicates a signing mismatch, and `RequestExpired` (400) points to clock skew. `ResourceNotFound` (404) signals a bad model ID or endpoint name, while `FTUFormNotFilled` (404) means the Anthropic use case details form has not been submitted. Marketplace-backed models can also return 403 errors while agreements are pending (`MPAgreementBeingCreated`, `AWS Marketplace Agreement Pending after 15 minutes`, or `AWS Marketplace Agreement Failed within 15 minutes`). None of these should be blindly retried in a tight loop.
- **Account quota throttling (429 `ThrottlingException`).** Returned when your workload exceeds your account's Bedrock quotas. Remediation combines exponential backoff with random jitter, checking Service Quotas, requesting quota increases, or adopting Reserved Tier or Provisioned Throughput for predictable sustained traffic.
- **Transient capacity and server errors (500, 503, 529).** `InternalFailure` (500), `ServiceUnavailable` (503), and `overloaded_error` (529) indicate temporary server issues, high service demand, or insufficient serving capacity rather than your account quota. Retries with exponential backoff and random jitter (honoring any `Retry-After` header), switching AWS Regions, enabling cross-Region inference, or reserving capacity via Reserved Tier or Provisioned Throughput address these errors.
- **Idle TCP connection drops (350-second timeout).** NAT Gateways, interface VPC endpoints, and Network Load Balancers silently drop idle TCP connections after 350 seconds without notifying the client. When an ECS task, EKS pod, or EC2 instance reuses a pooled connection after an idle period, it stalls waiting on OS TCP timeouts (often 70+ seconds) before resetting. Fixing this requires two coordinated changes: set `tcp_keepalive=True` in the Boto3 `Config` object AND lower the Linux kernel `net.ipv4.tcp_keepalive_time` from its 7200-second (2-hour) default to a value safely below 350 seconds, such as `45` seconds.

### Quotas across models and endpoints

Bedrock controls most foundation model inference through tokens per minute (TPM) and daily token quotas, where some models consume tokens at a higher rate. Embedding models are a key exception: they are throttled by requests per minute (RPM) rather than TPM, so capacity planning and quota increase requests for embeddings must target RPM.

Notice also that `bedrock-runtime` and `bedrock-mantle` enforce separate per-model quota allocations, meaning traffic to one endpoint does not consume the other endpoint's quota even for the same underlying model. Furthermore, actual account quotas are not guaranteed to match the default figures in the documentation; AWS adjusts per-account quotas based on regional factors, account age, usage history, payment history, fraudulent usage, and approved increase requests. Always inspect Service Quotas in your target account and Region before sizing traffic.

### AWS SDK retry modes, backoff, and retry quotas

Modern AWS SDK retry behavior (enabled via `AWS_NEW_RETRIES_2026=true` until it becomes the built-in default) offers three modes: `standard` (default), `adaptive`, and `legacy`. Settings follow strict configuration precedence from highest to lowest: explicit client `Config` in code, environment variables (`AWS_RETRY_MODE`, `AWS_MAX_ATTEMPTS`), shared `~/.aws/config` keys (`retry_mode`, `max_attempts`), and SDK defaults. The default `max_attempts` is `3` (one initial request plus two retries); setting it to `1` disables retries.

The SDK classifies errors by error code first and HTTP status code second:

- **Non-retryable errors** (`AccessDeniedException`, `ValidationException`, `ResourceNotFoundException`) return immediately with zero retries.
- **Transient errors** (`RequestTimeout`, `InternalError`, I/O failures, or unrecognized HTTP 500/502/503/504) use a `50 ms` base delay.
- **Throttling errors** (`ThrottlingException`, `TooManyRequestsException`, `ProvisionedThroughputExceededException`, `SlowDown`, including HTTP 5XX responses carrying a throttling code) use a `1,000 ms` base delay.

Both `standard` and `adaptive` modes compute delays using exponential backoff with full jitter: `delay = random(0, 1) * min(20,000 ms, base_delay * 2^retry)`. Full jitter prevents synchronized retry storms (the thundering herd problem) when hundreds of workers fail simultaneously. The maximum single-retry backoff cap is 20 seconds (or 25 seconds when the service returns an `x-amz-retry-after` millisecond header, which overrides jitter because the server jitters it).

To prevent cascading retry storms during sustained outages, `standard` and `adaptive` modes enforce a per-client-instance **retry quota** (token bucket) starting at `500` tokens. Each transient retry deducts `14` tokens and each throttling retry deducts `5` tokens; a successful retry restores the cost of that last retry (`14` or `5`), while a first-try success restores `1` token. When the bucket hits zero, the SDK stops retrying and fails fast until successes refill the budget.

**Adaptive mode** layers a client-side rate limiter onto `standard` mode that tracks throttling responses and delays or blocks even the initial request before sending it. Use `adaptive` mode only when a client targets a single resource or single API at high volume and can tolerate variable initial-request latency. Avoid `adaptive` mode in multi-tenant or multi-resource services, because throttling on one tenant or model slows down all requests sharing that SDK client instance. Avoid `legacy` mode for new code because it lacks a standardized retry quota and behaves inconsistently across SDK languages.

### Short-term versus long-term Bedrock API keys

Amazon Bedrock API keys let callers authenticate with a bearer token (`Authorization: Bearer <token>` or `AWS_BEARER_TOKEN_BEDROCK`) instead of SigV4 credentials. Two types exist:

- **Short-term API keys** expire after a maximum of 12 hours (or when the generating console or IAM session ends), inherit permissions from the IAM principal that generated them, and are scoped to the Region where they were generated. For long-running applications, use the official `aws-bedrock-token-generator` package (`provide_token()` in Python, `getTokenProvider()` in JavaScript, or `BedrockTokenGenerator` in Java), which caches and refreshes tokens automatically. Short-term keys are recommended for production.
- **Long-term API keys** are created through `iam:CreateServiceSpecificCredential` for `bedrock.amazonaws.com`, tie to an IAM user with attached policies, and last until a configured expiration date. Long-term keys are recommended strictly for exploration.

All API calls using bearer tokens are logged in AWS CloudTrail without logging the key itself. Governance policies can restrict API key usage using `bedrock:CallWithBearerToken` and `bedrock-mantle:CallWithBearerToken` with the `bedrock:bearerTokenType` condition key (`SHORT_TERM` or `LONG_TERM`), and cap long-term key lifetimes with `iam:ServiceSpecificCredentialAgeDays`. If a key leaks, deactivate, reset, or delete the service-specific credential for long-term keys, or invalidate the session and deny `CallWithBearerToken` for short-term keys.

## How it works in practice

For the multi-tenant ECS worker behind a NAT Gateway, stay on `standard` retry mode (avoiding `adaptive` cross-tenant slowdowns), increase `max_attempts` modestly if latency allows, enable `tcp_keepalive=True` alongside OS `net.ipv4.tcp_keepalive_time=45`, and fetch short-term bearer tokens dynamically when bearer auth is required:

```python
import os
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

os.environ["AWS_NEW_RETRIES_2026"] = "true"

MODEL_ID = "MODEL_ID"

retry_config = Config(
    retries={"mode": "standard", "max_attempts": 5},
    tcp_keepalive=True,
    connect_timeout=5,
    read_timeout=60,
)

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=retry_config,
)

try:
    response = client.converse(
        modelId=MODEL_ID,
        messages=[{"role": "user", "content": [{"text": "Summarize ticket 902."}]}],
    )
    print(response["output"]["message"]["content"][0]["text"])
except ClientError as err:
    code = err.response["Error"]["Code"]
    if code in ("ThrottlingException", "ServiceUnavailable"):
        print(f"Transient or quota limit after retries: {code}")
    else:
        raise
```

To block any IAM role in production from accepting long-term API keys while still allowing short-term bearer tokens if needed, attach this IAM policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Deny",
      "Action": [
        "bedrock:CallWithBearerToken",
        "bedrock-mantle:CallWithBearerToken"
      ],
      "Resource": "*",
      "Condition": {
        "StringEquals": {
          "bedrock:bearerTokenType": "LONG_TERM"
        }
      }
    }
  ]
}
```

### Comparing AWS SDK retry modes

| Feature | Standard mode | Adaptive mode | Legacy mode |
|---|---|---|---|
| Default status | Default for all workloads | Opt-in only | Backward compatibility only |
| Standardized retry quota | Yes (500-token bucket) | Yes (500-token bucket) | Varies by SDK |
| Can delay initial request | No | Yes (client-side rate limiter) | No |
| Error-type-specific backoff | Yes (50 ms transient, 1000 ms throttle) | Yes (50 ms transient, 1000 ms throttle) | Varies by SDK |
| Best workload fit | General and multi-tenant services | Single-resource, throttling-heavy jobs | Existing legacy code only |

:::predict Evidence: the worker records HTTP 429 responses during the morning burst, while pooled connections stall after a long idle period. Which two causes should you investigate first?
Treat the 429 responses as quota throttling and check the account and model quota for the affected endpoint. Investigate the idle connection separately by checking TCP keepalive settings below the network idle timeout. Backoff addresses throttling pressure, while keepalive prevents reuse of stale pooled connections.
:::

:::warning Common pitfalls
- **Treating 503 `ServiceUnavailable` as an account quota limit.** 429 `ThrottlingException` indicates exceeded account quotas, whereas 503 and 529 `overloaded_error` indicate temporary service capacity constraints that benefit from cross-Region inference or reserved capacity.
- **Enabling `tcp_keepalive=True` without changing Linux sysctl.** Because Linux defaults `net.ipv4.tcp_keepalive_time` to 7200 seconds, NAT Gateways and VPC endpoints still silently drop idle connections at 350 seconds unless the kernel interval is lowered below 350 seconds.
- **Using `adaptive` retry mode on a shared multi-tenant client.** Because the adaptive rate limiter operates per SDK client instance, throttling caused by one tenant or model slows initial requests for every other tenant using that client.
- **Sizing embedding pipelines by TPM instead of RPM.** Embedding models are throttled by requests per minute (RPM) rather than tokens per minute (TPM).
- **Deploying long-term Bedrock API keys to production.** Long-term keys create persistent IAM user credentials meant only for exploration; production workloads should use IAM roles or auto-refreshed short-term tokens.
:::

:::exam-lens Exam focus
- Distinguish `ThrottlingException` (429 account quota) from `ServiceUnavailable` (503 capacity), `overloaded_error` (529 capacity), and `ValidationError` (400 non-retryable input error).
- Know the two-part fix for 350-second NAT/VPC endpoint idle drops: SDK `tcp_keepalive=True` plus OS `net.ipv4.tcp_keepalive_time` below 350 seconds.
- Know standard vs adaptive retry modes, configuration precedence (client code > env vars > `~/.aws/config` > SDK default), full jitter formula, and the 500-token retry quota.
- Know that `bedrock-runtime` and `bedrock-mantle` track quotas separately, and embedding models use RPM instead of TPM.
- Know short-term (12-hour max, session-inherited, Region-scoped) vs long-term API keys, and IAM controls (`bedrock:CallWithBearerToken`, `bedrock:bearerTokenType`, `iam:CreateServiceSpecificCredential`).
:::

## Summary

- Match error handling to root cause: fail fast on 400/403/404 client errors, apply jittered backoff to 429/500/503/529 errors, and use cross-Region inference or Provisioned Throughput for sustained capacity.
- Plan text generation capacity around TPM quotas and embedding capacity around RPM quotas, remembering that `bedrock-runtime` and `bedrock-mantle` maintain independent quotas.
- Keep `standard` retry mode as your default so full jitter and the 500-token retry quota protect services without delaying initial requests across unrelated resources.
- Reserve `adaptive` retry mode for single-resource, latency-tolerant batch callers expecting frequent throttling.
- Prefer IAM roles or short-term auto-refreshed tokens over long-term API keys, and enforce token rules with `bedrock:CallWithBearerToken` conditions.
