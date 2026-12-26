---
id: gail-l-3.1b
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-3.1]
lang: en
title: "Monitoring, evaluating, and managing generative AI in production"
summary: "Managing model versions and retirements, running offline and online agent evaluations, tracking quality drift and KPIs, auditing with Cloud Observability, and scaling RAG with Feature Store."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
    title: "Model versions and lifecycle"
    checked: 2026-12-13
    expect: ["retirement dates", "recommended upgrades"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/agent-evaluation
    title: "Agent evaluation"
    checked: 2026-12-13
    expect: ["Environment simulation", "Multi-turn evaluation"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/evaluate-online
    title: "Continuous evaluation with online monitors"
    checked: 2026-12-13
    expect: ["quality drift", "Online Monitors"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/observability/overview
    title: "Observability overview"
    checked: 2026-12-13
    expect: ["Observability signals", "dual-attribution logging"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/rag-engine/use-feature-store-with-rag
    title: "Use Feature Store in RAG Engine"
    checked: 2026-12-13
    expect: ["FeatureOnlineStore", "vector similarity search"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Six months after launching a customer support agent on Gemini Enterprise Agent Platform, an e-commerce company notices falling resolution rates and rising customer complaints. Return-policy rules changed last month, traffic shifted toward mobile voice transcripts, and engineering just received notice that the underlying Gemini model version will reach its retirement date next quarter. Operations leaders want a clear plan to track key performance indicators (KPIs), detect quality drift automatically, upgrade model versions without breaking workflows, audit every agent action for security, and keep RAG retrieval fast as the catalog grows.
:::

## What you need to know

### Model versions, retirement timelines, and upgrades

Generative AI models evolve rapidly, so production teams must manage model lifecycles actively rather than treating a deployed endpoint as permanent. On Gemini Enterprise Agent Platform, generally available (GA) models fall into two lifecycle tiers:

- **Standard 12-month models.** Available for at least 12 months after initial release, with published retirement dates that Google will not move earlier.
- **Shorter availability models.** Remain active until a replacement model is released and a retirement date is announced, providing at least 45 days to migrate once scheduled.

Check the lifecycle table for the exact model variant and any recommended replacements. Gemini 2.5 Pro, Flash and Flash-Lite retired on October 20, 2026. Treat those versions as historical examples. For a current retirement, update application configuration to the recommended replacement, run regression tests across critical features and prompts, and deploy through the standard release pipeline.

### Structured agent evaluation before and after deployment

Evaluating an agent requires checking both final answers and intermediate tool calls across multi-turn conversations. Gemini Enterprise Agent Platform's Gen AI evaluation service organizes evaluation into four phases:

1. **Design.** Define eval cases specifying agent tasks, conversation context, and optional user simulation plans.
2. **Execution.** Run inferences against the agent to generate real-world or simulated conversation traces.
3. **Scoring.** Compute metrics using automated raters. Reference-based metrics (such as Exact Match) compare outputs against known answers, while reference-free metrics (such as Helpfulness, Task Success, and Safety) grade production or simulated traces directly.
4. **Refinement.** Analyze verdicts and failure patterns, then apply prompt optimization or tool fixes and retest.

Teams use this framework both during local development iteration and for deployed agent assessment against historical traces or synthetic benchmarks. Three features accelerate coverage without manual test authoring: **scenario generation and user simulation** to synthesize multi-turn dialogues, **environment simulation** to inject mocked tool data or simulated HTTP 503 errors and latency spikes, and **multi-turn evaluation** using autoraters to verify instruction adherence across full sessions.

### Online monitors, quality drift, and production KPIs

Passing pre-launch tests does not guarantee lasting quality. In production, agents experience **quality drift**, an observable decrease in performance over time caused by shifting user behavior, new slang, or changes in external data sources.

**Online Monitors** detect drift continuously by running a scheduled evaluation loop, typically every 10 minutes:

- **Query.** Samples live conversation traces from Cloud Trace and Cloud Logging using optional filters such as duration or token usage.
- **Evaluate.** Scores sampled traces asynchronously using the Gemini Enterprise Agent Platform Evaluation Service on metrics such as response quality, safety, and hallucination rates.
- **Report.** Writes verdicts to Cloud Logging and exports numeric scores to Cloud Monitoring dashboards.

To manage evaluation costs on high-volume apps, administrators set a sampling percentage and a maximum samples-per-run cap. Online Monitors rely on OpenTelemetry spans and events (`gen_ai.agent.name`, `gen_ai.conversation.id`, `gen_ai.input.messages`, `gen_ai.output.messages`, `gen_ai.system_instructions`, and `gen_ai.tool.definitions`). Because `OnlineEvaluator` runs using a project-level service account (P4SA) that can attach to agents in the project, creation permissions should be restricted to authorized administrators.

Tracking KPIs alongside online evaluations turns quality into an executive dashboard. Teams combine business KPIs (task success, containment, customer satisfaction) with technical KPIs exposed in Cloud Observability: total sessions, turns per session, input versus output token usage, latency percentiles (p50, p95, p99), error rates, and quota failures.

### Full-stack observability, auditing, and Feature Store

Cloud Observability unifies metrics, distributed traces, and logs across Agent Platform, Agent Gateway, and Model Armor. Within an agent's Observability tab, teams inspect dedicated views for Overview, Evaluation, Models (per-model latency, calls, quota errors), Tools (per-tool latency, call counts, and no-tool frequency), Usage (container CPU, memory, tokens), and raw Logs, plus step-by-step Traces and Topology dependency maps.

| Capability | Primary purpose | Key signals or outputs | Production cadence |
|---|---|---|---|
| Model versions and lifecycle | Plan migrations before endpoint retirement | Release dates, retirement dates, replacement IDs | Minimum 45-day notice for short-term; 12+ months GA |
| Agent evaluation | Test multi-turn tasks, tools, and resilience | Traces, Exact Match, Task Success, Safety verdicts | Local iteration and pre-release / trace assessment |
| Online Monitors | Catch production quality drift automatically | Hallucination, safety, response quality time series | Scheduled loop (typically every 10 minutes) |
| Cloud Observability and auditing | Track health, latency, costs, and security audits | p50/p95/p99 latency, tokens, `is_agentic=true` logs | Inline gateway enforcement; near-real-time logs |
| Feature Store | Serve low-latency vector embeddings for RAG | BigQuery-backed `FeatureOnlineStore` similarity search | Real-time online retrieval for RAG Engine |

For security and compliance, Gemini Enterprise Agent Platform records **dual-attribution logging** in Cloud Logging. When an agent acts on a user's behalf, audit and execution logs capture both the SPIFFE agent identity and the initiating human identity, tagged with `is_agentic=true`. Teams can route logs to tamper-evident, locked Write-Once-Read-Many (WORM) log buckets (retaining entries from 1 to 3,650 days) or export them to Google SecOps, Pub/Sub, or BigQuery for SIEM analysis. Inline controls in Agent Gateway and Model Armor intercept policy violations synchronously in real time, while **Agent Anomaly Detection** evaluates session telemetry asynchronously to surface `AGENT_SESSION_ANOMALY` findings in Security Command Center. During an active incident, policy changes can block new outbound calls. They typically take effect within two minutes, though propagation can take seven minutes or longer. They do not necessarily terminate established streams. For an immediate stop, delete the Agent Runtime deployment or reroute traffic to a known-good revision, and apply a deny rule as well.

One option for low-latency retrieval is **Feature Store**. When provisioned as a `FeatureOnlineStore` with optimized online serving and connected to a BigQuery table via a `FeatureView`, Feature Store acts as a managed vector database for RAG Engine. It runs low-latency vector similarity search (approximate nearest neighbors using `DOT_PRODUCT_DISTANCE`) over large document corpora while supporting VPC Service Controls and CMEK.

## How it works in practice

The e-commerce operations team puts a weekly and automated governance loop in place to stop drift and prepare for the upcoming model upgrade:

```text
1. Continuous Drift Detection (Online Monitors + Cloud Observability)
   * Online Monitor runs every 10 minutes on 10% of live traces (capped per run).
   * Tracks Safety, Hallucination rate, and Task Success KPIs in Cloud Monitoring.
   * Tools view flags rising p95 latency on the order-lookup tool.

2. Retrieval Scaling (RAG Engine + Feature Store)
   * Updated return-policy chunks and embeddings are stored in BigQuery.
   * FeatureOnlineStore serves approximate nearest neighbor search at low latency.

3. Safe Model Version Upgrade (Model Lifecycle + Agent Evaluation)
   * Team updates staging config from retiring model ID to recommended replacement.
   * Agent evaluation replays multi-turn traces and simulates HTTP 503 tool errors.
   * After passing quality, safety, and latency thresholds, traffic shifts to the new revision.

4. Security Audit Trail (Cloud Logging + Security Command Center)
   * Dual-attribution logs (is_agentic=true) feed a locked WORM audit bucket and SIEM.
```

Combining automated online scoring with pre-upgrade trace replay lets the team fix policy drift, verify replacement models, and prove compliance to auditors.

:::predict The weekly quality score is flat, yet complaints from night staff have doubled. Which comparison should the owner request?
Separate results by shift and request type. Check complaint counts against traffic, sample failed interactions and compare the same tasks across shifts. A small overnight workload can disappear in a weekly average.
:::

:::warning Common pitfalls
- **Ignoring model retirement notices until endpoints fail.** Waiting past published retirement dates causes sudden production errors; track replacement model IDs early and test upgrades in staging.
- **Evaluating only final answers instead of full agent traces.** An agent can give a plausible answer after calling the wrong tool or failing silently; inspect multi-turn traces and tool call metrics.
- **Enabling Online Monitors on 100% of traffic without caps.** Unbounded online evaluation inflates evaluation costs; configure sampling percentages, trace filters, and max samples per run.
- **Forgetting OpenTelemetry environment attributes.** Online Monitors and observability dashboards remain empty unless agents export required `gen_ai.*` spans and inference event details.
- **Relying solely on IAM deny propagation during an active breach.** A deny rule can take minutes to propagate. Existing streams may continue until the next authorization check. Delete the runtime or reroute traffic, and apply the deny rule to block new calls.
:::

:::exam-lens Exam focus
- Know that Gemini Enterprise Agent Platform publishes GA model lifecycle timelines and replacement model IDs, requiring teams to test and migrate before retirement dates.
- Understand the four phases of Agent evaluation (Design, Execution, Scoring, Refinement) and capabilities like user simulation, environment simulation (injecting HTTP 503 or latency spikes), and multi-turn autoraters.
- Recognize Online Monitors as the scheduled mechanism that catches quality drift in production by scoring sampled traces and exporting metrics to Cloud Monitoring.
- Connect Cloud Observability to operational KPIs (latency percentiles, token usage, error rates, per-tool metrics) and dual-attribution audit logging (`is_agentic=true`).
- Identify Feature Store as a BigQuery-backed managed online store that serves low-latency vector similarity search for RAG Engine at large scale.
:::

## Summary

- Active version management tracks model retirement dates and validates recommended replacement models against mission-critical tests before cutover.
- Agent evaluation scores multi-turn traces using reference-based and reference-free metrics alongside simulated users and fault-injected tool environments.
- Online Monitors sample live OpenTelemetry traces on a recurring loop to detect quality drift and report KPIs to Cloud Logging and Cloud Monitoring.
- Cloud Observability, dual-attribution logging, locked audit buckets, and Security Command Center anomaly detection provide end-to-end operational and security visibility.
- Feature Store powers low-latency online vector retrieval for RAG Engine over BigQuery-managed embeddings.
