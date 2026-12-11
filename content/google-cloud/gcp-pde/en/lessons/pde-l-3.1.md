---
id: pde-l-3.1
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.1]
lang: en
title: "Selecting storage systems: access patterns decide the store"
summary: "['Access pattern verbs decide the storage family.', 'Relational stores serve transactions, key value stores serve lookups.', 'BigQuery serves scans, Cloud Storage serves files, Filestore serves shared files.', 'Consistency and latency budgets prune the options quickly.', 'The smallest system meeting the budget wins, not the largest available.']"
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Bigtable"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Spanner"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A platform team inherits four workloads and one vague instruction to use the cloud database. A session store serves lookups by user key millions of times a day, an order system needs transactions across accounts, a sensor archive answers analytical scans over years, and an application shares files among workers. The architect must assign each workload a storage system with reasons tied to access pattern, consistency, and query shape, because a single store stretched across all four fails at least two of them expensively.

## What you need to know

### Access pattern is the selection criteria

Storage selection starts with four questions. How is data accessed, by key lookup, relational join, full scan, or file path? What consistency does the application need across reads and writes? What volume and growth must the system absorb? And who queries it, application code with tight latency budgets or analysts with scan economics? A key value session store accessed by user identifier needs low latency point reads and writes at scale, not joins. An analytical archive needs columnar scans over partitions, not per row transactions. A file sharing workload needs POSIX style file semantics for many workers. Exam stems encode these answers in workload descriptions, often in one sentence each. Read for verbs: lookup, transact, scan, and mount. The verb names the store family before any product name is considered.

### Operational stores by shape

Cloud SQL provides relational databases with strong transactional behaviour and familiar SQL, suited to order systems and applications needing relationships and constraints in a managed PostgreSQL or MySQL engine. Spanner provides globally distributed relational data with external consistency across regions, suited to systems that must transact across geographies with strong consistency and high availability. Bigtable provides wide column storage keyed by row key, suited to high throughput lookups and time series at massive scale where scans follow key ranges. Firestore provides a document store with realtime listeners and flexible documents, suited to application data shaped as documents and collaborative client experiences. Memorystore provides in memory caching for sub millisecond reads in front of a primary store. Each fits a shape, and stretching one shape into another role produces the classic exam failures: using a key value store for ad hoc joins, or scanning a transactional database for years of analytics.

### Analytical and file stores

BigQuery is the analytical warehouse: columnar storage, partitioning and clustering, SQL over petabyte tables without index management, and pricing tied to bytes scanned or slot capacity. It is the wrong home for high frequency single row transactional updates from an application, and the right home for reporting over landed data. Cloud Storage is object storage for files and blobs at any size, with storage classes and lifecycle rules, and it is the landing zone for lakes and archives rather than a query engine by itself. Filestore provides managed file storage for workloads that need shared file system semantics, such as parallel workers reading and writing common files. The selection table in this lesson assigns each inherited workload accordingly. Exam options often offer a prestigious distributed database for a simple file job, or a warehouse table for session lookups. Both fail the access pattern test. Match mechanics to verbs.

### Consistency and latency budgets

Consistency needs separate operational systems from analytical ones. An order system must never show spent money twice, so strong transactional consistency earns its cost. A clickstream archive can tolerate eventual consistency behind a freshness promise. Latency budgets do the same work: session lookups measured in milliseconds cannot wait for an analytical scan, while a nightly report cannot justify hot caches. Region placement follows the same logic, because cross region reads add latency that a global store may hide with replication at higher cost. The exam phrasing to watch is must never, must be available during regional failure, and within milliseconds. Each phrase is a budget that eliminates whole families. State the budget, then select the smallest system that meets it. Overengineering availability for a reporting archive wastes budget that the same stem usually complains about elsewhere.

### Decision records for storage choices

Storage selections deserve written decision records because workloads evolve into shapes their first design never anticipated. A session store chosen for key lookups later faces export queries for fraud analysis, and the record stating why Bigtable won clarifies whether to stretch it or export to the warehouse. Records capture the access verbs, budgets, options considered, the choice, and the revisit triggers such as volume thresholds or new query shapes. Teams inheriting platforms read these records during growth planning instead of relitigating settled trade offs or, worse, stretching a store past its ceiling unknowingly. Exam scenarios often present a store failing after requirements changed, testing whether the redesign revisits the pattern rather than tuning the wrong system. The discipline pairs with the earlier trade off lesson: every selection names its ceiling and the metric that announces approach. Storage architecture then evolves by recorded decisions with evidence, while ad hoc migrations driven by the loudest incident become rare.

## How it works in practice

The architect records the assignment per workload with the deciding verb, then provisions the session store as a Bigtable instance while the archive lands in BigQuery. The commands below create the Bigtable instance and table for the session workload.

```bash
gcloud bigtable instances create sessions-prod \
  --project=data-prod-01 \
  --display-name="Session store" \
  --cluster-config=id=sessions-cluster,zone=us-central1-a,nodes=3
gcloud bigtable tables create sessions \
  --instance=sessions-prod \
  --project=data-prod-01 \
  --column-families='attributes'
```

Session lookups now hit a keyed store sized for point reads, the order system stays relational under transactions, and the sensor archive scans partitions in the warehouse without burdening the application database. Each workload received the store its verbs describe, and the expensive global options appear only where the consistency budget demands them. The table below is the artifact the architect hands to reviewers, because it ties every choice to a stated access pattern.

Writing decision records for the four inherited workloads, the architect notes the session store revisit trigger at export query frequency, the order system trigger at cross region transaction demand, and the archive trigger at interactive latency requirements. Six months later fraud analysts request exports, and the record routes them to warehouse landing rather than overloading the session store. The team evaluates the trigger with metrics instead of debate. Storage choices become revisable contracts tied to observed workload growth.

### Comparison

| Workload verb | Store family | Google Cloud examples |
| --- | --- | --- |
| Lookup by key at scale | Wide column key value | Bigtable for sessions and time series |
| Transact across related rows | Relational transactional | Cloud SQL regionally, Spanner globally |
| Scan years of history | Analytical warehouse | BigQuery partitioned tables |
| Share files among workers | Managed file system | Filestore beside compute workers |

When two products both seem plausible, return to the verbs and budgets. The stem usually contains the deciding phrase.

## Common pitfalls

- Picking one database for every workload because the team knows it well.
- Using the warehouse for high frequency transactional single row updates.
- Using a key value store for ad hoc relational joins by analysts.
- Buying global strong consistency for data that tolerates eventual freshness.
- Treating object storage as a query engine without an external table or engine.

## Exam focus

- Select storage from access verbs: lookup, transact, scan, mount.
- Separate transactional, key value, analytical, and file shapes.
- Let consistency and latency budgets eliminate families early.
- Match Cloud SQL, Spanner, Bigtable, Firestore, and BigQuery to workload shape.

## Summary

- Access pattern verbs decide the storage family.
- Relational stores serve transactions, key value stores serve lookups.
- BigQuery serves scans, Cloud Storage serves files, Filestore serves shared files.
- Consistency and latency budgets prune the options quickly.
- The smallest system meeting the budget wins, not the largest available.
