---
id: dbx-l-4.10
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.10]
lang: en
title: "Configuring Vector Search for embeddings count, update frequency, latency, and cost"
summary: "['Embedding count is arithmetic from chunks and model dimension.', 'Update cadence chooses sync patterns and honest staleness windows.', 'Latency is protected by capacity allocation between workload classes.', 'Cost spans storage, sync, queries, and episodic rebuilds.', 'Configuration records trade offs across all four drivers together.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/create-ai-search
    title: "Create AI Search endpoints and indexes (Databricks docs)"
    checked: 2026-12-10
    expect: ["Create AI Search endpoints and indexes", "Delta Sync Index"]
  - url: https://docs.databricks.com/aws/en/ai-search/ai-search
    title: "Databricks AI Search (Databricks docs)"
    checked: 2026-12-10
    expect: ["Databricks AI Search", "Delta Sync Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

The manuals index serves executives and a batch evaluation job from the same endpoint. Corpus growth doubled embedding volume, documents change hourly, interactive latency budget is tight, and finance questions the bill. The team must configure the search setup by trading off embedding count, update frequency, latency, and cost instead of copying a tutorial configuration unchanged.

## What you need to know

### Embedding count drives storage, sync, and rebuild cost

Every chunk in the index carries a vector whose dimension and count determine storage and sync load. Doubling chunks roughly doubles that load, and changing chunking or embedding models invalidates existing vectors entirely. Configuration therefore starts from honest counts: source rows, expected chunks per document, vector dimension from the chosen embedding model, and columns synced for return. Teams that estimate from today folder sizes underprovision tomorrow corpus. Exam stems plant growth facts, such as doubled documents or a chunking change, to force recounting. State the count arithmetic in the design record, with the rebuild consequence of embedding changes spelled out.

### Update frequency decides sync expectations

Hourly document changes need sync behaviour that keeps the index aligned on that cadence, while a corpus refreshed monthly can tolerate slower patterns. Triggered Delta Sync pipelines align updates with source changes under the creation contract. Frequency also decides whether stale evidence windows are acceptable during business hours and must be communicated to application owners. A design that promises real time answers over a nightly sync pattern is lying with configuration. Match the sync pattern from the split lesson to the freshness requirement in the stem, then state the accepted staleness window in plain words for reviewers.

### Latency is bought with endpoint capacity and query discipline

Interactive queries need endpoint capacity sized for concurrent interactive load, query depths matched to measured need, and filters that narrow search where metadata allows. Batch evaluation traffic sharing the same endpoint must be scheduled or separated so it does not consume the interactive budget. Column selection also matters, because returning wide payloads for every result taxes response handling. Latency configuration is therefore a workload allocation decision, not a single knob. Exam stems contrasting live users with batch jobs on one endpoint expect separation or scheduling reasoning. Name whose latency budget the configuration protects first.

### Cost follows from storage, sync, queries, and rebuilds together

Search cost has standing components for endpoints and indexes, volume components for queries and sync activity, and episodic components for rebuilds after embedding or chunking changes. Finance questions during growth usually trace to one ignored component, often rebuilds after a model swap or oversized synced columns. Configuration review should list each cost driver with its current setting and its growth sensitivity. Query depth and column discipline reduce runtime cost without touching freshness. Embedding count discipline reduces storage cost at the price of chunking work. Trade offs stated this way let approvers choose consciously. Options that promise cost savings by deleting a required index or filter are trading away function, not cost.

## How it works in practice

The example records configuration drivers as a checklist with owners. Endpoint, index, and table names belong in the deployment record beside these drivers.

```python
CONFIG_REVIEW = [
    'count chunks and vector dimension from the embedding model',
    'state sync pattern and accepted staleness window',
    'size endpoint capacity for interactive queries',
    'separate or schedule batch query traffic',
    'list storage, sync, query, and rebuild cost drivers',
]
```

Walk the scenario facts through the checklist. Doubled corpus growth invalidates old count estimates, so embedding volume and sync load must be recounted before capacity claims are made. Hourly changes demand a sync pattern whose freshness window matches business expectations, stated plainly. Interactive latency needs protected endpoint capacity with batch evaluation scheduled around it. Finance gets a driver list where rebuild cost after embedding changes is visible instead of surprising. No single parameter fixes all four pressures, which is exactly the configuration judgement the objective tests. Present drivers, settings, and trade offs together and the review becomes a decision instead of a surprise invoice. Test components in isolation before you test the assembled application. Call the retriever with a fixed query and inspect the passages. Call the model endpoint with a fixed prompt and inspect the raw response. Then run the chain. This order turns a vague complaint about answer quality into a located fault in one layer, and it is the order the exam expects when a stem describes a correct retrieval result followed by a malformed final answer. Deployment reviews should rehearse the boring operations before the exciting launch. Test rollback of the model version, the prompt alias, and the index binding separately, and then test rolling back the coherent set together. Confirm that logs from the previous version remain queryable after rollback, because incident analysis needs both sides of the boundary. Verify that permissions still deny restricted users on the rolled back path, since emergency access grants made during launch have a habit of becoming permanent. A team that has rehearsed these motions restores service in minutes. A team rehearsing them for the first time during an executive visible incident will learn them at full price. A configuration record should expire loudly rather than silently. Write revisit triggers into the record, such as corpus growth beyond a stated chunk count, a new embedding model, a latency budget change, or a monthly cost variance beyond an agreed band. When a trigger fires, the configuration review reruns with fresh counts instead of debating stale tutorial settings. This expiry habit prevents the common pattern where a sensible launch configuration becomes an expensive accident after two quarters of growth. The exam plants growth and change facts in configuration stems to test exactly this. State the triggers at decision time, and future engineers inherit a review schedule instead of a mystery.

### Comparison

| Driver | Configuration lever | Trade off incurred |
| --- | --- | --- |
| Embedding count and dimension | Chunking discipline and embedding choice | Rebuild cost when either changes |
| Update frequency | Sync pattern and accepted staleness window | Freshness against sync and serving cost |
| Interactive latency | Endpoint capacity, depth, and filters | Standing capacity cost for peak responsiveness |
| Total cost | Columns synced, depths, schedules, rebuilds | Savings that must not delete required function |

Four drivers interact. Configuration states all four with their trade offs, never one knob in isolation.

## Common pitfalls

- Sizing from current folder counts while the corpus is doubling underneath the design.
- Promising fresh answers over a sync pattern whose window is nightly.
- Letting batch evaluation traffic consume the endpoint capacity interactive users need.
- Hiding rebuild cost after embedding changes until finance discovers it.
- Cutting required filters or columns as a false cost saving.

## Exam focus

- Count embeddings from chunk volume and model dimension before sizing.
- Match sync pattern to update cadence and state the staleness window.
- Protect interactive latency with capacity, depth, filters, and scheduling.
- List every cost driver including rebuilds before approving configuration.

## Summary

- Embedding count is arithmetic from chunks and model dimension.
- Update cadence chooses sync patterns and honest staleness windows.
- Latency is protected by capacity allocation between workload classes.
- Cost spans storage, sync, queries, and episodic rebuilds.
- Configuration records trade offs across all four drivers together.
