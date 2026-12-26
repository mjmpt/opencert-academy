---
id: pde-l-1.4
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.4]
lang: en
title: "Designing data migrations: assessment, transfer methods and downtime windows"
summary: "Assessment fixes the method: size, downtime, and freshness needs. Bulk transfer fits stopped sources and small datasets. CDC replication fits live sources and short cutover windows. Datastream feeds analytics copies; migration services move operational databases. Sequences, keys, and reports need explicit handling rules."
origin: ai-draft
sources:
  - url: https://cloud.google.com/datastream/docs/overview
    title: "Datastream overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Datastream"]
  - url: https://cloud.google.com/database-migration-service/docs/overview
    title: "Database Migration Service overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["migration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A manufacturer runs its order database on premises and must move it to Google Cloud before the data center contract ends in four months. The order system cannot stop for more than a weekend, the database is 4 terabytes, and two reporting tools read tables that the migration team has never used. Before any tool is switched on, the lead engineer must inventory what exists, choose a transfer method that fits the size and the downtime budget, and identify which tables need special handling because a naive bulk copy would break them.
:::

## What you need to know

### Assess before moving anything

Migration design begins with an inventory: databases and versions, table sizes, growth rates, dependencies, stored procedures, reports, and the jobs that read each table. A 4 terabyte database with a weekend change window and a steady trickle of new orders is a different problem from a 40 gigabyte database that can stop on Friday night. Assessment also finds the awkward objects: large binary columns, tables without primary keys, sequences that must continue without collision, and applications that hold long transactions open. Recording downtime budget, data freshness needs during migration, and rollback expectations at this stage prevents tool selection by enthusiasm. Exam stems describe these constraints in one or two sentences, and the correct method follows from them. Size, downtime, and the need for live replication are the three facts that decide the transfer pattern.

### Bulk transfer for stopped or small sources

When the source can stop, or the dataset is small enough to copy quickly, a bulk transfer is the simplest reliable pattern. Files move to Cloud Storage, then load into the target by import or load job, with counts and checksums compared before cutover. Storage Transfer Service automates cloud to cloud and on premises to cloud file movement with schedules and verification, which suits file estates and database dump files. Bulk copy has a hard limit: data written after the copy starts is missing unless the application stops or a second delta pass catches up. Designs that bulk copy a live, growing database and switch readers without a delta mechanism lose orders. The exam tells on itself here. Phrases such as planned outage, static archive, or small lookup tables point to bulk transfer. Phrases about a system that must stay up point elsewhere.

### Continuous replication for live sources

Database Migration Service and Datastream provide continuous replication patterns for live sources. Datastream captures change data capture (CDC) streams from operational databases and delivers them to BigQuery or Cloud Storage with low latency, which suits analytics replication without burdening the source heavily. Database Migration Service migrates relational databases to Cloud SQL with ongoing replication and a managed cutover flow, which suits moving the operational system itself. The distinction matters in exam stems. Replicating changes into the warehouse is a Datastream shape. Moving the operational database to Cloud SQL with minimal downtime is a migration service shape. Both rely on the source log of committed changes, so the target catches up steadily and the final cutover gap shrinks to minutes. Continuous methods cost more to run than a one off copy, so they are justified by the downtime budget, not by fashion.

### Handle the objects bulk tools miss

Real databases contain more than tables. Sequences, indexes, stored procedures, triggers, database links, and application specific types all need a decision: migrate, rewrite, or retire. Tables without a primary key complicate deduplication during replication. Large objects complicate network windows. Character encoding mismatches corrupt text quietly until a report shows replacement characters. Assessment lists these objects per table so the migration plan carries a handling rule for each one instead of discovering them during cutover rehearsal. Validation targets the same list: row counts per table, checksum samples on large tables, sequence values after the switch, and application smoke tests on the reports named in inventory. Exam options that promise a lift and shift with no object inventory usually hide the failure that the stem is testing.

### Source profiling and network realities

Migration surveys often discover that the network, not the database engine, sets the schedule. A 4 terabyte transfer over a modest link takes days, so initial bulk loads, ongoing replication bandwidth, and cutover delta sizes must be measured rather than assumed. Source profiling also reveals data quality debt that replication faithfully copies, including orphan rows, invalid codes, and timestamps stored as text. Deciding whether to cleanse before migration, during transformation in the target, or after cutover is a design choice with ownership implications. Character sets, collation, and timezone handling deserve explicit tests because silent corruption survives row count checks. Exam stems mention link sizes, weekend windows, and dirty legacy data for this reason. The sound plan budgets transfer time from measured throughput, schedules the bulk phase early, and lets replication carry only the delta. It also assigns cleansing rules per defect class found in profiling, so the target warehouse does not inherit every on premises sin unexamined.

## How it works in practice

The team inventories the order database, exports the three static reference tables by bulk transfer, and prepares continuous replication for the live order tables. The gcloud call below creates the BigQuery destination connection profile that the replication stream will target, while the operational migration runs as a separate workstream.

```bash
gcloud datastream connection-profiles create bigquery-dest-orders \
  --project=data-prod-01 \
  --location=us-central1 \
  --type=bigquery \
  --display-name="Orders BigQuery destination"
```

With replication running, the replica lags the source by seconds during normal load, and the team watches lag as the cutover readiness signal. Static tables already sit in the target from the bulk pass. Tables without primary keys get a documented handling rule from the inventory, and sequence values are compared in rehearsal. The weekend window now looks survivable, because the bulk copy no longer carries the live order flow and the replication stream does.

Profiling the manufacturer database with a week of change rate measurement shows weekend bulk transfer fitting the link budget once indexes are excluded from the first pass. The team schedules the initial copy three weeks ahead, lets replication carry daily deltas, and cleanses two code tables during landing transforms with source owner approval. Encoding tests on product descriptions catch a legacy character set conversion before rehearsal. Cutover night inherits a measured plan instead of optimistic arithmetic, and the weekend window holds with hours to spare.

### Comparison

| Constraint in the stem | Transfer pattern | Why it fits |
| --- | --- | --- |
| Planned outage, small data | Bulk export and load | Fastest simple path, no replication cost |
| Live source, warehouse copy | Datastream CDC to BigQuery | Continuous changes without stopping orders |
| Live source, move the database | Database Migration Service to Cloud SQL | Managed replication sized for cutover |
| Huge file estate | Storage Transfer Service schedules | Verified bulk movement at scale |

Read the downtime and destination sentences first. They usually name the pattern before any product name appears.

:::predict A legacy warehouse contains 4 TB, accepts writes around the clock, and allows a 20-minute read-only cutover. A one-time export is estimated to take 9 hours, while the target requires a final consistency check. Which transfer pattern best fits?
Use an initial bulk load followed by ongoing change replication, then drain and verify changes inside the short cutover window. The nine-hour export can happen before the window, while replication keeps the target current. A bulk-only transfer cannot meet the downtime limit. Confirm schema compatibility, change capture coverage, and a rollback plan during assessment.
:::

:::warning Common pitfalls
- Bulk copying a live database and switching readers with no delta plan.
- Skipping the inventory of reports that read tables nobody planned for.
- Ignoring sequences, large objects, and tables without keys until rehearsal.
- Choosing continuous replication for a static archive that could bulk copy.
- Measuring success by files moved instead of counts and checksums agreed.
:::

:::exam-lens Exam focus
- Inventory size, growth, dependencies, and downtime before choosing a method.
- Match bulk transfer to stopped or small sources, replication to live ones.
- Distinguish warehouse replication with Datastream from database migration to Cloud SQL.
- Give every awkward object a handling rule from the inventory.
:::

## Summary

- Assessment fixes the method: size, downtime, and freshness needs.
- Bulk transfer fits stopped sources and small datasets.
- CDC replication fits live sources and short cutover windows.
- Datastream feeds analytics copies; migration services move operational databases.
- Sequences, keys, and reports need explicit handling rules.
