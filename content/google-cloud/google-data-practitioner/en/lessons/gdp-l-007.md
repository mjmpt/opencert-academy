---
id: gdp-l-007
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-2.1
lang: en
title: Use BigQuery to turn operational tables into a trend report
summary: Define a business metric, query it at the right grain, and check its trend before sharing a report.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/introduction
  title: BigQuery overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - BigQuery overview
  - storage layer that ingests, stores, and optimizes data
- url: https://docs.cloud.google.com/bigquery/docs/query-overview
  title: Introduction to querying BigQuery (Google Cloud)
  checked: '2026-12-13'
  expect:
  - the SQL dialect in BigQuery
  - You can run queries in the Google Cloud console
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
A regional grocery delivery company receives a Monday operations ticket: leadership wants to know whether late deliveries rose after a new dispatch policy. The analyst has order events in BigQuery, with multiple event rows for each order. A quick count of rows would count status changes as deliveries and produce a misleading trend. The analyst must define the unit, filter valid completed orders, and explain what the comparison can and cannot show.
:::

## What you need to know

### Start with the business question and grain

A business question becomes answerable only after its measures and population are explicit. Here, “late deliveries” means completed orders whose delivery timestamp is more than 30 minutes after the promised timestamp. The reporting grain is one order per reporting day, not one event row. Grain describes what one output row represents. If an event table contains an order-created event, a courier-assigned event, and a delivered event, counting rows multiplies the order count.

Before querying, inspect the schema and sample records. Confirm whether timestamps use a common time zone, whether promised time can be null, and whether retries create duplicate events. Decide how to treat canceled orders and records whose delivered timestamp is absent. Those decisions belong in the metric definition, not in an undocumented spreadsheet step. Ask the ticket owner to approve ambiguous definitions before publishing results.

BigQuery separates storage and compute. Data is stored in tables, while queries use compute resources to scan and analyze selected data. This separation lets the analyst focus on the query and its inputs, but it does not make every query free or instant. A broad scan of a large event table can consume more resources than a query restricted by date and selected columns. Project billing configuration and table design still matter.

### Build a query that preserves meaning

GoogleSQL supports aggregation, filtering, joins, and date operations. Filter to the relevant event types before aggregation. If the event model has a reliable delivered event, select one row per order using a documented rule. A window function can rank candidate delivery events and retain the latest valid event, but that rule is only correct if later duplicate events represent corrections rather than separate deliveries. Validate it against the source system’s event contract.

Calculate the late flag from timestamps rather than trusting a potentially stale status label. Make null handling visible. An order with no promised timestamp cannot be classified by this rule. Report its count as a data quality measure rather than silently treating it as on time. Compare equivalent periods before and after the policy change. If order volume changes by weekday or season, a raw count may conceal a rate change, so report both late-order count and late share.

A useful trend has a stable denominator. For each day, count unique completed orders and unique late orders, then divide the latter by the former. Guard against division by zero. Keep the date range and policy effective date in the report. A chart that shows a drop without the time boundary can encourage a false conclusion.

### Distinguish observation from cause

A before-and-after query can show that a measure changed over time. It does not prove that the dispatch policy caused the change. Weather, staffing, a promotional campaign, or a change in the set of delivery zones could also affect lateness. Add useful context such as order volume and zone, and ask an operations specialist whether another intervention happened at the same time. If leadership needs a causal estimate, work with the appropriate analyst to design a comparison group or another suitable evaluation. Do not label a descriptive trend as an experiment.

Use a small exploratory query to test assumptions, then save the reviewed query with a clear name and definition. Record the table references, filters, time zone, aggregation grain, and known caveats. A reviewer should be able to reproduce the result and spot a changed assumption. Avoid `SELECT *` in a durable report query because newly added columns can increase scanned data and make downstream use less predictable.

### Compare analysis choices

| Choice | Useful when | Main risk to check |
|---|---|---|
| Count event rows | Each row is the defined business unit | Duplicate or intermediate events inflate totals |
| Count distinct order IDs | Events repeat for an order | A distinct count can still include canceled or incomplete orders |
| Report count and rate | Volume and proportion both matter | The denominator must be defined consistently |
| Compare before and after | A policy change has a known effective date | Other changes can explain the observed difference |

## How it works in practice

Assume `ops.delivery_events` contains `order_id`, `event_type`, `event_timestamp`, `promised_at`, `zone`, and `policy_phase`. The data owner confirms that `delivered` events represent completed orders and that `policy_phase` is assigned by the dispatch system. First check coverage and duplicates for the chosen period. Then create one candidate delivery record per order. The exact duplicate resolution must match the source contract; this example uses the earliest delivered timestamp because that system emits a correction event only when the earlier timestamp is invalidated upstream.

```sql
WITH delivered AS (
  SELECT
    order_id,
    MIN(event_timestamp) AS delivered_at,
    ANY_VALUE(promised_at) AS promised_at,
    ANY_VALUE(zone) AS zone,
    ANY_VALUE(policy_phase) AS policy_phase
  FROM `ops.delivery_events`
  WHERE event_type = 'delivered'
    AND event_timestamp >= TIMESTAMP('2026-10-01')
    AND event_timestamp < TIMESTAMP('2026-12-01')
  GROUP BY order_id
), classified AS (
  SELECT
    DATE(delivered_at) AS delivery_day,
    policy_phase,
    zone,
    order_id,
    promised_at,
    promised_at IS NOT NULL
      AND delivered_at > TIMESTAMP_ADD(promised_at, INTERVAL 30 MINUTE) AS is_late
  FROM delivered
)
SELECT
  delivery_day,
  policy_phase,
  COUNTIF(promised_at IS NULL) AS missing_promises,
  COUNTIF(promised_at IS NOT NULL) AS classified_orders,
  COUNTIF(is_late) AS late_orders,
  SAFE_DIVIDE(COUNTIF(is_late), COUNTIF(promised_at IS NOT NULL)) AS late_rate
FROM classified
GROUP BY delivery_day, policy_phase
ORDER BY delivery_day, policy_phase;
```

This query is a starting point, not a universal event-deduplication recipe. `ANY_VALUE` is safe only when the grouped fields are identical across the candidate delivery records. Before relying on it, test for conflicting promised times, zones, or policy phases. If conflicts exist, use a deterministic row selection rule and report the conflict count. Also confirm that the policy phase belongs to the order rather than the event, because a transition can otherwise assign one order to multiple phases.

Review results in stages. First reconcile a small sample of order IDs against the source application. Next check that the missing-promise count is plausible. Then compare daily totals with a trusted operational count. Investigate spikes before presenting them. Finally, verify that the policy start date is represented accurately and that the report separates descriptive evidence from a causal claim. Save the query and its metric definition together so a later analyst knows why the 30-minute threshold was chosen.

If the table is partitioned by event date, use a filter on the partitioning column when appropriate. The sample timestamp filter may or may not match the table’s partition field; inspect the schema and table details rather than assuming. Restrict columns to those needed. A smaller scan helps manage query cost and keeps the result easier to audit. Avoid copying sample data into an unapproved local file when the report can be reviewed in the controlled project.

## Audit the trend before explaining it

A grocery delivery director asks whether a dispatch policy reduced late orders. The analyst has event rows, a policy effective date, and a chart showing a lower late count in the following month. Before interpreting the trend, define one completed order as the unit and use the same lateness threshold on both sides of the date. Multiple status events per order can inflate counts, and a lower count can simply reflect fewer deliveries.

The evidence packet includes 42,000 event rows before the policy and 31,000 after it. Counting rows suggests a large decline, but distinct completed orders are 10,000 before and 7,000 after. Late orders are 1,800 and 1,260 respectively. The late rate is 18 percent before and 18 percent after. The raw late count fell, but the rate did not. The apparent improvement is explained by reduced order volume, not by a better share of on-time deliveries. The policy may still have had an effect, but this summary does not show it.

Check whether the population changed. The new month may contain fewer deliveries from a difficult zone, a different weekday mix, or missing promised timestamps. Group the results by zone and day, and report unclassifiable records separately. If one zone disappears from the after period, compare like with like before summarizing. A broad aggregate can conceal a deterioration in one area and an improvement in another. Avoid drilling into many small groups without a question, because that can create unstable patterns that look meaningful by chance.

A second plausible explanation is event deduplication. The source system can emit a delivered event and a later correction. Selecting the first delivered timestamp is correct only if the event contract says a later record is invalidating a prior value. If later events represent corrected delivery times, the latest valid event may be needed. Check sample order histories and the source owner’s event semantics. Compare candidate rules on known cases and document the selected rule. A query result is only as trustworthy as its event interpretation.

The metric definition should include threshold, timestamp fields, time zone, completed-order population, treatment of null promises, and denominator. For example, “late” may mean delivery more than 30 minutes after promised time. If the policy target is a different interval, changing the threshold after viewing results introduces bias. Record the threshold before comparing periods and retain a count of rows excluded because the promise time is absent.

A descriptive comparison does not establish causation. Staffing, weather, holidays, promotions, and delivery-zone changes can coincide with a policy rollout. The analyst can state that the measured late rate was stable in the two periods, then list known changes and request operational context. A stronger causal evaluation may need a comparison group or a design prepared before rollout. Do not call a before-and-after chart an experiment when no such design exists.

For a practical review, save the query, metric definition, date boundaries, and source table version together. Reconcile a small set of order IDs against the operations system, compare daily denominators with a trusted count, and inspect unusual days. If the table is partitioned, filter appropriately on its partition field after confirming the schema. Select only required columns to control scan size and make the query easier to review. After a second analyst reproduces the rate, present the result with a clear statement about what it measures and what it cannot establish.

:::predict Late orders fell from 1,800 to 1,260, while completed orders fell from 10,000 to 7,000. The late rate is 18 percent in both periods. What conclusion is supported?
The late-order count fell in proportion to lower delivery volume, while the measured late rate stayed unchanged. Report the stable rate and investigate population or operational changes before attributing an effect to the dispatch policy.
:::

:::warning Common pitfalls
- **Counting event rows as orders.** Confirm the table grain and use a stable order identifier.
- **Treating missing promised times as on time.** Keep unclassifiable records visible as a quality count.
- **Reporting only a count.** Include a denominator and rate when volume varies by day.
- **Assuming the policy caused a change.** Describe the trend and list plausible confounders.
- **Using `ANY_VALUE` without checking consistency.** Test grouped attributes and choose a deterministic rule if they conflict.
- **Comparing mismatched periods.** Align weekdays, date boundaries, and time zone conventions.
:::

:::exam-lens Exam focus
- Identify the business unit represented by each table row before counting.
- Use SQL filters and aggregates to create a metric at the requested grain.
- Distinguish a count from a rate and state the denominator.
- Recognize that a trend is descriptive unless the analysis supports causal attribution.
- Check data quality and query scope before sharing a report.
:::

## Summary

- Define the metric, population, threshold, and time window before querying.
- Confirm the event table grain and reduce it to one record per business unit.
- Report both numerator and denominator when comparing rates.
- Make missing or conflicting data visible instead of hiding it in a default.
- BigQuery can analyze large datasets, but query design and billing context still matter.
- A before-and-after trend does not by itself establish causation.
