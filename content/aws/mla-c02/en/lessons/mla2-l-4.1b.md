---
id: mla2-l-4.1b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-4.1]
lang: en
title: "Observing generative AI workloads with CloudWatch, Bedrock evaluations, and AgentCore"
summary: "Monitor foundation models and RAG pipelines using Amazon CloudWatch generative AI observability, Amazon Bedrock Evaluations, and Amazon Bedrock AgentCore Observability."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/GenAI-observability.html
    title: "Generative AI observability (Amazon CloudWatch)"
    checked: 2026-12-30
    expect: ["generative ai observability"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
    title: "Evaluate the performance of Amazon Bedrock resources (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["evaluate the performance of amazon bedrock resources"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
    title: "Observability, audit logging, and tracing for your agents (Amazon Bedrock AgentCore)"
    checked: 2026-12-30
    expect: ["observability, audit logging, and tracing for your agents"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Diagnosing truncated agent streams and silent RAG quality drops
A customer support chatbot built on Amazon Bedrock, a Knowledge Base, and a three-tool agent experienced intermittent 14-second latency spikes, occasional truncated streaming answers, and declining customer satisfaction scores. Standard API Gateway logs showed HTTP 200 responses, revealing nothing about whether the bottleneck sat in Knowledge Base retrieval, Bedrock Guardrails evaluation, a failing external CRM tool, or foundation model throttling.
:::

## CloudWatch generative AI observability

Traditional application monitoring captures request counts and HTTP status codes, which miss the multi-hop behavior of generative AI pipelines. **Amazon CloudWatch generative AI observability** provides pre-configured dashboards, end-to-end prompt tracing, and automated quality insights across managed Bedrock workloads, self-hosted models, and third-party agents orchestrated with **Strands Agents SDK**, **LangChain**, or **LangGraph**.

CloudWatch GenAI observability links three diagnostic views together:

1. **Pre-configured model and application views**: Track `InvocationLatency`, `TimeToFirstToken` (critical for streaming UX), `InputTokenCount`, `OutputTokenCount`, `InvocationThrottles`, and error rates by model ID and operation.
2. **End-to-end prompt tracing**: Trace a single user turn across every internal span: prompt assembly, Knowledge Base retrieval latency, Bedrock Guardrails intervention checks, LLM generation calls, and external tool invocations.
3. **CloudWatch integration stack**: Correlate GenAI spans with **Application Signals** for dependency maps, **CloudWatch Logs Insights** for structured JSON trace queries, **Sensitive data protection** to mask PII inside log streams, and **CloudWatch Alarms** on quality or latency regressions.

| Telemetry signal | What it reveals | Remediation action |
|---|---|---|
| High `TimeToFirstToken` | Slow prompt prefill, oversized RAG context, or missing prompt cache hit | Trim retrieved chunk count or enable Bedrock Prompt Caching |
| High `InvocationThrottles` (`429`) | On-demand RPM/TPM quota saturation in one Region | Enable cross-Region inference profiles or Provisioned Throughput |
| Guardrail `INTERVENED` trace span | Prompts or tool outputs triggering content/topic/grounding filters | Inspect blocked category and refine topic rules or RAG citations |
| High `OutputTokenCount` + `stopReason: max_tokens` | Truncated streaming responses hitting token ceiling | Raise `maxTokens` or constrain verbose tool/chain outputs |

:::exam-lens Distinguish Time-to-First-Token from total invocation latency
In streaming chat applications, users judge responsiveness by **Time-to-First-Token (TTFT)** rather than total generation duration. If a trace shows short TTFT (400 ms) but long total latency (11 s), the model is generating many output tokens; constrain output length or switch to a faster model tier. If TTFT itself is 9 seconds, the bottleneck sits upstream in Knowledge Base retrieval, reranking, or long uncached prompt prefill.
:::

## Evaluating FM and RAG quality with Amazon Bedrock Evaluations

Latency and error metrics cannot tell you if a model started hallucinating after a prompt edit or knowledge base chunking change. **Amazon Bedrock Evaluations** measures quality systematically across both foundation models and RAG pipelines (including Bedrock Knowledge Bases and external RAG sources):

- **Programmatic evaluation jobs**: Evaluate models rapidly using built-in benchmark datasets or custom JSONL prompt datasets across dimensions such as accuracy, robustness, and toxicity.
- **LLM-as-a-judge evaluations**: Pair your target model or Knowledge Base with a second capable **judge foundation model** to score open-ended responses on correctness, completeness, helpfulness, faithfulness (whether claims stay grounded in retrieved passages), and citation relevance without writing fragile string-matching scripts.
- **Human-based evaluation jobs**: Route nuanced domain prompts (medical, legal, or tone reviews) to internal subject-matter experts through a managed review UI when automated judges lack domain subtlety.
- **RAG retrieval vs. generation separation**: Bedrock RAG evaluations isolate **retrieval metrics** (context relevance, context coverage) from **generation metrics** (faithfulness, answer correctness). That split proves immediately whether a bad answer came from missing chunks in OpenSearch/S3 or from the generator FM ignoring retrieved facts.

## Monitoring agents with Bedrock AgentCore Observability

Autonomous agents introduce failure modes that never occur in single-turn inference: infinite reasoning loops, tool schema mismatches, partial collaborator failures, and **truncated streaming** when a client disconnects or hits token limits mid-plan.

**Amazon Bedrock AgentCore Observability** monitors production agents across three pillars:

1. **Tracing and telemetry (OpenTelemetry)**: AgentCore emits standardized **OpenTelemetry (OTEL)** spans for every reasoning step, memory lookup, gateway tool call, and collaborator delegation. Engineers inspect exact execution paths and intermediate tool payloads to pinpoint where an agent stalled or misrouted a task.
2. **Metrics and monitoring dashboards**: Built-in CloudWatch dashboards track **session count**, **latency**, **turn duration**, **token usage**, and **error rates** segmented across agent runtimes, **AgentCore Gateway** resources, and **AgentCore Memory** resources, with rich metadata tags for per-tenant or per-environment filtering.
3. **Audit logging**: Captures immutable records of who invoked which agent, which tools executed, and what memory records changed.

To detect and automate recovery from common agent failures:

- **Tool failures**: Alert when gateway tool span error rates (`HTTP 5xx` or timeout exceptions) spike; configure bounded retries with exponential backoff and clear error messages back to the FM so it can recover or fail gracefully instead of retrying infinitely.
- **Coordination failures**: Watch trace depth and step counts per `sessionId`. Set maximum iteration limits (`max_turns` / loop guards) and alarm when multi-agent delegations cycle between two collaborators without converging. Track supervisor delegation latency separately from collaborator tool execution so you know whether the planner or a downstream service stalled.
- **Truncated streaming**: Monitor completion `stopReason` distributions (`max_tokens` vs. `end_turn`) and stream disconnection errors so oversized tool outputs or abrupt token ceilings trigger alerts before customers receive cut-off replies.
- **Automated circuit breakers**: When downstream APIs degrade or Bedrock throttling rates climb above SLA limits, route CloudWatch Alarms through EventBridge or Lambda feature flags to switch to fallback inference profiles (cross-Region routing), degrade gracefully to cached Knowledge Base search results, or disable failing non-critical tools until health recovers.

## Comparing monitoring tools across classical ML and GenAI

Choosing the right AWS monitoring surface avoids duplicate dashboards while covering every layer of the stack:

| Workload layer | Primary AWS monitoring tool | Key signal tracked |
|---|---|---|
| **Bedrock model and RAG runtime** | CloudWatch generative AI observability | `TimeToFirstToken`, token counts, prompt traces, guardrail interventions |
| **Bedrock agent orchestration** | Bedrock AgentCore Observability (OTEL) | Step-by-step spans, memory/gateway telemetry, session error rates |
| **Offline and scheduled FM/RAG quality** | Amazon Bedrock Evaluations | Correctness, faithfulness, context relevance, human review scores |
| **SageMaker AI real-time / async endpoints** | SageMaker AI enhanced metrics + drift pipelines | `GPUUtilization`, `ModelLatency`, feature distribution and label drift |

```python
# Inspect CloudWatch Logs Insights query for agent tool failures and truncated streams
query = """
fields @timestamp, sessionId, agentId, spanName, statusCode, stopReason, durationMs
| filter statusCode >= 400 or stopReason = "max_tokens"
| sort @timestamp desc
| limit 50
"""
print(query.strip())
```

:::predict Predict before checking: an Amazon Bedrock Evaluation job on your RAG pipeline reports high **context relevance** (0.91) for retrieved chunks, but low **faithfulness** (0.42) in the final answer. Should you tweak Knowledge Base chunking first, or adjust the generator system prompt and model?
Adjust the **generator system prompt, temperature, or foundation model** (and optionally add Bedrock Guardrails contextual grounding checks). High context relevance proves the retriever already fetched the right passages, whereas low faithfulness shows the generator model is contradicting or extrapolating beyond those passages.
:::

Returning to the support chatbot incident, turning on CloudWatch generative AI observability and AgentCore OTEL tracing reveals that 14-second spikes align with a third-party CRM tool span timing out after 10 seconds, while truncated replies correlate with `stopReason: max_tokens` whenever CRM JSON payloads exceed 3,000 tokens. Capping tool output payloads, adding bounded retries, and scheduling weekly Bedrock LLM-as-a-judge RAG evaluations closes every blind spot.
