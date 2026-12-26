---
id: pcdb-l-001
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.1
lang: en
title: Describe the workload before choosing database capacity
summary: Classify access patterns, concurrency, and service objectives before estimating database resources.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/introduction
  title: Cloud SQL overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - fully managed relational database service
  - pricing varies with your configuration settings
- url: https://docs.cloud.google.com/bigtable/docs/overview
  title: Bigtable overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - large amounts of single-keyed data with low latency
  - sorted key-value map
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
A regional parcel carrier is replacing a collection of depot databases. Dispatch looks up parcels by tracking number, while finance runs settlement reports. A request for a larger database size does not explain which operations compete for resources or when they run. The team first builds a workload description that can be tested.
:::

## What you need to know

### Workload shape

Start with operations, not a product label. A transactional workload may read and update related records per request. A key-value workload retrieves a value from a known key, often at high volume. An analytical workload scans or aggregates many records. Systems can combine these patterns, but their peaks and resource needs may differ enough to separate them by service, replica, or scheduled window.

Record reads, inserts, updates, deletes, batch loads, and reporting queries over representative periods. Note whether requests arrive evenly or in bursts. Include concurrent clients and query complexity. A million tiny key lookups and a million scans are not equivalent demand. Bigtable is described as a sorted key-value map for large amounts of single-keyed data with low latency. Cloud SQL is a managed relational service for MySQL, PostgreSQL, and SQL Server. These descriptions help screen for fit, but do not prove capacity for an application.

### Service objectives

Capacity decisions should serve a business outcome. Agree on a response-time objective for important operations, tolerated error rate, and volume the system must sustain. Distinguish an average from a tail objective. An average can look healthy while a small fraction of users waits too long. Measure at both application and database boundaries so network and application processing are not mistaken for database execution time.

Record normal operation, the busiest interval, and seasonal events. The carrier has a morning dispatch surge and an end-of-day settlement batch. The overnight average hides both. For each period record request rate, concurrency, query duration, rows or bytes read, and storage growth. Preserve the observation window and data source so another engineer can reproduce the estimate.

### Resource dimensions and data shape

Compute, storage, and network are related but not interchangeable. CPU pressure can indicate expensive queries or excessive concurrent work. Memory pressure can reduce cache effectiveness. Storage capacity concerns retained data and indexes, while storage throughput and latency affect how quickly that data can be served. Network egress and client placement influence latency and cost. Cloud SQL documentation lists storage, CPUs, memory, location, outgoing traffic, and IP addresses among configuration-related pricing factors. A plan that considers only disk size can miss recurring compute and transfer costs.

Managed services reduce some administration tasks, but do not remove workload analysis. Cloud SQL includes managed capabilities such as backups, high availability, connectivity, maintenance, monitoring, and logging. Those features do not imply that every configuration meets a latency target. Bigtable can scale by increasing cluster machines and supports autoscaling based on cluster CPU capacity, but table design and access patterns still affect results.

Estimate current logical data, indexes or auxiliary data, and retained history. Ask how long each category remains online, whether old records are deleted or archived, and whether reporting uses the same dataset as transactions. For sparse or time-series records, populated cells and key distribution matter. For relational data, relationships, indexes, and query joins shape work. An export size is not a reliable substitute for live footprint or working-set size.

Document data residency and user location alongside performance. A database close to its primary application can reduce network distance, while a distributed configuration can support geographic requirements with tradeoffs. Spanner documentation describes configuration choice as balancing availability, read and write latency, cost, and data residency. State those requirements before comparing capacity choices.

## How it works in practice

The carrier instruments its current database for two weeks and samples a seasonal peak from last year’s logs. Engineers group operations by type and label each query family. They identify user journeys and assign a target to each. The figures below are planning inputs, not service guarantees.

| Workload window | Reads per second | Writes per second | Main work | Target |
|---|---:|---:|---|---|
| Normal dispatch | 420 | 75 | Tracking lookups and status updates | p95 under 120 ms |
| Morning surge | 1,100 | 210 | Same work with more concurrent depots | p95 under 180 ms |
| Settlement batch | 90 | 360 | Bulk updates and grouped totals | Complete within 45 minutes |

The team separates dashboard scans from dispatch requests because scans touch more rows and run on another schedule. It records query parameters, data volume, and client concurrency, then replays a sanitized representative mix in a test environment. It measures latency percentiles, CPU, memory, storage, and connection counts. The report states dataset size and cache state. Customer data is excluded.

Candidates are compared only after this profile exists. A relational engine remains a candidate for transactions whose constraints and joins matter. A key-value service is considered for high-volume lookup only if its access model and application changes fit. A throughput description is not a benchmark. A prototype must meet the real access pattern and required consistency behavior.

### Keep the profile actionable

A useful workload profile is small enough to maintain and specific enough to guide a decision. Give every measurement an owner, collection method, and date range. If metrics are aggregated across all tenants, retain a way to identify whether one tenant dominates the total. If a batch job overlaps only on the last business day, make that interval visible instead of blending it into a monthly average. Preserve the query family labels when application code changes, or note when a label no longer describes the operation.

The engineer should also record assumptions that are not measurable yet. Examples include an upcoming feature, a proposed retention change, or a new reporting consumer. Assign each assumption a confidence and a review date. This prevents an estimate from becoming an undocumented fact. When production behavior differs from the profile, update the model before increasing capacity. The revised model should show whether the change came from more users, more work per user, a different query, or a different peak pattern.

## Comparison

| Evidence | What it answers | Common misreading |
|---|---|---|
| Requests by operation and time | Which work peaks together | Treating daily average as peak |
| Latency percentiles | Whether users meet targets | Using only a mean |
| Concurrency and connections | How much simultaneous work arrives | Equating connections with throughput |
| Data volume and retention | How storage changes | Treating export size as live footprint |
| Query shape and rows touched | How work scales with data | Assuming equal request counts cost equally |

:::warning Common pitfalls
- **Sizing from a quiet-hour average.** Measure busy windows and known seasonal events.
- **Using CPU as the only signal.** Include latency, storage, memory, network, and application evidence.
- **Treating a service overview as a benchmark.** Test the application’s actual query and key distribution.
- **Combining reports with transactions without labeling them.** Separate their schedules and resource behavior.
- **Ignoring retention.** Model the effect of growth and deletion policy on the live dataset.
:::

:::exam-lens Exam focus
- Classify the dominant access pattern and identify mixed workloads.
- Relate service objectives to measurable latency and throughput evidence.
- Distinguish compute demand from storage capacity and data transfer.
- Gather peak, concurrency, query, and retention inputs before choosing a configuration.
:::

:::predict The depot profile shows parcel lookups during dispatch, settlement reports at month end, and a rising p95 only when both overlap. Which evidence should the team use to choose the next capacity action?
Compare query-family latency, concurrency, CPU, memory, storage latency, and connection counts during the overlap. This identifies the constrained resource and workload family before sizing changes.
:::

## Summary

- Describe operations, not just application names.
- Measure peak periods and tail latency as well as averages.
- Separate compute, storage, network, and retention assumptions.
- Use documentation to screen candidates, then validate with representative tests.
