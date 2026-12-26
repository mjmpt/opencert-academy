---
id: pcdb-l-013
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.4
lang: en
title: Match relational workloads to Cloud SQL and AlloyDB
summary: Compare managed PostgreSQL and other relational options against application compatibility, scale, operational
  ownership, compliance, and cost.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/introduction
  title: Cloud SQL overview
  checked: '2026-12-13'
  expect:
  - Cloud SQL is a fully managed relational database service for MySQL
- url: https://cloud.google.com/alloydb/docs/overview
  title: AlloyDB overview
  checked: '2026-12-13'
  expect:
  - AlloyDB for PostgreSQL is a fully managed, PostgreSQL-compatible database service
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
A regional health services company is replacing a self-managed PostgreSQL server that stores appointment and billing records. The application relies on familiar relational constraints and PostgreSQL behavior, but quarterly reporting has started to compete with daytime transactions. The architecture review must recommend a managed service without assuming that every PostgreSQL workload needs the same capacity or price profile.
:::

## What you need to know

### Start with the data and application contract

A database choice follows the shape of the data and the operations the application expects. Relational systems represent records in tables and support relationships, constraints, and SQL transactions. That model fits appointments, invoices, and account records when the application depends on joins or coordinated updates. Before selecting a service, inventory extensions, drivers, stored procedures, transaction patterns, database size, peak concurrency, and recovery requirements. A product name that includes PostgreSQL does not prove that every extension or operational behavior is identical to the existing server.

Cloud SQL is a managed relational database service for MySQL, PostgreSQL, and SQL Server. It is often the direct candidate when a team wants a familiar engine and managed operations while preserving a conventional relational application model. It does not remove the need to size the instance, select a region and availability design, check supported engine versions, and plan connection capacity. Managed service means the provider handles parts of the infrastructure and service lifecycle. The customer still owns schema design, query behavior, access policy, application resilience, and cost review.

AlloyDB for PostgreSQL is a fully managed PostgreSQL-compatible service with a multi-node architecture. It belongs on the shortlist when the workload needs PostgreSQL compatibility and has stronger performance or availability requirements than the team expects from its current deployment. Compatibility is a starting point for assessment, not an automatic migration guarantee. Test extensions, SQL behavior, connection drivers, maintenance assumptions, and application failover handling with a representative copy before committing to a cutover.

### Separate transactional and analytical work

A busy reporting query can consume memory, CPU, and I/O that transactional requests need. The first question is whether the operational database must serve the report synchronously. If reports can lag by a defined interval, export or replicate data into an analytical platform such as BigQuery and run broad scans there. This separates transaction-serving design from aggregation design. The architecture must still define acceptable freshness, access controls, retention, and reconciliation.

Do not choose a larger transactional database simply because analysts want to scan years of history. Conversely, do not move current authoritative writes into a warehouse just because it is designed for large analytical queries. The application contract determines which system owns each write, and the pipeline determines how analysts learn about changes. A solution can contain more than one database technology when each role is explicit and the cost of data movement is justified.

### Apply organizational and compliance constraints early

A technically suitable engine may not meet the organization's operating model. Ask who is on call, what maintenance windows are allowed, where data may reside, which identities can administer the service, and how audit evidence must be retained. Determine whether the application needs private connectivity, encryption controls, customer-managed keys, regional placement, or a particular recovery point. Verify each requirement against current product documentation and organizational policy rather than inferring it from a service label.

Cost comparisons should use the expected workload, not just an hourly starting price. Estimate storage growth, compute demand, replicas, backup retention, network transfer, and idle periods. A larger managed offering may cost more but reduce operational burden or meet a response objective. A less expensive instance that cannot sustain peak load can shift cost into incidents and manual work. Record assumptions so a later capacity review can compare actual utilization with the forecast.

## How it works in practice

The health services team profiles a week of production traffic and captures query latency, transaction volume, peak connections, storage growth, and reporting windows. It checks which PostgreSQL extensions the application actually uses and tests them against the candidate service. It then loads masked representative data into a nonproduction environment, runs migration validation, and exercises the application's normal transaction and retry paths.

A decision record can summarize the tradeoffs without pretending the services are interchangeable:

| Candidate | Strong fit when | Validate before approval |
|---|---|---|
| Cloud SQL for PostgreSQL | The team needs managed PostgreSQL for a conventional relational application | Engine feature support, instance sizing, connections, availability, and maintenance behavior |
| AlloyDB for PostgreSQL | PostgreSQL compatibility is needed with a multi-node managed architecture and demanding workload | Extension and SQL compatibility, performance under representative load, client failover behavior, and total cost |
| BigQuery for reporting | Analysts need broad scans and aggregations over historical or integrated data | Freshness target, ingestion path, dataset permissions, retention, and query cost controls |

Next, the team maps sensitive fields to access groups. Application identities receive only the permissions required for runtime operations. Analysts use governed reporting data rather than broad production credentials. The architecture review verifies the selected region, network path, encryption requirements, backup policy, and audit process against company policy. It identifies which controls are enforced by the managed service and which remain application or organization responsibilities.

The pilot is measured against a workload profile rather than a single synthetic query. The test includes a busy transaction period, a reporting period, a connection surge, and a controlled failover or maintenance exercise supported by the selected service. Engineers record p95 latency, error rates, retry behavior, CPU and storage use, and the effect on the application's objectives. A successful connection test alone is not evidence that the operational design is adequate.

Finally, the team compares monthly estimates using actual test consumption and projected growth. It includes replicas and backups where required, and separates database costs from the analytical pipeline. If a cost assumption depends on a feature or pricing unit, it links the current pricing page in the design record. The team defines a review date and thresholds that would prompt a resize, query optimization, or a change in architecture.

:::predict A retail team reports that its managed SQL service needs point-in-time recovery, while a separate PostgreSQL-compatible workload needs an AlloyDB-specific capability; the proposal labels both simply “Cloud SQL.” What service boundary must the review establish before approving the migration?

Identify the exact engine, service, and required capability for each workload. Cloud SQL is a managed relational service with engine-specific features; AlloyDB is a distinct service with its own architecture and operational behavior. Compare documented compatibility, recovery, migration, and workload requirements separately instead of treating product names as interchangeable.
:::

:::warning Common pitfalls
- **Treating managed service as zero administration.** Keep ownership for schema, access, query tuning, recovery objectives, and application behavior explicit.
- **Assuming PostgreSQL compatibility means identical behavior.** Test required extensions, driver features, SQL, and migration procedures before cutover.
- **Sizing from average traffic.** Include peak concurrency, connection bursts, storage growth, and workload contention in the test profile.
- **Running long analytical scans against the transaction path by default.** Decide whether a separate analytical copy can meet the freshness requirement.
- **Comparing only compute prices.** Include storage, replicas, backups, networking, and expected growth in the estimate.
- **Treating a compliance label as a complete control review.** Verify region, identity, key, audit, and retention requirements individually.
:::

:::exam-lens Exam focus
- Match relational tables, constraints, and SQL application contracts to relational services.
- Compare Cloud SQL and AlloyDB using compatibility needs, architecture, workload, and operating requirements.
- Recognize when analytical work belongs in a separate platform with a defined data freshness path.
- Include regional, identity, security, recovery, organizational, and cost constraints in the selection.
- Treat compatibility and performance as testable requirements rather than assumptions based on product names.
:::

## Summary

- Choose a database from the data model and application operations it must support.
- Cloud SQL provides managed MySQL, PostgreSQL, and SQL Server options.
- AlloyDB is a managed PostgreSQL-compatible service with a multi-node architecture.
- A PostgreSQL migration still requires feature, extension, driver, and failover validation.
- Analytical scans may belong in BigQuery when their freshness and governance needs are met.
- Estimate the complete service and operating cost using representative demand.
