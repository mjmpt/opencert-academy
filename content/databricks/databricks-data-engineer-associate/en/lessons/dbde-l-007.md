---
id: dbde-l-007
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-5
lang: en
title: Connect notebooks to external databases with governed JDBC
summary: Use Unity Catalog JDBC connections to read and write supported external database
  data from Databricks workloads.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/connect/jdbc-connection
  title: JDBC connection (Databricks)
  checked: '2026-12-13'
  expect:
  - A JDBC connection is a securable object in Unity Catalog
- url: https://docs.databricks.com/aws/en/connect/spark-data-sources
  title: Spark data sources (Databricks)
  checked: '2026-12-13'
  expect:
  - The Spark Data Source API lets you read from and write to external databases directly
    from Databricks
- url: https://docs.databricks.com/api/workspace/
  title: Databricks REST API reference
  checked: '2026-12-13'
  expect:
  - This reference contains information about the Databricks workspace-level application
    programming interfaces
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
A finance team receives a daily settlement table from an external PostgreSQL system. Its Databricks notebook needs to land selected records in a governed Delta table, while database passwords must stay out of notebook code and notebook readers must not automatically gain access to every source credential. The data platform administrator is evaluating direct JDBC access and needs a repeatable, limited connection pattern.
:::

## What you need to know

### JDBC in the Databricks data path

Java Database Connectivity (JDBC) is a driver interface for database connections. Databricks can use JDBC from Spark to read from and write to external databases. A JDBC Unity Catalog connection packages the driver, URL, credentials, and allowed query options as a securable object. Users who can query through that connection do not need to see the stored credentials. The connection can be reused across supported Unity Catalog compute types, which reduces per-notebook secrets and makes access review more centralized.

This path moves data through a Spark workload. The external database handles the source query, and Databricks compute receives rows for Spark processing. A notebook can then validate, transform, and persist the result into a Delta table. This is different from querying an external catalog through federation, where read-only access may avoid copying data into the lakehouse. Pick based on the task: the objective here is to land data, so a transfer and write are part of the design.

### Connection ownership and permissions

A connection is a governed resource, not a string that should be copied among notebooks. An administrator creates it with the database URL, driver dependencies, credentials, and an allowlist of options users may pass at query time. Unity Catalog grants control who can use the connection. Driver JARs stored in a Unity Catalog volume also need appropriate read access for the connection user. Keep the driver version explicit when using Maven coordinates, because an omitted version can select whatever release is current when installation occurs.

Notebook access and database access remain separate concerns. A user may be allowed to run a notebook but not to change the connection, inspect its credential, or grant access to other principals. Source-side permissions still limit what the database account can read or write. Use a least-privilege database identity, and prefer a read-only identity for extraction jobs that do not need to modify the source. Store destination data under the intended Unity Catalog catalog and schema, then grant consumers access there rather than passing around source credentials.

### Read behavior, pushdown, and limits

The Spark Data Source API can read a table and map its database schema to Spark SQL types. A query option can execute SQL at the external source, so its filtering and aggregation happen there. This can reduce transferred rows, but it also means SQL syntax and load behavior depend on the source database. Keep queries bounded, inspect source-side plans with database tools when necessary, and schedule extraction so it does not compete with transactional workloads.

The Databricks documentation distinguishes JDBC connections used with Spark Data Source API and Remote Query SQL API. The Spark API does not accept a URL and host embedded in application code when a governed connection is used. Code identifies the connection by name, and query-time options are restricted to those in its external options allowlist. The Spark JDBC source does not support arbitrary row-level DML such as `UPDATE` and `DELETE` against the external database. Its write operations are table-level append or overwrite patterns. Treat this as a bulk data movement interface, not as a replacement for an application transaction client.

### REST clients and API feeds

Some sources expose records through a REST API rather than a database driver. A notebook can call that API with an approved client, then normalize the returned pages into a Spark DataFrame and write them to a governed Delta target. The engineer must own pagination, rate-limit responses, retry behavior, cursor persistence, and credential handling. Do not treat a successful HTTP response as proof that every page was loaded. Persist a source cursor only after the corresponding destination write succeeds, and make retries safe when the service returns overlapping pages. For Databricks workspace operations, use the documented Databricks REST API semantics and authentication rather than repurposing a data source API call.

### Choosing a client interface

The same platform offers JDBC and ODBC drivers for external applications connecting to Databricks, as well as Spark APIs for notebooks connecting outward to external sources. Direction matters. A BI desktop tool can use the Databricks ODBC driver to query a Databricks SQL warehouse. A notebook can use a JDBC connection to read a PostgreSQL source. These are both database connectivity, but they solve opposite sides of the movement path. REST APIs are appropriate for workspace operations or services without database interfaces, but are not automatically a substitute for a database extraction design.

| Interface | Typical caller and direction | Main decision |
|---|---|---|
| Unity Catalog JDBC connection with Spark | Notebook or Spark job reads or writes external database | Govern credentials and reuse driver configuration |
| Databricks ODBC or JDBC driver | External application connects to Databricks compute | Match driver to the client ecosystem |
| REST API | Application calls a Databricks workspace operation | Use resource API semantics, authentication, and rate limits |
| Lakehouse Federation | Databricks queries supported external data in place | Prefer when read-only access without ingestion meets the need |

## How it works in practice

For the settlement feed, the administrator provisions a Unity Catalog connection for PostgreSQL, chooses a supported driver from an approved volume or Maven coordinate, and gives the connection an allowlist of permitted options. The connection owner tests network reachability and database grants. A notebook reader receives only the permissions needed to use that connection and write to the target schema. The notebook reads a bounded date range, checks row counts and required fields, then appends the validated batch to the destination.

A representative Spark read identifies the governed connection rather than embedding its secret or host details:

```python
settlement = (spark.read.format("jdbc")
    .option("databricks.connection", "finance_source")
    .option("dbtable", "public.settlement")
    .load())

filtered = settlement.where("settlement_date >= '2026-12-12'")
(filtered.write.format("delta")
    .mode("append")
    .saveAsTable("finance.bronze.settlement"))
```

The exact connection options depend on the connection allowlist and source driver. Before using the notebook, test with a small date range and compare counts with the source. If the driver memory limit is reached, Databricks documents a 400 MiB memory limit for the JDBC driver and suggests considering a smaller `fetchSize`. A smaller fetch size reduces each retrieval batch but can increase round trips. It is an operational tuning choice, not a remedy for an unbounded extract.

For production, make the load rerunnable. Define a stable extraction window or watermark, record the last successfully committed range, and make destination handling safe for retries. A task may fail after reading but before recording completion. If a rerun appends the same data twice, the landing logic needs a deduplication key or merge strategy downstream. Do not solve that by deleting source rows. Preserve the raw extract or a source audit record where retention policy permits, and report row counts and rejected records to the job logs.

### Operational review

Before approving the connection, review its owner, source identity, grants, driver version, network route, target namespace, and options allowlist. Confirm whether the job is expected to read or write externally. For a read job, avoid granting database mutation privileges merely because the same connector can support writes. Check that the notebook does not print connection properties, credentials, or raw records with personal data. Credential hiding inside the connection does not prevent a notebook from logging data that it reads.

Test failures at several layers. A driver-loading problem points to dependency installation or volume access. A connection timeout points to routing, DNS, firewall, or source availability. An authentication error points to credentials or source grants. A schema mapping error points to incompatible source types or assumptions in the notebook. Distinguishing these layers helps the on-call engineer act without broadening permissions as a first response. Capture the connection name, task run, source query window, and failure category, but keep secrets out of the incident ticket.

:::predict A notebook connects successfully for its author but fails in a scheduled job. Which identity should the administrator check?
Compare the job's run identity with the author's permissions on the governed connection and the external database. Check network reachability from the job compute separately. Keep personal credentials out of the notebook.
:::

:::warning Common pitfalls
- **Putting credentials in notebook literals.** Use a governed connection so access review does not depend on scanning every notebook.
- **Confusing connection direction.** Databricks JDBC and ODBC drivers serve clients connecting to Databricks; Spark JDBC can connect outward to a database.
- **Assuming the JDBC source supports row-level updates.** Use the documented read and table-level write behavior, or a source-specific application path for transactional DML.
- **Allowing arbitrary query options.** Restrict options through the connection allowlist and grant connection use narrowly.
- **Extracting an entire transactional table on every run.** Use bounded predicates or watermarks, and validate source impact.
- **Treating a successful Spark read as complete governance.** Review source grants, Unity Catalog permissions, destination grants, and notebook logging separately.
:::

:::exam-lens Exam focus
- Distinguish notebook-to-source JDBC access from an external client connecting to Databricks.
- Explain how a Unity Catalog connection governs driver details and credentials.
- Recognize the Spark JDBC API's table-level write behavior and limits.
- Select a direct ingestion design when the task requires materializing external data in Delta.
:::

## Summary

- Unity Catalog JDBC connections centralize external database settings and credential access.
- Spark can read and write supported external database data through JDBC.
- Use least-privilege source identities and separately govern destination tables.
- Bounded reads, retry-safe writes, and careful logging are part of a production ingestion design.
- Use ODBC or Databricks JDBC drivers when an external application connects to Databricks itself.
