---
id: gdp-l-009
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-2.1
lang: en
title: Choose a visualization that answers the business question
summary: Shape a BigQuery result for a chart, check what the axes say, and deliver a clear report with its limits.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/visualize-data-colab
  title: Visualize query results (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Visualize query results
  - Generate and customize vertical bar charts without writing code
- url: https://docs.cloud.google.com/bigquery/docs/visualize-looker-studio
  title: Analyze data with Data Studio (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Analyze data with Data Studio
  - Connecting your BigQuery data to Data Studio lets you build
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
A municipal water utility receives a request from its conservation team for a report on household use during a summer restriction. The team wants to compare daily consumption across neighborhoods and identify whether high-use days cluster around heat waves. A spreadsheet screenshot shows a dramatic spike, but its axis starts above zero and the underlying query includes estimates mixed with meter readings. The analyst must provide an accurate visual, distinguish observed from estimated values, and explain how colleagues can explore the result.
:::

:::predict A clinic dashboard shows fewer completed visits after a schema refresh. Scheduled appointments are stable, but the completion field moved from a status code to a timestamp. Which check resolves the ambiguity before reporting a demand decline?
Reconcile the old status codes with the new completion timestamp on the same appointment IDs and dates. Until that mapping is validated, the drop may be a recording change rather than lower attendance.
:::

## What you need to know

### Match the chart to the question

A chart is an argument. Its marks and labels shape what a reader sees. A line chart is useful for the sequence and direction of a measure over time. A bar chart compares discrete categories, such as neighborhood totals in one period. A scatter plot helps inspect the relationship between two numeric measures, such as daily usage and temperature. A map can show geographic distribution when locations are valid and the geographic comparison is meaningful. Do not select a chart because it looks polished. Start with the decision the reader needs to make.

For time trends, sort the date dimension chronologically and show the period and units. If dates are missing, determine whether they represent zero consumption, a collection outage, or a gap in the extract. A line connecting across missing periods may imply measurements that do not exist. For category comparison, sort intentionally and avoid placing many similar categories on one screen. Grouping by neighborhood and meter type may help uncover a mix change, but too many series can obscure the trend.

### Shape the result before visualizing

The query should return one row per intended visual unit. For a daily trend, that might be one date and one neighborhood. Pre-aggregate in BigQuery instead of sending raw meter events to a charting layer. Choose only the columns needed. This makes the visual easier to explain and avoids accidental aggregation over duplicated reads. Use explicit field names such as `usage_gallons` and `reading_status`, not ambiguous labels like `value`.

Decide how to handle estimated readings before calculating totals. If estimates are included, show their share or provide a separate series. Do not combine missing readings and true zero use. A zero is a measured value; a null may mean no valid observation. Write a quality check that counts each status by day and neighborhood. A chart should not hide that its coverage changed midway through the restriction period.

### Use notebook visualization and reports appropriately

BigQuery workflows support visual exploration of query results in notebook environments. Visualization cells can quickly create charts while the analyst remains near the SQL and explanatory notes. This is useful for checking a hypothesis and iterating on a bounded result set. A chart in a notebook can still be misleading if the query, units, or filters are unclear. Include a title that states the measure and period, labels with units, and a note about data coverage.

For audiences that need a shared interactive report, connecting BigQuery data to Data Studio can provide dashboards and visualizations. Select a query or governed source appropriate to the audience. Grant only the access needed. Verify what sharing the report permits and whether readers can see underlying data. A dashboard should not contain a chart that suggests a precision the measurements do not support. A frequently refreshed chart also needs a clear owner for source freshness and metric changes.

| Chart form | Good question match | Check before sharing |
|---|---|---|
| Line | How does one measure change over ordered time? | Missing dates, units, and meaningful scale |
| Bar | Which categories are larger or smaller? | Category count, sorting, and baseline |
| Scatter | Do two numeric values move together? | Outliers, units, and whether association is causal |
| Map | Where are values concentrated? | Geographic completeness and privacy risk |

### Keep comparisons fair

A vertical axis that omits zero can exaggerate differences in a bar chart. A line chart may use a narrower range to make small variation visible, but its scale must be labeled and the design must not suggest a large absolute change. Compare neighborhoods with the same units, period, and method. Per-household usage may be more informative than total usage when neighborhood sizes differ, but its denominator must be valid and current.

If the report compares restriction and non-restriction periods, show the dates and any unusual heat or supply events. A descriptive pattern can guide investigation but does not prove a conservation policy caused usage to change. Include the query or metric definition, source refresh date, and known limitations in a caption or report note. Keep the conclusion proportional to the evidence.

## How it works in practice

The analyst confirms that `meter_readings` has one record per meter and reading date after deduplication. The approved measure is gallons per household per day. The data owner supplies a household-to-neighborhood mapping and a flag for actual versus estimated readings. The analyst checks that household counts have a valid date range and that records do not multiply when joined. The query aggregates daily totals and separates read quality instead of collapsing both sources into one unqualified value.

```sql
WITH daily_household AS (
  SELECT
    DATE(r.reading_time, 'America/Los_Angeles') AS reading_day,
    h.neighborhood,
    r.household_id,
    r.reading_status,
    SUM(r.gallons) AS gallons
  FROM `utility.meter_readings` AS r
  JOIN `utility.household_dimension` AS h
    ON r.household_id = h.household_id
  WHERE r.reading_time >= TIMESTAMP('2026-06-01', 'America/Los_Angeles')
    AND r.reading_time < TIMESTAMP('2026-09-01', 'America/Los_Angeles')
  GROUP BY reading_day, h.neighborhood, household_id, reading_status
)
SELECT
  reading_day,
  neighborhood,
  reading_status,
  SUM(gallons) AS gallons,
  COUNT(DISTINCT household_id) AS households
FROM daily_household
GROUP BY reading_day, neighborhood, reading_status
ORDER BY reading_day, neighborhood, reading_status;
```

This shape intentionally separates `actual` and `estimated` readings. The analyst checks whether each household has both statuses on a day and whether the join duplicates meter rows. If the dimension includes historical neighborhood assignments, the join must use an effective date range. If one household can have multiple meters, the data owner must verify whether the source stores per-meter readings or already calculated household totals. Those details determine whether summing rows double counts use.

The first visual is a line chart for actual gallons per household by day, split by a manageable set of neighborhoods. Estimated values appear in a different style or are available in a separate chart, with a clear note. The chart title includes the June through August date range and the unit. The analyst keeps a zero baseline for a bar comparison of neighborhood totals. For daily rates, the chart can use a readable scale, but the axis labels and range remain visible. A companion table reports the number of households and estimated-reading share for each neighborhood.

Next, the analyst validates the visible spike. The SQL result shows that the spike coincides with a larger share of estimated readings after a meter communication outage. The chart now includes an annotation for the outage period, and the conclusion says that reported usage increased while measurement coverage changed. The conservation team can request a follow-up when validated readings arrive. The analyst does not claim that household behavior changed based on the mixed period.

For interactive exploration, the analyst uses a notebook visualization to test the chart form and check categories. The final recurring report uses an approved shared reporting connection and a documented query. The analyst tests the report as a reader, verifies filters and dates, checks that the underlying data is not exposed more broadly than intended, and records the refresh owner. The handoff includes a short note describing the measure, the estimate handling, the outage, and the limits of interpretation.

:::warning Common pitfalls
- **Choosing a chart before defining the decision.** Match the visual form to the comparison or trend.
- **Mixing estimates with validated readings invisibly.** Separate the series or disclose the estimated share.
- **Plotting raw events.** Aggregate to the chart grain and inspect duplicates first.
- **Using inconsistent denominators.** State whether values are totals, per household, or per service day.
- **Hiding missing periods.** Determine whether a gap means zero, outage, or unavailable data.
- **Overstating a pattern.** Report association and uncertainty without claiming unsupported causation.
:::

:::exam-lens Exam focus
- Select a chart based on the analytical question and data shape.
- Prepare query results at the intended aggregation grain.
- Use notebook visualizations for exploration and a shared reporting tool for audience delivery.
- Inspect units, scales, missing values, estimated data, and sharing permissions.
- Communicate what a chart establishes and what remains uncertain.
:::

```oca-lab
{
  "id": "gdp009-clinic-reconciliation",
  "type": "branch",
  "title": "Resolve a clinic completion-count change",
  "start": "grain",
  "nodes": {
    "grain": {
      "prompt": "The completed-visit count falls after a schema refresh. Scheduled volume is stable and completion is now represented by a timestamp. What is the next check?",
      "choices": [
        {"label": "Reconcile status codes and timestamps for the same appointment IDs and dates", "verdict": "best", "outcome": "The comparison preserves appointment grain and tests whether the field migration changed the count.", "explain": "Map old completion states to the new timestamp rule with the operations owner, then compare matched records.", "next": "result"},
        {"label": "Report lower attendance because the dashboard count is lower", "verdict": "avoid", "outcome": "The dashboard may reflect a changed recording rule rather than attendance.", "explain": "A count shift after a schema change is insufficient evidence of a behavioral shift."}
      ]
    },
    "result": {
      "prompt": "Matched records show the old status and new timestamp agree for 98 percent of appointments. The remaining 2 percent lack timestamps. How should the weekly finding be stated?",
      "choices": [
        {"label": "Treat the entire decline as real because agreement is high", "verdict": "avoid", "outcome": "The unmatched records may be concentrated in the affected period or clinics.", "explain": "Quantify the missing subset by date and clinic before attributing the residual change."},
        {"label": "Report validated counts and disclose the unmatched 2 percent as unresolved", "verdict": "best", "outcome": "The finding separates reconciled evidence from the remaining measurement gap.", "explain": "Keep the source mapping and coverage note with the report so reviewers can assess the residual."}
      ]
    }
  }
}
```

## Case evidence and interpretation

A shared BigQuery extract can make a notebook comparison reproducible, but a neat chart is not evidence that the underlying population is stable. For the clinic appointment case, retain the extraction timestamp, source table partition, query text, selected clinic set, and row counts before and after each join. If the weekly completed-visit total falls, two explanations may fit: fewer patients attended, or the clinic changed how it records completion. Resolve them by checking the event definition, comparing appointment status transitions, and sampling records with the operations owner. A stable appointment volume with fewer completed flags points toward a recording change. A fall in both scheduled and completed visits, with normal status capture, supports a real volume decline. Keep both findings visible in the notebook narrative.

## Summary

- A useful chart answers a named question with an appropriate visual form.
- Aggregate in BigQuery and return rows at the grain the chart needs.
- Distinguish zero, missing, and estimated measurements.
- Label periods, units, axes, and data coverage clearly.
- Use notebooks to explore and a shared report for a governed audience workflow.
- Keep conclusions within the limits of the data and comparison.
