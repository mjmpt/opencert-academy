---
id: dbx-l-4.10b
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.10]
lang: en
title: "Measuring Vector Search configuration trade-offs in a working session"
summary: "Configuration debates end with controlled measurement sessions. One variable at a time keeps effects attributable. Quality, latency, and payload are reported together per setting. Workload classes receive separate budgets and percentile figures. Decisions carry metrics and revisit triggers for changing facts."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
    title: "AI Search retrieval quality guide (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Search retrieval quality guide", "metadata filtering"]
  - url: https://docs.databricks.com/aws/en/ai-search/ai-search
    title: "Databricks AI Search (Databricks docs)"
    checked: 2026-12-10
    expect: ["Databricks AI Search", "Delta Sync Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Configuration opinions multiply in review. One engineer wants wider result depth for safety, another wants narrow depth for latency, and a third wants more synced columns for richer prompts. The lead ends debate by scheduling a measurement session. The engineer must run controlled configuration experiments and return numbers for quality, latency, and payload cost per setting.
:::

## What you need to know

### Controlled experiments change one configuration variable

Measurement sessions compare settings under fixed conditions: the same labelled questions, the same index corpus, the same query text, and one changed variable at a time. Depth experiments hold filters and columns constant. Filter experiments hold depth constant. Column experiments measure payload size and prompt usefulness separately. Changing three variables produces a result nobody can attribute, which is the meeting debate reproduced as an experiment. The session plan lists variables, fixed conditions, and the metric each variable is expected to move. Exam stems describing workshop opinions resolved by measurement expect this isolation discipline.

### Quality metrics ride beside latency and payload measures

Each setting produces at least three numbers: retrieval quality on the labelled set, response latency for the query call, and returned payload size or downstream prompt tokens. Wider depth can raise recall while taxing latency and prompt budget. Extra columns can enrich citations while bloating every response. Filters can raise precision and cut latency while risking recall on mislabelled metadata. Decision tables that show all three columns let reviewers trade consciously. Options that report engineered quality alone, with latency discovered by users afterwards, repeat the original debate in production form.

### Workload classes get separate budgets in the results

Interactive questions and batch evaluation queries experience the same configuration differently. Report latency percentiles for the interactive shaped calls and throughput for the batch shaped calls, rather than one blended average that satisfies neither budget. Endpoint capacity settings then map to the class that needs protection, with scheduling for the other. Corpus growth sensitivity belongs in the session record as a recount trigger. Exam scenarios mixing live executives with evaluation jobs expect this separation. A single average latency figure in an option is a clue that workload classes were blended away.

### The session ends in a recorded configuration decision

Deliverables are the chosen depth, filter policy, column set, endpoint capacity posture, and scheduling rule, each tied to the measurement table that justified it. Also record the revisit triggers: corpus doubling, embedding model change, or latency budget change. Configuration without revisit triggers decays silently as facts change. Keep the experiment queries and harness so the decision can be rechecked after the next corpus event. This closes the loop opened in the base configuration lesson. The exam rewards decisions that carry their evidence and expiry conditions, and punishes settings defended by seniority or tutorial defaults.

## How it works in practice

The example runs a query shape repeatedly and records timing beside result counts. A real session wraps the same calls with the labelled set and configuration table described in the text.

```python
import time

def timed_query(index, text, depth):
    start = time.time()
    results = index.similarity_search(query_text=text, num_results=depth)
    elapsed = time.time() - start
    return {'results': len(results), 'seconds': round(elapsed, 3), 'depth': depth}
```

The halted shape matters more than the timing precision. Each run names its depth, returns a result count, and records elapsed seconds beside it. Extend the harness to labelled recall per depth, payload characters per column set, and interactive percentile latency, and the review debate ends with a table all parties can read. Note the discipline in what is fixed: same query text, same index, same filters unless filters are the variable. In the exam, the engineer who proposes this session, with variables isolated and workload classes separated, is answering the objective. Opinions about depth are cheap. Measurements with revisit triggers are configuration.

Measurement sessions also need a control run that should never be skipped: the current production configuration measured on the same harness. Without that baseline, experimental settings win against a remembered status quo rather than against measured reality. Baseline latency percentiles and payload sizes often surprise teams whose mental model comes from launch day. Record the control with identical queries and windows, then compare challengers against it. Exam options sometimes propose experiments with boutique settings and no baseline. Correct measurement design anchors every claim to the incumbent numbers, so improvements are proven deltas instead of opinions about numbers. Record the harness version and the frozen query set identifiers in the session log, because a later rerun with edited questions silently breaks comparability. Freeze the labelled questions for the whole session, or every setting wins on a different test and the meeting reconvenes with the same disagreement it started with, now wearing charts as decoration.

### Comparison

| Experiment variable | Held fixed | Numbers recorded |
| --- | --- | --- |
| Result depth | Query set, filters, columns | Recall, latency, prompt tokens |
| Metadata filters | Depth and columns | Precision, recall risk, latency change |
| Synced and returned columns | Depth and filters | Payload size and citation usefulness |
| Workload class | Configuration under test | Interactive percentiles and batch throughput |

One variable at a time, quality beside latency and payload, workload classes reported separately.

During a comparison, the first configuration serves 100 queries in sequence. The second serves the same queries from ten concurrent clients. The change in response time cannot be attributed to index configuration alone. Repeat each run with the same concurrency, filters, top result count and source snapshot. Report the first requests separately from steady traffic. Next, introduce one known change to a product description and time how long it takes to become searchable. Keep this freshness measurement separate from query latency so the operator can tell whether increasing serving capacity would address the observed delay.

:::predict Three engineers want greater result depth, more synced columns, or hourly updates, but no one measured a shared query set. What should the Vector Search session compare?
Measure retrieval quality, freshness, latency, and cost for fixed queries while changing one setting at a time. Record endpoint capacity, depth, filters, and sync behavior to show the trade-offs.
:::

:::warning Common pitfalls
- Debating configuration from opinions with no controlled measurement session.
- Changing depth, filters, and columns together so effects cannot be attributed.
- Reporting quality alone and discovering latency or payload cost in production.
- Blending interactive and batch traffic into one meaningless average latency.
- Ending the session without revisit triggers for corpus or model changes.
:::

:::exam-lens Exam focus
- Isolate one configuration variable per experiment under fixed conditions.
- Record retrieval quality, latency, and payload cost for every setting.
- Report interactive and batch workload classes separately.
- Close with a recorded decision and explicit revisit triggers.
:::

## Summary

- Configuration debates end with controlled measurement sessions.
- One variable at a time keeps effects attributable.
- Quality, latency, and payload are reported together per setting.
- Workload classes receive separate budgets and percentile figures.
- Decisions carry metrics and revisit triggers for changing facts.
