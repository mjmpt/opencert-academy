---
id: awsdeng-l-020
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-2
lang: en
title: Investigate warehouse queries in Redshift Query Editor v2
summary: Use Query Editor v2 to inspect query results, explain plans, history, and connection behavior.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/redshift/latest/mgmt/query-editor-v2-open.html
  title: Opening query editor v2
  checked: '2026-12-13'
  expect:
  - execute SQL queries against your data warehouse cluster
  - The maximum query result size is 100 MB
- url: https://docs.aws.amazon.com/redshift/latest/mgmt/query-editor-v2-query-run.html
  title: Authoring queries with Amazon Redshift
  checked: '2026-12-13'
  expect:
  - By default, Limit 100 is set
  - turn on Explain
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
A subscription company sees a sudden increase in the runtime of its daily revenue report. An analyst runs a query in Redshift Query Editor v2, but the result tab shows only the first page and a colleague cannot see a temporary table created in another tab. The team needs to distinguish display behavior, SQL performance evidence, and session isolation.
:::

## What you need to know

### Query Editor v2 is a client, not the warehouse engine

Amazon Redshift Query Editor v2 is a browser-based interface for running SQL against a selected cluster or workgroup and database. It can display results, save queries, show history, and present an explain plan. The query still runs in Redshift, where permissions, workload, table design, and concurrency affect execution. A successful editor response says that the statement completed, not that the SQL produced the intended business result.

### Read the result controls correctly

The editor has a default Limit 100 setting for displayed results. The authoring guidance says users can turn it off and can include SQL LIMIT when they want to avoid very large result sets. Query Editor v2 also documents a maximum query result size of 100 MB and a maximum query duration of 24 hours. These are editor considerations, not a substitute for designing a query with an appropriate predicate. If a dashboard expects a complete aggregate, ensure that the SQL performs the aggregation before result display.

### Explain plans provide evidence

The editor can display a query plan by enabling Explain, and can display a graphical plan as well. A plan describes how Redshift intends to execute a statement; it helps investigate joins, scans, and data movement, but it is not itself runtime telemetry. Compare the plan with observed duration and system query history or monitoring views for a complete diagnosis. Change one factor at a time in a controlled environment and preserve the original SQL so performance changes can be attributed.

### Connection isolation affects temporary state

Editor tabs default to isolated sessions. A temporary table or other session-scoped result created in one isolated tab is not visible in another isolated tab. Shared connections allow tabs to see shared session results, but queries using the same shared connection do not run in parallel. Different database connections also do not share results. When a colleague cannot find a temporary table, confirm connection mode, database, and session before concluding that the table creation failed.

### History has a defined scope

Query history in Query Editor v2 records queries run through that editor, including editor and notebook tabs. It does not represent every query executed through other clients. History can help recover the exact SQL and inspect run details, but it is not a complete warehouse audit log. Use the appropriate database and account audit sources for broader governance. Confirm the chosen cluster or workgroup and database when reopening historical SQL, since a query opened in a new tab may require those selections again.

## How it works in practice

### Worked sequence

First, reproduce the report with the same cluster or workgroup, database, and connection context. Capture the full SQL and its time range. Check whether Limit 100 merely restricts displayed rows or whether the SQL itself contains a LIMIT clause. Run an aggregate version of the query where practical, then enable Explain and inspect whether the plan scans a large fact table or performs an expensive join. Compare observed duration with query details and warehouse monitoring data. If a temporary staging table is involved, use the same session or a deliberately shared connection, remembering that shared queries serialize on that connection. Save the query under a descriptive name and record the selected database and relevant parameters. Do not infer the report’s completeness from the visible page of results; verify row counts or aggregate totals against an independent control. For a production change, test the revised SQL against a representative window and document both the plan and measured runtime.

### Query plan example

Use a representative query and a narrow date window when investigating a report. Confirm the selected database and target before execution. Enable Explain in Query Editor v2 to inspect the planned operations, then compare that plan with the query details and observed runtime.

```sql
SELECT customer_segment, SUM(net_revenue) AS revenue
FROM reporting.daily_orders
WHERE order_date >= DATE '2026-12-01'
  AND order_date < DATE '2026-12-08'
GROUP BY customer_segment;
```

### Compare editor evidence

| Evidence | What it tells you | What it does not establish |
| --- | --- | --- |
| Result tab | Returned rows visible to the editor | That every expected row was displayed |
| Explain plan | Planned execution operations | Actual elapsed time under load |
| Query history and details | Prior editor executions and metadata | Queries submitted through every other client |

### Interpreting an investigation safely

Start a performance review with a reproducible baseline. Capture the query text, database, target cluster or workgroup, execution time, and representative date range. If the editor shows a warning or partial output, distinguish a client display limitation from a query execution error. An aggregate can return a small result even when it reads a large amount of source data. Conversely, a query that returns many rows may be acceptable if the requested use is an export and the result size is controlled.

An explain plan is a useful comparison tool after a query change. Review whether the revised join order, filtering, or aggregation changes the planned work. Redshift performance also depends on current data distribution, statistics, concurrency, and workload management. Do not prescribe a table redesign from a plan screenshot alone. Compare runs under similar conditions and use system monitoring to understand queueing and execution time. For a recurring report, test representative peak volume rather than a tiny sample that hides skew or spill behavior.

The editor’s saved query and history features help with analysis continuity, but they do not by themselves establish change approval. Keep the reviewed SQL in version control or the team’s governed query repository when it drives a business report. Record parameter values and the intended connection target. If a query creates temporary objects, document the session requirement so another analyst can reproduce it. This separates a useful exploratory result from a repeatable production calculation and makes later investigation less dependent on one person’s browser tabs.

:::predict The revenue report took twenty minutes today. The query details show eighteen minutes waiting and two minutes executing. Which diagnosis should precede a rewrite?
Compare queue time and concurrent workload with a normal run. Investigate execution changes separately if the actual processing time also grew.
:::

```oca-lab
{
  "id": "awsdeng-020-review",
  "type": "branch",
  "title": "Investigate a slow report",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The report overlaps a new batch load. How can the owner test the contention hypothesis?",
      "choices": [
        {
          "label": "Compare wait and execution times with and without the overlap.",
          "verdict": "best",
          "outcome": "The comparison separates queue delay from query work.",
          "explain": "Elapsed time alone combines both intervals.",
          "next": "second"
        },
        {
          "label": "Change the report's revenue formula.",
          "verdict": "avoid",
          "outcome": "The result can change without reducing the wait.",
          "explain": "A business rule is unrelated to queue placement."
        }
      ]
    },
    "second": {
      "prompt": "A schedule change shortens the wait. The report now runs before the load completes. What should govern the schedule?",
      "choices": [
        {
          "label": "Require a successful load for the reporting date before the report runs.",
          "verdict": "best",
          "outcome": "The report uses a complete input window.",
          "explain": "A short wait is useful only with current data."
        },
        {
          "label": "Keep the earliest start time regardless of load status.",
          "verdict": "avoid",
          "outcome": "The report may omit the most recent sales.",
          "explain": "The timing change moved the query ahead of its inputs."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Confusing editor row display with total query output.** Check SQL limits and result controls separately.
- **Treating Explain as proof of actual elapsed time.** Compare plan shape with query execution details.
- **Expecting temporary objects to cross isolated sessions.** Confirm that tabs share the same session context.
- **Assuming editor history contains every warehouse query.** Use broader audit sources for account-wide review.
- **Reopening a saved query against an unverified database.** Confirm target connection before execution.
:::

:::exam-lens Exam focus
- Use Query Editor v2 to run SQL and inspect result and query details.
- Distinguish editor result display limits from SQL semantics and query work.
- Use Explain output as plan evidence and pair it with runtime observations.
- Recognize isolated and shared session behavior across editor tabs.
:::

## Summary
- Query Editor v2 is a client for Redshift, not the warehouse engine; distinguish its result display controls from SQL semantics and execution.
- Use Explain to inspect planned operations, then compare the plan with observed duration, query details, and warehouse monitoring data.
- Temporary objects are session-scoped; isolated tabs do not share them, while tabs on one shared connection serialize queries.
- Query Editor v2 history covers queries run through that editor and is not a complete audit log of warehouse activity.
- Reproduce investigations with the same SQL, target, database, time range, and session context, and verify result completeness independently.
