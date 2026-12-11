---
id: dbx-l-6.4
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-6.4]
lang: en
title: "Using inference logging to assess deployed RAG application performance"
summary: "['Inference logging records live requests, evidence, and responses per version.', 'Retrieved identifiers separate freshness faults from generation faults.', 'Sampled scorers over logs produce comparable production quality trends.', 'Missing log fields cap diagnosability during incidents.', 'Change event alignment attributes regressions to releases or refreshes.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
    title: "Set up production monitoring (Databricks docs)"
    checked: 2026-12-10
    expect: ["production monitoring"]
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A deployed RAG assistant passed evaluation, yet users now report stale answers after a corpus refresh. The team has endpoint logs but no clear view into what was retrieved or answered live. The engineer must use inference logging and production traces to assess deployed performance, separating retrieval freshness faults from generation faults with live evidence.

## What you need to know

### Inference logging records what production actually did

Inference logs and production traces capture live requests, responses, retrieved evidence, tool calls, latency, and token usage for the deployed version. That record is the evidence base for post release assessment, replacing reproductions from memory. Querying it by time window, user segment, or question pattern shows whether a complaint class is real, wide, or confined to a segment. The corpus refresh in the scenario becomes checkable: did retrieved passages after the refresh carry new identifiers, or did answers keep citing superseded chunks. Exam stems pointing at live behaviour questions expect log and trace evidence examined before fixes are proposed.

### Separate retrieval freshness from generation behaviour live

Live assessment reads the same stages as development diagnosis. If logs show stale chunk identifiers in retrieved evidence after the refresh, the fault sits in sync or index binding. If logs show fresh evidence with answers still quoting retired wording, the fault sits in generation grounding or prompt handling. If logs show no covering evidence for the complaint questions, source coverage or chunking regressed during refresh. Each pattern names a different owner and fix. Stems plant one pattern in their facts. Matching the live evidence pattern to the stage is the assessed reasoning, and it only works when inference logging actually records retrieval identifiers and responses together.

### Sampled scorers turn logs into quality trends

Production monitoring runs scorers over sampled traces from inference logs, trending correctness, grounding, and safety over time and segments. Trend breaks aligned with releases, corpus refreshes, or prompt alias movements attribute change to the event that caused it. Samples must include complaint shaped questions, not only random traffic, or rare fault classes stay invisible. Privacy discipline from domain five applies to what logs retain and who may query them. Exam options that assess deployed performance by user anecdote alone, when logs exist, miss the systematic evidence path. Sample, score, segment, and align trends with change events.

### Log completeness is a design requirement

Assessment quality is capped by what logging captures. Logs without retrieved identifiers cannot diagnose retrieval. Logs without prompt or model versioning cannot attribute generation change. Logs without latency and token fields cannot assess operational or cost regressions. The design states fields per request, retention that respects privacy, and access limited to operators who need them. Payload logging through inference tables, covered in the gateway lessons, is one governed implementation path for endpoint level records. When a stem asks why a deployed fault cannot be diagnosed, missing log fields are often the answer. Design the record before the incident, not during it.

## How it works in practice

The example summarises live log inspection as grouped counts a team would compute over governed inference records. Identifiers and fields shown are the minimum diagnostic set for the scenario.

```sql
SELECT
  retrieved_chunk_id,
  COUNT(*) AS hits
FROM main.observability.rag_requests
WHERE request_time >= current_timestamp() - INTERVAL 1 DAY
GROUP BY retrieved_chunk_id
ORDER BY hits DESC
LIMIT 20;
```

The query shape is the diagnostic habit: count which chunks production actually retrieved after the refresh, then compare identifiers and dates with the expected current set. Extend the record with answer text, prompt version, and scorer outcomes on samples, and each complaint class resolves to a stage. Stale identifiers indict sync or index binding. Fresh identifiers with wrong answers indict generation. Missing identifiers for complaint questions indict coverage or chunking. None of those conclusions is available from endpoint uptime alone. Inference logging earns its place by making deployed RAG behaviour inspectable per request, which is the promise this objective tests. Monitoring choices should follow the question you need to answer after launch. If the question is whether answers stayed correct, you need sampled quality scoring. If the question is whether the service stayed available and affordable, you need latency, error, and token volume signals joined by endpoint and time. Collecting every signal by default produces dashboards nobody reads, while collecting none leaves the first sign of trouble to user complaints. Match the signal to the decision it will support. Monitoring reviews should start from decisions taken, not graphs admired. For each alert that fired, record whether it led to a rollback, an investigation, a dataset addition, or no action, and why. Signals that never change a decision are candidates for removal or threshold tuning, because they consume attention that real breaks need. Signals that repeatedly fire without owners are staffing findings, not tooling findings. This decision centred review keeps dashboards honest as traffic and features evolve. It also creates the trend history that lets a team defend alert budgets. In short, audit the monitoring system with the same rigour it applies to the monitored service. Log retention planning balances diagnosability against privacy and cost on a schedule. Hot retention for recent incidents, followed by aggregated or masked retention for trend analysis, gives operators detailed evidence when it is fresh and bounded exposure afterwards. The design states windows per field class rather than one blanket period for every payload. Access reviews for log readers belong in the same schedule, since yesterday intern becomes tomorrow unauthorised reader without deprovisioning. Exam stems occasionally fault either missing logs or hoarded logs. The balanced answer designs retention tiers with owners, matching investigative need to exposure at each age of the record.

### Comparison

| Live evidence pattern | Stage indicted | First investigation |
| --- | --- | --- |
| Superseded chunk identifiers retrieved | Index sync or binding | Verify refresh and index identity after corpus change |
| Fresh evidence, retired wording in answers | Generation grounding | Inspect prompt spans and sampled traces |
| No covering evidence for complaints | Sources or chunking | Compare complaint questions with corpus coverage |
| Latency or token trend breaks | Operational or cost layer | Align trend break with release events |

Live logs separate retrieval, generation, and operational faults with per request evidence.

## Common pitfalls

- Diagnosing deployed complaints from memory when inference logs hold the record.
- Logging responses without retrieved identifiers, blinding retrieval diagnosis.
- Averaging production quality across segments so a refresh fault hides in the mean.
- Retaining raw sensitive payloads in logs beyond privacy and masking discipline.
- Blaming generation for stale evidence that sync failures delivered.

## Exam focus

- Assess deployed RAG behaviour from inference logs and production traces.
- Read retrieved identifiers and answers together to locate the faulty stage.
- Score sampled live traces and align trend breaks with change events.
- Design log fields, retention, and access for diagnosability with privacy.

## Summary

- Inference logging records live requests, evidence, and responses per version.
- Retrieved identifiers separate freshness faults from generation faults.
- Sampled scorers over logs produce comparable production quality trends.
- Missing log fields cap diagnosability during incidents.
- Change event alignment attributes regressions to releases or refreshes.
