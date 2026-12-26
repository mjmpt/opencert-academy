---
id: aip-l-4.3b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-4.3]
lang: en
title: "Observing agents: CloudWatch metrics, AgentCore telemetry, traces, and EventBridge"
summary: "Observing and debugging agents across Amazon Bedrock Agents CloudWatch metrics, InvokeAgent traces, Amazon Bedrock AgentCore OpenTelemetry telemetry, and EventBridge job events."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-agents-cw-metrics.html
    title: "Monitor Amazon Bedrock Agents using CloudWatch Metrics"
    checked: 2026-12-06
    expect: ["Time-to-first-token metric", "Amazon Bedrock Agents"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
    title: "Test and troubleshoot agent behavior"
    checked: 2026-12-06
    expect: ["calling PrepareAgent", "working draft"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
    title: "Observability, audit logging, and tracing for your agents"
    checked: 2026-12-06
    expect: ["AgentCore Observability", "CloudTrail data event logging"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
    title: "Monitor Amazon Bedrock job state changes using Amazon EventBridge"
    checked: 2026-12-06
    expect: ["Model customization jobs", "Batch inference jobs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An internal IT service desk runs a multi-step agent that looks up ticket history in a Knowledge Base and triggers remediation APIs through an action group. Users report that some requests take three times longer than normal or stall mid-workflow, yet the team sees no agent metrics in CloudWatch. In parallel, the same team runs nightly batch inference and model customization jobs, and their orchestration Lambda keeps hitting API rate limits because it polls `GetModelInvocationJob` every few seconds. You need to fix missing agent metrics, inspect step-by-step agent reasoning with traces, align observability for AgentCore workloads, and replace job polling with EventBridge.
:::

## What you need to know

### CloudWatch metrics for Amazon Bedrock Agents

Amazon Bedrock Agents publishes runtime metrics under the `AWS/Bedrock/Agents` namespace. Key metrics fall into two groups:

- **Agent request metrics.** `InvocationCount`, `TotalTime` (server processing time in milliseconds), `TTFT` (time to first token in milliseconds, emitted when streaming is enabled for `invokeAgent` or `invokeInlineAgent`), `InvocationThrottles`, `InvocationClientErrors`, and `InvocationServerErrors`.
- **Underlying FM metrics.** `ModelLatency`, `ModelInvocationCount`, `ModelInvocationThrottles`, `ModelInvocationClientErrors`, `ModelInvocationServerErrors`, `InputTokenCount`, and `outputTokenCount`. Separating `TotalTime` from `ModelLatency` tells you whether slowdowns originate inside the foundation model or inside orchestration, action groups, and knowledge base calls.

You can slice these metrics across three dimension combinations: `Operation` (`InvokeAgent`, `InvokeInlineAgent`), `Operation, ModelId`, and `Operation, AgentAliasArn, ModelId`. If metrics do not appear in CloudWatch, inspect the agent's IAM service role: it must permit `cloudwatch:PutMetricData` with a string condition restricting `cloudwatch:namespace` to `AWS/Bedrock/Agents`. Note also that throttled requests and other invocation errors are not counted as invocations or errors in the `InvocationCount` and error series, and organizations can configure AI services opt-out policies if they do not want CloudWatch to use collected data for service improvement.

### Testing agents and reading orchestration traces

When maintaining existing Amazon Bedrock Agents (note that AWS placed Amazon Bedrock Agents Classic in maintenance mode for existing users while recommending the Strands Agents SDK with Amazon Bedrock AgentCore for new code-defined agents), changes are saved to a working draft (`DRAFT` version). Before you can test edits via the console or API, you must package the working draft by calling `PrepareAgent` (or choosing Prepare in the console) and check `preparedAt` with `GetAgent` to verify the test reflects your latest configuration.

To test programmatically, invoke `InvokeAgent` through an AWS SDK (the AWS CLI does not support `InvokeAgent`), passing `agentId`, `agentAliasId` (use `TSTALIASID` to target the `DRAFT` version, or a production alias pointing to a static snapshot version), `sessionId` (2 to 100 alphanumeric characters), and `inputText`. Setting `enableTrace` to `True` returns step-by-step `trace` objects in the response event stream showing prompts, inference settings, orchestration reasoning, action group invocations, and knowledge base lookups.

Two additional `InvokeAgent` mechanisms aid debugging:

- **Streaming and guardrails.** Passing `streamingConfigurations` with `streamFinalResponse` set to `True` streams `chunk` events (`bytes` plus `citations` when a knowledge base is queried). If a guardrail is attached, streamed output arrives in guardrail character intervals (50 characters by default), and the agent execution role requires `bedrock:InvokeModelWithResponseStream`.
- **Return of control and component isolation.** When an action group uses return of control instead of a Lambda executor, `InvokeAgent` returns a `ReturnControlPayload` inside `returnControl` containing `invocationId` and `invocationInputs` (`ApiInvocationInput` or `FunctionInvocationInput`), letting you test predicted parameters directly. In the working draft, you can also toggle individual action groups or knowledge bases between `Enabled` and `Disabled` (then re-prepare) to isolate faulty integrations.

### Amazon Bedrock AgentCore observability and audit logging

For agents built and deployed on Amazon Bedrock AgentCore, observability spans three pillars:

- **Tracing and telemetry.** AgentCore Observability visualizes every step of an agent's execution path, letting you audit intermediate outputs and pinpoint bottlenecks or failures. Telemetry is emitted in a standardized OpenTelemetry (OTEL)-compatible format so it integrates cleanly with existing observability stacks.
- **Metrics and monitoring.** By default, AgentCore emits built-in metrics (session count, latency, duration, token usage, and error rates) for agents, gateway resources, and memory resources, with metadata tagging and filtering. Memory resources can also emit spans and log data when enabled, and you can instrument agent code for custom span metrics and logs. All metrics, spans, and logs are stored in Amazon CloudWatch and surfaced in the AgentCore observability page, the CloudWatch console (including an agent runtime observability dashboard with trace visualizations and error breakdowns), the AWS CLI, or SDKs.
- **Audit logging.** AWS CloudTrail records service API activity for supported AgentCore capabilities, specifically AgentCore Gateway (including optional CloudTrail data event logging) and Agent Registry, establishing who called each action and when.

### Event-driven monitoring with Amazon EventBridge

While CloudWatch metrics and traces cover synchronous agent invocations, asynchronous Bedrock jobs such as **Model customization jobs** and **Batch inference jobs** emit state-change events to Amazon EventBridge on a best-effort basis in near real time. Receiving AWS service events through EventBridge incurs no event cost and eliminates polling loops against `GetModelCustomizationJob` and `GetModelInvocationJob`, which prevents API rate limit throttling and cuts unnecessary compute overhead. EventBridge rules can route job completion or failure notifications straight to downstream workflows such as alerts, evaluation triggers, or post-processing functions.

| Observability tool | Target workload | Data captured | Primary benefit |
|---|---|---|---|
| `AWS/Bedrock/Agents` metrics | Bedrock Agents (`InvokeAgent`, `InvokeInlineAgent`) | `InvocationCount`, `TotalTime`, `TTFT`, `ModelLatency`, token counts | Separates FM latency from agent orchestration overhead |
| `InvokeAgent` trace stream | Bedrock Agents testing and debugging | Step-by-step `trace` events, `citations`, `returnControl` payloads | Pinpoints bad reasoning, prompts, or action group inputs |
| AgentCore Observability | AgentCore agents, gateway, memory | OpenTelemetry spans, built-in metrics, logs, runtime dashboard | Standardized OTEL tracing and rich metadata filtering |
| AWS CloudTrail (AgentCore) | AgentCore Gateway and Agent Registry | Management and Gateway data event API audit logs | Tracks who invoked gateway or registry APIs and when |
| Amazon EventBridge | Model customization and batch inference jobs | Near real-time job state change events | Removes `Get*` polling and prevents API rate limits |

## How it works in practice

The team first adds the missing `cloudwatch:PutMetricData` permission (scoped with condition `"cloudwatch:namespace": "AWS/Bedrock/Agents"`) to the agent's IAM service role so `InvocationCount`, `TotalTime`, and `ModelLatency` start appearing in CloudWatch. Next, they run an automated diagnostic script that prepares the working draft, verifies `preparedAt`, and calls `invoke_agent` against `TSTALIASID` with `enableTrace=True` and streaming enabled to inspect every reasoning step and tool call:

```python
import time
import boto3

agent_mgmt = boto3.client("bedrock-agent", region_name="us-east-1")
agent_rt = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "my-agent-id"
prep = agent_mgmt.prepare_agent(agentId=agent_id)
agent_info = agent_mgmt.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"]["preparedAt"])

time.sleep(2)

response = agent_rt.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="diagSession001",
    inputText="Check open tickets for order 1042 and explain next steps.",
    enableTrace=True,
    streamingConfigurations={"streamFinalResponse": True},
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        text = event["chunk"]["bytes"].decode("utf-8")
        print("CHUNK:", text)
    if "returnControl" in event:
        print("RETURN_CONTROL:", event["returnControl"])
```

The trace output reveals that the agent calls the knowledge base twice before invoking the remediation action group, explaining why `TotalTime` exceeds `ModelLatency`. Finally, to eliminate the polling loop on nightly batch inference jobs, the team configures an EventBridge rule listening for Bedrock batch inference job state changes so downstream notifications fire automatically when a job finishes.

:::predict An agent request has a long `TotalTime`, a much shorter `ModelLatency`, and its trace shows two knowledge base calls before an action group. Which part should the operator investigate first?
Inspect the knowledge base calls and intervening orchestration steps in the trace. The gap between `TotalTime` and `ModelLatency` points to time outside model inference, and the recorded calls provide a concrete place to measure that delay.
:::

```oca-lab
{
  "id": "aip-c01-agent-trace-review-001",
  "type": "branch",
  "title": "Locate the delay in an agent request",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "CloudWatch shows a jump in TotalTime while ModelLatency is steady. What evidence should the operator collect before changing the model?",
      "choices": [
        {
          "label": "Choose a faster model based on the total duration alone.",
          "verdict": "avoid",
          "outcome": "The delay may persist after the change.",
          "explain": "The inference metric is steady. Total duration includes work performed outside the model."
        },
        {
          "label": "Compare traces for slow and typical requests over the affected interval.",
          "verdict": "best",
          "outcome": "The team can time the operations surrounding inference.",
          "explain": "The gap can include retrieval and action groups. Traces help isolate which step changed.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Slow traces spend most of their time waiting for the inventory action group. What check would narrow the cause?",
      "choices": [
        {
          "label": "Match the affected action calls to inventory service logs and compare their durations with normal calls.",
          "verdict": "best",
          "outcome": "The dependency owner gets a specific interval and operation to inspect.",
          "explain": "Matching the same requests distinguishes slow inventory processing from delays elsewhere in orchestration."
        },
        {
          "label": "Increase the number of passages retrieved from the knowledge base.",
          "verdict": "avoid",
          "outcome": "The inventory wait remains untested.",
          "explain": "Retrieval completed promptly in these traces. Fetching more passages changes an unrelated step."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Testing an agent draft without calling `PrepareAgent`.** Edits to instructions, action groups, or knowledge bases do not take effect in `TSTALIASID` until you prepare the agent and verify `preparedAt`.
- **Trying to run `InvokeAgent` from the AWS CLI.** The AWS CLI does not support `InvokeAgent`; use an AWS SDK (such as `boto3`) or the Amazon Bedrock console test window.
- **Omitting `cloudwatch:PutMetricData` on the agent service role.** Without that permission conditioned on `AWS/Bedrock/Agents`, agent runtime metrics fail to populate in CloudWatch.
- **Overlooking `bedrock:InvokeModelWithResponseStream` when enabling streaming.** Agents created with streaming enabled require stream invocation permission on the agent execution role.
- **Polling `GetModelInvocationJob` or `GetModelCustomizationJob` in tight loops.** Polling wastes compute and triggers API rate limits; use EventBridge state change rules instead.
:::

:::exam-lens Exam focus
- Know how to isolate agent bottlenecks by comparing `TotalTime` against `ModelLatency` and checking `TTFT` with streaming enabled in `AWS/Bedrock/Agents`.
- Remember the `PrepareAgent` + `GetAgent` (`preparedAt`) + `InvokeAgent` (`TSTALIASID`, `enableTrace`, `returnControl`) workflow and the AWS CLI limitation.
- Understand AgentCore Observability's three pillars: OTEL-compatible tracing, CloudWatch metrics/dashboards for agents/gateway/memory, and CloudTrail auditing for AgentCore Gateway and Agent Registry.
- Know that EventBridge monitors Amazon Bedrock model customization jobs and batch inference jobs in near real time without `Get*` polling.
:::

## Summary

- `AWS/Bedrock/Agents` metrics track agent invocations, `TotalTime`, `TTFT`, `ModelLatency`, throttles, and token counts across `Operation`, `ModelId`, and `AgentAliasArn` dimensions.
- Testing with `InvokeAgent` (`enableTrace=True`) exposes step-by-step orchestration traces, knowledge base citations, and `ReturnControlPayload` predictions after `PrepareAgent` packages the `DRAFT`.
- Amazon Bedrock AgentCore emits OpenTelemetry-compatible traces, CloudWatch metrics and runtime dashboards, and CloudTrail audit logs for Gateway and Registry APIs.
- Amazon EventBridge delivers near real-time state change events for model customization and batch inference jobs, eliminating rate-limited polling.
