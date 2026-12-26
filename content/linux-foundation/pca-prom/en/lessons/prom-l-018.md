---
id: prom-l-018
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-promql-binary-operators
lang: en
title: Match PromQL vectors deliberately when comparing service signals
summary: Use vector matching to combine compatible measurements and understand why unmatched series disappear.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/operators/
  title: PromQL operators, Prometheus
  checked: '2026-12-13'
  expect:
  - Binary operators cover basic logical and arithmetic operations
  - Operations between vectors attempt to find a matching element
  - 'group_left or group_right'
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: PromQL querying basics, Prometheus
  checked: '2026-12-13'
  expect:
  - set of time series containing a single sample for each time series
  - may be a float or a native histogram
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
A healthcare scheduling platform sees a rise in checkout errors but cannot tell whether one request path is failing disproportionately. Its dashboard has an error-rate vector labeled by service, route, and status code, and a request-rate vector labeled by service and route. An engineer divides the vectors and gets an empty graph, then considers adding a broad grouping modifier to make the query return something.
:::

## What you need to know

### Binary operations combine values only after matching series

PromQL binary operators include arithmetic such as `+`, `-`, `*`, `/`, `%`, and `^`, comparisons such as `==` and `>`, and set operators such as `and`, `or`, and `unless`. Their behavior depends on whether each side is a scalar or an instant vector. Arithmetic between two scalars gives a scalar. Arithmetic between a vector and a scalar applies the operation to each sample. When both sides are vectors, Prometheus must pair compatible series before it can calculate a result.

By default, vector matching uses the complete label sets, excluding the metric name. A left-side series only combines with a right-side series whose matching labels are equal. If no partner exists, the left-side series is omitted from arithmetic or comparison output. That is why a query can be valid yet return no data: labels such as `code` may exist on one side but not the other. Inspect actual labels on both inputs before changing the expression.

### One-to-one matching with `on` and `ignoring`

Use `on(label, ...)` when the relationship is defined by a concise set of shared labels. For example, an error rate labeled by `service`, `route`, and `code` can be compared with a request rate labeled by `service` and `route` using `on(service, route)`. Prometheus then matches on those labels. The output retains the grouping labels according to the operator's matching rules, while arithmetic drops the metric name.

Use `ignoring(label, ...)` to match on all shared labels except known differences. `ignoring(code)` is appropriate when the left vector has a status code dimension and the right vector is otherwise aligned per route. It preserves other shared labels as matching requirements. This can be convenient, but a future label added to one input may alter matches. `on` states the expected join key explicitly and is often easier to audit.

Neither modifier manufactures missing data. If a route has no request-rate series on one side, there is no matched arithmetic result for that route. Set operators behave differently: `and`, `or`, and `unless` operate on series presence and label matching rather than arithmetic values. For example, `up == 0` is a comparison filter by default: it returns matching left-side samples whose values satisfy the comparison. Adding the `bool` modifier changes comparison output to 0 or 1 for matched series, but does not make unmatched series appear.

### Many-to-one matching requires a real cardinality relationship

A many-to-one or one-to-many relationship must be explicit. `group_left` says the left vector has higher cardinality and may match multiple left entries to one right entry. `group_right` expresses the opposite. They are valid for arithmetic, comparison, and trigonometric operators, not set operators. The many-side output series must remain uniquely identifiable. Optional labels in the group modifier copy selected labels from the one-side into the result; they do not choose the match key.

Use these modifiers only after confirming the intended relationship and uniqueness on the one-side. If a metadata metric contains duplicate rows for the supposed key, a group modifier may fail because the result would be ambiguous. A fanout can also produce a deceptively large result. Often the correct solution is to aggregate one input to the desired grain or correct inconsistent instrumentation instead of forcing a join.

| Situation | Modifier or operator | Decision point |
|---|---|---|
| Same full label set on both vectors | No matching modifier | Default one-to-one pairing is enough. |
| Match only on a known shared key | `on(service, route)` | Name the join dimensions explicitly. |
| Ignore a known extra dimension | `ignoring(code)` | Other labels continue to participate in matching. |
| Several left series share one right key | `group_left` | Confirm right-side uniqueness and left-side identity. |
| Keep series based on presence | `and`, `or`, `unless` | These are set operations, not numeric joins. |

## How it works in practice

The scheduling platform has error request rates per `service`, `route`, and `code`. Its total request rate is per `service` and `route`. The desired result is the fraction of failures by service and route, summing all error codes first. The engineer writes a filtered rate on the left, sums away `code`, and divides by the right vector with explicit matching labels.

```promql
sum by (service, route) (
  rate(http_requests_total{code=~"5.."}[5m])
)
on (service, route)
sum by (service, route) (
  rate(http_requests_total[5m])
)
```

PromQL binary syntax places the matching modifier between the left and right expressions. In a single-line expression, the same query is:

```promql
sum by (service, route) (rate(http_requests_total{code=~"5.."}[5m]))
on (service, route)
sum by (service, route) (rate(http_requests_total[5m]))
```

The example assumes the instrumentation records status codes consistently and both sides use the same service and route values. If error codes are recorded on a separate metric, substitute that metric and confirm the labels before relying on the result. The ratio has units of a fraction because request-per-second values are divided by request-per-second values. Multiply by 100 only when the dashboard explicitly wants percent.

If the team instead wants each error code's fraction of route traffic, keep `code` on the left and allow the single route total on the right to match multiple left entries:

```promql
sum by (service, route, code) (
  rate(http_requests_total{code=~"5.."}[5m])
)
on (service, route) group_left
sum by (service, route) (
  rate(http_requests_total[5m])
)
```

Here the left vector is the many-side because it has multiple codes per service and route. The right vector must have at most one series for each pair of matching labels. Grouping both sides first makes that intended cardinality clear. The result retains the left-side code dimension, so each output series remains identifiable. If the right side had multiple series per pair, the query would have ambiguous matches rather than a trustworthy ratio.

Before deploying a recording rule or dashboard expression, run each side independently and inspect labels and values. Confirm the chosen key has the expected uniqueness. Check that empty output comes from a missing partner rather than an overly narrow selector, absent scrape, or label mismatch. If a comparison should retain only violating series, omit `bool`; if the dashboard needs a numeric 0 or 1 for matched series, use `bool` deliberately. Neither behavior changes the vector-matching key.

:::predict A checkout error numerator has service, route, code, instance, and pod labels. The denominator is grouped by service and route. Both sides return samples, but division is empty. What should be checked and changed first?

Inspect both label sets, then aggregate the error rate by service and route so both operands have compatible identities. Sum error rates after applying `rate`, removing code only for the numerator total. Do not add `group_left` blindly. The aligned ratio returns for `/pay` and `/cart` and retains route diagnosis. Directly checking both vectors ruled out absent denominator traffic.
:::

```oca-lab
{
  "id": "pca-prom-018-case-branch",
  "type": "branch",
  "title": "Investigate the 018 incident evidence",
  "start": "empty",
  "nodes": {
    "empty": {
      "prompt": "The numerator has service, route, code, pod, and instance. The denominator has service and route. Both return samples but division is empty. Choose the next step.",
      "choices": [
        {
          "label": "Inspect both label sets and aggregate numerator by service and route after rate",
          "next": "ratio",
          "outcome": "The numerator now has one compatible series per service and route.",
          "verdict": "best",
          "explain": "Make the intended one-to-one relationship explicit by aligning labels."
        },
        {
          "label": "Add group_left without checking which side has multiple matches",
          "outcome": "The query may still be invalid or create ambiguous relationships.",
          "verdict": "avoid",
          "explain": "Many-to-one modifiers require a verified cardinality relationship."
        }
      ]
    },
    "ratio": {
      "prompt": "The aligned numerator and denominator both contain service and route labels. Traffic exists on /pay and /cart. Choose the final check.",
      "choices": [
        {
          "label": "Divide aligned vectors and verify one result for each route with nonzero traffic",
          "outcome": "A route-level error ratio appears and preserves the incident dimension.",
          "verdict": "best",
          "explain": "Confirm both output values and label identity against the source queries."
        },
        {
          "label": "Drop route from both sides and publish a single global ratio immediately",
          "outcome": "The ratio may hide the specific route causing the incident.",
          "verdict": "avoid",
          "explain": "Aggregation should retain dimensions needed for this ticket."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming equal metric names are enough.** Matching depends on label sets, not just names. Inspect labels on each side.
- **Using `on()` with the wrong key.** Omitting a label can combine unrelated service instances or routes. Use the actual shared identity.
- **Adding `group_left` to silence an error.** Verify that the right-side key is unique and the left side legitimately has multiple rows.
- **Expecting unmatched series to become zero.** Default vector arithmetic drops entries without a partner. A missing measurement is not equivalent to a measured zero.
- **Using a set operator for arithmetic.** `and`, `or`, and `unless` decide which series are present; they do not divide or add sample values.
- **Confusing `bool` with a join modifier.** `bool` changes comparison values for matched series. It does not relax label matching.
:::

:::exam-lens Exam focus
- Predict which instant-vector entries match under default matching, `on`, or `ignoring`.
- Recognize why unmatched series are absent from arithmetic results.
- Select `group_left` or `group_right` only for a verified many-to-one relationship.
- Distinguish numeric binary operators from set operators and comparison filtering.
:::

## Summary

- Vector arithmetic needs matching label sets before it can calculate values.
- `on` names the labels to match; `ignoring` excludes selected labels from the default key.
- Unmatched entries are normally omitted rather than represented as zero.
- Group modifiers declare which side has greater cardinality and require a unique result identity.
- Set operators work on series presence, while arithmetic operators work on sample values.
