---
id: dbmlp-l-2.7
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.7]
lang: en
title: Extend monitoring with custom metrics and feature slices
summary: Add business-specific measures and useful slices to monitoring outputs, then route alerts to owners with clear response thresholds.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/sap/en/create-lakehouse-monitor
    title: Create a monitor using the Databricks UI
    checked: '2026-12-19'
    expect: ["Custom metrics", "slicing expressions"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
    title: Data profiling metric tables
    checked: '2026-12-19'
    expect: ["metric tables", "column_name"]
  - url: https://docs.databricks.com/aws/en/lakehouse-architecture/operational-excellence/best-practices
    title: Best practices for operational excellence
    checked: '2026-12-19'
    expect: ["Databricks SQL alert", "monitor metrics table"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A parcel company monitors a delivery-time model. Its standard data profile reports broad column statistics, but operations needs a business-specific late-delivery rate and wants to compare performance across shipping regions and carrier types. The team creates many slices and gets hundreds of noisy metric rows without clear ownership. The monitoring lead must add measures that answer operational questions, select a manageable set of slices, and build alerts that cause a defined response.
:::

## What you need to know

### Custom metrics express a domain measure

Built-in profile metrics describe general properties such as row counts, null percentages, averages, and distribution changes. A custom metric can represent a measure that the business already uses but the standard profile does not provide. Examples include the fraction of packages beyond a contractual delivery window or the share of predictions that exceed a review threshold. The formula should be defined against columns in the monitored table and should have a clear output type.

Lakehouse Monitoring supports custom metric types such as aggregate, derived, and drift. An aggregate metric computes a value from the current data. A derived metric can combine metric outputs or transformations. A drift metric compares a custom measure across the configured comparison. Pick the type based on the calculation, not on the desired dashboard layout. Write the expression with explicit null and denominator behavior so the value remains interpretable when data is missing.

A custom metric is only useful when its definition is stable and owned. Document the numerator, denominator, time window, label availability, and any exclusions. For a late-delivery rate, state whether canceled shipments are included and which timestamp defines the delivery commitment. When the formula changes, record the monitor configuration version so operators can distinguish an actual distribution change from a metric definition change.

### Slice metrics to answer a decision

A slice groups the monitor's calculations by a selected feature or expression. It can reveal a problem hidden by an overall average. A shipping delay might affect one region or carrier even when the network-wide mean is stable. For model monitoring, a slice can help compare selected cohorts, input categories, or operational segments, subject to the organization's governance and privacy rules.

Each slice multiplies the number of results and can produce small groups with unstable metrics. Avoid slicing by every available column. Choose slices that connect to a plausible action, such as a service region with a separate operating owner. Check group sizes before interpreting changes. A very small slice may produce noisy rates or statistical test results. Suppress, combine, or separately handle groups below a useful minimum where policy permits.

Some expressions create a slice for each unique value and its complement. That can help identify one feature value that behaves differently, but it can also create a large output table. Validate the output cardinality and choose only the columns needed for action. Access to sensitive slices should be restricted to roles with a legitimate reason to review them.

### Turn metrics into operational alerts

Monitoring metric tables can feed a dashboard, scheduled query, or SQL alert. An alert should identify a condition that requires action. Set the threshold from the business requirement or historical range, not because a number is convenient. Use the right aggregation and time window. A single short-lived spike may be less important than a sustained increase across several windows, while a severe data completeness failure may need immediate action.

Include guard conditions in the alert query. Confirm the latest monitor refresh is recent, the window has sufficient rows, and the metric is not null. Otherwise, a missing refresh can be mistaken for a healthy zero or create repeated false alerts. Group alerts by owner and severity. A model owner may respond to a quality trend, while a data platform owner repairs a missing input column.

Alerts should carry enough context to investigate: monitored table, metric name, time window, slice value, observed value, threshold, and a link or reference to the dashboard. Define the first response step, the escalation path, and when retraining is appropriate. A drift alert should normally initiate diagnosis before it triggers a production change. Preserve the observed metric values and response record for audit and trend analysis.

| Monitoring choice | Useful question | Control needed |
|---|---|---|
| Aggregate custom metric | What share of packages missed the commitment? | Define exclusions, denominator, and label completeness |
| Derived metric | Did a business measure change from the reference? | Version the formula and comparison logic |
| Region slice | Is one operating area affected? | Check group size and assign a regional owner |
| Carrier slice | Does one integration have higher delays? | Validate category mapping and suppress tiny groups |
| SQL alert | Does a defined condition require action? | Check refresh time, nulls, threshold, and notification route |

### Keep metric computation manageable

Metric computation consumes resources and creates tables that people must understand. Keep the metric set focused. Use an aggregate for a top-level service health measure, slices for high-value diagnosis, and a separate detailed query when deeper investigation is needed. A complex custom expression should be tested on a small known dataset before being attached to a production monitor.

Where labels arrive later, compute the quality metric only for records whose labels are available under the chosen policy. A sudden fall in label coverage can make a model quality measure appear to change simply because the measured population changed. Track label completeness alongside the model metric and state the evaluation window in the dashboard.

## How it works in practice

The delivery team adds a custom aggregate metric for late shipments and configures slices for a small set of regions and carrier categories. It tests the expression on a sample table with known late and on-time records, including a missing delivery timestamp. The team checks the metric table output type and validates the result against a direct calculation.

An alert query filters for the latest completed monitor window, checks that the row count exceeds the minimum sample size, and compares the rate with the approved service threshold. It groups by the small set of operational slices and sends the region, carrier, and window in the notification. A separate data-quality alert detects missing or stale refreshes. The alert does not itself retrain the model. The owner first checks upstream feed status and labeled model performance.

```sql
SELECT
  window.start AS window_start,
  region,
  late_delivery_rate,
  package_count
FROM main.monitoring.delivery_metrics
WHERE window.start >= current_timestamp() - INTERVAL 2 DAYS
  AND package_count >= 100
  AND late_delivery_rate > 0.08;
```

The table and custom metric names are examples. The operator confirms the generated schema and business threshold before using a query for alerting. If a carrier sends a new category value, the team checks whether it is a valid new integration or a mapping defect before comparing its rate with established carriers.

For every alert type, the runbook names the metric owner, data source owner, response target, and next diagnostic step. A monitoring review removes slices that no longer lead to action. That keeps the dashboard readable and the alert route useful as the model and business process evolve.

:::predict Overall error falls from 8% to 7%. On overnight deliveries it rises from 9% to 16%, while their share of orders halves. Which result belongs in the operational review?
Report both rates and the order counts for each window. A smaller share of difficult orders can improve the aggregate while the overnight service deteriorates. Compare the same slice with its baseline before assigning a cause.
:::

```oca-lab
{
  "id": "dbmlp-2.7-review",
  "type": "branch",
  "title": "Investigate overnight delivery estimates",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Of 80 overnight orders, only 20 have final delivery times. How should the analyst report error?",
      "choices": [
        {
          "label": "Count all 60 pending orders as accurate.",
          "verdict": "avoid",
          "outcome": "The measured error rate is diluted.",
          "explain": "An estimate cannot be judged against a missing delivery time."
        },
        {
          "label": "Report error on the 20 matched orders alongside coverage.",
          "verdict": "best",
          "outcome": "The report shows 25% coverage.",
          "explain": "The other 60 outcomes are unknown. Readers can see how much of the slice contributed.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The matched orders all came from one depot. What should the analyst check next?",
      "choices": [
        {
          "label": "Compare label arrival by depot and repeat on a mature window.",
          "verdict": "best",
          "outcome": "The comparison includes slower reporting depots.",
          "explain": "A depot that reports earlier may also have different routes and error rates."
        },
        {
          "label": "Apply the measured rate to all depots immediately.",
          "verdict": "avoid",
          "outcome": "The report assumes that one depot represents the network.",
          "explain": "The missing depots had no opportunity to contribute an error to this estimate."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Creating a metric without a precise definition.** Document the formula, denominator, window, null policy, and owner.
- **Slicing every column.** Use a limited set of segments with a clear operational decision and adequate sample size.
- **Alerting on a null or stale metric as if it were normal.** Check refresh status, data volume, and metric availability.
- **Choosing arbitrary thresholds.** Derive limits from service requirements or a documented baseline.
- **Sending every metric movement to every stakeholder.** Route by severity and the role that can act.
- **Treating a drift alert as an automatic redeployment instruction.** Diagnose the cause and review model performance first.
:::

:::exam-lens Exam focus
- Choose aggregate, derived, or drift custom metrics according to the measure.
- Explain why feature slices support diagnosis and why excessive slicing creates noise.
- Design alert conditions with a metric, threshold, time window, data sufficiency, and owner.
- Relate monitoring outputs to dashboards and SQL alerts.
- Separate investigation of input drift from the decision to retrain or deploy a model.
:::

## Summary

- Custom metrics add business measures that standard profile statistics do not cover.
- Slices reveal localized behavior but should be tied to action and sufficient sample size.
- Metric definitions need explicit formulas and version awareness.
- Alerts should check refresh freshness, data sufficiency, nulls, and meaningful thresholds.
- Notifications should include context and route to an owner with a response procedure.
- Monitoring signals support diagnosis and controlled model lifecycle decisions.
