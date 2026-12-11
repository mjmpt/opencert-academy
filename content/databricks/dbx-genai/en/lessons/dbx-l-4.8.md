---
id: dbx-l-4.8
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.8]
lang: en
title: "Key concepts and components of Mosaic AI Vector Search"
summary: "['AI Search was formerly Vector Search and shares one component model.', 'Endpoints serve queries while indexes hold vectors and synced columns.', 'Embedding ownership shapes cost, rebuilds, and model change duties.', 'Sync behaviour decides how fresh retrieved evidence stays.', 'Governed source tables remain the content source of truth.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/ai-search
    title: "Databricks AI Search (Databricks docs)"
    checked: 2026-12-10
    expect: ["Databricks AI Search", "Delta Sync Index"]
  - url: https://docs.databricks.com/aws/en/ai-search/create-ai-search
    title: "Create AI Search endpoints and indexes (Databricks docs)"
    checked: 2026-12-10
    expect: ["Create AI Search endpoints and indexes", "Delta Sync Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A design review uses older exam vocabulary and current product names interchangeably, which confuses the team. One slide says Vector Search, the next says AI Search, and nobody can state the components: endpoints, indexes, source tables, embedding models, sync behaviour, and query path. The engineer must explain the component model clearly, including the former name, so later configuration lessons have stable terms.

## What you need to know

### Current name, former name, same component model

Databricks AI Search was formerly known as Databricks Vector Search, and current documentation uses AI Search while older exam material and code examples may still say Vector Search. Learn both terms and map them to one component model, otherwise every document looks like a different product. The components are search endpoints that serve queries, indexes that hold vectors and synced columns over source tables, embedding models that compute vectors, and the governed Unity Catalog tables that own the source data. Holding that four part model steadily is the assessed knowledge in this objective. When a stem uses Vector Search vocabulary, translate silently to AI Search components and answer about endpoints, indexes, embeddings, and sync.

### Endpoints serve capacity and indexes hold evidence

A search endpoint is serving capacity that answers queries at runtime. An index is the structure over a source table that the endpoint searches, holding vectors plus the columns synced for return and filtering. Confusing the two produces design errors such as expecting a new index to add query capacity, or expecting a bigger endpoint to fix stale content. Capacity questions belong to endpoints. Freshness and content shape questions belong to indexes and their source tables. Exam stems plant one side of the confusion in a clause each, such as slow queries after corpus growth that actually need endpoint capacity review, or wrong passages that need source and sync review. Name the component the symptom belongs to.

### Embedding ownership has two main shapes

Indexes obtain vectors either by computing embeddings from a text column with a named embedding model endpoint, or by syncing precomputed vectors stored in the source table. The first shape, represented by Delta Sync with a text source, lets the platform compute and maintain vectors as text changes. The second shape lets teams bring externally computed vectors and manage that computation themselves. The choice affects who owns embedding cost, model changes, and rebuild work. Query side embeddings must match index vector space in both shapes. Stems describing a team that precomputes vectors in its pipeline are describing the self managed shape, and the operational duties follow from that ownership.

### Sync behaviour decides freshness semantics

Delta Sync indexes stay aligned with their source tables as rows are inserted, updated, or deleted, under the pipeline behaviour chosen at creation. That alignment is what makes the chunk table a credible source of truth for retrieval. Direct access patterns place update responsibility on the caller through explicit upsert and delete operations, trading automatic freshness for control. Freshness questions in exams are therefore sync questions. If deleted documents still appear, ask how the index learned about deletions. If updates lag, ask which sync mode and trigger the design chose. Component vocabulary turns vague staleness complaints into checkable configuration facts.

## How it works in practice

The example names the component model as data. Later lessons configure each component, so this shared vocabulary is worth making explicit once.

```python
COMPONENTS = {
    'search_endpoint': 'serving capacity for queries',
    'index': 'vectors and synced columns over a source table',
    'embedding_model': 'computes vectors for chunks and queries',
    'source_table': 'governed Unity Catalog table owning the content',
}
```

Read the scenario slides again with the component model in hand. Vector Search and AI Search name the same family across document generations. Endpoints answer capacity and latency questions. Indexes answer content, key, and column questions. Embedding ownership answers who computes vectors and who must rebuild on model change. Sync behaviour answers freshness. A review that keeps those four nouns separate stops mixing symptoms across layers. The exam objective asks you to explain concepts and components, which in practice means using this vocabulary precisely under time pressure when a stem deliberately blends older and newer terms. Test components in isolation before you test the assembled application. Call the retriever with a fixed query and inspect the passages. Call the model endpoint with a fixed prompt and inspect the raw response. Then run the chain. This order turns a vague complaint about answer quality into a located fault in one layer, and it is the order the exam expects when a stem describes a correct retrieval result followed by a malformed final answer. Configuration drift is the quiet enemy of assembled systems. Endpoint names, index identities, prompt aliases, and embedding bindings are recorded at release time, then edited informally during incidents and forgotten. Schedule drift audits that compare live configuration against the release record and investigate every difference as either an approved change missing paperwork or an incident shortcut needing reversal. Drift audits are cheap when bindings are named in code and configuration, and nearly impossible when they live in notebook state. Treat the release record as the configuration source of truth, and make production edits flow through the same pipeline stages that created the record originally. Component vocabulary pays off during incident triage when time is short. Open the incident channel with the four nouns, endpoint, index, embedding model, and source table, and assign the symptom to exactly one noun before proposing fixes. Latency under load belongs to endpoint capacity conversations. Stale results belong to index sync and source conversations. Garbage rankings after a model change belong to embedding alignment. Teams that blend the nouns debug everything at once and fix nothing confidently. The exam rewards this triage discipline because stems deliberately mix component symptoms. Naming the owning component first is half the correct answer in most Vector Search scenarios.

### Comparison

| Component | Role | Question it answers |
| --- | --- | --- |
| Search endpoint | Serves similarity queries at runtime | Can it answer with required capacity and latency |
| Index | Vectors and synced columns over a source table | What content is searchable and how fresh is it |
| Embedding model | Computes chunk and query vectors | Whose vector space is being searched |
| Source table | Governed content in Unity Catalog | Who owns the evidence and its refresh |

AI Search was formerly Vector Search. Translate old vocabulary into this component model and answer by component.

## Common pitfalls

- Treating Vector Search and AI Search as different products in review discussions.
- Expecting endpoint scaling to fix stale index content, or index rebuilds to fix capacity.
- Forgetting query side embedding must match the index vector space.
- Ignoring sync semantics when diagnosing deleted or updated evidence still appearing.
- Losing sight of the governed source table that owns the content truth.

## Exam focus

- Map former Vector Search vocabulary onto current AI Search components.
- Separate endpoint capacity questions from index content and freshness questions.
- Distinguish platform computed embeddings from self managed precomputed vectors.
- Diagnose staleness and update faults through sync behaviour and keys.

## Summary

- AI Search was formerly Vector Search and shares one component model.
- Endpoints serve queries while indexes hold vectors and synced columns.
- Embedding ownership shapes cost, rebuilds, and model change duties.
- Sync behaviour decides how fresh retrieved evidence stays.
- Governed source tables remain the content source of truth.
