---
id: prom-l-014
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-promql-selecting-data
lang: en
title: Selecting the right time series with PromQL
summary: Build precise instant vector selectors with metric names, label matchers, and safe matching rules.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: Querying basics (Prometheus)
  checked: '2026-12-13'
  expect:
  - Instant vector selectors allow the selection of a set of time series
  - Vector selectors must either specify a name
  - Regex matches are fully anchored
  - Label matchers that match empty label values also select all time series
- url: https://prometheus.io/docs/concepts/data_model/
  title: Data model (Prometheus)
  checked: '2026-12-13'
  expect:
  - Every time series is uniquely identified by its metric name and optional key-value pairs
  - The change of any label's value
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
A payment platform has a latency dashboard with separate series for each service, region, and response class. During a deployment, an operator needs to isolate production checkout traffic without accidentally including staging or unrelated jobs. The existing query returns too many lines, so the operator must choose selectors that express the intended scope before building aggregations or alerts.
:::

## What you need to know

### A time series selector

PromQL selects stored time series and returns values for query evaluation. The simplest instant vector selector is a metric name, such as `http_requests_total`. It identifies all series with that metric name at the evaluation time. If the metric has dimensions, this can return a vector with many entries, one for each distinct label set. An instant query produces the latest eligible sample at or before its evaluation timestamp, subject to Prometheus's lookback behavior. A range query evaluates an expression repeatedly at equally spaced steps; the selector syntax remains the same.

Labels are dimensions that distinguish series sharing a metric name. A metric such as `checkout_request_duration_seconds` may carry `job`, `environment`, `region`, and `status` labels. Adding or changing a label value creates a distinct time series. Query selection can match exact values, exclude values, or apply regular expressions. Matchers inside braces are conjunctive: every matcher must pass for a series to be returned.

### Matcher operators and edge cases

The four common matcher operators are `=` for exact match, `!=` for non-match, `=~` for regular-expression match, and `!~` for non-match against a regular expression. Prometheus regular expression matches are fully anchored. Thus, `region=~"us-east"` matches exactly `us-east`, not every value containing that text. To match a family of names, write an explicit expression such as `region=~"us-east-.*"`.

An empty label value is treated like an absent label. This matters for negative filters and for matchers such as `zone=""`: that matcher selects series where `zone` is missing or empty. Conversely, `zone!=""` filters those out. Empty matching is useful when checking missing instrumentation, but it can surprise an operator who assumes that a label must be present for a series to match.

A selector must constrain the search enough to be valid. It must include a metric name or at least one matcher that cannot match the empty string. `{job=~".*"}` can match an empty value and is invalid on its own. `{job=~".+"}` requires at least one character and is valid. A metric name itself is equivalent to matching the internal `__name__` label by equality. This form is useful when selecting among metric names with a matcher, but normal named selectors are usually clearer.

### Selection is not aggregation

A selector filters input series. It does not sum them, calculate a rate, or combine regions. Those operations belong to other PromQL expressions. Keep the stages conceptually separate: first choose the relevant metric and labels, then apply a function or aggregation appropriate to the question. A precise selector also helps control query cost. A bare metric name can span a large number of label combinations, so begin with an exact, bounded scope when exploring unfamiliar data.

Use labels that represent stable, useful dimensions. A query can filter only information the instrumentation exposes. If a team needs to distinguish production from staging, ensure the target labels or metric labels actually contain that distinction. Do not infer an environment from a hostname pattern unless the organization guarantees that convention.

| Selector pattern | Meaning | Example use |
|---|---|---|
| `metric` | All series for one metric | Inspect the metric's available dimensions |
| `metric{env="prod"}` | Exact label match | Limit a panel to production |
| `metric{code!="200"}` | Exclude one exact value, including absent code labels under empty-value rules only if the comparison matches | Focus on non-200 series and check missing-label behavior |
| `metric{region=~"eu-.*"}` | Regex match, anchored to the whole value | Select a bounded family of regions |
| `{__name__=~"api_.*",job="gateway"}` | Select metric names by regex and constrain the job | Compare a known family of gateway metrics |

The exact result always depends on the labels actually stored. If a query unexpectedly returns no series, inspect the metric and labels in the expression browser. Check capitalization, spelling, missing labels, and whether a regex is fully anchored. If too many series appear, add a meaningful matcher rather than hiding the problem with a later display limit.

## How it works in practice

The payment platform exports `checkout_requests_total` with labels `job`, `environment`, `region`, and `code`. A first query shows all series:

```promql
checkout_requests_total
```

To inspect only production checkout traffic in the `eu-west-1` region, use:

```promql
checkout_requests_total{job="checkout",environment="production",region="eu-west-1"}
```

Each comma-separated matcher must match. This avoids including a staging series that has the same metric name and region but a different environment. To examine all European regions with the same service and environment, use a regular expression:

```promql
checkout_requests_total{job="checkout",environment="production",region=~"eu-.*"}
```

Because matches are anchored, the expression selects values beginning with `eu-` and matching the remaining pattern through the end. It will not match a value with arbitrary characters before `eu-`.

The incident review finds an older gateway target without an `environment` label. The query `checkout_requests_total{environment=""}` can be used deliberately to find series with the label absent or empty. It is not equivalent to production. The team first decides whether those targets are legacy production or misconfigured, then updates target labeling in a separate change. Query syntax should reveal the data state, not silently convert missing metadata into a production assumption.

For exploratory work, evaluate the exact selector in the Prometheus expression browser in table mode. Review the returned series and labels. Once the number and identity of series are reasonable, build a graph or use the selector in a larger expression. This sequence reduces accidental broad queries and gives the operator a chance to discover an unexpected label value before it enters a dashboard or alert rule.

When a selector is invalid, narrow it with a non-empty constraint. For instance, `{job=~".*"}` does not establish a meaningful non-empty match. If the intent is any non-empty job, `{job=~".+"}` is valid. If the metric is known, adding its name is clearer: `up{job=~".*"}` selects `up` series and avoids the metricless-selector restriction. These are different intents, so choose the expression that matches the actual diagnostic question.

:::predict A dashboard selector `checkout_requests_total{environment="production",region=~"eu-west"}` returns no series. The metric browser shows `environment="production"` and region values `eu-west-1` and `eu-west-2`. Regex matchers are fully anchored, and a separate legacy series has no environment label. Which selector correction best tests the intended production scope without including the legacy series?
Use an explicitly matching region family, for example `checkout_requests_total{environment="production",region=~"eu-west-.*"}`. The exact regex `eu-west` does not match values with suffixes because the match is anchored. Keeping the exact production matcher excludes the absent-environment legacy series. Validate returned labels before adopting the selector.
:::

```oca-lab
{
  "id": "pca-prom-014-decision",
  "type": "branch",
  "title": "Narrow the checkout selector",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The metric browser shows production checkout series in `eu-west-1` and `eu-west-2`. The selector uses `region=~\"eu-west\"` and returns none. A legacy series has no environment label. What exact change tests the intended production regions while excluding the legacy series?",
      "choices": [
        {
          "label": "Keep `environment=\"production\"` and use `region=~\"eu-west-.*\"`.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Observed production regions match",
          "explain": "The suffix pattern matches observed region values, and the exact environment constraint excludes the absent label."
        },
        {
          "label": "Remove the environment matcher and use `{region=~\".*eu-west.*\"}` to catch all related series.",
          "verdict": "avoid",
          "outcome": "The query can now include nonproduction series",
          "explain": "This broad expression can include legacy or unrelated series and loses the stated production boundary."
        }
      ]
    },
    "resolution": {
      "prompt": "The revised selector returns exactly the two expected production series. A teammate proposes adding `or checkout_requests_total{environment=\"\"}` so missing labels are included “for completeness.” What is the best response for this dashboard?",
      "choices": [
        {
          "label": "Keep the production selector scoped, and investigate missing-environment series separately as a labeling issue.",
          "verdict": "best",
          "outcome": "Missing metadata remains distinct",
          "explain": "An empty matcher can select absent labels. Mixing them into a production panel would assert an environment the evidence does not establish."
        },
        {
          "label": "Add the empty matcher because absent environment labels mean production by default.",
          "verdict": "avoid",
          "outcome": "Series without an environment label can enter the result",
          "explain": "Absence does not establish production. Preserve the distinction until ownership and labeling are confirmed."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming a bare metric name means one series.** Inspect its labels and add dimensions that express the desired scope.
- **Treating regex matching as substring matching.** Prometheus anchors regex matches to the whole label value.
- **Assuming missing labels never match.** Empty-string matchers also select series where the label is absent.
- **Writing only a matcher that can match an empty string.** Add a metric name or a matcher such as `.+` that requires a value.
- **Using selectors to perform arithmetic.** Selection filters series; use the relevant PromQL function or aggregation for transformations.
- **Guessing label values from naming habits.** Confirm the stored label set in the expression browser before relying on it operationally.
:::

:::exam-lens Exam focus
- Choose between exact, negative, regex, and negative-regex label matchers.
- Predict how multiple matchers combine and what a selector returns.
- Recognize the special behavior of absent labels and empty-string matches.
- Identify why a metricless selector needs a matcher that cannot match empty values.
- Separate selecting input series from transforming or aggregating them.
:::

## Summary

- A metric name selects all series with that name; labels narrow the set by dimensions.
- Multiple matchers in one selector must all match.
- Regex matchers are anchored to the full label value.
- Empty label values and absent labels are equivalent for matching.
- Selectors should be scoped deliberately before constructing larger expressions.
