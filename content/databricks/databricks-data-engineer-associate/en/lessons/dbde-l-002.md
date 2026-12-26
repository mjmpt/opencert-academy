---
id: dbde-l-002
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-plat-2
lang: en
title: Match Databricks compute to the job shape
summary: Choose compute by workload, control requirements, startup pattern, and cost behavior.
origin: ai-draft
sources:
- url: https://docs.databricks.com/en/compute/index.html
  title: Compute
  checked: '2026-12-13'
  expect:
  - serverless compute for on-demand scaling
- url: https://docs.databricks.com/en/compute/serverless/index.html
  title: Connect to serverless compute
  checked: '2026-12-13'
  expect:
  - Connect notebooks, jobs, and Lakeflow pipelines to serverless compute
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
A media company runs three workloads in one workspace. Analysts issue short SQL questions throughout the day, a production job processes a fixed nightly batch, and engineers occasionally need a custom library to investigate a dependency issue. The platform team sees idle compute charges and wants each workload on an appropriate resource without weakening the controls on production data.
:::

## What you need to know

### Treat compute as a workload choice

Databricks compute includes serverless compute, classic compute, and SQL warehouses. The right choice depends on the interface, workload shape, required configuration, governance, and operational constraints. Compute is not a single cluster type with a different label. A SQL warehouse is designed for SQL analytics. Notebook and job compute support data engineering and interactive development. Serverless options reduce the work of provisioning infrastructure, while classic compute exposes more configuration choices.

Start with the task rather than the team preference. Ask what code runs, how long it runs, when it starts, what libraries or runtime settings it needs, whether it is interactive, and what policy requirements apply. Then compare candidate compute against those needs. A short query with variable demand may fit serverless SQL. A scheduled transformation may use job compute configured for that workload. A specialized investigation that needs supported custom settings might require classic compute.

### Serverless shifts infrastructure management

Serverless compute lets Databricks manage more of the underlying capacity and supports on-demand scaling for eligible workloads. This can reduce startup and idle-management effort. It does not mean there are no limits, no policy requirements, or no cost. Availability, supported features, networking behavior, and configuration options depend on the workload and cloud environment. Confirm the current serverless requirements for the specific resource before relying on it.

Serverless can be a useful default for bursty interactive SQL and supported notebook or job workloads. A workload that depends on a custom init script, a particular network route, or a feature unavailable in serverless may need another configuration. Treat compatibility as a checklist, not an assumption. If the workload does not support a needed capability, moving to serverless can create a failed deployment even if it appears simpler.

### Classic compute offers explicit configuration

Classic compute is appropriate when operators need the configuration and access controls it supports. It can allow a team to select node types, runtime, libraries, scaling settings, and other cluster properties, subject to workspace and policy controls. More control also means more responsibility: teams must manage startup behavior, sizing, policy compliance, and termination. Shared interactive resources can be economical when several users need them, but noisy workloads and unclear ownership can make costs difficult to attribute.

For production jobs, prefer an isolated, reproducible configuration with clear ownership over an analyst's long-lived interactive cluster. Job compute can be created for a run and terminated according to the job lifecycle. That reduces accidental reuse of a manually altered environment. A job that requires a supported custom library can specify it as part of the job's configuration, then verify install behavior in a safe environment before production.

### SQL warehouses serve SQL workloads

SQL warehouses provide compute for SQL statements, dashboards, and related analytics interfaces. Warehouses can be configured to balance availability, scale behavior, and workload concurrency. They are not interchangeable with every notebook cluster. A Python ETL notebook with specialized dependencies may be a poor fit for a SQL warehouse, while a dashboard query is usually more naturally served there.

Access to a warehouse and permission to read underlying tables are separate checks. Likewise, a warehouse that is ready to accept queries may still queue work or encounter resource pressure under concurrency. Evaluate query history, utilization, queue time, and workload patterns. Avoid selecting an oversized warehouse solely to mask a poorly structured query; first determine whether the delay comes from query plan, data layout, concurrency, or insufficient resources.

| Compute option | Strong fit | Check before adopting |
|---|---|---|
| Serverless SQL warehouse | Variable SQL analytics and dashboards | Feature availability, networking, access policies, and usage pattern |
| Classic SQL warehouse | SQL workloads needing supported explicit configuration | Sizing, scaling, ownership, and termination expectations |
| Serverless notebook or job compute | Eligible workloads where reduced provisioning work helps | Required libraries, runtime behavior, and serverless feature limits |
| Classic job or all-purpose compute | Workloads needing supported custom configuration or interactive control | Policy, isolation, startup delay, and idle termination |

### Cost is a lifecycle property

Compute cost is influenced by resource size, runtime, demand, scaling, idle time, and the pricing model for the workspace. A design that finishes quickly but remains idle can cost more than expected. A smaller resource can be cheaper but miss a job's completion window. Review real job run history and query behavior instead of sizing from a single anecdote. Tags, budgets, and usage reports can help allocate responsibility when supported by the organization's setup.

A cost review should distinguish execution time from elapsed time. A job may spend time waiting for compute startup, waiting behind another workload, or retrying failed tasks. Changing compute size only addresses some of these causes. Compare duration and resource behavior across a representative set of runs, then change one factor and measure again. Preserve correctness and service objectives while tuning.

## How it works in practice

The nightly batch reads several hundred gigabytes and must finish before downstream reporting begins. Engineers first check the job's task graph, recent run duration, startup time, retries, and cluster utilization. They verify whether custom dependencies and network settings are required. The team then compares serverless job compute with classic job compute against that checklist, using a test run with representative inputs.

For interactive SQL, the team checks whether analyst demand is bursty, whether concurrency creates queueing, and whether serverless warehouse capabilities satisfy the security and connectivity model. It uses query history to identify expensive statements before increasing capacity. If a scheduled dashboard refresh is the only consistent load, a smaller baseline or different schedule may be preferable to holding excess capacity continuously. Exact settings depend on workspace policy and current platform limits, so operators use the workspace configuration UI or supported API and record the selected values in change control.

A practical decision record can be concise:

```text
Workload: nightly customer summary
Interface: Lakeflow Job, Python and SQL tasks
Demand: once daily, fixed completion window
Dependencies: approved Python package, private source endpoint
Candidate: classic job compute if required settings are unsupported on serverless
Validation: test with representative volume, compare startup and task duration
Cost check: inspect total run usage and termination after completion
```

This record does not claim that classic is always better. If the dependencies and networking work on serverless and the job meets its service objective, serverless may reduce infrastructure administration. Conversely, if it lacks a needed capability, the operational risk outweighs the reduced setup effort. Revisit the decision when dependencies or platform support change.

:::predict A nightly summary takes twelve minutes to compute and waits twenty minutes for capacity during an interactive peak. What should the operator measure before resizing?
Separate startup, queue and task durations across comparable runs. Check whether a dedicated job run or a different schedule removes the wait without delaying the report.
:::

```oca-lab
{
  "id": "dbde-002-review",
  "type": "branch",
  "title": "Choose a compute trial",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The job runs once a night. An always-on test resource sits idle most of the day. What cost belongs in the comparison?",
      "choices": [
        {
          "label": "Include startup, active time and idle time per completed summary.",
          "verdict": "best",
          "outcome": "The estimate includes unused capacity.",
          "explain": "The nightly workload has long gaps between runs.",
          "next": "second"
        },
        {
          "label": "Count only the fastest task.",
          "verdict": "avoid",
          "outcome": "The estimate omits most resource time.",
          "explain": "A short task does not describe the billing period."
        }
      ]
    },
    "second": {
      "prompt": "A cheaper trial finishes after the morning deadline. What should the team test?",
      "choices": [
        {
          "label": "Approve the cheapest run immediately.",
          "verdict": "avoid",
          "outcome": "The summary arrives too late.",
          "explain": "Cost alone cannot qualify a scheduled service."
        },
        {
          "label": "Move the start within the approved input window and remeasure.",
          "verdict": "best",
          "outcome": "The trial checks cost against delivery time.",
          "explain": "The schedule must respect input readiness."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing by team habit.** Match compute to the interface and workload pattern.
- **Assuming serverless has no constraints.** Check supported features, networking, and policies for the exact workload.
- **Using all-purpose compute for unattended production.** Prefer a controlled job lifecycle where appropriate.
- **Increasing size before checking query history.** Find whether time is spent in execution, queueing, startup, or retries.
- **Treating warehouse access as table access.** Verify Unity Catalog privileges separately.
- **Ignoring idle time.** Review the full resource lifecycle and termination behavior.
:::

:::exam-lens Exam focus
- Select among serverless, classic, and SQL warehouse compute based on workload characteristics.
- Recognize configuration flexibility and administrative tradeoffs.
- Identify startup, concurrency, utilization, and idle time as different performance or cost signals.
- Check feature and policy compatibility before migrating a workload.
:::

## Summary

- Compute options serve different interfaces and workload patterns.
- Serverless reduces infrastructure management for eligible workloads, with feature constraints to verify.
- Classic compute supports explicit configuration and requires more operational ownership.
- SQL warehouses are intended for SQL analytics workloads.
- Diagnose queueing, startup, execution, retries, and idle time separately.
- Choose based on evidence, then measure representative runs.
