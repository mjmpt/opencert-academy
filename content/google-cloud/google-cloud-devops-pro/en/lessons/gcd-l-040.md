---
id: gcd-l-040
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-5.2
lang: en
title: Measure and reduce token consumption in production
summary: Attribute model token usage correctly, reduce repeated context, and choose caching or asynchronous inference
  without hiding quality or latency tradeoffs.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-observability
  title: Monitor model usage and token metrics
  checked: '2026-12-13'
  expect:
  - If you chart input tokens or compute a prompt cache hit rate for a model that uses prompt caching
  - The way input is counted affects only metrics
- url: https://docs.cloud.google.com/gemini/platform/models/capabilities/get-token-count
  title: Use the Count Tokens API
  checked: '2026-12-13'
  expect:
  - Token counts for multimodal inputs (images, video, audio) are an estimation
  - The accurate usage for billing is only available after execution within the response's usage_metadata
- url: https://docs.cloud.google.com/gemini/platform/models/capabilities/context-caching
  title: Context caching overview
  checked: '2026-12-13'
  expect:
  - Context caching helps reduce the cost and latency of requests to Gemini that contain repeated content
  - Explicit caching offers more control and ensures a discount on input tokens that reference an existing context
    cache
  - There are also storage costs based on how long caches are stored
- url: https://docs.cloud.google.com/gemini/platform/models/consumption-options/batch-inference
  title: Batch inference with Gemini
  checked: '2026-12-13'
  expect:
  - Batch jobs are processed asynchronously and are not designed for real-time applications
  - Optimize for Cost
- url: https://docs.cloud.google.com/gemini/platform/models/consumption-options
  title: Consumption options
  checked: '2026-12-13'
  expect:
  - Reduce prompt size
  - Limit output tokens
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
A product team runs a support assistant on Gemini models. Its bill rises after engineers add a longer policy prompt, include full conversation history, and enable tool use. The project dashboard shows a flat input-token line, but cached-token metrics rose and one model's output has become much longer. Finance wants a forecast, while the service owner needs to keep answer quality and response time within target. The team must understand what the token reports mean before changing prompts or traffic paths.
:::

## What you need to know

### Define the token accounting boundary

Token consumption is a workload measure, but a token count is meaningful only with its model, request type, time interval, and token category. Record the model and version, location, traffic mode, application or service, request count, input tokens, output tokens, cached input tokens when reported, and errors. Add a stable owner or workload label so that one product can be compared across projects or environments. Do not mix model families or pay-as-you-go and reserved traffic in one unit-cost calculation without preserving those dimensions.

A token count generated before execution is an estimate. Google's Count Tokens documentation says multimodal counts can differ from final consumption, and the accurate billing usage is available after execution in the response `usage_metadata`. Use preflight counts to reject or route oversized prompts and to estimate a workload. Use response usage metadata and the provider's billing reports to reconcile actual consumption. Store request-level counters or aggregates according to privacy policy. A prompt itself is not a suitable billing label and may contain customer data.

Metrics require extra care when prompt caching is involved. The model observability metric separates token types such as `input`, `output`, `cache_read_input`, and `cache_write_input`. Whether `input` already includes cache tokens depends on the model. For some model families, cached token categories must be added to uncached input to compute total input. For others, `input` already includes those tokens, so adding cache categories counts the same input twice. Follow the current model-specific definition. The dashboard's metric arithmetic and the response's usage metadata are related signals, but should not be substituted for each other without verifying their semantics.

A useful operational measure is consumption per completed unit of work: tokens per resolved support case, successful request, or accepted answer. Track input and output separately. A rising total can be caused by traffic growth, longer user conversations, more tool turns, longer model responses, retries, or a cache hit pattern change. Normalize by useful work to distinguish scale from inefficiency. Pair token use with latency, errors, and a quality measure so an apparent saving does not mask failed or incomplete answers.

### Optimize content before buying more capacity

Start by finding what is repeated and what is unnecessary. Review system instructions, conversation history, retrieved passages, tool outputs, examples, and answer limits. Keep required policy instructions, but remove duplicated statements and irrelevant context. Retrieve relevant chunks instead of attaching an entire corpus when the task can be supported by targeted retrieval. Bound the number and size of tool results. Shorter prompts can reduce time to first token, while output limits can reduce long generations and time to last token. Set limits only after deciding how the application should handle a truncated response.

Run representative prompts through a quality test set after each change. Measure the same task outcomes, refusal and escalation behavior, tool correctness, latency percentiles, and tokens per successful task. A concise prompt is not an improvement if it removes safety instructions or causes more retries. When a smaller output is required, use a clear response contract or structured format and ensure downstream code handles validation failures.

Caching is useful when requests repeatedly contain the same substantial content. Implicit caching can reduce cost when an eligible request reuses a prompt prefix. Explicit caching gives the application more control over which content is cached and its lifetime. Before creating an explicit cache, estimate reuse frequency and the cost of storing the cache for its time to live. A cache that is rarely reused can cost more to maintain than the input processing it avoids. Check supported models, minimum cache requirements, regions, and current pricing for the intended traffic.

Cache boundaries are a security and correctness control as well as a performance choice. Do not place one user's private context in a shared cache that another user's request can reference. Partition reusable content by tenant or permission boundary, and keep user-specific information in the request only when access checks permit it. Version stable reference content so stale cache data can be retired after a policy or product change. Observe cache tokens and hit rates without logging the sensitive content itself.

### Route asynchronous work and forecast demand

Not every task needs an immediate model response. Batch inference can process eligible high-volume requests asynchronously and is intended for workloads that can wait for completion. It is not a replacement for an interactive endpoint with a strict response-time objective. Review current model and feature support, job limits, queueing behavior, result handling, and billing before moving a workload. Keep retries idempotent and track submitted, completed, failed, and cancelled records so batch usage reconciles to useful outputs.

Forecast token demand from request volume and representative token distributions, not a single average. Include peak concurrency, prompt and response size, tool loops, retries, cache hit assumptions, and batch completion windows. Then apply the rate card for the selected model, location, traffic mode, and token category. Maintain actual, forecast, and capacity reservation values separately. If a team uses Provisioned Throughput, reconcile reserved capacity with actual traffic and the model's supported reporting rather than treating token totals as direct proof of reservation efficiency.

| Technique | Useful when | Cost or reliability check |
|---|---|---|
| Prompt and output reduction | Repeated instructions or oversized responses are measurable | Quality, safety, truncation, and retry rates |
| Context caching | Large stable context recurs across requests | Hit rate, storage duration, cache eligibility, tenant boundary |
| Batch inference | Work is high volume and can complete asynchronously | Queue delay, job failure handling, supported features |
| Model or route choice | Tasks have different quality and latency needs | Representative evaluation, token rates, and fallback behavior |
| Token forecasting | Planning capacity or spend for a service | Workload growth, peak shape, and actual response metadata |

## How it works in practice

The support assistant owner creates a token review dashboard grouped by model, environment, request type, and service version. It reports requests, successful resolutions, input and output usage metadata, cache tokens where available, errors, p95 latency, and evaluation pass rate. The dashboard notes the model-specific rule for adding cached tokens. For models whose input metric includes cache reads, the team does not add the cache count to the input total. For models that report only uncached input in that metric, it adds the separately reported cache categories. The team spot-checks the aggregate against response metadata and billing exports.

The team samples high-token sessions and finds that the application resends the full transcript and the same support policy on each turn. The owner preserves the required policy text but removes duplicated formatting examples, limits the history to the relevant turns, and bounds the retrieved help-center passages. They set a concise response contract and a maximum output appropriate for the user interface. Before rollout, a test set checks whether answers remain grounded, contain required escalation details, and pass safety rules. They compare tokens per resolved case, p95 response latency, and failure rates rather than just the average prompt size.

The policy document is stable across many sessions, so the team tests context caching for that shared content. They confirm model and regional eligibility and compare repeated-request cache use with cache creation and storage costs. User account records and case histories remain outside the shared cache. The test records the cache identifier, content version, expiry, hit rate, and aggregate token usage. If the policy changes, the team creates a new version and retires the old cache according to its data lifecycle procedure.

A nightly classification job can wait for asynchronous results. Engineers compare normal requests with batch inference using the same representative input set. They track queue time, completion time, completed and failed items, output quality, and actual token consumption. Interactive support chat remains on a real-time path. The finance forecast includes both workloads but retains their separate service levels and consumption modes.

Finally, the owner forecasts next month's usage using request growth, observed token distributions, cache hit assumptions, and retry rates. The forecast includes high-demand scenarios, not only the recent average. Actual usage is reconciled after rollout. If token use per resolved case falls but retries or support escalations rise, the team reverses or adjusts the prompt change. This keeps FinOps decisions tied to useful outcomes.

:::predict A Gemini dashboard shows flat input tokens but higher cache-read tokens and output tokens; the model metric definition says input includes cached reads, while response usage metadata confirms longer outputs. What should finance count?
Use response usage metadata and billing exports for actual consumption, apply the documented metric semantics without adding cache reads twice, and investigate the output increase separately.
:::

:::warning Common pitfalls
- **Treating a token estimate as the final billable count.** Use response usage metadata for actual request consumption.
- **Adding cached tokens to input without checking model semantics.** Some metrics already include them and would double count.
- **Optimizing prompt length without evaluating answers.** Compare quality, safety, retries, and latency on representative tasks.
- **Caching content without a reuse and lifetime calculation.** Include cache creation, storage duration, and expected hits.
- **Sharing tenant-specific information through a common cache.** Enforce the same access boundary for cached context as for the source data.
- **Moving interactive work to batch to pursue lower cost.** Confirm the task can meet an asynchronous completion target.
:::

:::exam-lens Exam focus
- Distinguish estimated token counts from actual response usage metadata.
- Interpret input, output, and cached-token metrics according to model-specific semantics.
- Choose prompt reduction, context caching, model selection, or batch inference for an appropriate workload.
- Forecast token consumption from task volume, usage distributions, cache behavior, and retries.
- Validate token optimization against quality, safety, latency, and successful-work measures.
:::

## Summary

- Attribute tokens by model, service, request type, and token category before forecasting cost.
- Preflight token counts are estimates; response usage metadata provides actual request usage.
- Model-specific metrics may include or exclude cache tokens from input totals.
- Caching can help repeated large context, but reuse, storage cost, data isolation, and lifecycle matter.
- Batch inference suits eligible work that can run asynchronously, not latency-sensitive interactions.
- Measure savings per successful task alongside quality and reliability.
