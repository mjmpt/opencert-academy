---
id: dbx-l-4.6
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.6]
lang: en
title: "Creating and querying a Vector Search index"
summary: "AI Search, formerly Vector Search, serves managed indexes over source tables. Creation parameters bind source, keys, embeddings, and sync behaviour. Delta Sync keeps indexes aligned with governed chunk tables. Query parameters express filters, columns, and measured depth at runtime. Indexes are versioned application dependencies, not background structures."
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
:::brief Scenario
Chunked manuals now live in a Unity Catalog Delta table. The team must create a searchable index over those chunks and query it from the chain builder. The first attempt loads every chunk into notebook memory for manual similarity maths, which collapses at corpus scale. The engineer must create a proper AI Search index, formerly Vector Search, and query it with the platform client.
:::

## What you need to know

### An index is a served structure over a source table

Databricks AI Search, formerly known as Vector Search, builds indexes over governed source tables and serves similarity queries from managed endpoints. Creating an index binds a source table, a primary key, the text or vector column to embed, and the embedding model endpoint that computes vectors, depending on index type. The Delta Sync pattern keeps the index synchronised with the source table as rows change, which fits the chunk table from domain two. Manual in notebook similarity maths has no endpoint, no sync, and no scale story. Exam stems describing notebook bound search at growing corpus size point at managed index creation as the correction. Name the serving component by its current name and note the former name once when the exam vocabulary requires it.

### Creation parameters are a contract with change

The create call states endpoint name, source table, index name, primary key, embedding source or vector column, and pipeline behaviour such as triggered synchronisation of updates. Each parameter has consequences. A wrong primary key corrupts update handling. An embedding endpoint that differs from the query side breaks vector space alignment. Columns to synchronise decide which metadata travels into the index for filtering and citations. Review these parameters as a contract before creation, because fixing them later means rebuilding. Stems that describe stale results after source updates often trace to sync behaviour or key choices in this contract, and the fix sits here rather than in query code.

### Querying returns ranked passages with chosen columns

The client query call takes query text or a vector, selects columns to return, sets result depth, and can apply filters or a hybrid query type that combines vector and keyword search. Those parameters are the runtime expression of the retrieval design from domains two and three. Filters enforce entitlement and metadata routing. Column selection decides what evidence and identifiers reach the prompt. Depth is the final depth the re-ranking lesson measured. Notebook code should treat query parameters as configuration owned in one place. Exam options that fetch every column at unlimited depth, or that query without the metadata filters the design promised, fail on budget and governance simultaneously.

### Index lifecycle is part of application operations

Indexes are created, synchronised, queried, rebuilt when embedding or chunking changes, and eventually retired with the application version they served. The chain artefact binds to a named index, so index changes are deployment events, not background edits. Monitoring checks index readiness and sync status alongside endpoint health. Refresh operations from domain four pipeline design include triggering syncs through the controlled path the index type requires. A stem describing answers retrieved from deleted documents is usually describing sync or lifecycle neglect. Treat the index as a versioned dependency of the application, recorded beside the model version it serves.

## How it works in practice

The example creates a Delta Sync index over a chunk table and runs a filtered similarity query. Endpoint, table, and index names are deployment values for the workspace in use.

```python
# AISearchClient is imported from the Databricks Python SDK in the notebook.
client = AISearchClient()
index = client.create_delta_sync_index(
    endpoint_name='manuals-search-endpoint',
    source_table_name='main.rag.manual_chunks',
    index_name='main.rag.manual_chunks_index',
    pipeline_type='TRIGGERED',
    primary_key='chunk_id',
    embedding_source_column='text',
    embedding_model_endpoint_name='manuals-embedding-endpoint',
)
results = index.similarity_search(
    query_text='how do returns work',
    columns=['chunk_id', 'text', 'doc_id'],
    num_results=5,
)
```

The create call deserves line by line review. The endpoint is the managed search serving capacity. The source table is the governed chunk table from domain two. The primary key is the stable chunk identity that makes triggered sync safe on updates and deletions. The embedding source column and endpoint bind vector space, which must match the query side. The query then selects only the columns the prompt and citations need, at the measured depth. Note the historical client naming in imports across Databricks examples. The service is branded AI Search now, formerly Vector Search, and exam stems may use either term. Judge answers by the contract parameters, not by which name the stem prefers.

Index readiness checks belong in application startup and pipeline gates alike. After creation or rebuild, wait for the index to report ready, run labelled smoke queries, and verify returned identifiers belong to the current source snapshot before pointing the chain at it. Skipping readiness lets the first users become the test traffic for a half built index. The same check after embedding changes prevents querying a vector space that no longer matches the query side. Exam stems describing empty or stale results right after deployment often trace to missing readiness verification. Treat ready status plus smoke queries as part of creation, not as optional polish afterwards.

### Comparison

| Creation or query parameter | Decision it encodes | Failure when wrong |
| --- | --- | --- |
| Source table and primary key | Which governed rows sync and how updates map | Stale or duplicated passages after changes |
| Embedding source and endpoint | Vector space for index and queries | Query vectors that cannot match the index |
| Pipeline behaviour | When the index resynchronises | Deleted evidence still retrieved |
| Query columns, filters, depth | Evidence, rights, and budget at runtime | Bloated prompts or rights leakage |

Index creation parameters are a contract. Query parameters are the runtime expression of the retrieval design.

:::predict Chunked manuals are in a Unity Catalog Delta table, but the notebook loads all chunks to compute similarity locally. Stable `chunk_id` values and a text embedding endpoint are available. What should replace that?
Create a Delta Sync index using the governed source table, `chunk_id` as primary key, the text column, and compatible embedding endpoint. Query only needed citation fields at measured depth and verify readiness before binding it to the chain.
:::

```oca-lab
{
  "id": "dbx-genai-4-6-index-lifecycle",
  "type": "branch",
  "title": "Create and verify the manuals index",
  "start": "create",
  "nodes": {
    "create": {
      "prompt": "The governed chunk table has a stable `chunk_id`, text, and document ID. The notebook currently loads all rows for local similarity math. What index design should be tested?",
      "choices": [
        {
          "label": "Create a Delta Sync index on the source table with `chunk_id` as primary key and bind the compatible embedding endpoint.",
          "verdict": "best",
          "outcome": "Index updates can follow governed chunk identities",
          "explain": "The primary key identifies updates and deletions. The source column and embedding endpoint define the vector space used by the index and query path.",
          "next": "ready"
        },
        {
          "label": "Collect every chunk into notebook memory and calculate similarities there.",
          "verdict": "avoid",
          "outcome": "The approach does not scale with the corpus",
          "explain": "The current attempt already collapses at corpus size. A managed searchable index avoids loading every row into one notebook process."
        }
      ]
    },
    "ready": {
      "prompt": "The index creation call returns. What must pass before the chain uses it?",
      "choices": [
        {
          "label": "Point the chain at the index immediately and let the first user report a missing passage.",
          "verdict": "avoid",
          "outcome": "An incomplete index reaches production traffic",
          "explain": "Index lifecycle is a release dependency. Verify sync and retrieval behavior before changing the serving binding."
        },
        {
          "label": "Wait for ready status, run labelled smoke queries, and confirm returned identifiers belong to the current source snapshot.",
          "verdict": "best",
          "outcome": "The chain is bound only to a verified index state",
          "explain": "Creation acceptance does not prove a complete sync. Readiness and smoke queries catch empty, stale, or mismatched results before users become test traffic."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Computing similarity in notebook memory instead of a managed served index.
- Choosing keys or sync behaviour casually and discovering stale retrieval later.
- Binding an embedding endpoint that mismatches the query side vector space.
- Querying without filters, column discipline, or measured result depth.
- Treating index rebuilds as background edits rather than deployment events.
:::

:::exam-lens Exam focus
- Create AI Search indexes over governed source tables with explicit contracts.
- Bind source, key, embedding, and sync parameters deliberately at creation.
- Query with column, filter, depth, and hybrid choices owned as configuration.
- Version indexes with the application and rebuild on embedding or chunk changes.
:::

## Summary

- AI Search, formerly Vector Search, serves managed indexes over source tables.
- Creation parameters bind source, keys, embeddings, and sync behaviour.
- Delta Sync keeps indexes aligned with governed chunk tables.
- Query parameters express filters, columns, and measured depth at runtime.
- Indexes are versioned application dependencies, not background structures.
