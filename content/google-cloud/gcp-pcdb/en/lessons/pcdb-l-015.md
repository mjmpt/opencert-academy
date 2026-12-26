---
id: pcdb-l-015
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.4
lang: en
title: Select Bigtable for high-throughput key-value data
summary: Recognize Bigtable's wide-column model and evaluate access patterns, scale, retention, compliance, and
  analytical integration.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigtable/docs/overview
  title: Bigtable overview
  checked: '2026-12-13'
  expect:
  - key-value data
- url: https://docs.cloud.google.com/bigtable/docs/schema-design
  title: Bigtable schema design
  checked: '2026-12-13'
  expect:
  - schema design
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
A utilities company collects meter readings from millions of devices. Each device reports a value periodically, and operations staff need recent readings by device while analysts process larger historical windows. The current relational database is costly to scale for ingestion, so the team must decide whether a wide-column key-value service fits the access pattern without forcing every downstream consumer into the same storage model.
:::

## What you need to know

### Match the data model to the reads and writes

Bigtable is a wide-column database that stores sparse rows identified by row keys. It is designed for high throughput and scalable key-value data. A row can contain columns grouped into families, and a cell can hold versions of a value. This differs from a relational table with a fixed set of columns and joins. The service is a candidate when the application primarily looks up or scans data by carefully designed keys and needs high-volume reads or writes.

The phrase “time series” is not enough to establish fit. The key must align with common queries. If operators usually ask for the newest readings for one meter, keys should make a meter's data efficiently addressable. If analysts scan a time interval across every meter, the design must account for that range access too. One key cannot make every query cheap. Document the important access patterns, estimate their frequency, and test the row-key design with representative load.

Row-key design has operational effects. A key distribution that sends most writes to a narrow range can create hotspots and uneven performance. Adding a timestamp directly in a way that causes all current writes to cluster can be risky. A design may distribute writes across key ranges while preserving a way to retrieve a device's data. The right pattern depends on queries and service guidance. Test it using expected device counts, write rates, and time-window queries instead of relying on a small sample dataset.

### Understand what Bigtable does not replace

Bigtable is not a relational database for arbitrary joins and multi-table transactional business logic. If the application requires many joins, referential integrity, and coordinated updates across related entities, a relational system is usually a more direct fit. Bigtable can still be part of a larger architecture, but the application or another processing layer must handle the relationships that are not native to its data model.

Bigtable also differs from a document database. A document model is often useful when application records are naturally nested and fetched as documents. Bigtable rows are key-oriented and column-family based. A relational system organizes normalized records and constraints. A warehouse is designed for analytical queries over broad datasets. Selecting the service because it can store bytes or because it has a reputation for scale ignores the shape of the operations the application actually performs.

### Plan retention, capacity, and governance

A device platform must define how long raw readings remain available, whether older data is downsampled or exported, and which systems may read it. Retention affects storage consumption and cost. It also affects compliance and incident investigations. State the authoritative source for current data, historical data, derived aggregates, and correction records. If analysts need broad scans, route that workload through a data pipeline or analytical destination with an explicit freshness objective.

Estimate write volume, read volume, data size, retention, and growth. Include the service configuration and any replication or processing requirements in the cost model. A high-throughput service can be economical for a matching workload and wasteful for a small table with complex relational queries. Compare costs using the same traffic assumptions for each candidate. Include engineering and operations effort where alternatives require custom sharding, indexing, or replication.

Governance remains part of the selection. Determine whether meter identifiers or location fields are sensitive, where the data may reside, which identities can read raw values, and how access is logged. Separate the device ingestion identity from analyst access. Apply retention and deletion requirements to exports as well as the primary service. A database's data model does not itself enforce the organization's complete privacy policy.

## How it works in practice

The utility team starts with a query inventory. The ingestion service writes one reading for each device and timestamp. The operations console retrieves a recent range for one device. Analysts need daily aggregates by service territory, and the compliance team requires a bounded raw retention period. The team labels the read rate and latency target for each path and decides which must be served directly from Bigtable.

A small design worksheet exposes tradeoffs:

| Workload | Bigtable fit | Design check |
|---|---|---|
| High-volume keyed writes | Strong candidate | Confirm distributed key use and sustained write profile |
| Recent values for one device | Candidate with a device-oriented key plan | Verify range scans and timestamp ordering behavior |
| Many joins across customer, meter, and billing entities | Weak direct fit | Use relational storage or a separate integration layer for those relationships |
| Historical aggregation across all devices | May require a separate analytics path | Define export or pipeline freshness and query governance |
| Small transactional table with frequent updates to related records | Usually a relational candidate | Preserve constraints and transaction semantics in a relational design |

The prototype uses synthetic records with realistic key lengths and distributions. It simulates a normal day and a device reconnection event when many meters upload buffered readings at once. The test checks throughput, latency, range scan behavior, and whether writes concentrate in a limited key range. Engineers compare the result with the query inventory. A successful bulk write alone does not establish that the console's read path is viable.

The team then determines the historical-data flow. It defines a retention boundary and a scheduled or streaming process to deliver data for aggregate analysis. Each pipeline has an owner, an expected delay, error monitoring, and a replay or repair procedure. Analysts query a governed dataset instead of receiving broad permissions to the raw ingestion table. Operational dashboards and analytical reports are given separate service objectives.

Access is configured by workload identity. The ingestion component receives only the permissions it needs to write. The operations application gets the necessary read path. Analysts receive access to curated data. The security review checks location, encryption and key requirements, audit evidence, and deletion propagation across copies. Engineers verify that a device ID cannot be used to enumerate another customer's readings unless that access is explicitly approved.

Before approval, the team estimates cost for ordinary and peak ingestion, expected retention, read demand, and the analytical pipeline. It records unit assumptions and reviews the current pricing documentation. It also compares the estimated Bigtable operating model with a relational alternative under the same query mix. If the workload changes from keyed telemetry to transaction-heavy customer records, the decision should be revisited rather than expanding the original design by habit.

:::predict A meter-ingestion pilot writes 18,000 readings per minute, but the latest-minute dashboard is slow and one key range receives most writes; operators query a single meter while analysts scan time windows across all meters. Which design evidence should drive the next schema test?

Measure key-range distribution and reproduce both query shapes. The concentrated write range indicates a hotspot risk, while the dashboard and broad scan impose different access needs. Rework row keys using documented Bigtable schema guidance, then benchmark ingestion distribution, per-meter lookups, and time-window scans with representative volume. A generic “time-series” label is not sufficient.
:::

:::warning Common pitfalls
- **Choosing Bigtable because the dataset is large.** Large size alone says little; evaluate key-based reads, writes, and required transactions.
- **Using a timestamp-first key without load testing.** Validate write distribution and range queries against expected arrival patterns.
- **Expecting joins and relational constraints from the row model.** Keep relational responsibilities in a suitable database or explicit processing layer.
- **Testing only ingestion throughput.** Exercise the operator's key lookups and analyst scan path too.
- **Keeping raw history indefinitely by default.** Set retention and export rules from policy and business needs.
- **Giving every consumer access to raw data.** Use workload-specific identities and curated analytical datasets.
:::

:::exam-lens Exam focus
- Recognize high-throughput key-value and wide-column workloads that fit Bigtable.
- Use row-key design and access patterns as core selection factors.
- Compare Bigtable with relational, document, and analytical systems by data operations.
- Include retention, workload identity, governance, and complete cost in the architecture choice.
- Plan a separate analytics path when broad historical queries do not match the operational access pattern.
:::

## Summary

- Bigtable is intended for high-throughput, scalable key-value data access.
- The row key shapes practical reads and writes, so test its distribution and query behavior.
- Relational joins and coordinated business updates point toward relational services.
- Separate ingestion, operational lookup, and historical analytics responsibilities when useful.
- Include retention, identity, governance, and growth in selection and cost estimates.
