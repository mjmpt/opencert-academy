---
id: gdp-l-019
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-3.2
lang: en
title: Turn a daily BigQuery report into a dependable scheduled run
summary: Schedule a recurring query with explicit identity, destination, time semantics, and failure checks.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/scheduling-queries
  title: Scheduling queries | BigQuery
  checked: '2026-12-13'
  expect:
  - scheduled queries use features of BigQuery Data Transfer Service
- url: https://docs.cloud.google.com/bigquery/docs/orchestrate-workloads
  title: Schedule workloads | BigQuery
  checked: '2026-12-13'
  expect:
  - the simplest form of workload scheduling is scheduling recurring queries directly in BigQuery
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario
A regional food distributor sends a daily stockout report to warehouse managers before the morning dispatch. The query currently runs from an analyst’s laptop, so holidays and leave create gaps. The data lead needs a managed schedule, a stable destination, and a way to see missed or failed runs without giving the job broad project access.

## What you need to know

### Pick the smallest suitable scheduler
A BigQuery scheduled query is a recurring GoogleSQL job managed through BigQuery Data Transfer Service. It suits a single query or a straightforward SQL chain with no external dependency. The schedule can run DDL or DML as well as a query that writes results to a destination table. The schedule controls when BigQuery starts the work; it does not make faulty SQL correct or prove that source data is complete.

The workload scheduling guide distinguishes this from broader orchestration. Use a scheduled query when one query has a clear cadence and destination. Use Dataform when transformations have dependencies, reusable definitions, tests, and version control. Use Workflows with Cloud Scheduler when a process must call multiple services or branch on results. Managed Airflow fits more complex workflows with dependencies beyond BigQuery. Match the operating tool to the workflow instead of adopting a large orchestrator for one stable statement.

### Make time and writes explicit
A schedule’s intended run time can differ slightly from its actual start. BigQuery provides `@run_time` as a UTC timestamp and `@run_date` as a logical date. Using the logical schedule value for partition selection makes reruns easier to reason about than using the wall-clock time at which a query happens to start. A schedule entered in local time is converted to UTC. Daylight saving changes do not adjust that UTC schedule, so a report intended for a local business opening may shift by an hour seasonally.

Decide whether each run appends or replaces data. Appending is useful for immutable event partitions, but a retry or backfill can duplicate rows unless the query is idempotent. Replacing a complete daily partition avoids duplicate accumulation but can remove a previous result if the source is incomplete. A robust design writes to a staging or partitioned target, validates expected inputs, and publishes only the intended reporting slice. The schedule’s success state alone does not establish business completeness.

### Run with a stable identity
Scheduled queries can use an individual’s credentials or a service account. An individual identity ties execution to an employee’s permissions and can become stale when that person leaves or changes roles. A dedicated service account gives the job a stable identity and lets administrators grant only the needed BigQuery job, dataset, and source access. The creator still needs permission to configure the transfer and select the account. Granting Service Account User permission lets a principal act as the service account, but it does not by itself grant management of the schedule.

A schedule can notify through email or a Pub/Sub topic when a run fails. These signals need an owner and a response procedure. Keep the query, schedule, identity, destination, and alert route in the operational handoff. Inspect the scheduled query run history and BigQuery job details when a failure occurs. Check whether the failure is an authorization error, source availability issue, invalid SQL, or an unexpected destination write.

### Understand boundaries and safe retries
A scheduled query is not a transaction spanning arbitrary systems. A query may succeed while a downstream export or dashboard refresh fails. Keep those responsibilities visible. Scheduled runs at exactly the hour can trigger more than once in some circumstances, so avoid an on-the-hour schedule for non-idempotent inserts. A schedule interval also does not guarantee the upstream producer has finished. Use a data readiness marker, ingestion timestamp, or completeness check before producing a customer-facing report.

| Need | Suitable option | Operational reason |
|---|---|---|
| One recurring GoogleSQL statement | BigQuery scheduled query | Few components and direct job history |
| SQL transformations with dependencies | Dataform workflow | Models, dependency order, and workflow status |
| Several service calls with branching | Workflows plus Cloud Scheduler | One orchestration definition can call APIs and branch |
| Complex cross-system DAG | Managed Airflow | Central scheduling for many dependent tasks |

## How it works in practice

The distributor keeps raw sales data in `raw.orders` and publishes a daily summary in `reporting.stockout_daily`. The source table is partitioned by the sale date. The query groups eligible orders by warehouse and product and writes a single logical day. The team first runs the SQL manually with a representative date and verifies row counts against the operations ledger.

```sql
DECLARE report_day DATE DEFAULT @run_date;

CREATE OR REPLACE TABLE `ops-reporting.reporting.stockout_daily`
PARTITION BY report_date AS
SELECT
  report_day AS report_date,
  warehouse_id,
  product_id,
  SUM(quantity_requested - quantity_fulfilled) AS units_short
FROM `ops-landing.raw.orders`
WHERE order_date = report_day
GROUP BY warehouse_id, product_id;
```

This example makes the output for one date repeatable. In production, confirm the source is complete before replacing the partition. If the scheduled query uses a destination-table setting rather than DDL, configure its destination and write preference deliberately. The team chooses a schedule a few minutes past the hour to avoid the documented exact-hour duplicate risk. The selected time is reviewed in UTC alongside the warehouse’s local reporting requirement.

In the console, open BigQuery, run the reviewed query, and choose **File > Schedule**. Name the schedule so its purpose is obvious, select the cadence, choose the reporting dataset and destination behavior, and select the service account. Verify that the service account can create query jobs and access the source and destination datasets. Configure failure email or a Pub/Sub topic, then save. Use the schedule detail page to inspect recent run status after the first execution.

For a change, test the query with a bounded date before editing the production schedule. Confirm the table location matches the source location, the identity is the intended service account, and the write behavior will not erase unrelated dates. After saving, observe a run and compare its date, row count, and job status with the operations ledger. If the schedule is late, inspect the run record and upstream completion rather than manually running the same insert without checking for duplicates.

## Common pitfalls

- **Scheduling at the exact hour for an append.** Choose an off-hour minute or make writes idempotent, because duplicate triggering can produce duplicate rows.
- **Assuming the schedule uses local time forever.** Verify its UTC interpretation and account for daylight saving changes in the business handoff.
- **Using an employee identity for a long-lived report.** Prefer a managed service account with only required permissions and a named owner.
- **Appending a date on every retry.** Use a stable logical date and a repeat-safe write strategy, then reconcile any existing rows.
- **Treating a green run as proof of fresh data.** Validate upstream completeness and report-specific expectations separately.
- **Granting BigQuery Admin to avoid permission troubleshooting.** Identify the specific job and dataset access needed by the scheduled identity.

## Exam focus

- Choose a scheduled query for a recurring standalone GoogleSQL workload.
- Distinguish time-based query scheduling from orchestration across services.
- Explain the purpose of `@run_date` and UTC schedule conversion.
- Identify the stable execution identity and the permissions it needs.
- Recognize why idempotency, run history, and failure notification matter.

## Summary

- BigQuery scheduled queries use BigQuery Data Transfer Service to run recurring GoogleSQL.
- Query scheduling fits a simple workload; Dataform or an orchestrator fits broader dependencies.
- Use schedule parameters and deliberate write behavior to make retries safe.
- A dedicated service account keeps access and ownership independent of an employee.
- Monitor run outcomes and verify data readiness as well as job success.
