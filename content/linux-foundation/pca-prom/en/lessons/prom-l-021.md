---
id: prom-l-021
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-instrumentation-client-libraries
lang: en
title: Selecting and using Prometheus client libraries
summary: Choose a client library that fits an application and expose its metrics for scraping.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/instrumenting/clientlibs/
  title: Client libraries (Prometheus)
  checked: '2026-12-13'
  expect:
  - Choose a Prometheus client library that matches the language
  - the client library sends the current state of all tracked metrics
- url: https://prometheus.io/docs/instrumenting/exposition_formats/
  title: Exposition formats (Prometheus)
  checked: '2026-12-13'
  expect:
  - all processes that expose metrics to Prometheus must use a text format
  - The last line must end with a line feed character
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
A regional online retailer is adding monitoring to its Java order API before a seasonal traffic increase. The service team needs application metrics at its existing HTTP scrape endpoint, but a proposed custom metrics format would add maintenance work. You need to choose an appropriate client approach and confirm what Prometheus will read.
:::

## What you need to know

### A client library is instrumentation inside the application

A Prometheus client library supplies metric types and a way to register, update, and expose metrics. The application records events as they happen, such as a completed request or a queue depth change. The library then makes the current state available through an HTTP endpoint on that application instance. Prometheus scrapes that endpoint and stores samples with the target's time series data.

The client library is selected primarily by implementation language. The official client library page lists Go, Java or Scala, Node.js, Python, Ruby, and Rust. It also labels other implementations as unofficial third-party libraries. That distinction matters when you need to assess maintenance, compatibility, and support expectations. A language having a library does not mean every library has the same maturity or support status. Check the project's own maintenance and compatibility information before adopting it.

The library does not replace Prometheus server configuration. Application developers expose the endpoint; an operator configures a scrape target or service discovery so that Prometheus can reach it. A healthy endpoint that is absent from the scrape configuration produces no application series in Prometheus. Conversely, adding a target does not create useful application measurements if the code never updates metrics.

### Metrics need an appropriate type and lifecycle

Client libraries implement Prometheus metric types. A counter represents a cumulative quantity that increases, such as completed requests. A gauge represents a value that can move up or down, such as active requests or queue depth. A histogram records observations in buckets and exposes a count and sum, which supports distribution analysis. Select a metric based on what changes in the application, not based on which type is easiest to instantiate.

For request instrumentation, update a counter when the request outcome is known and observe its duration when the request completes. If tracking in-progress work, increment a gauge when work begins and decrement it on every completion path. This includes errors and cancellations. A metric whose lifecycle is not balanced can report a plausible but false operational state.

Labels divide one metric into dimensions. A bounded label such as route template or response class can help operators compare behavior. A label containing a user ID, request ID, raw URL, or other unbounded value can create a new time series for each distinct value. That can consume substantial memory and storage. Keep dimensions useful, stable, and bounded. Put request-specific detail in logs or traces rather than making each value a metric label.

### The scrape reads a snapshot of tracked state

The client endpoint is not a stream of every event. At scrape time, the library presents the current state of tracked metrics. A counter retains its accumulated value, while a gauge reflects its latest value and a histogram retains its accumulated observations. If the application process restarts, in-process state generally starts over. Prometheus treats a counter decrease as a reset when analyzing counter behavior; application code should not attempt to preserve a process counter by exporting arbitrary historical state.

Each application instance should expose its own measurements. Prometheus attaches target labels such as job and instance as part of scraping. Do not copy those target identities into application labels without a specific reason. Redundant identity labels increase complexity and can make queries depend on duplicated values.

The client library also affects exposition details, such as content negotiation and metric metadata. Prefer the library's handler or framework integration over hand-built strings. A custom endpoint can be appropriate for a tiny integration or an unsupported language, but it transfers formatting and escaping responsibilities to the application team.

### Client library versus direct exposition

Prometheus supports a text exposition format and can negotiate an alternative protobuf format. Libraries implement the format and the language's metric behavior. When there is no suitable library or a dependency is undesirable, a service can implement a supported exposition format itself. That option is not a shortcut around correctness: the endpoint must still produce valid metric names, labels, values, metadata, and escaping.

| Approach | Use when | Main operational responsibility |
|---|---|---|
| Language client library | A maintained library exists for the application language | Keep instrumentation lifecycle and label choices correct |
| Framework integration built on a client | Common HTTP or runtime metrics should be added consistently | Review default metrics and avoid duplicate measurements |
| Hand-written exposition | No suitable library exists or dependency constraints are strong | Validate syntax, escaping, content type, and metric consistency |

## How it works in practice

The Java team already uses an HTTP framework and a Prometheus Java client integration. The implementation should register metrics once during application startup, update them in request handling, and mount the library's scrape handler on a protected monitoring route. The exact Java API varies by library version, so follow the chosen library's current integration guide rather than copying calls from another release.

The metric design can be reviewed before coding:

```text
orders_http_requests_total{route="/orders/{id}",method="GET",code="200"}
orders_http_request_duration_seconds_bucket{route="/orders/{id}",le="0.5"}
orders_http_request_duration_seconds_count{route="/orders/{id}"}
orders_http_requests_in_progress{route="/orders/{id}"}
```

The route label uses a route template, not the concrete order identifier. The response code is bounded by the service's known response classes or codes. The counter updates after the result is known. The duration histogram observes elapsed seconds when the handler returns. The in-progress gauge increments on entry and decrements in a `finally` block or equivalent cleanup path.

Before enabling the Prometheus scrape, check the endpoint directly in a non-production environment. Confirm it returns a successful response, includes the expected metric families, and does not expose customer data. Then add the service to the scrape configuration or service discovery. Confirm the target becomes healthy and query a metric by its base name. A healthy target only proves that Prometheus can scrape it; it does not prove that the metric is semantically correct.

If the endpoint is implemented without a client library, the text exposition has structural requirements. A minimal sample can look like this:

```text
# HELP orders_http_requests_total Completed HTTP requests
# TYPE orders_http_requests_total counter
orders_http_requests_total{method="GET",code="200"} 37
```

The response must be encoded and terminated according to the exposition format. The final line ends with a line feed. Backslashes, quotes, and line feeds inside label values need correct escaping. The response content type must identify the Prometheus text format. A syntax check with the Prometheus tooling and a scrape test can catch malformed output before release.

During rollout, compare application logs, request traffic, and scraped counter changes. If requests continue but the counter remains flat, verify that the handler updates the same registered metric that the endpoint exposes. If a target is missing, inspect reachability and scrape discovery before changing instrumentation code. Keep the application endpoint limited to the monitoring network and apply the service's normal access controls.

:::predict The Java order API target is healthy and its exposition contains a counter, but the queried counter stays flat while access logs record completed requests. The endpoint exposes a differently named counter; a proposed label is raw order ID. Which checks distinguish scrape reachability from instrumentation correctness?

`up` and a reachable endpoint weaken the discovery failure explanation. Compare exposed names with the query, then inspect the handler update path and registration. The code updated one metric while the endpoint exposed another registered instance. Use the chosen Java client consistently and update the exposed counter on completion. Replace raw order ID with bounded dimensions such as route template and response class. Verify endpoint exposition and queried samples separately. A healthy scrape proves transport, not semantic correctness.
:::

:::warning Common pitfalls
- Choosing an unofficial library as if it were maintained by the Prometheus project. Check its ownership and release history.
- Assuming the library automatically makes the service a scrape target. Configure Prometheus discovery or targets separately.
- Using a counter for a value that rises and falls. Use a gauge for current in-progress work or queue depth.
- Putting IDs or raw URLs in labels. Use bounded dimensions such as route templates.
- Hand-writing exposition without escaping values or terminating the last line correctly. Prefer a library unless there is a concrete reason not to.
:::

:::exam-lens Exam focus
- Match client-library choice to the application language and distinguish official from third-party implementations.
- Explain that the application exposes metrics and Prometheus scrapes the instance endpoint.
- Recognize that a scrape returns current tracked metric state rather than a stream of individual events.
- Select counters, gauges, and distribution metrics based on the behavior being measured.
- Identify when direct exposition is justified and the formatting responsibilities it creates.
:::

## Summary

- Client libraries instrument application code and expose metrics for Prometheus to scrape.
- The operator still configures target discovery and network access.
- Metric type should match the meaning and lifecycle of the measurement.
- Labels should use bounded dimensions and avoid per-request identity values.
- Direct exposition is supported, but the application team owns valid formatting and escaping.
