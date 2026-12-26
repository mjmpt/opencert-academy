---
id: aip-l-2.3b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.3]
lang: en
title: "Connecting enterprise data sources and CloudFormation deployment"
summary: "Grounding Amazon Bedrock Knowledge Bases on unstructured documents, structured SQL stores, and Amazon Kendra GenAI indexes, and deploying resources with AWS CloudFormation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-data.html
    title: "Turning data into a knowledge base"
    checked: 2026-12-06
    expect: ["Amazon Redshift query engine", "Amazon S3 Vectors"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
    title: "Build a knowledge base by connecting to a structured data store"
    checked: 2026-12-06
    expect: ["GenerateQuery API operation", "structured data store"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
    title: "Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index"
    checked: 2026-12-06
    expect: ["Amazon Kendra GenAI index", "Amazon Bedrock Managed Knowledge Base"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
    title: "Create Amazon Bedrock resources with AWS CloudFormation"
    checked: 2026-12-06
    expect: ["CloudFormation namespaces", "multiple AWS accounts and Regions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail analytics group is rolling out an enterprise assistant that must answer policy questions from PDFs and architecture diagrams in SharePoint and Amazon S3, summarize quarterly revenue tables stored in Amazon Redshift and AWS Glue Data Catalog, and reuse an existing corporate corpus already indexed in Amazon Kendra. Leadership also requires every Knowledge Base and Bedrock project to deploy consistently across development, staging, and production accounts without manual console edits. You must design the data connection architecture and automate deployment with AWS CloudFormation.
:::

## What you need to know

### Unstructured data sources, multimodal ingestion, and vector stores

Amazon Bedrock Knowledge Bases connects to unstructured data (text, markdown, HTML, PDFs, and multimodal files containing tables, charts, and diagrams) across seven supported source types: **Amazon S3**, **Confluence**, **Custom**, **Google Drive**, **Microsoft OneDrive**, **Microsoft SharePoint**, and **Web Crawler**.

During **ingestion**, Bedrock parses each file, splits content into token-defined chunks, converts text and visual elements into vector embeddings (using multimodal embedding models such as Amazon Titan Multimodal Embeddings G1 or Cohere Embed v3 when indexing images alongside text), and writes those vectors to a vector store. Supported vector stores include:

- **OpenSearch Serverless** and **Amazon OpenSearch Service Managed Clusters**
- **Amazon Neptune** and **Amazon Aurora (RDS)**
- **Pinecone**, **Redis Enterprise Cloud**, and **MongoDB Atlas**
- **Amazon S3 Vectors**

When documents change, sync the data source to ingest additions, modifications, and deletions, or use direct ingestion and deletion on supported sources to apply updates without running full syncs. (Lesson `aip-l-1.4` and lesson `aip-l-1.4b` examine vector store trade-offs, metadata filtering, and incremental sync mechanics in detail.)

### Structured data stores and natural-language-to-SQL

Tabular data with a predefined schema does not need to be chunked or converted into vector embeddings. Instead, Amazon Bedrock Knowledge Bases connects directly to **Amazon Redshift** or **AWS Glue Data Catalog (AWS Lake Formation)** through the **Amazon Redshift query engine**.

At query time, Bedrock analyzes query patterns, query history, and schema metadata to translate a natural-language question into an SQL query, retrieves relevant rows, and generates a grounded answer. Before querying, you must configure the query engine, set up required permissions, and sync the **structured data store** with your knowledge base.

Bedrock exposes three runtime operations for structured data stores:

- **`Retrieve`.** Converts the natural-language prompt into SQL under the hood and returns the retrieved table excerpt.
- **`RetrieveAndGenerate`.** Converts the prompt to SQL, retrieves matching records, and generates a natural-language response.
- **`GenerateQuery` API operation.** Translates natural language into SQL independently without executing retrieval, letting your workflow inspect, audit, or run the generated SQL inside downstream systems.

Query precision improves noticeably when user prompts name specific columns and sorting intent (for example, naming `"Total Purchased Amount To Date"` and specifying `"highest"` rather than phrasing a vague request).

### Amazon Kendra GenAI index integration

Organizations that already operate an **Amazon Kendra GenAI index** can attach it directly as a knowledge base source in Amazon Bedrock. This allows multiple Bedrock applications to share existing indexed corporate content without rebuilding indexes or re-ingesting documents, pairing Kendra's high-accuracy retrieval with Bedrock's generative orchestration and tooling. However, for new deployments where you want optimized retrieval accuracy and a fully managed experience, AWS explicitly recommends **Amazon Bedrock Managed Knowledge Base** instead.

### Repeatable deployment with AWS CloudFormation

To avoid configuration drift across environments, model your generative AI stack in declarative AWS CloudFormation templates and provision identical resources across **multiple AWS accounts and Regions**. Amazon Bedrock organizes resource types under two **CloudFormation namespaces**:

- **`AWS::Bedrock`.** Control-plane resources including Amazon Bedrock agents, knowledge bases, flows, guardrails, and prompts.
- **`AWS::BedrockMantle`.** Projects running on the `bedrock-mantle` inference endpoint.

Using CloudFormation templates enables repeatable rollouts alongside other AWS infrastructure such as API Gateway resources and data stores.

## How it works in practice

For the retail assistant's structured analytics store, the engineering team builds a thin Python `boto3` dispatcher on `bedrock-agent-runtime` that chooses between returning a direct answer (`retrieve_and_generate`), fetching raw table excerpts (`retrieve`), or generating standalone SQL (`generate_query`) for downstream governance review:

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")


def dispatch_structured_query(mode: str, payload: dict) -> dict:
    operations = {
        "sql_only": client.generate_query,
        "retrieve_only": client.retrieve,
        "answer": client.retrieve_and_generate,
    }
    if mode not in operations:
        raise ValueError(f"Unsupported mode: {mode}")
    return operations[mode](**payload)


if __name__ == "__main__":
    print("Dispatcher initialized for:", client.meta.endpoint_url)
```

For the retail enterprise scenario, the team implements a three-part data and deployment plan:

1. **Unstructured manuals and diagrams:** Connect SharePoint and Amazon S3 sources to a Knowledge Base backed by Amazon S3 Vectors or OpenSearch Serverless, using a multimodal embedding model so diagrams and text are both searchable, and run incremental or direct ingestion on updates.
2. **Quarterly revenue tables:** Connect Amazon Redshift and AWS Glue Data Catalog (governed via AWS Lake Formation) as a structured data store through the Amazon Redshift query engine; use `GenerateQuery` where analysts want to review generated SQL before execution and `RetrieveAndGenerate` for conversational summaries.
3. **Existing corporate corpus and deployment:** Connect the existing Amazon Kendra GenAI index for immediate reuse (while targeting Amazon Bedrock Managed Knowledge Base for new corpora), and codify all Bedrock resources under `AWS::Bedrock` and `AWS::BedrockMantle` CloudFormation templates for repeatable multi-account rollouts.

### Enterprise data source options compared

| Data category | Supported sources | Processing mechanism | Primary runtime APIs |
|---|---|---|---|
| Unstructured and multimodal data | S3, SharePoint, OneDrive, Google Drive, Confluence, Web Crawler, Custom | Parse, chunk, embed into vector store (such as OpenSearch Serverless or Amazon S3 Vectors) | `Retrieve`, `RetrieveAndGenerate` |
| Structured tabular data | Amazon Redshift, AWS Glue Data Catalog (AWS Lake Formation) | Schema metadata and query history translated to SQL via Amazon Redshift query engine | `Retrieve`, `RetrieveAndGenerate`, `GenerateQuery` |
| Existing Kendra corpus | Amazon Kendra GenAI index | Reuses existing Kendra index without re-ingesting documents | `Retrieve`, `RetrieveAndGenerate` |

:::predict An HR team asks questions over policy files in S3, while finance asks for totals from governed tables already cataloged for SQL access. Should both datasets be copied into a vector store?
No. Use a Knowledge Base retrieval path suited to the unstructured policy documents, and use the structured data integration for finance queries that translate natural language into SQL through the Redshift query engine. Confirm that each source is authorized and that the answer path matches the data shape. Reusing an existing Kendra GenAI index is also an option when that index already serves the required application.
:::

:::warning Common pitfalls
- **Converting structured Redshift tables into vector chunks.** Structured stores query tables directly through the Amazon Redshift query engine without vector embeddings; vectorizing tabular rows loses relational filtering and aggregation precision.
- **Choosing `RetrieveAndGenerate` when workflows need the SQL statement itself.** Use the independent `GenerateQuery` API operation when downstream processes must inspect, log, or execute the SQL outside Bedrock.
- **Building a new Kendra GenAI index solely for a new Bedrock app.** Reusing an existing Kendra GenAI index avoids re-ingestion, but AWS recommends Amazon Bedrock Managed Knowledge Base for new greenfield builds.
- **Confusing `AWS::Bedrock` and `AWS::BedrockMantle` CloudFormation namespaces.** Control-plane agents, knowledge bases, flows, guardrails, and prompts live under `AWS::Bedrock`, whereas `bedrock-mantle` projects live under `AWS::BedrockMantle`.
- **Running full syncs after minor S3 updates when direct ingestion is available.** Use direct ingestion and deletion on supported data sources to avoid slow full-corpus re-indexing.
:::

:::exam-lens Exam focus
- Know the seven unstructured data sources and eight vector store options (including Amazon S3 Vectors, OpenSearch Serverless, Aurora RDS, and Neptune), plus multimodal embedding support.
- Know structured data store integration: Amazon Redshift and AWS Glue Data Catalog (AWS Lake Formation) via the Amazon Redshift query engine, no vector embeddings required, and the role of `GenerateQuery` vs `Retrieve` and `RetrieveAndGenerate`.
- Know when to reuse an Amazon Kendra GenAI index versus adopting Amazon Bedrock Managed Knowledge Base.
- Know the two CloudFormation namespaces (`AWS::Bedrock` for control-plane resources and `AWS::BedrockMantle` for `bedrock-mantle` projects) for repeatable multi-account and multi-Region deployment.
:::

## Summary

- Amazon Bedrock Knowledge Bases ingests unstructured and multimodal documents from sources such as Amazon S3, SharePoint, Confluence, and Web Crawler into vector stores including OpenSearch Serverless and Amazon S3 Vectors.
- Structured data stores (Amazon Redshift and AWS Glue Data Catalog) translate natural-language queries into SQL through the Amazon Redshift query engine without creating vector embeddings.
- The `GenerateQuery` API generates standalone SQL queries independently of retrieval, while `Retrieve` and `RetrieveAndGenerate` execute retrieval or end-to-end answers.
- Existing Amazon Kendra GenAI indexes can power Bedrock applications without re-ingestion, though Amazon Bedrock Managed Knowledge Base is recommended for new builds.
- AWS CloudFormation templates using `AWS::Bedrock` and `AWS::BedrockMantle` standardize Bedrock deployments across accounts and Regions.
