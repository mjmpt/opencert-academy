---
id: lpidev-l-035
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.2
lang: en
title: Configure scrape jobs and diagnose target health
summary: Build a scrape configuration for application metrics and trace an absent series from endpoint to Prometheus
  target status.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/getting_started/
  title: Getting started (Prometheus)
  checked: '2026-12-13'
  expect:
  - Prometheus collects metrics from targets by scraping metrics HTTP endpoints
  - Target health
- url: https://prometheus.io/docs/prometheus/latest/configuration/configuration/
  title: Configuration (Prometheus)
  checked: '2026-12-13'
  expect:
  - A scrape_config section specifies a set of targets and parameters
  - job_name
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
A regional online retailer has added a checkout service to its production cluster. The service exposes metrics on an internal HTTP endpoint, but the on-call dashboard has no checkout series. The platform operator needs to determine whether Prometheus can reach the endpoint, whether the target belongs to the intended job, and whether the resulting labels support useful queries.
:::

## What you need to know

### Scraping and target identity

Prometheus collects metrics by requesting an HTTP metrics endpoint on a target. The target returns a text or negotiated exposition containing metric names, labels, and samples. Prometheus stores samples as time series. A time series is identified by its metric name and complete label set, so changing one label creates a different series even when the metric name stays the same.

A scrape configuration groups targets under a `job_name`. Unless relabeling changes it, the job name becomes the `job` label on scraped series. The target address is represented by the `instance` label by default. These labels give an operator a first way to separate application classes and individual endpoints. Add labels that describe stable operational dimensions, such as environment or region, when those dimensions are needed in queries. Avoid labels that vary per request, such as user IDs or arbitrary URLs. Every distinct label combination produces another series, which raises storage and query costs.

Static target lists are useful for a small fixed set of endpoints. Service discovery is more suitable when instances appear and disappear frequently. The discovery mechanism supplies candidate targets, while relabeling can keep, drop, or transform target metadata before scraping. Do not copy a large changing fleet into a hand-maintained static list. The correct choice depends on how the service is deployed and which discovery systems are available.

The global configuration supplies defaults such as `scrape_interval`. A job can override the interval when it needs a different sampling cadence. A shorter interval gives faster visibility and more samples, but increases work on both Prometheus and the target. The scrape timeout cannot exceed the interval. Use a cadence appropriate to the incident signal and service cost rather than reducing every job to the smallest possible interval.

### Target health is separate from application health

The Prometheus target page reports whether a scrape succeeded recently. An `UP` target means Prometheus completed a scrape. It does not prove that the application is meeting its service objective. A target can be up while returning an error counter that is rising. Conversely, an application may serve users while its metrics route is blocked or misconfigured, leaving the target down.

When a target is missing, move through the collection path in order. Confirm that the target exists under the expected job. Check its address and labels. Inspect the last scrape error and scrape time. Then request the endpoint from a network location with equivalent reachability. Verify the endpoint path, port, authentication, TLS settings, firewall policy, and whether the response is valid metrics exposition. This sequence distinguishes discovery errors from connectivity and application instrumentation errors.

Prometheus configuration reloads can apply a valid new configuration without restarting the process when the supported reload method is enabled. A malformed configuration is not applied. Validate changes before the maintenance window and confirm the active target list after reload. Keep a rollback copy of the previous configuration. A successful reload message alone is not proof that the intended targets are healthy.

### Labels and query shape

Use labels to group related targets and select subsets. A query such as `http_requests_total{job="checkout",environment="production"}` selects matching series. The expression returns an instant vector, which contains one latest sample per matching series at the evaluation time. If the service has several instances, the query can return several elements. Aggregation can then combine them, but only after choosing which dimensions should remain.

Metric naming and type communicate how a value should be interpreted. Counters accumulate events and normally increase until a process restarts. Gauges can move up and down, such as current queue depth. Do not apply a counter rate calculation to a gauge. Check the instrumentation contract or metric metadata instead of guessing from a graph shape.

| Configuration choice | Useful when | Operational tradeoff |
|---|---|---|
| Static target list | A few stable endpoints are managed with the Prometheus config | Simple, but list changes require config maintenance |
| Service discovery | Instances change with deployment or orchestration | Fewer manual edits, but discovery and relabeling need review |
| Global scrape interval | Most jobs need the same cadence | Consistent defaults, with less per-job tuning |
| Job-specific interval | A job has distinct latency or cost needs | More precise collection, with more settings to govern |

## How it works in practice

The retailer has three checkout instances on port 9102. The operator adds one job and keeps the labels bounded to job, region, and environment. The configuration is illustrative; the target names must resolve from the Prometheus server itself.

```yaml
global:
  scrape_interval: 30s

scrape_configs:
  - job_name: checkout
    metrics_path: /metrics
    static_configs:
      - targets:
          - checkout-1.internal:9102
          - checkout-2.internal:9102
          - checkout-3.internal:9102
        labels:
          environment: production
          region: west
```

First, validate the YAML and reload it using the deployment's approved mechanism. Next, open the Prometheus Targets page and locate the `checkout` job. If a target is down, read its last error before changing application code. A connection refusal suggests that the address or listener is wrong. A timeout points toward routing, firewall, or an overloaded endpoint. An HTTP 404 suggests that `metrics_path` does not match the service route. A parse error indicates that the response did not follow an accepted exposition format.

When every target is up, open the expression browser and query `up{job="checkout"}`. This built-in series reports one for a successful scrape and zero for a failed one. Then query the application metric name, such as `checkout_requests_total`. Confirm that all expected instances appear and that the `environment` and `region` labels have the intended values. The checks test different things: `up` confirms collection, while the application metric confirms instrumentation and naming.

For a discovered fleet, retain the job and labels but replace the static target block with the deployment's supported discovery configuration. Inspect the discovered labels before adding relabeling rules. A keep rule that matches the wrong label can remove every target. After any relabeling change, compare the discovered target count and labels with the deployment inventory. Keep a saved config and a clear rollback path during the change window.

### Incident handoff

Record the job name, target address, current labels, last scrape time, and exact scrape error in the ticket. Also record the endpoint path and the result of a direct request from the Prometheus network. This evidence prevents another operator from treating a discovery problem as a query problem. If the target is up but the metric is absent, inspect the endpoint response and the instrumentation release. If the metric exists under unexpected labels, correct the source of those labels before building dashboards around an accidental schema.

### Diagnostic follow-up

The Prometheus Targets page shows all checkout targets `UP`, but the dashboard has no `checkout_requests_total` series. A successful scrape establishes collection from the configured endpoint, not that the application exposes this metric name or that the query uses its actual labels. Inspect the raw `/metrics` response from the Prometheus network path, search for the metric family, and compare the job and instance labels with the dashboard selector. If the endpoint lacks the series, ask the instrumentation owner to verify the deployed version. If the series exists under different labels, correct the query or the intended bounded label mapping. Do not change scrape intervals or discovery rules without evidence that target collection is faulty.

:::predict Every checkout target is `UP`, but the dashboard query returns no `checkout_requests_total` series. What should be checked before changing scrape configuration?
Inspect the raw endpoint response from Prometheus's network path and verify the metric name and labels. `UP` confirms a successful scrape, not the presence of a specific application metric. Compare the dashboard selector with the actual series before changing discovery or cadence.
:::

```oca-lab
{
  "id": "lpidev-l-035-trace-a-missing-promethe",
  "type": "branch",
  "title": "Trace a missing Prometheus series",
  "prompt": "Separate scrape health from metric presence and query selection.",
  "trademark": "Illustrative Kubernetes, Helm, or Prometheus administration exercise based on public project documentation. OpenCert Academy is independent of these projects.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "All checkout targets are UP, but the dashboard series is absent. What should be checked first?",
      "choices": [
        {
          "label": "Shorten the scrape interval before inspecting the endpoint.",
          "verdict": "avoid",
          "outcome": "Collection cadence does not create a missing metric family.",
          "explain": "Find whether the endpoint exposes the series first."
        },
        {
          "label": "Inspect the raw metrics response from the Prometheus network path and compare the metric name and labels with the query.",
          "verdict": "best",
          "outcome": "The check distinguishes instrumentation from query selection.",
          "explain": "UP only confirms a successful scrape.",
          "next": "second"
        },
        {
          "label": "Remove relabel rules and restart the entire monitoring stack.",
          "verdict": "avoid",
          "outcome": "The action is broader than the evidence supports.",
          "explain": "Inspect target and series labels before changing configuration."
        }
      ]
    },
    "second": {
      "prompt": "The metric exists in the endpoint but has label `environment=prod`, while the dashboard selects `environment=production`. What should change?",
      "choices": [
        {
          "label": "Add a request ID label to make each series unique.",
          "verdict": "avoid",
          "outcome": "Per-request labels create unbounded cardinality.",
          "explain": "Use bounded dimensions such as environment and region."
        },
        {
          "label": "Change the target address because the endpoint already exposes the metric.",
          "verdict": "avoid",
          "outcome": "Target reachability is established and does not explain the selector mismatch.",
          "explain": "Fix the query or label contract instead."
        },
        {
          "label": "Correct the query or an approved bounded label mapping, then verify the series and target labels after reload.",
          "verdict": "best",
          "outcome": "The change addresses the evidenced mismatch and checks resulting data.",
          "explain": "Keep label dimensions bounded and document the intended schema."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating `UP` as proof that requests succeed.** It only shows that collection worked; inspect request metrics and service objectives separately.
- **Testing an endpoint from a laptop only.** Repeat the reachability test from the Prometheus network path.
- **Adding user or request identifiers as labels.** Prefer bounded dimensions such as region, role, or environment.
- **Using a too-short interval everywhere.** Tune collection cadence to the signal and the load it creates.
- **Changing relabel rules without checking targets.** Review the resulting target list after reload.
- **Assuming the metric is missing because the query is wrong.** Check target health, endpoint output, and labels before editing PromQL.
:::

:::exam-lens Exam focus
- Explain how scrape jobs group targets and attach a job label.
- Distinguish target reachability from application health.
- Choose static configuration or discovery based on target lifecycle.
- Diagnose a missing time series using target status, scrape errors, endpoint path, and labels.
- Recognize that label cardinality grows with distinct label combinations.
:::

## Summary

- Prometheus collects metrics by scraping configured or discovered targets.
- Job and instance labels provide useful identity for querying and diagnosis.
- The Targets page and `up` series help locate collection failures.
- A healthy scrape does not establish that the application is healthy.
- Keep labels bounded and use intervals that match the operational need.
