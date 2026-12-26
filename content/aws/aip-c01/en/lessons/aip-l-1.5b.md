---
id: aip-l-1.5b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.5]
lang: en
title: "Retrieval quality with Amazon Bedrock Knowledge Bases, rerankers and tools"
summary: "Choosing between Retrieve, RetrieveAndGenerate, GenerateQuery and AgenticRetrieveStream, tuning results with reranking and metadata filters, and exposing retrieval as a model tool."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
    title: "Retrieving information from data sources using Amazon Bedrock Knowledge Bases"
    checked: 2026-12-06
    expect: ["RetrieveAndGenerate operation", "deduplicated source chunks"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
    title: "Test your knowledge base with queries and responses"
    checked: 2026-12-06
    expect: ["optional metadata filters", "customer-managed knowledge bases"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
    title: "Improve the relevance of query responses with a reranker model in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["reranker model", "override the default ranking"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank-use.html
    title: "Use a reranker model in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["list of RerankResult objects", "inlineDocumentSource field"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use.html
    title: "Use a tool to complete an Amazon Bedrock model response"
    checked: 2026-12-06
    expect: ["Client-side tool use", "Server-side tool use"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise engineering team runs a support assistant backed by Amazon Bedrock Knowledge Bases over product manuals, release notes, and an internal structured analytics store. Support engineers reported three failure modes during pilot testing. First, multi-part troubleshooting questions miss relevant paragraphs unless the system breaks the question into smaller lookups. Second, when the knowledge base returns a large set of candidate chunks, irrelevant passages crowd the prompt, increasing token cost and latency while still leaving out the exact section needed to answer the question. Third, users sometimes ask about a specific product release, and chunks from older releases leak into the generated answer. The team must decide which knowledge base retrieval API fits each workload, whether to apply a reranker model and metadata filters, and whether to expose retrieval behind a model tool interface rather than a single fixed call.
:::

## What you need to know

### Choosing the knowledge base retrieval operation

Amazon Bedrock Knowledge Bases exposes four primary query operations, and picking the right one depends on how much control your application needs over orchestration, formatting, and structured data translation.

- **`Retrieve`** returns the source chunks or images from your data sources that are most relevant to the query as an array. Because it stops before generation, you can inspect scores, apply custom filtering or prompt formatting, combine chunks from multiple sources, or pass results to your own inference pipeline.
- **`RetrieveAndGenerate`** joins `Retrieve` with the `InvokeModel` operation to run the entire retrieval-augmented generation workflow in one call. It returns a natural language response with citations to specific source chunks. When the data source contains visual elements, the model can incorporate insights from those images and provide source attribution for them. If the knowledge base connects to a structured data store, `RetrieveAndGenerate` also calls `GenerateQuery` under the hood.
- **`GenerateQuery`** converts natural language user queries into queries formatted for a structured data store. Use it directly when you want to inspect, validate, or log the generated query before running it, or when your application enforces custom authorization against the underlying store.
- **`AgenticRetrieveStream`** targets complex, multi-part questions on Amazon Bedrock Managed Knowledge Bases. It uses a foundation model to decompose complex queries into sub-queries, iteratively retrieves relevant information from your knowledge bases, and evaluates whether the retrieved set is sufficient. It returns deduplicated source chunks alongside trace events for observability.

AWS recommends Amazon Bedrock Managed Knowledge Base for optimized retrieval accuracy and a managed experience. Note that testing behavior differs between customer-managed knowledge bases and managed knowledge bases; for example, `AgenticRetrieveStream` is available on managed knowledge bases.

| Operation | Input handling | Output returned | Best fit |
|---|---|---|---|
| `Retrieve` | Single query against knowledge base | Array of relevant chunks or images | Custom prompts, external models, or post-retrieval processing |
| `RetrieveAndGenerate` | Single query; invokes `GenerateQuery` if structured | Generated text with chunk and image citations | Standard end-to-end RAG with minimal application code |
| `GenerateQuery` | Natural language user question | Structured store query | Direct inspection or custom execution on structured data |
| `AgenticRetrieveStream` | Complex query decomposed into sub-queries | Deduplicated source chunks plus trace events | Multi-hop lookups on managed knowledge bases |

### Improving relevance with reranker models

Default vector retrieval ranks candidate chunks using similarity scores from the backing store, which can rank topically close but unhelpful passages above the exact answer. A **reranker model** in Amazon Bedrock is trained to identify relevance signals between a user query and candidate textual documents, then reorder those documents according to their calculated relevance scores.

Reranking addresses both quality and economics in production systems:

- **Higher relevance and accuracy.** Applying a reranker model during `Retrieve` or `RetrieveAndGenerate`, or when testing in the AWS Management Console, overrides the default ranking determined by Amazon Bedrock Knowledge Bases.
- **Lower generation cost and latency.** Because the reranked top results are more accurate, you can pass fewer chunks to the foundation model that generates the final answer, cutting input token volume and response latency.
- **Textual data constraint.** Reranker models in Amazon Bedrock work only on textual data. If your retrieval pipeline relies heavily on raw images for visual grounding, reranking applies only to text documents.

You can use a reranker in two ways: attach a reranker configuration directly inside `Retrieve` or `RetrieveAndGenerate` (or in the console Configurations pane under Reranking), or call the **`Rerank`** API directly through the Agents for Amazon Bedrock runtime endpoint. Calling `Rerank` directly is useful when you merge passages from `Retrieve` with results from an external database or search engine and want a unified relevance ranking before generation.

### Filtering with metadata and validating retrieval in tests

Retrieval quality often fails not because the embedding model misunderstood the question, but because the index includes chunks from the wrong tenant, product version, or document status. When testing a knowledge base in Amazon Bedrock, you can supply **optional metadata filters** to restrict which documents in your data source are eligible for retrieval. Testing with and without metadata filters isolates whether poor answers come from stale or cross-domain documents rather than from weak query phrasing.

When testing a knowledge base before deploying it to an application or attaching it to an agent, evaluate retrieval separately from generation. Run `Retrieve` first to verify that the expected chunks appear at the top of the returned array, then toggle a reranker model and compare the reordered chunks, and finally test `RetrieveAndGenerate` (or `AgenticRetrieveStream` on a managed knowledge base) to confirm citations and trace events align with expected sources. Make sure the Amazon Bedrock Knowledge Bases service role has permission to invoke the selected reranker model; in the console, you can update the service role directly if permissions are missing.

### Exposing retrieval through model tool use

Hardcoding a single `RetrieveAndGenerate` call for every user turn forces a knowledge base lookup even for greetings or follow-up clarifications, and prevents the model from formulating targeted queries. By exposing retrieval as a **tool**, the model decides when a lookup is needed and constructs the search query parameters. In Amazon Bedrock, the model does not execute the tool itself; you supply tool definitions with your message, and either your application or Amazon Bedrock executes the tool and feeds the result back for the final answer.

Amazon Bedrock supports three tool use modes depending on the API and model family:

- **Client-side tool use.** Your application code receives the tool-call request from the model, runs the retrieval call (such as `Retrieve` or `Rerank`), and sends the result back. This works across the Responses, Chat Completions, Converse, and `InvokeModel` APIs and fits most custom RAG workflows.
- **Server-side tool use.** Currently available on the Responses API, Amazon Bedrock invokes a registered AWS Lambda function or AgentCore Gateway on the model's behalf. Choose this when you want centralized, secure tool execution without orchestrating tool calls in client application code.
- **Anthropic Claude tool use.** Uses Anthropic-defined tool types (`computer_*`, `bash_*`, `text_editor_*`, `memory_*`) and the Anthropic Messages API format on `bedrock-runtime` or `bedrock-mantle` for specialized computer use, code execution, file editing, persistent memory, or fine-grained tool streaming.

Tool use also pairs with structured outputs when you need the model to return validated JSON alongside or after tool execution.

## How it works in practice

To decouple candidate retrieval from final context assembly, the support team calls `Retrieve` (or pulls documents from multiple sources) and passes the candidate text chunks into the `Rerank` operation on `bedrock-agent-runtime`. The `Rerank` request requires three fields: `queries` (an array containing one `RerankQuery` object with `type` set to `TEXT` and the query in `textQuery`), `sources` (an array of `RerankSource` objects with `type` set to `INLINE` and each document inside `inlineDocumentSource`), and `rerankingConfiguration` (containing the model ARN and `numberOfResults`). Each `RerankDocument` supports either a `TEXT` string in `textDocument` or a `JSON` object in `jsonDocument`.

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

response = client.rerank(
    queries=[
        {
            "type": "TEXT",
            "textQuery": {"text": "How do I reset gateway timeout settings?"}
        }
    ],
    sources=[
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 notes: gateway timeout defaults to 30 seconds and can be updated in settings."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 overview: added regional failover support for edge nodes."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Appendix: resetting device network interfaces removes cached routes."
                }
            }
        }
    ],
    rerankingConfiguration={
        "type": "BEDROCK_RERANKING_MODEL",
        "bedrockRerankingConfiguration": {
            "modelConfiguration": {
                "modelArn": "arn:aws:bedrock:us-east-1::foundation-model/cohere.rerank-v3-5:0"
            },
            "numberOfResults": 2
        }
    }
)

for result in response["results"]:
    print(f"Index: {result['index']}, Score: {result['relevanceScore']}")
```

The response returns a list of `RerankResult` objects in `results`, each containing `document`, `relevanceScore`, and the zero-based `index` matching the input `sources` array. If results span multiple pages, pass the returned `nextToken` in a subsequent call. By setting `numberOfResults` to `2`, the team discards the third passage before constructing the generation prompt.

:::predict A support query asks for a timeout setting in release 4.2, but the first retrieval results include a generic network appendix and an older release note; what should the team change before generation?
Run `Retrieve` with a release 4.2 metadata filter, inspect the candidate chunks, then rerank the textual results and keep only the most relevant passages. The evidence points to two separate retrieval problems: an irrelevant appendix ranks highly, and a document from a different release is eligible. Filtering addresses eligibility, while reranking changes the order among eligible text. The team should compare the returned chunks before invoking generation so a polished answer does not hide a retrieval defect. If the question has several dependent parts, test `AgenticRetrieveStream` on a managed knowledge base and inspect its sub-query trace. A reranker cannot validate release metadata or replace retrieval testing.
:::

:::warning Common pitfalls
- **Evaluating generation without checking retrieval first.** If `Retrieve` never returns the right chunk, tuning the generation prompt cannot fix hallucinations. Always test `Retrieve` with representative queries and optional metadata filters before testing `RetrieveAndGenerate`.
- **Sending non-textual chunks to a reranker model.** Reranking supports textual data only; passing unsupported binary or image payloads fails or bypasses visual relevance signals.
- **Omitting service role permissions for the reranker model.** Adding a reranker to a knowledge base query requires the knowledge base service role to have invoke permissions on that reranker model ARN.
- **Using `RetrieveAndGenerate` when you need custom orchestration.** Because `RetrieveAndGenerate` couples retrieval and `InvokeModel`, switch to `Retrieve` plus client-side or server-side tool use when you need custom scoring, multi-store merging, or conditional lookups.
- **Assuming `AgenticRetrieveStream` works on customer-managed knowledge bases.** Sub-query decomposition and iterative sufficiency checks with `AgenticRetrieveStream` apply to managed knowledge bases, not all customer-managed configurations.
:::

:::exam-lens Exam focus
- Know the exact boundary between `Retrieve` (returns chunks or images for custom pipelines), `RetrieveAndGenerate` (full RAG with citations and image attribution), `GenerateQuery` (natural language to structured store query), and `AgenticRetrieveStream` (query decomposition and iterative retrieval on managed knowledge bases).
- Understand why reranker models reduce downstream FM cost and latency: higher top-k precision allows passing fewer chunks into the prompt.
- Know the three required `Rerank` request fields (`queries`, `sources`, `rerankingConfiguration`), `TEXT` vs `JSON` `RerankDocument` types, and the returned `RerankResult` fields (`document`, `relevanceScore`, `index`, plus `nextToken` for pagination).
- Distinguish client-side tool use (application executes the tool across Responses, Chat Completions, Converse, and `InvokeModel`) from server-side tool use (Bedrock invokes a Lambda function or AgentCore Gateway on the Responses API).
:::

## Summary

- `Retrieve` decouples retrieval from generation, while `RetrieveAndGenerate` combines `Retrieve`, `GenerateQuery` (for structured stores), and `InvokeModel` with citations.
- `AgenticRetrieveStream` decomposes complex queries into sub-queries on managed knowledge bases and streams deduplicated source chunks with trace events.
- Reranker models reorder textual candidates by relevance score, overriding default knowledge base ranking and reducing prompt size.
- Optional metadata filters narrow eligible source documents during knowledge base testing and runtime queries.
- Model tool use lets the FM trigger retrieval on demand via client-side execution or server-side Lambda and AgentCore Gateway execution.
