---
id: dbde-l-018
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-2
lang: en
title: Build a task graph from workload dependencies
summary: Select common Lakeflow Jobs task types and connect them into a readable directed
  acyclic graph.
origin: ai-draft
sources:
- url: https://docs.databricks.com/gcp/en/jobs
  title: Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - tasks in a job and their dependencies form a directed acyclic graph
- url: https://docs.databricks.com/gcp/en/jobs/configure-task
  title: Configure and edit tasks in Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - Types of tasks
  - The task graph appears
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
A regional utility needs a morning outage report built from meter events, a reference table, and a SQL aggregation. The analyst has placed all work in one notebook, which obscures which step failed and forces unrelated tasks to run together. The team is splitting the workflow into task types and dependencies so independent preparation can run in parallel while the report waits for every required input.
:::

## What you need to know

### A job coordinates units of work

A Lakeflow Job coordinates one or more tasks and their execution. A task represents a unit of work, such as a notebook, Python script, SQL query, pipeline, or another supported operation. Jobs can also express control flow and triggers, but the task graph describes which work must precede other work. Each node should have a focused responsibility and a clear input and output contract.

The tasks and dependency edges form a directed acyclic graph, or DAG. Directed means that an edge points from prerequisite to dependent work. Acyclic means the dependency chain cannot loop back to an earlier node. This structure allows Databricks to run tasks in parallel when no dependency requires an order. It also makes an accidental missing edge visible during design review: if a report consumes two outputs, both producers should be upstream dependencies.

Avoid adding an edge merely to make the graph look sequential. Unnecessary dependencies prevent independent tasks from running concurrently and can increase total duration. Avoid omitting a real dependency to make the graph appear faster. A task may start before its input exists, producing intermittent failures or incomplete output. Model data dependencies, not organizational ownership or arbitrary screen position.

### Select a task type that matches the artifact

Notebook tasks run a Databricks notebook and can receive parameters. SQL tasks execute SQL workloads. Python script and Python wheel tasks suit code packaged or stored as Python artifacts. Pipeline tasks run an existing Lakeflow pipeline. Other supported task types include Run Job for invoking another job, JAR and Spark Submit for JVM or Spark applications, and If/else or For each for control flow. Availability and configuration vary by task type and workspace capability.

Choose the task type based on the maintained artifact and runtime behavior. A SQL transformation should not need a notebook wrapper solely to be schedulable if a SQL task fits the requirement. A pipeline task is the natural choice when the unit of work is an existing pipeline. Reuse an existing job via Run Job when separately maintained workflows need to be composed, while keeping ownership and failure handling understandable.

Task type selection does not by itself establish dependencies, compute, credentials, or data correctness. Configure the task’s code path, parameters, compute or serverless settings, and permissions according to its type. Verify that runtime identities can access required data and that outputs are written to the expected governed locations.

### Dependencies define ordering and fan-in

When task B depends on task A, B waits for A according to the configured dependency behavior. Two tasks with no dependency between them may run concurrently. A downstream task can depend on multiple upstream tasks, creating a fan-in point. This is appropriate for a report that requires both an event aggregate and a reference enrichment table. A fan-out pattern has one prerequisite feeding separate independent tasks.

The default dependency condition is generally that upstream tasks succeed. Jobs also supports Run if choices for outcomes such as all done or at least one failed. Use those conditions for cleanup or notifications that should run after failure. The success condition should remain for a consumer that cannot produce valid output when a prerequisite failed. Inspect dependency conditions rather than reading only the arrows.

The graph view is an operational aid. During review, follow each output from producer to consumer, verify the expected edges, then check whether any unnecessary serial chain exists. A successful leaf task determines the overall run status in ways that can differ from an intermediate task’s status, so do not equate one green node with successful completion of the whole job.

## How it works in practice

The outage report needs two inputs. A pipeline updates a normalized meter-event table, and a SQL task refreshes a service-area reference table. A Python task combines them into a prepared dataset after both finish. A final SQL task calculates the outage summary. The two initial tasks can run in parallel because neither reads the other’s output.

In Jobs & Pipelines, create the job and add the pipeline task and SQL task. Add the Python task and select both producers as dependencies. Then add the final SQL task with the Python task as its dependency. Configure each task’s parameters and target environment. The graph should communicate the actual dataflow:

```text
refresh_meter_pipeline ─┐
                        ├─> prepare_outage_data -> build_summary_sql
refresh_area_reference ┘
```

Before enabling a schedule, inspect task settings and verify the pipeline and SQL task refer to the intended assets. Check that the Python task reads the resulting tables rather than a developer’s personal workspace paths. Run a controlled test with representative data. Confirm the graph waits for both upstream tasks and examine logs for each node separately.

If the Python step fails because the reference task did not complete, first confirm the dependency edge and Run if condition. If both prerequisites succeeded, inspect the Python task’s own logs and input assumptions. This is more useful than repeatedly rerunning the whole job without identifying the failed unit. If a repair is required, review whether successful upstream work can safely be reused and whether the failed task writes partial output.

For maintainability, name tasks by action and data domain, such as `refresh_area_reference`, rather than generic labels like `task_2`. Keep code in its appropriate artifact and use task parameters for environment-specific values where supported. Document exceptional dependencies in the change record, particularly when a task is ordered for an external side effect rather than a data dependency.

| Work requirement | Suitable task type | Dependency pattern |
|---|---|---|
| Run a notebook with parameters | Notebook | Depend on every table or file producer it reads |
| Execute a maintained SQL statement | SQL | Fan in from the transformations that supply its inputs |
| Run a packaged Python application | Python wheel | Depend on required preparation tasks |
| Update a Lakeflow pipeline | Pipeline | Make consumers depend on the pipeline task |
| Execute repeated per-item work | For each with nested task | Place after the task that provides its input collection |
| Invoke a separately managed workflow | Run Job | Depend on the parent workflow’s prerequisites |

:::predict A morning report joins meter readings with an outage feed. Both upstream tasks run independently. What must be true before the join starts?
Require both tasks to complete for the same reporting period and verify their published inputs. An earlier successful run of one task cannot establish readiness for today.
:::

```oca-lab
{
  "id": "dbde-018-review",
  "type": "branch",
  "title": "Build a reporting dependency",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The outage feed is ready. Today's meter task failed. How should the join proceed?",
      "choices": [
        {
          "label": "Use yesterday's readings without a notice.",
          "verdict": "avoid",
          "outcome": "The report mixes reporting dates.",
          "explain": "The prior day cannot establish today's meter status."
        },
        {
          "label": "Hold the join and notify the meter owner.",
          "verdict": "best",
          "outcome": "The incomplete report stays unpublished.",
          "explain": "Both inputs are mandatory for the same period.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The meter retry succeeds. Which evidence should release the join?",
      "choices": [
        {
          "label": "Verify the dated input versions and successful task records.",
          "verdict": "best",
          "outcome": "The join can use a consistent pair of inputs.",
          "explain": "A matching period prevents stale dependencies."
        },
        {
          "label": "Start as soon as the scheduled hour passes.",
          "verdict": "avoid",
          "outcome": "The selected versions remain uncertain.",
          "explain": "A clock signal alone does not establish readiness."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating graph layout as execution order. Add dependency edges; node position alone does not establish a prerequisite.
- Serializing independent tasks. Connect only genuine dependencies so independent work can run concurrently.
- Forgetting one input producer at a fan-in point. Add every prerequisite before the consumer starts.
- Choosing a task type by habit instead of artifact and runtime. Match notebooks, SQL, scripts, pipelines, and packaged code to supported task types.
- Assuming a dependency always means success is required. Review the Run if condition, especially for failure handlers.
- Treating an intermediate success as job success. Review the complete run and its leaf tasks.
:::

:::exam-lens Exam focus
- Identify common Lakeflow Jobs task types and the work each runs.
- Read a task graph as a DAG of prerequisites and dependent work.
- Determine which tasks may run in parallel and where fan-in is required.
- Select dependencies that ensure data producers finish before consumers.
- Distinguish graph edges from outcome conditions such as Run if.
:::

## Summary

- Jobs coordinate tasks; task types should match the artifact being run.
- A dependency edge represents required ordering.
- Independent nodes can run concurrently when no edge connects them.
- Consumers should depend on every upstream result they require.
- Review node configuration and dependency conditions as well as the graph shape.
