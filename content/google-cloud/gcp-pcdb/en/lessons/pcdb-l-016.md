---
id: pcdb-l-016
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.4
lang: en
title: Choose document and analytical stores for application data
summary: Compare Firestore, BigQuery, and relational systems for application documents, analytics, and AI data workflows.
origin: ai-draft
sources:
- url: https://cloud.google.com/firestore/docs/overview
  title: Firestore overview
  checked: '2026-12-13'
  expect:
  - fully managed, serverless document database
- url: https://cloud.google.com/bigquery/docs/introduction
  title: BigQuery overview
  checked: '2026-12-13'
  expect:
  - BigQuery is a fully managed, AI-ready data platform
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A media company is building a collaborative catalog used by web and mobile applications. Editors update nested metadata, while analysts need to compare engagement across years and a new product team is exploring retrieval over descriptive text. The architecture review must assign each operation to an appropriate database and keep application records, analytical data, and AI retrieval responsibilities clear.
:::

## What you need to know

### Use a document model when records are fetched as documents

Firestore is a managed, serverless document database. Its model organizes data into documents and collections, which can suit application records that are read and written as logical documents. The team should map its common reads and writes to the model before choosing it. For example, a mobile client may request one catalog entry and its embedded display fields together. That is different from a reporting query that joins many years of event data across multiple business entities.

A document structure is not a license to put every field into one giant record. The team must understand document boundaries, relationships, update patterns, query requirements, and security rules. If two users update different parts of a record at the same time, the application needs a clear conflict and consistency design. If reports require many joins, broad aggregations, or relational constraints, a document store may require extra data duplication or processing. Those costs should be made explicit in the design.

Firestore can be relevant to web and mobile applications where serverless operations and document access patterns fit. Validate client behavior, identity, authorization, offline or synchronization expectations, and query support using the product's current documentation. Do not select a service only because its SDK is convenient. The data classification and access model must still work for backend services, administrators, and analytics consumers.

### Put broad analytical queries in an analytical platform

BigQuery is a fully managed data platform for managing and analyzing data. Its serverless architecture supports analytical work without requiring the team to manage database servers. That makes it a candidate for historical engagement analysis, dashboards, and large aggregations. The word serverless does not mean that query use has no cost or governance implications. Teams must define datasets, permissions, retention, workload controls, and cost monitoring.

An analytical platform usually receives data from operational sources through a pipeline, export, or integration. The architecture must state whether data is streamed or batched, how quickly it appears, how failed loads are retried, and how corrections are reflected. A report that is a few minutes behind may be acceptable for product trends but not for a live editor's view of a catalog entry. Preserve one clear system of record for each write path.

Avoid connecting every analyst directly to the production application store. A curated analytical dataset can remove unnecessary fields, standardize event definitions, and support separate retention rules. The pipeline should use a service identity with bounded permissions. Analytics access can then be granted by dataset and role rather than by handing out broad operational database access.

### Treat AI retrieval as a data and application requirement

AI features introduce additional selection questions. A retrieval application may need source documents, metadata, embeddings, vector search, access filters, and a way to remove stale or unauthorized content. The architecture must establish which product stores the source of truth, where embeddings are generated, how they are refreshed, and how access controls carry through to retrieval results. An AI feature does not automatically make a specialized database the right choice for all application records.

Firestore's overview describes integrations for generative AI and vector search. BigQuery's overview describes an AI-ready data platform. These are capabilities to investigate against the specific feature requirements. The design should compare supported query patterns, index operations, data freshness, result filtering, operational maturity, and cost. A team should prove that the retrieval path respects the same document permissions as the source system. If it cannot, the feature should not expose the content.

### Select across the whole organization

Technology choice depends on more than schema. Consider existing engineering skills, service ownership, on-call coverage, deployment boundaries, audit practices, identity, data residency, and procurement constraints. A service that the team cannot safely operate or govern can be a poor organizational fit even when its data model is attractive. Conversely, standardizing on one product can create complexity if it forces unrelated workloads into a mismatched model.

Cost comparisons should use volume and behavior: document reads and writes, event ingestion, analytical scans, index growth, replication, storage retention, and data transfer. Include the engineering effort for transformations and duplicated data. Estimate a normal month and a peak period. Record the assumptions, since a prototype with a small dataset can hide the costs of long retention or repeated full-table analysis.

## How it works in practice

The media company assigns ownership before choosing products. Firestore is evaluated for collaborative catalog documents and application reads. BigQuery is evaluated for historical engagement events and aggregate reporting. The product team separately prototypes retrieval over approved descriptive text, preserving source IDs and authorization metadata so a returned result can be checked against current access rights.

The team writes an operation matrix:

| Operation | Candidate | Decision test |
|---|---|---|
| Fetch one catalog document for a client | Firestore | Do document reads and updates match the application access pattern? |
| Enforce relationships and multi-record business constraints | Relational service | Are transactions, joins, and constraints central to correctness? |
| Aggregate multi-year engagement events | BigQuery | Are broad scans and analytical SQL the primary operations? |
| Retrieve relevant text for an AI feature | Firestore or a documented AI/search capability | Can the design filter by current authorization and refresh stale embeddings? |
| Produce current editor status | Operational source | Is the required freshness incompatible with the analytics pipeline delay? |

Next, the data team defines a pipeline contract. It specifies source fields, event time, processing time, deduplication key, expected lag, error alert, replay approach, and ownership. It tests a correction to an old event and verifies that the analytical result changes as intended. It also checks that deleted or restricted records are removed from downstream datasets and retrieval indexes within the organization's required interval.

Security engineers map each user role to a permitted operation. Client access is constrained to the intended document scope. Backend services use workload identities. Analysts use curated datasets. The AI retrieval layer checks authorization before returning content, not only after generation. Logs capture administrative access and relevant data operations under company policy. Data location and retention controls are reviewed for each service and each copy of the data.

The pilot tests realistic document sizes and update rates, analytical scan volumes, and retrieval behavior. The application team verifies what happens when two editors update the same metadata. Analysts measure the query cost and latency for representative dashboards. The AI team checks recall quality and authorization filtering against a labeled set of approved internal documents. The purpose is to validate the product fit and operational path, not to claim that one database solves every problem.

The final review compares a split design with a single-store proposal. It calculates service usage and pipeline cost for ordinary and peak periods, includes index and retention growth, and estimates support effort. The architecture record names the source of truth, freshness target, owners, identity boundaries, and reassessment conditions. This allows future reviewers to tell whether a new AI feature or analytics request changes the database choice.

:::predict Editors update nested catalog documents several times per minute, while finance requests a seven-year cross-catalog aggregation and the AI team asks for retrieval over descriptions; which workload split best matches the evidence, and what integration boundary remains to be designed?

Use Firestore for application document access if its query and update patterns fit, and BigQuery for broad historical analytical queries. Treat retrieval as a separate application and data-design requirement, not an automatic consequence of choosing either store. Define how approved descriptive data is exported or made available, with identity, freshness, and governance controls.
:::

:::warning Common pitfalls
- **Treating a document store like a relational database.** Validate joins, constraints, and multi-record updates against the actual data model.
- **Treating all document fields as safe to duplicate.** Define consistency, deletion, and access propagation for each copy.
- **Running historical dashboards on the operational client path.** Use an analytical pipeline when the freshness requirement permits it.
- **Assuming serverless means cost-free.** Estimate reads, writes, scans, storage, indexes, and transfer.
- **Adding vector search without authorization checks.** Ensure retrieval filters match current source permissions and deletion state.
- **Giving analysts or AI services broad production access.** Use curated data and workload-specific identities.
:::

:::exam-lens Exam focus
- Match document-oriented application operations to Firestore when the model and access pattern fit.
- Select BigQuery for analytical management and broad query workloads with an explicit ingestion contract.
- Distinguish application source of truth from analytical and AI retrieval copies.
- Evaluate freshness, security, compliance, organizational skills, and cost across the entire solution.
- Verify that AI retrieval preserves source authorization and lifecycle rules.
:::

## Summary

- Firestore supports document-oriented application patterns when reads, writes, and authorization fit.
- BigQuery provides a managed platform for analytical data and broad analysis.
- Operational, analytical, and AI retrieval data may need separate ownership and freshness targets.
- Pipelines must handle lag, retries, corrections, deletion, and identity boundaries.
- Include indexes, scans, retention, transfer, governance, and staff effort in cost and product selection.
