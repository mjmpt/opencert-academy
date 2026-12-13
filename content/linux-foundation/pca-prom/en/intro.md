---
exam: pca-prom
lang: en
level: Associate
summary: Build practical understanding of Prometheus data collection, PromQL, instrumentation, visualization, and alert delivery.
audience: Administrators preparing for the Prometheus Certified Associate who need to interpret application and
  infrastructure measurements.
goal: Choose useful metrics and explain what their values say about a service over time.
topics:
- Observability signals, collection patterns, and Prometheus architecture
- Time series, metric types, labels, exposition, and instrumentation
- PromQL selectors, functions, aggregation, operators, and histograms
- Exporters, dashboards, alerting rules, and Alertmanager routing
origin: ai-draft
status: draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Prometheus overview
  checked: '2026-12-13'
  expect:
  - Prometheus collects and stores its metrics as time series data
- url: https://prometheus.io/docs/concepts/metric_types/
  title: Prometheus metric types
  checked: '2026-12-13'
  expect:
  - A gauge is a metric that represents a single numerical value that can arbitrarily go up and down.
---

A support ticket says the checkout service became slow after a release. Which measurements let an operator distinguish rising demand, failed requests, and increased latency? Start with how Prometheus represents numeric observations, then choose a metric type that preserves the meaning of each measurement.

The course follows a service signal from collection through query, visualization, and alert delivery. You will compare metrics with logs and traces, configure scrape discovery, reason about Prometheus limitations and series identity, and use PromQL to investigate operational questions. Later lessons cover client libraries, exporters, metric naming, dashboards, alert rules, and Alertmanager. Examples use fictional services and can be adapted to a lab environment.
