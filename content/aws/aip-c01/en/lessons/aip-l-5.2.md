---
id: aip-l-5.2
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-5.2]
lang: en
title: "Troubleshooting API errors, quotas, agent traces, and fine-tuning jobs"
summary: "Diagnosing Amazon Bedrock API status codes, quota throttling versus transient capacity limits, VPC idle connection drops, agent orchestration traces, and fine-tuning failures."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
    title: "Troubleshooting Amazon Bedrock API Error Codes"
    checked: 2026-12-06
    expect: ["transient capacity error", "fixed idle connection timeout"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
    title: "Quotas for Amazon Bedrock"
    checked: 2026-12-06
    expect: ["throttled by requests per minute", "per-model quota allocations"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
    title: "Test and troubleshoot agent behavior"
    checked: 2026-12-06
    expect: ["PrepareAgent request", "step-by-step reasoning process"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/fine-tuning-troubleshooting.html
    title: "Troubleshooting model customization issues"
    checked: 2026-12-06
    expect: ["conform to JSONL format", "s3:PutObject permissions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A production support assistant running on Amazon Bedrock begins failing during morning peak traffic. Pods on Amazon EKS that egress through a NAT Gateway report HTTP 429, 503, and 529 errors alongside 70-second cold-start delays on the first request after an idle spell. During the same week, a developer updates an agent's instructions and action group in the working draft, yet test invocations still behave like the previous configuration. Meanwhile, an overnight model customization job fails validation before training starts. You must separate account quota limits from transient capacity errors, fix the idle connection drops, trace the agent orchestration steps, and isolate the fine-tuning error.
:::

## What you need to know

### Distinguishing quota throttling from transient capacity errors

Not every rate or availability error points to an account quota limit. Amazon Bedrock uses distinct HTTP status codes so your error handler can separate account limits from service-wide demand spikes:

- **ThrottlingException (HTTP 429).** The request exceeded your account quotas for Amazon Bedrock. Check your allotted limits in the Amazon Bedrock service quotas console. Retry with exponential backoff and random jitter. For predictable, sustained throughput, evaluate Reserved Tier or Provisioned Throughput where your model supports them, or request a quota increase through your account manager or AWS Support.
- **ServiceUnavailable (HTTP 503).** The service is temporarily experiencing high demand or capacity constraints, and this is not caused by account quotas or rate limits. Retry with exponential backoff and random jitter, check the AWS Service Health Dashboard, switch Regions if the issue persists, enable Cross-Region inference, or use Reserved Tier or Provisioned Throughput for steady capacity.
- **overloaded_error (HTTP 529).** The model temporarily lacks serving capacity. Like 503, this is a transient capacity error rather than an account quota rejection. Retry with exponential backoff and random jitter, honor the `Retry-After` header when present, avoid synchronized retries from multiple clients, and route traffic with Cross-Region inference when supported.

Understanding how quotas apply prevents misdirected quota-increase requests. Model inference is governed by quotas on token usage, and some models consume tokens at a higher rate. Embedding models are the exception because they are throttled by requests per minute (RPM) rather than tokens per minute (TPM), so capacity planning and increase requests for embeddings must target RPM. In addition, the `bedrock-runtime` and `bedrock-mantle` endpoints maintain separate per-model quota allocations, meaning traffic to one endpoint does not consume quota on the other even for the same underlying model. Finally, default quotas assigned to an account can be lower than the values listed in the AWS General Reference depending on regional factors, account age, usage history, payment history, fraudulent usage, and approved increases. Quota increases are not granted automatically, so verify effective account limits in Service Quotas first.

### Authentication, validation, and model access error codes

Client and configuration errors typically return HTTP 400, 403, or 404 and do not resolve with retries alone:

- **IAM and signature failures.** `AccessDeniedException` (HTTP 403) indicates missing IAM permissions or expired temporary security credentials. `NotAuthorized` (HTTP 400) indicates missing rights, broken role trust relationships, or restrictive organizational or service control policies. `InvalidClientTokenId` (HTTP 403) means the X.509 certificate or access key ID does not exist in AWS records, often after rotating keys. `IncompleteSignature` (HTTP 400) points to an outdated AWS SDK, misconfigured credentials, or manual signing errors. `RequestExpired` (HTTP 400) occurs when timestamps drift, requiring clock synchronization across time zones.
- **Model access and Marketplace errors.** `FTUFormNotFilled` (HTTP 404) occurs when the Anthropic use case details form has not been submitted for the account. `MPAgreementBeingCreated` (HTTP 403) means an AWS Marketplace subscription is still processing and you should retry after 15 minutes. `AWS Marketplace Agreement Pending after 15 minutes` (HTTP 403) warrants retrying every 15 minutes or contacting AWS Support Center. `AWS Marketplace Agreement Failed within 15 minutes` (HTTP 403) requires fixing the underlying cause, commonly an invalid payment instrument or geo-location restriction.
- **Request and resource errors.** `InvalidAction` (HTTP 400) indicates a misspelled operation or outdated SDK or CLI. `ValidationError` (HTTP 400) means required parameters are missing or values fall outside allowed rules. `ResourceNotFound` (HTTP 404) signals an invalid model ID or endpoint name; maintain a local catalog with `ListFoundationModels` and build fallback paths to alternative models. `InternalFailure` (HTTP 500) reflects a server error, handled with exponential backoff and random jitter.

### Resolving connection timeouts on idle or long-running calls

Applications running on Amazon EKS, Amazon ECS, or Amazon EC2 behind a NAT Gateway, an interface VPC endpoint, or a Network Load Balancer often suffer connection resets or 70-plus-second cold-start latency after idle periods. Those network hops enforce a fixed idle connection timeout of 350 seconds and silently drop idle TCP connections without notifying the client. When a pooled connection is reused, the client stalls waiting for OS-level TCP retries before reestablishing the socket.

Fixing this requires two settings working together, because either setting alone fails:

1. Enable TCP keep-alive in the SDK client by passing `Config(tcp_keepalive=True)` from `botocore.config` when constructing the `bedrock-runtime` client.
2. Lower the Linux kernel keep-alive timer (`net.ipv4.tcp_keepalive_time`) from its 7200-second (2-hour) default to a value safely below 350 seconds, such as 45 seconds, via `sysctl -w net.ipv4.tcp_keepalive_time=45`.

Apply the `sysctl` setting in a pod or task `securityContext`, an init container, or a custom node AMI on EKS and ECS, or persist it under `/etc/sysctl.d/` on EC2.

### Testing agents and inspecting orchestration traces

Amazon Bedrock Agents (now Amazon Bedrock Agents Classic) no longer accepts new sign-ups, though existing users can continue using it while code-defined agents use the Strands Agents SDK with Amazon Bedrock AgentCore. In Agents Classic, edits apply to the working draft (`DRAFT` version). Every time you modify the working draft, you must package the changes by selecting **Prepare** in the console or calling `PrepareAgent` on the build-time endpoint before testing. Always check `Last prepared time` in the console or the `preparedAt` timestamp returned by `GetAgent` to verify that tests target your latest draft rather than a stale package.

Note that the AWS CLI does not support `InvokeAgent`. Use the console Test window or an SDK call with `agentId`, `agentAliasId` (`TSTALIASID` for `DRAFT`, or a static version alias), `sessionId` (2 to 100 alphanumeric characters), and `inputText`. For agents created in the console after March 31, 2025, streaming is enabled by default, so the agent execution role needs `bedrock:InvokeModelWithResponseStream`.

To debug misbehavior, pass `enableTrace=True` on `InvokeAgent` or choose **Show trace** in the console. The trace streams the agent's step-by-step reasoning process, prompts, inference settings, knowledge base citations, and action group invocations. You can isolate faults by toggling individual action groups or knowledge bases between `Enabled` and `Disabled`, re-preparing the agent, and re-running the test. If an action group uses return of control instead of a Lambda function, `InvokeAgent` returns a `ReturnControlPayload` containing an `invocationId` and `invocationInputs` (`ApiInvocationInput` or `FunctionInvocationInput`) so you can supply mock outputs during testing.

### Diagnosing model customization and fine-tuning failures

Fine-tuning jobs commonly fail during S3 access checks or dataset parsing before training runs. First, confirm permissions and Region alignment: the S3 bucket must reside in the same Region as the customization job, and the service role trust policy must allow `bedrock.amazonaws.com`. Errors such as `Could not validate GetObject permissions` point to missing `s3:GetObject` or `s3:ListBucket` permissions on training or validation URIs, while `Amazon S3 perms missing (PutObject)` points to missing `s3:PutObject` on the output URI. If the bucket uses a customer-managed KMS key, grant the role `kms:Decrypt`.

Second, verify the dataset files. `Unable to parse Amazon S3 file` means the file does not conform to JSONL format: every line must be valid JSON containing string `"input"` and `"output"` keys, with no empty lines or extra newlines. Records that exceed size limits trigger `Input size exceeded` (character quota) or token-limit messages (`Maximum input token count`, `Maximum output token count`, or `Max sum of input and output token length`). Finally, `Fine-tuning materials inconsistent with third-party's license terms` indicates training records that conflict with Anthropic usage policies, whereas `Encountered an unexpected error` signals an internal error to retry or escalate to Support.

## How it works in practice

To eliminate idle VPC connection drops and inspect an agent's working draft, combine a keep-alive runtime client with `prepare_agent`, `get_agent`, and `invoke_agent` tracing. On Linux hosts or EKS pods, first lower the kernel timer:

```bash
sysctl -w net.ipv4.tcp_keepalive_time=45
```

Then configure the SDK clients in Python to keep pooled sockets alive and stream agent traces from the `TSTALIASID` alias:

```python
import boto3
from botocore.config import Config

runtime_config = Config(tcp_keepalive=True)
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1", config=runtime_config)

agent_build = boto3.client("bedrock-agent", region_name="us-east-1")
agent_runtime = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "MYAGENTID1"
agent_build.prepare_agent(agentId=agent_id)
agent_info = agent_build.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"].get("preparedAt"))

response = agent_runtime.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="debugSession01",
    inputText="Check order status for account 1042.",
    enableTrace=True,
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        print("CHUNK:", event["chunk"]["bytes"].decode("utf-8"))
```

Verifying `preparedAt` before calling `invoke_agent` guarantees that `TSTALIASID` runs the newest draft, while `enableTrace=True` exposes every orchestration step in real time.

### Comparing capacity, throttling, and timeout failures

| Failure symptom | Root cause | Diagnostic check | Primary remediation |
|---|---|---|---|
| HTTP 429 `ThrottlingException` | Account RPM or TPM quota exceeded | Inspect Service Quotas for `bedrock-runtime` or `bedrock-mantle` | Backoff with jitter, Reserved Tier or Provisioned Throughput, or quota request |
| HTTP 503 `ServiceUnavailable` | Temporary service high demand or capacity limit | Check AWS Service Health Dashboard | Backoff with jitter, Cross-Region inference, or switch Region |
| HTTP 529 `overloaded_error` | Temporary model serving capacity shortage | Inspect `Retry-After` response header | Backoff with jitter, stagger client retries, Cross-Region inference |
| 70+ second stall or reset | 350-second idle TCP drop on NAT, VPC endpoint, or NLB | Check idle connection pool behavior in VPC | Set `tcp_keepalive=True` and `net.ipv4.tcp_keepalive_time=45` together |

:::predict A client receives HTTP 429 responses from an embedding model while its token usage is low. Which quota should the operator inspect?
Inspect the requests per minute quota for the embedding model. Low token use does not rule out request rate throttling because embedding models are governed by RPM in this lesson's troubleshooting case.
:::

:::warning Common pitfalls
- **Requesting TPM increases for embedding models.** Embedding models are throttled by requests per minute (RPM) rather than tokens per minute (TPM), so request capacity on the RPM quota.
- **Enabling SDK keep-alive without tuning the Linux kernel.** Because Linux defaults to `net.ipv4.tcp_keepalive_time=7200`, `tcp_keepalive=True` alone never fires before the 350-second NAT or VPC endpoint timeout.
- **Testing an agent draft without calling `PrepareAgent`.** Edits to the working draft do not take effect until you prepare the agent and verify `preparedAt`.
- **Trying to test `InvokeAgent` from the AWS CLI.** The AWS CLI does not support `InvokeAgent`; use the console Test window or an AWS SDK.
- **Leaving blank lines or KMS gaps in fine-tuning datasets.** Empty lines break JSONL parsing, and customer-managed KMS buckets require `kms:Decrypt` alongside `s3:GetObject`, `s3:ListBucket`, and `s3:PutObject`.
:::

:::exam-lens Exam focus
- Know the exact distinction between HTTP 429 `ThrottlingException` (account quota) and HTTP 503 `ServiceUnavailable` or HTTP 529 `overloaded_error` (transient service or model capacity), plus how `bedrock-runtime` and `bedrock-mantle` track quotas separately.
- Remember that embedding models use RPM quotas instead of TPM quotas, and that quota increases are not automatic.
- Know both halves of the VPC idle connection timeout fix (`tcp_keepalive=True` plus OS `net.ipv4.tcp_keepalive_time` below 350 seconds).
- Know the agent testing lifecycle (`DRAFT`, `PrepareAgent`, `GetAgent` `preparedAt`, `TSTALIASID`, `enableTrace=True`, toggling action groups or knowledge bases) and the S3, KMS, JSONL, and token-limit checks for fine-tuning failures.
:::

## Summary

- Separate account throttling (429) from transient capacity errors (503 and 529), and verify effective RPM or TPM limits in Service Quotas before requesting increases.
- Resolve 400, 403, and 404 client errors by fixing IAM policies, trust relationships, system clocks, Anthropic FTU or Marketplace agreements, and model IDs.
- Prevent 350-second NAT Gateway, VPC endpoint, and NLB idle resets by pairing `Config(tcp_keepalive=True)` with `net.ipv4.tcp_keepalive_time=45`.
- Always call `PrepareAgent`, verify `preparedAt`, and invoke `TSTALIASID` with `enableTrace=True` when debugging agent behavior.
- Validate same-Region S3 and KMS permissions, strict JSONL `"input"` and `"output"` formatting, and token bounds before re-running failed customization jobs.
