---
id: gdp-l-008
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-2.1
lang: en
title: Explore a business question in a BigQuery notebook
summary: Combine SQL, Python, and recorded notes to test an analytical idea without losing the path from data to
  finding.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/programmatic-analysis
  title: Notebooks and programmatic analysis tools (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Notebooks and programmatic analysis tools
  - combine SQL queries with Python code, rich text, and visualizations
- url: https://docs.cloud.google.com/bigquery/docs/visualize-data-colab
  title: Visualize query results (Google Cloud)
  checked: '2026-12-13'
  expect:
  - visualization cells in Colab Enterprise notebooks
  - Execute SQL queries directly in a notebook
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
A public transit agency sees a fall in weekday tap-ins on one bus route. A data analyst has a service-change date, fare transactions in BigQuery, and a notebook used for exploratory work. The analyst needs to compare routes and weeks, test whether the drop is isolated, and hand the reasoning to a planner who may need to rerun it. The work must preserve the boundary between an exploratory clue and a confirmed operational explanation.
:::

:::predict A planner sees a 14 percent fall in one route’s notebook chart. The comparison route also falls 12 percent and both feeds have a 13 percent ingestion gap. What should the analyst verify first, and what does the evidence currently establish?
Reconcile fare-feed completeness for both routes, then compare valid taps per operated trip on complete service days. The present chart establishes a measured decline in incomplete data, not a service-change effect.
:::

## What you need to know

### Why use a notebook

A notebook stores executable cells alongside explanatory text and outputs. In a BigQuery workflow, SQL can select and aggregate warehouse data, while Python can perform additional analysis or create a visualization. Markdown cells record the question, assumptions, and interpretation. This mixed format is useful when the analysis involves repeated exploration and a narrative handoff. It is not automatically a production pipeline. A cell can depend on a variable created much earlier, and a displayed result can be stale if the query or source data changes.

BigQuery's notebook integrations support SQL and Python in a shared analysis environment. The exact available products and UI can change, so use the documentation linked in the source metadata when choosing the current notebook environment. Access to the notebook does not imply access to every dataset. The analyst still needs permissions for the project, billing context, and underlying data. Follow the agency's data handling rules, especially if fare records can identify riders.

### Separate warehouse work from local computation

A strong notebook performs large filtering and aggregation in BigQuery, then transfers only the smaller result needed for exploration. This keeps unnecessary raw rows out of the notebook and makes the SQL expression of the metric reviewable. Python is useful for a focused calculation, a statistical check, or a chart. Pulling millions of raw transaction records into a notebook can increase resource use and introduce privacy exposure without improving the question.

Keep the analytical grain explicit. Fare transactions may represent taps, while the business question concerns weekday passenger trips. Transfers, card reversals, test transactions, and service-day boundaries can alter the count. Ask the data owner which rows represent valid boardings. Use a documented calendar and time zone. If the agency defines a service day that begins before midnight, a simple `DATE(timestamp)` may split one operating day incorrectly.

### Make comparisons interpretable

The service-change date suggests a before-and-after comparison, but seasonality and route differences matter. Compare the route with its own prior weeks and with a similar route that did not change service. Normalize for service days if holidays or outages removed scheduled operation. A raw total can fall simply because fewer buses ran. Add a denominator such as scheduled trips or operated trips if available and trustworthy.

A notebook is a place to investigate these factors, not a license to search for a convenient result. Write the expected comparison before looking at the chart. If the result is surprising, inspect data coverage, filters, and source freshness. Record alternative explanations such as construction, fare-system downtime, weather, or a change in passenger counting. A descriptive difference does not establish that the schedule change caused it.

### Preserve a rerunnable narrative

Organize cells in an order a reviewer can run from a clean session: imports and parameters, data extraction, transformations, checks, visualization, interpretation. Avoid hidden state created by running cells out of order. Restart the kernel or notebook runtime and run all cells before handing the work off. If outputs are stored, label their refresh date and regenerate them when source data changes.

Parameterize the dates and route identifiers rather than embedding them in several cells. Keep credentials out of notebook code and outputs. Share the notebook using approved access controls, and avoid publishing sensitive query results to a broad audience. A reviewer needs enough context to repeat the computation, but not unnecessary row-level data. Keep SQL readable and include assertions or checks where they can catch missing weeks or unexpected duplicates.

| Work step | BigQuery is a good fit | Notebook is a good fit |
|---|---|---|
| Filter and aggregate a large table | Push predicates and aggregation close to stored data | Avoid downloading raw records |
| Test a metric definition | Express it in readable SQL | Add notes explaining assumptions |
| Explore a small result set | Return a bounded, relevant dataset | Compare, calculate, and chart interactively |
| Deliver a recurring report | Use a governed query or reporting workflow | Share exploratory evidence and reproducible context |

## How it works in practice

The analyst first asks the fare data owner for approved fields and an agreed definition of a valid tap. The example below assumes `tap_time`, `route_id`, `tap_id`, `tap_status`, and a separate service calendar. It produces weekly counts for two routes and labels weeks relative to the service-change date. Before using it, confirm that the route is recorded at tap time and that the calendar identifies operating days correctly.

```sql
DECLARE change_date DATE DEFAULT DATE '2026-09-14';
DECLARE first_week DATE DEFAULT DATE '2026-07-20';
DECLARE last_week DATE DEFAULT DATE '2026-11-16';

WITH valid_taps AS (
  SELECT
    DATE(tap_time, 'America/Los_Angeles') AS service_date,
    route_id,
    tap_id
  FROM `transit.fare_taps`
  WHERE DATE(tap_time, 'America/Los_Angeles') >= first_week
    AND DATE(tap_time, 'America/Los_Angeles') < last_week
    AND tap_status = 'accepted'
    AND route_id IN ('R12', 'R18')
), weekly AS (
  SELECT
    DATE_TRUNC(service_date, WEEK(MONDAY)) AS week_start,
    route_id,
    COUNT(DISTINCT tap_id) AS accepted_taps
  FROM valid_taps
  GROUP BY week_start, route_id
)
SELECT
  week_start,
  route_id,
  accepted_taps,
  IF(week_start >= DATE_TRUNC(change_date, WEEK(MONDAY)), 'after', 'before') AS phase
FROM weekly
ORDER BY week_start, route_id;
```

This query counts distinct accepted tap identifiers. It does not claim each tap equals a unique rider or completed trip. The analyst verifies that the date window contains complete weeks and checks missing route-week combinations. If the comparison route also has a service change, it is not a valid unchanged reference. If the fare system was offline, missing records can look like lower ridership. The notebook should include these checks and clearly state what the metric measures.

The analyst places the query in a SQL cell, then uses a Python cell to inspect the small weekly result. A simple line chart can show route-specific movement, but first ensure week values are ordered and missing weeks are represented rather than silently connected. Label the change date and units. Do not rely on color alone to distinguish the routes. Add a text cell that states the finding in neutral terms, for example, “Accepted taps on R12 were lower in four of the first five complete weeks after the schedule change.” This is more defensible than saying the change caused a ridership decline.

For a clean handoff, the analyst runs every cell from top to bottom, confirms the outputs correspond to the current source, and asks a second analyst to reproduce the chart. Save the notebook in the approved workspace and link the service-change ticket. If the agency needs a recurring metric, move the stable query and ownership into its governed reporting process instead of relying on an individual notebook session. The notebook remains useful as supporting analysis and a record of how the question was explored.

:::warning Common pitfalls
- **Treating a notebook as a scheduled pipeline.** Move recurring production work to a governed execution process.
- **Downloading raw records for convenience.** Aggregate in BigQuery and return only fields needed for analysis.
- **Running cells out of order.** Restart and execute all cells before sharing results.
- **Ignoring service-day rules.** Use the owner-approved time zone and operating calendar.
- **Calling a comparison causal.** Account for other changes and describe the observed relationship accurately.
- **Sharing stale outputs.** Re-run cells and label the data refresh date before handoff.
:::

:::exam-lens Exam focus
- Choose a notebook when SQL, code, narrative, and exploratory visualization belong together.
- Push large filtering and aggregation work into BigQuery where practical.
- Make grain, date boundaries, and comparison groups explicit.
- Keep notebook outputs reproducible and handle access through approved controls.
- Explain why an observed trend alone does not establish cause.
:::

## Case evidence and interpretation

In the transit review, the first useful evidence is a small table with one row per route and service week: valid weekday taps, operated trips, missing-feed minutes, and the route-change indicator. Suppose the changed route falls 14 percent, a comparison route falls 12 percent, and the fare ingestion monitor shows a 13 percent gap for both routes on the same dates. That pattern weakens the claim that the service change alone explains the fall. A competing explanation is lower demand, but the shared ingestion gap is direct evidence of incomplete measurement. The analyst should reconcile source coverage before interpreting the remaining difference. If complete days still show a route-specific decline after normalizing by operated trips, that residual supports further investigation, not causal certainty.

## Summary

- Notebooks combine executable analysis with a readable record of assumptions.
- Use BigQuery for large scans and aggregates, then explore a small result set.
- Define the metric and service-day conventions with the data owner.
- Run all cells in order and verify that outputs match current source data.
- Compare against an appropriate reference and account for missing service.
- Present exploratory findings as evidence, not proof of causation.
