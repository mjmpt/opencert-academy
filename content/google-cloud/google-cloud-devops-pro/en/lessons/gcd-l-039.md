---
id: gcd-l-039
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-5.1
lang: en
title: Monitor agent execution paths and operational health
summary: Instrument agent telemetry, inspect traces and tool performance, and protect sensitive conversation data
  while reducing latency and failures.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/platform/scale/runtime/monitoring
  title: Set up monitoring for Agent Runtime
  checked: '2026-12-13'
  expect:
  - Agent Runtime automatically collects and processes operational metrics for deployed agents
  - Request count
  - Request latencies
- url: https://docs.cloud.google.com/stackdriver/docs/observability/agent-observability
  title: Agent observability in Google Cloud
  checked: '2026-12-13'
  expect:
  - Application Monitoring in Google Cloud provides both agent observability and application observability
  - Logs provide information about events and errors
  - Traces provide information about execution paths
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/scale/runtime/tracing
  title: Set up tracing for agents
  checked: '2026-12-13'
  expect:
  - Cloud Trace lets you analyze the performance of your agents by tracing the timeline of operations for each query
  - enables the agent traces, logs, and metrics
  - doesn't include prompts and response data
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/observability/traces
  title: View agent traces
  checked: '2026-12-13'
  expect:
  - a directed acyclic graph (DAG) of its spans, inputs and outputs, and metadata attributes
  - Configure agent tracing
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
A support agent begins taking longer to answer after a new knowledge connector and tool were enabled. The monthly application dashboard still shows a healthy average response time, but customers report pauses and occasional duplicate actions. The on-call team must determine whether the delay comes from model calls, tool calls, or the agent runtime, and check whether any diagnostic data contains customer prompts.
:::

## What you need to know

### Treat an agent run as a sequence, not one latency number

An agent request can involve model inference, one or more tool calls, application code, and additional model turns. Total response time hides where the time was spent. Cloud Trace represents a request as a trace containing spans, with each span corresponding to a unit of work such as a function call, model interaction, or external tool call. Use the parent request span to understand end-to-end delay, then compare child spans to locate the slow segment. A trace only shows the parts that emit and export telemetry, so missing spans do not prove that a dependency was idle.

Metrics, traces, and logs answer different operational questions. Metrics show changes in rates and distributions over a time interval. Traces show the execution path for selected requests. Logs provide event and error detail that can explain a failed operation. Use all three to test one hypothesis. For example, a rise in p95 latency with steady request volume and normal container CPU may point toward a slow tool. A higher error rate in that tool's spans and corresponding application logs can support that explanation. A chart alone rarely identifies the cause.

Agent Runtime automatically collects operational metrics for deployed agents, including request count, request latency, and container CPU and memory allocation time. These let an operator establish a baseline without first writing custom metrics. For Agent Development Kit agents, enabling the documented telemetry setting can add OpenTelemetry based metrics, traces, and logs. Check the current runtime documentation for supported agent framework versions and configuration because telemetry behavior can vary by runtime and SDK version.

### Measure the dimensions that explain user impact

Start with traffic, latency percentiles, and error rates. Compare p50 with p95 or p99 to see if the slowdown affects a tail of requests or the typical request. Segment by model, tool, feature, region, or agent version when the dashboard exposes that dimension. Averages across tools can hide one failing integration. Track tool call count as well as latency: an agent that begins calling the same tool repeatedly can increase both delay and resource consumption without a dramatic change in model latency.

For agent workflows, include operational metrics that reflect the work performed: sessions, turns, invocations, tokens, model call count, tool call count, and tool-specific errors where available. CPU and memory help identify runtime pressure, but a healthy container does not establish that the agent's choices are correct. A higher token count may be expected after a longer conversation. Compare like-for-like request populations and annotate deployments or prompt changes before drawing conclusions.

Online evaluation scores answer a different question from operational health. A response can be fast and successful at the API level while being low quality or unsafe. If the deployed platform supports evaluations or quality metrics, monitor them separately from latency and error rate. Define alert thresholds from the product's user impact and baseline. Do not copy a threshold from another agent with a different tool path or response contract.

### Instrument telemetry and preserve privacy

Built-in runtime metrics may be available automatically, while traces and richer framework telemetry require configuration. Confirm the APIs, roles, SDK version, and export settings for the selected agent runtime. Then send a known test request and verify that the expected metric and trace appear in the intended project. Use a request or trace identifier to correlate the trace with logs. Keep project, region, agent version, and environment labels consistent so comparisons remain meaningful.

Operational metadata and conversation content have different sensitivity. Enabling standard agent telemetry does not necessarily mean that prompts and responses are included. Google documents separate controls for capturing message content in agent traces and logs. Before enabling content capture, review the data handling purpose, customer notice or consent requirements, access controls, retention, redaction, and incident procedures. A trace can expose sensitive inputs if content capture is enabled. Prefer metadata such as operation, latency, token counts, status, and tool name for routine performance dashboards.

Sampling and asynchronous export affect what an operator can see. An individual trace might not be present if sampling excludes it, and metrics can arrive on a different schedule than logs or spans. Use aggregate metrics for alerting and sampled traces for investigation. Do not make a paging rule that expects every request to have a trace. If a dashboard is empty, check telemetry configuration, scope, permissions, time range, and export delay before declaring the agent healthy or broken.

| Signal | Best for | Key limitation |
|---|---|---|
| Runtime and request metrics | Detecting changes in volume, latency, errors, CPU, and memory | Aggregate metrics do not explain an individual decision path |
| Trace spans | Finding the slow model, tool, or code operation in a request | Missing or sampled spans leave gaps |
| Logs | Reviewing errors and event details | Prompt or response capture can expose sensitive content |
| Evaluation results | Tracking quality or safety on supported platforms | Quality scoring is separate from availability and latency |

## How it works in practice

The on-call engineer records the exact interval, agent version, region, and customer impact. In Cloud Monitoring, they compare request volume, p50 and p95 latency, errors, CPU allocation, and memory allocation before and after the connector change. Request volume is steady. p50 is nearly unchanged but p95 has increased, so the issue is concentrated in some runs rather than every answer.

The engineer opens traces for slow requests and inspects the span timeline. A new search tool call consumes most of the additional time. Some requests repeat the same lookup after receiving an empty result. The engineer checks correlated logs for timeout and empty-result events, then verifies the connector's query behavior with its owner. They avoid increasing the agent's model capacity because the trace does not show model inference as the slow segment.

The team changes the tool response handling in a test deployment. It records a baseline and reruns the same representative prompts. The comparison includes p95 end-to-end latency, p95 tool latency, calls per request, error rate, and response quality. If the number of tool calls falls while quality stays within the agreed evaluation threshold, the fix can be rolled out gradually. If quality declines or the error rate rises, the team rolls back and revises the tool behavior.

During the investigation, the engineer confirms that standard traces contain operational attributes but not prompt and response content. A separate setting would be required to capture conversation content. The privacy owner does not approve that setting for this incident. The team uses request IDs, tool names, error codes, timing, and token counts instead. If content capture becomes necessary for a quality investigation, it will be handled through a separate reviewed configuration with restricted access and a retention plan.

A short operational dashboard presents traffic, p95 latency, error rate, model and tool latency, calls per request, and runtime utilization. Alerts use the aggregate metrics with a defined evaluation window. The runbook says to move from the alert to a trace, then to correlated logs and the owning dependency. It also documents that telemetry export and sampling can delay or omit individual traces, so responders verify coverage before using an absent trace as evidence.

```oca-lab
{
  "id": "gcd-039-agent-tool-latency",
  "title": "agent search regression",
  "type": "branch",
  "start": "node-1",
  "nodes": {
    "node-1": {
      "prompt": "Agent request volume is stable, p95 is higher after a search connector change, and traces show repeated search spans. Which investigation is best?",
      "choices": [
        {
          "label": "Enable prompt and response content capture for every agent request.",
          "verdict": "avoid",
          "outcome": "The investigation collects unnecessary message content.",
          "explain": "Broad content capture is unnecessary for this operational comparison and expands sensitive data exposure."
        },
        {
          "label": "Compare search span duration and empty-result logs by connector version using request IDs.",
          "verdict": "best",
          "outcome": "The team can locate delays by connector without collecting message text.",
          "explain": "Operational spans and logs can test the connector hypothesis while preserving the existing content-capture boundary.",
          "next": "node-2"
        }
      ]
    },
    "node-2": {
      "prompt": "The new connector version returns empty results that trigger retries; model spans are unchanged. What should the owner do?",
      "choices": [
        {
          "label": "Correct retry handling or connector behavior in a test deployment and compare calls per request, latency, and quality.",
          "verdict": "best",
          "outcome": "The test shows whether fewer tool retries shorten the request.",
          "explain": "Repeated tool spans explain the added time while unchanged model spans weaken the capacity hypothesis. Validate the connector fix against quality too."
        },
        {
          "label": "Increase model capacity because the whole agent response is slower.",
          "verdict": "avoid",
          "outcome": "Search calls still repeat after the capacity change.",
          "explain": "Additional model capacity does not change the connector's retry behavior."
        }
      ]
    }
  }
}
```

:::predict Agent p95 latency increased after a search tool change; request count is steady, traces show repeated search spans, and prompt content capture is disabled. What evidence should guide the first fix?
Compare tool-call count, tool latency, empty-result logs, and version timing using request IDs; keep prompt capture disabled unless a separate data review authorizes it.
:::

:::warning Common pitfalls
- **Treating a single average as agent performance.** Compare percentiles, failures, and work performed per request.
- **Increasing model or runtime capacity before locating the delay.** Use traces to distinguish inference, tools, and application code.
- **Assuming built-in metrics include all framework telemetry.** Verify the current runtime and SDK configuration.
- **Treating a missing trace as proof that no slow request occurred.** Consider sampling, export delay, scope, and instrumentation.
- **Capturing prompts by default for troubleshooting.** Review the separate content-capture controls and data handling before enabling them.
- **Using operational health as a proxy for response quality.** Monitor supported evaluation measures separately.
:::

:::exam-lens Exam focus
- Combine metrics, traces, and logs to isolate the source of agent latency or failure.
- Distinguish model, tool, runtime, and end-to-end performance indicators.
- Verify telemetry prerequisites and interpret gaps caused by sampling or export delay.
- Separate operational metadata from sensitive prompt and response capture.
- Validate an optimization with comparable traffic, latency, errors, and quality measures.
:::

## Summary

- Agent requests contain multiple operations, so trace spans help explain end-to-end latency.
- Runtime metrics establish health baselines; logs and traces provide diagnostic context.
- Track tool behavior and token use alongside request volume, latency, errors, and runtime resources.
- Prompt and response capture is a separate data-handling decision from routine telemetry.
- Measure quality separately from availability and performance, then validate changes against both.
