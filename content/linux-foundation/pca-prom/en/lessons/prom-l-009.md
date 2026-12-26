---
id: prom-l-009
exam: pca-prom
objective_ids:
- pca-prom-fundamentals-architecture
lang: en
title: Follow a metric from target to alert
summary: Trace how Prometheus discovers targets, scrapes samples, stores series, evaluates rules, and hands alerts
  to Alertmanager.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Prometheus overview
  checked: '2026-12-13'
  expect:
  - the main Prometheus server which scrapes and stores time series data
  - Prometheus scrapes metrics from instrumented jobs
- url: https://prometheus.io/docs/introduction/first_steps/
  title: Prometheus first steps
  checked: '2026-12-13'
  expect:
  - Prometheus expects metrics to be available on targets on a path of /metrics
  - evaluation_interval
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
---

:::brief Scenario
A regional online retailer has moved its checkout service into a small Kubernetes cluster. The operations ticket says the checkout dashboard is blank, but the application team sees requests completing normally. You need to trace the monitoring path and identify which component to inspect before changing the application.
:::

## What you need to know

### The server is the collection and query center

A Prometheus server is a process with a local time-series database, a scrape engine, a rule evaluator, and an HTTP interface. It periodically requests metrics from configured targets and stores the samples it receives. The server is autonomous: the basic design does not require a cluster-wide distributed storage service for ingestion or querying. That makes a single instance straightforward to operate, but it also means its local storage and availability need deliberate care.

A target is an endpoint that exposes metrics. An instrumented application can expose its own measurements. An exporter can translate measurements from a system that does not use a Prometheus client library. Prometheus generally initiates the HTTP request, so the target must be reachable from the server at scrape time. A successful response proves the endpoint answered, not that every desired metric exists or has the right meaning.

### Follow the data path

The path begins with target selection. Static configuration can name endpoints directly. Service discovery can produce target addresses from an external system, which helps when instances change. Relabeling can keep, drop, or transform target metadata before scraping. The scrape engine requests the endpoint, parses the exposition response, and attaches target labels such as job and instance. Each unique metric name and label set identifies a time series. Samples carry values and timestamps and are written to local storage.

Queries use PromQL against stored series. Dashboards are API clients that issue queries and display results. Recording rules evaluate expressions on a schedule and save derived series. Alerting rules evaluate conditions and produce alert instances. Prometheus then sends those alerts to Alertmanager, which groups, routes, silences, and delivers notifications. The rule evaluator and notification pipeline are related but separate responsibilities. A firing alert in Prometheus does not itself prove that an email or paging message was delivered.

### Component boundaries matter

Client libraries help application code expose counters, gauges, histograms, and summaries. Exporters expose metrics for systems that cannot be instrumented directly, such as a host or database. The Pushgateway is intended for specific short-lived jobs that may finish before a normal scrape can observe them. It is an intermediary, not a general replacement for pull-based monitoring. Grafana or another API consumer handles visualization; it is not the component that collects samples.

| Component | Main responsibility | Useful diagnostic question |
|---|---|---|
| Instrumented application or exporter | Expose metrics over HTTP | Does the endpoint return valid metric data? |
| Prometheus server | Discover, scrape, store, query, evaluate rules | Is this target active and are samples arriving? |
| Rule evaluator | Calculate recording or alerting expressions | Does the expression return the expected series? |
| Alertmanager | Group, route, silence, and notify | Did the alert reach the expected receiver? |
| Dashboard client | Query and display data | Is the dashboard querying the right server and labels? |

### Availability and limits

A local server is a useful failure boundary. If a target is unreachable, Prometheus can still serve historical samples already stored locally. If the Prometheus server itself is unavailable, its local scrape and rule evaluation stop. A dashboard cannot recover data that was never collected. Remote write can send samples elsewhere, but it does not turn every component into a distributed database or remove the need to understand local retention and failure behavior.

Prometheus is designed around numeric time series. It is not a log archive, tracing backend, or general event store. Labels are dimensions, so adding a unique value for every request or user can create a very large number of series. That increases memory, storage, and query costs. Architecture choices therefore include both where data is collected and what cardinality the instrumentation creates.

## How it works in practice

For the retailer ticket, start at the Prometheus server’s target status page. Find the checkout job and inspect whether its targets are up. If the target is down, test network reachability and the metrics endpoint from the server’s network location. If it is up, open the expression browser and query a known series such as `up{job="checkout"}`. An `up` value of 1 means the scrape succeeded; it does not establish that the business metric is being emitted.

Next query the expected application series, using the labels visible in the target page. If it is absent while `up` is 1, fetch the endpoint and inspect its output. Check that the application actually serves the metric, that its name has not changed, and that relabeling or metric relabeling did not drop it. If the series exists in Prometheus but not in the dashboard, inspect the dashboard’s data source, time range, query, and label filters.

If the dashboard is an alert panel, follow the alert chain separately. Inspect the alerting rule expression and its current state in Prometheus. A pending alert has not yet satisfied its configured `for` duration. A firing alert should be visible to Alertmanager if the configured alert path is healthy. In Alertmanager, inspect labels, grouping, route matching, silences, and receiver status. This locates the failure without restarting the application or changing several components at once.

A minimal local test configuration illustrates the relationship between a server and one target:

```yaml
global:
  scrape_interval: 30s

scrape_configs:
  - job_name: prometheus
    static_configs:
      - targets: ["localhost:9090"]
```

This sample asks the server to scrape its own metrics endpoint. It is a teaching configuration, not a production security policy. A production setup should control network access, protect the server’s administrative interfaces, and configure target discovery and credentials according to the environment. The global interval supplies a default; an individual scrape job can define its own interval when the target needs a different cadence.

During incident handoff, record the observed boundary: target missing, scrape failing, metric absent, query empty, rule inactive, or notification not delivered. State the target labels and time range used. That detail lets the next operator reproduce the diagnosis and avoids conflating an application fault with a monitoring pipeline fault.

:::predict A team sees no new samples in its dashboard. The target page shows Prometheus as healthy, but the application team says the exporter process restarted at 14:02. Other jobs still have fresh samples. Should the operator begin by adding a remote storage backend, restarting Prometheus, or checking the target endpoint and its returned metrics?
Start with the affected target and endpoint. A healthy Prometheus process and fresh samples from other jobs make a server-wide outage less likely. The exporter restart is relevant evidence, but it does not prove whether the process is listening, serving the expected path, or returning valid metrics. Check target health, endpoint response, and scrape error before changing storage or restarting the server.
:::

:::warning Common pitfalls
- **Treating a dashboard as the collector.** Verify the Prometheus query result before changing dashboard panels.
- **Assuming target up means instrumentation is complete.** Check the specific metric name and endpoint output.
- **Expecting Prometheus to push to every target.** Confirm the server can reach the endpoint for a pull scrape.
- **Treating Alertmanager as the rule evaluator.** Check rule state in Prometheus, then notification routing in Alertmanager.
- **Sending every short job through Pushgateway.** Use it only when job lifetime makes normal scraping unsuitable.
- **Adding unique identifiers as labels.** Prefer bounded dimensions and keep request-specific detail in logs or traces.
:::

:::exam-lens Exam focus
- Describe the server’s roles in scraping, storage, querying, and rule evaluation.
- Distinguish an application, exporter, Pushgateway, dashboard, and Alertmanager.
- Trace the path from a target endpoint to a stored time series.
- Explain why a successful scrape and a delivered notification are different checks.
:::

## Summary

- Prometheus servers scrape targets and store samples as local time series.
- Target discovery determines which endpoints the scrape engine attempts to reach.
- PromQL, dashboards, and rules consume collected data for different purposes.
- Alertmanager handles alert grouping and notification routing after rule evaluation.
- Diagnose the pipeline one boundary at a time, using target status and queries.
- Numeric series and label cardinality shape the system’s operational limits.
