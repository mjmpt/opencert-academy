---
id: aip-l-4.2b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-4.2]
lang: en
title: "Retrieval and vector search performance: OpenSearch sizing, k-NN tuning, and reranking"
summary: "Tuning Amazon OpenSearch Service k-NN memory and queries alongside Amazon Bedrock Knowledge Bases retrieval and reranking to balance relevance, latency, and cost."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/sizing-domains.html
    title: "Sizing Amazon OpenSearch Service domains"
    checked: 2026-12-06
    expect: ["Calculating storage requirements", "Choosing instance types and testing"]
  - url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
    title: "k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service"
    checked: 2026-12-06
    expect: ["knn.memory.circuit_breaker.limit statistic", "KNNGraphMemoryUsage metric on each data node"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
    title: "Retrieving information from data sources using Amazon Bedrock Knowledge Bases"
    checked: 2026-12-06
    expect: ["RetrieveAndGenerate operation", "deduplicated source chunks"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
    title: "Improve the relevance of query responses with a reranker model in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["reranker model", "decrease cost and latency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A platform team supports an internal engineering assistant built on Amazon Bedrock Knowledge Bases with an Amazon OpenSearch Service vector store. As the document corpus grew, support tickets reported two opposing failures. First, search queries sometimes missed relevant sections, so the team raised `k` in their vector queries to pull more candidates into the prompt. That increased input token counts, raised foundation model (FM) latency, and still left off-topic passages near the top of the context window. Second, during peak morning traffic, OpenSearch data nodes experienced sharp latency spikes. You are asked to diagnose the retrieval path, adjust OpenSearch domain sizing and k-NN query behavior, and decide whether adding a reranker model improves both answer quality and end-to-end efficiency.
:::

## What you need to know

### Sizing OpenSearch domains for vector workloads

There is no single formula for sizing Amazon OpenSearch Service domains. The AWS sizing guidance starts with an educated initial estimate based on storage requirements, how OpenSearch works, and service behavior, and then treats that estimate as a starting point for the most critical step: testing domains with representative workloads and monitoring their performance. When planning domain capacity, you evaluate storage requirements, choose the number of shards, select instance types, and configure recommended CloudWatch alarms before running load tests.

For vector search workloads, RAM on each data node matters as much as disk capacity because k-NN graph structures reside in memory during queries. OpenSearch Service allocates half of an instance's RAM to the Java heap, capped at a maximum heap size of 32 GiB. By default, the k-NN plugin can use up to 50 percent of the remaining half of RAM for vector graphs. For example, an instance type with 32 GiB of RAM devotes 16 GiB to the Java heap and leaves 16 GiB outside the heap, which accommodates 8 GiB of k-NN graphs (`32 * 0.5 * 0.5`). If graph memory usage exceeds that budget, search performance suffers.

To monitor that boundary, watch the `KNNGraphMemoryUsage` CloudWatch metric on each data node alongside the `knn.memory.circuit_breaker.limit` statistic and available instance RAM. OpenSearch exposes k-NN tuning settings through the `_cluster/settings` API, though on managed OpenSearch Service you cannot modify `knn.memory.circuit_breaker.enabled` or `knn.circuit_breaker.triggered`. You can also migrate k-NN indices created on OpenSearch 2.x or later to UltraWarm or cold storage on domains running version 2.17 or later to reduce hot storage cost for less active vectors. Warm k-NN indices block the clear cache and warmup APIs; on the first query, OpenSearch downloads graph files from Amazon S3 into memory and automatically evicts them when the TTL expires.

### Configuring k-NN indexes and query behavior

In Amazon OpenSearch Service, k-Nearest Neighbor (k-NN) search finds the closest vectors in a vector space using Euclidean distance or cosine similarity. To enable vector search on an index, set `index.knn` to `true` in index settings and define one or more fields with the `knn_vector` data type and a required `dimension` parameter. Each `knn_vector` field supports a list of up to 10,000 floats matching the configured dimension, and you load vectors using the `_bulk` API.

Query structure directly affects both result counts and cluster work. In a `_search` request, the `knn` query clause specifies the target `vector` and `k`, which sets how many nearest neighbors to find, up to a maximum `k` value of 10,000. However, you must also set the top-level `size` option in the search request. If you omit `size`, OpenSearch returns `k` results for each shard and each segment rather than `k` results for the entire query, inflating payload size and downstream processing.

Filtering and batching also change how queries behave under load:

- **Post-filtering can shrink results.** When you combine a `knn` query with a `post_filter` clause, OpenSearch retrieves `k` nearest neighbors first and applies the filter afterward, so the response can return fewer than `k` documents.
- **Bulk search reduces request overhead.** When handling high query volume, the `_msearch` API accepts multiple JSON search requests in a single HTTP call and lets you specify options such as `search_type` (for example `dfs_query_then_fetch`) per sub-request while maintaining performance.

### Choosing Knowledge Bases retrieval operations

Amazon Bedrock Knowledge Bases exposes four API operations for querying enterprise data, each suited to a different level of control and latency budget:

- **`Retrieve`** returns the most relevant source chunks or images from your data as an array. Because it decouples retrieval from `InvokeModel`, you can inspect, filter, transform, or rerank chunks in your application before building the final FM prompt.
- **`RetrieveAndGenerate`** joins `Retrieve` with `InvokeModel` in one managed call to return a natural-language response with citations to specific source chunks. If your data source contains visual elements, the model can incorporate insights from those images and include source attribution.
- **`GenerateQuery`** converts natural-language user questions into queries suited for a structured data store.
- **`AgenticRetrieveStream`** uses an FM to decompose complex queries into sub-queries, iteratively retrieve information from your knowledge bases, evaluate whether the evidence is sufficient, and stream deduplicated source chunks alongside trace events for observability.

For simple single-turn lookups, `RetrieveAndGenerate` minimizes application glue code. When you need custom prompt assembly, strict token budgets, or integration with external tools, calling `Retrieve` directly gives you control over how many chunks reach the generator model. For multi-hop questions where a single vector search misses half the answer, `AgenticRetrieveStream` trades extra orchestration latency and model calls for higher retrieval completeness and built-in trace visibility.

### Balancing retrieved count, context size, and reranking

Sending more retrieved chunks into an FM prompt increases input token consumption and generation latency, yet cutting `k` too aggressively risks omitting the one passage that answers the question. Reranking resolves that tension for textual data. A reranker model in Amazon Bedrock calculates relevance scores between a user query and a list of candidate documents, then reorders the list according to those calculated signals.

By filtering and reordering candidates before generation, a reranker lets you retrieve fewer, more relevant results to place in the generator FM prompt. Feeding a smaller, cleaner set of passages to the generator model decreases both generation cost and generation latency, while improving response pertinence and accuracy. Keep three operational constraints in mind when evaluating a reranker:

- **Textual data only.** Amazon Bedrock reranking supports only textual data, so image chunks must be handled separately.
- **Direct API vs Knowledge Bases integration.** You can invoke the `Rerank` operation directly with a reranker model, user query, and document list, or attach a reranker model inside `Retrieve` or `RetrieveAndGenerate` (or console tests) to override the default Knowledge Bases ranking.
- **Added reranking cost and step.** Reranker models incur their own invocation cost under Amazon Bedrock Pricing and add a scoring step to the retrieval pipeline, so reranking pays off when the reduction in generator tokens and bad answers outweighs the reranker charge.

| Approach | Primary strength | Latency and cost trade-off | Best fit |
|---|---|---|---|
| OpenSearch `knn` with explicit `size` | Caps total returned hits across shards | Avoids per-shard and per-segment bloat | Direct OpenSearch vector queries |
| OpenSearch `_msearch` | Batches multiple k-NN queries in one call | Reduces per-request network overhead | High-volume concurrent search |
| Knowledge Bases `Retrieve` without reranker | Lowest orchestration overhead | Higher generator tokens if `k` stays large | Latency-sensitive simple lookups |
| `Retrieve` or `RetrieveAndGenerate` with reranker | Reorders text chunks by query relevance | Adds reranker cost, cuts generator tokens | Ambiguous queries needing compact context |
| `AgenticRetrieveStream` | Decomposes complex queries iteratively | Multiple FM and retrieval steps | Multi-part questions needing trace events |

## How it works in practice

The engineering team starts by checking `KNNGraphMemoryUsage` on each OpenSearch data node to verify that graph memory stays within the 50 percent non-heap budget (`8 GiB` on `32 GiB` nodes). Next, they audit the OpenSearch search request used by their custom retrieval tier. Previously, developers omitted `size` and passed a `post_filter`, which caused inconsistent result counts across multi-shard indices. Here is the corrected OpenSearch k-NN search payload:

```json
{
  "size": 5,
  "query": {
    "knn": {
      "embedding_vector": {
        "vector": [0.12, -0.04, 0.31, 0.08],
        "k": 20
      }
    }
  },
  "post_filter": {
    "range": {
      "doc_year": {
        "gte": 2024,
        "lte": 2026
      }
    }
  }
}
```

In this configuration, `k` is set to `20` to give the query enough candidate neighbors before `post_filter` narrows results to documents published between 2024 and 2026, while `"size": 5` ensures the cluster returns at most five total hits across all shards and segments rather than `20` per shard.

For their Knowledge Bases pipeline, the team moves from sending 15 raw chunks straight to the generator FM to attaching a reranker model in `Retrieve` (and `RetrieveAndGenerate` for their standard Q&A route). Because the reranker scores textual chunks against the user query and overrides the default ranking, the application passes only the top few high-scoring passages into the generator prompt. On complex analytical queries that span multiple documents, the team routes requests to `AgenticRetrieveStream` so the FM decomposes the question into sub-queries and returns deduplicated chunks with trace events. Finally, they re-run representative load tests against the OpenSearch domain to confirm stable `KNNGraphMemoryUsage` and lower end-to-end response latency.

:::predict An OpenSearch vector search returns far more passages than expected because its request sets `k` but omits top-level `size`; the generator prompt then grows and latency rises. What should the team change first?
Set an explicit top-level `size` to cap total returned hits, then tune `k` against representative queries and inspect whether `post_filter` is reducing the final result count. This separates candidate retrieval from the number of passages sent downstream.
:::

:::warning Common pitfalls
- **Omitting `size` in OpenSearch `knn` queries.** Without `size`, OpenSearch returns `k` results per shard and per segment instead of `k` total results, flooding downstream prompts and wasting network bandwidth.
- **Exceeding the k-NN graph memory budget.** Letting `KNNGraphMemoryUsage` surpass 50 percent of non-heap RAM triggers memory pressure and degrades search latency; monitor it against `knn.memory.circuit_breaker.limit`.
- **Expecting `k` results when `post_filter` is present.** Because `post_filter` runs after nearest-neighbor selection, strict metadata predicates can shrink the returned list below `k`.
- **Sending non-textual chunks to a reranker.** Amazon Bedrock reranker models work only on textual data; multimodal knowledge bases with image chunks cannot rely on reranking for images.
- **Skipping load testing after initial OpenSearch sizing.** Storage estimates are only a baseline; failing to test with representative query concurrency leaves shard and memory bottlenecks hidden until production.
:::

:::exam-lens Exam focus
- Know the OpenSearch Service k-NN memory split: half of instance RAM goes to Java heap (up to 32 GiB), and k-NN uses up to 50 percent of the remaining half by default.
- Remember why both `k` and `size` appear in OpenSearch `knn` queries, how `post_filter` reduces hit counts, and when to use `_msearch` for high-volume queries.
- Distinguish `Retrieve`, `RetrieveAndGenerate`, `GenerateQuery`, and `AgenticRetrieveStream` in Amazon Bedrock Knowledge Bases.
- Understand when adding a Bedrock reranker model reduces overall FM cost and latency despite adding a reranking call, and note the text-only limitation.
:::

## Summary

- Initial OpenSearch domain sizing estimates storage, shards, and instance types, then validates them through representative workload testing and CloudWatch monitoring.
- k-NN search in OpenSearch requires `index.knn` enabled, `knn_vector` fields with `dimension`, explicit `size` alongside `k`, and tracking `KNNGraphMemoryUsage` against `knn.memory.circuit_breaker.limit`.
- Amazon Bedrock Knowledge Bases offers `Retrieve` for custom pipelines, `RetrieveAndGenerate` for managed RAG with citations, `GenerateQuery` for structured stores, and `AgenticRetrieveStream` for iterative decomposition.
- Reranker models in Amazon Bedrock reorder textual chunks by query relevance via `Rerank`, `Retrieve`, or `RetrieveAndGenerate`, letting you pass fewer chunks to the FM to lower generation cost and latency.
