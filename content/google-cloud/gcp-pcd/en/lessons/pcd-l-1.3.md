---
id: pcd-l-1.3
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.3]
lang: en
title: "Choose data stores and design access paths"
summary: "Match transactional, document, analytical, and object storage to application data and consistency needs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-12-19
    expect: ["cloud-based data warehouse"]
  - url: https://cloud.google.com/spanner/docs/transactions
    title: "Transactions overview (Spanner, Google Cloud)"
    checked: 2026-12-19
    expect: ["all operations in a transaction are atomic", "external consistency"]
  - url: https://cloud.google.com/firestore/native/docs/understand-reads-writes-scale
    title: "Understand reads and writes at scale (Firestore, Google Cloud)"
    checked: 2026-12-19
    expect: ["strong consistency", "latest version of the data"]
  - url: https://cloud.google.com/storage/docs/access-control/signed-urls
    title: "Signed URLs (Cloud Storage, Google Cloud)"
    checked: 2026-12-19
    expect: ["time-limited access", "Anyone in possession of the signed URL"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics company is splitting a monolithic delivery application into managed services. The order service needs atomic updates to an order and its payment status. Dispatchers need low-latency access to flexible shipment documents. Analysts need to run wide aggregations over years of scans, and customers need temporary access to proof-of-delivery images. One database cannot serve all four access patterns efficiently.
:::

## What you need to know

### Describe the data access pattern before selecting storage

List the operations that the application performs: point reads, updates to related records, lookups by multiple fields, large scans, streaming ingestion, or delivery of binary objects. Record the expected volume, response time, write rate, retention, consistency, geographic distribution, and query pattern. A database choice based only on whether the data “looks relational” misses the operational behavior that determines whether the design works.

Cloud SQL provides managed relational database engines for applications that need familiar SQL and relational features. AlloyDB is a managed PostgreSQL-compatible service designed for demanding PostgreSQL workloads. Spanner is a horizontally scalable relational database with transactions and strong consistency across a distributed service. Firestore is a document database for applications that need document-oriented storage and queries. Bigtable is a wide-column database suited to large key-based workloads. BigQuery is a data warehouse for analytics. Cloud Storage stores objects such as images, exports, and media files. These services solve different patterns and should not be treated as interchangeable tables.

Relational modeling is useful when entities have defined relationships and transactions must preserve invariants across records. Document models can keep data shaped for an application's document reads, but duplicated fields may need coordinated updates. Wide-column designs require access patterns to guide row keys and column families. Analytical warehouses favor scans and aggregation rather than serving every low-latency transactional request. Object storage holds bytes and metadata, not relational joins.

### Plan schema and consistency around user-visible behavior

Schema is an application contract. Define identifiers, ownership, required fields, update patterns, and the query paths before choosing indexes or denormalizing records. In a document database, embedding a bounded child collection can make common reads simpler. Embedding an unbounded activity history can make the record difficult to maintain. A separate collection may make independent writes and retention easier.

Strong consistency means a read reflects committed writes according to the service's documented semantics. Eventual consistency allows a read replica or derived view to lag behind a write. Neither is automatically better. A shipment status page may tolerate a short delay in an analytics summary. An order confirmation may not tolerate showing a payment as unpaid immediately after a successful charge. Identify which user action depends on seeing a recent write.

Replication improves availability or read locality, but has implications for consistency, latency, conflict handling, and cost. A multi-region topology can continue serving some operations through a regional failure, but only when the chosen database's replication and failover model supports that behavior. If an application maintains a separate copy in a cache, search index, and warehouse, define which system is authoritative and how changes propagate. Pub/Sub or a managed change stream can distribute updates, but consumers must handle retries and duplicates.

### Separate transaction serving from analytical processing

Transactional services usually need selective reads and writes with predictable response time. Large analytical queries can scan much more data and consume substantial compute. BigQuery separates storage and compute and is designed for analytics. Write application events or curated tables for analysis, and keep operational queries on the service database when they match its access pattern. Avoid sending every customer-facing request to a warehouse merely because the data is already there.

Analytics pipelines also need a data contract. Choose event fields that let downstream consumers interpret the record, add schema versions where evolution is expected, and preserve event time separately from processing time when late arrival matters. Retention and deletion rules should apply to derived copies, not just the source database. When data feeds AI or ML work, confirm that permitted fields and retention match the organization's data policy.

### Grant temporary object access deliberately

Cloud Storage signed URLs provide time-limited permission for a specific object operation. A user who possesses the URL can use it while it remains active, even without an account. Treat the URL like a bearer capability: do not log it, expose it in public pages, or issue a longer lifetime than the workflow requires. The account that signs the URL must have sufficient permission for the operation. For durable access management, use IAM or another appropriate bucket access design instead of distributing long-lived URLs.

| Data need | Candidate service | Key design issue |
|---|---|---|
| Relational transactions and familiar database engine | Cloud SQL or AlloyDB | Engine compatibility, connection management, and scale needs |
| Distributed relational transactions and strong consistency | Spanner | Schema, keys, transaction behavior, and geographic configuration |
| Application documents and flexible document reads | Firestore | Document boundaries, indexes, query pattern, and update semantics |
| Large key-based wide-column workload | Bigtable | Row key design, access distribution, and retention |
| Large analytical scans and aggregation | BigQuery | Partitioning, data location, ingestion, and query cost controls |
| Images, exports, and binary objects | Cloud Storage | Object lifecycle, access policy, and signed URL lifetime |

## How it works in practice

Keep orders in the transactional database selected for the service's SQL and availability needs. Store each proof-of-delivery image as a Cloud Storage object and keep its object identifier and access policy reference with the delivery record. Do not copy image bytes into a relational row. Issue a short-lived signed URL only after the application has checked that the customer is entitled to the delivery.

Publish a shipment event after the source write is committed. A consumer can update the dispatcher view and another can stream the event into an analytical pipeline. Include a stable event identifier so consumers can detect repeated delivery. Record the event schema version. If the analytical view is delayed, label its freshness or show a timestamp instead of implying it reflects the newest transactional write.

For a document data model, keep the fields required by a shipment detail read together when their lifecycle and size are bounded. Put high-volume scan history in a structure designed for append and time-based queries. Test the actual query paths with realistic data volume. A schema that makes one screen fast may make updates, retention, or another query path expensive.

A review checklist helps keep each store within its role:

```text
Order confirmation: transactional store, current committed status
Dispatcher view: document or key-based serving store, operational lookup pattern
Yearly delivery trends: BigQuery, aggregation and analytical scan
Proof-of-delivery image: Cloud Storage object, time-limited customer access
```

Before launch, test the failure path too. If the event consumer is unavailable, the order write should not silently disappear. If a signed URL expires, the application should issue a new one only after checking authorization again. If a derived analytics view is behind, users should know its data time.


```oca-lab
{
  "id": "gpcd-13-store-boundary",
  "type": "branch",
  "title": "Choose the data path from the failure evidence",
  "prompt": "Choose storage and access boundaries from the observed workload.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A checkout service writes order and stock records. The weekly report scans two years of history and slows checkout during the batch window.",
      "choices": [
        {
          "label": "Move reporting scans to an analytical path with a defined freshness and reconciliation check.",
          "next": "decision",
          "verdict": "best",
          "outcome": "Reports have an explicit freshness target.",
          "explain": "The report workload is causing contention on the operational path. Separate analytical consumption while retaining the transactional store for checkout invariants."
        },
        {
          "label": "Increase the operational database size and keep the weekly report query unchanged.",
          "verdict": "avoid",
          "outcome": "Reporting scans still compete with transactions.",
          "explain": "Capacity may postpone impact but does not address the competing access pattern. Measure the report query and separate its analytical workload."
        }
      ]
    },
    "decision": {
      "prompt": "The team proposes a document store because product records have optional fields. Inventory reservation must remain atomic across two locations.",
      "choices": [
        {
          "label": "Put each location in an independent document and update them sequentially.",
          "verdict": "avoid",
          "outcome": "The second write can fail after the first succeeds.",
          "explain": "Sequential writes can leave inventory inconsistent after a partial failure. Optional fields do not remove the atomicity requirement."
        },
        {
          "label": "Keep the invariant in a store and transaction scope that supports the required multi-record atomic operation.",
          "verdict": "best",
          "outcome": "Both changes can succeed or fail together.",
          "explain": "Choose the database from the invariant and supported transaction boundary, not from field flexibility alone."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with Google."
}
```

:::warning Common pitfalls
- Selecting a database before listing the real reads and writes. Map query shape, volume, latency, and consistency first.
- Using BigQuery for every online request because it contains the records. Keep transactional serving and analytics workloads distinct.
- Assuming a replicated database means every copy is immediately current. Verify the documented consistency and failover model.
- Treating a signed URL as private because it is hard to guess. Anyone who obtains it can use it until its access expires or is invalidated.
- Storing unbounded child records in one application document. Model high-volume history for its own access and retention needs.
- Updating a source database without planning derived stores. Define event delivery, duplicate handling, schema evolution, and deletion propagation.
:::

:::exam-lens Exam focus
- Select storage by access pattern, data shape, volume, performance, and consistency requirements.
- Distinguish transactional relational services from document, wide-column, analytical, and object storage.
- Match replication and consistency behavior to the user's need to observe recent writes.
- Use BigQuery for analytical workloads and avoid placing every transactional request on it.
- Use signed URLs for controlled temporary object access and protect them as bearer capabilities.
:::

### Evidence review

A storage decision should begin with the operation that must remain correct during a failure. In an order workflow, the application may need to reserve inventory and write an order as one unit. That requirement is different from generating a weekly revenue report. A warehouse is designed for analytical queries, but moving each transactional write there does not make it the right operational system of record. Conversely, keeping every historical event in the transactional database can increase cost and complicate analytical scans. Separate the write path from the reporting path when their access patterns differ, and define how data moves between them. The transfer needs an owner, freshness expectation, and reconciliation method. Compare candidate stores using actual query shapes, record growth, consistency expectations, and recovery objectives. A product name alone does not establish suitability.

:::predict A team sees delayed dashboard totals after moving events to an analytical store. The transactional order record is correct, and a batch load completed later than its normal window. Is the operational database inconsistent, or is the reporting pipeline late?
The evidence points to a late reporting pipeline, not an inconsistent order transaction. Compare source commit time, load completion time, and dashboard freshness before changing the operational store. Preserve the transactional system for order invariants and investigate the load schedule and lag.
:::

## Summary

- One application can use several stores when each has a defined role and update path.
- Schema follows reads, writes, transaction boundaries, and retention needs.
- Replication affects availability, locality, consistency, and failure handling.
- BigQuery is suited to analytics; Cloud Storage holds object data.
- A signed URL grants temporary access to whoever possesses it.
