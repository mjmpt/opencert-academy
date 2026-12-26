---
id: gcd-l-006
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.2
lang: en
title: Plan Provisioned Throughput for agent reliability
summary: Estimate model throughput from real request shapes and automate capacity decisions with dependency-aware
  review.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/platform/models/consumption-options/provisioned-throughput/measure-provisioned-throughput
  title: Calculate Provisioned Throughput requirements
  checked: '2026-12-13'
  expect:
  - Provisioned Throughput is measured in tokens per second
  - Throughput doesn't accumulate
  - Provisioned Throughput needs
- url: https://docs.cloud.google.com/gemini/platform/models/consumption-options/provisioned-throughput/supported-models
  title: Supported models
  checked: '2026-12-13'
  expect:
  - specific model ID and not a model alias
  - doesn't include or bypass quotas for other tools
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
A customer support company runs an agent that drafts answers from internal knowledge. During weekday peaks, response latency rises and some requests spill into a less predictable capacity path. The reliability team needs to decide whether Provisioned Throughput (PT) fits, estimate demand from actual request shapes, and automate safe capacity reviews without assuming the reservation covers every agent dependency.
:::

## What you need to know

### Capacity is based on work, not only request count

Provisioned Throughput reserves model serving capacity for supported Gemini platform models. Google measures it in throughput units that account for the model's input and generated output. Query requests per second alone are not enough to size a workload. A short prompt and a long prompt each count as one request, but they consume different amounts of model capacity.

A useful demand profile includes request rate over time, input size, output size, modality, model identifier, and peak concurrency. Apply the documented burndown rates for the specific model and modality. For example, a rate can assign different capacity cost to input and output tokens. Rates vary by model and can change, so do not transfer a number from one model's table to another. Use the vendor estimator or documented calculation with measured production-shaped traffic before selecting capacity.

Provisioned capacity does not accumulate when unused. A quiet hour does not bank capacity for the next burst. Conversely, sustained traffic above the reserved amount may spill over according to the configured endpoint and request behavior. Review the operational and billing consequences of spillover. Model aliases and version identifiers also matter: the supported models documentation states that PT calls require a specific model version ID rather than a model alias.

### Agent reliability includes dependencies

An AI agent often calls tools such as retrieval, grounding, search, or an internal API. PT for a model does not automatically reserve capacity or quota for these other dependencies. A model can have available throughput while an external tool is throttled or slow. Instrument each dependency separately and include it in the service's latency and availability objectives.

The supported models documentation also describes limitations such as unsupported batch inference and separate quotas for tools. Confirm that the actual invocation path uses a supported model and endpoint. Product-mediated calls may not consume the reservation in the way direct model requests do. Validate the end-to-end architecture, not just the model name in an architecture diagram.

For reliability, establish a fallback policy before peak traffic. Decide whether excess requests should spill over, queue, degrade to a smaller response, or receive a retryable error. A retry storm can increase load and worsen latency. Use bounded retries, deadlines, and clear user-facing behavior. Measure tail latency and successful task completion, not only average token throughput.

### Automate evidence and review

Infrastructure automation can manage supporting resources, alert policies, dashboards, and deployment configuration, but changing a capacity order or model identifier should follow a reviewed process. Keep recommendations and changes traceable to measurements. A nightly job can summarize peak token demand and spillover metrics, then open a review item when capacity no longer matches the service objective. Avoid a blind controller that continuously changes reservations based on a single short-lived spike.

An operational recommendation is useful when it identifies the observed condition, expected effect, scope, and validation method. Track a baseline before applying it. For a proposed increase, estimate whether the change addresses a sustained capacity deficit or merely masks slow tools, inefficient prompts, or an upstream bottleneck. For a proposed decrease, evaluate headroom and the consequence of an unplanned peak. Separate measurement from approval when the change affects production availability or recurring spend.

| Signal or decision | What it tells you | What it does not prove |
|---|---|---|
| Requests per second | Arrival rate | Token or modality demand per request |
| Input and output tokens per second | Model work compared with PT throughput | Tool quota or application success |
| Spillover and quota errors | Requests exceeding the intended serving path or quota | Root cause without endpoint and dependency context |
| Agent end-to-end latency | User-visible response time | Which dependency caused the delay |
| PT order size | Reserved model capacity | That every agent request uses that order |

## How it works in practice

The team samples a representative week of traffic and segments by model version, hour, prompt size, generated output, and tool usage. It uses the official supported-model table and calculator for the selected model. The team estimates peak throughput using input and output volume, applies the model-specific rates, and compares the estimate with observed spillover and service objectives. It also checks that the agent calls the model directly with the supported version ID and that downstream grounding or retrieval quotas have independent capacity.

A review packet can include a calculation rather than a single unexplained number:

```text
model: selected-supported-version
peak request rate: measured from production traffic
input demand: input tokens per request x peak requests per second
output demand: output tokens per request x peak requests per second
burndown: apply the published model and modality rates
other dependencies: measure separately
recommendation: compare required throughput, observed spillover, and headroom
```

This is a method, not a universal formula with fixed rates. Consult the current model-specific page before calculating. Include a short load test that preserves realistic prompt and response sizes. Use an isolated or otherwise controlled test environment, define request limits, and coordinate tests with service owners. A synthetic test that sends tiny prompts can understate capacity need; a test that omits tool calls can miss the actual bottleneck.

The automation can produce a dashboard and a change proposal when observed demand crosses a sustained threshold. The proposal should state the measurement window, model ID, estimated input and output rates, spillover behavior, tool quotas checked, and expected result. A reviewer compares that evidence with the service objective and confirms the proposed change. Afterward, the team watches latency, error rate, token use, and tool health across a defined period. If the model latency improves but task completion does not, investigate retrieval and application stages before changing the reservation again.

For a release that switches a model version, validate PT support and capacity assumptions for that exact version before deploying. An alias can move independently, while the supported path requires the specific version identifier. Test the fallback path too. If the agent sends dedicated-only traffic, excess requests may not take the same route as shared traffic. The chosen request mode must align with the reliability design and user expectations.

:::warning Common pitfalls
- **Sizing only from queries per minute.** Include input and output size, modality, and peak rate.
- **Assuming PT covers grounding or agent tools.** Verify and monitor each dependency's quota separately.
- **Using a model alias for a PT workflow.** Confirm the supported exact model version ID.
- **Treating idle capacity as banked capacity.** Plan for the peak interval because unused throughput does not carry forward.
- **Automating changes from a brief spike.** Use a measurement window, documented recommendation, approval, and post-change validation.
- **Using average latency as the sole SLO signal.** Include tail latency, errors, spillover, and successful task completion.
:::

:::exam-lens Exam focus
- Distinguish PT capacity from request count and other service quotas.
- Identify the model-specific inputs needed to estimate throughput.
- Recognize that an agent's dependencies can limit reliability even when model capacity is available.
- Use operational data and reviewed recommendations to guide automation.
:::

### Case review: SLO and capacity evidence

A checkout service breaches its latency objective during a promotion. The request count is flat, CPU is below its alert threshold, and the error budget burn alert fires. The on-call team suspects a regional capacity shortage, while the release owner suspects a slow downstream dependency. Compare latency by route, region, and dependency, then align those charts with the rollout timestamp. Flat request count weakens a simple demand-spike explanation but does not rule out uneven traffic or saturation in a narrower resource. Low CPU also does not rule out connection pool exhaustion, storage latency, or dependency queuing. The error budget alert tells the team that reliability is being consumed faster than the objective allows; it does not identify a root cause. Pause further rollout if the change is implicated, preserve the current telemetry window, and compare the affected revision with the prior healthy one. Choose mitigation from the signal that distinguishes the competing causes, not from a single aggregate dashboard.

:::predict Latency rises after promotion while request volume and aggregate CPU stay flat. Which evidence best separates a dependency regression from regional capacity pressure?
Break down latency by route, region and dependency, aligned to the rollout, and compare the affected revision with the prior one.
:::

## Summary

- PT capacity reflects model work, including input and generated output.
- Capacity estimates depend on model version, modality, and request shape.
- Other agent tools and quotas require separate planning and monitoring.
- Automate evidence gathering and recommendations, with review for production changes.
- Validate end-to-end latency and task success after a capacity or model change.
