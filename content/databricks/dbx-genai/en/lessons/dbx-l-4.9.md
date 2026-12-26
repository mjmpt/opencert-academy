---
id: dbx-l-4.9
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.9]
lang: en
title: "Identifying batch inference workloads and applying ai_query correctly"
summary: "Batch inference applies models to tables within a completion window. ai_query invokes governed endpoints per SQL row expression. Foundation style calls use the documented endpoint and request form. Sampling, cost, permissions, and failure recording complete the design. Interactive chat and overnight batch are different workload shapes."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/sql/language-manual/functions/ai_query
    title: "ai_query function (Databricks docs)"
    checked: 2026-12-10
    expect: ["ai_query", "Model Serving endpoint"]
  - url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
    title: "Databricks Foundation Model APIs (Databricks docs)"
    checked: 2026-12-10
    expect: ["Foundation Model APIs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Overnight, the data team must classify two million support tickets and insert model generated summaries into a governed table for morning review. Hour long notebook loops calling a chat endpoint ticket by ticket will not finish in the window. The engineer must identify this as a batch inference workload and use ai_query in SQL over the table instead of row by row application calls.
:::

## What you need to know

### Batch inference is a table shaped workload

Batch inference applies a model to many rows under one governed job, writing results back as table data for downstream consumption. The workload signature is volume, tolerance for completion within a window rather than per request latency, and results that belong in tables. Classification of ticket archives, bulk summarisation, and enrichment of input columns all fit. Interactive chat does not fit, because users wait per answer. Exam stems plant volume numbers, overnight windows, and table outputs as the batch tell. When you see thousands or millions of rows with results landing in a table, think SQL batch inference before application loops.

### ai_query invokes endpoints from SQL rows

The ai_query function invokes an existing Model Serving endpoint from a Databricks SQL expression and returns the parsed response as a column. For foundation or external chat style endpoints the request is a string expression, and the function signature in current docs is ai_query(endpoint, request) for these cases, with additional forms for custom schemas. The endpoint is a string literal naming a governed endpoint the definer may query. That permission clause matters: SQL authors still need rights on the endpoint they invoke. Stems describing endpoint permission failures in batch jobs are testing this caller rights point rather than SQL syntax.

### Batch design still needs prompts, sampling, and error thought

Moving the loop into SQL does not remove prompt design, cost control, or failure handling. Prompt text is built per row with string expressions over input columns. Expensive endpoints at table scale need scoped samples first, LIMIT during development, and cost tracked per job. Rows whose requests fail need a stated behaviour under the function arguments and job design rather than silent gaps in output. Output columns should land beside input keys in a governed table so review teams can join results back to tickets. The exam expects batch identification plus these operational elements, not the naive claim that SQL makes inference free.

### Interactive and batch paths can share endpoints differently

The same governed endpoint may serve interactive calls from an application and batch calls from SQL, but their capacity planning differs. Batch bursts can crowd interactive latency if endpoint throughput is shared without thought. Designs often separate endpoints or schedule windows for heavy jobs. State which path each workload uses and how contention is managed. A stem contrasting a live assistant with an overnight enrichment job is testing this separation. Calling ai_query for the live path row by row inside a request handler misses why the function exists, while hand looping the batch in a notebook misses scale. Match mechanism to workload shape.

## How it works in practice

The example builds a per row prompt column and calls ai_query against a named endpoint in one SQL statement. Endpoint names and input tables are deployment values for the workspace in use.

```sql
SELECT
  ticket_id,
  ai_query('support-classifier', summary_text) AS label
FROM main.support.tickets
LIMIT 100;
```

The LIMIT is deliberate teaching discipline: develop and cost the prompt on a sample before running two million rows. In production the same shape runs over the full governed table with results written to an output table under the job design. Note the endpoint argument is a string literal naming a managed endpoint, and the request is the per row text expression, matching the documented ai_query(endpoint, request) form for foundation style endpoints. Reviewers check three things beside syntax: caller permission on the endpoint, prompt construction per row, and where failed rows are recorded. Batch identification in the exam is easy once volume and table outputs are spotted. Correct ai_query application is the assessed remainder.

Batch job costing should be sampled at production prompt shapes before the window is promised. Run the ai_query statement over a representative slice, measure elapsed time and endpoint usage, and extrapolate with headroom for retries and skewed rows. Longer rows and error heavy segments often dominate runtime in ways averages hide. Record the sample size, prompt version, and endpoint identity beside the estimate so the full run can be audited against its forecast. Exam stems sometimes promise overnight completion from demo timing on ten rows. The professional habit converts samples into window plans with failure recording, which is what operations teams actually need from the engineer.

### Comparison

| Workload signal | Mechanism it points to | Design element to state |
| --- | --- | --- |
| Millions of rows, overnight window | ai_query over a governed table | Sample first, then full run with cost tracked |
| Live user waiting for one answer | Interactive endpoint call from the application | Latency budget and per request handling |
| Results reviewed in tables next morning | Output written beside input keys | Governed output table and failure recording |
| Endpoint permission denied in SQL | Definer query rights on the endpoint | Grant and test caller rights before the window |

ai_query turns table rows into governed batch inference. Volume and table outputs are the identifying signals.

A report needs classifications for yesterday’s closed tickets by the next morning. Keep a stable ticket identifier with each request and result. On a partial failure, reconcile missing identifiers before resubmitting work so completed rows do not inflate the report.

:::predict Two million tickets need summaries before morning review; serial notebook loops call the chat endpoint once per ticket. What inference pattern should be evaluated?
Use batch inference with SQL `ai_query` over the ticket dataset and write results through a governed pipeline. Validate schema, representative quality, throughput, and cost at planned volume instead of serial per-row calls.
:::

```oca-lab
{
  "id": "dbx-genai-4-9-batch-inference",
  "type": "branch",
  "title": "Run ticket summaries within the batch window",
  "start": "pattern",
  "nodes": {
    "pattern": {
      "prompt": "Two million support tickets must be summarized before morning review. A notebook loop sends one chat request per ticket and cannot finish in the window. Which pattern should be evaluated?",
      "choices": [
        {
          "label": "Add more notebook cells that call the endpoint once per row in sequence.",
          "verdict": "avoid",
          "outcome": "The serial bottleneck remains in the morning workload",
          "explain": "More cells do not change the per-row serial call pattern or demonstrate that the batch can meet its deadline."
        },
        {
          "label": "Use SQL `ai_query` across the ticket dataset and write outputs through the governed batch pipeline.",
          "verdict": "best",
          "outcome": "Inference is expressed as a dataset workload",
          "explain": "The use case is large-scale batch inference. A SQL-based path avoids an hour-long serial request loop and fits governed table processing.",
          "next": "validate"
        }
      ]
    },
    "validate": {
      "prompt": "The batch query completes on a sample. What evidence should qualify it for the morning run?",
      "choices": [
        {
          "label": "Check output schema, summary quality on representative tickets, throughput, and cost at planned volume.",
          "verdict": "best",
          "outcome": "The batch path is checked for correctness and operational fit",
          "explain": "A successful query alone does not establish useful summaries or deadline performance. Validate the contract and workload scale before release."
        },
        {
          "label": "Approve it because the sample query returned text for each row.",
          "verdict": "avoid",
          "outcome": "Quality and full-volume runtime remain unknown",
          "explain": "Presence of output does not prove content quality, schema compatibility, cost, or completion within the morning window."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Looping a notebook over millions of rows when a single SQL batch statement fits.
- Using ai_query for interactive answers where users wait per request.
- Running the full table before sampling prompt quality and cost on a small limit.
- Forgetting definer permission on the endpoint the SQL invokes.
- Losing failed rows silently instead of recording them for review.
:::

:::exam-lens Exam focus
- Identify batch workloads by volume, window tolerance, and table shaped outputs.
- Apply ai_query(endpoint, request) over governed tables with per row prompts.
- Sample, cost, and permission test the job before the full window run.
- Separate batch contention from interactive latency in the serving design.
:::

## Summary

- Batch inference applies models to tables within a completion window.
- ai_query invokes governed endpoints per SQL row expression.
- Foundation style calls use the documented endpoint and request form.
- Sampling, cost, permissions, and failure recording complete the design.
- Interactive chat and overnight batch are different workload shapes.
